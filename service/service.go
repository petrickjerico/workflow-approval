package service

import "workflow-approval/model"

type Service interface {
	Create(item *model.Model) error
	GetAll() ([]model.Model, error)
	GetByID(id uint) (*model.Model, error)
	Save(r *model.Model) error
	Delete(id uint) error
}
