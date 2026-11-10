package policy

import (
	"testing"

	"github.com/ridhomul/Bobola/services/match/internal/auth"
)

func TestAuthorizerRoleMatrix(t *testing.T) {
	authorizer := New()

	tests := []struct {
		role       string
		permission Permission
		want       bool
	}{
		{"admin", MatchRead, true},
		{"admin", MatchCreate, true},
		{"admin", MatchUpdate, true},
		{"director", MatchRead, true},
		{"director", MatchCreate, false},
		{"coach", MatchRead, true},
		{"coach", MatchCreate, true},
		{"coach", MatchUpdate, true},
		{"scout", MatchRead, true},
		{"scout", MatchCreate, false},
		{"medical", MatchRead, true},
		{"medical", MatchUpdate, false},
		{"player", MatchRead, true},
		{"player", MatchUpdate, false},
		{"", MatchRead, false},
		{"unknown", MatchRead, false},
	}

	for _, test := range tests {
		t.Run(test.role+"/"+string(test.permission), func(t *testing.T) {
			principal := auth.Principal{Subject: "user_test", Role: test.role}
			if got := authorizer.Can(principal, test.permission); got != test.want {
				t.Errorf("Can(%q, %q) = %v, want %v", test.role, test.permission, got, test.want)
			}
		})
	}
}
