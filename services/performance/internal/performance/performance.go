package performance

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a performance record does not exist.
var ErrNotFound = errors.New("performance record not found")

// ErrDuplicateMatch is returned when a player already has a performance record for a match.
var ErrDuplicateMatch = errors.New("performance record already exists for this player and match")

// Performance represents a player's performance record for a specific match.
type Performance struct {
	ID              uuid.UUID
	PlayerID        uuid.UUID
	MatchID         uuid.UUID
	MatchDate       time.Time
	MinutesPlayed   int
	Goals           int
	Assists         int
	PassesCompleted int
	PassesAttempted int
	KeyPasses       int
	Tackles         int
	Interceptions   int
	Clearances      int
	Shots           int
	ShotsOnTarget   int
	YellowCards     int
	RedCards        int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// PassAccuracyPercentage returns the derived pass accuracy percentage.
func (p Performance) PassAccuracyPercentage() float64 {
	if p.PassesAttempted <= 0 {
		return 0
	}
	return (float64(p.PassesCompleted) / float64(p.PassesAttempted)) * 100
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
