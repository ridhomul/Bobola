package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/contract/internal/auth"
	"github.com/ridhomul/Bobola/services/contract/internal/contract"
	"github.com/ridhomul/Bobola/services/contract/internal/policy"
	"github.com/ridhomul/Bobola/services/contract/internal/reference"
)

const maxContractBodyBytes = 1 << 20 // 1 MB

type salaryRequest struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

type renewalRequest struct {
	OptionType           string  `json:"option_type"`
	ExtensionMonths      *int    `json:"extension_months,omitempty"`
	NotificationDeadline *string `json:"notification_deadline,omitempty"`
	Terms                *string `json:"terms,omitempty"`
}

type contractRequest struct {
	PlayerID       string          `json:"player_id"`
	StartDate      string          `json:"start_date"`
	EndDate        string          `json:"end_date"`
	Salary         salaryRequest   `json:"salary"`
	ContractStatus string          `json:"contract_status"`
	Renewal        *renewalRequest `json:"renewal,omitempty"`
}

type salaryResponse struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

type renewalResponse struct {
	OptionType           string  `json:"option_type"`
	ExtensionMonths      *int    `json:"extension_months,omitempty"`
	NotificationDeadline *string `json:"notification_deadline,omitempty"`
	Terms                *string `json:"terms,omitempty"`
}

type contractResponse struct {
	ID             string          `json:"id"`
	PlayerID       string          `json:"player_id"`
	StartDate      string          `json:"start_date"`
	EndDate        string          `json:"end_date"`
	Salary         salaryResponse  `json:"salary"`
	ContractStatus string          `json:"contract_status"`
	Renewal        renewalResponse `json:"renewal"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
}

type contractListResponse struct {
	Items  []contractResponse `json:"items"`
	Total  int                `json:"total"`
	Limit  int                `json:"limit"`
	Offset int                `json:"offset"`
}

func newContractResponse(c contract.Contract) contractResponse {
	var deadlineStr *string
	if c.RenewalNotificationDeadline != nil {
		s := c.RenewalNotificationDeadline.Format("2006-01-02")
		deadlineStr = &s
	}

	return contractResponse{
		ID:        c.ID.String(),
		PlayerID:  c.PlayerID.String(),
		StartDate: c.StartDate.Format("2006-01-02"),
		EndDate:   c.EndDate.Format("2006-01-02"),
		Salary: salaryResponse{
			Amount:   c.SalaryAmount,
			Currency: c.SalaryCurrency,
			Period:   string(c.SalaryPeriod),
		},
		ContractStatus: string(c.ContractStatus),
		Renewal: renewalResponse{
			OptionType:           string(c.RenewalOptionType),
			ExtensionMonths:      c.RenewalExtensionMonths,
			NotificationDeadline: deadlineStr,
			Terms:                c.RenewalTerms,
		},
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

type contractSummaryResponse struct {
	ID             string `json:"id"`
	PlayerID       string `json:"player_id"`
	ContractStatus string `json:"contract_status"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
}

type contractSummaryListResponse struct {
	Items  []contractSummaryResponse `json:"items"`
	Total  int                       `json:"total"`
	Limit  int                       `json:"limit"`
	Offset int                       `json:"offset"`
}

func newContractSummaryResponse(c contract.Contract) contractSummaryResponse {
	return contractSummaryResponse{
		ID:             c.ID.String(),
		PlayerID:       c.PlayerID.String(),
		ContractStatus: string(c.ContractStatus),
		StartDate:      c.StartDate.Format("2006-01-02"),
		EndDate:        c.EndDate.Format("2006-01-02"),
	}
}

func (s *Server) handleCreateContract(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Contract data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.ContractWrite) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxContractBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req contractRequest
	if err := dec.Decode(&req); err != nil {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Malformed request body", []errorDetail{{Field: "body", Reason: "invalid_json"}})
		return
	}

	var validationFields []errorDetail
	playerUUID, err := uuid.Parse(req.PlayerID)
	if err != nil || playerUUID == uuid.Nil {
		validationFields = append(validationFields, errorDetail{Field: "player_id", Reason: "invalid_format"})
	}

	var startDate, endDate time.Time
	if req.StartDate == "" {
		validationFields = append(validationFields, errorDetail{Field: "start_date", Reason: "required"})
	} else {
		d, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "start_date", Reason: "invalid_format"})
		} else {
			startDate = d
		}
	}

	if req.EndDate == "" {
		validationFields = append(validationFields, errorDetail{Field: "end_date", Reason: "required"})
	} else {
		d, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "end_date", Reason: "invalid_format"})
		} else {
			endDate = d
		}
	}

	input := contract.Input{
		PlayerID:  playerUUID,
		StartDate: startDate,
		EndDate:   endDate,
		Salary: contract.SalaryInput{
			Amount:   req.Salary.Amount,
			Currency: req.Salary.Currency,
			Period:   contract.SalaryPeriod(req.Salary.Period),
		},
		ContractStatus: contract.ContractStatus(req.ContractStatus),
	}

	if req.Renewal != nil {
		input.Renewal.OptionType = contract.RenewalOptionType(req.Renewal.OptionType)
		input.Renewal.ExtensionMonths = req.Renewal.ExtensionMonths
		input.Renewal.Terms = req.Renewal.Terms

		if req.Renewal.NotificationDeadline != nil && *req.Renewal.NotificationDeadline != "" {
			d, err := time.Parse("2006-01-02", *req.Renewal.NotificationDeadline)
			if err != nil {
				validationFields = append(validationFields, errorDetail{Field: "renewal.notification_deadline", Reason: "invalid_format"})
			} else {
				input.Renewal.NotificationDeadline = &d
			}
		}
	}

	if err := input.Validate(); err != nil {
		var valErr *contract.ValidationError
		if errors.As(err, &valErr) {
			for _, f := range valErr.Fields {
				validationFields = append(validationFields, errorDetail{Field: f.Field, Reason: f.Reason})
			}
		}
	}

	if len(validationFields) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Request validation failed", validationFields)
		return
	}

	// Validate Player reference
	if s.validator != nil {
		ctx := reference.WithRequestID(r.Context(), requestIDFromContext(r.Context()))
		_, err := s.validator.ValidatePlayer(ctx, playerUUID)
		if errors.Is(err, reference.ErrNotFound) {
			s.respondError(w, r, http.StatusBadRequest, "validation_error",
				"Referenced player not found", []errorDetail{{Field: "player_id", Reason: "not_found"}})
			return
		}
		if errors.Is(err, reference.ErrArchived) {
			s.respondError(w, r, http.StatusBadRequest, "validation_error",
				"Cannot create contract for an archived player", []errorDetail{{Field: "player_id", Reason: "archived"}})
			return
		}
		if errors.Is(err, reference.ErrUnavailable) || (err != nil && !errors.Is(err, reference.ErrNotFound)) {
			s.logger.Error("validate player reference", "error", err, "request_id", requestIDFromContext(r.Context()))
			s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
				"Player service is unavailable", nil)
			return
		}
	}

	newID := uuid.New()
	now := time.Now().UTC()
	entity := input.ToContract(newID, now)

	created, err := s.store.Create(r.Context(), entity)
	if errors.Is(err, contract.ErrActiveConflict) {
		s.respondError(w, r, http.StatusConflict, "conflict",
			"Player already has an active contract",
			[]errorDetail{{Field: "contract_status", Reason: "player_already_has_active_contract"}})
		return
	}
	if err != nil {
		s.logger.Error("create contract", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "contract.create", "contract", created.ID.String()) {
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/v1/contracts/%s", created.ID.String()))
	s.respond(w, http.StatusCreated, newContractResponse(created))
}

func (s *Server) handleGetContract(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Contract data is unavailable", nil)
		return
	}

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid contract ID", []errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.forbidden(w, r, "contract.read", id.String())
		return
	}

	item, err := s.store.GetByID(r.Context(), id)
	if errors.Is(err, contract.ErrNotFound) {
		if s.authorizer.Can(principal, policy.ContractRead) || s.authorizer.Can(principal, policy.ContractSummary) {
			s.respondError(w, r, http.StatusNotFound, "not_found", "Contract not found", nil)
			return
		}
		s.forbidden(w, r, "contract.read", id.String())
		return
	}
	if err != nil {
		s.logger.Error("get contract", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	switch {
	case s.authorizer.Can(principal, policy.ContractRead):
		if !s.recordAudit(w, r, "contract.read", "contract", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newContractResponse(item))
	case s.authorizer.Can(principal, policy.ContractSummary):
		if !s.recordAudit(w, r, "contract.read", "contract", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newContractSummaryResponse(item))
	case s.authorizer.Can(principal, policy.ContractOwn) &&
		principal.PlayerID != nil && *principal.PlayerID == item.PlayerID:
		if !s.recordAudit(w, r, "contract.read", "contract", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newContractSummaryResponse(item))
	default:
		s.forbidden(w, r, "contract.read", id.String())
	}
}

func (s *Server) handleUpdateContract(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Contract data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.ContractWrite) {
		return
	}

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid contract ID", []errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	existing, err := s.store.GetByID(r.Context(), id)
	if errors.Is(err, contract.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Contract not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("get existing contract for update", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxContractBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req contractRequest
	if err := dec.Decode(&req); err != nil {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Malformed request body", []errorDetail{{Field: "body", Reason: "invalid_json"}})
		return
	}

	var validationFields []errorDetail
	var startDate, endDate time.Time

	if req.StartDate == "" {
		validationFields = append(validationFields, errorDetail{Field: "start_date", Reason: "required"})
	} else {
		d, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "start_date", Reason: "invalid_format"})
		} else {
			startDate = d
		}
	}

	if req.EndDate == "" {
		validationFields = append(validationFields, errorDetail{Field: "end_date", Reason: "required"})
	} else {
		d, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "end_date", Reason: "invalid_format"})
		} else {
			endDate = d
		}
	}

	targetStatus := contract.ContractStatus(req.ContractStatus)
	if !existing.ContractStatus.CanTransitionTo(targetStatus) {
		s.respondError(w, r, http.StatusConflict, "invalid_transition",
			fmt.Sprintf("Cannot transition contract status from %s to %s", existing.ContractStatus, targetStatus),
			[]errorDetail{{Field: "contract_status", Reason: "invalid_transition"}})
		return
	}

	input := contract.Input{
		PlayerID:  existing.PlayerID,
		StartDate: startDate,
		EndDate:   endDate,
		Salary: contract.SalaryInput{
			Amount:   req.Salary.Amount,
			Currency: req.Salary.Currency,
			Period:   contract.SalaryPeriod(req.Salary.Period),
		},
		ContractStatus: targetStatus,
	}

	if req.Renewal != nil {
		input.Renewal.OptionType = contract.RenewalOptionType(req.Renewal.OptionType)
		input.Renewal.ExtensionMonths = req.Renewal.ExtensionMonths
		input.Renewal.Terms = req.Renewal.Terms

		if req.Renewal.NotificationDeadline != nil && *req.Renewal.NotificationDeadline != "" {
			d, err := time.Parse("2006-01-02", *req.Renewal.NotificationDeadline)
			if err != nil {
				validationFields = append(validationFields, errorDetail{Field: "renewal.notification_deadline", Reason: "invalid_format"})
			} else {
				input.Renewal.NotificationDeadline = &d
			}
		}
	}

	if err := input.Validate(); err != nil {
		var valErr *contract.ValidationError
		if errors.As(err, &valErr) {
			for _, f := range valErr.Fields {
				validationFields = append(validationFields, errorDetail{Field: f.Field, Reason: f.Reason})
			}
		}
	}

	if len(validationFields) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Request validation failed", validationFields)
		return
	}

	entity := input.ToContract(id, time.Now().UTC())
	updated, err := s.store.Update(r.Context(), entity)
	if errors.Is(err, contract.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Contract not found", nil)
		return
	}
	if errors.Is(err, contract.ErrActiveConflict) {
		s.respondError(w, r, http.StatusConflict, "conflict",
			"Player already has an active contract",
			[]errorDetail{{Field: "contract_status", Reason: "player_already_has_active_contract"}})
		return
	}
	if err != nil {
		s.logger.Error("update contract", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "contract.update", "contract", updated.ID.String()) {
		return
	}

	s.respond(w, http.StatusOK, newContractResponse(updated))
}

func (s *Server) handleListContracts(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Contract data is unavailable", nil)
		return
	}

	filter, errDetails := parseContractListFilter(r)
	if len(errDetails) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid query parameters", errDetails)
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.forbidden(w, r, "contract.list", "")
		return
	}
	full := s.authorizer.Can(principal, policy.ContractRead)
	summary := s.authorizer.Can(principal, policy.ContractSummary)
	own := s.authorizer.Can(principal, policy.ContractOwn)
	if !full && !summary {
		if !own || principal.PlayerID == nil {
			s.forbidden(w, r, "contract.list", "")
			return
		}
		if filter.PlayerID == nil {
			filter.PlayerID = principal.PlayerID
		} else if *filter.PlayerID != *principal.PlayerID {
			s.forbidden(w, r, "contract.list", "")
			return
		}
	}

	result, err := s.store.List(r.Context(), filter)
	if err != nil {
		s.logger.Error("list contracts", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "contract.list", "contract", "") {
		return
	}

	if summary || own {
		items := make([]contractSummaryResponse, 0, len(result.Contracts))
		for _, c := range result.Contracts {
			items = append(items, newContractSummaryResponse(c))
		}
		s.respond(w, http.StatusOK, contractSummaryListResponse{
			Items:  items,
			Total:  result.Total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		})
		return
	}

	items := make([]contractResponse, 0, len(result.Contracts))
	for _, c := range result.Contracts {
		items = append(items, newContractResponse(c))
	}

	s.respond(w, http.StatusOK, contractListResponse{
		Items:  items,
		Total:  result.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func parseContractListFilter(r *http.Request) (contract.ListFilter, []errorDetail) {
	var details []errorDetail
	query := r.URL.Query()

	for key := range query {
		switch key {
		case "player_id", "contract_status", "from", "to", "limit", "offset", "sort":
		default:
			details = append(details, errorDetail{Field: key, Reason: "unknown_parameter"})
		}
	}

	filter := contract.ListFilter{
		Limit:  50,
		Offset: 0,
		Sort:   "-start_date",
	}

	if raw := query.Get("player_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, errorDetail{Field: "player_id", Reason: "invalid_format"})
		} else {
			filter.PlayerID = &id
		}
	}

	if raw := query.Get("contract_status"); raw != "" {
		st := contract.ContractStatus(raw)
		if !st.Valid() {
			details = append(details, errorDetail{Field: "contract_status", Reason: "invalid_status"})
		} else {
			filter.ContractStatus = &st
		}
	}

	if raw := query.Get("from"); raw != "" {
		d, err := time.Parse("2006-01-02", raw)
		if err != nil {
			details = append(details, errorDetail{Field: "from", Reason: "invalid_format"})
		} else {
			filter.From = &d
		}
	}

	if raw := query.Get("to"); raw != "" {
		d, err := time.Parse("2006-01-02", raw)
		if err != nil {
			details = append(details, errorDetail{Field: "to", Reason: "invalid_format"})
		} else {
			filter.To = &d
		}
	}

	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		details = append(details, errorDetail{Field: "from", Reason: "after_to_date"})
	}

	if raw := query.Get("limit"); raw != "" {
		l, err := strconv.Atoi(raw)
		if err != nil || l < 1 || l > 200 {
			details = append(details, errorDetail{Field: "limit", Reason: "out_of_range"})
		} else {
			filter.Limit = l
		}
	}

	if raw := query.Get("offset"); raw != "" {
		o, err := strconv.Atoi(raw)
		if err != nil || o < 0 {
			details = append(details, errorDetail{Field: "offset", Reason: "out_of_range"})
		} else {
			filter.Offset = o
		}
	}

	if raw := query.Get("sort"); raw != "" {
		switch raw {
		case "start_date", "-start_date",
			"end_date", "-end_date",
			"created_at", "-created_at":
			filter.Sort = raw
		default:
			details = append(details, errorDetail{Field: "sort", Reason: "unsupported_sort"})
		}
	}

	return filter, details
}
