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
	"github.com/ridhomul/Bobola/services/medical/internal/auth"
	"github.com/ridhomul/Bobola/services/medical/internal/medical"
	"github.com/ridhomul/Bobola/services/medical/internal/reference"
)

type mockStore struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (medical.MedicalRecord, error)
	createFn  func(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error)
	updateFn  func(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error)
	listFn    func(ctx context.Context, filter medical.ListFilter) (medical.ListResult, error)
}

func (m *mockStore) GetByID(ctx context.Context, id uuid.UUID) (medical.MedicalRecord, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return medical.MedicalRecord{}, medical.ErrNotFound
}

func (m *mockStore) Create(ctx context.Context, rec medical.MedicalRecord) (medical.MedicalRecord, error) {
	if m.createFn != nil {
		return m.createFn(ctx, rec)
	}
	return rec, nil
}

func (m *mockStore) Update(ctx context.Context, rec medical.MedicalRecord) (medical.MedicalRecord, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, rec)
	}
	return rec, nil
}

func (m *mockStore) List(ctx context.Context, filter medical.ListFilter) (medical.ListResult, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return medical.ListResult{}, nil
}

type mockValidator struct {
	validatePlayerFn func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error)
}

func (m *mockValidator) ValidatePlayer(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
	if m.validatePlayerFn != nil {
		return m.validatePlayerFn(ctx, id)
	}
	return reference.PlayerReference{ID: id, Archived: false}, nil
}

func newHandlerTestServer(store Store, validator reference.Validator) *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(nil, store, validator, fakeAuthValidator{}, &fakeAuditRecorder{}, logger)
}

func newHandlerTestServerWithPrincipal(store Store, validator reference.Validator, principal auth.Principal) *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(nil, store, validator, fakeAuthValidator{principal: &principal}, &fakeAuditRecorder{}, logger)
}

func TestHandleCreateMedicalRecord_Success(t *testing.T) {
	playerID := uuid.New()

	store := &mockStore{
		createFn: func(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error) {
			m.ID = uuid.New()
			m.CreatedAt = time.Now().UTC()
			m.UpdatedAt = time.Now().UTC()
			return m, nil
		},
	}
	val := &mockValidator{}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":             playerID.String(),
		"injury_type":           "Ankle Sprain",
		"injury_date":           "2026-02-10",
		"diagnosis":             "Lateral ligament sprain",
		"rehabilitation_status": "in_progress",
		"recovery_status":       "recovering",
		"availability_status":   "doubtful",
		"medical_notes":         "Rest and ice protocol",
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/medical", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	loc := rec.Header().Get("Location")
	if loc == "" {
		t.Error("Location header missing")
	}

	var resp medicalResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.PlayerID != playerID.String() {
		t.Errorf("player_id = %q, want %q", resp.PlayerID, playerID.String())
	}
	if resp.InjuryType != "Ankle Sprain" {
		t.Errorf("injury_type = %q, want 'Ankle Sprain'", resp.InjuryType)
	}
}

func TestHandleCreateMedicalRecord_PlayerNotFound(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{}
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{}, reference.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":             playerID.String(),
		"injury_type":           "Hamstring",
		"injury_date":           "2026-02-10",
		"diagnosis":             "Grade 1 strain",
		"rehabilitation_status": "in_progress",
		"recovery_status":       "recovering",
		"availability_status":   "doubtful",
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/medical", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "validation_error" {
		t.Errorf("code = %q, want validation_error", env.Error.Code)
	}
	if len(env.Error.Details) == 0 || env.Error.Details[0].Reason != "not_found" {
		t.Errorf("details = %+v, want not_found", env.Error.Details)
	}
}

func TestHandleCreateMedicalRecord_PlayerArchived(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{}
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{ID: id, Archived: true}, reference.ErrArchived
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":             playerID.String(),
		"injury_type":           "Hamstring",
		"injury_date":           "2026-02-10",
		"diagnosis":             "Grade 1 strain",
		"rehabilitation_status": "in_progress",
		"recovery_status":       "recovering",
		"availability_status":   "doubtful",
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/medical", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "validation_error" {
		t.Errorf("code = %q, want validation_error", env.Error.Code)
	}
	if len(env.Error.Details) == 0 || env.Error.Details[0].Reason != "archived" {
		t.Errorf("details = %+v, want archived", env.Error.Details)
	}
}

func TestHandleCreateMedicalRecord_DependencyUnavailable(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{}
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{}, reference.ErrUnavailable
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":             playerID.String(),
		"injury_type":           "Hamstring",
		"injury_date":           "2026-02-10",
		"diagnosis":             "Grade 1 strain",
		"rehabilitation_status": "in_progress",
		"recovery_status":       "recovering",
		"availability_status":   "doubtful",
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/medical", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "dependency_unavailable" {
		t.Errorf("code = %q, want dependency_unavailable", env.Error.Code)
	}
}

func TestHandleGetMedicalRecord_Success(t *testing.T) {
	id := uuid.New()
	playerID := uuid.New()
	now := time.Now().UTC()

	store := &mockStore{
		getByIDFn: func(ctx context.Context, reqID uuid.UUID) (medical.MedicalRecord, error) {
			if reqID == id {
				return medical.MedicalRecord{
					ID:                   id,
					PlayerID:             playerID,
					InjuryType:           "Knee Contusion",
					InjuryDate:           testTimePtr(time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC)),
					Diagnosis:            testStrPtr("Minor contusion"),
					RehabilitationStatus: testRehabPtr(medical.RehabCompleted),
					RecoveryStatus:       testRecoveryPtr(medical.RecoveryFullyRecovered),
					AvailabilityStatus:   medical.AvailabilityAvailable,
					CreatedAt:            now,
					UpdatedAt:            now,
				}, nil
			}
			return medical.MedicalRecord{}, medical.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical/"+id.String(), nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}

	var resp medicalResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != id.String() {
		t.Errorf("id = %q, want %q", resp.ID, id.String())
	}
	if resp.AvailabilityStatus != "available" {
		t.Errorf("availability_status = %q, want 'available'", resp.AvailabilityStatus)
	}
}

func TestHandleGetMedicalRecord_NotFound(t *testing.T) {
	id := uuid.New()
	store := &mockStore{
		getByIDFn: func(ctx context.Context, reqID uuid.UUID) (medical.MedicalRecord, error) {
			return medical.MedicalRecord{}, medical.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical/"+id.String(), nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleUpdateMedicalRecord_Success(t *testing.T) {
	id := uuid.New()
	playerID := uuid.New()
	now := time.Now().UTC()

	existing := medical.MedicalRecord{
		ID:                   id,
		PlayerID:             playerID,
		InjuryType:           "Ankle Sprain",
		InjuryDate:           testTimePtr(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)),
		Diagnosis:            testStrPtr("Ligament stretch"),
		RehabilitationStatus: testRehabPtr(medical.RehabInProgress),
		RecoveryStatus:       testRecoveryPtr(medical.RecoveryRecovering),
		AvailabilityStatus:   medical.AvailabilityDoubtful,
		CreatedAt:            now.Add(-24 * time.Hour),
		UpdatedAt:            now.Add(-24 * time.Hour),
	}

	store := &mockStore{
		getByIDFn: func(ctx context.Context, reqID uuid.UUID) (medical.MedicalRecord, error) {
			if reqID == id {
				return existing, nil
			}
			return medical.MedicalRecord{}, medical.ErrNotFound
		},
		updateFn: func(ctx context.Context, m medical.MedicalRecord) (medical.MedicalRecord, error) {
			m.UpdatedAt = now
			return m, nil
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	body := map[string]any{
		"injury_type":           "Ankle Sprain",
		"injury_date":           "2026-02-01",
		"diagnosis":             "Ligament stretch - fully healed",
		"rehabilitation_status": "completed",
		"recovery_status":       "fully_recovered",
		"availability_status":   "available",
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPut, "/api/v1/medical/"+id.String(), bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}

	var resp medicalResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AvailabilityStatus != "available" {
		t.Errorf("availability_status = %q, want 'available'", resp.AvailabilityStatus)
	}
	if resp.RehabilitationStatus == nil || *resp.RehabilitationStatus != "completed" {
		t.Errorf("rehabilitation_status = %v, want 'completed'", resp.RehabilitationStatus)
	}
}

func TestHandleListMedicalRecords_Success(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{
		listFn: func(ctx context.Context, filter medical.ListFilter) (medical.ListResult, error) {
			return medical.ListResult{
				Records: []medical.MedicalRecord{
					{
						ID:                   uuid.New(),
						PlayerID:             playerID,
						InjuryType:           "Hamstring Strain",
						InjuryDate:           testTimePtr(time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC)),
						Diagnosis:            testStrPtr("Grade 1"),
						RehabilitationStatus: testRehabPtr(medical.RehabInProgress),
						RecoveryStatus:       testRecoveryPtr(medical.RecoveryRecovering),
						AvailabilityStatus:   medical.AvailabilityDoubtful,
						CreatedAt:            time.Now().UTC(),
						UpdatedAt:            time.Now().UTC(),
					},
				},
				Total: 1,
			}, nil
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical?player_id="+playerID.String()+"&availability_status=doubtful", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}

	var resp medicalListResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Items) != 1 {
		t.Errorf("expected 1 item, got total %d, items %d", resp.Total, len(resp.Items))
	}
}

func TestHandleListMedicalRecords_InvalidFilter(t *testing.T) {
	srv := newHandlerTestServer(&mockStore{}, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/medical?unknown_flag=yes", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "validation_error" {
		t.Errorf("code = %q, want validation_error", env.Error.Code)
	}
}

func testTimePtr(t time.Time) *time.Time { return &t }
func testStrPtr(s string) *string        { return &s }
func testRehabPtr(s medical.RehabilitationStatus) *medical.RehabilitationStatus {
	return &s
}
func testRecoveryPtr(s medical.RecoveryStatus) *medical.RecoveryStatus { return &s }
