package medical

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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

// Input contains the mutable fields for creating or updating a MedicalRecord.
//
// Source decides which fields are required. A club record must carry every
// clinical field; a provider record must omit the ones the feed cannot supply.
// See ADR-0020.
type Input struct {
	PlayerID             uuid.UUID
	InjuryType           string
	InjuryDate           *time.Time
	Diagnosis            *string
	RehabilitationStatus *RehabilitationStatus
	RecoveryStatus       *RecoveryStatus
	AvailabilityStatus   AvailabilityStatus
	MedicalNotes         *string
	Source               Source
}

// Normalize trims whitespace and normalizes empty optional fields.
func (in Input) Normalize() Input {
	in.InjuryType = strings.TrimSpace(in.InjuryType)

	if in.Diagnosis != nil {
		diagnosis := strings.TrimSpace(*in.Diagnosis)
		if diagnosis == "" {
			in.Diagnosis = nil
		} else {
			in.Diagnosis = &diagnosis
		}
	}

	if in.Source == "" {
		in.Source = SourceClub
	}

	if in.MedicalNotes != nil {
		notes := strings.TrimSpace(*in.MedicalNotes)
		if notes == "" {
			in.MedicalNotes = nil
		} else {
			in.MedicalNotes = &notes
		}
	}
	return in
}

// Validate checks the input values and returns all field failures.
func (in Input) Validate(now time.Time) error {
	in = in.Normalize()

	var fields []FieldError
	add := func(field, reason string) {
		fields = append(fields, FieldError{Field: field, Reason: reason})
	}

	if in.PlayerID == uuid.Nil {
		add("player_id", "required")
	}

	validateText := func(field, value string, min, max int) {
		count := utf8.RuneCountInString(value)
		switch {
		case count == 0:
			add(field, "required")
		case count < min || count > max:
			add(field, "out_of_range")
		case strings.IndexFunc(value, unicode.IsControl) >= 0:
			add(field, "invalid_format")
		}
	}

	validateText("injury_type", in.InjuryType, 1, 100)

	if !in.Source.Valid() {
		add("source", "invalid_value")
	}

	club := in.Source == SourceClub

	// Diagnosis is optional for a provider record and required for a club record.
	if in.Diagnosis == nil {
		if club {
			add("diagnosis", "required")
		}
	} else {
		validateText("diagnosis", *in.Diagnosis, 1, 500)
	}

	if in.InjuryDate == nil {
		if club {
			add("injury_date", "required")
		}
	} else {
		date := dateOnly(*in.InjuryDate)
		if date.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			add("injury_date", "out_of_range")
		}
		if date.After(dateOnly(now)) {
			add("injury_date", "future_date")
		}
	}

	if in.RehabilitationStatus == nil {
		if club {
			add("rehabilitation_status", "required")
		}
	} else if !in.RehabilitationStatus.Valid() {
		add("rehabilitation_status", "invalid_status")
	} else if !club {
		// A provider feed never asserts a rehabilitation stage, so accepting one
		// here would let an invented value masquerade as provider data.
		add("rehabilitation_status", "not_permitted_for_provider")
	}

	if in.RecoveryStatus == nil {
		if club {
			add("recovery_status", "required")
		}
	} else if !in.RecoveryStatus.Valid() {
		add("recovery_status", "invalid_status")
	} else if !club {
		add("recovery_status", "not_permitted_for_provider")
	}

	if in.AvailabilityStatus == "" {
		add("availability_status", "required")
	} else if !in.AvailabilityStatus.Valid() {
		add("availability_status", "invalid_status")
	}

	if in.MedicalNotes != nil {
		if utf8.RuneCountInString(*in.MedicalNotes) > 2000 {
			add("medical_notes", "out_of_range")
		}
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// ToMedicalRecord converts valid Input to a MedicalRecord entity with timestamp metadata.
func (in Input) ToMedicalRecord(id uuid.UUID, now time.Time) MedicalRecord {
	var injuryDate *time.Time
	if in.InjuryDate != nil {
		date := dateOnly(*in.InjuryDate)
		injuryDate = &date
	}

	return MedicalRecord{
		ID:                   id,
		PlayerID:             in.PlayerID,
		InjuryType:           in.InjuryType,
		InjuryDate:           injuryDate,
		Diagnosis:            in.Diagnosis,
		RehabilitationStatus: in.RehabilitationStatus,
		RecoveryStatus:       in.RecoveryStatus,
		AvailabilityStatus:   in.AvailabilityStatus,
		MedicalNotes:         in.MedicalNotes,
		Source:               in.Source,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}
