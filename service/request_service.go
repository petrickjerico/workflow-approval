package service

import (
	"fmt"
	"sort"
	"sync"
	"workflow-approval/model"
	"workflow-approval/repository"
)

type RequestService struct {
	requestRepo      *repository.RequestRepo
	workflowStepRepo *repository.WorkflowStepRepo

	mutex sync.Mutex
}

func NewRequestService(requestRepo *repository.RequestRepo, workflowStepRepo *repository.WorkflowStepRepo) *RequestService {
	return &RequestService{
		requestRepo:      requestRepo,
		workflowStepRepo: workflowStepRepo,
	}
}

func (s *RequestService) Create(r *model.RequestDTO) (*model.Request, error) {
	if r.CurrentStep != 1 {
		return nil, fmt.Errorf("current step must be 1 or null for new request")
	}

	if r.Amount <= 0 {
		return nil, fmt.Errorf("request amount must be greater than 0")
	}

	workflowSteps, err := s.workflowStepRepo.GetWhere(map[string]interface{}{"workflow_id": r.WorkflowID})

	if err != nil {
		return nil, fmt.Errorf("failed to get workflow steps: %w", err)
	}

	sort.Slice(workflowSteps, func(i, j int) bool {
		return workflowSteps[i].Level < workflowSteps[j].Level
	})

	step := 1
	for step+1 < len(workflowSteps) && r.Amount > workflowSteps[step].Conditions["minAmount"].(uint) {
		step++
		r.CurrentStep = workflowSteps[step].Level
	}

	return s.requestRepo.Create(r.ToModel())
}

func (s *RequestService) GetAll() ([]model.Request, error) {
	return s.requestRepo.GetAll()
}

func (s *RequestService) GetByID(id string) (*model.Request, error) {
	return s.requestRepo.GetByID(id)
}

func (s *RequestService) Save(r *model.Request) error {
	return s.requestRepo.Save(r)
}

func (s *RequestService) Delete(id string) error {
	return s.requestRepo.Delete(id)
}

func (s *RequestService) Approve(id string) (*model.Request, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	request, err := s.requestRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusApproved
	if err := s.requestRepo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (s *RequestService) Reject(id string) (*model.Request, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	request, err := s.requestRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusRejected
	if err := s.requestRepo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}
