package policy

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
)

func TestAuthorizerRoleMatrix(t *testing.T) {
	authorizer := New()
	playerID := uuid.New()

	tests := []struct {
		role       string
		permission Permission
		want       bool
	}{
		{"admin", PlayerRead, true},
		{"admin", PlayerCreate, true},
		{"admin", PlayerUpdate, true},
		{"admin", PlayerArchive, true},
		{"director", PlayerRead, true},
		{"director", PlayerCreate, false},
		{"coach", PlayerRead, true},
		{"coach", PlayerCreate, true},
		{"coach", PlayerUpdate, true},
		{"coach", PlayerArchive, false},
		{"scout", PlayerRead, true},
		{"scout", PlayerCreate, false},
		{"medical", PlayerRead, true},
		{"medical", PlayerUpdate, false},
		{"player", PlayerRead, false},
		{"player", PlayerOwn, true},
		{"player", PlayerUpdate, false},
		{"", PlayerRead, false},
		{"unknown", PlayerRead, false},
	}

	for _, test := range tests {
		t.Run(test.role+"/"+string(test.permission), func(t *testing.T) {
			principal := auth.Principal{Subject: "user_test", Role: test.role, PlayerID: &playerID}
			if got := authorizer.Can(principal, test.permission); got != test.want {
				t.Errorf("Can(%q, %q) = %v, want %v", test.role, test.permission, got, test.want)
			}
		})
	}
}

func TestRequireOwn(t *testing.T) {
	authorizer := New()
	playerID := uuid.New()
	otherID := uuid.New()

	tests := []struct {
		name      string
		principal auth.Principal
		playerID  uuid.UUID
		wantErr   bool
	}{
		{
			name:      "own player",
			principal: auth.Principal{Role: "player", PlayerID: &playerID},
			playerID:  playerID,
		},
		{
			name:      "other player",
			principal: auth.Principal{Role: "player", PlayerID: &playerID},
			playerID:  otherID,
			wantErr:   true,
		},
		{
			name:      "player without claim",
			principal: auth.Principal{Role: "player"},
			playerID:  playerID,
			wantErr:   true,
		},
		{
			name:      "admin does not use own permission",
			principal: auth.Principal{Role: "admin"},
			playerID:  playerID,
			wantErr:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := authorizer.RequireOwn(test.principal, PlayerOwn, test.playerID)
			if test.wantErr && !errors.Is(err, ErrForbidden) {
				t.Fatalf("RequireOwn() error = %v, want ErrForbidden", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("RequireOwn() error = %v", err)
			}
		})
	}
}
