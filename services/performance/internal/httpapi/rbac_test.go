package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/performance/internal/auth"
	"github.com/ridhomul/Bobola/services/performance/internal/performance"
)

func testPerformance(playerID uuid.UUID) performance.Performance {
	return performance.Performance{
		ID:              uuid.New(),
		PlayerID:        playerID,
		MatchID:         uuid.New(),
		MatchDate:       time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		MinutesPlayed:   90,
		PassesAttempted: 10,
	}
}

func TestPerformancePlayerOwnList(t *testing.T) {
	ownID := uuid.New()
	otherID := uuid.New()
	var captured performance.ListFilter
	store := &mockStore{
		listFn: func(_ context.Context, filter performance.ListFilter) (performance.ListResult, error) {
			captured = filter
			return performance.ListResult{Performances: []performance.Performance{testPerformance(ownID)}, Total: 1}, nil
		},
	}
	principal := auth.Principal{Subject: "player", Role: "player", PlayerID: &ownID}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, principal).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/performances", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("own list status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	if captured.PlayerID == nil || *captured.PlayerID != ownID {
		t.Errorf("filter player_id = %v, want %s", captured.PlayerID, ownID)
	}

	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/performances?player_id="+otherID.String(), nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("other list status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertPerformanceForbidden(t, recorder)
}

func TestPerformancePlayerOwnGet(t *testing.T) {
	ownID := uuid.New()
	otherID := uuid.New()
	ownRecord := testPerformance(ownID)
	otherRecord := testPerformance(otherID)

	for _, test := range []struct {
		name       string
		record     performance.Performance
		wantStatus int
	}{
		{name: "own record", record: ownRecord, wantStatus: http.StatusOK},
		{name: "other record", record: otherRecord, wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &mockStore{
				getByIDFn: func(context.Context, uuid.UUID) (performance.Performance, error) {
					return test.record, nil
				},
			}
			principal := auth.Principal{Subject: "player", Role: "player", PlayerID: &ownID}
			handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, principal).Handler()
			recorder := httptest.NewRecorder()
			request := newAuthenticatedRequest(http.MethodGet, "/api/v1/performances/"+test.record.ID.String(), nil)

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus == http.StatusForbidden {
				assertPerformanceForbidden(t, recorder)
			}
		})
	}
}

func TestPerformanceCreateForbiddenForScout(t *testing.T) {
	store := &mockStore{}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject: "scout",
		Role:    "scout",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances",
		strings.NewReader(`{
			"player_id": "`+uuid.New().String()+`",
			"match_id": "`+uuid.New().String()+`",
			"minutes_played": 90,
			"goals": 0,
			"assists": 0,
			"passes_completed": 1,
			"passes_attempted": 1,
			"tackles": 0,
			"interceptions": 0,
			"clearances": 0
		}`))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertPerformanceForbidden(t, recorder)
}

func TestPerformanceSummaryOwnScope(t *testing.T) {
	ownID := uuid.New()
	otherID := uuid.New()
	store := &mockStore{
		summaryFn: func(_ context.Context, filter performance.SummaryFilter) (performance.SummaryResult, error) {
			return performance.SummaryResult{PlayerID: filter.PlayerID}, nil
		},
	}
	principal := auth.Principal{Subject: "player", Role: "player", PlayerID: &ownID}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, principal).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/performances/summary?player_id="+ownID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("own summary status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/performances/summary?player_id="+otherID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("other summary status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertPerformanceForbidden(t, recorder)
}

func assertPerformanceForbidden(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "forbidden" {
		t.Errorf("code = %q, want forbidden", body.Error.Code)
	}
}
