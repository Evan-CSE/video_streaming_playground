package entity

import (
	"time"

	"gorm.io/gorm"
)

type VideoStatus string

const (
	StatusPending    VideoStatus = "pending"
	StatusProcessing VideoStatus = "processing"
	StatusDone       VideoStatus = "done"
	StatusFailed     VideoStatus = "failed"
)

type Video struct {
	ID          uint        `gorm:"primaryKey"`
	Title       string      `gorm:"size:255"`
	FileName    string      `gorm:"size:255"`
	Status      VideoStatus `gorm:"type:varchar(20);default:'pending'"`
	MinioURL    string      `gorm:"size:512"`
	PlaylistURL string      `gorm:"size:512"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}
