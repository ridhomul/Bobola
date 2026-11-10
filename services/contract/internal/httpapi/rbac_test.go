package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/contract/internal/auth"
	"github.com/ridhomul/Bobola/services/contract/internal/contract"
)

func testContractRecord(playerID uuid.UUID) contract.Contract {
	extension := 12
	deadline := time.Date(2027, 5, 31, 0, 0, 0, 0, time.UTC)
	terms := "Synthetic renewal terms"
	return contract.Contract{
		ID:                          uuid.New(),
		PlayerID:                    playerID,
		StartDate:                   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		EndDate:                     time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC),
		SalaryAmount:                "5000000.00",
		SalaryCurrency:              "IDR",
		SalaryPeriod:                contract.SalaryPeriodMonthly,
		ContractStatus:              contract.ContractStatusActive,
		RenewalOptionType:           contract.RenewalOptionClub,
		RenewalExtensionMonths:      &extension,
		RenewalNotificationDeadline: &deadline,
		RenewalTerms:                &terms,
		CreatedAt:                   time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC),
		UpdatedAt:                   time.Date(2025, 6, 2, 10, 0, 0, 0, time.UTC),
	}
}

func TestContractSummaryShapeForCoach(t *testing.T) {
	playerID := uuid.New()
	record := testContractRecord(playerID)
	store := &mockStore{
		listFn: func(context.Context, contract.ListFilter) (contract.ListResult, error) {
			return contract.ListResult{Contracts: []contract.Contract{record}, Total: 1}, nil
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject: "coach",
		Role:    "coach",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)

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
	for _, forbidden := range []string{"salary", "renewal", "created_at", "updated_at"} {
		if _, ok := item[forbidden]; ok {
			t.Errorf("summary exposed %q", forbidden)
		}
	}
	for _, allowed := range []string{"id", "player_id", "contract_status", "start_date", "end_date"} {
		if _, ok := item[allowed]; !ok {
			t.Errorf("summary is missing %q", allowed)
		}
	}
}

func TestContractFullShapeForDirector(t *testing.T) {
	playerID := uuid.New()
	record := testContractRecord(playerID)
	store := &mockStore{
		listFn: func(context.Context, contract.ListFilter) (contract.ListResult, error) {
			return contract.ListResult{Contracts: []contract.Contract{record}, Total: 1}, nil
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject: "director",
		Role:    "director",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)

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
	if _, ok := body.Items[0]["salary"]; !ok {
		t.Error("full response is missing salary")
	}
	if _, ok := body.Items[0]["renewal"]; !ok {
		t.Error("full response is missing renewal")
	}
}

func TestContractPlayerOwnRecordIsSummary(t *testing.T) {
	ownID := uuid.New()
	otherID := uuid.New()
	records := map[uuid.UUID]contract.Contract{
		ownID:   testContractRecord(ownID),
		otherID: testContractRecord(otherID),
	}
	store := &mockStore{
		getByIDFn: func(_ context.Context, id uuid.UUID) (contract.Contract, error) {
			for _, record := range records {
				if record.ID == id {
					return record, nil
				}
			}
			return contract.Contract{}, contract.ErrNotFound
		},
	}
	handler := newHandlerTestServerWithPrincipal(store, &mockValidator{}, auth.Principal{
		Subject:  "player",
		Role:     "player",
		PlayerID: &ownID,
	}).Handler()

	ownRecord := records[ownID]
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts/"+ownRecord.ID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("own record status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var ownBody map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&ownBody); err != nil {
		t.Fatalf("decode own response: %v", err)
	}
	if _, ok := ownBody["salary"]; ok {
		t.Error("player own contract exposed salary")
	}
	if _, ok := ownBody["renewal"]; ok {
		t.Error("player own contract exposed renewal")
	}

	otherRecord := records[otherID]
	recorder = httptest.NewRecorder()
	request = newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts/"+otherRecord.ID.String(), nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("other record status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertContractForbidden(t, recorder)
}

func TestContractListForbiddenForScout(t *testing.T) {
	handler := newHandlerTestServerWithPrincipal(&mockStore{}, &mockValidator{}, auth.Principal{
		Subject: "scout",
		Role:    "scout",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodGet, "/api/v1/contracts", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertContractForbidden(t, recorder)
}

func TestContractCreateForbiddenForCoach(t *testing.T) {
	handler := newHandlerTestServerWithPrincipal(&mockStore{}, &mockValidator{}, auth.Principal{
		Subject: "coach",
		Role:    "coach",
	}).Handler()
	recorder := httptest.NewRecorder()
	request := newAuthenticatedRequest(http.MethodPost, "/api/v1/contracts", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", recorder.Code, recorder.Body.String())
	}
	assertContractForbidden(t, recorder)
}

func assertContractForbidden(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "forbidden" {
		t.Errorf("code = %q, want forbidden", body.Error.Code)
	}
}
