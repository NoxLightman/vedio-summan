package model

import (
	"time"
)

type Job struct {
	ID           string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	VideoID      string     `json:"video_id" gorm:"type:varchar(36);not null"`
	Status       string     `json:"status" gorm:"type:varchar(30);default:queued"`
	Progress     int        `json:"progress" gorm:"default:0"`
	CurrentStep  string     `json:"current_step,omitempty" gorm:"type:varchar(50)"`
	ErrorMessage string     `json:"error_message,omitempty" gorm:"type:text"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (Job) TableName() string {
	return "jobs"
}
