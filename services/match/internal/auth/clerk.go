package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const clockSkew = 30 * time.Second

// ClerkConfig contains the public Clerk settings needed to validate session
// tokens. No Clerk secret key is required.
type ClerkConfig struct {
	Issuer            string
	JWKSURL           string
	AuthorizedParties []string
	Audience          string
}

// ClerkValidator validates Clerk session tokens against a cached JWKS.
type ClerkValidator struct {
	keyfunc           keyfunc.Keyfunc
	issuer            string
	authorizedParties map[string]struct{}
	audience          string
}

// NewClerkValidator creates a validator and starts the JWKS refresh loop. The
// context ends the refresh loop when the service shuts down.
func NewClerkValidator(ctx context.Context, config ClerkConfig) (*ClerkValidator, error) {
	issuer := strings.TrimRight(strings.TrimSpace(config.Issuer), "/")
	jwksURL := strings.TrimSpace(config.JWKSURL)
	if issuer == "" {
		return nil, errors.New("CLERK_ISSUER is required")
	}
	if jwksURL == "" {
		return nil, errors.New("CLERK_JWKS_URL is required")
	}
	if len(config.AuthorizedParties) == 0 {
		return nil, errors.New("CLERK_AUTHORIZED_PARTIES is required")
	}

	authorized := make(map[string]struct{}, len(config.AuthorizedParties))
	for _, party := range config.AuthorizedParties {
		party = strings.TrimRight(strings.TrimSpace(party), "/")
		if party == "" {
			return nil, errors.New("CLERK_AUTHORIZED_PARTIES contains an empty value")
		}
		authorized[party] = struct{}{}
	}

	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("load Clerk JWKS: %w", err)
	}

	return &ClerkValidator{
		keyfunc:           jwks,
		issuer:            issuer,
		authorizedParties: authorized,
		audience:          strings.TrimSpace(config.Audience),
	}, nil
}

type clerkClaims struct {
	AuthorizedParty string `json:"azp"`
	Role            string `json:"role"`
	PlayerID        string `json:"player_id"`
	jwt.RegisteredClaims
}

// Validate verifies a Clerk session token and returns its principal.
func (v *ClerkValidator) Validate(ctx context.Context, token string) (Principal, error) {
	claims := &clerkClaims{}
	options := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(v.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(clockSkew),
	}
	if v.audience != "" {
		options = append(options, jwt.WithAudience(v.audience))
	}

	parsed, err := jwt.ParseWithClaims(token, claims, v.keyfunc.KeyfuncCtx(ctx), options...)
	if err != nil {
		return Principal{}, fmt.Errorf("%w: token verification failed: %v", ErrUnauthenticated, err)
	}
	if parsed == nil || !parsed.Valid {
		return Principal{}, fmt.Errorf("%w: token verification failed", ErrUnauthenticated)
	}
	if claims.Subject == "" {
		return Principal{}, fmt.Errorf("%w: subject is missing", ErrUnauthenticated)
	}
	if claims.AuthorizedParty == "" {
		return Principal{}, fmt.Errorf("%w: authorized party is missing", ErrUnauthenticated)
	}
	if _, ok := v.authorizedParties[strings.TrimRight(claims.AuthorizedParty, "/")]; !ok {
		return Principal{}, fmt.Errorf("%w: authorized party is not allowed", ErrUnauthenticated)
	}
	if claims.Role == "" {
		return Principal{}, fmt.Errorf("%w: role is missing", ErrUnauthenticated)
	}

	var playerID *uuid.UUID
	if claims.PlayerID != "" {
		id, err := uuid.Parse(claims.PlayerID)
		if err != nil || id == uuid.Nil {
			return Principal{}, fmt.Errorf("%w: player_id is invalid", ErrUnauthenticated)
		}
		playerID = &id
	}
	if claims.Role == "player" && playerID == nil {
		return Principal{}, fmt.Errorf("%w: player_id is required for the player role", ErrUnauthenticated)
	}

	return Principal{
		Subject:  claims.Subject,
		Role:     claims.Role,
		PlayerID: playerID,
	}, nil
}
