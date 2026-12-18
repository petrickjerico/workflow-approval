package handler

import (
	"net/http"
)

func WorkflowStepHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Workflow step handled successfully"))
}
