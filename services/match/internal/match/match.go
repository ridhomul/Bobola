package match

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a match does not exist.
var ErrNotFound = errors.New("match not found")

// ErrInvalidStatus is returned when a match status is not an approved value.
var ErrInvalidStatus = errors.New("invalid match status")

// ErrInvalidTransition is returned when a status change is not allowed.
var ErrInvalidTransition = errors.New("invalid match status transition")

// ErrInvalidScore is returned when the score does not match the match status.
var ErrInvalidScore = errors.New("invalid match score")

// Status is a match state.
type Status string

const (
	StatusScheduled Status = "scheduled"
	StatusLive      Status = "live"
	StatusCompleted Status = "completed"
	StatusPostponed Status = "postponed"
	StatusCancelled Status = "cancelled"
)

// Valid reports whether the status is an approved value.
func (s Status) Valid() bool {
	switch s {
	case StatusScheduled, StatusLive, StatusCompleted, StatusPostponed, StatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransition reports whether a status change is allowed. Score corrections
// on a completed match are updates within the same status, not transitions.
func CanTransition(from, to Status) bool {
	switch from {
	case StatusScheduled:
		return to == StatusLive || to == StatusCompleted || to == StatusPostponed || to == StatusCancelled
	case StatusLive:
		return to == StatusCompleted || to == StatusCancelled
	case StatusPostponed:
		return to == StatusScheduled || to == StatusCancelled
	default:
		return false
	}
}

// ValidateScore checks the score against the match status. A completed match
// requires both goals; every other status must have neither.
func ValidateScore(status Status, goalsFor, goalsAgainst *int) error {
	if !status.Valid() {
		return ErrInvalidStatus
	}
	if goalsFor != nil && *goalsFor < 0 {
		return ErrInvalidScore
	}
	if goalsAgainst != nil && *goalsAgainst < 0 {
		return ErrInvalidScore
	}

	if status == StatusCompleted {
		if goalsFor == nil || goalsAgainst == nil {
			return ErrInvalidScore
		}
		return nil
	}

	if goalsFor != nil || goalsAgainst != nil {
		return ErrInvalidScore
	}
	return nil
}

// HomeAway is the club's venue side for a match.
type HomeAway string

const (
	Home HomeAway = "home"
	Away HomeAway = "away"
)

// Valid reports whether the venue side is an approved value.
func (h HomeAway) Valid() bool {
	return h == Home || h == Away
}

// Match is the full Match domain model. The reference endpoint exposes only
// the fields in Reference.
type Match struct {
	ID           uuid.UUID
	Opponent     string
	Competition  string
	MatchDate    time.Time
	Venue        *string
	HomeAway     HomeAway
	Status       Status
	GoalsFor     *int
	GoalsAgainst *int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Reference is the minimal match data other services need to validate a
// cross-domain reference.
type Reference struct {
	ID        uuid.UUID
	MatchDate time.Time
}
