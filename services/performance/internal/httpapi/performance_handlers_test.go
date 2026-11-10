package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/performance/internal/auth"
	"github.com/ridhomul/Bobola/services/performance/internal/performance"
	"github.com/ridhomul/Bobola/services/performance/internal/reference"
)

type mockStore struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (performance.Performance, error)
	createFn  func(ctx context.Context, p performance.Performance) (performance.Performance, error)
	listFn    func(ctx context.Context, filter performance.ListFilter) (performance.ListResult, error)
	summaryFn func(ctx context.Context, filter performance.SummaryFilter) (performance.SummaryResult, error)
}

func (m *mockStore) GetByID(ctx context.Context, id uuid.UUID) (performance.Performance, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return performance.Performance{}, performance.ErrNotFound
}

func (m *mockStore) Create(ctx context.Context, p performance.Performance) (performance.Performance, error) {
	if m.createFn != nil {
		return m.createFn(ctx, p)
	}
	return p, nil
}

func (m *mockStore) List(ctx context.Context, filter performance.ListFilter) (performance.ListResult, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return performance.ListResult{}, nil
}

func (m *mockStore) Summary(ctx context.Context, filter performance.SummaryFilter) (performance.SummaryResult, error) {
	if m.summaryFn != nil {
		return m.summaryFn(ctx, filter)
	}
	return performance.SummaryResult{PlayerID: filter.PlayerID}, nil
}

type mockValidator struct {
	validatePlayerFn func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error)
	validateMatchFn  func(ctx context.Context, id uuid.UUID) (reference.MatchReference, error)
}

func (m *mockValidator) ValidatePlayer(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
	if m.validatePlayerFn != nil {
		return m.validatePlayerFn(ctx, id)
	}
	return reference.PlayerReference{ID: id, Archived: false}, nil
}

func (m *mockValidator) ValidateMatch(ctx context.Context, id uuid.UUID) (reference.MatchReference, error) {
	if m.validateMatchFn != nil {
		return m.validateMatchFn(ctx, id)
	}
	now := time.Now().UTC()
	return reference.MatchReference{ID: id, MatchDate: &now}, nil
}

func newHandlerTestServer(store Store, validator reference.Validator) *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(nil, store, validator, fakeAuthValidator{}, logger)
}

func newHandlerTestServerWithPrincipal(store Store, validator reference.Validator, principal auth.Principal) *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(nil, store, validator, fakeAuthValidator{principal: &principal}, logger)
}

func TestHandleCreatePerformance_Success(t *testing.T) {
	playerID := uuid.New()
	matchID := uuid.New()
	matchDate := time.Date(2026, time.August, 10, 0, 0, 0, 0, time.UTC)

	store := &mockStore{
		createFn: func(ctx context.Context, p performance.Performance) (performance.Performance, error) {
			p.ID = uuid.New()
			p.CreatedAt = time.Now().UTC()
			p.UpdatedAt = time.Now().UTC()
			return p, nil
		},
	}
	val := &mockValidator{
		validateMatchFn: func(context.Context, uuid.UUID) (reference.MatchReference, error) {
			return reference.MatchReference{ID: matchID, MatchDate: &matchDate}, nil
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":        playerID.String(),
		"match_id":         matchID.String(),
		"minutes_played":   90,
		"goals":            2,
		"assists":          1,
		"passes_completed": 40,
		"passes_attempted": 50,
		"key_passes":       3,
		"tackles":          4,
		"interceptions":    2,
		"clearances":       1,
	}
	raw, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances", bytes.NewReader(raw))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	loc := rec.Header().Get("Location")
	if loc == "" || !bytes.Contains([]byte(loc), []byte("/api/v1/performances/")) {
		t.Errorf("expected Location header with /api/v1/performances/<id>, got %q", loc)
	}

	var resp performanceResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Goals != 2 || resp.Assists != 1 || resp.PassAccuracyPercentage != 80.0 {
		t.Errorf("unexpected response content: %+v", resp)
	}
	if resp.MatchDate != "2026-08-10" {
		t.Errorf("match_date = %q, want reference match date 2026-08-10", resp.MatchDate)
	}
}

func TestHandleCreatePerformance_PlayerNotFound(t *testing.T) {
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{}, reference.ErrNotFound
		},
	}
	srv := newHandlerTestServer(&mockStore{}, val)

	body := map[string]any{
		"player_id":        uuid.New().String(),
		"match_id":         uuid.New().String(),
		"minutes_played":   90,
		"goals":            0,
		"assists":          0,
		"passes_completed": 10,
		"passes_attempted": 10,
		"tackles":          1,
		"interceptions":    1,
		"clearances":       1,
	}
	raw, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances", bytes.NewReader(raw))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", rec.Code, rec.Body.String())
	}

	var errResp errorEnvelope
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error.Code != "validation_error" {
		t.Errorf("expected validation_error code, got %s", errResp.Error.Code)
	}
	if len(errResp.Error.Details) == 0 || errResp.Error.Details[0].Reason != "not_found" {
		t.Errorf("expected detail reason not_found, got %+v", errResp.Error.Details)
	}
}

func TestHandleCreatePerformance_PlayerArchived(t *testing.T) {
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{ID: id, Archived: true}, reference.ErrArchived
		},
	}
	srv := newHandlerTestServer(&mockStore{}, val)

	body := map[string]any{
		"player_id":        uuid.New().String(),
		"match_id":         uuid.New().String(),
		"minutes_played":   90,
		"goals":            0,
		"assists":          0,
		"passes_completed": 10,
		"passes_attempted": 10,
		"tackles":          1,
		"interceptions":    1,
		"clearances":       1,
	}
	raw, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances", bytes.NewReader(raw))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", rec.Code, rec.Body.String())
	}

	var errResp errorEnvelope
	json.NewDecoder(rec.Body).Decode(&errResp)
	if len(errResp.Error.Details) == 0 || errResp.Error.Details[0].Reason != "archived" {
		t.Errorf("expected detail reason archived, got %+v", errResp.Error.Details)
	}
}

func TestHandleCreatePerformance_ReferenceUnavailable(t *testing.T) {
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{}, reference.ErrUnavailable
		},
	}
	srv := newHandlerTestServer(&mockStore{}, val)

	body := map[string]any{
		"player_id":        uuid.New().String(),
		"match_id":         uuid.New().String(),
		"minutes_played":   90,
		"goals":            0,
		"assists":          0,
		"passes_completed": 10,
		"passes_attempted": 10,
		"tackles":          1,
		"interceptions":    1,
		"clearances":       1,
	}
	raw, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances", bytes.NewReader(raw))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 Service Unavailable, got %d: %s", rec.Code, rec.Body.String())
	}

	var errResp errorEnvelope
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error.Code != "dependency_unavailable" {
		t.Errorf("expected dependency_unavailable code, got %s", errResp.Error.Code)
	}
}

func TestHandleCreatePerformance_DuplicateMatch(t *testing.T) {
	store := &mockStore{
		createFn: func(ctx context.Context, p performance.Performance) (performance.Performance, error) {
			return performance.Performance{}, performance.ErrDuplicateMatch
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	body := map[string]any{
		"player_id":        uuid.New().String(),
		"match_id":         uuid.New().String(),
		"minutes_played":   90,
		"goals":            0,
		"assists":          0,
		"passes_completed": 10,
		"passes_attempted": 10,
		"tackles":          1,
		"interceptions":    1,
		"clearances":       1,
	}
	raw, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/performances", bytes.NewReader(raw))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d: %s", rec.Code, rec.Body.String())
	}

	var errResp errorEnvelope
	json.NewDecoder(rec.Body).Decode(&errResp)
	if errResp.Error.Code != "conflict" {
		t.Errorf("expected conflict code, got %s", errResp.Error.Code)
	}
}

func TestHandleGetPerformance_NotFound(t *testing.T) {
	store := &mockStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (performance.Performance, error) {
			return performance.Performance{}, performance.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, nil)

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/performances/"+uuid.New().String(), nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleSummaryPerformances_Success(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{
		summaryFn: func(ctx context.Context, filter performance.SummaryFilter) (performance.SummaryResult, error) {
			return performance.SummaryResult{
				PlayerID:               filter.PlayerID,
				MatchesPlayed:          5,
				TotalMinutesPlayed:     450,
				TotalGoals:             3,
				TotalAssists:           2,
				TotalPassesCompleted:   180,
				TotalPassesAttempted:   200,
				PassAccuracyPercentage: 90.0,
			}, nil
		},
	}
	srv := newHandlerTestServer(store, nil)

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/performances/summary?player_id="+playerID.String(), nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var summary performanceSummaryResponse
	if err := json.NewDecoder(rec.Body).Decode(&summary); err != nil {
		t.Fatalf("decode summary response: %v", err)
	}

	if summary.PlayerID != playerID.String() || summary.MatchesPlayed != 5 || summary.TotalGoals != 3 || summary.PassAccuracyPercentage != 90.0 {
		t.Errorf("unexpected summary result: %+v", summary)
	}
}
