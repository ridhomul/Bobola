package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/medical/internal/auth"
	"github.com/ridhomul/Bobola/services/medical/internal/medical"
)

func testMedicalRecord(playerID uuid.UUID) medical.MedicalRecord {
	notes := "Synthetic confidential note"
	return medical.MedicalRecord{
		ID:                   uuid.New(),
		PlayerID:             playerID,
		InjuryType:           "Synthetic Strain",
		InjuryDate:           testTimePtr(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)),
		Diagnosis:            testStrPtr("Synthetic diagnosis"),
		RehabilitationStatus: testRehabPtr(medical.RehabInProgress),
		RecoveryStatus:       testRecoveryPtr(medical.RecoveryRecovering),
		AvailabilityStatus:   medical.AvailabilityDoubtful,
		MedicalNotes:         &notes,
		CreatedAt:            time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC),
		UpdatedAt:            time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC),
	}
}

func TestMedicalSummaryShapeForDirector(t *testing.T) {
	playerID := uuid.New()
	record := testMedicalRecord(playerID)
	store := &mockStore{
		listFn: func(context.Context, medical.ListFilter) (medical.ListResult, error) {
			return medical.ListResult{Records: []medical.MedicalRecord{record}, Total: 1}, nil
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject: "director",
		Role:    "director",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}

	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(body.Items))
	}
	item := body.Items[0]
	for _, forbidden := range []string{"injury_type", "injury_date", "diagnosis", "rehabilitation_status", "medical_notes"} {
		if _, ok := item[forbidden]; ok {
			t.Errorf("summary exposed %q", forbidden)
		}
	}
	for _, allowed := range []string{"id", "player_id", "availability_status", "recovery_status", "updated_at"} {
		if _, ok := item[allowed]; !ok {
			t.Errorf("summary is missing %q", allowed)
		}
	}
}

func TestMedicalFullShapeForAdmin(t *testing.T) {
	playerID := uuid.New()
	record := testMedicalRecord(playerID)
	store := &mockStore{
		listFn: func(context.Context, medical.ListFilter) (medical.ListResult, error) {
			return medical.ListResult{Records: []medical.MedicalRecord{record}, Total: 1}, nil
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject: "admin",
		Role:    "admin",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if _, ok := body.Items[0]["diagnosis"]; !ok {
		t.Error("full response is missing diagnosis")
	}
	if _, ok := body.Items[0]["medical_notes"]; !ok {
		t.Error("full response is missing medical_notes")
	}
}

func TestMedicalPlayerOwnRecord(t *testing.T) {
	ownID := uuid.New()
	otherID := uuid.New()
	records := map[uuid.UUID]medical.MedicalRecord{
		ownID:   testMedicalRecord(ownID),
		otherID: testMedicalRecord(otherID),
	}
	store := &mockStore{
		getByIDFn: func(_ context.Context, id uuid.UUID) (medical.MedicalRecord, error) {
			for _, record := range records {
				if record.ID == id {
					return record, nil
				}
			}
			t.Logf("lookup missed id=%s", id)
			return medical.MedicalRecord{}, medical.ErrNotFound
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject:  "player",
		Role:     "player",
		PlayerID: &ownID,
	}).Handler()

	ownRecord := records[ownID]
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical/"+ownRecord.ID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("own record status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}

	otherRecord := records[otherID]
	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/medical/"+otherRecord.ID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("other record status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertMedicalForbidden(t, recorder)
}

func TestMedicalListForbiddenForScout(t *testing.T) {
	handler := newHandlerTestServerWithPrincipal(&mockStore{}, &mockValidator{}, auth.Principal{
		Subject: "scout",
		Role:    "scout",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertMedicalForbidden(t, recorder)
}

func TestMedicalCreateForbiddenForDirector(t *testing.T) {
	handler := newHandlerTestServerWithPrincipal(&mockStore{}, &mockValidator{}, auth.Principal{
		Subject: "director",
		Role:    "director",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/medical", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertMedicalForbidden(t, recorder)
}

func assertMedicalForbidden(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "forbidden" {
		t.Errorf("code = %q, want forbidden", body.Error.Code)
	}
}
