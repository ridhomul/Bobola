package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/player"
)

func testPlayer() player.Player {
	height := 175
	weight := 70.5
	jersey := 8

	return player.Player{
		ID:                uuid.MustParse("5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b"),
		FullName:          "Synthetic Player",
		DateOfBirth:       time.Date(2000, 1, 15, 0, 0, 0, 0, time.UTC),
		Nationality:       "ID",
		Position:          player.PositionForward,
		DominantFoot:      player.FootRight,
		HeightCM:          &height,
		WeightKG:          &weight,
		JerseyNumber:      &jersey,
		CurrentClubStatus: player.StatusActive,
		CreatedAt:         time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC),
		UpdatedAt:         time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC),
	}
}

const validPlayerBody = `{
	"full_name": "  Synthetic   Player ",
	"date_of_birth": "2000-01-15",
	"nationality": "ID",
	"position": "forward",
	"dominant_foot": "right",
	"height_cm": 175,
	"weight_kg": 70.5,
	"jersey_number": 8
}`

func TestCreatePlayer(t *testing.T) {
	store := &fakePlayerStore{created: testPlayer()}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players",
		strings.NewReader(validPlayerBody))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if got := recorder.Header().Get("Location"); got != "/api/v1/players/"+testPlayer().ID.String() {
		t.Errorf("Location = %q", got)
	}
	if store.createdInput.FullName != "Synthetic Player" {
		t.Errorf("full name = %q, want normalized", store.createdInput.FullName)
	}
	if store.createdInput.CurrentClubStatus != player.StatusActive {
		t.Errorf("status = %q, want active", store.createdInput.CurrentClubStatus)
	}

	var body playerResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.ID != testPlayer().ID.String() {
		t.Errorf("id = %q", body.ID)
	}
	if body.DateOfBirth != "2000-01-15" {
		t.Errorf("date_of_birth = %q", body.DateOfBirth)
	}
}

func TestCreatePlayerValidation(t *testing.T) {
	store := &fakePlayerStore{}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players", strings.NewReader(`{
		"full_name": "",
		"date_of_birth": "2999-01-01",
		"nationality": "id",
		"position": "striker",
		"dominant_foot": "up"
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
	if len(body.Error.Details) != 5 {
		t.Errorf("details length = %d, want 5: %+v", len(body.Error.Details), body.Error.Details)
	}
}

func TestListPlayers(t *testing.T) {
	store := &fakePlayerStore{
		list: player.ListResult{Players: []player.Player{testPlayer()}, Total: 1},
	}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/players?limit=10&offset=5&q=test&position=forward&current_club_status=active&archived=all&sort=-full_name",
		nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if store.listFilter.Limit != 10 || store.listFilter.Offset != 5 {
		t.Errorf("filter = %+v", store.listFilter)
	}
	if store.listFilter.Query != "test" {
		t.Errorf("query = %q", store.listFilter.Query)
	}
	if store.listFilter.Sort != "-full_name" {
		t.Errorf("sort = %q", store.listFilter.Sort)
	}
	if store.listFilter.Archived != "all" {
		t.Errorf("archived = %q", store.listFilter.Archived)
	}

	var body playerListResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Total != 1 || len(body.Items) != 1 {
		t.Errorf("body = %+v", body)
	}
	if body.Limit != 10 || body.Offset != 5 {
		t.Errorf("page = %d/%d", body.Limit, body.Offset)
	}
}

func TestListPlayersRejectsUnknownQuery(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakePlayerStore{}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/players?bogus=1", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestGetPlayerNotFound(t *testing.T) {
	store := &fakePlayerStore{getErr: player.ErrNotFound}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet,
		"/api/v1/players/"+testPlayer().ID.String(), nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestUpdatePlayerJerseyConflict(t *testing.T) {
	store := &fakePlayerStore{updateErr: player.ErrJerseyConflict}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut,
		"/api/v1/players/"+testPlayer().ID.String(),
		strings.NewReader(validPlayerBody))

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
	if len(body.Error.Details) != 1 || body.Error.Details[0].Field != "jersey_number" {
		t.Errorf("details = %+v", body.Error.Details)
	}
}

func TestArchivePlayer(t *testing.T) {
	store := &fakePlayerStore{archived: testPlayer()}
	handler := newTestServer(fakePinger{}, store).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost,
		"/api/v1/players/"+testPlayer().ID.String()+"/archive", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("body length = %d, want 0", recorder.Body.Len())
	}
}

func TestPlayerRequestRejectsUnknownFields(t *testing.T) {
	handler := newTestServer(fakePinger{}, &fakePlayerStore{}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players",
		strings.NewReader(`{"full_name":"X","unknown":true}`))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
