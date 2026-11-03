// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	ChannelTypeLark  = "lark"
	ChannelTypeTeams = "teams"
)

// Channel represents a notification channel (Lark or Teams webhook).
type Channel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name        string     `gorm:"not null;uniqueIndex" json:"name"`
	Type        string     `gorm:"not null;default:lark;size:32" json:"type"`
	WebhookURL  string     `gorm:"not null;type:text" json:"webhook_url"`
	IsDefault   bool       `gorm:"default:false" json:"is_default"`
	Description string     `json:"description,omitempty"`
	Enabled     bool       `gorm:"default:true" json:"enabled"`
	LastTestAt  *time.Time `json:"last_test_at,omitempty"`
	TestStatus  string     `gorm:"default:unknown" json:"test_status"`
	TestError   string     `gorm:"type:text" json:"test_error,omitempty"`

	// UsageCount is populated by list APIs; not a DB column.
	UsageCount int64 `gorm:"-" json:"usage_count"`
}

// TableName specifies the table name for Channel.
func (Channel) TableName() string {
	return "channels"
}

// IsValidChannelType reports whether t is a supported channel type.
func IsValidChannelType(t string) bool {
	return t == ChannelTypeLark || t == ChannelTypeTeams
}
