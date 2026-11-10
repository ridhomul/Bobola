// Package policy enforces the action-level permission matrix for the Player
// service. Handlers check permissions, never role names.
package policy

import (
	"errors"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
)

// ErrForbidden is returned when a principal lacks a required permission.
var ErrForbidden = errors.New("forbidden")

// Permission is an action-level permission from ADR-0005.
type Permission string

const (
	PlayerRead    Permission = "player:read"
	PlayerOwn     Permission = "player:own"
	PlayerCreate  Permission = "player:create"
	PlayerUpdate  Permission = "player:update"
	PlayerArchive Permission = "player:archive"
)

// Authorizer checks role permissions and own-record scope.
type Authorizer struct {
	rolePermissions map[string]map[Permission]struct{}
}

// New returns an Authorizer seeded from ADR-0005.
func New() Authorizer {
	return Authorizer{rolePermissions: map[string]map[Permission]struct{}{
		"admin":    permissionSet(PlayerRead, PlayerCreate, PlayerUpdate, PlayerArchive),
		"director": permissionSet(PlayerRead),
		"coach":    permissionSet(PlayerRead, PlayerCreate, PlayerUpdate),
		"scout":    permissionSet(PlayerRead),
		"medical":  permissionSet(PlayerRead),
		"player":   permissionSet(PlayerOwn),
	}}
}

// Can reports whether the principal's role has the permission.
func (a Authorizer) Can(principal auth.Principal, permission Permission) bool {
	permissions, ok := a.rolePermissions[principal.Role]
	if !ok {
		return false
	}
	_, ok = permissions[permission]
	return ok
}

// Require returns ErrForbidden when the permission is missing.
func (a Authorizer) Require(principal auth.Principal, permission Permission) error {
	if !a.Can(principal, permission) {
		return ErrForbidden
	}
	return nil
}

// RequireOwn returns ErrForbidden unless the permission is present and the
// signed player ID matches the requested player.
func (a Authorizer) RequireOwn(principal auth.Principal, permission Permission, playerID uuid.UUID) error {
	if !a.Can(principal, permission) {
		return ErrForbidden
	}
	if principal.PlayerID == nil || *principal.PlayerID != playerID {
		return ErrForbidden
	}
	return nil
}

func permissionSet(permissions ...Permission) map[Permission]struct{} {
	set := make(map[Permission]struct{}, len(permissions))
	for _, permission := range permissions {
		set[permission] = struct{}{}
	}
	return set
}
