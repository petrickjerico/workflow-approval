package service

import (
	"workflow-approval/model"
)

type Service interface {
	Create(dto *model.DTO) (*model.Model, error)
	GetAll() ([]model.Model, error)
	GetByID(id string) (*model.Model, error)
	Save(r *model.Model) error
	Delete(id string) error
}
