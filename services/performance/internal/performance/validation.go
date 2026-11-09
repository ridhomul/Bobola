package performance

import (
	"time"

	"github.com/google/uuid"
)

// FieldError represents one validation failure in the ADR-0009 details shape.
type FieldError struct {
	Field  string
	Reason string
}

// ValidationError holds one or more field-level validation errors.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

// Input contains the mutable fields for creating a Performance record.
type Input struct {
	PlayerID        uuid.UUID
	MatchID         uuid.UUID
	MatchDate       time.Time
	MinutesPlayed   *int
	Goals           *int
	Assists         *int
	PassesCompleted *int
	PassesAttempted *int
	KeyPasses       *int
	Tackles         *int
	Interceptions   *int
	Clearances      *int
	Shots           *int
	ShotsOnTarget   *int
	YellowCards     *int
	RedCards        *int
}

// Validate checks the input values and returns all field failures.
func (in Input) Validate() error {
	var fields []FieldError
	add := func(field, reason string) {
		fields = append(fields, FieldError{Field: field, Reason: reason})
	}

	if in.PlayerID == uuid.Nil {
		add("player_id", "required")
	}
	if in.MatchID == uuid.Nil {
		add("match_id", "required")
	}

	if in.MinutesPlayed == nil {
		add("minutes_played", "required")
	} else if *in.MinutesPlayed < 0 || *in.MinutesPlayed > 130 {
		add("minutes_played", "out_of_range")
	}

	if in.Goals == nil {
		add("goals", "required")
	} else if *in.Goals < 0 {
		add("goals", "out_of_range")
	}

	if in.Assists == nil {
		add("assists", "required")
	} else if *in.Assists < 0 {
		add("assists", "out_of_range")
	}

	if in.PassesCompleted == nil {
		add("passes_completed", "required")
	} else if *in.PassesCompleted < 0 {
		add("passes_completed", "out_of_range")
	}

	if in.PassesAttempted == nil {
		add("passes_attempted", "required")
	} else if *in.PassesAttempted < 0 {
		add("passes_attempted", "out_of_range")
	}

	if in.PassesCompleted != nil && in.PassesAttempted != nil {
		if *in.PassesCompleted >= 0 && *in.PassesAttempted >= 0 && *in.PassesCompleted > *in.PassesAttempted {
			add("passes_completed", "exceeds_attempted")
		}
	}

	if in.KeyPasses != nil && *in.KeyPasses < 0 {
		add("key_passes", "out_of_range")
	}

	if in.Tackles == nil {
		add("tackles", "required")
	} else if *in.Tackles < 0 {
		add("tackles", "out_of_range")
	}

	if in.Interceptions == nil {
		add("interceptions", "required")
	} else if *in.Interceptions < 0 {
		add("interceptions", "out_of_range")
	}

	if in.Clearances == nil {
		add("clearances", "required")
	} else if *in.Clearances < 0 {
		add("clearances", "out_of_range")
	}

	if in.Shots != nil && *in.Shots < 0 {
		add("shots", "out_of_range")
	}

	if in.ShotsOnTarget != nil {
		if *in.ShotsOnTarget < 0 {
			add("shots_on_target", "out_of_range")
		} else if in.Shots != nil && *in.Shots >= 0 && *in.ShotsOnTarget > *in.Shots {
			add("shots_on_target", "exceeds_shots")
		}
	}

	if in.YellowCards != nil && (*in.YellowCards < 0 || *in.YellowCards > 2) {
		add("yellow_cards", "out_of_range")
	}

	if in.RedCards != nil && (*in.RedCards < 0 || *in.RedCards > 1) {
		add("red_cards", "out_of_range")
	}

	if in.YellowCards != nil && in.RedCards != nil {
		if *in.YellowCards == 2 && *in.RedCards != 1 {
			add("red_cards", "required_on_second_yellow")
		}
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// ToPerformance converts valid Input into a Performance domain entity with defaults applied.
func (in Input) ToPerformance(id uuid.UUID, matchDate time.Time, now time.Time) Performance {
	valOrZero := func(v *int) int {
		if v == nil {
			return 0
		}
		return *v
	}

	return Performance{
		ID:              id,
		PlayerID:        in.PlayerID,
		MatchID:         in.MatchID,
		MatchDate:       dateOnly(matchDate),
		MinutesPlayed:   valOrZero(in.MinutesPlayed),
		Goals:           valOrZero(in.Goals),
		Assists:         valOrZero(in.Assists),
		PassesCompleted: valOrZero(in.PassesCompleted),
		PassesAttempted: valOrZero(in.PassesAttempted),
		KeyPasses:       valOrZero(in.KeyPasses),
		Tackles:         valOrZero(in.Tackles),
		Interceptions:   valOrZero(in.Interceptions),
		Clearances:      valOrZero(in.Clearances),
		Shots:           valOrZero(in.Shots),
		ShotsOnTarget:   valOrZero(in.ShotsOnTarget),
		YellowCards:     valOrZero(in.YellowCards),
		RedCards:        valOrZero(in.RedCards),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}
