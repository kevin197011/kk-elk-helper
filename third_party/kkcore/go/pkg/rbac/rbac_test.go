// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package rbac

import "testing"

func TestAllowed(t *testing.T) {
	if !Allowed(CodeAdmin, nil, PermUsersWrite) {
		t.Fatal("admin bypass")
	}
	if Allowed(CodeViewer, DefaultGrants(CodeViewer), PermUsersWrite) {
		t.Fatal("viewer must not write users")
	}
	if !Allowed(CodeOperator, DefaultGrants(CodeOperator), PermJobsWrite) {
		t.Fatal("operator jobs:write")
	}
	op := DefaultGrants(CodeOperator)
	if Allowed(CodeOperator, op, PermUsersRead) || Allowed(CodeOperator, op, PermRolesRead) || Allowed(CodeOperator, op, PermAuditsRead) || Allowed(CodeOperator, op, PermTokensRead) {
		t.Fatal("operator must not view users, roles, audits, or tokens")
	}
	vw := DefaultGrants(CodeViewer)
	if Allowed(CodeViewer, vw, PermUsersRead) || Allowed(CodeViewer, vw, PermRolesRead) || Allowed(CodeViewer, vw, PermAuditsRead) || Allowed(CodeViewer, vw, PermTokensRead) {
		t.Fatal("viewer must not view users, roles, audits, or tokens")
	}
	if !Allowed("custom", []string{PermAll}, PermSettingsWrite) {
		t.Fatal("wildcard")
	}
	if !Allowed("custom", []string{PermRolesWrite}, PermRolesWrite) {
		t.Fatal("exact match")
	}
}
