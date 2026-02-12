package repository

import (
	"video_streaming/entity"

	"gorm.io/gorm"
)

type VideoRepository interface {
	Create(video *entity.Video) error
	FindByID(id uint) (*entity.Video, error)
	UpdateStatus(id uint, status entity.VideoStatus) error
	Update(video *entity.Video) error
	FindByObjectName(objectName string) (*entity.Video, error)
}

type videoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) VideoRepository {
	return &videoRepository{db: db}
}

func (r *videoRepository) Create(video *entity.Video) error {
	return r.db.Create(video).Error
}

func (r *videoRepository) FindByID(id uint) (*entity.Video, error) {
	var video entity.Video
	if err := r.db.First(&video, id).Error; err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *videoRepository) UpdateStatus(id uint, status entity.VideoStatus) error {
	return r.db.Model(&entity.Video{}).Where("id = ?", id).Update("status", status).Error
}

func (r *videoRepository) Update(video *entity.Video) error {
	return r.db.Save(video).Error
}

func (r *videoRepository) FindByObjectName(objectName string) (*entity.Video, error) {
	var video entity.Video
	if err := r.db.Where("file_name = ?", objectName).First(&video).Error; err != nil {
		return nil, err
	}
	return &video, nil
}
