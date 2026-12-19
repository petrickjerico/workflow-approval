package model

import (
	"time"
)

type Workflow struct {
	Model
	ID            string         `json:"id" gorm:"type:varchar(36);primaryKey"`
	Name          string         `json:"name" gorm:"not null"`
	CreatedAt     time.Time      `json:"created_at"`
	WorkflowSteps []WorkflowStep `gorm:"foreignKey:WorkflowID"`
	Requests      []Request      `gorm:"foreignKey:WorkflowID"`
}

type WorkflowDTO struct {
	DTO
	Name string `json:"name"`
}

func (w *WorkflowDTO) ToModel() *Workflow {
	return &Workflow{
		Name: w.Name,
	}
}
