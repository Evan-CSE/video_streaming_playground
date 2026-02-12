package repository

import (
	"video_streaming/model"

	"gorm.io/gorm"
)

type VideoRepository interface {
	Create(video *model.Video) error
	FindByID(id uint) (*model.Video, error)
	UpdateStatus(id uint, status model.VideoStatus) error
	Update(video *model.Video) error
	FindByObjectName(objectName string) (*model.Video, error)
}

type videoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) VideoRepository {
	return &videoRepository{db: db}
}

func (r *videoRepository) Create(video *model.Video) error {
	return r.db.Create(video).Error
}

func (r *videoRepository) FindByID(id uint) (*model.Video, error) {
	var video model.Video
	if err := r.db.First(&video, id).Error; err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *videoRepository) UpdateStatus(id uint, status model.VideoStatus) error {
	return r.db.Model(&model.Video{}).Where("id = ?", id).Update("status", status).Error
}

func (r *videoRepository) Update(video *model.Video) error {
	return r.db.Save(video).Error
}

func (r *videoRepository) FindByObjectName(objectName string) (*model.Video, error) {
	var video model.Video
	if err := r.db.Where("file_name = ?", objectName).First(&video).Error; err != nil {
		return nil, err
	}
	return &video, nil
}
