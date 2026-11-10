// Package serviceauth authenticates service-to-service requests.
package serviceauth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

// ErrUnauthenticated is returned when a service token is missing or invalid.
var ErrUnauthenticated = errors.New("unauthenticated")

type callerKey struct{}

// WithCaller stores the authenticated caller name in the request context.
func WithCaller(ctx context.Context, caller string) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

// CallerFromContext returns the authenticated caller name.
func CallerFromContext(ctx context.Context) (string, bool) {
	caller, ok := ctx.Value(callerKey{}).(string)
	return caller, ok
}

// Middleware validates per-caller service tokens.
type Middleware struct {
	tokens map[string]string
	logger *slog.Logger
}

// New creates a service-auth middleware. An empty token map fails closed.
func New(tokens map[string]string, logger *slog.Logger) *Middleware {
	copied := make(map[string]string, len(tokens))
	for caller, token := range tokens {
		if caller != "" && token != "" {
			copied[caller] = token
		}
	}
	return &Middleware{tokens: copied, logger: logger}
}

// Wrap requires a valid service token before calling next.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			m.deny(w, r, "missing or malformed service token")
			return
		}

		caller, ok := m.callerFor(token)
		if !ok {
			m.deny(w, r, "unknown service token")
			return
		}

		next.ServeHTTP(w, r.WithContext(WithCaller(r.Context(), caller)))
	})
}

func (m *Middleware) callerFor(token string) (string, bool) {
	for caller, expected := range m.tokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1 {
			return caller, true
		}
	}
	return "", false
}

func (m *Middleware) deny(w http.ResponseWriter, r *http.Request, reason string) {
	if m.logger != nil {
		m.logger.Warn("service authentication failed",
			"reason", reason,
			"request_id", w.Header().Get("X-Request-ID"),
		)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(errorEnvelope{
		Error: errorBody{
			Code:      "unauthenticated",
			Message:   "Authentication required",
			RequestID: w.Header().Get("X-Request-ID"),
		},
	})
}

func bearerToken(r *http.Request) (string, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}
	scheme, token, ok := strings.Cut(strings.TrimSpace(values[0]), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return "", false
	}
	return token, true
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}
