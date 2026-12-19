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

type RequestHandler struct {
	requestService    *service.RequestService
	aggregatorService *service.AggregatorService
}

func NewRequestHandler(
	requestService *service.RequestService,
	aggregatorService *service.AggregatorService,
) *RequestHandler {
	return &RequestHandler{
		requestService:    requestService,
		aggregatorService: aggregatorService,
	}
}

// @Summary Create a new request
// @Description Create a new request for a workflow
// @Tags requests
// @Accept json
// @Produce json
// @Param request body model.RequestDTO true "Request DTO"
// @Success 201 {object} model.RequestResponse201Doc{data=model.PendingRequestDoc}
// @Failure 400 {object} model.RequestResponse400Doc
// @Router /requests [post]
func (h *RequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	var requestDTO model.RequestDTO

	if err := json.NewDecoder(r.Body).Decode(&requestDTO); err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	request, err := h.requestService.Create(&requestDTO)
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		errMsg := fmt.Errorf("workflow id %s does not exist", requestDTO.WorkflowID).Error()
		RespondWithJSON(w, http.StatusNotFound, struct{}{}, &errMsg)
		return
	} else if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusCreated, &request, nil)
}

// @Summary Get a request by ID
// @Description Retrieve a request by its ID
// @Tags requests
// @Accept json
// @Produce json
// @Param id path string true "Request ID"
// @Success 200 {object} model.RequestResponse201Doc{data=model.ApprovedRequestDoc}
// @Failure 400 {object} model.RequestResponse400Doc
// @Failure 404 {object} model.RequestResponse404Doc
// @Failure 500 {object} model.RequestResponse500Doc
// @Router /requests/{id} [get]
func (h *RequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	request, err := h.requestService.GetByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		errMsg := fmt.Errorf("request not found").Error()
		RespondWithJSON(w, http.StatusNotFound, struct{}{}, &errMsg)
		return
	} else if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}

// @Summary Approve a request
// @Description Approve a request by ID
// @Tags requests
// @Accept json
// @Produce json
// @Param id path string true "Request ID"
// @Success 200 {object} model.RequestResponse201Doc{data=model.ApprovedRequestDoc}
// @Failure 400 {object} model.RequestResponse400Doc
// @Failure 500 {object} model.RequestResponse500Doc
// @Router /requests/{id}/approve [post]
func (h *RequestHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	request, err := h.requestService.Approve(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}

// @Summary Reject a request
// @Description Reject a request by ID
// @Tags requests
// @Accept json
// @Produce json
// @Param id path string true "Request ID"
// @Success 200 {object} model.RequestResponse201Doc{data=model.RejectedRequestDoc}
// @Failure 400 {object} model.RequestResponse400Doc
// @Failure 500 {object} model.RequestResponse500Doc
// @Router /requests/{id}/reject [post]
func (h *RequestHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		errMsg := "invalid uuid for id parameter"
		RespondWithJSON(w, http.StatusBadRequest, struct{}{}, &errMsg)
		return
	}

	request, err := h.requestService.Reject(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}
