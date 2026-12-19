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
			name:       "invalid JSON",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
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

func TestWorkflowHandlerGetByIDInvalidID(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "invalid ID", target: "/workflows/not-a-uuid", wantBody: "invalid uuid for id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestWorkflowHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)

			handler.GetByID(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}
