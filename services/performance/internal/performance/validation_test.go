package performance

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func intPtr(v int) *int {
	return &v
}

func validTestInput() Input {
	return Input{
		PlayerID:        uuid.New(),
		MatchID:         uuid.New(),
		MinutesPlayed:   intPtr(90),
		Goals:           intPtr(1),
		Assists:         intPtr(1),
		PassesCompleted: intPtr(45),
		PassesAttempted: intPtr(50),
		KeyPasses:       intPtr(3),
		Tackles:         intPtr(2),
		Interceptions:   intPtr(1),
		Clearances:      intPtr(0),
		Shots:           intPtr(4),
		ShotsOnTarget:   intPtr(2),
		YellowCards:     intPtr(1),
		RedCards:        intPtr(0),
	}
}

func TestValidation_ValidInput(t *testing.T) {
	input := validTestInput()
	if err := input.Validate(); err != nil {
		t.Fatalf("expected valid input, got err: %v", err)
	}

	p := input.ToPerformance(uuid.New(), time.Now(), time.Now())
	if p.PassAccuracyPercentage() != 90.0 {
		t.Errorf("expected 90%% accuracy, got %f", p.PassAccuracyPercentage())
	}
}

func TestValidation_RequiredFields(t *testing.T) {
	input := Input{}
	err := input.Validate()
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	valErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected *ValidationError, got %T", err)
	}

	requiredFields := map[string]bool{
		"player_id":        false,
		"match_id":         false,
		"minutes_played":   false,
		"goals":            false,
		"assists":          false,
		"passes_completed": false,
		"passes_attempted": false,
		"tackles":          false,
		"interceptions":    false,
		"clearances":       false,
	}

	for _, f := range valErr.Fields {
		if _, exists := requiredFields[f.Field]; exists && f.Reason == "required" {
			requiredFields[f.Field] = true
		}
	}

	for field, found := range requiredFields {
		if !found {
			t.Errorf("expected required error for field %q", field)
		}
	}
}

func TestValidation_PassesCompletedExceedsAttempted(t *testing.T) {
	input := validTestInput()
	input.PassesCompleted = intPtr(55)
	input.PassesAttempted = intPtr(50)

	err := input.Validate()
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	valErr := err.(*ValidationError)
	found := false
	for _, f := range valErr.Fields {
		if f.Field == "passes_completed" && f.Reason == "exceeds_attempted" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected passes_completed: exceeds_attempted, got %+v", valErr.Fields)
	}
}

func TestValidation_ShotsOnTargetExceedsShots(t *testing.T) {
	input := validTestInput()
	input.Shots = intPtr(2)
	input.ShotsOnTarget = intPtr(3)

	err := input.Validate()
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	valErr := err.(*ValidationError)
	found := false
	for _, f := range valErr.Fields {
		if f.Field == "shots_on_target" && f.Reason == "exceeds_shots" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected shots_on_target: exceeds_shots, got %+v", valErr.Fields)
	}
}

func TestValidation_MinutesPlayedRange(t *testing.T) {
	tests := []struct {
		name    string
		minutes int
		wantErr bool
	}{
		{"negative", -1, true},
		{"zero", 0, false},
		{"normal", 90, false},
		{"extra time", 120, false},
		{"stoppage in extra time", 130, false},
		{"exceeds max", 131, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validTestInput()
			input.MinutesPlayed = intPtr(tt.minutes)
			err := input.Validate()
			if tt.wantErr && err == nil {
				t.Errorf("minutes %d: expected error, got nil", tt.minutes)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("minutes %d: expected success, got %v", tt.minutes, err)
			}
		})
	}
}

func TestValidation_YellowAndRedCards(t *testing.T) {
	input := validTestInput()
	input.YellowCards = intPtr(2)
	input.RedCards = intPtr(0)

	err := input.Validate()
	if err == nil {
		t.Fatal("expected error when 2 yellow cards without red card")
	}

	valErr := err.(*ValidationError)
	found := false
	for _, f := range valErr.Fields {
		if f.Field == "red_cards" && f.Reason == "required_on_second_yellow" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected red_cards: required_on_second_yellow, got %+v", valErr.Fields)
	}
}
