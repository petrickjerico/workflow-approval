package db

import (
	"fmt"
	"log"
	"os"

	"workflow-approval/handler"
	"workflow-approval/model"
	"workflow-approval/repository"
	"workflow-approval/service"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func getDSN() string {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	username := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_DATABASE")
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", username, password, host, port, database)
}

func InitDB() *gorm.DB {
	dsn := getDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal(err)
	}
	err = db.AutoMigrate(&model.Workflow{}, &model.WorkflowStep{}, &model.Request{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Database initialized successfully")
	return db
}

func ConnectHandlers(db *gorm.DB) (*handler.WorkflowHandler, *handler.WorkflowStepHandler, *handler.RequestHandler) {
	// Initialize repositories
	workflowRepo := repository.NewWorkflowRepository(db)
	workflowStepRepo := repository.NewWorkflowStepRepository(db)
	requestRepo := repository.NewRequestRepository(db)

	// Initialize services
	workflowService := service.NewWorkflowService(workflowRepo)
	workflowStepService := service.NewWorkflowStepService(workflowStepRepo)
	requestService := service.NewRequestService(requestRepo)

	// Initialize aggregator service to provide combined functionality across multiple repositories
	aggregatorService := service.NewAggregatorService(requestRepo, workflowStepRepo, workflowRepo)

	// Initialize handlers
	workflowHandler := handler.NewWorkflowHandler(workflowService, aggregatorService)
	workflowStepHandler := handler.NewWorkflowStepHandler(workflowStepService, aggregatorService)
	requestHandler := handler.NewRequestHandler(requestService, aggregatorService)

	fmt.Println("Handlers connected successfully")
	return workflowHandler, workflowStepHandler, requestHandler
}
