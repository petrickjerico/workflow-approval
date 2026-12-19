package repository

import (
	"workflow-approval/model"

	"uuid"

	"gorm.io/gorm"
)

type WorkflowStepRepo struct {
	db *gorm.DB
}

func NewWorkflowStepRepository(db *gorm.DB) *WorkflowStepRepo {
	return &WorkflowStepRepo{db: db}
}

func (r *WorkflowStepRepo) Create(step *model.WorkflowStep) (*model.WorkflowStep, error) {
	step.ID = uuid.New().String()
	result := r.db.Create(step)
	return step, result.Error
}

func (r *WorkflowStepRepo) GetAll() ([]model.WorkflowStep, error) {
	var steps []model.WorkflowStep
	result := r.db.Find(&steps)
	return steps, result.Error
}

func (r *WorkflowStepRepo) GetWhere(condition map[string]interface{}) ([]model.WorkflowStep, error) {
	var steps []model.WorkflowStep
	result := r.db.Where(condition).Find(&steps)
	return steps, result.Error
}

func (r *WorkflowStepRepo) GetByID(id string) (*model.WorkflowStep, error) {
	var step model.WorkflowStep
	result := r.db.First(&step, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &step, nil
}

func (r *WorkflowStepRepo) Save(step *model.WorkflowStep) error {
	result := r.db.Save(step)
	return result.Error
}

func (r *WorkflowStepRepo) Delete(id string) error {
	result := r.db.Delete(&model.WorkflowStep{}, "id = ?", id)
	return result.Error
}
