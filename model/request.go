package model

import "time"

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "PENDING"
	RequestStatusApproved RequestStatus = "APPROVED"
	RequestStatusRejected RequestStatus = "REJECTED"
)

type Request struct {
	Model
	ID          uint `gorm:"primaryKey"`
	WorkflowID  uint
	CurrentStep uint
	Status      RequestStatus `gorm:"type:enum('PENDING','APPROVED','REJECTED')"`
	Amount      uint
	CreatedAt   time.Time
}
