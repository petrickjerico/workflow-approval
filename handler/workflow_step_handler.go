package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"uuid"
	"workflow-approval/model"
	"workflow-approval/service"

	"gorm.io/gorm"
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

// @Summary Create a new workflow step
// @Description Create a new workflow step for a workflow
// @Tags workflow-steps
// @Accept json
// @Produce json
// @Param id path string true "Workflow ID"
// @Param workflowStep body model.WorkflowStepDTO true "Workflow Step DTO"
// @Success 201 {object} model.Response{data=model.WorkflowStep}
// @Failure 400 {object} model.WorkflowStepResponse400Doc
// @Failure 404 {object} model.WorkflowStepResponse404Doc
// @Failure 500 {object} model.WorkflowStepResponse500Doc
// @Router /workflows/{id}/steps [post]
func (h *WorkflowStepHandler) Create(w http.ResponseWriter, r *http.Request) {
	var workflowStepDTO model.WorkflowStepDTO

	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&workflowStepDTO); err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	workflowStep, err := h.workflowStepService.Create(&workflowStepDTO)
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		errMsg := fmt.Errorf("workflow id %s does not exist", workflowStepDTO.WorkflowID).Error()
		RespondWithJSON(w, http.StatusNotFound, struct{}{}, &errMsg)
		return
	} else if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusCreated, &workflowStep, nil)
}

// @Summary Get all workflow steps for a workflow
// @Description Retrieve all workflow steps for a specific workflow by its ID
// @Tags workflow-steps
// @Accept json
// @Produce json
// @Param id path string true "Workflow ID"
// @Success 200 {array} model.WorkflowStepResponse201Doc{data=[]model.WorkflowStep}
// @Failure 400 {object} model.WorkflowStepResponse400Doc
// @Failure 500 {object} model.WorkflowStepResponse500Doc
// @Router /workflows/{id}/steps [get]
func (h *WorkflowStepHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	workflowSteps, err := h.workflowStepService.GetAllByWorkflowID(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &workflowSteps, nil)
}
