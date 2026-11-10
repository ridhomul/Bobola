package policy

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/medical/internal/auth"
)

func TestAuthorizerRoleMatrix(t *testing.T) {
	authorizer := New()
	playerID := uuid.New()

	tests := []struct {
		role       string
		permission Permission
		want       bool
	}{
		{"admin", MedicalRead, true},
		{"admin", MedicalWrite, true},
		{"admin", MedicalSummary, false},
		{"director", MedicalSummary, true},
		{"director", MedicalRead, false},
		{"director", MedicalWrite, false},
		{"coach", MedicalSummary, true},
		{"coach", MedicalRead, false},
		{"medical", MedicalRead, true},
		{"medical", MedicalWrite, true},
		{"medical", MedicalSummary, false},
		{"scout", MedicalRead, false},
		{"scout", MedicalSummary, false},
		{"player", MedicalOwn, true},
		{"player", MedicalRead, false},
		{"player", MedicalWrite, false},
		{"", MedicalRead, false},
		{"unknown", MedicalRead, false},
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

	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, MedicalOwn, playerID); err != nil {
		t.Fatalf("own record error = %v", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player", PlayerID: &playerID}, MedicalOwn, otherID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other record error = %v, want ErrForbidden", err)
	}
	if err := authorizer.RequireOwn(auth.Principal{Role: "player"}, MedicalOwn, playerID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("missing claim error = %v, want ErrForbidden", err)
	}
}
