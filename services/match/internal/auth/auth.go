// Package auth authenticates bearer tokens and exposes the request principal.
package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrUnauthenticated is returned when a request has no valid identity.
var ErrUnauthenticated = errors.New("unauthenticated")

// Principal is the authenticated identity for one request. Role values are
// validated by the authorization layer, not here.
type Principal struct {
	Subject  string
	Role     string
	PlayerID *uuid.UUID
}

// Validator verifies a bearer token and returns the authenticated principal.
type Validator interface {
	Validate(ctx context.Context, token string) (Principal, error)
}

type principalKey struct{}

// WithPrincipal stores the authenticated principal in a request context.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext returns the authenticated principal, if present.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
