package auth

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// Middleware authenticates a request before calling the next handler.
type Middleware struct {
	Validator Validator
	Logger    *slog.Logger
}

// Wrap returns a handler that requires a valid bearer token.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			m.deny(w, r, "missing or malformed bearer token", nil)
			return
		}
		if m.Validator == nil {
			m.deny(w, r, "token validator is not configured", nil)
			return
		}

		principal, err := m.Validator.Validate(r.Context(), token)
		if err != nil {
			m.deny(w, r, "token validation failed", err)
			return
		}

		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
	})
}

func (m *Middleware) deny(w http.ResponseWriter, r *http.Request, reason string, cause error) {
	if m.Logger != nil {
		attrs := []any{
			"reason", reason,
			"request_id", w.Header().Get("X-Request-ID"),
		}
		if cause != nil {
			attrs = append(attrs, "error", cause)
		}
		m.Logger.Warn("authentication failed", attrs...)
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
