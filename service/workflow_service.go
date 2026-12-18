package service

import "workflow-approval/repository"

type WorkflowService struct {
	repo *repository.WorkflowRepo
}

func NewWorkflowService(repo *repository.WorkflowRepo) *WorkflowService {
	return &WorkflowService{
		repo: repo,
	}
}
