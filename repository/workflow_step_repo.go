package repository

import (
	"workflow-approval/model"
)

type WorkflowStepRepo struct {
	db map[uint]*model.WorkflowStep
}

func NewWorkflowStepRepository() *WorkflowStepRepo {
	return &WorkflowStepRepo{
		db: make(map[uint]*model.WorkflowStep),
	}
}

func (r *WorkflowStepRepo) GetByID(id uint) (*model.WorkflowStep, bool) {
	w, ok := r.db[id]
	return w, ok
}

func (r *WorkflowStepRepo) Save(w *model.WorkflowStep) {
	r.db[w.ID] = w
}

func (r *WorkflowStepRepo) Delete(id uint) {
	delete(r.db, id)
}
