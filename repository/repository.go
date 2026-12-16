package repository

import "workflow-approval/model"

type WorkflowRepository struct {
	db map[string]*model.Workflow
}