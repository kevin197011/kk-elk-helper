// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type QueryCondition struct {
	Field    string      `json:"field" yaml:"field"`
	Type     string      `json:"type,omitempty" yaml:"type,omitempty"`
	Value    interface{} `json:"value" yaml:"value"`
	Operator string      `json:"operator,omitempty" yaml:"operator,omitempty"`
	Op       string      `json:"op,omitempty" yaml:"op,omitempty"`
	Logic    string      `json:"logic,omitempty" yaml:"logic,omitempty"`
}

type QueryConditions []QueryCondition

func (qc QueryConditions) Value() (driver.Value, error) {
	return json.Marshal(qc)
}

func (qc *QueryConditions) Scan(value interface{}) error {
	if value == nil {
		*qc = nil
		return nil
	}
	var b []byte
	switch v := value.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return nil
	}
	if len(b) == 0 || string(b) == "null" {
		*qc = nil
		return nil
	}
	return json.Unmarshal(b, qc)
}

type Rule struct {
	ID           uint            `db:"id" json:"id"`
	CreatedAt    time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time      `db:"deleted_at" json:"-"`
	Name         string          `db:"name" json:"name"`
	IndexPattern string          `db:"index_pattern" json:"index_pattern"`
	Queries      QueryConditions `db:"queries" json:"queries"`
	Enabled      bool            `db:"enabled" json:"enabled"`
	Interval     int             `db:"interval" json:"interval"`
	ESConfigID   *uint           `db:"es_config_id" json:"es_config_id,omitempty"`
	ESConfig     *ESConfig       `db:"-" json:"es_config,omitempty"`
	LarkWebhook  string          `db:"lark_webhook" json:"lark_webhook"`
	ChannelIDs   []uint          `db:"-" json:"channel_ids"`
	Channels     []Channel       `db:"-" json:"channels,omitempty"`
	// LegacyLarkConfigID is write-only: imports exported before channels carry lark_config_id.
	LegacyLarkConfigID *uint      `db:"-" json:"lark_config_id,omitempty"`
	Description        string     `db:"description" json:"description,omitempty"`
	LastRunTime        *time.Time `db:"last_run_time" json:"last_run_time,omitempty"`
	RunCount           int64      `db:"run_count" json:"run_count"`
	AlertCount         int64      `db:"alert_count" json:"alert_count"`
}
