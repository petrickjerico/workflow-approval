package service

import (
	"workflow-approval/model"
	"workflow-approval/repository"

	"uuid"
)

type RequestService struct {
	repo *repository.RequestRepo
}

func NewRequestService(repo *repository.RequestRepo) *RequestService {
	return &RequestService{
		repo: repo,
	}
}

func (s *RequestService) Create(r *model.Request) error {

	return s.repo.Create(r)
}

func (s *RequestService) GetAll() ([]model.Request, error) {
	return s.repo.GetAll()
}

func (s *RequestService) GetByID(id uuid.UUID) (*model.Request, error) {
	return s.repo.GetByID(id)
}

func (s *RequestService) Save(r *model.Request) error {
	return s.repo.Save(r)
}

func (s *RequestService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *RequestService) Approve(id uuid.UUID) (*model.Request, error) {
	request, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	request.Status = model.RequestStatusApproved
	if err := s.repo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (s *RequestService) Reject(id uuid.UUID) (*model.Request, error) {
	request, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	request.Status = model.RequestStatusRejected
	if err := s.repo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}
