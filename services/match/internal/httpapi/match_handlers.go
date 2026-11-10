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
	"github.com/ridhomul/Bobola/services/match/internal/match"
	"github.com/ridhomul/Bobola/services/match/internal/policy"
)

const maxMatchBodyBytes = 1 << 20

type matchRequest struct {
	Opponent     string  `json:"opponent"`
	Competition  string  `json:"competition"`
	MatchDate    string  `json:"match_date"`
	Venue        *string `json:"venue"`
	HomeAway     string  `json:"home_away"`
	MatchStatus  string  `json:"match_status"`
	GoalsFor     *int    `json:"goals_for"`
	GoalsAgainst *int    `json:"goals_against"`
}

type matchResponse struct {
	ID           string  `json:"id"`
	Opponent     string  `json:"opponent"`
	Competition  string  `json:"competition"`
	MatchDate    string  `json:"match_date"`
	Venue        *string `json:"venue"`
	HomeAway     string  `json:"home_away"`
	MatchStatus  string  `json:"match_status"`
	GoalsFor     *int    `json:"goals_for"`
	GoalsAgainst *int    `json:"goals_against"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type matchListResponse struct {
	Items  []matchResponse `json:"items"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

func (s *Server) handleListMatches(w http.ResponseWriter, r *http.Request) {
	if s.matches == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Match data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MatchRead) {
		return
	}

	filter, err := parseMatchListFilter(r)
	if err != nil {
		s.writeMatchValidationError(w, r, err)
		return
	}

	result, err := s.matches.List(r.Context(), filter)
	if err != nil {
		s.writeMatchStoreError(w, r, "list matches", err)
		return
	}

	items := make([]matchResponse, 0, len(result.Matches))
	for _, item := range result.Matches {
		items = append(items, newMatchResponse(item))
	}

	s.respond(w, http.StatusOK, matchListResponse{
		Items:  items,
		Total:  result.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func (s *Server) handleCreateMatch(w http.ResponseWriter, r *http.Request) {
	if s.matches == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Match data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MatchCreate) {
		return
	}

	request, ok := s.decodeMatchRequest(w, r)
	if !ok {
		return
	}

	input, err := request.toInput()
	if err != nil {
		s.writeMatchValidationError(w, r, err)
		return
	}
	input = input.Normalize()
	if err := input.Validate(time.Now().UTC()); err != nil {
		s.writeMatchValidationError(w, r, err)
		return
	}

	created, err := s.matches.Create(r.Context(), matchFromInput(uuid.New(), input))
	if err != nil {
		s.writeMatchStoreError(w, r, "create match", err)
		return
	}

	w.Header().Set("Location", "/api/v1/matches/"+created.ID.String())
	s.respond(w, http.StatusCreated, newMatchResponse(created))
}

func (s *Server) handleGetMatch(w http.ResponseWriter, r *http.Request) {
	if s.matches == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Match data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MatchRead) {
		return
	}

	id, ok := canonicalMatchID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid match ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	found, err := s.matches.GetByID(r.Context(), id)
	if err != nil {
		s.writeMatchStoreError(w, r, "get match", err)
		return
	}

	s.respond(w, http.StatusOK, newMatchResponse(found))
}

func (s *Server) handleUpdateMatch(w http.ResponseWriter, r *http.Request) {
	if s.matches == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Match data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.MatchUpdate) {
		return
	}

	id, ok := canonicalMatchID(r.PathValue("id"))
	if !ok {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid match ID",
			[]errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	request, ok := s.decodeMatchRequest(w, r)
	if !ok {
		return
	}

	input, err := request.toInput()
	if err != nil {
		s.writeMatchValidationError(w, r, err)
		return
	}
	input = input.Normalize()
	if err := input.Validate(time.Now().UTC()); err != nil {
		s.writeMatchValidationError(w, r, err)
		return
	}

	current, err := s.matches.GetByID(r.Context(), id)
	if err != nil {
		s.writeMatchStoreError(w, r, "get match for update", err)
		return
	}

	if current.Status != input.Status && !match.CanTransition(current.Status, input.Status) {
		s.respondError(w, r, http.StatusConflict, "conflict",
			"Invalid match status transition",
			[]errorDetail{{Field: "match_status", Reason: "invalid_transition"}})
		return
	}

	updated, err := s.matches.Update(r.Context(), matchFromInput(id, input))
	if err != nil {
		s.writeMatchStoreError(w, r, "update match", err)
		return
	}

	s.respond(w, http.StatusOK, newMatchResponse(updated))
}

func (s *Server) decodeMatchRequest(w http.ResponseWriter, r *http.Request) (matchRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxMatchBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request matchRequest
	if err := decoder.Decode(&request); err != nil {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid JSON body",
			[]errorDetail{{Field: "body", Reason: "invalid_format"}})
		return matchRequest{}, false
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid JSON body",
			[]errorDetail{{Field: "body", Reason: "invalid_format"}})
		return matchRequest{}, false
	}

	return request, true
}

func (s *Server) writeMatchValidationError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *match.ValidationError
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

func (s *Server) writeMatchStoreError(w http.ResponseWriter, r *http.Request, operation string, err error) {
	if errors.Is(err, match.ErrNotFound) {
		s.respondError(w, r, http.StatusNotFound, "not_found", "Match not found", nil)
		return
	}

	s.logger.Error(operation,
		"error", err,
		"request_id", requestIDFromContext(r.Context()),
	)
	s.respondError(w, r, http.StatusInternalServerError, "internal_error",
		"Internal server error", nil)
}

func (request matchRequest) toInput() (match.Input, error) {
	var matchDate time.Time
	if request.MatchDate != "" {
		parsed, err := time.Parse("2006-01-02", request.MatchDate)
		if err != nil {
			return match.Input{}, &match.ValidationError{
				Fields: []match.FieldError{{
					Field:  "match_date",
					Reason: "invalid_format",
				}},
			}
		}
		matchDate = parsed
	}

	return match.Input{
		Opponent:     request.Opponent,
		Competition:  request.Competition,
		MatchDate:    matchDate,
		Venue:        request.Venue,
		HomeAway:     match.HomeAway(request.HomeAway),
		Status:       match.Status(request.MatchStatus),
		GoalsFor:     request.GoalsFor,
		GoalsAgainst: request.GoalsAgainst,
	}, nil
}

func matchFromInput(id uuid.UUID, input match.Input) match.Match {
	return match.Match{
		ID:           id,
		Opponent:     input.Opponent,
		Competition:  input.Competition,
		MatchDate:    input.MatchDate,
		Venue:        input.Venue,
		HomeAway:     input.HomeAway,
		Status:       input.Status,
		GoalsFor:     input.GoalsFor,
		GoalsAgainst: input.GoalsAgainst,
	}
}

func newMatchResponse(value match.Match) matchResponse {
	return matchResponse{
		ID:           value.ID.String(),
		Opponent:     value.Opponent,
		Competition:  value.Competition,
		MatchDate:    value.MatchDate.Format("2006-01-02"),
		Venue:        value.Venue,
		HomeAway:     string(value.HomeAway),
		MatchStatus:  string(value.Status),
		GoalsFor:     value.GoalsFor,
		GoalsAgainst: value.GoalsAgainst,
		CreatedAt:    value.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    value.UpdatedAt.Format(time.RFC3339),
	}
}

func parseMatchListFilter(r *http.Request) (match.ListFilter, error) {
	query := r.URL.Query()
	allowed := map[string]bool{
		"limit":        true,
		"offset":       true,
		"q":            true,
		"match_status": true,
		"home_away":    true,
		"from":         true,
		"to":           true,
		"sort":         true,
	}

	for key := range query {
		if !allowed[key] {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{
					Field:  key,
					Reason: "unknown_parameter",
				}},
			}
		}
	}

	filter := match.ListFilter{
		Limit:  50,
		Offset: 0,
		Sort:   "-match_date",
	}

	if raw := query.Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 200 {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "limit", Reason: "out_of_range"}},
			}
		}
		filter.Limit = value
	}

	if raw := query.Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "offset", Reason: "out_of_range"}},
			}
		}
		filter.Offset = value
	}

	if raw := strings.TrimSpace(query.Get("q")); raw != "" {
		if len(raw) > 200 {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "q", Reason: "out_of_range"}},
			}
		}
		filter.Query = raw
	}

	if raw := query.Get("match_status"); raw != "" {
		status := match.Status(raw)
		if !status.Valid() {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{
					Field:  "match_status",
					Reason: "invalid_value",
				}},
			}
		}
		filter.Status = &status
	}

	if raw := query.Get("home_away"); raw != "" {
		side := match.HomeAway(raw)
		if !side.Valid() {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{
					Field:  "home_away",
					Reason: "invalid_value",
				}},
			}
		}
		filter.HomeAway = &side
	}

	if raw := query.Get("from"); raw != "" {
		value, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "from", Reason: "invalid_format"}},
			}
		}
		filter.From = &value
	}

	if raw := query.Get("to"); raw != "" {
		value, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "to", Reason: "invalid_format"}},
			}
		}
		filter.To = &value
	}

	if raw := query.Get("sort"); raw != "" {
		sort := strings.TrimPrefix(raw, "-")
		switch sort {
		case "match_date", "opponent", "competition", "created_at", "updated_at":
			filter.Sort = raw
		default:
			return match.ListFilter{}, &match.ValidationError{
				Fields: []match.FieldError{{Field: "sort", Reason: "invalid_value"}},
			}
		}
	}

	return filter, nil
}

func canonicalMatchID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil || id.String() != raw {
		return uuid.UUID{}, false
	}
	return id, true
}
