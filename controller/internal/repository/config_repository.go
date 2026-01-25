package repository

import (
	"distributed/controller/internal/model"

	"gorm.io/gorm"
)

type ConfigRepository struct {
	db *gorm.DB
}

func NewConfigRepository(db *gorm.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) GetLatest() (*model.Configuration, error) {
	var cfg model.Configuration
	err := r.db.
		Order("version desc").
		First(&cfg).
		Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &cfg, err
}

func (r *ConfigRepository) Create(cfg *model.Configuration) error {
	return r.db.Create(cfg).Error
}
