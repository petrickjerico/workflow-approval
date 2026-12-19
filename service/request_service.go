package service

import (
	"fmt"
	"sync"
	"workflow-approval/model"
	"workflow-approval/repository"
)

type RequestService struct {
	repo  *repository.RequestRepo
	mutex sync.Mutex
}

func NewRequestService(repo *repository.RequestRepo) *RequestService {
	return &RequestService{
		repo: repo,
	}
}

func (s *RequestService) Create(r *model.RequestDTO) (*model.Request, error) {
	if r.CurrentStep != 1 {
		return nil, fmt.Errorf("current step must be 1 or null for new request")
	}

	if r.Amount <= 0 {
		return nil, fmt.Errorf("request amount must be greater than 0")
	}

	return s.repo.Create(r.ToModel())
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
	s.mutex.Lock()
	defer s.mutex.Unlock()

	request, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusApproved
	if err := s.repo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (s *RequestService) Reject(id string) (*model.Request, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	request, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusRejected
	if err := s.repo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}
