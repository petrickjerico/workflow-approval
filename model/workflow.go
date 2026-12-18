package model

import "time"

type Workflow struct {
	Model
	ID        string `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	CreatedAt time.Time
}
