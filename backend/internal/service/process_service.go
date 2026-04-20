package service

import (
	"fmt"
	"log"
	"sync"
	"time"
	"vedio-summan/internal/model"
	"vedio-summan/internal/repository"
	"vedio-summan/pkg/storage"
)

type ProcessService struct {
	videoRepo   *repository.VideoRepository
	jobRepo     *repository.JobRepository
	summaryRepo *repository.SummaryRepository
	chapterRepo *repository.ChapterRepository
	downloadSvc *DownloadService
	tasks       sync.Map // videoID -> *ProcessTask
}

type ProcessTask struct {
	VideoID string
	Status  string
	Error   error
}

var (
	processServiceInstance *ProcessService
	processServiceOnce     sync.Once
)

func GetProcessService() *ProcessService {
	processServiceOnce.Do(func() {
		processServiceInstance = &ProcessService{
			videoRepo:   repository.NewVideoRepository(),
			jobRepo:     repository.NewJobRepository(),
			summaryRepo: repository.NewSummaryRepository(),
			chapterRepo: repository.NewChapterRepository(),
			downloadSvc: NewDownloadService(storage.GetUploadDir()),
		}
	})
	return processServiceInstance
}

func (s *ProcessService) StartProcessing(videoID string) {
	log.Printf("StartProcessing called for videoID: %s", videoID)

	// Check if already processing
	if _, exists := s.tasks.Load(videoID); exists {
		log.Printf("Video %s already processing, skipping", videoID)
		return
	}

	task := &ProcessTask{Status: "processing"}
	s.tasks.Store(videoID, task)

	log.Printf("Starting goroutine for videoID: %s", videoID)
	go s.processVideo(videoID)
}

func (s *ProcessService) processVideo(videoID string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("processVideo panic recovered: %v", r)
		}
		s.tasks.Delete(videoID)
	}()

	log.Printf("processVideo started for videoID: %s", videoID)

	// Get video and job
	video, err := s.videoRepo.GetByID(videoID)
	if err != nil {
		log.Printf("Video not found: %s", videoID)
		return
	}
	log.Printf("Video found: %s, status: %s", videoID, video.Status)

	job, err := s.jobRepo.GetByVideoID(videoID)
	if err != nil {
		log.Printf("Job not found for video: %s", videoID)
		return
	}

	// Update job started
	now := time.Now()
	job.Status = "processing"
	job.StartedAt = &now
	s.jobRepo.Update(job)

	var videoPath string

	// Download video (for URL sources)
	if video.SourceType == "url" {
		s.updateJobProgress(job, "downloading", 50)
		result, err := s.downloadSvc.Download(video.SourceURL, videoID, video.Quality)
		if err != nil {
			s.failJob(job, video, err)
			return
		}
		videoPath = result.VideoPath
		video.FilePath = videoPath
		if video.Title == "" || video.Title == "Video from "+video.SourceURL {
			video.Title = result.Title
		}
		s.videoRepo.Update(video)
	} else {
		videoPath = video.FilePath
	}

	if videoPath == "" {
		s.failJob(job, video, fmt.Errorf("no video path available"))
		return
	}

	// Download complete - mark as completed
	video.Status = "completed"
	s.videoRepo.Update(video)

	job.Status = "completed"
	job.Progress = 100
	job.CurrentStep = "completed"
	job.CompletedAt = &now
	s.jobRepo.Update(job)

	log.Printf("Video download completed: %s", videoID)
}

func (s *ProcessService) updateJobProgress(job *model.Job, step string, progress int) {
	job.CurrentStep = step
	job.Progress = progress
	s.jobRepo.Update(job)
}

func (s *ProcessService) failJob(job *model.Job, video *model.Video, err error) {
	job.Status = "failed"
	job.ErrorMessage = err.Error()
	s.jobRepo.Update(job)

	video.Status = "failed"
	video.ErrorMsg = err.Error()
	s.videoRepo.Update(video)

	log.Printf("Video processing failed: %v", err)
}

func (s *ProcessService) GetTaskStatus(videoID string) (string, bool) {
	if task, exists := s.tasks.Load(videoID); exists {
		t := task.(*ProcessTask)
		return t.Status, true
	}
	return "", false
}
