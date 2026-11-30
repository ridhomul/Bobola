package medical

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a medical record does not exist.
var ErrNotFound = errors.New("medical record not found")

// RehabilitationStatus represents the state of a player's physical rehabilitation.
type RehabilitationStatus string

const (
	RehabNotRequired RehabilitationStatus = "not_required"
	RehabNotStarted  RehabilitationStatus = "not_started"
	RehabInProgress  RehabilitationStatus = "in_progress"
	RehabCompleted   RehabilitationStatus = "completed"
)

// Valid reports whether the rehabilitation status is approved.
func (s RehabilitationStatus) Valid() bool {
	switch s {
	case RehabNotRequired, RehabNotStarted, RehabInProgress, RehabCompleted:
		return true
	default:
		return false
	}
}

// RecoveryStatus represents the clinical healing progression.
type RecoveryStatus string

const (
	RecoveryDiagnosed      RecoveryStatus = "diagnosed"
	RecoveryUnderTreatment RecoveryStatus = "under_treatment"
	RecoveryRecovering     RecoveryStatus = "recovering"
	RecoveryFullyRecovered RecoveryStatus = "fully_recovered"
)

// Valid reports whether the recovery status is approved.
func (s RecoveryStatus) Valid() bool {
	switch s {
	case RecoveryDiagnosed, RecoveryUnderTreatment, RecoveryRecovering, RecoveryFullyRecovered:
		return true
	default:
		return false
	}
}

// AvailabilityStatus represents match and training clearance.
type AvailabilityStatus string

const (
	AvailabilityAvailable   AvailabilityStatus = "available"
	AvailabilityDoubtful    AvailabilityStatus = "doubtful"
	AvailabilityUnavailable AvailabilityStatus = "unavailable"
)

// Valid reports whether the availability status is approved.
func (s AvailabilityStatus) Valid() bool {
	switch s {
	case AvailabilityAvailable, AvailabilityDoubtful, AvailabilityUnavailable:
		return true
	default:
		return false
	}
}

// Source records where a medical record came from. Club records are entered by
// staff and must carry full clinical detail; provider records come from a
// licensed injuries feed and carry only what that feed asserts. See ADR-0020.
type Source string

const (
	SourceClub     Source = "club"
	SourceProvider Source = "provider"
)

// Valid reports whether the source is approved.
func (s Source) Valid() bool {
	switch s {
	case SourceClub, SourceProvider:
		return true
	default:
		return false
	}
}

// MedicalRecord represents a player's clinical injury and recovery entry.
//
// The nullable fields are populated only for club records. A provider record
// knows who was sidelined and what type of absence it was, but has no injury
// date, diagnosis, rehabilitation stage, or recovery status, because the feed
// does not publish them.
type MedicalRecord struct {
	ID                   uuid.UUID
	PlayerID             uuid.UUID
	InjuryType           string
	InjuryDate           *time.Time
	Diagnosis            *string
	RehabilitationStatus *RehabilitationStatus
	RecoveryStatus       *RecoveryStatus
	AvailabilityStatus   AvailabilityStatus
	MedicalNotes         *string
	Source               Source
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
