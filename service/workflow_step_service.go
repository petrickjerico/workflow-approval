package service

import "workflow-approval/repository"

type WorkflowStepService struct {
	repo *repository.WorkflowStepRepo
}

func NewWorkflowStepService(repo *repository.WorkflowStepRepo) *WorkflowStepService {
	return &WorkflowStepService{
		repo: repo,
	}
}
