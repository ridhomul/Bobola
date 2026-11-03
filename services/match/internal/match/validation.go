package match

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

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

// Input contains the mutable Match fields used by create and update.
type Input struct {
	Opponent     string
	Competition  string
	MatchDate    time.Time
	Venue        *string
	HomeAway     HomeAway
	Status       Status
	GoalsFor     *int
	GoalsAgainst *int
}

// Normalize trims text fields, removes an empty venue, and applies the default
// scheduled status.
func (in Input) Normalize() Input {
	in.Opponent = strings.Join(strings.Fields(in.Opponent), " ")
	in.Competition = strings.Join(strings.Fields(in.Competition), " ")

	if in.Venue != nil {
		venue := strings.TrimSpace(*in.Venue)
		if venue == "" {
			in.Venue = nil
		} else {
			in.Venue = &venue
		}
	}

	if in.Status == "" {
		in.Status = StatusScheduled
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

	validateText := func(field, value string, max int) {
		switch {
		case value == "":
			add(field, "required")
		case utf8.RuneCountInString(value) > max:
			add(field, "out_of_range")
		case strings.IndexFunc(value, unicode.IsControl) >= 0:
			add(field, "invalid_format")
		}
	}

	validateText("opponent", in.Opponent, 120)
	validateText("competition", in.Competition, 120)

	if in.Venue != nil && utf8.RuneCountInString(*in.Venue) > 200 {
		add("venue", "out_of_range")
	}

	if in.MatchDate.IsZero() {
		add("match_date", "required")
	} else {
		date := dateOnly(in.MatchDate)
		if date.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			add("match_date", "out_of_range")
		}
		if in.Status == StatusCompleted && date.After(dateOnly(now)) {
			add("match_date", "future_date")
		}
	}

	switch {
	case in.HomeAway == "":
		add("home_away", "required")
	case !in.HomeAway.Valid():
		add("home_away", "invalid_value")
	}

	switch {
	case in.Status == "":
		add("match_status", "required")
	case !in.Status.Valid():
		add("match_status", "invalid_value")
	}

	if in.GoalsFor != nil && *in.GoalsFor < 0 {
		add("goals_for", "out_of_range")
	}
	if in.GoalsAgainst != nil && *in.GoalsAgainst < 0 {
		add("goals_against", "out_of_range")
	}

	if in.Status == StatusCompleted {
		if in.GoalsFor == nil {
			add("goals_for", "required")
		}
		if in.GoalsAgainst == nil {
			add("goals_against", "required")
		}
	} else if in.GoalsFor != nil || in.GoalsAgainst != nil {
		add("goals_for", "invalid_state")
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
