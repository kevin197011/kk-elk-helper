// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package i18n

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFromAcceptLanguage(t *testing.T) {
	if FromAcceptLanguage("") != LangZH {
		t.Fatal("default zh")
	}
	if FromAcceptLanguage("en-US,en;q=0.9") != LangEN {
		t.Fatal("en")
	}
	if FromAcceptLanguage("zh-CN,zh;q=0.9") != LangZH {
		t.Fatal("zh")
	}
}

func TestBindAndMessage(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "en")
	Bind(rec, req)
	if LangFromWriter(rec) != LangEN {
		t.Fatalf("lang=%s", LangFromWriter(rec))
	}
	if Message(LangEN, "FORBIDDEN", "x") != "Forbidden" {
		t.Fatal(Message(LangEN, "FORBIDDEN", "x"))
	}
	if Message(LangZH, "FORBIDDEN", "x") != "禁止访问" {
		t.Fatal(Message(LangZH, "FORBIDDEN", "x"))
	}
	if Message(LangEN, "FORBIDDEN", "admin required") != "Admin required" {
		t.Fatal("message wins over code")
	}
	if Message(LangZH, "FORBIDDEN", "admin required") != "需要管理员权限" {
		t.Fatal("message wins over code zh")
	}
	if Message(LangEN, "", "invalid credentials") != "Invalid credentials" {
		t.Fatal(Message(LangEN, "", "invalid credentials"))
	}
	if Message(LangZH, "", "invalid credentials") != "用户名或密码错误" {
		t.Fatal(Message(LangZH, "", "invalid credentials"))
	}
	if Message(LangEN, "", "role must be admin, operator, or viewer") != "Role must be admin, operator, or viewer" {
		t.Fatal(Message(LangEN, "", "role must be admin, operator, or viewer"))
	}
	if Message(LangZH, "", "role must be admin, operator, or viewer") != "角色只能是 admin / operator / viewer" {
		t.Fatal(Message(LangZH, "", "role must be admin, operator, or viewer"))
	}
	if Message(LangEN, "", "space role cannot exceed global role") != "Space role cannot exceed the global role" {
		t.Fatal(Message(LangEN, "", "space role cannot exceed global role"))
	}
	if Message(LangZH, "", "space role cannot exceed global role") != "空间角色不能高于全局角色" {
		t.Fatal(Message(LangZH, "", "space role cannot exceed global role"))
	}
	if Message(LangEN, "", "remote record changed; refresh and retry") != "Remote record changed; refresh and retry" {
		t.Fatal(Message(LangEN, "", "remote record changed; refresh and retry"))
	}
	if Message(LangZH, "", "remote record changed; refresh and retry") != "远端记录已变更，请刷新后重试" {
		t.Fatal(Message(LangZH, "", "remote record changed; refresh and retry"))
	}
	if Message(LangEN, "CONFLICT", "x") != "Conflict" {
		t.Fatal("conflict code wins in EN")
	}
	if Message(LangZH, "CONFLICT", "x") != "冲突" {
		t.Fatal("conflict code wins in ZH")
	}
	if Message(LangEN, "", "permission denied: roles:write") != "Permission denied: roles:write" {
		t.Fatal(Message(LangEN, "X", "permission denied: roles:write"))
	}
	if Message(LangZH, "", "permission denied: roles:write") != "权限不足: roles:write" {
		t.Fatal(Message(LangZH, "X", "permission denied: roles:write"))
	}
}
