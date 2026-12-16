package service

import "workflow-approval/repository"

type WorkflowService struct {
	repo *repository.WorkflowRepository
}