// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/oidcrp"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/store"
)

var ErrSSOOnlyLogin = errors.New("this account uses SSO login; password login is not available")

func (s *Service) FindOrCreateSSOUser(username, source string, role models.UserRole) (*models.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, errors.New("SSO username is empty")
	}
	if source == "" {
		source = "sso"
	}
	if parsed, ok := models.ParseRole(string(role)); ok {
		role = parsed
	} else {
		role = models.RoleViewer
	}
	user, err := s.Store.GetUserByUsername(context.Background(), username)
	if err == nil {
		if !user.Enabled {
			return nil, ErrUserDisabled
		}
		next, write := oidcrp.StoredRole(user.RoleManual, string(user.Role), string(role))
		if write {
			user.Role = models.UserRole(next)
			if err := s.Store.SaveUser(context.Background(), user); err != nil {
				return nil, fmt.Errorf("failed to sync SSO role: %w", err)
			}
		}
		return user, nil
	}
	if err != store.ErrNotFound {
		return nil, err
	}
	user = &models.User{Username: username, Role: role, Enabled: true, AuthSource: source}
	placeholder, err := randomPassword()
	if err != nil {
		return nil, err
	}
	if err := user.HashPassword(placeholder); err != nil {
		return nil, err
	}
	if err := s.Store.CreateUser(context.Background(), user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) IssueSessionToken(user *models.User) (string, error) {
	if !user.Enabled {
		return "", ErrUserDisabled
	}
	token, err := s.IssueJWT(user)
	if err != nil {
		return "", err
	}
	_ = s.Store.TouchLastLogin(context.Background(), user.ID)
	return token, nil
}

func randomPassword() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func isLocalAuthSource(source string) bool {
	return source == "" || source == models.AuthSourceLocal
}

func IsLocalAuthSource(source string) bool {
	return isLocalAuthSource(source)
}
