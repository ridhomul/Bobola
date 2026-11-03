package player

import (
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var isoAlpha2 = regexp.MustCompile(`^[A-Z]{2}$`)

// FieldError is one validation failure in the ADR-0009 details shape.
type FieldError struct {
	Field  string
	Reason string
}

// ValidationError carries one or more field-level failures.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

// Input contains the mutable Player fields used by create and update.
type Input struct {
	FullName          string
	DateOfBirth       time.Time
	Nationality       string
	Position          Position
	DominantFoot      DominantFoot
	HeightCM          *int
	WeightKG          *float64
	JerseyNumber      *int
	CurrentClubStatus ClubStatus
}

// Normalize trims and collapses user-entered text and applies the default
// club status.
func (in Input) Normalize() Input {
	in.FullName = strings.Join(strings.Fields(in.FullName), " ")
	in.Nationality = strings.TrimSpace(in.Nationality)
	if in.CurrentClubStatus == "" {
		in.CurrentClubStatus = StatusActive
	}
	return in
}

// Validate normalizes the input and returns all field failures.
func (in Input) Validate(now time.Time) error {
	in = in.Normalize()

	var fields []FieldError
	add := func(field, reason string) {
		fields = append(fields, FieldError{Field: field, Reason: reason})
	}

	switch {
	case in.FullName == "":
		add("full_name", "required")
	case utf8.RuneCountInString(in.FullName) > 200:
		add("full_name", "out_of_range")
	case strings.IndexFunc(in.FullName, unicode.IsControl) >= 0:
		add("full_name", "invalid_format")
	}

	if in.DateOfBirth.IsZero() {
		add("date_of_birth", "required")
	} else {
		dob := dateOnly(in.DateOfBirth)
		if dob.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			add("date_of_birth", "out_of_range")
		}
		if dob.After(dateOnly(now)) {
			add("date_of_birth", "future_date")
		}
	}

	switch {
	case in.Nationality == "":
		add("nationality", "required")
	case !isoAlpha2.MatchString(in.Nationality):
		add("nationality", "invalid_format")
	}

	switch {
	case in.Position == "":
		add("position", "required")
	case !in.Position.Valid():
		add("position", "invalid_value")
	}

	switch {
	case in.DominantFoot == "":
		add("dominant_foot", "required")
	case !in.DominantFoot.Valid():
		add("dominant_foot", "invalid_value")
	}

	if in.HeightCM != nil && (*in.HeightCM < 100 || *in.HeightCM > 250) {
		add("height_cm", "out_of_range")
	}

	if in.WeightKG != nil {
		weight := *in.WeightKG
		if weight < 20 || weight > 250 {
			add("weight_kg", "out_of_range")
		} else if math.Abs(weight*10-math.Round(weight*10)) > 1e-9 {
			add("weight_kg", "invalid_format")
		}
	}

	if in.JerseyNumber != nil && (*in.JerseyNumber < 1 || *in.JerseyNumber > 99) {
		add("jersey_number", "out_of_range")
	}

	switch {
	case in.CurrentClubStatus == "":
		add("current_club_status", "required")
	case !in.CurrentClubStatus.Valid():
		add("current_club_status", "invalid_value")
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
