package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/match/internal/auth"
	"github.com/ridhomul/Bobola/services/match/internal/match"
	"github.com/ridhomul/Bobola/services/match/internal/serviceauth"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(context.Context) error {
	return f.err
}

type fakeMatchStore struct {
	reference    match.Reference
	referenceErr error

	created      match.Match
	createErr    error
	createdInput match.Match

	found  match.Match
	getErr error

	updated      match.Match
	updateErr    error
	updatedInput match.Match

	list       match.ListResult
	listErr    error
	listFilter match.ListFilter
}

func (f *fakeMatchStore) GetReference(context.Context, uuid.UUID) (match.Reference, error) {
	return f.reference, f.referenceErr
}

func (f *fakeMatchStore) Create(_ context.Context, input match.Match) (match.Match, error) {
	f.createdInput = input
	return f.created, f.createErr
}

func (f *fakeMatchStore) GetByID(context.Context, uuid.UUID) (match.Match, error) {
	return f.found, f.getErr
}

func (f *fakeMatchStore) Update(_ context.Context, input match.Match) (match.Match, error) {
	f.updatedInput = input
	return f.updated, f.updateErr
}

func (f *fakeMatchStore) List(_ context.Context, filter match.ListFilter) (match.ListResult, error) {
	f.listFilter = filter
	return f.list, f.listErr
}

type fakeAuthValidator struct {
	principal *auth.Principal
}

func (f fakeAuthValidator) Validate(context.Context, string) (auth.Principal, error) {
	if f.principal != nil {
		return *f.principal, nil
	}
	return auth.Principal{Subject: "user_test", Role: "admin"}, nil
}

func newAuthenticatedRequest(method, target string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, target, body)
	request.Header.Set("Authorization", "Bearer test-token")
	return request
}

func testServiceAuth() *serviceauth.Middleware {
	return serviceauth.New(map[string]string{"performance": "test-performance-token"}, nil)
}

func newInternalRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.Header.Set("Authorization", "Bearer test-performance-token")
	return request
}

func newTestServer(pinger Pinger, matches MatchStore) *Server {
	return New(pinger, matches, fakeAuthValidator{}, testServiceAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func newTestServerWithPrincipal(pinger Pinger, matches MatchStore, principal auth.Principal) *Server {
	return New(pinger, matches, fakeAuthValidator{principal: &principal}, testServiceAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

const contentTypeJSON = "application/json; charset=utf-8"

func TestHealth(t *testing.T) {
	handler := newTestServer(fakePinger{}, nil).Handler()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != contentTypeJSON {
		t.Errorf("Content-Type = %q, want %q", got, contentTypeJSON)
	}

	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestReady(t *testing.T) {
	tests := []struct {
		name       string
		pinger     Pinger
		wantStatus int
		wantBody   string
	}{
		{
			name:       "database reachable",
			pinger:     fakePinger{},
			wantStatus: http.StatusOK,
			wantBody:   "ready",
		},
		{
			name:       "database unreachable",
			pinger:     fakePinger{err: errors.New("connection refused")},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "unavailable",
		},
		{
			name:       "no pinger",
			pinger:     nil,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestServer(test.pinger, nil).Handler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/readyz", nil)

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			var body map[string]string
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body["status"] != test.wantBody {
				t.Errorf("status = %q, want %q", body["status"], test.wantBody)
			}
		})
	}
}

func TestMatchReference(t *testing.T) {
	id := uuid.MustParse("7c1d3e5f-2a4b-4c6d-8e0f-1a3b5c7d9e2f")
	matchDate := time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		reader     MatchStore
		wantStatus int
		wantCode   string
	}{
		{
			name:       "found match",
			reader:     &fakeMatchStore{reference: match.Reference{ID: id, MatchDate: matchDate}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing match",
			reader:     &fakeMatchStore{referenceErr: match.ErrNotFound},
			wantStatus: http.StatusNotFound,
			wantCode:   "not_found",
		},
		{
			name:       "reader unavailable",
			reader:     nil,
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "dependency_unavailable",
		},
		{
			name:       "repository failure",
			reader:     &fakeMatchStore{referenceErr: errors.New("database secret")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestServer(fakePinger{}, test.reader).Handler()
			recorder := httptest.NewRecorder()
			request := newInternalRequest(http.MethodGet,
				"/internal/v1/matches/"+id.String()+"/reference")
			request.Header.Set("X-Request-ID", "test-request-id")

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			raw := recorder.Body.String()

			if test.wantStatus == http.StatusOK {
				var body struct {
					ID        string `json:"id"`
					MatchDate string `json:"match_date"`
				}
				if err := json.NewDecoder(strings.NewReader(raw)).Decode(&body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.ID != id.String() {
					t.Errorf("id = %q, want %q", body.ID, id.String())
				}
				if body.MatchDate != "2026-08-10" {
					t.Errorf("match_date = %q, want 2026-08-10", body.MatchDate)
				}
				return
			}

			var body errorEnvelope
			if err := json.NewDecoder(strings.NewReader(raw)).Decode(&body); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if body.Error.Code != test.wantCode {
				t.Errorf("code = %q, want %q", body.Error.Code, test.wantCode)
			}
			if body.Error.RequestID != "test-request-id" {
				t.Errorf("request_id = %q, want test-request-id", body.Error.RequestID)
			}
			if test.name == "repository failure" && strings.Contains(raw, "database secret") {
				t.Error("response leaked the internal error")
			}
		})
	}
}

func TestMatchReferenceRejectsMalformedIDs(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakeMatchStore{}).Handler()

	for _, rawID := range []string{"not-a-uuid", "7C1D3E5F-2A4B-4C6D-8E0F-1A3B5C7D9E2F"} {
		t.Run(rawID, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := newInternalRequest(http.MethodGet,
				"/internal/v1/matches/"+rawID+"/reference")
			request.Header.Set("X-Request-ID", "test-request-id")

			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}

			var body errorEnvelope
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if body.Error.Code != "validation_error" {
				t.Errorf("code = %q, want validation_error", body.Error.Code)
			}
			if len(body.Error.Details) != 1 {
				t.Fatalf("details length = %d, want 1", len(body.Error.Details))
			}
			if body.Error.Details[0].Field != "id" || body.Error.Details[0].Reason != "invalid_format" {
				t.Errorf("detail = %+v, want id/invalid_format", body.Error.Details[0])
			}
		})
	}
}

func TestRequestIDHeaderIsPropagated(t *testing.T) {
	handler := newTestServer(fakePinger{}, nil).Handler()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	request.Header.Set("X-Request-ID", "test-request-id")

	handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("X-Request-ID"); got != "test-request-id" {
		t.Errorf("X-Request-ID = %q, want test-request-id", got)
	}
}

func TestRequestIDHeaderIsGenerated(t *testing.T) {
	handler := newTestServer(fakePinger{}, nil).Handler()

	for _, supplied := range []string{"", "invalid request id"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		if supplied != "" {
			request.Header.Set("X-Request-ID", supplied)
		}

		handler.ServeHTTP(recorder, request)

		got := recorder.Header().Get("X-Request-ID")
		if got == "" {
			t.Error("X-Request-ID is empty, want generated value")
		}
		if got == supplied {
			t.Errorf("X-Request-ID = %q, want a generated replacement", got)
		}
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	handler := newTestServer(fakePinger{}, nil).Handler()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/healthz", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}
