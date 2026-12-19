package handler

import (
	"encoding/json"
	"net/http"
	"strings"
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

// @Summary Create a new workflow
// @Description Create a new workflow
// @Tags workflows
// @Accept json
// @Produce json
// @Param workflow body model.WorkflowDTO true "Workflow DTO"
// @Success 201 {object} model.WorkflowResponse201Doc{data=model.Workflow}
// @Failure 400 {object} model.WorkflowResponse400Doc
// @Failure 500 {object} model.WorkflowResponse500Doc
// @Router /workflows [post]
func (h *WorkflowHandler) Create(w http.ResponseWriter, r *http.Request) {
	var workflowDTO model.WorkflowDTO

	if err := json.NewDecoder(r.Body).Decode(&workflowDTO); err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	workflow, err := h.workflowService.Create(&workflowDTO)
	if strings.Contains(err.Error(), "workflow name cannot be empty") {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	} else if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusCreated, &workflow, nil)
}

// @Summary Get all workflows
// @Description Retrieve all workflows
// @Tags workflows
// @Accept json
// @Produce json
// @Success 200 {object} model.WorkflowResponse201Doc{data=[]model.Workflow}
// @Failure 500 {object} model.WorkflowResponse500Doc
// @Router /workflows [get]
func (h *WorkflowHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	workflows, err := h.workflowService.GetAll()
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &workflows, nil)
}

// @Summary Get a workflow by ID
// @Description Retrieve a workflow by its ID
// @Tags workflows
// @Accept json
// @Produce json
// @Param id path string true "Workflow ID"
// @Success 200 {object} model.WorkflowResponse201Doc{data=model.Workflow}
// @Failure 400 {object} model.WorkflowResponse400Doc
// @Failure 404 {object} model.WorkflowResponse404Doc
// @Failure 500 {object} model.WorkflowResponse500Doc
// @Router /workflows/{id} [get]
func (h *WorkflowHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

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
