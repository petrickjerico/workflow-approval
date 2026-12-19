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
	ID          string        `json:"id" gorm:"type:varchar(36);primaryKey" example:"123e4567-e89b-12d3-a456-426614174000"`
	WorkflowID  string        `json:"workflow_id" gorm:"type:varchar(36);not null" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	CurrentStep uint          `json:"current_step" example:"1"`
	Status      RequestStatus `json:"status" gorm:"type:enum('PENDING','APPROVED','REJECTED')" example:"PENDING"`
	Amount      uint          `json:"amount" example:"1000000"`
	CreatedAt   time.Time     `json:"created_at" example:"2025-01-01T10:00:00Z"`
	Workflow    Workflow      `gorm:"foreignKey:WorkflowID" swaggerignore:"true"`
}

type RequestDTO struct {
	DTO         `swaggerignore:"true"`
	WorkflowID  string `json:"workflow_id" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	CurrentStep uint   `json:"current_step" example:"1"`
	Amount      uint   `json:"amount" example:"1000000"`
}

func (r *RequestDTO) ToModel() *Request {
	return &Request{
		WorkflowID:  r.WorkflowID,
		CurrentStep: r.CurrentStep,
		Amount:      r.Amount,
	}
}

// Below are the documents related to approved requests and request creation success responses.
type ApprovedRequestDoc struct {
	Model
	ID          string        `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	WorkflowID  string        `json:"workflow_id" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	CurrentStep uint          `json:"current_step" example:"2"`
	Status      RequestStatus `json:"status" example:"APPROVED"`
	Amount      uint          `json:"amount" example:"1000000"`
	CreatedAt   time.Time     `json:"created_at" example:"2025-01-01T10:00:00Z"`
}

type RejectedRequestDoc struct {
	Model
	ID          string        `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	WorkflowID  string        `json:"workflow_id" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	CurrentStep uint          `json:"current_step" example:"2"`
	Status      RequestStatus `json:"status" example:"REJECTED"`
	Amount      uint          `json:"amount" example:"1000000"`
	CreatedAt   time.Time     `json:"created_at" example:"2025-01-01T10:00:00Z"`
}

type PendingRequestDoc struct {
	Model
	ID          string        `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	WorkflowID  string        `json:"workflow_id" example:"9876a5432-b1c4-5678-90ab-cdef12345678"`
	CurrentStep uint          `json:"current_step" example:"1"`
	Status      RequestStatus `json:"status" example:"PENDING"`
	Amount      uint          `json:"amount" example:"1000000"`
	CreatedAt   time.Time     `json:"created_at" example:"2025-01-01T10:00:00Z"`
}

type RequestResponse201Doc struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:""`
}

type RequestResponse400Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"invalid uuid for id parameter"`
}

type RequestResponse404Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"request not found"`
}

type RequestResponse500Doc struct {
	Success bool        `json:"success" example:"false"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Error   *string     `json:"error" example:"internal server error"`
}
