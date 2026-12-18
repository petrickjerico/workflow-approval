package repository

import (
	"workflow-approval/model"
)

type WorkflowStepRepo struct {
	db map[string]*model.WorkflowStep
}

func NewWorkflowStepRepository() *WorkflowStepRepo {
	return &WorkflowStepRepo{
		db: make(map[string]*model.WorkflowStep),
	}
}

func (r *WorkflowStepRepo) GetByID(id string) (*model.WorkflowStep, bool) {
	w, ok := r.db[id]
	return w, ok
}

func (r *WorkflowStepRepo) Save(w *model.WorkflowStep) {
	r.db[w.ID] = w
}

func (r *WorkflowStepRepo) Delete(id string) {
	delete(r.db, id)
}
