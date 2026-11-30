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

func timePtr(t time.Time) *time.Time {
	return &t
}

func rehabPtr(s RehabilitationStatus) *RehabilitationStatus {
	return &s
}

func recoveryPtr(s RecoveryStatus) *RecoveryStatus {
	return &s
}

func validTestInput() Input {
	return Input{
		PlayerID:             uuid.New(),
		InjuryType:           "Hamstring Strain",
		InjuryDate:           timePtr(time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)),
		Diagnosis:            stringPtr("Grade 1 hamstring strain suffered during training"),
		RehabilitationStatus: rehabPtr(RehabInProgress),
		RecoveryStatus:       recoveryPtr(RecoveryRecovering),
		AvailabilityStatus:   AvailabilityDoubtful,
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
			recovery:      RecoveryRecovering,
			availability:  AvailabilityAvailable,
			expectedField: "rehabilitation_status",
		},
		{
			name:          "invalid recovery status",
			rehab:         RehabInProgress,
			recovery:      "unknown_recovery",
			availability:  AvailabilityAvailable,
			expectedField: "recovery_status",
		},
		{
			name:          "invalid availability status",
			rehab:         RehabInProgress,
			recovery:      RecoveryRecovering,
			availability:  "unknown_avail",
			expectedField: "availability_status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validTestInput()
			input.RehabilitationStatus = rehabPtr(tt.rehab)
			input.RecoveryStatus = recoveryPtr(tt.recovery)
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
	input.InjuryDate = timePtr(time.Date(2026, 2, 16, 0, 0, 0, 0, time.UTC))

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
		input.Diagnosis = stringPtr(strings.Repeat("B", 501))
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

// A provider record carries only what a licensed injuries feed asserts: who was
// sidelined and what type of absence it was. It has no injury date, diagnosis,
// rehabilitation stage, or recovery status, and must be accepted without them.
func TestValidation_ProviderRecordNeedsNoClinicalFields(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	input := Input{
		PlayerID:           uuid.New(),
		InjuryType:         "Hamstring Injury",
		AvailabilityStatus: AvailabilityUnavailable,
		Source:             SourceProvider,
	}

	if err := input.Validate(now); err != nil {
		t.Fatalf("expected provider record to validate, got %v", err)
	}

	record := input.ToMedicalRecord(uuid.New(), now)
	if record.InjuryDate != nil {
		t.Errorf("provider record should have no injury_date, got %v", record.InjuryDate)
	}
	if record.Diagnosis != nil {
		t.Errorf("provider record should have no diagnosis, got %v", record.Diagnosis)
	}
	if record.Source != SourceProvider {
		t.Errorf("record.Source = %q, want provider", record.Source)
	}
}

// A provider record must never carry a rehabilitation or recovery status. The
// feed does not publish them, so accepting a value here would let an invented
// status masquerade as provider data.
func TestValidation_ProviderRecordRejectsClinicalStatuses(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	input := Input{
		PlayerID:             uuid.New(),
		InjuryType:           "Hamstring Injury",
		AvailabilityStatus:   AvailabilityUnavailable,
		RehabilitationStatus: rehabPtr(RehabInProgress),
		RecoveryStatus:       recoveryPtr(RecoveryDiagnosed),
		Source:               SourceProvider,
	}

	err := input.Validate(now)
	if err == nil {
		t.Fatal("expected provider record with clinical statuses to fail")
	}

	valErr := err.(*ValidationError)
	want := map[string]string{
		"rehabilitation_status": "not_permitted_for_provider",
		"recovery_status":       "not_permitted_for_provider",
	}
	for _, f := range valErr.Fields {
		if reason, ok := want[f.Field]; ok && f.Reason == reason {
			delete(want, f.Field)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing expected failures %v, got %+v", want, valErr.Fields)
	}
}

// A club record still requires every clinical field. ADR-0020 relaxes the schema
// for provider rows only; it must not weaken club validation.
func TestValidation_ClubRecordStillRequiresClinicalFields(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	input := Input{
		PlayerID:           uuid.New(),
		InjuryType:         "Hamstring Injury",
		AvailabilityStatus: AvailabilityUnavailable,
	}

	err := input.Validate(now)
	if err == nil {
		t.Fatal("expected club record without clinical fields to fail")
	}

	valErr := err.(*ValidationError)
	found := map[string]bool{}
	for _, f := range valErr.Fields {
		if f.Reason == "required" {
			found[f.Field] = true
		}
	}
	for _, field := range []string{"injury_date", "diagnosis", "rehabilitation_status", "recovery_status"} {
		if !found[field] {
			t.Errorf("expected %q to be required for a club record", field)
		}
	}
}

func TestValidation_RejectsUnknownSource(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	input := validTestInput()
	input.Source = "scraped_from_news"

	err := input.Validate(now)
	if err == nil {
		t.Fatal("expected unknown source to fail")
	}
}
