package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ridhomul/Bobola/services/match/internal/auth"
	"github.com/ridhomul/Bobola/services/match/internal/match"
)

func TestListMatchesRequiresReadPermission(t *testing.T) {
	store := &fakeMatchStore{list: match.ListResult{}}

	tests := []struct {
		name       string
		principal  auth.Principal
		wantStatus int
	}{
		{
			name:       "player can read matches",
			principal:  auth.Principal{Subject: "player", Role: "player"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown role is denied",
			principal:  auth.Principal{Subject: "unknown", Role: "unknown"},
			wantStatus: http.StatusForbidden,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestServerWithPrincipal(fakePinger{}, store, test.principal).Handler()
			recorder := httptest.NewRecorder()
			request := newAuthenticatedRequest(http.MethodGet, "/api/v1/matches", nil)

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus == http.StatusForbidden {
				assertMatchForbidden(t, recorder)
			}
		})
	}
}

func TestCreateMatchRequiresCreatePermission(t *testing.T) {
	store := &fakeMatchStore{created: testMatch()}

	scout := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "scout", Role: "scout"}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/matches", strings.NewReader(validMatchBody))
	scout.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("scout status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertMatchForbidden(t, recorder)

	coach := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "coach", Role: "coach"}).Handler()
	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodPost, "/api/v1/matches", strings.NewReader(validMatchBody))
	coach.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("coach status = %d, want 201; body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestUpdateMatchRequiresUpdatePermission(t *testing.T) {
	store := &fakeMatchStore{
		found:   testMatch(),
		updated: completedMatch(),
	}
	id := testMatch().ID
	body := `{
		"opponent": "Synthetic Opponent",
		"competition": "Synthetic League",
		"match_date": "2026-10-01",
		"home_away": "home",
		"match_status": "completed",
		"goals_for": 2,
		"goals_against": 1
	}`

	director := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "director", Role: "director"}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut, "/api/v1/matches/"+id.String(), strings.NewReader(body))
	director.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("director status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertMatchForbidden(t, recorder)

	coach := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "coach", Role: "coach"}).Handler()
	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodPut, "/api/v1/matches/"+id.String(), strings.NewReader(body))
	coach.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("coach status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
}

func assertMatchForbidden(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "forbidden" {
		t.Errorf("code = %q, want forbidden", body.Error.Code)
	}
}
