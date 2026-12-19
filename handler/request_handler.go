package handler

import (
	"encoding/json"
	"net/http"
	"uuid"
	"workflow-approval/model"
	"workflow-approval/service"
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	request, err := h.requestService.Create(&requestDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &request,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonResponse)
}

func (h *RequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid uuid for id parameter", http.StatusBadRequest)
		return
	}

	request, err := h.requestService.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &request,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func (h *RequestHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid uuid for id parameter", http.StatusBadRequest)
		return
	}

	request, err := h.requestService.Approve(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &request,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func (h *RequestHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid uuid for id parameter", http.StatusBadRequest)
		return
	}

	request, err := h.requestService.Reject(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse, _ := json.Marshal(model.Response{
		Success: true,
		Data:    &request,
		Error:   nil,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
