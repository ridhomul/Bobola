package match

import "testing"

func intPointer(value int) *int {
	return &value
}

func TestStatusValid(t *testing.T) {
	valid := []Status{StatusScheduled, StatusLive, StatusCompleted, StatusPostponed, StatusCancelled}
	for _, status := range valid {
		if !status.Valid() {
			t.Errorf("%q should be valid", status)
		}
	}

	for _, status := range []Status{"", "abandoned", "Completed"} {
		if status.Valid() {
			t.Errorf("%q should be invalid", status)
		}
	}
}

func TestCanTransition(t *testing.T) {
	tests := []struct {
		from Status
		to   Status
		want bool
	}{
		{StatusScheduled, StatusLive, true},
		{StatusScheduled, StatusCompleted, true},
		{StatusScheduled, StatusPostponed, true},
		{StatusScheduled, StatusCancelled, true},
		{StatusLive, StatusCompleted, true},
		{StatusLive, StatusCancelled, true},
		{StatusPostponed, StatusScheduled, true},
		{StatusPostponed, StatusCancelled, true},
		{StatusCompleted, StatusScheduled, false},
		{StatusCompleted, StatusLive, false},
		{StatusCancelled, StatusScheduled, false},
		{StatusScheduled, StatusScheduled, false},
	}

	for _, test := range tests {
		if got := CanTransition(test.from, test.to); got != test.want {
			t.Errorf("CanTransition(%q, %q) = %v, want %v", test.from, test.to, got, test.want)
		}
	}
}

func TestValidateScore(t *testing.T) {
	tests := []struct {
		name         string
		status       Status
		goalsFor     *int
		goalsAgainst *int
		wantErr      error
	}{
		{
			name:         "completed with score",
			status:       StatusCompleted,
			goalsFor:     intPointer(2),
			goalsAgainst: intPointer(1),
		},
		{
			name:    "completed without score",
			status:  StatusCompleted,
			wantErr: ErrInvalidScore,
		},
		{
			name:         "scheduled with score",
			status:       StatusScheduled,
			goalsFor:     intPointer(0),
			goalsAgainst: intPointer(0),
			wantErr:      ErrInvalidScore,
		},
		{
			name:   "scheduled without score",
			status: StatusScheduled,
		},
		{
			name:         "negative score",
			status:       StatusCompleted,
			goalsFor:     intPointer(-1),
			goalsAgainst: intPointer(0),
			wantErr:      ErrInvalidScore,
		},
		{
			name:    "invalid status",
			status:  "abandoned",
			wantErr: ErrInvalidStatus,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateScore(test.status, test.goalsFor, test.goalsAgainst)
			if test.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateScore() error = %v, want nil", err)
				}
				return
			}
			if err != test.wantErr {
				t.Fatalf("ValidateScore() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestHomeAwayValid(t *testing.T) {
	for _, side := range []HomeAway{Home, Away} {
		if !side.Valid() {
			t.Errorf("%q should be valid", side)
		}
	}

	for _, side := range []HomeAway{"", "neutral", "Home"} {
		if side.Valid() {
			t.Errorf("%q should be invalid", side)
		}
	}
}
