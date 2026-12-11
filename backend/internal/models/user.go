// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import (
	"strings"
	"time"

	kkcrypto "github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
)

type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleOperator UserRole = "operator"
	RoleViewer   UserRole = "viewer"

	AuthSourceLocal = "local"
)

// ParseRole maps inbound role strings onto the platform ladder.
func ParseRole(s string) (UserRole, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "admin":
		return RoleAdmin, true
	case "operator", "editor":
		return RoleOperator, true
	case "viewer", "user":
		return RoleViewer, true
	default:
		return "", false
	}
}

func CanWrite(role string) bool {
	return oidcrp.RoleAtLeast(role, "operator")
}

type User struct {
	ID          uint       `db:"id" json:"id"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at" json:"-"`
	Username    string     `db:"username" json:"username"`
	Password    string     `db:"password" json:"-"`
	Email       string     `db:"email" json:"email,omitempty"`
	Role        UserRole   `db:"role" json:"role"`
	RoleManual  bool       `db:"role_manual" json:"-"`
	Enabled     bool       `db:"enabled" json:"enabled"`
	AuthSource  string     `db:"auth_source" json:"auth_source,omitempty"`
	AuthType    string     `db:"-" json:"auth_type,omitempty"`
	LastLoginAt *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
}

func (u *User) HashPassword(password string) error {
	hashed, err := kkcrypto.HashPassword(password)
	if err != nil {
		return err
	}
	u.Password = hashed
	return nil
}

func (u *User) CheckPassword(password string) bool {
	return kkcrypto.CheckPassword(u.Password, password)
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u *User) FillAuthType() {
	if u.AuthSource == "" || u.AuthSource == AuthSourceLocal {
		u.AuthType = "local"
		return
	}
	u.AuthType = "oidc"
}
