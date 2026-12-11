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

type AlertStatus string

const (
	AlertStatusSent   AlertStatus = "sent"
	AlertStatusFailed AlertStatus = "failed"
)

type LogData []map[string]interface{}

func (ld LogData) Value() (driver.Value, error) {
	return json.Marshal(ld)
}

func (ld *LogData) Scan(value interface{}) error {
	if value == nil {
		*ld = nil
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
		*ld = nil
		return nil
	}
	return json.Unmarshal(b, ld)
}

type Alert struct {
	ID        uint        `db:"id" json:"id"`
	CreatedAt time.Time   `db:"created_at" json:"created_at"`
	DeletedAt *time.Time  `db:"deleted_at" json:"-"`
	RuleID    uint        `db:"rule_id" json:"rule_id"`
	Rule      Rule        `db:"-" json:"rule,omitempty"`
	IndexName string      `db:"index_name" json:"index_name"`
	LogCount  int         `db:"log_count" json:"log_count"`
	Logs      LogData     `db:"logs" json:"logs"`
	TimeRange string      `db:"time_range" json:"time_range"`
	Status    AlertStatus `db:"status" json:"status"`
	ErrorMsg  string      `db:"error_msg" json:"error_msg,omitempty"`
}
