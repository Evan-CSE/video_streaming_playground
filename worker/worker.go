package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"video_streaming/config"
	"video_streaming/entity"
	"video_streaming/infrastructure"
	"video_streaming/repository"

	"github.com/minio/minio-go/v7"
)

type Worker struct {
	minioClient *minio.Client
	rabbitMQ    *infrastructure.RabbitMQClient
	videoRepo   repository.VideoRepository
	cfg         config.Config
}

func NewWorker(minioClient *minio.Client, rabbitMQ *infrastructure.RabbitMQClient, videoRepo repository.VideoRepository, cfg config.Config) *Worker {
	return &Worker{
		minioClient: minioClient,
		rabbitMQ:    rabbitMQ,
		videoRepo:   videoRepo,
		cfg:         cfg,
	}
}

func (w *Worker) Start(ctx context.Context) {
	// Queue 1: "video.registration" (bind to video.uploaded key) -> Registers DB
	go w.ListenForRegistration(ctx)
	// Queue 2: "video.chunking" (bind to video.uploaded key) -> Chunks Video
	go w.ListenForChunking(ctx)
	// Queue 3: "video.finalize" (bind to video.processed key) -> Updates DB to done
	go w.ListenForProcessingDone(ctx)
}

type UploadEvent struct {
	ObjectName string `json:"object_name"`
	Filename   string `json:"filename"`
	Bucket     string `json:"bucket"`
}

type ProcessingDoneEvent struct {
	ObjectName  string `json:"object_name"`
	PlaylistURL string `json:"playlist_url"`
}

func (w *Worker) ListenForRegistration(ctx context.Context) {
	msgs, err := w.rabbitMQ.Consume("video_registration_queue", "video.uploaded")
	if err != nil {
		slog.Error("Failed to register registration consumer", "error", err)
		os.Exit(1)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping registration listener")
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var event UploadEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				slog.Error("Error decoding event", "error", err)
				continue
			}

			slog.Info("Registering video", "video", event.ObjectName)
			video := &entity.Video{
				Title:    event.Filename, // Naive title
				FileName: event.ObjectName,
				Status:   entity.StatusProcessing,
				MinioURL: fmt.Sprintf("%s/%s", event.Bucket, event.ObjectName),
			}

			if err := w.videoRepo.Create(video); err != nil {
				slog.Error("Failed to create video record", "error", err)
			}
			d.Ack(false)
		}
	}
}

func (w *Worker) ListenForChunking(ctx context.Context) {
	msgs, err := w.rabbitMQ.Consume("video_chunking_queue", "video.uploaded")
	if err != nil {
		slog.Error("Failed to register chunking consumer", "error", err)
		os.Exit(1)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping chunking listener")
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var event UploadEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				slog.Error("Error decoding event", "error", err)
				continue
			}

			slog.Info("Starting chunking", "video", event.ObjectName)
			// Process
			playlistURL, err := w.processVideo(event.ObjectName)
			if err != nil {
				slog.Error("Error processing video", "error", err)
				// Should publish failure event or retry
				d.Nack(false, false) // Drop for now to avoid loop
				continue
			}

			// Publish Processing Done
			doneEvent := ProcessingDoneEvent{
				ObjectName:  event.ObjectName,
				PlaylistURL: playlistURL,
			}
			body, _ := json.Marshal(doneEvent)
			w.rabbitMQ.Publish(context.Background(), "video.processed", body)

			d.Ack(false)
		}
	}
}

func (w *Worker) ListenForProcessingDone(ctx context.Context) {
	msgs, err := w.rabbitMQ.Consume("video_finalize_queue", "video.processed")
	if err != nil {
		slog.Error("Failed to register finalize consumer", "error", err)
		os.Exit(1)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping processing done listener")
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var event ProcessingDoneEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				slog.Error("Error decoding event", "error", err)
				continue
			}

			// Update DB
			// Verify if video exists (might race with registration?)
			// Simple retry logic or assumption that registration is fast
			video, err := w.videoRepo.FindByObjectName(event.ObjectName)
			if err != nil {
				slog.Warn("Video not found for update", "video", event.ObjectName)
				// Potentially retry or wait
				d.Nack(false, true)
				continue
			}

			video.Status = entity.StatusDone
			video.PlaylistURL = event.PlaylistURL
			w.videoRepo.Update(video)
			slog.Info("Video processing complete", "video", event.ObjectName)
			d.Ack(false)
		}
	}
}

func (w *Worker) processVideo(objectName string) (string, error) {
	ctx := context.Background()

	// Download
	localInput := filepath.Join("/tmp", objectName)
	err := w.minioClient.FGetObject(ctx, w.cfg.Minio.Bucket, objectName, localInput, minio.GetObjectOptions{})
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer os.Remove(localInput)

	// Output dir
	outputDir := filepath.Join("/tmp", "hls_"+objectName)
	os.MkdirAll(outputDir, 0755)
	defer os.RemoveAll(outputDir)

	// FFmpeg chunking (HLS)
	// ffmpeg -i input.mp4 -profile:v baseline -level 3.0 -s 640x360 -start_number 0 -hls_time 3 -hls_list_size 0 -f hls index.m3u8
	cmd := exec.Command("ffmpeg", "-i", localInput, "-profile:v", "baseline", "-level", "3.0", "-start_number", "0", "-hls_time", "3", "-hls_list_size", "0", "-f", "hls", filepath.Join(outputDir, "index.m3u8"))

	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ffmpeg failed: %s : %w", string(output), err)
	}

	// Upload chunks
	files, _ := os.ReadDir(outputDir)
	playlistPath := ""

	// Create a sub-folder in minio for this video
	minioPrefix := strings.TrimSuffix(objectName, filepath.Ext(objectName))

	for _, f := range files {
		fileName := f.Name()
		filePath := filepath.Join(outputDir, fileName)

		contentType := "video/MP2T"
		if strings.HasSuffix(fileName, ".m3u8") {
			contentType = "application/x-mpegURL"
		}

		info, err := os.Stat(filePath)
		if err != nil {
			continue
		}

		fileCtx, _ := os.Open(filePath)

		uploadPath := fmt.Sprintf("hls/%s/%s", minioPrefix, fileName)

		_, err = w.minioClient.PutObject(ctx, w.cfg.Minio.Bucket, uploadPath, fileCtx, info.Size(), minio.PutObjectOptions{
			ContentType: contentType,
		})
		fileCtx.Close()

		if err != nil {
			return "", fmt.Errorf("failed to upload chunk %s: %w", fileName, err)
		}

		if strings.HasSuffix(fileName, ".m3u8") {
			playlistPath = uploadPath
		}
	}

	return playlistPath, nil
}
