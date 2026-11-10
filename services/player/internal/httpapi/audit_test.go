package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreatePlayerRecordsAuditEvent(t *testing.T) {
	store := &fakePlayerStore{created: testPlayer()}
	recorder := &fakeAuditRecorder{}
	handler := New(fakePinger{}, store, nil, fakeAuthValidator{}, recorder, testServiceAuth(),
		slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	recorderRequest := newAuthenticatedRequest(http.MethodPost, "/api/v1/players",
		strings.NewReader(validPlayerBody))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, recorderRequest)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body=%s", response.Code, response.Body.String())
	}
	if len(recorder.events) != 1 {
		t.Fatalf("events = %d, want 1", len(recorder.events))
	}
	event := recorder.events[0]
	if event.Action != "player.create" || event.ResourceType != "player" || event.Outcome != "success" {
		t.Errorf("unexpected event: %+v", event)
	}
	if event.ActorSubject != "user_test" || event.ActorRole != "admin" {
		t.Errorf("unexpected actor: %+v", event)
	}
	if event.ResourceID != testPlayer().ID.String() {
		t.Errorf("resource id = %q", event.ResourceID)
	}
}

func TestCreatePlayerFailsClosedWhenAuditFails(t *testing.T) {
	store := &fakePlayerStore{created: testPlayer()}
	recorder := &fakeAuditRecorder{err: errors.New("audit storage down")}
	handler := New(fakePinger{}, store, nil, fakeAuthValidator{}, recorder, testServiceAuth(),
		slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players",
		strings.NewReader(validPlayerBody))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
}

func TestPlayerReadDoesNotRequireAudit(t *testing.T) {
	store := &fakePlayerStore{found: testPlayer()}
	handler := New(fakePinger{}, store, nil, fakeAuthValidator{}, &fakeAuditRecorder{}, testServiceAuth(),
		slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/players/"+testPlayer().ID.String(), nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
}
