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
			name:       "valid request",
			body:       `{"workflow_id":"6b2298fa-5754-83ec-aeac-d3cf37e8db8d","current_step":1,"status":"PENDING","amount":100}`,
			wantStatus: http.StatusCreated,
		},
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
		query    string
		wantBody string
	}{
		{name: "missing ID", wantBody: "missing id parameter"},
		{name: "invalid ID", query: "?id=not-a-uuid", wantBody: "invalid id parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/requests"+tt.query, nil)

			handler.GetByID(recorder, request)

			assertBadRequest(t, recorder, tt.wantBody)
		})
	}
}

func TestRequestHandlerApproveInvalidID(t *testing.T) {
	testInvalidActionID(t, func(handler *RequestHandler, w http.ResponseWriter, r *http.Request) {
		handler.Approve(w, r)
	})
}

func TestRequestHandlerRejectInvalidID(t *testing.T) {
	testInvalidActionID(t, func(handler *RequestHandler, w http.ResponseWriter, r *http.Request) {
		handler.Reject(w, r)
	})
}

func testInvalidActionID(
	t *testing.T,
	action func(*RequestHandler, http.ResponseWriter, *http.Request),
) {
	t.Helper()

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
			handler := newTestRequestHandler()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/requests"+tt.query, nil)

			action(handler, recorder, request)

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
