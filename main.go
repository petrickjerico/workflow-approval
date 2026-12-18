package main

import (
	"log"
	"net/http"
	"workflow-approval/db"
)

func main() {
	database := db.InitDB()
	mux := http.NewServeMux()
	workflowHandler, workflowStepHandler, requestHandler := db.ConnectHandlers(database)

	mux.HandleFunc("POST /workflows", workflowHandler.Create)
	mux.HandleFunc("GET /workflows", workflowHandler.GetAll)
	mux.HandleFunc("GET /workflows/{id}", workflowHandler.GetByID)

	mux.HandleFunc("POST /workflows/{id}/steps", workflowStepHandler.Create)
	mux.HandleFunc("GET /workflows/{id}/steps", workflowStepHandler.GetAll)

	mux.HandleFunc("POST /requests", requestHandler.Create)
	mux.HandleFunc("GET /requests/{id}", requestHandler.GetByID)
	mux.HandleFunc("POST /requests/approve", requestHandler.Approve)
	mux.HandleFunc("POST /requests/reject", requestHandler.Reject)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
