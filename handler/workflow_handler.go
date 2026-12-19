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
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	workflow, err := h.workflowService.Create(&workflowDTO)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusCreated, &workflow, nil)
}

func (h *WorkflowHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	workflows, err := h.workflowService.GetAll()
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &workflows, nil)
}

func (h *WorkflowHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		errMsg := "missing id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	workflow, err := h.workflowService.GetByID(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &workflow, nil)
}
