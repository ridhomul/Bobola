package policy

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/performance/internal/auth"
)

func TestAuthorizerRoleMatrix(t *testing.T) {
	authorizer := New()
	playerID := uuid.New()

	tests := []struct {
		role       string
		permission Permission
		want       bool
	}{
		{"admin", PerformanceRead, true},
		{"admin", PerformanceCreate, true},
		{"director", PerformanceRead, true},
		{"director", PerformanceCreate, false},
		{"coach", PerformanceRead, true},
		{"coach", PerformanceCreate, true},
		{"scout", PerformanceRead, true},
		{"scout", PerformanceCreate, false},
		{"medical", PerformanceRead, true},
		{"medical", PerformanceCreate, false},
		{"player", PerformanceRead, false},
		{"player", PerformanceOwn, true},
		{"player", PerformanceCreate, false},
		{"", PerformanceRead, false},
		{"unknown", PerformanceRead, false},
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

	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, PerformanceOwn, playerID); err != nil {
		t.Fatalf("own record error = %v", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, PerformanceOwn, otherID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other record error = %v, want ErrForbidden", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player"}, PerformanceOwn, playerID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("missing claim error = %v, want ErrForbidden", err)
	}
}
