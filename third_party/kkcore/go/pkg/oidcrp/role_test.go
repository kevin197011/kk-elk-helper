// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import "testing"

func TestResolveLocalRole(t *testing.T) {
	supported := DefaultLadder()
	if got := ResolveLocalRole("viewer", "", "sub", []string{"admin"}, supported); got != "admin" {
		t.Fatalf("admin: %q", got)
	}
	if got := ResolveLocalRole("viewer", "", "sub", []string{"operator", "viewer"}, supported); got != "operator" {
		t.Fatalf("pick higher: %q", got)
	}
	if got := ResolveLocalRole("admin", "", "sub", nil, supported); got != "admin" {
		t.Fatalf("default: %q", got)
	}
	if got := ResolveLocalRole("viewer", "boot", "boot", nil, supported); got != "admin" {
		t.Fatalf("bootstrap: %q", got)
	}
	two := []string{"admin", "viewer"}
	if got := ResolveLocalRole("viewer", "", "sub", []string{"operator"}, two); got != "viewer" {
		t.Fatalf("unsupported ignored: %q", got)
	}
}

func TestMapClaimRoles(t *testing.T) {
	aliases := map[string]string{
		"admin": "admin", "operator": "editor", "viewer": "user", "editor": "editor", "user": "user",
	}
	got := MapClaimRoles([]string{"operator", "viewer", "operator"}, aliases)
	if len(got) != 2 || got[0] != "editor" || got[1] != "user" {
		t.Fatalf("got %#v", got)
	}
}

func TestStoredRoleKeepsAdminOverride(t *testing.T) {
	role, write := StoredRole(true, "admin", "viewer")
	if role != "admin" || write {
		t.Fatalf("manual admin must stick, got %q write=%v", role, write)
	}
	role, write = StoredRole(false, "viewer", "operator")
	if role != "operator" || !write {
		t.Fatalf("claim should replace an unlocked role, got %q write=%v", role, write)
	}
	role, write = StoredRole(false, "viewer", "viewer")
	if role != "viewer" || write {
		t.Fatalf("same role should not write, got %q write=%v", role, write)
	}
}

func TestIdentityAliasesLegacy(t *testing.T) {
	supported := DefaultLadder()
	aliases := IdentityAliases()
	if len(supported) != 3 || supported[1] != "operator" {
		t.Fatalf("ladder: %#v", supported)
	}
	if got := ResolveLocalRoleMapped("viewer", "", "sub", []string{"editor"}, supported, aliases); got != "operator" {
		t.Fatalf("editor: %q", got)
	}
	if got := ResolveLocalRoleMapped("admin", "", "sub", []string{"user"}, supported, aliases); got != "viewer" {
		t.Fatalf("user: %q", got)
	}
	if got := ResolveLocalRoleMapped("viewer", "", "sub", []string{"operator"}, supported, aliases); got != "operator" {
		t.Fatalf("operator: %q", got)
	}
}

func TestRoleAtLeast(t *testing.T) {
	if !RoleAtLeast("admin", "operator") {
		t.Fatal("admin >= operator")
	}
	if RoleAtLeast("viewer", "operator") {
		t.Fatal("viewer < operator")
	}
	if !RoleAtLeast("editor", "viewer") {
		t.Fatal("editor alias")
	}
	if RoleAtLeast("", "viewer") {
		t.Fatal("empty")
	}
}

func TestTokenRedirect(t *testing.T) {
	if got := TokenRedirect("abc", ""); got != "/login?token=abc" {
		t.Fatalf("default: %q", got)
	}
	if got := TokenRedirect("abc", "/app"); got != "/app?token=abc" {
		t.Fatalf("path: %q", got)
	}
}

func TestMemoryState(t *testing.T) {
	s := NewMemoryState(DefaultStateTTL)
	s.Put("x")
	if !s.Consume("x") {
		t.Fatal("consume")
	}
	if s.Consume("x") {
		t.Fatal("second consume")
	}
}
