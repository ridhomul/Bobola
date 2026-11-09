package medical

import (
	"time"

	"github.com/google/uuid"
)

// ListFilter contains the validated query parameters for listing medical records.
type ListFilter struct {
	PlayerID             *uuid.UUID
	AvailabilityStatus   *AvailabilityStatus
	RehabilitationStatus *RehabilitationStatus
	RecoveryStatus       *RecoveryStatus
	From                 *time.Time
	To                   *time.Time
	Limit                int
	Offset               int
	Sort                 string
}

// ListResult holds one page of medical records plus the total matching count.
type ListResult struct {
	Records []MedicalRecord
	Total   int
}
