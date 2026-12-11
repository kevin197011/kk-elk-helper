// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/rbac"
)

var (
	ErrRoleExists   = errors.New("role code already exists")
	ErrRoleNotFound = errors.New("role not found")
	ErrSystemRole   = errors.New("system role cannot be deleted")
	roleCodeRE      = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)
)

type Role struct {
	ID          string `db:"id" json:"id"`
	Code        string `db:"code" json:"code"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	IsSystem    bool   `db:"is_system" json:"is_system"`
	CreatedAt   string `db:"created_at" json:"created_at"`
	UpdatedAt   string `db:"updated_at" json:"updated_at"`
}

func ValidRoleCode(code string) bool { return roleCodeRE.MatchString(code) }

func elkDefaultGrants(code string) []string {
	switch code {
	case rbac.CodeAdmin:
		return []string{rbac.PermAll}
	case rbac.CodeOperator:
		return []string{
			rbac.PermSettingsWrite,
			"rules:read",
			"rules:write",
			"alerts:read",
			"alerts:write",
			"sources:read",
			"sources:write",
			"channels:read",
			"channels:write",
		}
	case rbac.CodeViewer:
		return []string{
			"rules:read",
			"alerts:read",
			"sources:read",
			"channels:read",
		}
	default:
		return nil
	}
}

func (s *Store) EnsureRBAC(ctx context.Context) error {
	t := time.Now().UTC().Format(time.RFC3339)
	for _, r := range rbac.SystemRoles() {
		id := "role-" + r.Code
		var exists string
		err := s.db.GetContext(ctx, &exists, s.db.Rebind(`SELECT id FROM roles WHERE code=?`), r.Code)
		if err == sql.ErrNoRows {
			_, err = s.db.ExecContext(ctx, s.db.Rebind(`INSERT INTO roles(id,code,name,description,is_system,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`),
				id, r.Code, r.Name, r.Desc, s.boolInt(true), t, t)
			if err != nil {
				return err
			}
			exists = id
		} else if err != nil {
			return err
		}
		_, err = s.db.ExecContext(ctx, s.db.Rebind(`UPDATE roles SET name=?, description=?, updated_at=? WHERE code=? AND (name<>? OR description<>?)`), r.Name, r.Desc, t, r.Code, r.Name, r.Desc)
		if err != nil {
			return err
		}
		var n int
		_ = s.db.GetContext(ctx, &n, s.db.Rebind(`SELECT COUNT(*) FROM role_permissions WHERE role_id=?`), exists)
		if n == 0 {
			for _, p := range elkDefaultGrants(r.Code) {
				if _, err := s.db.ExecContext(ctx, s.db.Rebind(`INSERT INTO role_permissions(role_id, permission) VALUES(?,?)`), exists, p); err != nil {
					return err
				}
			}
		}
	}
	for _, role := range rbac.SystemRoles() {
		for _, perm := range rbac.RevokedGrants(role.Code) {
			if _, err := s.db.ExecContext(ctx, s.db.Rebind(`DELETE FROM role_permissions WHERE role_id=? AND permission=?`), "role-"+role.Code, perm); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Store) ListRoles(ctx context.Context) ([]Role, error) {
	var out []Role
	err := s.db.SelectContext(ctx, &out, `SELECT id,code,name,description,is_system,created_at,updated_at FROM roles ORDER BY is_system DESC, code`)
	return out, err
}

func (s *Store) GetRole(ctx context.Context, id string) (*Role, error) {
	var r Role
	err := s.db.GetContext(ctx, &r, s.db.Rebind(`SELECT id,code,name,description,is_system,created_at,updated_at FROM roles WHERE id=?`), id)
	if err == sql.ErrNoRows {
		return nil, ErrRoleNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) GetRoleByCode(ctx context.Context, code string) (*Role, error) {
	var r Role
	err := s.db.GetContext(ctx, &r, s.db.Rebind(`SELECT id,code,name,description,is_system,created_at,updated_at FROM roles WHERE code=?`), code)
	if err == sql.ErrNoRows {
		return nil, ErrRoleNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) CreateRole(ctx context.Context, code, name, description string) (*Role, error) {
	code = strings.TrimSpace(strings.ToLower(code))
	name = strings.TrimSpace(name)
	if !ValidRoleCode(code) {
		return nil, fmt.Errorf("invalid role code")
	}
	if name == "" {
		return nil, fmt.Errorf("name required")
	}
	if _, err := s.GetRoleByCode(ctx, code); err == nil {
		return nil, ErrRoleExists
	} else if !errors.Is(err, ErrRoleNotFound) {
		return nil, err
	}
	id := uuid.NewString()
	t := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, s.db.Rebind(`INSERT INTO roles(id,code,name,description,is_system,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`),
		id, code, name, description, s.boolInt(false), t, t)
	if err != nil {
		return nil, err
	}
	return s.GetRole(ctx, id)
}

func (s *Store) UpdateRole(ctx context.Context, id, name, description string) error {
	if _, err := s.GetRole(ctx, id); err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name required")
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind(`UPDATE roles SET name=?, description=?, updated_at=? WHERE id=?`), name, description, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

func (s *Store) DeleteRole(ctx context.Context, id string) error {
	r, err := s.GetRole(ctx, id)
	if err != nil {
		return err
	}
	if r.IsSystem {
		return ErrSystemRole
	}
	var n int
	_ = s.db.GetContext(ctx, &n, s.db.Rebind(`SELECT COUNT(*) FROM users WHERE role=?`), r.Code)
	if n > 0 {
		return fmt.Errorf("role is assigned to %d user(s)", n)
	}
	_, err = s.db.ExecContext(ctx, s.db.Rebind(`DELETE FROM roles WHERE id=?`), id)
	return err
}

func (s *Store) ListRolePermissions(ctx context.Context, roleID string) ([]string, error) {
	var out []string
	err := s.db.SelectContext(ctx, &out, s.db.Rebind(`SELECT permission FROM role_permissions WHERE role_id=? ORDER BY permission`), roleID)
	return out, err
}

func (s *Store) ReplaceRolePermissions(ctx context.Context, roleID string, perms []string) error {
	r, err := s.GetRole(ctx, roleID)
	if err != nil {
		return err
	}
	if r.Code == rbac.CodeAdmin {
		perms = []string{rbac.PermAll}
	}
	seen := map[string]struct{}{}
	clean := make([]string, 0, len(perms))
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		clean = append(clean, p)
	}
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM role_permissions WHERE role_id=?`), roleID); err != nil {
		return err
	}
	for _, p := range clean {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO role_permissions(role_id, permission) VALUES(?,?)`), roleID, p); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE roles SET updated_at=? WHERE id=?`), time.Now().UTC().Format(time.RFC3339), roleID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) PermissionsForRoleCode(ctx context.Context, code string) ([]string, error) {
	r, err := s.GetRoleByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return elkDefaultGrants(code), nil
		}
		return nil, err
	}
	return s.ListRolePermissions(ctx, r.ID)
}

func (s *Store) RoleCodeExists(ctx context.Context, code string) bool {
	_, err := s.GetRoleByCode(ctx, code)
	return err == nil
}

func (s *Store) boolInt(v bool) any { return v }
