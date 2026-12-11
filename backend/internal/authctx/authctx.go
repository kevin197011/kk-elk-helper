// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package authctx

import (
	"context"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
)

type Actor struct {
	UserID   uint
	Username string
	Role     string
}

type key struct{}

func With(ctx context.Context, a *Actor) context.Context {
	return context.WithValue(ctx, key{}, a)
}

func Get(ctx context.Context) *Actor {
	a, _ := ctx.Value(key{}).(*Actor)
	return a
}

func IsAdmin(role string) bool { return oidcrp.RoleAtLeast(role, "admin") }

func CanWrite(role string) bool { return oidcrp.RoleAtLeast(role, "operator") }
