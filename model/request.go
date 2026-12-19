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
