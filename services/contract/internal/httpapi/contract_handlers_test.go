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
	"github.com/ridhomul/Bobola/services/contract/internal/auth"
	"github.com/ridhomul/Bobola/services/contract/internal/contract"
	"github.com/ridhomul/Bobola/services/contract/internal/reference"
)

type mockStore struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (contract.Contract, error)
	createFn  func(ctx context.Context, c contract.Contract) (contract.Contract, error)
	updateFn  func(ctx context.Context, c contract.Contract) (contract.Contract, error)
	listFn    func(ctx context.Context, filter contract.ListFilter) (contract.ListResult, error)
}

func (m *mockStore) GetByID(ctx context.Context, id uuid.UUID) (contract.Contract, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return contract.Contract{}, contract.ErrNotFound
}

func (m *mockStore) Create(ctx context.Context, c contract.Contract) (contract.Contract, error) {
	if m.createFn != nil {
		return m.createFn(ctx, c)
	}
	return c, nil
}

func (m *mockStore) Update(ctx context.Context, c contract.Contract) (contract.Contract, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, c)
	}
	return c, nil
}

func (m *mockStore) List(ctx context.Context, filter contract.ListFilter) (contract.ListResult, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter)
	}
	return contract.ListResult{}, nil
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

func TestHandleCreateContract_Success(t *testing.T) {
	playerID := uuid.New()

	store := &mockStore{
		createFn: func(ctx context.Context, c contract.Contract) (contract.Contract, error) {
			c.ID = uuid.New()
			c.CreatedAt = time.Now().UTC()
			c.UpdatedAt = time.Now().UTC()
			return c, nil
		},
	}
	val := &mockValidator{}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":       playerID.String(),
		"start_date":      "2026-07-01",
		"end_date":        "2029-06-30",
		"contract_status": "active",
		"salary": map[string]any{
			"amount":   "120000.00",
			"currency": "EUR",
			"period":   "annual",
		},
		"renewal": map[string]any{
			"option_type":      "club_option",
			"extension_months": 12,
		},
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/contracts", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	loc := rec.Header().Get("Location")
	if loc == "" {
		t.Error("Location header missing")
	}

	var resp contractResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.PlayerID != playerID.String() {
		t.Errorf("player_id = %q, want %q", resp.PlayerID, playerID.String())
	}
	if resp.Salary.Amount != "120000.00" {
		t.Errorf("salary.amount = %q, want '120000.00'", resp.Salary.Amount)
	}
}

func TestHandleCreateContract_PlayerNotFound(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{}
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{}, reference.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":       playerID.String(),
		"start_date":      "2026-07-01",
		"end_date":        "2029-06-30",
		"contract_status": "draft",
		"salary": map[string]any{
			"amount":   "50000.00",
			"currency": "GBP",
			"period":   "weekly",
		},
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/contracts", bytes.NewReader(b))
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

func TestHandleCreateContract_PlayerArchived(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{}
	val := &mockValidator{
		validatePlayerFn: func(ctx context.Context, id uuid.UUID) (reference.PlayerReference, error) {
			return reference.PlayerReference{ID: id, Archived: true}, reference.ErrArchived
		},
	}
	srv := newHandlerTestServer(store, val)

	body := map[string]any{
		"player_id":       playerID.String(),
		"start_date":      "2026-07-01",
		"end_date":        "2029-06-30",
		"contract_status": "draft",
		"salary": map[string]any{
			"amount":   "50000.00",
			"currency": "GBP",
			"period":   "weekly",
		},
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/contracts", bytes.NewReader(b))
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

func TestHandleCreateContract_ActiveConflict(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{
		createFn: func(ctx context.Context, c contract.Contract) (contract.Contract, error) {
			return contract.Contract{}, contract.ErrActiveConflict
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	body := map[string]any{
		"player_id":       playerID.String(),
		"start_date":      "2026-07-01",
		"end_date":        "2029-06-30",
		"contract_status": "active",
		"salary": map[string]any{
			"amount":   "100000.00",
			"currency": "EUR",
			"period":   "annual",
		},
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPost, "/api/v1/contracts", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409 conflict, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "conflict" {
		t.Errorf("code = %q, want conflict", env.Error.Code)
	}
}

func TestHandleGetContract_Success(t *testing.T) {
	id := uuid.New()
	playerID := uuid.New()
	now := time.Now().UTC()

	store := &mockStore{
		getByIDFn: func(ctx context.Context, reqID uuid.UUID) (contract.Contract, error) {
			if reqID == id {
				return contract.Contract{
					ID:                id,
					PlayerID:          playerID,
					StartDate:         time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
					EndDate:           time.Date(2029, 6, 30, 0, 0, 0, 0, time.UTC),
					SalaryAmount:      "200000.00",
					SalaryCurrency:    "EUR",
					SalaryPeriod:      contract.SalaryPeriodAnnual,
					ContractStatus:    contract.ContractStatusActive,
					RenewalOptionType: contract.RenewalOptionNone,
					CreatedAt:         now,
					UpdatedAt:         now,
				}, nil
			}
			return contract.Contract{}, contract.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts/"+id.String(), nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}

	var resp contractResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != id.String() {
		t.Errorf("id = %q, want %q", resp.ID, id.String())
	}
	if resp.ContractStatus != "active" {
		t.Errorf("status = %q, want 'active'", resp.ContractStatus)
	}
}

func TestHandleUpdateContract_InvalidTransition(t *testing.T) {
	id := uuid.New()
	playerID := uuid.New()

	existing := contract.Contract{
		ID:             id,
		PlayerID:       playerID,
		StartDate:      time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
		EndDate:        time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
		SalaryAmount:   "100000.00",
		SalaryCurrency: "EUR",
		SalaryPeriod:   contract.SalaryPeriodAnnual,
		ContractStatus: contract.ContractStatusTerminated, // terminal status
	}

	store := &mockStore{
		getByIDFn: func(ctx context.Context, reqID uuid.UUID) (contract.Contract, error) {
			if reqID == id {
				return existing, nil
			}
			return contract.Contract{}, contract.ErrNotFound
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	body := map[string]any{
		"start_date":      "2024-07-01",
		"end_date":        "2026-06-30",
		"contract_status": "active", // invalid transition from terminated
		"salary": map[string]any{
			"amount":   "100000.00",
			"currency": "EUR",
			"period":   "annual",
		},
	}
	b, _ := json.Marshal(body)

	req := newAuthenticatedRequest(http.MethodPut, "/api/v1/contracts/"+id.String(), bytes.NewReader(b))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409 conflict, body: %s", rec.Code, rec.Body.String())
	}

	var env errorEnvelope
	_ = json.NewDecoder(rec.Body).Decode(&env)
	if env.Error.Code != "invalid_transition" {
		t.Errorf("code = %q, want invalid_transition", env.Error.Code)
	}
}

func TestHandleListContracts_Success(t *testing.T) {
	playerID := uuid.New()
	store := &mockStore{
		listFn: func(ctx context.Context, filter contract.ListFilter) (contract.ListResult, error) {
			return contract.ListResult{
				Contracts: []contract.Contract{
					{
						ID:                uuid.New(),
						PlayerID:          playerID,
						StartDate:         time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
						EndDate:           time.Date(2029, 6, 30, 0, 0, 0, 0, time.UTC),
						SalaryAmount:      "150000.00",
						SalaryCurrency:    "EUR",
						SalaryPeriod:      contract.SalaryPeriodAnnual,
						ContractStatus:    contract.ContractStatusActive,
						RenewalOptionType: contract.RenewalOptionNone,
						CreatedAt:         time.Now().UTC(),
						UpdatedAt:         time.Now().UTC(),
					},
				},
				Total: 1,
			}, nil
		},
	}
	srv := newHandlerTestServer(store, &mockValidator{})

	req := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts?player_id="+playerID.String()+"&contract_status=active", nil)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}

	var resp contractListResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 || len(resp.Items) != 1 {
		t.Errorf("expected 1 item, got total %d, items %d", resp.Total, len(resp.Items))
	}
}
