package model

import (
	"time"

	"uuid"
)

type Workflow struct {
	Model
	ID        uuid.UUID `gorm:"type:varchar(36);primaryKey"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time
}
