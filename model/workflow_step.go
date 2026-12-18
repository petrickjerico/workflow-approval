package model

type WorkflowStep struct {
	Model
	ID         uint `gorm:"primaryKey"`
	WorkflowID uint `gorm:"not null uniqueIndex:idx_workflow_level"`
	Level      int  `gorm:"not null uniqueIndex:idx_workflow_level"`
	Actor      string
	Conditions map[string]interface{} `gorm:"serializer:json"`
}
