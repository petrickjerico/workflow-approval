package model

import (
	"time"

	"uuid"
)

type Workflow struct {
	Model
	ID        uuid.UUID `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time
}
