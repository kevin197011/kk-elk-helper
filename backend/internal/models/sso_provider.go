// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import "time"

const SSOTypeOIDC = "oidc"

type SSOProvider struct {
	ID         uint       `db:"id" json:"id"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at" json:"-"`
	Type       string     `db:"type" json:"type"`
	Name       string     `db:"name" json:"name"`
	Enabled    bool       `db:"enabled" json:"enabled"`
	ConfigJSON string     `db:"config_json" json:"config_json"`
}
