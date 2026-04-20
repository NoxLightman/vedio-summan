package handler

import (
	"encoding/json"
	"fmt"
	"time"
	"vedio-summan/internal/repository"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	repo *repository.JobRepository
}

func NewJobHandler() *JobHandler {
	return &JobHandler{
		repo: repository.NewJobRepository(),
	}
}

func (h *JobHandler) GetJobStatus(c *gin.Context) {
	jobID := c.Param("job_id")

	job, err := h.repo.GetByID(jobID)
	if err != nil {
		c.JSON(404, gin.H{"error": "Job not found"})
		return
	}

	c.JSON(200, job)
}

func (h *JobHandler) StreamJobStatus(c *gin.Context) {
	jobID := c.Param("job_id")

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	var lastStatus string

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	clientGone := c.Request.Context().Done()

	for {
		select {
		case <-clientGone:
			return
		case <-ticker.C:
			job, err := h.repo.GetByID(jobID)
			if err != nil {
				c.JSON(404, gin.H{"error": "Job not found"})
				return
			}

			currentStatus := fmt.Sprintf("%s:%d", job.Status, job.Progress)

			// Only send update if status changed
			if currentStatus != lastStatus {
				lastStatus = currentStatus

				data := map[string]interface{}{
					"job_id":       job.ID,
					"video_id":     job.VideoID,
					"status":       job.Status,
					"progress":     job.Progress,
					"current_step": job.CurrentStep,
				}

				if job.ErrorMessage != "" {
					data["error"] = job.ErrorMessage
				}

				jsonData, _ := json.Marshal(data)
				c.Writer.WriteString(fmt.Sprintf("data: %s\n\n", jsonData))
				c.Writer.Flush()
			}

			// Check if job is terminal
			if job.Status == "completed" || job.Status == "failed" {
				return
			}
		}
	}
}
