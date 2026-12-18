package model

import (
	"uuid"
)

type WorkflowStep struct {
	Model
	ID         uuid.UUID `gorm:"type:varchar(36);primaryKey"`
	WorkflowID uuid.UUID `gorm:"type:varchar(36);not null;uniqueIndex:idx_workflow_level"`
	Level      int       `gorm:"not null;uniqueIndex:idx_workflow_level"`
	Actor      string
	Conditions map[string]interface{} `gorm:"serializer:json"`
}
