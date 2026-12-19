package repository

import (
	"workflow-approval/model"

	"uuid"

	"gorm.io/gorm"
)

type WorkflowRepo struct {
	db *gorm.DB
}

func NewWorkflowRepository(db *gorm.DB) *WorkflowRepo {
	return &WorkflowRepo{db: db}
}

func (r *WorkflowRepo) Create(workflow *model.Workflow) (*model.Workflow, error) {
	workflow.ID = uuid.New().String()
	result := r.db.Create(workflow)
	return workflow, result.Error
}

func (r *WorkflowRepo) GetAll() ([]model.Workflow, error) {
	var workflows []model.Workflow
	result := r.db.Find(&workflows)
	return workflows, result.Error
}

func (r *WorkflowRepo) GetWhere(condition map[string]interface{}) ([]model.Workflow, error) {
	var workflows []model.Workflow
	result := r.db.Where(condition).Find(&workflows)
	return workflows, result.Error
}

func (r *WorkflowRepo) GetByID(id string) (*model.Workflow, error) {
	var workflow model.Workflow
	result := r.db.First(&workflow, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &workflow, nil
}

func (r *WorkflowRepo) Save(workflow *model.Workflow) error {
	result := r.db.Save(workflow)
	return result.Error
}

func (r *WorkflowRepo) Delete(id string) error {
	result := r.db.Delete(&model.Workflow{}, "id = ?", id)
	return result.Error
}
