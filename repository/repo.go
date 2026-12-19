package repository

import (
	"workflow-approval/model"
)

type Repository interface {
	Create(item *model.Model) (*model.Model, error)
	GetAll() ([]model.Model, error)
	GetWhere(condition map[string]interface{}) ([]model.Model, error)
	GetByID(id string) (*model.Model, error)
	Update(item *model.Model) error
	Delete(id string) error
}
