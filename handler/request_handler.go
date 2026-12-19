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

func (h *RequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	request, err := h.requestService.GetByID(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}

func (h *RequestHandler) Approve(w http.ResponseWriter, r *http.Request) {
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

	request, err := h.requestService.Approve(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}

func (h *RequestHandler) Reject(w http.ResponseWriter, r *http.Request) {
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

	request, err := h.requestService.Reject(id)
	if err != nil {
		errMsg := err.Error()
		RespondWithJSON(w, http.StatusInternalServerError, struct{}{}, &errMsg)
		return
	}

	RespondWithJSON(w, http.StatusOK, &request, nil)
}
