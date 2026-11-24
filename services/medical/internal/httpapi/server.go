package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/medical/internal/audit"
	"github.com/ridhomul/Bobola/services/medical/internal/auth"
	"github.com/ridhomul/Bobola/services/medical/internal/medical"
	"github.com/ridhomul/Bobola/services/medical/internal/policy"
	"github.com/ridhomul/Bobola/services/medical/internal/reference"
)

// Pinger is the readiness dependency used by the service.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Store reads and writes medical records.
type Store interface {
	GetByID(ctx context.Context, id uuid.UUID) (medical.MedicalRecord, error)
	Create(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error)
	Update(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error)
	List(ctx context.Context, filter medical.ListFilter) (medical.ListResult, error)
}

// Server exposes the service's HTTP endpoints.
type Server struct {
	pinger     Pinger
	store      Store
	validator  reference.Validator
	authn      auth.Validator
	authorizer policy.Authorizer
	audit      audit.Recorder
	logger     *slog.Logger
}

// New creates a Server instance.
func New(pinger Pinger, store Store, validator reference.Validator, authn auth.Validator, auditRecorder audit.Recorder, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		pinger:     pinger,
		store:      store,
		validator:  validator,
		authn:      authn,
		authorizer: policy.New(),
		audit:      auditRecorder,
		logger:     logger,
	}
}

// Handler returns the HTTP handler with request ID and access logging.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("POST /api/v1/medical", s.handleCreateMedicalRecord)
	mux.HandleFunc("GET /api/v1/medical/{id}", s.handleGetMedicalRecord)
	mux.HandleFunc("PUT /api/v1/medical/{id}", s.handleUpdateMedicalRecord)
	mux.HandleFunc("GET /api/v1/medical", s.handleListMedicalRecords)

	authenticated := (&auth.Middleware{
		Validator: s.authn,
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

func (s *Server) requirePermission(w http.ResponseWriter, r *http.Request, permission policy.Permission) bool {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok || s.authorizer.Require(principal, permission) != nil {
		s.forbidden(w, r, string(permission), r.PathValue("id"))
		return false
	}
	return true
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

func (s *Server) forbidden(w http.ResponseWriter, r *http.Request, action, resourceID string) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	if s.audit != nil {
		event := audit.Event{
			ActorSubject: principal.Subject,
			ActorRole:    principal.Role,
			Action:       action,
			ResourceType: "medical_record",
			ResourceID:   resourceID,
			RequestID:    requestIDFromContext(r.Context()),
			Outcome:      "denied",
		}
		if err := s.audit.Record(r.Context(), event); err != nil {
			s.logger.Error("record denied audit event",
				"error", err,
				"action", action,
				"request_id", requestIDFromContext(r.Context()),
			)
		}
	}
	s.respondError(w, r, http.StatusForbidden, "forbidden",
		"You do not have permission to do that.", nil)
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
		wrapped := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		s.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.status,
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
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
