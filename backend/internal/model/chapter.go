package model

import (
	"encoding/json"
	"time"
)

type Chapter struct {
	ID         string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	VideoID    string    `json:"video_id" gorm:"type:varchar(36);not null;index"`
	Title      string    `json:"title" gorm:"type:varchar(500);not null"`
	StartTime  float64   `json:"start_time" gorm:"not null"`
	EndTime    float64   `json:"end_time" gorm:"not null"`
	Summary    string    `json:"summary,omitempty" gorm:"type:text"`
	KeyPoints  string    `json:"key_points,omitempty" gorm:"type:text"` // JSON array
	OrderIndex int       `json:"order_index" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at"`
}

func (c *Chapter) GetKeyPoints() []string {
	if c.KeyPoints == "" {
		return []string{}
	}
	var points []string
	json.Unmarshal([]byte(c.KeyPoints), &points)
	return points
}

func (c *Chapter) SetKeyPoints(points []string) {
	data, _ := json.Marshal(points)
	c.KeyPoints = string(data)
}

func (Chapter) TableName() string {
	return "chapters"
}
