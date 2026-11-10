package policy

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/contract/internal/auth"
)

func TestAuthorizerRoleMatrix(t *testing.T) {
	authorizer := New()

	tests := []struct {
		role       string
		permission Permission
		want       bool
	}{
		{"admin", ContractRead, true},
		{"admin", ContractWrite, true},
		{"director", ContractRead, true},
		{"director", ContractWrite, true},
		{"coach", ContractSummary, true},
		{"coach", ContractRead, false},
		{"coach", ContractWrite, false},
		{"player", ContractOwn, true},
		{"player", ContractRead, false},
		{"player", ContractWrite, false},
		{"scout", ContractRead, false},
		{"medical", ContractSummary, false},
		{"", ContractRead, false},
		{"unknown", ContractRead, false},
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

func TestRequireOwn(t *testing.T) {
	authorizer := New()
	playerID := uuid.New()
	otherID := uuid.New()

	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, ContractOwn, playerID); err != nil {
		t.Fatalf("own record error = %v", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, ContractOwn, otherID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other record error = %v, want ErrForbidden", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player"}, ContractOwn, playerID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("missing claim error = %v, want ErrForbidden", err)
	}
}
