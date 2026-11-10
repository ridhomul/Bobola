package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/contract/internal/auth"
	"github.com/ridhomul/Bobola/services/contract/internal/contract"
)

func TestContractListRecordsAuditEvent(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{
		listFn: func(context.Context, contract.ListFilter) (contract.ListResult, error) {
			return contract.ListResult{Contracts: []contract.Contract{testContractRecord(playerID)}, Total: 1}, nil
		},
	}
	recorder := &fakeAuditRecorder{}
	handler := New(nil, store, &mockValidator{}, fakeAuthValidator{}, recorder,
		slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", response.Code, response.Body.String())
	}
	if len(recorder.events) != 1 {
		t.Fatalf("events = %d, want 1", len(recorder.events))
	}
	event := recorder.events[0]
	if event.Action != "contract.list" || event.Outcome != "success" || event.ResourceType != "contract" {
		t.Errorf("unexpected event: %+v", event)
	}
}

func TestContractDenialRecordsAuditEvent(t *testing.T) {
	recorder := &fakeAuditRecorder{}
	handler := New(nil, &mockStore{}, &mockValidator{}, fakeAuthValidator{
		principal: &auth.Principal{Subject: "scout", Role: "scout"},
	}, recorder, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.Code)
	}
	if len(recorder.events) != 1 {
		t.Fatalf("events = %d, want 1", len(recorder.events))
	}
	event := recorder.events[0]
	if event.Action != "contract.list" || event.Outcome != "denied" {
		t.Errorf("unexpected event: %+v", event)
	}
}

func TestContractFailsClosedWhenAuditFails(t *testing.T) {
	recorder := &fakeAuditRecorder{err: errors.New("audit storage down")}
	handler := New(nil, &mockStore{
		listFn: func(context.Context, contract.ListFilter) (contract.ListResult, error) {
			return contract.ListResult{}, nil
		},
	}, &mockValidator{}, fakeAuthValidator{}, recorder,
		slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
}
