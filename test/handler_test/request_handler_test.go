package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "workflow-approval/handler"
	"workflow-approval/service"
)

func newTestRequestHandler() *RequestHandler {
	return NewRequestHandler(service.NewRequestService(nil), service.NewAggregatorService(nil, nil, nil))
}

func TestRequestHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "invalid JSON",
			body:       `{"amount":`,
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
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/requests", strings.NewReader(tt.body))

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

func TestRequestHandlerGetByIDInvalidID(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "invalid ID", target: "/requests/42", wantBody: "invalid uuid for id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)

			handler.GetByID(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}

func TestRequestHandlerApproveInvalidID(t *testing.T) {
	t.Helper()

	tests := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "invalid ID", target: "/requests/42/approve", wantBody: "invalid uuid for id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, tt.target, nil)

			handler.Approve(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}

func TestRequestHandlerRejectInvalidID(t *testing.T) {
	t.Helper()

	tests := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "invalid ID", target: "/requests/42/reject", wantBody: "invalid uuid for id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, tt.target, nil)

			handler.Reject(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}

func assertBadRequest(t *testing.T, recorder *httptest.ResponseRecorder, wantBody string) {
	t.Helper()

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), wantBody) {
		t.Errorf("response body %q does not contain %q", recorder.Body.String(), wantBody)
	}
}
