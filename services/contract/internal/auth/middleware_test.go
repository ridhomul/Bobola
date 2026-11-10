package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeValidator struct {
	principal Principal
	err       error
}

func (f fakeValidator) Validate(context.Context, string) (Principal, error) {
	return f.principal, f.err
}

func TestMiddlewareRejectsMissingToken(t *testing.T) {
	handler := (&Middleware{Validator: fakeValidator{}}).Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler was called")
	}))
	recorder := httptest.NewRecorder()
	recorder.Header().Set("X-Request-ID", "req-1")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	request.Header.Set("X-Request-ID", "req-1")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}

	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "unauthenticated" {
		t.Errorf("code = %q, want unauthenticated", body.Error.Code)
	}
	if body.Error.RequestID != "req-1" {
		t.Errorf("request_id = %q, want req-1", body.Error.RequestID)
	}
}

func TestMiddlewareRejectsMalformedHeader(t *testing.T) {
	requests := []string{"", "Basic abc", "Bearer", "Bearer  ", "Bearer a b"}

	for _, header := range requests {
		t.Run(header, func(t *testing.T) {
			handler := (&Middleware{Validator: fakeValidator{}}).Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Fatal("next handler was called")
			}))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
			if header != "" {
				request.Header.Set("Authorization", header)
			}

			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestMiddlewareStoresPrincipal(t *testing.T) {
	playerID := uuid.New()
	validator := fakeValidator{principal: Principal{
		Subject:  "user_test",
		Role:     "player",
		PlayerID: &playerID,
	}}

	var got Principal
	var ok bool
	handler := (&Middleware{Validator: validator}).Wrap(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got, ok = PrincipalFromContext(r.Context())
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	request.Header.Set("Authorization", "Bearer valid-token")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !ok {
		t.Fatal("principal is missing from context")
	}
	if got.Subject != "user_test" || got.Role != "player" {
		t.Errorf("principal = %+v", got)
	}
	if got.PlayerID == nil || *got.PlayerID != playerID {
		t.Errorf("player id = %v, want %s", got.PlayerID, playerID)
	}
}

func TestMiddlewareRejectsValidatorFailure(t *testing.T) {
	handler := (&Middleware{Validator: fakeValidator{err: errors.New("expired")}}).Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler was called")
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	request.Header.Set("Authorization", "Bearer expired-token")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestMiddlewareFailsClosedWithoutValidator(t *testing.T) {
	handler := (&Middleware{}).Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler was called")
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	request.Header.Set("Authorization", "Bearer token")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestMiddlewareDoesNotLogToken(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	handler := (&Middleware{
		Validator: fakeValidator{err: errors.New("rejected")},
		Logger:    logger,
	}).Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	recorder := httptest.NewRecorder()
	recorder.Header().Set("X-Request-ID", "req-2")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	request.Header.Set("Authorization", "Bearer super-secret-token")
	request.Header.Set("X-Request-ID", "req-2")

	handler.ServeHTTP(recorder, request)

	if strings.Contains(logs.String(), "super-secret-token") {
		t.Fatal("token appeared in logs")
	}
	if !strings.Contains(logs.String(), "req-2") {
		t.Error("request id is missing from logs")
	}
}
