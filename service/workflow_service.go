package service

import (
	"fmt"
	"workflow-approval/model"
	"workflow-approval/repository"
)

type WorkflowService struct {
	repo *repository.WorkflowRepo
}

func NewWorkflowService(repo *repository.WorkflowRepo) *WorkflowService {
	return &WorkflowService{
		repo: repo,
	}
}

func (s *WorkflowService) Create(r *model.Workflow) error {
	if r.Name == "" {
		return fmt.Errorf("workflow name cannot be empty")
	}
	return s.repo.Create(r)
}

func (s *WorkflowService) GetAll() ([]model.Workflow, error) {
	return s.repo.GetAll()
}

func (s *WorkflowService) GetByID(id string) (*model.Workflow, error) {
	return s.repo.GetByID(id)
}

func (s *WorkflowService) Save(w *model.Workflow) error {
	return s.repo.Save(w)
}

func (s *WorkflowService) Delete(id string) error {
	return s.repo.Delete(id)
}
