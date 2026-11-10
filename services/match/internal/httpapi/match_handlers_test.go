package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/match/internal/match"
)

func testMatch() match.Match {
	venue := "Synthetic Stadium"
	return match.Match{
		ID:          uuid.MustParse("7c1d3e5f-2a4b-4c6d-8e0f-1a3b5c7d9e2f"),
		Opponent:    "Synthetic Opponent",
		Competition: "Synthetic League",
		MatchDate:   time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		Venue:       &venue,
		HomeAway:    match.Home,
		Status:      match.StatusScheduled,
		CreatedAt:   time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC),
	}
}

func completedMatch() match.Match {
	goalsFor := 2
	goalsAgainst := 1
	value := testMatch()
	value.Status = match.StatusCompleted
	value.GoalsFor = &goalsFor
	value.GoalsAgainst = &goalsAgainst
	return value
}

const validMatchBody = `{
	"opponent": "  Synthetic   Opponent ",
	"competition": "Synthetic League",
	"match_date": "2026-10-01",
	"venue": "Synthetic Stadium",
	"home_away": "home"
}`

func TestCreateMatch(t *testing.T) {
	store := &fakeMatchStore{created: testMatch()}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/matches",
		strings.NewReader(validMatchBody))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if got := recorder.Header().Get("Location"); got != "/api/v1/matches/"+testMatch().ID.String() {
		t.Errorf("Location = %q", got)
	}
	if store.createdInput.Opponent != "Synthetic Opponent" {
		t.Errorf("opponent = %q, want normalized", store.createdInput.Opponent)
	}
	if store.createdInput.Status != match.StatusScheduled {
		t.Errorf("status = %q, want scheduled", store.createdInput.Status)
	}
}

func TestCreateMatchValidation(t *testing.T) {
	store := &fakeMatchStore{}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/matches", strings.NewReader(`{
		"opponent": "",
		"competition": "",
		"match_date": "2999-01-01",
		"home_away": "neutral",
		"match_status": "completed"
	}`))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "validation_error" {
		t.Errorf("code = %q", body.Error.Code)
	}
	if len(body.Error.Details) != 6 {
		t.Errorf("details length = %d, want 6: %+v", len(body.Error.Details), body.Error.Details)
	}
}

func TestListMatches(t *testing.T) {
	store := &fakeMatchStore{
		list: match.ListResult{Matches: []match.Match{testMatch()}, Total: 1},
	}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/matches?limit=10&offset=5&q=cup&match_status=completed&home_away=home&from=2026-01-01&to=2026-12-31&sort=-match_date",
		nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if store.listFilter.Limit != 10 || store.listFilter.Offset != 5 {
		t.Errorf("filter = %+v", store.listFilter)
	}
	if store.listFilter.Sort != "-match_date" {
		t.Errorf("sort = %q", store.listFilter.Sort)
	}
	if store.listFilter.From == nil || store.listFilter.To == nil {
		t.Errorf("date range not parsed: %+v", store.listFilter)
	}

	var body matchListResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Total != 1 || len(body.Items) != 1 {
		t.Errorf("body = %+v", body)
	}
}

func TestGetMatchNotFound(t *testing.T) {
	store := &fakeMatchStore{getErr: match.ErrNotFound}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/matches/"+testMatch().ID.String(), nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestUpdateMatchRejectsInvalidTransition(t *testing.T) {
	current := testMatch()
	current.Status = match.StatusCancelled
	store := &fakeMatchStore{found: current}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut,
		"/api/v1/matches/"+testMatch().ID.String(),
		strings.NewReader(validMatchBody))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusConflict)
	}

	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "conflict" {
		t.Errorf("code = %q", body.Error.Code)
	}
	if len(body.Error.Details) != 1 ||
		body.Error.Details[0].Field != "match_status" ||
		body.Error.Details[0].Reason != "invalid_transition" {
		t.Errorf("details = %+v", body.Error.Details)
	}
}

func TestUpdateMatchAllowsCompletion(t *testing.T) {
	store := &fakeMatchStore{
		found:   testMatch(),
		updated: completedMatch(),
	}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut,
		"/api/v1/matches/"+testMatch().ID.String(),
		strings.NewReader(`{
			"opponent": "Synthetic Opponent",
			"competition": "Synthetic League",
			"match_date": "2026-10-01",
			"home_away": "home",
			"match_status": "completed",
			"goals_for": 2,
			"goals_against": 1
		}`))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if store.updatedInput.Status != match.StatusCompleted {
		t.Errorf("status = %q, want completed", store.updatedInput.Status)
	}
}

func TestListMatchesRejectsUnknownQuery(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakeMatchStore{}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/matches?bogus=1", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestMatchRequestRejectsUnknownFields(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakeMatchStore{}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/matches",
		strings.NewReader(`{"opponent":"X","unknown":true}`))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
