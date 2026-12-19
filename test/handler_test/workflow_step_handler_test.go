package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "workflow-approval/handler"
	"workflow-approval/service"
)

func newTestWorkflowStepHandler() *WorkflowStepHandler {
	return NewWorkflowStepHandler(service.NewWorkflowStepService(nil), service.NewAggregatorService(nil, nil, nil))
}

func TestWorkflowStepHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "invalid JSON",
			body:       `{"status":`,
			target:     "/workflows/d54c9b6e-98a4-40f7-af91-70d41bd10919/steps",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid uuid",
			body:       `{"workflow_id": "d54c9b6e-98a4-40f7-af91-70d41bd10919", "level": 1, "actor": "Manager", "conditions": { "min_amount": 1000000 }}`,
			target:     "/workflows/not-a-uuid/steps",
			wantStatus: http.StatusBadRequest,
			wantBody:   "invalid uuid for id parameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestWorkflowStepHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, tt.target, strings.NewReader(tt.body))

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

func TestWorkflowStepHandlerGetAllInvalidID(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "invalid uuid",
			target:     "/workflows/not-a-uuid/steps",
			wantStatus: http.StatusBadRequest,
			wantBody:   "invalid uuid for id parameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestWorkflowStepHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)

			handler.GetAll(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}
