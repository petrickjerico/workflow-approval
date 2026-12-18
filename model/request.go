package model

import (
	"time"

	"uuid"
)

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "PENDING"
	RequestStatusApproved RequestStatus = "APPROVED"
	RequestStatusRejected RequestStatus = "REJECTED"
)

type Request struct {
	Model
	ID          uuid.UUID `gorm:"primaryKey"`
	WorkflowID  uuid.UUID `gorm:"not null"`
	CurrentStep uint
	Status      RequestStatus `gorm:"type:enum('PENDING','APPROVED','REJECTED')"`
	Amount      uint
	CreatedAt   time.Time
}
