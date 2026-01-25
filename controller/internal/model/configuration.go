package model

import "time"

type Configuration struct {
	ID        uint      `gorm:"primaryKey"`
	Version   int64     `gorm:"not null"`
	URL       string    `gorm:"not null"`
	CreatedAt time.Time
}
