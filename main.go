package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	"workflow-approval/db"

	_ "workflow-approval/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Workflow Approval API
// @version 1.0
// @description API documentation for the Workflow Approval system.
// @host localhost:8080
// @BasePath /
func main() {

	database := db.InitDB()
	workflowHandler, workflowStepHandler, requestHandler := db.ConnectHandlers(database)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /workflows", workflowHandler.Create)
	mux.HandleFunc("GET /workflows", workflowHandler.GetAll)
	mux.HandleFunc("GET /workflows/{id}", workflowHandler.GetByID)

	mux.HandleFunc("POST /workflows/{id}/steps", workflowStepHandler.Create)
	mux.HandleFunc("GET /workflows/{id}/steps", workflowStepHandler.GetAll)

	mux.HandleFunc("POST /requests", requestHandler.Create)
	mux.HandleFunc("GET /requests/{id}", requestHandler.GetByID)
	mux.HandleFunc("POST /requests/{id}/approve", requestHandler.Approve)
	mux.HandleFunc("POST /requests/{id}/reject", requestHandler.Reject)

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}
