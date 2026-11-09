package medical

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func stringPtr(s string) *string {
	return &s
}

func validTestInput() Input {
	return Input{
		PlayerID:             uuid.New(),
		InjuryType:           "Hamstring Strain",
		InjuryDate:           time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC),
		Diagnosis:            "Grade 1 hamstring strain suffered during training",
		RehabilitationStatus: RehabilitationStatusActive,
		RecoveryStatus:       RecoveryStatusProgressing,
		AvailabilityStatus:   AvailabilityStatusDoubtful,
		MedicalNotes:         stringPtr("Expected recovery time: 2-3 weeks with daily physical therapy."),
	}
}

func TestValidation_ValidInput(t *testing.T) {
	now := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	input := validTestInput()
	if err := input.Validate(now); err != nil {
		t.Fatalf("expected valid input, got err: %v", err)
	}

	id := uuid.New()
	record := input.ToMedicalRecord(id, now)
	if record.ID != id {
		t.Errorf("record.ID = %v, want %v", record.ID, id)
	}
	if record.InjuryType != "Hamstring Strain" {
		t.Errorf("record.InjuryType = %q, want 'Hamstring Strain'", record.InjuryType)
	}
}

func TestValidation_RequiredFields(t *testing.T) {
	now := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	input := Input{}
	err := input.Validate(now)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	valErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected *ValidationError, got %T", err)
	}

	requiredFields := map[string]bool{
		"player_id":             false,
		"injury_type":           false,
		"diagnosis":             false,
		"injury_date":           false,
		"rehabilitation_status": false,
		"recovery_status":       false,
		"availability_status":   false,
	}

	for _, f := range valErr.Fields {
		if _, exists := requiredFields[f.Field]; exists && f.Reason == "required" {
			requiredFields[f.Field] = true
		}
	}

	for field, found := range requiredFields {
		if !found {
			t.Errorf("expected required error for field %q", field)
		}
	}
}

func TestValidation_EnumStatuses(t *testing.T) {
	now := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		rehab         RehabilitationStatus
		recovery      RecoveryStatus
		availability  AvailabilityStatus
		expectedField string
	}{
		{
			name:          "invalid rehab status",
			rehab:         "unknown_rehab",
			recovery:      RecoveryStatusProgressing,
			availability:  AvailabilityStatusAvailable,
			expectedField: "rehabilitation_status",
		},
		{
			name:          "invalid recovery status",
			rehab:         RehabilitationStatusActive,
			recovery:      "unknown_recovery",
			availability:  AvailabilityStatusAvailable,
			expectedField: "recovery_status",
		},
		{
			name:          "invalid availability status",
			rehab:         RehabilitationStatusActive,
			recovery:      RecoveryStatusProgressing,
			availability:  "unknown_avail",
			expectedField: "availability_status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validTestInput()
			input.RehabilitationStatus = tt.rehab
			input.RecoveryStatus = tt.recovery
			input.AvailabilityStatus = tt.availability

			err := input.Validate(now)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tt.name)
			}
			valErr := err.(*ValidationError)
			found := false
			for _, f := range valErr.Fields {
				if f.Field == tt.expectedField && f.Reason == "invalid_status" {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected invalid_status for field %q, got %+v", tt.expectedField, valErr.Fields)
			}
		})
	}
}

func TestValidation_FutureDate(t *testing.T) {
	now := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	input := validTestInput()
	input.InjuryDate = time.Date(2026, 2, 16, 0, 0, 0, 0, time.UTC)

	err := input.Validate(now)
	if err == nil {
		t.Fatal("expected error for future injury_date, got nil")
	}

	valErr := err.(*ValidationError)
	found := false
	for _, f := range valErr.Fields {
		if f.Field == "injury_date" && f.Reason == "future_date" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected future_date for injury_date, got %+v", valErr.Fields)
	}
}

func TestValidation_StringLengths(t *testing.T) {
	now := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)

	t.Run("injury_type too long", func(t *testing.T) {
		input := validTestInput()
		input.InjuryType = strings.Repeat("A", 101)
		err := input.Validate(now)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "injury_type" || valErr.Fields[0].Reason != "out_of_range" {
			t.Errorf("got %+v", valErr.Fields)
		}
	})

	t.Run("diagnosis too long", func(t *testing.T) {
		input := validTestInput()
		input.Diagnosis = strings.Repeat("B", 501)
		err := input.Validate(now)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "diagnosis" || valErr.Fields[0].Reason != "out_of_range" {
			t.Errorf("got %+v", valErr.Fields)
		}
	})

	t.Run("medical_notes too long", func(t *testing.T) {
		input := validTestInput()
		tooLong := strings.Repeat("C", 2001)
		input.MedicalNotes = &tooLong
		err := input.Validate(now)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "medical_notes" || valErr.Fields[0].Reason != "out_of_range" {
			t.Errorf("got %+v", valErr.Fields)
		}
	})
}
