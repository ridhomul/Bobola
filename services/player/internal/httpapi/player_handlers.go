package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/player"
	"github.com/ridhomul/Bobola/services/player/internal/policy"
)

const maxPlayerBodyBytes = 1 << 20

type playerRequest struct {
	FullName          string   `json:"full_name"`
	DateOfBirth       string   `json:"date_of_birth"`
	Nationality       string   `json:"nationality"`
	Position          string   `json:"position"`
	DominantFoot      string   `json:"dominant_foot"`
	HeightCM          *int     `json:"height_cm"`
	WeightKG          *float64 `json:"weight_kg"`
	JerseyNumber      *int     `json:"jersey_number"`
	CurrentClubStatus string   `json:"current_club_status"`
}

type playerResponse struct {
	ID                string   `json:"id"`
	FullName          string   `json:"full_name"`
	DateOfBirth       string   `json:"date_of_birth"`
	Nationality       string   `json:"nationality"`
	Position          string   `json:"position"`
	DominantFoot      string   `json:"dominant_foot"`
	HeightCM          *int     `json:"height_cm"`
	WeightKG          *float64 `json:"weight_kg"`
	JerseyNumber      *int     `json:"jersey_number"`
	CurrentClubStatus string   `json:"current_club_status"`
	ArchivedAt        *string  `json:"archived_at"`
	ProfilePhotoURL   *string  `json:"profile_photo_url"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
}

type playerListResponse struct {
	Items  []playerResponse `json:"items"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

func (s *Server) handleListPlayers(w http.ResponseWriter, r *http.Request) {
	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.PlayerRead) {
		return
	}

	filter, err := parsePlayerListFilter(r)
	if err != nil {
		s.writeValidationError(w, r, err)
		return
	}

	result, err := s.players.List(r.Context(), filter)
	if err != nil {
		s.writePlayerStoreError(w, r, "list players", err)
		return
	}

	items := make([]playerResponse, 0, len(result.Players))
	for _, item := range result.Players {
		items = append(items, newPlayerResponse(item))
	}

	s.respond(w, http.StatusOK, playerListResponse{
		Items:  items,
		Total:  result.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func (s *Server) handleCreatePlayer(w http.ResponseWriter, r *http.Request) {
	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.PlayerCreate) {
		return
	}

	request, ok := s.decodePlayerRequest(w, r)
	if !ok {
		return
	}

	input, err := request.toInput()
	if err != nil {
		s.writeValidationError(w, r, err)
		return
	}
	input = input.Normalize()
	if err := input.Validate(time.Now().UTC()); err != nil {
		s.writeValidationError(w, r, err)
		return
	}

	created, err := s.players.Create(r.Context(),
		playerFromInput(uuid.New(), input))
	if err != nil {
		s.writePlayerStoreError(w, r, "create player", err)
		return
	}

	if !s.recordAudit(w, r, "player.create", "player", created.ID.String()) {
		return
	}

	w.Header().Set("Location", "/api/v1/players/"+created.ID.String())
	s.respond(w, http.StatusCreated, newPlayerResponse(created))
}

func (s *Server) handleGetPlayer(w http.ResponseWriter, r *http.Request) {
	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePlayerRead(w, r, id) {
		return
	}

	found, err := s.players.GetByID(r.Context(), id)
	if err != nil {
		s.writePlayerStoreError(w, r, "get player", err)
		return
	}

	s.respond(w, http.StatusOK, newPlayerResponse(found))
}

func (s *Server) handleUpdatePlayer(w http.ResponseWriter, r *http.Request) {
	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePermission(w, r, policy.PlayerUpdate) {
		return
	}

	request, ok := s.decodePlayerRequest(w, r)
	if !ok {
		return
	}

	input, err := request.toInput()
	if err != nil {
		s.writeValidationError(w, r, err)
		return
	}
	input = input.Normalize()
	if err := input.Validate(time.Now().UTC()); err != nil {
		s.writeValidationError(w, r, err)
		return
	}

	updated, err := s.players.Update(r.Context(), playerFromInput(id, input))
	if err != nil {
		s.writePlayerStoreError(w, r, "update player", err)
		return
	}

	if !s.recordAudit(w, r, "player.update", "player", updated.ID.String()) {
		return
	}

	s.respond(w, http.StatusOK, newPlayerResponse(updated))
}

func (s *Server) handleArchivePlayer(w http.ResponseWriter, r *http.Request) {
	if s.players == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Player data is unavailable", nil)
		return
	}

	id, ok := canonicalPlayerID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid player ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	if !s.requirePermission(w, r, policy.PlayerArchive) {
		return
	}

	if _, err := s.players.Archive(r.Context(), id); err != nil {
		s.writePlayerStoreError(w, r, "archive player", err)
		return
	}

	if !s.recordAudit(w, r, "player.archive", "player", id.String()) {
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) decodePlayerRequest(w http.ResponseWriter, r *http.Request) (playerRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPlayerBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request playerRequest
	if err := decoder.Decode(&request); err != nil {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid JSON body",
			[]errorDetail{{Field: "body", Reason: "invalid_format"}})
		return playerRequest{}, false
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid JSON body",
			[]errorDetail{{Field: "body", Reason: "invalid_format"}})
		return playerRequest{}, false
	}

	return request, true
}

func (s *Server) writeValidationError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *player.ValidationError
	if errors.As(err, &validation) {
		details := make([]errorDetail, 0, len(validation.Fields))
		for _, field := range validation.Fields {
			details = append(details, errorDetail{
				Field:  field.Field,
				Reason: field.Reason,
			})
		}
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Request validation failed", details)
		return
	}

	s.respondError(w, r, http.StatusBadRequest, "validation_error",
		"Request validation failed", nil)
}

func (s *Server) writePlayerStoreError(w http.ResponseWriter, r *http.Request, operation string, err error) {
	switch {
	case errors.Is(err, player.ErrNotFound):
		s.respondError(w, r, http.StatusNotFound, "not_found", "Player not found", nil)
	case errors.Is(err, player.ErrJerseyConflict):
		s.respondError(w, r, http.StatusConflict, "conflict",
			"Jersey number is already in use",
			[]errorDetail{{Field: "jersey_number", Reason: "duplicate"}})
	default:
		s.logger.Error(operation,
			"error", err,
			"request_id", requestIDFromContext(r.Context()),
		)
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
	}
}

func (request playerRequest) toInput() (player.Input, error) {
	var dateOfBirth time.Time
	if request.DateOfBirth != "" {
		parsed, err := time.Parse("2006-01-02", request.DateOfBirth)
		if err != nil {
			return player.Input{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "date_of_birth",
					Reason: "invalid_format",
				}},
			}
		}
		dateOfBirth = parsed
	}

	return player.Input{
		FullName:          request.FullName,
		DateOfBirth:       dateOfBirth,
		Nationality:       request.Nationality,
		Position:          player.Position(request.Position),
		DominantFoot:      player.DominantFoot(request.DominantFoot),
		HeightCM:          request.HeightCM,
		WeightKG:          request.WeightKG,
		JerseyNumber:      request.JerseyNumber,
		CurrentClubStatus: player.ClubStatus(request.CurrentClubStatus),
	}, nil
}

func playerFromInput(id uuid.UUID, input player.Input) player.Player {
	return player.Player{
		ID:                id,
		FullName:          input.FullName,
		DateOfBirth:       input.DateOfBirth,
		Nationality:       input.Nationality,
		Position:          input.Position,
		DominantFoot:      input.DominantFoot,
		HeightCM:          input.HeightCM,
		WeightKG:          input.WeightKG,
		JerseyNumber:      input.JerseyNumber,
		CurrentClubStatus: input.CurrentClubStatus,
	}
}

func newPlayerResponse(value player.Player) playerResponse {
	var archivedAt *string
	if value.ArchivedAt != nil {
		formatted := value.ArchivedAt.Format(time.RFC3339)
		archivedAt = &formatted
	}

	var profilePhotoURL *string
	if value.ProfilePhotoPath != nil {
		url := "/api/v1/players/" + value.ID.String() + "/photo"
		profilePhotoURL = &url
	}

	return playerResponse{
		ID:                value.ID.String(),
		FullName:          value.FullName,
		DateOfBirth:       value.DateOfBirth.Format("2006-01-02"),
		Nationality:       value.Nationality,
		Position:          string(value.Position),
		DominantFoot:      string(value.DominantFoot),
		HeightCM:          value.HeightCM,
		WeightKG:          value.WeightKG,
		JerseyNumber:      value.JerseyNumber,
		CurrentClubStatus: string(value.CurrentClubStatus),
		ArchivedAt:        archivedAt,
		ProfilePhotoURL:   profilePhotoURL,
		CreatedAt:         value.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         value.UpdatedAt.Format(time.RFC3339),
	}
}

func parsePlayerListFilter(r *http.Request) (player.ListFilter, error) {
	query := r.URL.Query()
	allowed := map[string]bool{
		"limit":               true,
		"offset":              true,
		"q":                   true,
		"position":            true,
		"current_club_status": true,
		"archived":            true,
		"sort":                true,
	}

	for key := range query {
		if !allowed[key] {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  key,
					Reason: "unknown_parameter",
				}},
			}
		}
	}

	filter := player.ListFilter{
		Limit:    50,
		Offset:   0,
		Archived: "false",
		Sort:     "full_name",
	}

	if raw := query.Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 200 {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "limit",
					Reason: "out_of_range",
				}},
			}
		}
		filter.Limit = value
	}

	if raw := query.Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "offset",
					Reason: "out_of_range",
				}},
			}
		}
		filter.Offset = value
	}

	if raw := strings.TrimSpace(query.Get("q")); raw != "" {
		if len(raw) > 200 {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "q",
					Reason: "out_of_range",
				}},
			}
		}
		filter.Query = raw
	}

	if raw := query.Get("position"); raw != "" {
		position := player.Position(raw)
		if !position.Valid() {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "position",
					Reason: "invalid_value",
				}},
			}
		}
		filter.Position = &position
	}

	if raw := query.Get("current_club_status"); raw != "" {
		status := player.ClubStatus(raw)
		if !status.Valid() {
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "current_club_status",
					Reason: "invalid_value",
				}},
			}
		}
		filter.ClubStatus = &status
	}

	if raw := query.Get("archived"); raw != "" {
		switch raw {
		case "false", "true", "all":
			filter.Archived = raw
		default:
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "archived",
					Reason: "invalid_value",
				}},
			}
		}
	}

	if raw := query.Get("sort"); raw != "" {
		sort := strings.TrimPrefix(raw, "-")
		switch sort {
		case "full_name", "date_of_birth", "jersey_number", "created_at", "updated_at":
			filter.Sort = raw
		default:
			return player.ListFilter{}, &player.ValidationError{
				Fields: []player.FieldError{{
					Field:  "sort",
					Reason: "invalid_value",
				}},
			}
		}
	}

	return filter, nil
}

func canonicalPlayerID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil || id.String() != raw {
		return uuid.UUID{}, false
	}
	return id, true
}
