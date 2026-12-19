package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "workflow-approval/handler"
	"workflow-approval/service"
)

func newTestWorkflowHandler() *WorkflowHandler {
	return NewWorkflowHandler(service.NewWorkflowService(nil), service.NewAggregatorService(nil, nil, nil))
}

func TestWorkflowHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid request (name only)",
			body:       `{"name":"test"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"name":"test"`,
		},
		{
			name:       "valid request (name and date)",
			body:       `{"name":"test","date":"2024-06-10"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"name":"test","date":"2024-06-10"`,
		},
		{
			name:       "invalid JSON",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service validation error",
			body:       `{}`,
			wantStatus: http.StatusInternalServerError,
			wantBody:   "current step must be 1 or null for new request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestWorkflowHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/workflows", strings.NewReader(tt.body))

			handler.Create(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantBody != "" && !strings.Contains(recorder.Body.String(), tt.wantBody) {
				t.Errorf("response body %q does not contain %q", recorder.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestWorkflowHandlerGetAllSuccess(t *testing.T) {
	handler := newTestWorkflowHandler()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/workflows", nil)

	handler.GetAll(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "[]") {
		t.Errorf("response body %q does not contain %q", recorder.Body.String(), "[]")
	}
}

func TestWorkflowHandlerGetAllFailure(t *testing.T) {
	handler := NewWorkflowHandler(nil, nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/workflows", nil)

	handler.GetAll(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusInternalServerError, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "failed") {
		t.Errorf("response body %q does not contain %q", recorder.Body.String(), "failed")
	}
}

func TestWorkflowHandlerGetByIDInvalidID(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantBody string
	}{
		{name: "missing ID", wantBody: "missing id parameter"},
		{name: "invalid ID", query: "?id=not-a-uuid", wantBody: "invalid id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestWorkflowHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/workflows"+tt.query, nil)

			handler.GetByID(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}
