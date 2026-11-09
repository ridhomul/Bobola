package performance

import (
	"time"

	"github.com/google/uuid"
)

// ListFilter contains the validated query parameters for listing performances.
type ListFilter struct {
	PlayerID *uuid.UUID
	MatchID  *uuid.UUID
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
	Sort     string
}

// ListResult holds one page of performances plus the total matching count.
type ListResult struct {
	Performances []Performance
	Total        int
}

// SummaryFilter contains the validated parameters for generating a player summary.
type SummaryFilter struct {
	PlayerID uuid.UUID
	From     *time.Time
	To       *time.Time
}

// SummaryResult holds aggregated performance metrics for a player over a period.
type SummaryResult struct {
	PlayerID               uuid.UUID
	MatchesPlayed          int
	TotalMinutesPlayed     int
	TotalGoals             int
	TotalAssists           int
	TotalPassesCompleted   int
	TotalPassesAttempted   int
	PassAccuracyPercentage float64
	TotalKeyPasses         int
	TotalTackles           int
	TotalInterceptions     int
	TotalClearances        int
	TotalShots             int
	TotalShotsOnTarget     int
	TotalYellowCards       int
	TotalRedCards          int
}
