package repository

import (
	"vedio-summan/internal/model"
	"vedio-summan/pkg/database"

	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository() *VideoRepository {
	return &VideoRepository{db: database.GetDB()}
}

func (r *VideoRepository) Create(video *model.Video) error {
	return r.db.Create(video).Error
}

func (r *VideoRepository) GetByID(id string) (*model.Video, error) {
	var video model.Video
	err := r.db.First(&video, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) GetAll(skip, limit int) ([]model.Video, int64, error) {
	var videos []model.Video
	var total int64

	r.db.Model(&model.Video{}).Count(&total)
	err := r.db.Order("created_at DESC").Offset(skip).Limit(limit).Find(&videos).Error
	return videos, total, err
}

func (r *VideoRepository) Update(video *model.Video) error {
	return r.db.Save(video).Error
}

func (r *VideoRepository) Delete(id string) error {
	return r.db.Delete(&model.Video{}, "id = ?", id).Error
}

type JobRepository struct {
	db *gorm.DB
}

func NewJobRepository() *JobRepository {
	return &JobRepository{db: database.GetDB()}
}

func (r *JobRepository) Create(job *model.Job) error {
	return r.db.Create(job).Error
}

func (r *JobRepository) GetByID(id string) (*model.Job, error) {
	var job model.Job
	err := r.db.First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *JobRepository) GetByVideoID(videoID string) (*model.Job, error) {
	var job model.Job
	err := r.db.First(&job, "video_id = ?", videoID).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *JobRepository) Update(job *model.Job) error {
	return r.db.Save(job).Error
}

type SummaryRepository struct {
	db *gorm.DB
}

func NewSummaryRepository() *SummaryRepository {
	return &SummaryRepository{db: database.GetDB()}
}

func (r *SummaryRepository) Create(summary *model.Summary) error {
	return r.db.Create(summary).Error
}

func (r *SummaryRepository) GetByVideoID(videoID string) (*model.Summary, error) {
	var summary model.Summary
	err := r.db.First(&summary, "video_id = ?", videoID).Error
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func (r *SummaryRepository) DeleteByVideoID(videoID string) error {
	return r.db.Delete(&model.Summary{}, "video_id = ?", videoID).Error
}

type ChapterRepository struct {
	db *gorm.DB
}

func NewChapterRepository() *ChapterRepository {
	return &ChapterRepository{db: database.GetDB()}
}

func (r *ChapterRepository) Create(chapter *model.Chapter) error {
	return r.db.Create(chapter).Error
}

func (r *ChapterRepository) CreateBatch(chapters []model.Chapter) error {
	return r.db.Create(&chapters).Error
}

func (r *ChapterRepository) GetByVideoID(videoID string) ([]model.Chapter, error) {
	var chapters []model.Chapter
	err := r.db.Where("video_id = ?", videoID).Order("start_time ASC").Find(&chapters).Error
	return chapters, err
}

func (r *ChapterRepository) DeleteByVideoID(videoID string) error {
	return r.db.Delete(&model.Chapter{}, "video_id = ?", videoID).Error
}
