package model

type WorkflowStep struct {
	Model
	ID         string                 `json:"id" gorm:"type:varchar(36);primaryKey" example:"123e4567-e89b-12d3-a456-426614174000"`
	WorkflowID string                 `json:"workflow_id" gorm:"type:varchar(36);not null;uniqueIndex:idx_workflow_level" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	Level      uint                   `json:"level" gorm:"not null;uniqueIndex:idx_workflow_level" example:"1"`
	Actor      string                 `json:"actor" example:"Manager"`
	Conditions map[string]interface{} `json:"conditions" gorm:"serializer:json" swaggertype:"string" example:"{\"min_amount\":\"1000000\"}"`
	Workflow   Workflow               `gorm:"foreignKey:WorkflowID" swaggerignore:"true"`
}

type WorkflowStepDTO struct {
	DTO        `swaggerignore:"true"`
	WorkflowID string                 `json:"workflow_id" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	Level      uint                   `json:"level" example:"1"`
	Actor      string                 `json:"actor" example:"Manager"`
	Conditions map[string]interface{} `json:"conditions" swaggertype:"object" example:"{\"min_amount\":\"1000000\"}"`
}

func (w *WorkflowStepDTO) ToModel() *WorkflowStep {
	return &WorkflowStep{
		WorkflowID: w.WorkflowID,
		Level:      w.Level,
		Actor:      w.Actor,
		Conditions: w.Conditions,
	}
}

// Below are the Swagger documentation models for workflow step responses
type WorkflowStepResponse201Doc struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:""`
}

type WorkflowStepResponse400Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"workflow step level cannot be empty"`
}

type WorkflowStepResponse404Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"workflow not found"`
}

type WorkflowStepResponse500Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"internal server error"`
}
