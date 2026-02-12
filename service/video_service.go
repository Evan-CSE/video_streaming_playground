package service

import (
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"time"

	"video_streaming/config"
	"video_streaming/infrastructure"
	"video_streaming/model"

	"video_streaming/repository"

	"github.com/minio/minio-go/v7"
)

type VideoService interface {
	SaveVideo(file *multipart.FileHeader) (string, error)
	GetVideo(id uint) (*model.Video, error)
	StreamFile(bucketName, objectName string) (*minio.Object, string, error)
}

type VideoServiceImpl struct {
	minioClient *minio.Client
	rabbitMQ    *infrastructure.RabbitMQClient
	cfg         config.Config
	repo        repository.VideoRepository
}

func NewVideoService(minioClient *minio.Client, rabbitMQ *infrastructure.RabbitMQClient, cfg config.Config, repo repository.VideoRepository) VideoService {
	return &VideoServiceImpl{
		minioClient: minioClient,
		rabbitMQ:    rabbitMQ,
		cfg:         cfg,
		repo:        repo,
	}
}

// We need to inject the repository later, for now let's focus on Upload
func (s *VideoServiceImpl) SaveVideo(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Generate unique filename
	objectName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
	contentType := file.Header.Get("Content-Type")

	// Upload to MinIO
	info, err := s.minioClient.PutObject(context.Background(), s.cfg.Minio.Bucket, objectName, src, file.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to minio: %w", err)
	}

	// Publish Event
	event := map[string]interface{}{
		"object_name": objectName,
		"filename":    file.Filename,
		"size":        info.Size,
		"bucket":      s.cfg.Minio.Bucket,
	}
	body, _ := json.Marshal(event)

	if err := s.rabbitMQ.Publish(context.Background(), "video.uploaded", body); err != nil {
		return "", fmt.Errorf("failed to publish event: %w", err)
	}

	return objectName, nil
}

func (s *VideoServiceImpl) GetVideo(id uint) (*model.Video, error) {
	return s.repo.FindByID(id)
}

func (s *VideoServiceImpl) StreamFile(bucketName, objectName string) (*minio.Object, string, error) {
	ctx := context.Background()
	object, err := s.minioClient.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", fmt.Errorf("failed to get object: %w", err)
	}

	fmt.Printf("\n\n Streaming file: %s\n\n", objectName)
	info, err := object.Stat()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get object stat: %w", err)
	}

	return object, info.ContentType, nil
}
