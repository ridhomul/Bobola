package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
	"github.com/ridhomul/Bobola/services/player/internal/player"
)

func TestListPlayersRequiresReadPermission(t *testing.T) {
	store := &fakePlayerStore{list: player.ListResult{}}
	playerID := uuid.New()

	tests := []struct {
		name       string
		principal  auth.Principal
		wantStatus int
	}{
		{
			name:       "player cannot list",
			principal:  auth.Principal{Subject: "player", Role: "player", PlayerID: &playerID},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "scout can list",
			principal:  auth.Principal{Subject: "scout", Role: "scout"},
			wantStatus: http.StatusOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestServerWithPrincipal(fakePinger{}, store, test.principal).Handler()
			recorder := httptest.NewRecorder()
			request := newAuthenticatedRequest(http.MethodGet, "/api/v1/players", nil)

			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus == http.StatusForbidden {
				assertForbidden(t, recorder)
			}
		})
	}
}

func TestPlayerCanReadOwnRecordOnly(t *testing.T) {
	ownID := testPlayer().ID
	otherID := uuid.New()
	store := &fakePlayerStore{found: testPlayer()}
	principal := auth.Principal{Subject: "player", Role: "player", PlayerID: &ownID}
	handler := newTestServerWithPrincipal(fakePinger{}, store, principal).Handler()

	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/players/"+ownID.String(), nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("own record status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/players/"+otherID.String(), nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("other record status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertForbidden(t, recorder)
}

func TestArchivePlayerRequiresAdmin(t *testing.T) {
	id := testPlayer().ID
	store := &fakePlayerStore{archived: testPlayer()}

	coach := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "coach", Role: "coach"}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players/"+id.String()+"/archive", nil)
	coach.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("coach status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertForbidden(t, recorder)

	admin := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "admin", Role: "admin"}).Handler()
	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodPost, "/api/v1/players/"+id.String()+"/archive", nil)
	admin.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("admin status = %d, want 204; body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestCreatePlayerForbiddenForScout(t *testing.T) {
	store := &fakePlayerStore{created: testPlayer()}
	handler := newTestServerWithPrincipal(fakePinger{}, store, auth.Principal{Subject: "scout", Role: "scout"}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/players", strings.NewReader(validPlayerBody))

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertForbidden(t, recorder)
	if store.createdInput.ID != uuid.Nil {
		t.Error("store was called despite forbidden request")
	}
}

func TestPhotoUploadForbiddenForPlayerRole(t *testing.T) {
	id := testPlayer().ID
	players := &fakePlayerStore{found: testPlayer()}
	handler := New(fakePinger{}, players, &fakePhotoStore{}, fakeAuthValidator{
		principal: &auth.Principal{Subject: "player", Role: "player", PlayerID: &id},
	}, &fakeAuditRecorder{}, testServiceAuth(), discardLogger()).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPut, "/api/v1/players/"+id.String()+"/photo", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertForbidden(t, recorder)
}

func assertForbidden(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "forbidden" {
		t.Errorf("code = %q, want forbidden", body.Error.Code)
	}
}
