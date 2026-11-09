package contract

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// FieldError represents one validation failure matching the ADR-0009 details shape.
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

// SalaryInput contains monetary and compensation frequency fields.
type SalaryInput struct {
	Amount   string
	Currency string
	Period   SalaryPeriod
}

// RenewalInput contains optional contract extension parameters.
type RenewalInput struct {
	OptionType           RenewalOptionType
	ExtensionMonths      *int
	NotificationDeadline *time.Time
	Terms                *string
}

// Input contains the mutable fields for creating or updating a Contract.
type Input struct {
	PlayerID       uuid.UUID
	StartDate      time.Time
	EndDate        time.Time
	Salary         SalaryInput
	ContractStatus ContractStatus
	Renewal        RenewalInput
}

// Normalize trims strings, normalizes currency to uppercase, and cleans optional fields.
func (in Input) Normalize() Input {
	in.Salary.Amount = strings.TrimSpace(in.Salary.Amount)
	in.Salary.Currency = strings.ToUpper(strings.TrimSpace(in.Salary.Currency))

	if in.Renewal.OptionType == "" {
		in.Renewal.OptionType = RenewalOptionNone
	}

	if in.Renewal.Terms != nil {
		terms := strings.TrimSpace(*in.Renewal.Terms)
		if terms == "" {
			in.Renewal.Terms = nil
		} else {
			in.Renewal.Terms = &terms
		}
	}

	if in.Renewal.OptionType == RenewalOptionNone {
		in.Renewal.ExtensionMonths = nil
		in.Renewal.NotificationDeadline = nil
		in.Renewal.Terms = nil
	}

	return in
}

// Validate checks the input values and returns all field failures.
func (in Input) Validate() error {
	in = in.Normalize()

	var fields []FieldError
	add := func(field, reason string) {
		fields = append(fields, FieldError{Field: field, Reason: reason})
	}

	if in.PlayerID == uuid.Nil {
		add("player_id", "required")
	}

	if in.StartDate.IsZero() {
		add("start_date", "required")
	}

	if in.EndDate.IsZero() {
		add("end_date", "required")
	}

	if !in.StartDate.IsZero() && !in.EndDate.IsZero() {
		startDate := dateOnly(in.StartDate)
		endDate := dateOnly(in.EndDate)
		if !startDate.Before(endDate) {
			add("end_date", "must_be_after_start_date")
		}
	}

	// Validate Salary
	if in.Salary.Amount == "" {
		add("salary.amount", "required")
	} else {
		val, err := strconv.ParseFloat(in.Salary.Amount, 64)
		if err != nil || val < 0 || val > 999999999999.99 {
			add("salary.amount", "invalid_amount")
		} else {
			// Check max 2 decimal places
			parts := strings.Split(in.Salary.Amount, ".")
			if len(parts) > 2 || (len(parts) == 2 && len(parts[1]) > 2) {
				add("salary.amount", "too_many_decimals")
			}
		}
	}

	if in.Salary.Currency == "" {
		add("salary.currency", "required")
	} else if len(in.Salary.Currency) != 3 || !isAllUpperAlpha(in.Salary.Currency) {
		add("salary.currency", "invalid_currency_code")
	}

	if in.Salary.Period == "" {
		add("salary.period", "required")
	} else if !in.Salary.Period.Valid() {
		add("salary.period", "invalid_period")
	}

	// Validate Status
	if in.ContractStatus == "" {
		add("contract_status", "required")
	} else if !in.ContractStatus.Valid() {
		add("contract_status", "invalid_status")
	}

	// Validate Renewal
	if !in.Renewal.OptionType.Valid() {
		add("renewal.option_type", "invalid_option_type")
	}

	if in.Renewal.ExtensionMonths != nil {
		if *in.Renewal.ExtensionMonths <= 0 || *in.Renewal.ExtensionMonths > 60 {
			add("renewal.extension_months", "out_of_range")
		}
	}

	if in.Renewal.NotificationDeadline != nil && !in.EndDate.IsZero() {
		deadline := dateOnly(*in.Renewal.NotificationDeadline)
		endDate := dateOnly(in.EndDate)
		if !deadline.Before(endDate) {
			add("renewal.notification_deadline", "must_be_before_end_date")
		}
	}

	if in.Renewal.Terms != nil {
		if utf8.RuneCountInString(*in.Renewal.Terms) > 1000 {
			add("renewal.terms", "out_of_range")
		}
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func isAllUpperAlpha(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func formatSalaryAmount(amount string) string {
	f, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return amount
	}
	return fmt.Sprintf("%.2f", f)
}

// ToContract creates a Contract entity from valid Input.
func (in Input) ToContract(id uuid.UUID, now time.Time) Contract {
	in = in.Normalize()

	var deadline *time.Time
	if in.Renewal.NotificationDeadline != nil {
		d := dateOnly(*in.Renewal.NotificationDeadline)
		deadline = &d
	}

	return Contract{
		ID:                          id,
		PlayerID:                    in.PlayerID,
		StartDate:                   dateOnly(in.StartDate),
		EndDate:                     dateOnly(in.EndDate),
		SalaryAmount:                formatSalaryAmount(in.Salary.Amount),
		SalaryCurrency:              in.Salary.Currency,
		SalaryPeriod:                in.Salary.Period,
		ContractStatus:              in.ContractStatus,
		RenewalOptionType:           in.Renewal.OptionType,
		RenewalExtensionMonths:      in.Renewal.ExtensionMonths,
		RenewalNotificationDeadline: deadline,
		RenewalTerms:                in.Renewal.Terms,
		CreatedAt:                   now,
		UpdatedAt:                   now,
	}
}
