package repository

import (
	"workflow-approval/model"
)

type WorkflowRepo struct {
	db map[uint]*model.Workflow
}

func NewWorkflowRepository() *WorkflowRepo {
	return &WorkflowRepo{
		db: make(map[uint]*model.Workflow),
	}
}

func (r *WorkflowRepo) GetByID(id uint) (*model.Workflow, bool) {
	w, ok := r.db[id]
	return w, ok
}

func (r *WorkflowRepo) Save(w *model.Workflow) {
	r.db[w.ID] = w
}

func (r *WorkflowRepo) Delete(id uint) {
	delete(r.db, id)
}
