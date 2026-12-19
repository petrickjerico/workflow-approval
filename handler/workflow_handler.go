package handler

import (
	"encoding/json"
	"net/http"
	"workflow-approval/model"
	"workflow-approval/service"

	"uuid"
)

type WorkflowHandler struct {
	workflowService   *service.WorkflowService
	aggregatorService *service.AggregatorService
}

func NewWorkflowHandler(
	workflowService *service.WorkflowService,
	aggregatorService *service.AggregatorService,
) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService:   workflowService,
		aggregatorService: aggregatorService,
	}
}

func (h *WorkflowHandler) Create(w http.ResponseWriter, r *http.Request) {
	var workflowDTO model.WorkflowDTO

	if err := json.NewDecoder(r.Body).Decode(&workflowDTO); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	workflow, err := h.workflowService.Create(&workflowDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &workflow,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonResponse)
}

func (h *WorkflowHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	workflows, err := h.workflowService.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &workflows,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func (h *WorkflowHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid uuid for id parameter", http.StatusBadRequest)
		return
	}

	workflow, err := h.workflowService.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &workflow,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
