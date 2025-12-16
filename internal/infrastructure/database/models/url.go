package models

import (
	"time"

	"gorm.io/gorm"
)

// URL represents the GORM model for URLs table
type URL struct {
	ID          string     `gorm:"type:varchar(36);primaryKey" json:"id"`
	OriginalURL string     `gorm:"type:text;not null" json:"original_url"`
	ShortCode   string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"short_code"`
	CreatedAt   time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime;index" json:"updated_at"`
	ExpiresAt   *time.Time `gorm:"type:timestamp;index" json:"expires_at,omitempty"`
	ClickCount  int64      `gorm:"default:0;index" json:"click_count"`
	IsActive    bool       `gorm:"default:true;index" json:"is_active"`
}

// TableName returns the table name for GORM
func (URL) TableName() string {
	return "urls"
}

// BeforeCreate will set a UUID rather than numeric ID
func (u *URL) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		// ID should be set by the service layer using UUID
		return nil
	}
	return nil
}
