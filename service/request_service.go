package service

import (
	"fmt"
	"math/big"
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

	amount := new(big.Float).SetUint64(uint64(r.Amount))
	currentStep := r.CurrentStep
	status := model.RequestStatusPending

	for step := 0; step+1 < len(workflowSteps); step++ {
		minimum, ok := workflowSteps[step].Conditions["min_amount"].(float64)
		if !ok {
			return nil, fmt.Errorf("workflow step %d must have a numeric min_amount", workflowSteps[step].Level)
		}
		if amount.Cmp(new(big.Float).SetFloat64(minimum)) < 0 {
			break
		}
		currentStep = workflowSteps[step+1].Level
	}

	if len(workflowSteps) > 0 && currentStep == workflowSteps[len(workflowSteps)-1].Level {
		lastStep := workflowSteps[len(workflowSteps)-1]
		minimumValue, exists := lastStep.Conditions["min_amount"]
		if !exists {
			status = model.RequestStatusApproved
		} else {
			lastMinimum, ok := minimumValue.(float64)
			if !ok {
				return nil, fmt.Errorf("workflow step %d must have a numeric min_amount", lastStep.Level)
			}
			if amount.Cmp(new(big.Float).SetFloat64(lastMinimum)) >= 0 {
				status = model.RequestStatusApproved
			}
		}
	}

	r.CurrentStep = currentStep
	request := r.ToModel()
	request.Status = status
	return s.requestRepo.Create(request)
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
