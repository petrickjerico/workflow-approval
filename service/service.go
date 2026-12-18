package service

import (
	"workflow-approval/model"

	"uuid"
)

type Service interface {
	Create(item *model.Model) error
	GetAll() ([]model.Model, error)
	GetByID(id uuid.UUID) (*model.Model, error)
	Save(r *model.Model) error
	Delete(id uuid.UUID) error
}
