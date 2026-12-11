// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

// ResolveLocalRole maps IdP role claims onto a local RBAC role.
// supported is ordered highest → lowest privilege (e.g. admin, operator, viewer).
//
// Rules:
//  1. bootstrapSub match → supported[0]
//  2. else highest privilege among claimRoles ∩ supported
//  3. else defaultRole if in supported, else lowest supported
func ResolveLocalRole(defaultRole, bootstrapSub, sub string, claimRoles, supported []string) string {
	if len(supported) == 0 {
		if defaultRole != "" {
			return defaultRole
		}
		return "viewer"
	}
	if bootstrapSub != "" && bootstrapSub == sub {
		return supported[0]
	}
	lowest := supported[len(supported)-1]
	bestIdx := len(supported) - 1
	best := lowest
	found := false
	for _, r := range claimRoles {
		if i := indexOf(supported, r); i >= 0 && (!found || i < bestIdx) {
			best = r
			bestIdx = i
			found = true
		}
	}
	if found {
		return best
	}
	if defaultRole == "" {
		return lowest
	}
	if indexOf(supported, defaultRole) >= 0 {
		return defaultRole
	}
	return lowest
}

// MapClaimRoles remaps IdP role strings via aliases (e.g. operator→editor).
// Unknown roles are dropped. Order preserved; duplicates removed.
func MapClaimRoles(claimRoles []string, aliases map[string]string) []string {
	if len(claimRoles) == 0 {
		return nil
	}
	out := make([]string, 0, len(claimRoles))
	seen := map[string]struct{}{}
	for _, r := range claimRoles {
		mapped, ok := aliases[r]
		if !ok || mapped == "" {
			continue
		}
		if _, dup := seen[mapped]; dup {
			continue
		}
		seen[mapped] = struct{}{}
		out = append(out, mapped)
	}
	return out
}

// ResolveLocalRoleMapped applies aliases then ResolveLocalRole.
func ResolveLocalRoleMapped(defaultRole, bootstrapSub, sub string, claimRoles, supported []string, aliases map[string]string) string {
	mapped := claimRoles
	if len(aliases) > 0 {
		mapped = MapClaimRoles(claimRoles, aliases)
	}
	return ResolveLocalRole(defaultRole, bootstrapSub, sub, mapped, supported)
}

// DefaultLadder is the platform local RBAC order (highest → lowest).
// Products pass this as supported[] unless they are a documented exception
// (kkvideo / kkmcp / kkinsight).
func DefaultLadder() []string {
	return []string{"admin", "operator", "viewer"}
}

// IdentityAliases maps KKSSO business roles 1:1 onto the platform ladder
// (admin / operator / viewer). Legacy product names are accepted inbound only:
// editor→operator, user→viewer. Do not persist editor/user as local roles.
func IdentityAliases() map[string]string {
	return map[string]string{
		"admin":    "admin",
		"operator": "operator",
		"viewer":   "viewer",
		"editor":   "operator",
		"user":     "viewer",
	}
}

// RoleAtLeast reports whether role is at least min on DefaultLadder
// (admin > operator > viewer). IdentityAliases apply (editor→operator, user→viewer).
func RoleAtLeast(role, min string) bool {
	aliases := IdentityAliases()
	if mapped, ok := aliases[role]; ok {
		role = mapped
	}
	if mapped, ok := aliases[min]; ok {
		min = mapped
	}
	ladder := DefaultLadder()
	ri := indexOf(ladder, role)
	mi := indexOf(ladder, min)
	return ri >= 0 && mi >= 0 && ri <= mi
}

// StoredRole keeps an admin override across later SSO logins.
// write is false when roleManual is set or current already equals desired.
func StoredRole(roleManual bool, current, desired string) (string, bool) {
	if roleManual || current == desired {
		return current, false
	}
	return desired, true
}

func indexOf(supported []string, role string) int {
	for i, r := range supported {
		if r == role {
			return i
		}
	}
	return -1
}
