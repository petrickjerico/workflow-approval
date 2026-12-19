package handler

import (
	"encoding/json"
	"net/http"
	"workflow-approval/model"
	"workflow-approval/service"
)

type WorkflowStepHandler struct {
	workflowStepService *service.WorkflowStepService
	aggregatorService   *service.AggregatorService
}

func NewWorkflowStepHandler(
	workflowStepService *service.WorkflowStepService,
	aggregatorService *service.AggregatorService,
) *WorkflowStepHandler {
	return &WorkflowStepHandler{
		workflowStepService: workflowStepService,
		aggregatorService:   aggregatorService,
	}
}

func (h *WorkflowStepHandler) Create(w http.ResponseWriter, r *http.Request) {
	var workflowStepDTO model.WorkflowStepDTO

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&workflowStepDTO); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	workflowStep, err := h.workflowStepService.Create(&workflowStepDTO)
	if err != nil {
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
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	workflowSteps, err := h.workflowStepService.GetAllByWorkflowID(id)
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
