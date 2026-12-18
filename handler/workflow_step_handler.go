package handler

import (
	"encoding/json"
	"net/http"
	"workflow-approval/model"
	"workflow-approval/service"
)

type WorkflowStepHandler struct {
	workflowStepService *service.WorkflowStepService
}

func NewWorkflowStepHandler(workflowStepService *service.WorkflowStepService) *WorkflowStepHandler {
	return &WorkflowStepHandler{workflowStepService: workflowStepService}
}

func (h *WorkflowStepHandler) Create(w http.ResponseWriter, r *http.Request) {
	var workflowStep model.WorkflowStep

	if err := json.NewDecoder(r.Body).Decode(&workflowStep); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.workflowStepService.Create(&workflowStep); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &workflowStep,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonResponse)
}

func (h *WorkflowStepHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	workflowSteps, err := h.workflowStepService.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &workflowSteps,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
