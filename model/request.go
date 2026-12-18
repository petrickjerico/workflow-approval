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
	ID          string `gorm:"primaryKey"`
	WorkflowID  string `gorm:"not null"`
	CurrentStep uint
	Status      RequestStatus `gorm:"type:enum('PENDING','APPROVED','REJECTED')"`
	Amount      uint
	CreatedAt   time.Time
}
