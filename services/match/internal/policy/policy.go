// Package policy enforces the action-level permission matrix for the Match
// service.
package policy

import (
	"errors"

	"github.com/ridhomul/Bobola/services/match/internal/auth"
)

// ErrForbidden is returned when a principal lacks a required permission.
var ErrForbidden = errors.New("forbidden")

// Permission is an action-level permission from ADR-0005.
type Permission string

const (
	MatchRead   Permission = "match:read"
	MatchCreate Permission = "match:create"
	MatchUpdate Permission = "match:update"
)

// Authorizer checks role permissions.
type Authorizer struct {
	rolePermissions map[string]map[Permission]struct{}
}

// New returns an Authorizer seeded from ADR-0005.
func New() Authorizer {
	return Authorizer{rolePermissions: map[string]map[Permission]struct{}{
		"admin":    permissionSet(MatchRead, MatchCreate, MatchUpdate),
		"director": permissionSet(MatchRead),
		"coach":    permissionSet(MatchRead, MatchCreate, MatchUpdate),
		"scout":    permissionSet(MatchRead),
		"medical":  permissionSet(MatchRead),
		"player":   permissionSet(MatchRead),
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

func permissionSet(permissions ...Permission) map[Permission]struct{} {
	set := make(map[Permission]struct{}, len(permissions))
	for _, permission := range permissions {
		set[permission] = struct{}{}
	}
	return set
}
