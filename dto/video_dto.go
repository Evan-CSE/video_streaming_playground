package dto

import "time"

type VideoResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	FileName    string    `json:"file_name"`
	MinioURL    string    `json:"minio_url"`
	Status      string    `json:"status"`
	PlaylistURL string    `json:"playlist_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UploadVideoResponse struct {
	Message  string `json:"message"`
	FileName string `json:"file_name"`
}
