package model

import "time"

type Workflow struct {
	Model
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	CreatedAt time.Time
}
