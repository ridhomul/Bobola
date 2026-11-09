package contract

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func validTestInput() Input {
	return Input{
		PlayerID:  uuid.New(),
		StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2029, 6, 30, 0, 0, 0, 0, time.UTC),
		Salary: SalaryInput{
			Amount:   "150000.00",
			Currency: "EUR",
			Period:   SalaryPeriodAnnual,
		},
		ContractStatus: ContractStatusActive,
		Renewal: RenewalInput{
			OptionType:           RenewalOptionClub,
			ExtensionMonths:      intPtr(12),
			NotificationDeadline: timePtr(time.Date(2029, 5, 31, 0, 0, 0, 0, time.UTC)),
			Terms:                stringPtr("Club option for 1 additional season at 10% raise"),
		},
	}
}

func TestValidation_ValidInput(t *testing.T) {
	input := validTestInput()
	if err := input.Validate(); err != nil {
		t.Fatalf("expected valid input, got err: %v", err)
	}

	id := uuid.New()
	now := time.Now().UTC()
	c := input.ToContract(id, now)

	if c.ID != id {
		t.Errorf("c.ID = %v, want %v", c.ID, id)
	}
	if c.SalaryAmount != "150000.00" {
		t.Errorf("c.SalaryAmount = %q, want '150000.00'", c.SalaryAmount)
	}
	if c.SalaryCurrency != "EUR" {
		t.Errorf("c.SalaryCurrency = %q, want 'EUR'", c.SalaryCurrency)
	}
}

func TestValidation_RequiredFields(t *testing.T) {
	input := Input{}
	err := input.Validate()
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	valErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected *ValidationError, got %T", err)
	}

	requiredFields := map[string]bool{
		"player_id":       false,
		"start_date":      false,
		"end_date":        false,
		"salary.amount":   false,
		"salary.currency": false,
		"salary.period":   false,
		"contract_status": false,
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

func TestValidation_Dates(t *testing.T) {
	t.Run("start date equals end date", func(t *testing.T) {
		input := validTestInput()
		sameDate := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
		input.StartDate = sameDate
		input.EndDate = sameDate

		err := input.Validate()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "end_date" || valErr.Fields[0].Reason != "must_be_after_start_date" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})

	t.Run("start date after end date", func(t *testing.T) {
		input := validTestInput()
		input.StartDate = time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)
		input.EndDate = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

		err := input.Validate()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "end_date" || valErr.Fields[0].Reason != "must_be_after_start_date" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})
}

func TestValidation_Salary(t *testing.T) {
	t.Run("negative amount", func(t *testing.T) {
		input := validTestInput()
		input.Salary.Amount = "-500.00"
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for negative amount, got nil")
		}
	})

	t.Run("too many decimals", func(t *testing.T) {
		input := validTestInput()
		input.Salary.Amount = "1500.999"
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for 3 decimal places, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "salary.amount" || valErr.Fields[0].Reason != "too_many_decimals" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})

	t.Run("invalid currency", func(t *testing.T) {
		input := validTestInput()
		input.Salary.Currency = "EURO"
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for invalid currency length, got nil")
		}
	})

	t.Run("lowercase currency normalized to upper", func(t *testing.T) {
		input := validTestInput()
		input.Salary.Currency = "eur"
		if err := input.Validate(); err != nil {
			t.Fatalf("expected valid input with normalized currency, got %v", err)
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		input := validTestInput()
		input.Salary.Period = "hourly"
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for invalid period, got nil")
		}
	})
}

func TestValidation_StatusTransitions(t *testing.T) {
	tests := []struct {
		from  ContractStatus
		to    ContractStatus
		allow bool
	}{
		{ContractStatusDraft, ContractStatusActive, true},
		{ContractStatusDraft, ContractStatusTerminated, true},
		{ContractStatusDraft, ContractStatusExpired, false},
		{ContractStatusActive, ContractStatusExpired, true},
		{ContractStatusActive, ContractStatusTerminated, true},
		{ContractStatusActive, ContractStatusDraft, false},
		{ContractStatusExpired, ContractStatusActive, false},
		{ContractStatusExpired, ContractStatusDraft, false},
		{ContractStatusTerminated, ContractStatusActive, false},
		{ContractStatusDraft, ContractStatusDraft, true},
		{ContractStatusActive, ContractStatusActive, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			if got := tt.from.CanTransitionTo(tt.to); got != tt.allow {
				t.Errorf("CanTransitionTo(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.allow)
			}
		})
	}
}

func TestValidation_Renewal(t *testing.T) {
	t.Run("extension months out of range", func(t *testing.T) {
		input := validTestInput()
		input.Renewal.ExtensionMonths = intPtr(65)
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for extension months > 60, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "renewal.extension_months" || valErr.Fields[0].Reason != "out_of_range" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})

	t.Run("notification deadline after end date", func(t *testing.T) {
		input := validTestInput()
		input.Renewal.NotificationDeadline = timePtr(time.Date(2029, 7, 15, 0, 0, 0, 0, time.UTC))
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for deadline after end date, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "renewal.notification_deadline" || valErr.Fields[0].Reason != "must_be_before_end_date" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})

	t.Run("renewal terms too long", func(t *testing.T) {
		input := validTestInput()
		input.Renewal.Terms = stringPtr(strings.Repeat("R", 1001))
		err := input.Validate()
		if err == nil {
			t.Fatal("expected error for terms > 1000 chars, got nil")
		}
		valErr := err.(*ValidationError)
		if valErr.Fields[0].Field != "renewal.terms" || valErr.Fields[0].Reason != "out_of_range" {
			t.Errorf("unexpected error: %+v", valErr.Fields)
		}
	})
}
