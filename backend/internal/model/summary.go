package model

import (
	"time"
)

type Summary struct {
	ID                    string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	VideoID               string    `json:"video_id" gorm:"type:varchar(36);not null;uniqueIndex"`
	OverallSummary        string    `json:"overall_summary" gorm:"type:text;not null"`
	FullTextTranscript    string    `json:"full_text_transcript,omitempty" gorm:"type:text"`
	ModelUsed             string    `json:"model_used,omitempty" gorm:"type:varchar(50)"`
	ProcessingTimeSeconds int       `json:"processing_time_seconds,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
}

func (Summary) TableName() string {
	return "summaries"
}
