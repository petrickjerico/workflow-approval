package repository

import "workflow-approval/model"

type Repository interface {
	Create(item *model.Model) error
	FindAll() ([]model.Model, error)
	FindByID(id uint) (*model.Model, error)
	Update(item *model.Model) error
	Delete(id uint) error
}
