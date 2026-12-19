package service

import (
	"workflow-approval/repository"
)

type AggregatorService struct {
	requestRepo      *repository.RequestRepo
	workflowStepRepo *repository.WorkflowStepRepo
	workflowRepo     *repository.WorkflowRepo
}

func NewAggregatorService(
	requestRepo *repository.RequestRepo,
	workflowStepRepo *repository.WorkflowStepRepo,
	workflowRepo *repository.WorkflowRepo,
) *AggregatorService {
	return &AggregatorService{
		requestRepo:      requestRepo,
		workflowRepo:     workflowRepo,
		workflowStepRepo: workflowStepRepo,
	}
}
