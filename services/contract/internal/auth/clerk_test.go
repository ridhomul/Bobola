package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MicahParks/jwkset"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type testClerk struct {
	validator  *ClerkValidator
	privateKey *rsa.PrivateKey
	config     ClerkConfig
}

func newTestClerk(t *testing.T, mutate ...func(*ClerkConfig)) *testClerk {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	jwk, err := jwkset.NewJWKFromKey(&privateKey.PublicKey, jwkset.JWKOptions{
		Metadata: jwkset.JWKMetadataOptions{
			ALG: jwkset.AlgRS256,
			KID: "test-key",
			USE: jwkset.UseSig,
		},
	})
	if err != nil {
		t.Fatalf("create JWK: %v", err)
	}

	set := jwkset.JWKSMarshal{Keys: []jwkset.JWKMarshal{jwk.Marshal()}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(set); err != nil {
			t.Errorf("encode JWKS: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	config := ClerkConfig{
		Issuer:            "https://clerk.example.test",
		JWKSURL:           server.URL,
		AuthorizedParties: []string{"http://127.0.0.1:8090"},
	}
	for _, fn := range mutate {
		fn(&config)
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	validator, err := NewClerkValidator(ctx, config)
	if err != nil {
		t.Fatalf("NewClerkValidator: %v", err)
	}

	return &testClerk{
		validator:  validator,
		privateKey: privateKey,
		config:     config,
	}
}

func (tc *testClerk) token(t *testing.T, mutate ...func(*clerkClaims)) string {
	t.Helper()

	claims := clerkClaims{
		AuthorizedParty: "http://127.0.0.1:8090",
		Role:            "coach",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tc.config.Issuer,
			Subject:   "user_test",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	for _, fn := range mutate {
		fn(&claims)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key"
	signed, err := token.SignedString(tc.privateKey)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestClerkValidatorAcceptsValidTokens(t *testing.T) {
	tc := newTestClerk(t)
	playerID := uuid.New()

	tests := []struct {
		name       string
		claims     func(*clerkClaims)
		wantRole   string
		wantPlayer *uuid.UUID
	}{
		{
			name:     "coach",
			claims:   func(*clerkClaims) {},
			wantRole: "coach",
		},
		{
			name: "player with player id",
			claims: func(c *clerkClaims) {
				c.Role = "player"
				c.PlayerID = playerID.String()
			},
			wantRole:   "player",
			wantPlayer: &playerID,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := tc.token(t, test.claims)

			principal, err := tc.validator.Validate(context.Background(), token)
			if err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if principal.Subject != "user_test" {
				t.Errorf("Subject = %q, want user_test", principal.Subject)
			}
			if principal.Role != test.wantRole {
				t.Errorf("Role = %q, want %q", principal.Role, test.wantRole)
			}
			if test.wantPlayer == nil {
				if principal.PlayerID != nil {
					t.Errorf("PlayerID = %v, want nil", principal.PlayerID)
				}
				return
			}
			if principal.PlayerID == nil || *principal.PlayerID != *test.wantPlayer {
				t.Errorf("PlayerID = %v, want %s", principal.PlayerID, test.wantPlayer)
			}
		})
	}
}

func TestClerkValidatorRejectsInvalidTokens(t *testing.T) {
	tc := newTestClerk(t)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate other RSA key: %v", err)
	}

	expired := time.Now().Add(-time.Hour)
	missingExp := (*jwt.NumericDate)(nil)
	wrongSignature := func() string {
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, clerkClaims{
			AuthorizedParty: "http://127.0.0.1:8090",
			Role:            "coach",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    tc.config.Issuer,
				Subject:   "user_test",
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})
		token.Header["kid"] = "test-key"
		signed, err := token.SignedString(otherKey)
		if err != nil {
			t.Fatalf("sign wrong-key token: %v", err)
		}
		return signed
	}()

	tests := []struct {
		name  string
		token string
	}{
		{name: "malformed", token: "not-a-token"},
		{name: "wrong signature", token: wrongSignature},
		{
			name: "expired",
			token: tc.token(t, func(c *clerkClaims) {
				c.ExpiresAt = jwt.NewNumericDate(expired)
			}),
		},
		{
			name: "missing expiration",
			token: tc.token(t, func(c *clerkClaims) {
				c.ExpiresAt = missingExp
			}),
		},
		{
			name: "wrong issuer",
			token: tc.token(t, func(c *clerkClaims) {
				c.Issuer = "https://wrong.example.test"
			}),
		},
		{
			name: "wrong authorized party",
			token: tc.token(t, func(c *clerkClaims) {
				c.AuthorizedParty = "http://evil.example.test"
			}),
		},
		{
			name: "missing authorized party",
			token: tc.token(t, func(c *clerkClaims) {
				c.AuthorizedParty = ""
			}),
		},
		{
			name: "missing subject",
			token: tc.token(t, func(c *clerkClaims) {
				c.Subject = ""
			}),
		},
		{
			name: "missing role",
			token: tc.token(t, func(c *clerkClaims) {
				c.Role = ""
			}),
		},
		{
			name: "player role without player id",
			token: tc.token(t, func(c *clerkClaims) {
				c.Role = "player"
				c.PlayerID = ""
			}),
		},
		{
			name: "invalid player id",
			token: tc.token(t, func(c *clerkClaims) {
				c.Role = "player"
				c.PlayerID = "not-a-uuid"
			}),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := tc.validator.Validate(context.Background(), test.token)
			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf("Validate() error = %v, want ErrUnauthenticated", err)
			}
		})
	}
}

func TestClerkValidatorAudience(t *testing.T) {
	tc := newTestClerk(t, func(c *ClerkConfig) {
		c.Audience = "football-club-os"
	})

	token := tc.token(t)
	if _, err := tc.validator.Validate(context.Background(), token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Validate() without audience error = %v, want ErrUnauthenticated", err)
	}

	token = tc.token(t, func(c *clerkClaims) {
		c.Audience = jwt.ClaimStrings{"football-club-os"}
	})
	if _, err := tc.validator.Validate(context.Background(), token); err != nil {
		t.Fatalf("Validate() with audience error = %v", err)
	}
}

func TestNewClerkValidatorRequiresConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		config ClerkConfig
	}{
		{name: "missing issuer", config: ClerkConfig{JWKSURL: "https://example.test/jwks", AuthorizedParties: []string{"http://app"}}},
		{name: "missing jwks", config: ClerkConfig{Issuer: "https://issuer.test", AuthorizedParties: []string{"http://app"}}},
		{name: "missing parties", config: ClerkConfig{Issuer: "https://issuer.test", JWKSURL: "https://example.test/jwks"}},
		{name: "empty party", config: ClerkConfig{Issuer: "https://issuer.test", JWKSURL: "https://example.test/jwks", AuthorizedParties: []string{""}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewClerkValidator(context.Background(), test.config); err == nil {
				t.Fatal("NewClerkValidator() succeeded, want error")
			}
		})
	}
}
