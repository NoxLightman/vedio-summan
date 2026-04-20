package model

import (
	"time"
)

type Video struct {
	ID         string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Title      string    `json:"title" gorm:"type:varchar(500);not null"`
	SourceType string    `json:"source_type" gorm:"type:varchar(20);not null"` // 'upload' or 'url'
	SourceURL  string    `json:"source_url,omitempty" gorm:"type:text"`
	FilePath   string    `json:"file_path,omitempty" gorm:"type:varchar(1000)"`
	Duration   int       `json:"duration,omitempty"` // seconds
	FileSize   int64     `json:"file_size,omitempty"`
	Quality    string    `json:"quality,omitempty" gorm:"type:varchar(20);default:'best'"` // 'best', '1080p', '720p', '480p', '360p', 'audio'
	Status     string    `json:"status" gorm:"type:varchar(20);default:processing"`
	ErrorMsg   string    `json:"error_message,omitempty" gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Job        *Job      `json:"job,omitempty" gorm:"foreignKey:VideoID"`
	Summaries  []Summary `json:"summaries,omitempty" gorm:"foreignKey:VideoID"`
	Chapters   []Chapter `json:"chapters,omitempty" gorm:"foreignKey:VideoID"`
}

func (Video) TableName() string {
	return "videos"
}
