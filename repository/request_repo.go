package repository

import (
	"workflow-approval/model"

	"uuid"

	"gorm.io/gorm"
)

type RequestRepo struct {
	db *gorm.DB
}

func NewRequestRepository(db *gorm.DB) *RequestRepo {
	return &RequestRepo{db: db}
}

func (r *RequestRepo) Create(request *model.Request) (*model.Request, error) {
	request.ID = uuid.New().String()
	if request.CurrentStep == 0 {
		request.CurrentStep = 1
	}
	if request.Status == "" {
		request.Status = model.RequestStatusPending
	}
	result := r.db.Create(request)
	return request, result.Error
}

func (r *RequestRepo) GetAll() ([]model.Request, error) {
	var requests []model.Request
	result := r.db.Find(&requests)
	return requests, result.Error
}

func (r *RequestRepo) GetWhere(condition map[string]interface{}) ([]model.Request, error) {
	var requests []model.Request
	result := r.db.Where(condition).Find(&requests)
	return requests, result.Error
}

func (r *RequestRepo) GetByID(id string) (*model.Request, error) {
	var request model.Request
	result := r.db.First(&request, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &request, nil
}

func (r *RequestRepo) Save(request *model.Request) error {
	result := r.db.Save(request)
	return result.Error
}

func (r *RequestRepo) Delete(id string) error {
	result := r.db.Delete(&model.Request{}, "id = ?", id)
	return result.Error
}
