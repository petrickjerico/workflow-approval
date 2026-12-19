package model

import (
	"time"
)

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "PENDING"
	RequestStatusApproved RequestStatus = "APPROVED"
	RequestStatusRejected RequestStatus = "REJECTED"
)

type Request struct {
	Model
	ID          string        `json:"id" gorm:"type:varchar(36);primaryKey"`
	WorkflowID  string        `json:"workflow_id" gorm:"type:varchar(36);not null"`
	CurrentStep uint          `json:"current_step"`
	Status      RequestStatus `json:"status" gorm:"type:enum('PENDING','APPROVED','REJECTED')"`
	Amount      uint          `json:"amount"`
	CreatedAt   time.Time     `json:"created_at"`
	Workflow    Workflow      `gorm:"foreignKey:WorkflowID"`
}

type RequestDTO struct {
	DTO
	WorkflowID  string `json:"workflow_id"`
	CurrentStep uint   `json:"current_step"`
	Amount      uint   `json:"amount"`
}

func (r *RequestDTO) ToModel() *Request {
	return &Request{
		WorkflowID:  r.WorkflowID,
		CurrentStep: r.CurrentStep,
		Amount:      r.Amount,
	}
}
