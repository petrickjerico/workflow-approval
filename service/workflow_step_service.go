package service

import (
	"errors"
	"fmt"
	"workflow-approval/model"
	"workflow-approval/repository"

	"gorm.io/gorm"
)

type WorkflowStepService struct {
	repo *repository.WorkflowStepRepo
}

func NewWorkflowStepService(repo *repository.WorkflowStepRepo) *WorkflowStepService {
	return &WorkflowStepService{
		repo: repo,
	}
}

func (s *WorkflowStepService) Create(w *model.WorkflowStepDTO) (*model.WorkflowStep, error) {
	existing, _ := s.repo.GetWhere(map[string]interface{}{"workflow_id": w.WorkflowID, "level": w.Level})

	if len(existing) > 0 {
		return nil, fmt.Errorf("workflow step for this workflow and level already exists")
	}

	createdModel, err := s.repo.Create(w.ToModel())
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return nil, fmt.Errorf("workflow id %s does not exist", w.WorkflowID)
	} else if err != nil {
		return nil, err
	}

	return createdModel, nil
}

func (s *WorkflowStepService) GetAll() ([]model.WorkflowStep, error) {
	return s.repo.GetAll()
}

func (s *WorkflowStepService) GetAllByWorkflowID(workflowID string) ([]model.WorkflowStep, error) {
	return s.repo.GetWhere(map[string]interface{}{"workflow_id": workflowID})
}

func (s *WorkflowStepService) GetByID(id string) (*model.WorkflowStep, error) {
	return s.repo.GetByID(id)
}

func (s *WorkflowStepService) Save(w *model.WorkflowStep) error {
	return s.repo.Save(w)
}

func (s *WorkflowStepService) Delete(id string) error {
	return s.repo.Delete(id)
}
