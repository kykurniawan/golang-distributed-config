package database

import (
	"distributed/controller/internal/model"
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConfig struct {
	Path string
}

func Connect(cfg DBConfig) (*gorm.DB, error) {
	if cfg.Path == "" {
		return nil, fmt.Errorf("database path is required")
	}

	db, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&model.Agent{},
		&model.Configuration{},
	); err != nil {
		return nil, err
	}

	log.Println("SQLite connected:", cfg.Path)
	return db, nil
}
