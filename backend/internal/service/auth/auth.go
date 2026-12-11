// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/sessionjwt"
	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserDisabled       = errors.New("user is disabled")
	ErrUserNotFound       = errors.New("user not found")
	ErrUsernameExists     = errors.New("username already exists")
	ErrEmailExists        = errors.New("email already exists")
	ErrCannotDeleteSelf   = errors.New("cannot delete your own account")
	ErrLastAdmin          = errors.New("cannot remove the last admin user")
	ErrInvalidRole        = errors.New("invalid role")
)

type Service struct {
	Store *store.Store
	JWT   *sessionjwt.Issuer
}

func NewService(st *store.Store, secret string) *Service {
	return &Service{Store: st, JWT: sessionjwt.NewConsole(secret, "kkelk")}
}

func (s *Service) Login(username, password string) (string, *models.User, error) {
	user, err := s.Store.GetUserByUsername(context.Background(), username)
	if err == store.ErrNotFound {
		return "", nil, ErrInvalidCredentials
	}
	if err != nil {
		return "", nil, err
	}
	if !user.Enabled {
		return "", nil, ErrUserDisabled
	}
	if !isLocalAuthSource(user.AuthSource) {
		return "", nil, ErrSSOOnlyLogin
	}
	if !user.CheckPassword(password) {
		return "", nil, ErrInvalidCredentials
	}
	token, err := s.IssueSessionToken(user)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

func (s *Service) ParseToken(token string) (*sessionjwt.Claims, error) {
	return s.JWT.Parse(token)
}

func (s *Service) GetUserByID(userID uint) (*models.User, error) {
	u, err := s.Store.GetUserByID(context.Background(), userID)
	if err == store.ErrNotFound {
		return nil, ErrUserNotFound
	}
	return u, err
}

type UpdateUserInput struct {
	Email   *string
	Role    *models.UserRole
	Enabled *bool
}

func (s *Service) ListUsers() ([]models.User, error) {
	return s.Store.ListUsers(context.Background())
}

func (s *Service) UpdateUser(userID uint, input UpdateUserInput) (*models.User, error) {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if input.Email != nil {
		email := *input.Email
		if email != "" {
			if other, err := s.Store.GetUserByEmail(context.Background(), email); err == nil && other.ID != userID {
				return nil, ErrEmailExists
			}
		}
		user.Email = email
	}
	if input.Role != nil {
		role := *input.Role
		parsed, ok := models.ParseRole(string(role))
		if ok {
			role = parsed
		} else if !s.Store.RoleCodeExists(context.Background(), string(role)) {
			return nil, ErrInvalidRole
		}
		if user.Role == models.RoleAdmin && role != models.RoleAdmin {
			if err := s.ensureAnotherAdmin(userID); err != nil {
				return nil, err
			}
		}
		if role != user.Role && user.AuthSource != "" && user.AuthSource != models.AuthSourceLocal {
			user.RoleManual = true
		}
		user.Role = role
	}
	if input.Enabled != nil {
		if user.Role == models.RoleAdmin && !*input.Enabled {
			if err := s.ensureAnotherAdmin(userID); err != nil {
				return nil, err
			}
		}
		user.Enabled = *input.Enabled
	}
	if err := s.Store.SaveUser(context.Background(), user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) DeleteUser(actorID, targetID uint) error {
	if actorID == targetID {
		return ErrCannotDeleteSelf
	}
	user, err := s.GetUserByID(targetID)
	if err != nil {
		return err
	}
	if user.Role == models.RoleAdmin {
		if err := s.ensureAnotherAdmin(targetID); err != nil {
			return err
		}
	}
	return s.Store.SoftDeleteUser(context.Background(), targetID)
}

func (s *Service) ResetPassword(userID uint, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("new password must be at least 6 characters")
	}
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}
	if err := user.HashPassword(newPassword); err != nil {
		return err
	}
	return s.Store.SaveUser(context.Background(), user)
}

func (s *Service) ensureAnotherAdmin(exclude uint) error {
	n, err := s.Store.CountEnabledAdmins(context.Background(), exclude)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLastAdmin
	}
	return nil
}

func (s *Service) CreateUser(username, password, email string, role models.UserRole) (*models.User, error) {
	parsed, ok := models.ParseRole(string(role))
	if ok {
		role = parsed
	} else if !s.Store.RoleCodeExists(context.Background(), string(role)) {
		return nil, ErrInvalidRole
	}
	if len(password) < 6 {
		return nil, fmt.Errorf("password must be at least 6 characters")
	}
	if _, err := s.Store.GetUserByUsername(context.Background(), username); err == nil {
		return nil, ErrUsernameExists
	}
	if email != "" {
		if _, err := s.Store.GetUserByEmail(context.Background(), email); err == nil {
			return nil, ErrEmailExists
		}
	}
	user := &models.User{Username: username, Email: email, Role: role, Enabled: true, AuthSource: models.AuthSourceLocal}
	if err := user.HashPassword(password); err != nil {
		return nil, err
	}
	if err := s.Store.CreateUser(context.Background(), user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) InitDefaultAdmin() error {
	cfg := config.Current
	username, email, password := "admin", "admin@devops.io", "admin123"
	if cfg != nil {
		if cfg.BootstrapUsername != "" {
			username = cfg.BootstrapUsername
		}
		if cfg.BootstrapEmail != "" {
			email = cfg.BootstrapEmail
		}
		if cfg.BootstrapPassword != "" {
			password = cfg.BootstrapPassword
		}
	}
	u := &models.User{}
	if err := u.HashPassword(password); err != nil {
		return err
	}
	return s.Store.EnsureBootstrapAdmin(context.Background(), username, email, u.Password)
}

func (s *Service) UpdatePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}
	if !isLocalAuthSource(user.AuthSource) {
		return fmt.Errorf("sso users cannot change password here")
	}
	if !user.CheckPassword(oldPassword) {
		return fmt.Errorf("incorrect old password")
	}
	if len(newPassword) < 6 {
		return fmt.Errorf("new password must be at least 6 characters")
	}
	if err := user.HashPassword(newPassword); err != nil {
		return err
	}
	return s.Store.SaveUser(context.Background(), user)
}

func UserIDFromClaims(c *sessionjwt.Claims) uint {
	id, _ := strconv.ParseUint(c.Sub, 10, 64)
	return uint(id)
}

func (s *Service) IssueJWT(user *models.User) (string, error) {
	return s.JWT.Issue(fmt.Sprintf("%d", user.ID), user.Username, string(user.Role))
}
