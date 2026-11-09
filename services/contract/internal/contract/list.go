package contract

import (
	"time"

	"github.com/google/uuid"
)

// ListFilter specifies parameters for querying contracts.
type ListFilter struct {
	PlayerID       *uuid.UUID
	ContractStatus *ContractStatus
	From           *time.Time
	To             *time.Time
	Limit          int
	Offset         int
	Sort           string
}

// ListResult holds the matched contracts and total count.
type ListResult struct {
	Contracts []Contract
	Total     int
}
