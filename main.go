package main

import (
	"net/http"
	"workflow-approval/handler"
)

func main() {
	http.HandleFunc("/workflows/{id}/steps", handler.WorkflowStepHandler)
	http.HandleFunc("/workflows", handler.WorkflowHandler)
	http.HandleFunc("/requests", handler.RequestHandler)
	http.ListenAndServe(":8080", nil)
}
