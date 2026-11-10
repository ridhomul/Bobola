// Package policy enforces the action-level permission matrix for the
// Performance service.
package policy

import (
	"errors"

	"github.com/google/uuid"
	"github.com/ridhomul/Bobola/services/performance/internal/auth"
)

// ErrForbidden is returned when a principal lacks a required permission.
var ErrForbidden = errors.New("forbidden")

// Permission is an action-level permission from ADR-0005.
type Permission string

const (
	PerformanceRead   Permission = "performance:read"
	PerformanceOwn    Permission = "performance:own"
	PerformanceCreate Permission = "performance:create"
	PerformanceUpdate Permission = "performance:update"
)

// Authorizer checks role permissions and own-record scope.
type Authorizer struct {
	rolePermissions map[string]map[Permission]struct{}
}

// New returns an Authorizer seeded from ADR-0005.
func New() Authorizer {
	return Authorizer{rolePermissions: map[string]map[Permission]struct{}{
		"admin":    permissionSet(PerformanceRead, PerformanceCreate, PerformanceUpdate),
		"director": permissionSet(PerformanceRead),
		"coach":    permissionSet(PerformanceRead, PerformanceCreate, PerformanceUpdate),
		"scout":    permissionSet(PerformanceRead),
		"medical":  permissionSet(PerformanceRead),
		"player":   permissionSet(PerformanceOwn),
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
