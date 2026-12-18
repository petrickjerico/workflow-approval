package service

import (
	"fmt"
	"workflow-approval/model"
	"workflow-approval/repository"

	"uuid"
)

type WorkflowStepService struct {
	repo *repository.WorkflowStepRepo
}

func NewWorkflowStepService(repo *repository.WorkflowStepRepo) *WorkflowStepService {
	return &WorkflowStepService{
		repo: repo,
	}
}

func (s *WorkflowStepService) Create(w *model.WorkflowStep) error {

	existing, _ := s.repo.GetWhere(map[string]interface{}{"workflow_id": w.WorkflowID, "level": w.Level})

	if len(existing) > 0 {
		return fmt.Errorf("workflow step for this workflow and level already exists")
	}
	return s.repo.Create(w)
}

func (s *WorkflowStepService) GetAll() ([]model.WorkflowStep, error) {
	return s.repo.GetAll()
}

func (s *WorkflowStepService) GetAllByWorkflowID(workflowID uuid.UUID) ([]model.WorkflowStep, error) {
	return s.repo.GetWhere(map[string]interface{}{"workflow_id": workflowID})
}

func (s *WorkflowStepService) GetByID(id uuid.UUID) (*model.WorkflowStep, error) {
	return s.repo.GetByID(id)
}

func (s *WorkflowStepService) Save(w *model.WorkflowStep) error {
	return s.repo.Save(w)
}

func (s *WorkflowStepService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
