package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/performance/internal/auth"
	"github.com/ridhomul/Bobola/services/performance/internal/performance"
	"github.com/ridhomul/Bobola/services/performance/internal/policy"
	"github.com/ridhomul/Bobola/services/performance/internal/reference"
)

const maxPerformanceBodyBytes = 1 << 20 // 1 MB

type performanceRequest struct {
	PlayerID        string `json:"player_id"`
	MatchID         string `json:"match_id"`
	MatchDate       string `json:"match_date,omitempty"`
	MinutesPlayed   *int   `json:"minutes_played"`
	Goals           *int   `json:"goals"`
	Assists         *int   `json:"assists"`
	PassesCompleted *int   `json:"passes_completed"`
	PassesAttempted *int   `json:"passes_attempted"`
	KeyPasses       *int   `json:"key_passes,omitempty"`
	Tackles         *int   `json:"tackles"`
	Interceptions   *int   `json:"interceptions"`
	Clearances      *int   `json:"clearances"`
	Shots           *int   `json:"shots,omitempty"`
	ShotsOnTarget   *int   `json:"shots_on_target,omitempty"`
	YellowCards     *int   `json:"yellow_cards,omitempty"`
	RedCards        *int   `json:"red_cards,omitempty"`
}

type performanceResponse struct {
	ID                     string  `json:"id"`
	PlayerID               string  `json:"player_id"`
	MatchID                string  `json:"match_id"`
	MatchDate              string  `json:"match_date"`
	MinutesPlayed          int     `json:"minutes_played"`
	Goals                  int     `json:"goals"`
	Assists                int     `json:"assists"`
	PassesCompleted        int     `json:"passes_completed"`
	PassesAttempted        int     `json:"passes_attempted"`
	PassAccuracyPercentage float64 `json:"pass_accuracy_percentage"`
	KeyPasses              int     `json:"key_passes"`
	Tackles                int     `json:"tackles"`
	Interceptions          int     `json:"interceptions"`
	Clearances             int     `json:"clearances"`
	Shots                  int     `json:"shots"`
	ShotsOnTarget          int     `json:"shots_on_target"`
	YellowCards            int     `json:"yellow_cards"`
	RedCards               int     `json:"red_cards"`
	CreatedAt              string  `json:"created_at"`
	UpdatedAt              string  `json:"updated_at"`
}

type performanceListResponse struct {
	Items  []performanceResponse `json:"items"`
	Total  int                   `json:"total"`
	Limit  int                   `json:"limit"`
	Offset int                   `json:"offset"`
}

type performanceSummaryResponse struct {
	PlayerID               string  `json:"player_id"`
	MatchesPlayed          int     `json:"matches_played"`
	TotalMinutesPlayed     int     `json:"total_minutes_played"`
	TotalGoals             int     `json:"total_goals"`
	TotalAssists           int     `json:"total_assists"`
	TotalPassesCompleted   int     `json:"total_passes_completed"`
	TotalPassesAttempted   int     `json:"total_passes_attempted"`
	PassAccuracyPercentage float64 `json:"pass_accuracy_percentage"`
	TotalKeyPasses         int     `json:"total_key_passes"`
	TotalTackles           int     `json:"total_tackles"`
	TotalInterceptions     int     `json:"total_interceptions"`
	TotalClearances        int     `json:"total_clearances"`
	TotalShots             int     `json:"total_shots"`
	TotalShotsOnTarget     int     `json:"total_shots_on_target"`
	TotalYellowCards       int     `json:"total_yellow_cards"`
	TotalRedCards          int     `json:"total_red_cards"`
}

func round2(val float64) float64 {
	return math.Round(val*100) / 100
}

func newPerformanceResponse(p performance.Performance) performanceResponse {
	return performanceResponse{
		ID:                     p.ID.String(),
		PlayerID:               p.PlayerID.String(),
		MatchID:                p.MatchID.String(),
		MatchDate:              p.MatchDate.Format("2006-01-02"),
		MinutesPlayed:          p.MinutesPlayed,
		Goals:                  p.Goals,
		Assists:                p.Assists,
		PassesCompleted:        p.PassesCompleted,
		PassesAttempted:        p.PassesAttempted,
		PassAccuracyPercentage: round2(p.PassAccuracyPercentage()),
		KeyPasses:              p.KeyPasses,
		Tackles:                p.Tackles,
		Interceptions:          p.Interceptions,
		Clearances:             p.Clearances,
		Shots:                  p.Shots,
		ShotsOnTarget:          p.ShotsOnTarget,
		YellowCards:            p.YellowCards,
		RedCards:               p.RedCards,
		CreatedAt:              p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:              p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) handleCreatePerformance(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Performance data is unavailable", nil)
		return
	}

	if !s.requirePermission(w, r, policy.PerformanceCreate) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPerformanceBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req performanceRequest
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

	matchUUID, err := uuid.Parse(req.MatchID)
	if err != nil || matchUUID == uuid.Nil {
		validationFields = append(validationFields, errorDetail{Field: "match_id", Reason: "invalid_format"})
	}

	var reqMatchDate *time.Time
	if req.MatchDate != "" {
		d, err := time.Parse("2006-01-02", req.MatchDate)
		if err != nil {
			validationFields = append(validationFields, errorDetail{Field: "match_date", Reason: "invalid_format"})
		} else {
			reqMatchDate = &d
		}
	}

	input := performance.Input{
		PlayerID:        playerUUID,
		MatchID:         matchUUID,
		MinutesPlayed:   req.MinutesPlayed,
		Goals:           req.Goals,
		Assists:         req.Assists,
		PassesCompleted: req.PassesCompleted,
		PassesAttempted: req.PassesAttempted,
		KeyPasses:       req.KeyPasses,
		Tackles:         req.Tackles,
		Interceptions:   req.Interceptions,
		Clearances:      req.Clearances,
		Shots:           req.Shots,
		ShotsOnTarget:   req.ShotsOnTarget,
		YellowCards:     req.YellowCards,
		RedCards:        req.RedCards,
	}

	if err := input.Validate(); err != nil {
		var valErr *performance.ValidationError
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

	// Cross-domain reference validation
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
				"Cannot record performance for an archived player", []errorDetail{{Field: "player_id", Reason: "archived"}})
			return
		}
		if errors.Is(err, reference.ErrUnavailable) || (err != nil && !errors.Is(err, reference.ErrNotFound)) {
			s.logger.Error("validate player reference", "error", err, "request_id", requestIDFromContext(r.Context()))
			s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
				"Player service is unavailable", nil)
			return
		}

		matchRef, err := s.validator.ValidateMatch(ctx, matchUUID)
		if errors.Is(err, reference.ErrNotFound) {
			s.respondError(w, r, http.StatusBadRequest, "validation_error",
				"Referenced match not found", []errorDetail{{Field: "match_id", Reason: "not_found"}})
			return
		}
		if errors.Is(err, reference.ErrUnavailable) || (err != nil && !errors.Is(err, reference.ErrNotFound)) {
			s.logger.Error("validate match reference", "error", err, "request_id", requestIDFromContext(r.Context()))
			s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
				"Match service is unavailable", nil)
			return
		}

		// Resolve match date
		if reqMatchDate == nil {
			if matchRef.MatchDate != nil {
				reqMatchDate = matchRef.MatchDate
			} else {
				// Default to current date if match reference did not return date
				now := time.Now().UTC()
				reqMatchDate = &now
			}
		}
	} else if reqMatchDate == nil {
		now := time.Now().UTC()
		reqMatchDate = &now
	}

	newID := uuid.New()
	now := time.Now().UTC()
	entity := input.ToPerformance(newID, *reqMatchDate, now)

	created, err := s.store.Create(r.Context(), entity)
	if errors.Is(err, performance.ErrDuplicateMatch) {
		s.respondError(w, r, http.StatusConflict, "conflict",
			"Performance record already exists for this player and match", nil)
		return
	}
	if err != nil {
		s.logger.Error("create performance", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/v1/performances/%s", created.ID.String()))
	s.respond(w, http.StatusCreated, newPerformanceResponse(created))
}

func (s *Server) handleGetPerformance(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Performance data is unavailable", nil)
		return
	}

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid performance ID", []errorDetail{{Field: "id", Reason: "invalid_format"}})
		return
	}

	item, err := s.store.GetByID(r.Context(), id)
	if errors.Is(err, performance.ErrNotFound) {
		principal, _ := auth.PrincipalFromContext(r.Context())
		if !s.authorizer.Can(principal, policy.PerformanceRead) {
			s.respondError(w, r, http.StatusForbidden, "forbidden",
				"You do not have permission to do that.", nil)
			return
		}
		s.respondError(w, r, http.StatusNotFound, "not_found", "Performance record not found", nil)
		return
	}
	if err != nil {
		s.logger.Error("get performance", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok || !s.canReadPerformance(principal, item.PlayerID) {
		s.respondError(w, r, http.StatusForbidden, "forbidden",
			"You do not have permission to do that.", nil)
		return
	}

	s.respond(w, http.StatusOK, newPerformanceResponse(item))
}

func (s *Server) handleListPerformances(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Performance data is unavailable", nil)
		return
	}

	filter, errDetails := parseListFilter(r)
	if len(errDetails) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid query parameters", errDetails)
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.respondError(w, r, http.StatusForbidden, "forbidden",
			"You do not have permission to do that.", nil)
		return
	}
	if !s.authorizer.Can(principal, policy.PerformanceRead) {
		if !s.authorizer.Can(principal, policy.PerformanceOwn) || principal.PlayerID == nil {
			s.respondError(w, r, http.StatusForbidden, "forbidden",
				"You do not have permission to do that.", nil)
			return
		}
		if filter.PlayerID == nil {
			filter.PlayerID = principal.PlayerID
		} else if *filter.PlayerID != *principal.PlayerID {
			s.respondError(w, r, http.StatusForbidden, "forbidden",
				"You do not have permission to do that.", nil)
			return
		}
	}

	result, err := s.store.List(r.Context(), filter)
	if err != nil {
		s.logger.Error("list performances", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	items := make([]performanceResponse, 0, len(result.Performances))
	for _, p := range result.Performances {
		items = append(items, newPerformanceResponse(p))
	}

	s.respond(w, http.StatusOK, performanceListResponse{
		Items:  items,
		Total:  result.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func (s *Server) handleSummaryPerformances(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "dependency_unavailable",
			"Performance data is unavailable", nil)
		return
	}

	filter, errDetails := parseSummaryFilter(r)
	if len(errDetails) > 0 {
		s.respondError(w, r, http.StatusBadRequest, "validation_error",
			"Invalid query parameters", errDetails)
		return
	}

	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		s.respondError(w, r, http.StatusForbidden, "forbidden",
			"You do not have permission to do that.", nil)
		return
	}
	if !s.authorizer.Can(principal, policy.PerformanceRead) {
		if !s.authorizer.Can(principal, policy.PerformanceOwn) ||
			principal.PlayerID == nil ||
			filter.PlayerID != *principal.PlayerID {
			s.respondError(w, r, http.StatusForbidden, "forbidden",
				"You do not have permission to do that.", nil)
			return
		}
	}

	summary, err := s.store.Summary(r.Context(), filter)
	if err != nil {
		s.logger.Error("calculate summary", "error", err, "request_id", requestIDFromContext(r.Context()))
		s.respondError(w, r, http.StatusInternalServerError, "internal_error",
			"Internal server error", nil)
		return
	}

	s.respond(w, http.StatusOK, performanceSummaryResponse{
		PlayerID:               summary.PlayerID.String(),
		MatchesPlayed:          summary.MatchesPlayed,
		TotalMinutesPlayed:     summary.TotalMinutesPlayed,
		TotalGoals:             summary.TotalGoals,
		TotalAssists:           summary.TotalAssists,
		TotalPassesCompleted:   summary.TotalPassesCompleted,
		TotalPassesAttempted:   summary.TotalPassesAttempted,
		PassAccuracyPercentage: round2(summary.PassAccuracyPercentage),
		TotalKeyPasses:         summary.TotalKeyPasses,
		TotalTackles:           summary.TotalTackles,
		TotalInterceptions:     summary.TotalInterceptions,
		TotalClearances:        summary.TotalClearances,
		TotalShots:             summary.TotalShots,
		TotalShotsOnTarget:     summary.TotalShotsOnTarget,
		TotalYellowCards:       summary.TotalYellowCards,
		TotalRedCards:          summary.TotalRedCards,
	})
}

func parseListFilter(r *http.Request) (performance.ListFilter, []errorDetail) {
	var details []errorDetail
	query := r.URL.Query()

	for key := range query {
		switch key {
		case "player_id", "match_id", "from", "to", "limit", "offset", "sort":
		default:
			details = append(details, errorDetail{Field: key, Reason: "unknown_parameter"})
		}
	}

	filter := performance.ListFilter{
		Limit:  50,
		Offset: 0,
		Sort:   "-match_date",
	}

	if raw := query.Get("player_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, errorDetail{Field: "player_id", Reason: "invalid_format"})
		} else {
			filter.PlayerID = &id
		}
	}

	if raw := query.Get("match_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, errorDetail{Field: "match_id", Reason: "invalid_format"})
		} else {
			filter.MatchID = &id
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
		case "match_date", "-match_date",
			"minutes_played", "-minutes_played",
			"goals", "-goals",
			"assists", "-assists",
			"created_at", "-created_at":
			filter.Sort = raw
		default:
			details = append(details, errorDetail{Field: "sort", Reason: "unsupported_sort"})
		}
	}

	return filter, details
}

func parseSummaryFilter(r *http.Request) (performance.SummaryFilter, []errorDetail) {
	var details []errorDetail
	query := r.URL.Query()

	for key := range query {
		switch key {
		case "player_id", "from", "to":
		default:
			details = append(details, errorDetail{Field: key, Reason: "unknown_parameter"})
		}
	}

	var filter performance.SummaryFilter

	rawPlayer := query.Get("player_id")
	if rawPlayer == "" {
		details = append(details, errorDetail{Field: "player_id", Reason: "required"})
	} else {
		id, err := uuid.Parse(rawPlayer)
		if err != nil {
			details = append(details, errorDetail{Field: "player_id", Reason: "invalid_format"})
		} else {
			filter.PlayerID = id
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

	return filter, details
}
