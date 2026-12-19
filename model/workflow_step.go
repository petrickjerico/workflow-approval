package model

type WorkflowStep struct {
	Model
	ID         string                 `json:"id" gorm:"type:varchar(36);primaryKey"`
	WorkflowID string                 `json:"workflow_id" gorm:"type:varchar(36);not null;uniqueIndex:idx_workflow_level"`
	Level      int                    `json:"level" gorm:"not null;uniqueIndex:idx_workflow_level"`
	Actor      string                 `json:"actor"`
	Conditions map[string]interface{} `json:"conditions" gorm:"serializer:json"`
	Workflow   Workflow               `gorm:"foreignKey:WorkflowID"`
}

type WorkflowStepDTO struct {
	DTO
	WorkflowID string                 `json:"workflow_id"`
	Level      int                    `json:"level"`
	Actor      string                 `json:"actor"`
	Conditions map[string]interface{} `json:"conditions"`
}

func (w *WorkflowStepDTO) ToModel() *WorkflowStep {
	return &WorkflowStep{
		WorkflowID: w.WorkflowID,
		Level:      w.Level,
		Actor:      w.Actor,
		Conditions: w.Conditions,
	}
}
