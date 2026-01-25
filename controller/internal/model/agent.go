package model

import "time"

type Agent struct {
	ID        string    `gorm:"primaryKey"`
	CreatedAt time.Time
}
