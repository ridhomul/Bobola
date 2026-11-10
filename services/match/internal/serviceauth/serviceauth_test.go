package serviceauth

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareAcceptsKnownCaller(t *testing.T) {
	middleware := New(map[string]string{"performance": "performance-token"}, nil)
	var caller string
	handler := middleware.Wrap(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		caller, _ = CallerFromContext(r.Context())
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/internal/v1/test", nil)
	request.Header.Set("Authorization", "Bearer performance-token")
	request.Header.Set("X-Request-ID", "req-internal")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if caller != "performance" {
		t.Fatalf("caller = %q, want performance", caller)
	}
}

func TestMiddlewareRejectsInvalidCallers(t *testing.T) {
	middleware := New(map[string]string{"medical": "medical-token"}, nil)
	tests := []struct {
		name   string
		header string
	}{
		{name: "missing", header: ""},
		{name: "wrong token", header: "Bearer wrong-token"},
		{name: "basic scheme", header: "Basic medical-token"},
		{name: "malformed", header: "Bearer medical-token extra"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := middleware.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Fatal("next handler was called")
			}))
			recorder := httptest.NewRecorder()
			recorder.Header().Set("X-Request-ID", "req-denied")
			request := httptest.NewRequest(http.MethodGet, "/internal/v1/test", nil)
			request.Header.Set("X-Request-ID", "req-denied")
			if test.header != "" {
				request.Header.Set("Authorization", test.header)
			}

			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", recorder.Code)
			}
			var body errorEnvelope
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Error.Code != "unauthenticated" || body.Error.RequestID != "req-denied" {
				t.Errorf("unexpected body: %+v", body)
			}
		})
	}
}

func TestMiddlewareDoesNotLogToken(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	middleware := New(map[string]string{"performance": "expected-token"}, logger)
	handler := middleware.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/internal/v1/test", nil)
	request.Header.Set("Authorization", "Bearer secret-wrong-token")

	handler.ServeHTTP(recorder, request)

	if strings.Contains(logs.String(), "secret-wrong-token") {
		t.Fatal("service token appeared in logs")
	}
}

func TestMiddlewareFailsClosedWithoutTokens(t *testing.T) {
	middleware := New(nil, nil)
	handler := middleware.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler was called")
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/internal/v1/test", nil)
	request.Header.Set("Authorization", "Bearer any-token")

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", recorder.Code)
	}
}
