package match

import (
	"errors"
	"testing"
	"time"
)

func validInput() Input {
	venue := "  Synthetic Stadium "
	return Input{
		Opponent:    "  Synthetic   Opponent ",
		Competition: "Synthetic League",
		MatchDate:   time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		Venue:       &venue,
		HomeAway:    Home,
		Status:      StatusScheduled,
	}
}

func TestInputValidate(t *testing.T) {
	if err := validInput().Validate(time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("valid input returned %v", err)
	}
}

func TestInputNormalize(t *testing.T) {
	input := validInput()
	input.Status = ""
	normalized := input.Normalize()

	if normalized.Opponent != "Synthetic Opponent" {
		t.Errorf("opponent = %q", normalized.Opponent)
	}
	if normalized.Venue == nil || *normalized.Venue != "Synthetic Stadium" {
		t.Errorf("venue = %v", normalized.Venue)
	}
	if normalized.Status != StatusScheduled {
		t.Errorf("status = %q, want scheduled", normalized.Status)
	}
}

func TestInputValidateFields(t *testing.T) {
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	future := now.AddDate(0, 0, 1)
	goalsFor := 1
	goalsAgainst := 0
	negative := -1

	tests := []struct {
		name   string
		mutate func(*Input)
		field  string
		reason string
	}{
		{
			name:   "missing opponent",
			mutate: func(input *Input) { input.Opponent = "   " },
			field:  "opponent",
			reason: "required",
		},
		{
			name:   "missing competition",
			mutate: func(input *Input) { input.Competition = "" },
			field:  "competition",
			reason: "required",
		},
		{
			name: "completed in the future",
			mutate: func(input *Input) {
				input.Status = StatusCompleted
				input.MatchDate = future
				input.GoalsFor = &goalsFor
				input.GoalsAgainst = &goalsAgainst
			},
			field:  "match_date",
			reason: "future_date",
		},
		{
			name:   "invalid home away",
			mutate: func(input *Input) { input.HomeAway = "neutral" },
			field:  "home_away",
			reason: "invalid_value",
		},
		{
			name:   "invalid status",
			mutate: func(input *Input) { input.Status = "abandoned" },
			field:  "match_status",
			reason: "invalid_value",
		},
		{
			name: "completed without score",
			mutate: func(input *Input) {
				input.Status = StatusCompleted
			},
			field:  "goals_for",
			reason: "required",
		},
		{
			name: "scheduled with score",
			mutate: func(input *Input) {
				input.GoalsFor = &goalsFor
				input.GoalsAgainst = &goalsAgainst
			},
			field:  "goals_for",
			reason: "invalid_state",
		},
		{
			name: "negative goals",
			mutate: func(input *Input) {
				input.Status = StatusCompleted
				input.GoalsFor = &negative
				input.GoalsAgainst = &goalsAgainst
			},
			field:  "goals_for",
			reason: "out_of_range",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validInput()
			test.mutate(&input)

			err := input.Validate(now)
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error = %v, want ValidationError", err)
			}
			for _, field := range validation.Fields {
				if field.Field == test.field {
					if field.Reason != test.reason {
						t.Errorf("reason = %q, want %q", field.Reason, test.reason)
					}
					return
				}
			}
			t.Errorf("no detail for %q: %+v", test.field, validation.Fields)
		})
	}
}
