package service

import (
	"errors"
	"fmt"
	"workflow-approval/model"
	"workflow-approval/repository"

	"gorm.io/gorm"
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
	if r.CurrentStep != 1 {
		return fmt.Errorf("current step must be 1 or null for new request")
	}

	if r.Status != model.RequestStatusPending {
		return fmt.Errorf("request status must be pending for new request")
	}

	if r.Amount <= 0 {
		return fmt.Errorf("request amount must be greater than 0")
	}

	if err := s.repo.Create(r); errors.Is(err, gorm.ErrForeignKeyViolated) {
		return fmt.Errorf("workflow id %s does not exist", r.WorkflowID)
	}

	return nil
}

func (s *RequestService) GetAll() ([]model.Request, error) {
	return s.repo.GetAll()
}

func (s *RequestService) GetByID(id string) (*model.Request, error) {
	return s.repo.GetByID(id)
}

func (s *RequestService) Save(r *model.Request) error {
	return s.repo.Save(r)
}

func (s *RequestService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *RequestService) Approve(id string) (*model.Request, error) {
	request, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status == model.RequestStatusApproved {
		return nil, fmt.Errorf("request is already approved")
	}

	request.Status = model.RequestStatusApproved
	if err := s.repo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (s *RequestService) Reject(id string) (*model.Request, error) {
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
