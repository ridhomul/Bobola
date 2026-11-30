package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/medical/internal/auth"
	"github.com/ridhomul/Bobola/services/medical/internal/medical"
	"github.com/ridhomul/Bobola/services/medical/internal/policy"
	"github.com/ridhomul/Bobola/services/medical/internal/reference"
)

const maxMedicalBodyBytes = 1 << 20 // 1 MB

type medicalRequest struct {
	PlayerID             string  `json:"player_id"`
	InjuryType           string  `json:"injury_type"`
	InjuryDate           string  `json:"injury_date"`
	Diagnosis            *string `json:"diagnosis"`
	RehabilitationStatus string  `json:"rehabilitation_status"`
	RecoveryStatus       string  `json:"recovery_status"`
	AvailabilityStatus   string  `json:"availability_status"`
	MedicalNotes         *string `json:"medical_notes,omitempty"`
	Source               string  `json:"source,omitempty"`
}

type medicalResponse struct {
	ID                   string  `json:"id"`
	PlayerID             string  `json:"player_id"`
	InjuryType           string  `json:"injury_type"`
	InjuryDate           *string `json:"injury_date"`
	Diagnosis            *string `json:"diagnosis"`
	RehabilitationStatus *string `json:"rehabilitation_status"`
	RecoveryStatus       *string `json:"recovery_status"`
	AvailabilityStatus   string  `json:"availability_status"`
	MedicalNotes         *string `json:"medical_notes,omitempty"`
	Source               string  `json:"source"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

type medicalListResponse struct {
	Items  []medicalResponse `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

func newMedicalResponse(m medical.MedicalRecord) medicalResponse {
	resp := medicalResponse{
		ID:                 m.ID.String(),
		PlayerID:           m.PlayerID.String(),
		InjuryType:         m.InjuryType,
		Diagnosis:          m.Diagnosis,
		AvailabilityStatus: string(m.AvailabilityStatus),
		MedicalNotes:       m.MedicalNotes,
		Source:             string(m.Source),
		CreatedAt:          m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:          m.UpdatedAt.UTC().Format(time.RFC3339),
	}

	// A provider record has no clinical detail, so these stay NULL in the JSON
	// rather than being rendered as an empty string or a zero date.
	if m.InjuryDate != nil {
		date := m.InjuryDate.Format("2006-01-02")
		resp.InjuryDate = &date
	}
	if m.RehabilitationStatus != nil {
		status := string(*m.RehabilitationStatus)
		resp.RehabilitationStatus = &status
	}
	if m.RecoveryStatus != nil {
		status := string(*m.RecoveryStatus)
		resp.RecoveryStatus = &status
	}

	return resp
}

type medicalSummaryResponse struct {
	ID                 string  `json:"id"`
	PlayerID           string  `json:"player_id"`
	AvailabilityStatus string  `json:"availability_status"`
	RecoveryStatus     *string `json:"recovery_status"`
	UpdatedAt          string  `json:"updated_at"`
}

type medicalSummaryListResponse struct {
	Items  []medicalSummaryResponse `json:"items"`
	Total  int                      `json:"total"`
	Limit  int                      `json:"limit"`
	Offset int                      `json:"offset"`
}

func newMedicalSummaryResponse(m medical.MedicalRecord) medicalSummaryResponse {
	resp := medicalSummaryResponse{
		ID:                 m.ID.String(),
		PlayerID:           m.PlayerID.String(),
		AvailabilityStatus: string(m.AvailabilityStatus),
		UpdatedAt:          m.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if m.RecoveryStatus != nil {
		status := string(*m.RecoveryStatus)
		resp.RecoveryStatus = &status
	}
	return resp
}

func (s *Server) handleCreateMedicalRecord(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Medical data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MedicalWrite) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxMedicalBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req medicalRequest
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

	var parsedDate *time.Time
	if req.InjuryDate != "" {
		d, err := time.Parse("2006-01-02", req.InjuryDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "injury_date", Reason: "invalid_format"})
		} else {
			parsedDate = &d
		}
	}

	input := medical.Input{
		PlayerID:             playerUUID,
		InjuryType:           req.InjuryType,
		InjuryDate:           parsedDate,
		Diagnosis:            req.Diagnosis,
		RehabilitationStatus: optionalRehab(req.RehabilitationStatus),
		RecoveryStatus:       optionalRecovery(req.RecoveryStatus),
		AvailabilityStatus:   medical.AvailabilityStatus(req.AvailabilityStatus),
		MedicalNotes:         req.MedicalNotes,
		Source:               medical.Source(req.Source),
	}

	if err := input.Validate(time.Now().UTC()); err != nil {
		var valErr *medical.ValidationError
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
				"Cannot create medical record for an archived player", []errorDetail{{Field: "player_id", Reason: "archived"}})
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
	entity := input.ToMedicalRecord(newID, now)

	created, err := s.store.Create(r.Context(), entity)
	if err != nil {
		s.logger.Error("create medical record", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "medical.create", "medical_record", created.ID.String()) {
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/v1/medical/%s", created.ID.String()))
	s.respond(w, http.StatusCreated, newMedicalResponse(created))
}

func (s *Server) handleGetMedicalRecord(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Medical data is unavailable", nil)
		return
	}

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid medical record ID", []errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.forbidden(w, r, "medical.read", id.String())
		return
	}

	item, err := s.store.GetByID(r.Context(), id)
	if errors.Is(err, medical.ErrNotFound) {
		if s.authorizer.Can(principal, policy.MedicalRead) || s.authorizer.Can(principal, policy.MedicalSummary) {
			s.respondError(w, r, http.StatusNotFound, "not_found", "Medical record not found", nil)
			return
		}
		s.forbidden(w, r, "medical.read", id.String())
		return
	}
	if err != nil {
		s.logger.Error("get medical record", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	switch {
	case s.authorizer.Can(principal, policy.MedicalRead):
		if !s.recordAudit(w, r, "medical.read", "medical_record", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newMedicalResponse(item))
	case s.authorizer.Can(principal, policy.MedicalSummary):
		if !s.recordAudit(w, r, "medical.read", "medical_record", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newMedicalSummaryResponse(item))
	case s.authorizer.Can(principal, policy.MedicalOwn) &&
		principal.PlayerID != nil && *principal.PlayerID == item.PlayerID:
		if !s.recordAudit(w, r, "medical.read", "medical_record", item.ID.String()) {
			return
		}
		s.respond(w, http.StatusOK, newMedicalResponse(item))
	default:
		s.forbidden(w, r, "medical.read", id.String())
	}
}

func (s *Server) handleUpdateMedicalRecord(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Medical data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MedicalWrite) {
		return
	}

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid medical record ID", []errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxMedicalBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req medicalRequest
	if err := dec.Decode(&req); err != nil {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Malformed request body", []errorDetail{{Field: "body", Reason: "invalid_json"}})
		return
	}

	var validationFields []errorDetail
	var parsedDate *time.Time
	if req.InjuryDate != "" {
		d, err := time.Parse("2006-01-02", req.InjuryDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "injury_date", Reason: "invalid_format"})
		} else {
			parsedDate = &d
		}
	}

	input := medical.Input{
		InjuryType:           req.InjuryType,
		InjuryDate:           parsedDate,
		Diagnosis:            req.Diagnosis,
		RehabilitationStatus: optionalRehab(req.RehabilitationStatus),
		RecoveryStatus:       optionalRecovery(req.RecoveryStatus),
		AvailabilityStatus:   medical.AvailabilityStatus(req.AvailabilityStatus),
		MedicalNotes:         req.MedicalNotes,
	}

	// For update, player_id is not required in body if not changed; we preserve the existing player_id
	existing, err := s.store.GetByID(r.Context(), id)
	if errors.Is(err, medical.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Medical record not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("get existing medical record for update", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	input.PlayerID = existing.PlayerID

	if err := input.Validate(time.Now().UTC()); err != nil {
		var valErr *medical.ValidationError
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

	entity := input.ToMedicalRecord(id, time.Now().UTC())
	updated, err := s.store.Update(r.Context(), entity)
	if errors.Is(err, medical.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Medical record not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("update medical record", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "medical.update", "medical_record", updated.ID.String()) {
		return
	}

	s.respond(w, http.StatusOK, newMedicalResponse(updated))
}

func (s *Server) handleListMedicalRecords(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Medical data is unavailable", nil)
		return
	}

	filter, errDetails := parseMedicalListFilter(r)
	if len(errDetails) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid query parameters", errDetails)
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.forbidden(w, r, "medical.list", "")
		return
	}
	full := s.authorizer.Can(principal, policy.MedicalRead)
	summary := s.authorizer.Can(principal, policy.MedicalSummary)
	own := s.authorizer.Can(principal, policy.MedicalOwn)
	if !full && !summary {
		if !own || principal.PlayerID == nil {
			s.forbidden(w, r, "medical.list", "")
			return
		}
		if filter.PlayerID == nil {
			filter.PlayerID = principal.PlayerID
		} else if *filter.PlayerID != *principal.PlayerID {
			s.forbidden(w, r, "medical.list", "")
			return
		}
	}

	result, err := s.store.List(r.Context(), filter)
	if err != nil {
		s.logger.Error("list medical records", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	if !s.recordAudit(w, r, "medical.list", "medical_record", "") {
		return
	}

	if summary && !full {
		items := make([]medicalSummaryResponse, 0, len(result.Records))
		for _, m := range result.Records {
			items = append(items, newMedicalSummaryResponse(m))
		}
		s.respond(w, http.StatusOK, medicalSummaryListResponse{
			Items:  items,
			Total:  result.Total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		})
		return
	}

	items := make([]medicalResponse, 0, len(result.Records))
	for _, m := range result.Records {
		items = append(items, newMedicalResponse(m))
	}

	s.respond(w, http.StatusOK, medicalListResponse{
		Items:  items,
		Total:  result.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func parseMedicalListFilter(r *http.Request) (medical.ListFilter, []errorDetail) {
	var details []errorDetail
	query := r.URL.Query()

	for key := range query {
		switch key {
		case "player_id", "availability_status", "rehabilitation_status", "recovery_status", "from", "to", "limit", "offset", "sort":
		default:
			details = append(details, errorDetail{Field: key, Reason: "unknown_parameter"})
		}
	}

	filter := medical.ListFilter{
		Limit:  50,
		Offset: 0,
		Sort:   "-injury_date",
	}

	if raw := query.Get("player_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, errorDetail{Field: "player_id", Reason: "invalid_format"})
		} else {
			filter.PlayerID = &id
		}
	}

	if raw := query.Get("availability_status"); raw != "" {
		st := medical.AvailabilityStatus(raw)
		if !st.Valid() {
			details = append(details, errorDetail{Field: "availability_status", Reason: "invalid_status"})
		} else {
			filter.AvailabilityStatus = &st
		}
	}

	if raw := query.Get("rehabilitation_status"); raw != "" {
		st := medical.RehabilitationStatus(raw)
		if !st.Valid() {
			details = append(details, errorDetail{Field: "rehabilitation_status", Reason: "invalid_status"})
		} else {
			filter.RehabilitationStatus = &st
		}
	}

	if raw := query.Get("recovery_status"); raw != "" {
		st := medical.RecoveryStatus(raw)
		if !st.Valid() {
			details = append(details, errorDetail{Field: "recovery_status", Reason: "invalid_status"})
		} else {
			filter.RecoveryStatus = &st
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
		case "injury_date", "-injury_date",
			"created_at", "-created_at":
			filter.Sort = raw
		default:
			details = append(details, errorDetail{Field: "sort", Reason: "unsupported_sort"})
		}
	}

	return filter, details
}

// optionalRehab converts an absent JSON status to nil. A provider record has no
// rehabilitation stage, and an empty string must not be mistaken for one.
func optionalRehab(raw string) *medical.RehabilitationStatus {
	if raw == "" {
		return nil
	}
	status := medical.RehabilitationStatus(raw)
	return &status
}

// optionalRecovery converts an absent JSON status to nil.
func optionalRecovery(raw string) *medical.RecoveryStatus {
	if raw == "" {
		return nil
	}
	status := medical.RecoveryStatus(raw)
	return &status
}
