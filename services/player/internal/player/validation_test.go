package player

import (
	"errors"
	"testing"
	"time"
)

func validInput() Input {
	height := 175
	weight := 70.5
	jersey := 8

	return Input{
		FullName:          "  Synthetic   Player ",
		DateOfBirth:       time.Date(2000, 1, 15, 0, 0, 0, 0, time.UTC),
		Nationality:       "ID",
		Position:          PositionMidfielder,
		DominantFoot:      FootRight,
		HeightCM:          &height,
		WeightKG:          &weight,
		JerseyNumber:      &jersey,
		CurrentClubStatus: StatusActive,
	}
}

func TestInputValidate(t *testing.T) {
	if err := validInput().Validate(time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("valid input returned %v", err)
	}
}

func TestInputNormalize(t *testing.T) {
	input := validInput()
	input.CurrentClubStatus = ""
	normalized := input.Normalize()

	if normalized.FullName != "Synthetic Player" {
		t.Errorf("full name = %q", normalized.FullName)
	}
	if normalized.CurrentClubStatus != StatusActive {
		t.Errorf("status = %q, want active", normalized.CurrentClubStatus)
	}
}

func TestInputValidateFields(t *testing.T) {
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	future := now.AddDate(0, 0, 1)
	tooOld := time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	badHeight := 99
	badWeight := 300.5
	badJersey := 100

	tests := []struct {
		name   string
		mutate func(*Input)
		field  string
		reason string
	}{
		{
			name:   "missing name",
			mutate: func(input *Input) { input.FullName = "   " },
			field:  "full_name",
			reason: "required",
		},
		{
			name:   "future date of birth",
			mutate: func(input *Input) { input.DateOfBirth = future },
			field:  "date_of_birth",
			reason: "future_date",
		},
		{
			name:   "date before 1900",
			mutate: func(input *Input) { input.DateOfBirth = tooOld },
			field:  "date_of_birth",
			reason: "out_of_range",
		},
		{
			name:   "invalid nationality",
			mutate: func(input *Input) { input.Nationality = "id" },
			field:  "nationality",
			reason: "invalid_format",
		},
		{
			name:   "invalid position",
			mutate: func(input *Input) { input.Position = "striker" },
			field:  "position",
			reason: "invalid_value",
		},
		{
			name:   "invalid foot",
			mutate: func(input *Input) { input.DominantFoot = "up" },
			field:  "dominant_foot",
			reason: "invalid_value",
		},
		{
			name:   "height out of range",
			mutate: func(input *Input) { input.HeightCM = &badHeight },
			field:  "height_cm",
			reason: "out_of_range",
		},
		{
			name:   "weight out of range",
			mutate: func(input *Input) { input.WeightKG = &badWeight },
			field:  "weight_kg",
			reason: "out_of_range",
		},
		{
			name:   "jersey out of range",
			mutate: func(input *Input) { input.JerseyNumber = &badJersey },
			field:  "jersey_number",
			reason: "out_of_range",
		},
		{
			name:   "invalid status",
			mutate: func(input *Input) { input.CurrentClubStatus = "injured" },
			field:  "current_club_status",
			reason: "invalid_value",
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
