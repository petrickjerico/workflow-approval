package model

import (
	"time"
)

type Workflow struct {
	Model         `swaggerignore:"true"`
	ID            string         `json:"id" gorm:"type:varchar(36);primaryKey" example:"123e4567-e89b-12d3-a456-426614174000"`
	Name          string         `json:"name" gorm:"not null" example:"Purchase Approval"`
	CreatedAt     time.Time      `json:"created_at" example:"2025-01-01T10:00:00Z"`
	WorkflowSteps []WorkflowStep `gorm:"foreignKey:WorkflowID" swaggerignore:"true"`
	Requests      []Request      `gorm:"foreignKey:WorkflowID" swaggerignore:"true"`
}

type WorkflowDTO struct {
	DTO  `swaggerignore:"true"`
	Name string `json:"name" example:"Purchase Approval"`
}

func (w *WorkflowDTO) ToModel() *Workflow {
	return &Workflow{
		Name: w.Name,
	}
}

// Below are the Swagger documentation models for workflow responses

type WorkflowResponse201Doc struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:""`
}

type WorkflowResponse400Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"workflow name cannot be empty"`
}

type WorkflowResponse404Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"no workflow found"`
}

type WorkflowResponse500Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"internal server error"`
}
