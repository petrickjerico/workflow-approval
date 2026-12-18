package repository

import (
	"workflow-approval/model"

	"uuid"
)

type Repository interface {
	Create(item *model.Model) error
	GetAll() ([]model.Model, error)
	GetWhere(condition map[string]interface{}) ([]model.Model, error)
	GetByID(id uuid.UUID) (*model.Model, error)
	Update(item *model.Model) error
	Delete(id uuid.UUID) error
}
