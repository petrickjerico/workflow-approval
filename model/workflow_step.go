package model

type WorkflowStep struct {
	Model
	ID         string `gorm:"primaryKey"`
	WorkflowID string `gorm:"not null uniqueIndex:idx_workflow_level"`
	Level      int    `gorm:"not null uniqueIndex:idx_workflow_level"`
	Actor      string
	Conditions map[string]interface{} `gorm:"serializer:json"`
}
