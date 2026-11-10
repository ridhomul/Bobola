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

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/audit"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
	"github.com/ridhomul/Bobola/services/player/internal/player"
	"github.com/ridhomul/Bobola/services/player/internal/serviceauth"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(context.Context) error {
	return f.err
}

type fakePlayerStore struct {
	reference    player.Reference
	referenceErr error

	created      player.Player
	createErr    error
	createdInput player.Player

	found  player.Player
	getErr error

	updated      player.Player
	updateErr    error
	updatedInput player.Player

	archived   player.Player
	archiveErr error

	photoPlayer   player.Player
	photoErr      error
	clearedPlayer player.Player
	clearErr      error

	list       player.ListResult
	listErr    error
	listFilter player.ListFilter
}

func (f *fakePlayerStore) GetReference(context.Context, uuid.UUID) (player.Reference, error) {
	return f.reference, f.referenceErr
}

func (f *fakePlayerStore) Create(_ context.Context, input player.Player) (player.Player, error) {
	f.createdInput = input
	return f.created, f.createErr
}

func (f *fakePlayerStore) GetByID(context.Context, uuid.UUID) (player.Player, error) {
	return f.found, f.getErr
}

func (f *fakePlayerStore) Update(_ context.Context, input player.Player) (player.Player, error) {
	f.updatedInput = input
	return f.updated, f.updateErr
}

func (f *fakePlayerStore) Archive(context.Context, uuid.UUID) (player.Player, error) {
	return f.archived, f.archiveErr
}

func (f *fakePlayerStore) SetProfilePhoto(_ context.Context, _ uuid.UUID, path string) (player.Player, error) {
	return f.photoPlayer, f.photoErr
}

func (f *fakePlayerStore) ClearProfilePhoto(context.Context, uuid.UUID) (player.Player, error) {
	return f.clearedPlayer, f.clearErr
}

func (f *fakePlayerStore) List(_ context.Context, filter player.ListFilter) (player.ListResult, error) {
	f.listFilter = filter
	return f.list, f.listErr
}

type fakeAuditRecorder struct {
	events []audit.Event
	err    error
}

func (f *fakeAuditRecorder) Record(_ context.Context, event audit.Event) error {
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, event)
	return nil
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

func testServiceAuth() *serviceauth.Middleware {
	return serviceauth.New(map[string]string{
		"performance": "test-performance-token",
		"medical":     "test-medical-token",
		"contract":    "test-contract-token",
	}, nil)
}

func newTestServer(pinger Pinger, players PlayerStore) *Server {
	return New(pinger, players, nil, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func newTestServerWithPrincipal(pinger Pinger, players PlayerStore, principal auth.Principal) *Server {
	return New(pinger, players, nil, fakeAuthValidator{principal: &principal}, &fakeAuditRecorder{}, testServiceAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func newAuthenticatedRequest(method, target string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, target, body)
	request.Header.Set("Authorization", "Bearer test-token")
	return request
}

func newInternalRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	request.Header.Set("Authorization", "Bearer test-performance-token")
	return request
}

const contentTypeJSON = "application/json; charset=utf-8"

func TestProtectedAPIRouteRequiresAuthentication(t *testing.T) {
	handler := New(fakePinger{}, &fakePlayerStore{
		list: player.ListResult{},
	}, nil, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/players", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}

	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/players", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("authenticated status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
}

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

func TestPlayerReference(t *testing.T) {
	id := uuid.MustParse("5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b")

	tests := []struct {
		name       string
		reader     PlayerStore
		wantStatus int
		wantCode   string
	}{
		{
			name:       "active player",
			reader:     &fakePlayerStore{reference: player.Reference{ID: id, Archived: false}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "archived player",
			reader:     &fakePlayerStore{reference: player.Reference{ID: id, Archived: true}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing player",
			reader:     &fakePlayerStore{referenceErr: player.ErrNotFound},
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
			reader:     &fakePlayerStore{referenceErr: errors.New("database secret")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestServer(fakePinger{}, test.reader).Handler()
			recorder := httptest.NewRecorder()
			request := newInternalRequest(http.MethodGet,
				"/internal/v1/players/"+id.String()+"/reference")
			request.Header.Set("X-Request-ID", "test-request-id")

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}

			raw := recorder.Body.String()

			if test.wantStatus == http.StatusOK {
				var body struct {
					ID       string `json:"id"`
					Archived bool   `json:"archived"`
				}
				if err := json.NewDecoder(strings.NewReader(raw)).Decode(&body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.ID != id.String() {
					t.Errorf("id = %q, want %q", body.ID, id.String())
				}
				wantArchived := test.name == "archived player"
				if body.Archived != wantArchived {
					t.Errorf("archived = %v, want %v", body.Archived, wantArchived)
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

func TestPlayerReferenceRejectsMalformedIDs(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakePlayerStore{}).Handler()

	for _, rawID := range []string{"not-a-uuid", "5B0E2F9A-3C4D-4E5F-8A9B-0C1D2E3F4A5B"} {
		t.Run(rawID, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := newInternalRequest(http.MethodGet,
				"/internal/v1/players/"+rawID+"/reference")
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
