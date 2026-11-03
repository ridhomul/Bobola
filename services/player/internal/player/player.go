package player

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a player does not exist.
var ErrNotFound = errors.New("player not found")

// ErrJerseyConflict is returned when an active player already uses the jersey
// number.
var ErrJerseyConflict = errors.New("jersey number already in use")

// Position is a broad player position.
type Position string

const (
	PositionGoalkeeper Position = "goalkeeper"
	PositionDefender   Position = "defender"
	PositionMidfielder Position = "midfielder"
	PositionForward    Position = "forward"
)

// Valid reports whether the position is an approved value.
func (p Position) Valid() bool {
	switch p {
	case PositionGoalkeeper, PositionDefender, PositionMidfielder, PositionForward:
		return true
	default:
		return false
	}
}

// DominantFoot is the player's preferred foot.
type DominantFoot string

const (
	FootLeft  DominantFoot = "left"
	FootRight DominantFoot = "right"
	FootBoth  DominantFoot = "both"
)

// Valid reports whether the dominant foot is an approved value.
func (f DominantFoot) Valid() bool {
	switch f {
	case FootLeft, FootRight, FootBoth:
		return true
	default:
		return false
	}
}

// ClubStatus is the player's current status at the club. Injury and fitness
// are not represented here; they belong to the Medical service.
type ClubStatus string

const (
	StatusActive    ClubStatus = "active"
	StatusLoanedOut ClubStatus = "loaned_out"
	StatusSuspended ClubStatus = "suspended"
	StatusRetired   ClubStatus = "retired"
	StatusReleased  ClubStatus = "released"
)

// Valid reports whether the club status is an approved value.
func (s ClubStatus) Valid() bool {
	switch s {
	case StatusActive, StatusLoanedOut, StatusSuspended, StatusRetired, StatusReleased:
		return true
	default:
		return false
	}
}

// Player is the full Player domain model. The reference endpoint exposes only
// the fields in Reference.
type Player struct {
	ID                uuid.UUID
	FullName          string
	DateOfBirth       time.Time
	Nationality       string
	Position          Position
	DominantFoot      DominantFoot
	HeightCM          *int
	WeightKG          *float64
	JerseyNumber      *int
	CurrentClubStatus ClubStatus
	ArchivedAt        *time.Time
	ProfilePhotoPath  *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Reference is the minimal player data other services need to validate a
// cross-domain reference. It deliberately excludes names, medical fields,
// contract data, and profile details.
type Reference struct {
	ID       uuid.UUID
	Archived bool
}
