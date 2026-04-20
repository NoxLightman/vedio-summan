package handler

import (
	"net/http"
	"vedio-summan/internal/model"
	"vedio-summan/internal/repository"

	"github.com/gin-gonic/gin"
)

type SummaryHandler struct {
	videoRepo   *repository.VideoRepository
	summaryRepo *repository.SummaryRepository
	chapterRepo *repository.ChapterRepository
}

func NewSummaryHandler() *SummaryHandler {
	return &SummaryHandler{
		videoRepo:   repository.NewVideoRepository(),
		summaryRepo: repository.NewSummaryRepository(),
		chapterRepo: repository.NewChapterRepository(),
	}
}

type SummaryResponse struct {
	VideoID        string            `json:"video_id"`
	Title          string            `json:"title"`
	Duration       int               `json:"duration,omitempty"`
	OverallSummary string            `json:"overall_summary"`
	Chapters       []ChapterResponse `json:"chapters"`
	CreatedAt      string            `json:"created_at"`
}

type ChapterResponse struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	StartTime  float64  `json:"start_time"`
	EndTime    float64  `json:"end_time"`
	Summary    string   `json:"summary,omitempty"`
	KeyPoints  []string `json:"key_points"`
	OrderIndex int      `json:"order_index"`
}

func (h *SummaryHandler) GetSummary(c *gin.Context) {
	videoID := c.Param("video_id")

	// Get video
	video, err := h.videoRepo.GetByID(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// Get summary
	summary, err := h.summaryRepo.GetByVideoID(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Summary not found for this video"})
		return
	}

	// Get chapters
	chapters, err := h.chapterRepo.GetByVideoID(videoID)
	if err != nil {
		chapters = []model.Chapter{}
	}

	// Convert to response format
	chapterResponses := make([]ChapterResponse, len(chapters))
	for i, ch := range chapters {
		chapterResponses[i] = ChapterResponse{
			ID:         ch.ID,
			Title:      ch.Title,
			StartTime:  ch.StartTime,
			EndTime:    ch.EndTime,
			Summary:    ch.Summary,
			KeyPoints:  ch.GetKeyPoints(),
			OrderIndex: ch.OrderIndex,
		}
	}

	c.JSON(http.StatusOK, SummaryResponse{
		VideoID:        video.ID,
		Title:          video.Title,
		Duration:       video.Duration,
		OverallSummary: summary.OverallSummary,
		Chapters:       chapterResponses,
		CreatedAt:      summary.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}
