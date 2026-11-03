package player

import "testing"

func TestPositionValid(t *testing.T) {
	valid := []Position{PositionGoalkeeper, PositionDefender, PositionMidfielder, PositionForward}
	for _, position := range valid {
		if !position.Valid() {
			t.Errorf("%q should be valid", position)
		}
	}

	for _, position := range []Position{"", "striker", "Goalkeeper"} {
		if position.Valid() {
			t.Errorf("%q should be invalid", position)
		}
	}
}

func TestDominantFootValid(t *testing.T) {
	for _, foot := range []DominantFoot{FootLeft, FootRight, FootBoth} {
		if !foot.Valid() {
			t.Errorf("%q should be valid", foot)
		}
	}

	for _, foot := range []DominantFoot{"", "Left", "unknown"} {
		if foot.Valid() {
			t.Errorf("%q should be invalid", foot)
		}
	}
}

func TestClubStatusValid(t *testing.T) {
	valid := []ClubStatus{StatusActive, StatusLoanedOut, StatusSuspended, StatusRetired, StatusReleased}
	for _, status := range valid {
		if !status.Valid() {
			t.Errorf("%q should be valid", status)
		}
	}

	for _, status := range []ClubStatus{"", "injured", "Active"} {
		if status.Valid() {
			t.Errorf("%q should be invalid", status)
		}
	}
}
