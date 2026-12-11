// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package store

import (
	"context"
	"fmt"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
)

func (s *Store) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	var u models.User
	err := s.db.GetContext(ctx, &u, `SELECT * FROM users WHERE id=$1 AND `+alive, id)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var u models.User
	err := s.db.GetContext(ctx, &u, `SELECT * FROM users WHERE username=$1 AND `+alive, username)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := s.db.GetContext(ctx, &u, `SELECT * FROM users WHERE email=$1 AND `+alive, email)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) ListUsers(ctx context.Context) ([]models.User, error) {
	var list []models.User
	err := s.db.SelectContext(ctx, &list, `SELECT * FROM users WHERE `+alive+` ORDER BY id ASC`)
	return list, err
}

func (s *Store) CreateUser(ctx context.Context, u *models.User) error {
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now
	return s.db.QueryRowxContext(ctx, `
		INSERT INTO users (created_at, updated_at, username, password, email, role, enabled, auth_source)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		u.CreatedAt, u.UpdatedAt, u.Username, u.Password, u.Email, u.Role, u.Enabled, u.AuthSource,
	).Scan(&u.ID)
}

func (s *Store) SaveUser(ctx context.Context, u *models.User) error {
	u.UpdatedAt = time.Now()
	_, err := s.db.ExecContext(ctx, `
		UPDATE users SET updated_at=$1, username=$2, password=$3, email=$4, role=$5, enabled=$6,
			auth_source=$7, last_login_at=$8, role_manual=$9 WHERE id=$10 AND `+alive,
		u.UpdatedAt, u.Username, u.Password, u.Email, u.Role, u.Enabled, u.AuthSource, u.LastLoginAt, u.RoleManual, u.ID)
	return err
}

func (s *Store) SoftDeleteUser(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET deleted_at=now(), updated_at=now() WHERE id=$1 AND `+alive, id)
	return err
}

func (s *Store) CountEnabledAdmins(ctx context.Context, excludeID uint) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, `
		SELECT COUNT(*) FROM users WHERE role='admin' AND enabled=true AND id<>$1 AND `+alive, excludeID)
	return n, err
}

func (s *Store) EnsureBootstrapAdmin(ctx context.Context, username, email, passwordHash string) error {
	u, err := s.GetUserByUsername(ctx, username)
	if err == nil {
		need := false
		if u.AuthSource == "" {
			u.AuthSource = models.AuthSourceLocal
			need = true
		}
		if u.Role != models.RoleAdmin {
			u.Role = models.RoleAdmin
			need = true
		}
		if !u.Enabled {
			u.Enabled = true
			need = true
		}
		if need {
			return s.SaveUser(ctx, u)
		}
		return nil
	}
	if err != ErrNotFound {
		return err
	}
	admin := &models.User{
		Username: username, Email: email, Password: passwordHash,
		Role: models.RoleAdmin, Enabled: true, AuthSource: models.AuthSourceLocal,
	}
	return s.CreateUser(ctx, admin)
}

func (s *Store) TouchLastLogin(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET last_login_at=now(), updated_at=now() WHERE id=$1`, id)
	return err
}

func wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
