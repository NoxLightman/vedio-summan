package model

import "time"

type Platform struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"uniqueIndex;size:50;not null" json:"name"`
	DisplayName  string    `gorm:"size:100" json:"display_name"`
	URLPatterns  string    `gorm:"size:500" json:"url_patterns"` // comma-separated patterns
	IconName     string    `gorm:"size:50" json:"icon_name"`     // lucide icon name
	CookiePath   string    `gorm:"size:255" json:"cookie_path"`
	CookieExists bool      `gorm:"-" json:"cookie_exists"` // computed field
	CookieSize   int64     `gorm:"-" json:"cookie_size"`   // computed field
	Enabled      bool      `gorm:"default:true" json:"enabled"`
	Region       string    `gorm:"size:20;default:'international'" json:"region"` // "international" or "domestic"
	Priority     int       `gorm:"default:0" json:"priority"`                     // higher = checked first
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
