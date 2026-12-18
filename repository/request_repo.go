package repository

import (
	"workflow-approval/model"

	"gorm.io/gorm"
)

type RequestRepo struct {
	db *gorm.DB
}

func NewRequestRepository(db *gorm.DB) *RequestRepo {
	return &RequestRepo{db: db}
}

func (r *RequestRepo) Create(request *model.Request) error {
	result := r.db.Create(request)
	return result.Error
}

func (r *RequestRepo) GetAll() ([]model.Request, error) {
	var requests []model.Request
	result := r.db.Find(&requests)
	return requests, result.Error
}

func (r *RequestRepo) GetByID(id uint) (*model.Request, error) {
	var request model.Request
	result := r.db.First(&request, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &request, nil
}

func (r *RequestRepo) Save(request *model.Request) error {
	result := r.db.Save(request)
	return result.Error
}

func (r *RequestRepo) Delete(id uint) error {
	result := r.db.Delete(&model.Request{}, id)
	return result.Error
}
