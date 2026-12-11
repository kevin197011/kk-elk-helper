// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import "time"

type SystemConfig struct {
	ID          uint       `db:"id" json:"id"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at" json:"-"`
	Key         string     `db:"key" json:"key"`
	Value       string     `db:"value" json:"value"`
	Description string     `db:"description" json:"description,omitempty"`
}

type CleanupConfig struct {
	Enabled             bool       `json:"enabled"`
	Hour                int        `json:"hour"`
	Minute              int        `json:"minute"`
	RetentionDays       int        `json:"retention_days"`
	LastExecutionStatus string     `json:"last_execution_status,omitempty"`
	LastExecutionTime   *time.Time `json:"last_execution_time,omitempty"`
	LastExecutionResult string     `json:"last_execution_result,omitempty"`
}
