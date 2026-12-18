package handler

import (
	"net/http"
)

func WorkflowHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Workflow handled successfully"))
}
