// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import "time"

type ESConfig struct {
	ID            uint       `db:"id" json:"id"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at" json:"-"`
	Name          string     `db:"name" json:"name"`
	URL           string     `db:"url" json:"url"`
	Username      string     `db:"username" json:"username,omitempty"`
	Password      string     `db:"password" json:"-"`
	PasswordEnc   string     `db:"password_enc" json:"-"`
	UseSSL        bool       `db:"use_ssl" json:"use_ssl"`
	SkipVerify    bool       `db:"skip_verify" json:"skip_verify"`
	CACertificate string     `db:"ca_certificate" json:"-"`
	IsDefault     bool       `db:"is_default" json:"is_default"`
	Description   string     `db:"description" json:"description,omitempty"`
	Enabled       bool       `db:"enabled" json:"enabled"`
	LastTestAt    *time.Time `db:"last_test_at" json:"last_test_at,omitempty"`
	TestStatus    string     `db:"test_status" json:"test_status"`
	TestError     string     `db:"test_error" json:"test_error,omitempty"`
}
