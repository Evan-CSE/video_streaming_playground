package infrastructure

import (
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

type Infrastructure struct {
	DB          *gorm.DB
	MinioClient *minio.Client
	RabbitMQ    *RabbitMQClient
}
