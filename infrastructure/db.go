package infrastructure

import (
	"fmt"

	"video_streaming/config"
	"video_streaming/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewDatabase(cfg config.MysqlConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DbName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto migration
	if err := db.AutoMigrate(&entity.Video{}); err != nil {
		return nil, err
	}

	return db, nil
}
