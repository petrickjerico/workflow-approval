package model

import "uuid"

type WorkflowStep struct {
	Model
	ID         uuid.UUID `gorm:"primaryKey"`
	WorkflowID uuid.UUID `gorm:"not null uniqueIndex:idx_workflow_level"`
	Level      int       `gorm:"not null uniqueIndex:idx_workflow_level"`
	Actor      string
	Conditions map[string]interface{} `gorm:"serializer:json"`
}
