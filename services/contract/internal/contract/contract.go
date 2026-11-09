package contract

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound       = errors.New("contract not found")
	ErrConflict       = errors.New("contract conflict")
	ErrActiveConflict = errors.New("player already has an active contract")
)

type ContractStatus string

const (
	ContractStatusDraft      ContractStatus = "draft"
	ContractStatusActive     ContractStatus = "active"
	ContractStatusExpired    ContractStatus = "expired"
	ContractStatusTerminated ContractStatus = "terminated"
)

func (s ContractStatus) Valid() bool {
	switch s {
	case ContractStatusDraft, ContractStatusActive, ContractStatusExpired, ContractStatusTerminated:
		return true
	default:
		return false
	}
}

func (s ContractStatus) CanTransitionTo(target ContractStatus) bool {
	if s == target {
		return true
	}
	switch s {
	case ContractStatusDraft:
		return target == ContractStatusActive || target == ContractStatusTerminated
	case ContractStatusActive:
		return target == ContractStatusExpired || target == ContractStatusTerminated
	default:
		return false
	}
}

type SalaryPeriod string

const (
	SalaryPeriodWeekly  SalaryPeriod = "weekly"
	SalaryPeriodMonthly SalaryPeriod = "monthly"
	SalaryPeriodAnnual  SalaryPeriod = "annual"
)

func (p SalaryPeriod) Valid() bool {
	switch p {
	case SalaryPeriodWeekly, SalaryPeriodMonthly, SalaryPeriodAnnual:
		return true
	default:
		return false
	}
}

type RenewalOptionType string

const (
	RenewalOptionNone   RenewalOptionType = "none"
	RenewalOptionClub   RenewalOptionType = "club_option"
	RenewalOptionPlayer RenewalOptionType = "player_option"
	RenewalOptionMutual RenewalOptionType = "mutual_option"
)

func (r RenewalOptionType) Valid() bool {
	switch r {
	case RenewalOptionNone, RenewalOptionClub, RenewalOptionPlayer, RenewalOptionMutual:
		return true
	default:
		return false
	}
}

// Contract represents a player's contractual record.
type Contract struct {
	ID                          uuid.UUID
	PlayerID                    uuid.UUID
	StartDate                   time.Time
	EndDate                     time.Time
	SalaryAmount                string
	SalaryCurrency              string
	SalaryPeriod                SalaryPeriod
	ContractStatus              ContractStatus
	RenewalOptionType           RenewalOptionType
	RenewalExtensionMonths      *int
	RenewalNotificationDeadline *time.Time
	RenewalTerms                *string
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
