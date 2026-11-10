package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/audit"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
	"github.com/ridhomul/Bobola/services/player/internal/photo"
	"github.com/ridhomul/Bobola/services/player/internal/player"
	"github.com/ridhomul/Bobola/services/player/internal/policy"
	"github.com/ridhomul/Bobola/services/player/internal/serviceauth"
)

// Pinger is the readiness dependency used by the service.
type Pinger interface {
	Ping(ctx context.Context) error
}

// PlayerStore reads and writes player data.
type PlayerStore interface {
	GetReference(ctx context.Context, id uuid.UUID) (player.Reference, error)
	Create(ctx context.Context, input player.Player) (player.Player, error)
	GetByID(ctx context.Context, id uuid.UUID) (player.Player, error)
	Update(ctx context.Context, input player.Player) (player.Player, error)
	Archive(ctx context.Context, id uuid.UUID) (player.Player, error)
	SetProfilePhoto(ctx context.Context, id uuid.UUID, path string) (player.Player, error)
	ClearProfilePhoto(ctx context.Context, id uuid.UUID) (player.Player, error)
	List(ctx context.Context, filter player.ListFilter) (player.ListResult, error)
}

// Server exposes the service's HTTP endpoints.
type Server struct {
	pinger       Pinger
	players      PlayerStore
	photos       photo.Store
	validator    auth.Validator
	authorizer   policy.Authorizer
	audit        audit.Recorder
	internalAuth *serviceauth.Middleware
	logger       *slog.Logger
}

// New creates a Server. A nil pinger makes readiness fail closed. A nil
// players store makes player endpoints return dependency_unavailable. A nil
// photo store makes photo endpoints return dependency_unavailable. A nil
// validator makes every /api/v1 request return 401.
func New(pinger Pinger, players PlayerStore, photos photo.Store, validator auth.Validator, auditRecorder audit.Recorder, internalAuth *serviceauth.Middleware, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	if internalAuth == nil {
		internalAuth = serviceauth.New(nil, logger)
	}

	return &Server{
		pinger:       pinger,
		players:      players,
		photos:       photos,
		validator:    validator,
		authorizer:   policy.New(),
		audit:        auditRecorder,
		internalAuth: internalAuth,
		logger:       logger,
	}
}

// Handler returns the HTTP handler with request ID and access logging.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /api/v1/players", s.handleListPlayers)
	mux.HandleFunc("POST /api/v1/players", s.handleCreatePlayer)
	mux.HandleFunc("GET /api/v1/players/{id}", s.handleGetPlayer)
	mux.HandleFunc("PUT /api/v1/players/{id}", s.handleUpdatePlayer)
	mux.HandleFunc("POST /api/v1/players/{id}/archive", s.handleArchivePlayer)
	mux.HandleFunc("GET /api/v1/players/{id}/photo", s.handleGetPlayerPhoto)
	mux.HandleFunc("PUT /api/v1/players/{id}/photo", s.handleUploadPlayerPhoto)
	mux.HandleFunc("DELETE /api/v1/players/{id}/photo", s.handleDeletePlayerPhoto)
	mux.Handle("GET /internal/v1/players/{id}/reference", s.internalAuth.Wrap(http.HandlerFunc(s.handlePlayerReference)))

	authenticated := (&auth.Middleware{
		Validator: s.validator,
		Logger:    s.logger,
	}).Wrap(mux)

	return s.withRequestID(s.logRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/") {
			authenticated.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	s.respond(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if s.pinger == nil {
		s.respond(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.pinger.Ping(ctx); err != nil {
		s.logger.Warn("readiness check failed", "error", err)
		s.respond(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}

	s.respond(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handlePlayerReference(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	reference, err := s.players.GetReference(ctx, id)
	if errors.Is(err, player.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Player not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("read player reference",
			"error", err,
			"request_id", requestIDFromContext(r.Context()),
		)
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	s.respond(w, http.StatusOK, map[string]any{
		"id":       reference.ID.String(),
		"archived": reference.Archived,
	})
}

func (s *Server) requirePermission(w http.ResponseWriter, r *http.Request, permission policy.Permission) bool {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok || s.authorizer.Require(principal, permission) != nil {
		s.respondError(w, r, http.StatusForbidden, "forbidden",
			"You do not have permission to do that.", nil)
		return false
	}
	return true
}

func (s *Server) requirePlayerRead(w http.ResponseWriter, r *http.Request, playerID uuid.UUID) bool {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok || !s.canReadPlayer(principal, playerID) {
		s.respondError(w, r, http.StatusForbidden, "forbidden",
			"You do not have permission to do that.", nil)
		return false
	}
	return true
}

func (s *Server) canReadPlayer(principal auth.Principal, playerID uuid.UUID) bool {
	if s.authorizer.Can(principal, policy.PlayerRead) {
		return true
	}
	return s.authorizer.Can(principal, policy.PlayerOwn) &&
		principal.PlayerID != nil &&
		*principal.PlayerID == playerID
}

func (s *Server) recordAudit(w http.ResponseWriter, r *http.Request, action, resourceType, resourceID string) bool {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok || s.audit == nil {
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return false
	}

	event := audit.Event{
		ActorSubject: principal.Subject,
		ActorRole:    principal.Role,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		RequestID:    requestIDFromContext(r.Context()),
		Outcome:      "success",
	}
	if err := s.audit.Record(r.Context(), event); err != nil {
		s.logger.Error("record audit event",
			"error", err,
			"action", action,
			"request_id", requestIDFromContext(r.Context()),
		)
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return false
	}
	return true
}

func (s *Server) respond(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		s.logger.Error("write response", "error", err)
	}
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	RequestID string        `json:"request_id,omitempty"`
	Details   []errorDetail `json:"details,omitempty"`
}

type errorDetail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

func (s *Server) respondError(w http.ResponseWriter, r *http.Request, status int, code, message string, details []errorDetail) {
	s.respond(w, status, errorEnvelope{
		Error: errorBody{
			Code:      code,
			Message:   message,
			RequestID: requestIDFromContext(r.Context()),
			Details:   details,
		},
	})
}

type requestIDKey struct{}

func requestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func newRequestID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(bytes)
}

func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}

	for _, char := range id {
		switch {
		case char >= 'a' && char <= 'z':
		case char >= 'A' && char <= 'Z':
		case char >= '0' && char <= '9':
		case char == '.', char == '_', char == '-':
		default:
			return false
		}
	}

	return true
}

func (s *Server) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validRequestID(id) {
			id = newRequestID()
		}

		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		s.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", requestIDFromContext(r.Context()),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status != 0 {
		return
	}
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(body)
}
