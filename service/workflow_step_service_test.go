package service_test

import (
	"errors"
	"regexp"
	"testing"

	"workflow-approval/model"
	"workflow-approval/repository"
	"workflow-approval/service"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const workflowStepSelectByID = "SELECT * FROM `workflow_steps` WHERE id = ? ORDER BY `workflow_steps`.`id` LIMIT ?"
const workflowStepUpdate = "UPDATE `workflow_steps` SET `workflow_id`=?,`level`=?,`actor`=?,`conditions`=? WHERE `id` = ?"

var workflowStepColumns = []string{"id", "workflow_id", "level", "actor", "conditions"}

func newWorkflowStepService(t *testing.T) (*service.WorkflowStepService, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("open MySQL-dialect test database: %v", err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close SQL mock: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet SQL expectations: %v", err)
		}
	})

	return service.NewWorkflowStepService(repository.NewWorkflowStepRepository(db)), mock
}

func expectWorkflowStepByID(mock sqlmock.Sqlmock, id string, level int, actor string, conditions string) {
	mock.ExpectQuery(regexp.QuoteMeta(workflowStepSelectByID)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows(workflowStepColumns).AddRow(
			id,
			"workflow-1",
			level,
			actor,
			conditions,
		))
}

func expectWorkflowStepUpdate(mock sqlmock.Sqlmock, status string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(workflowStepUpdate)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), status, sqlmock.AnyArg(), sqlmock.AnyArg(), "workflow-step-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func TestWorkflowStepServiceCreate(t *testing.T) {
	tests := []struct {
		name       string
		level      uint
		actor      string
		conditions map[string]interface{}
		wantErr    string
	}{
		{
			name:       "valid workflow step",
			level:      1,
			actor:      "actor-1",
			conditions: map[string]interface{}{"min_amount": 100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workflowStepService, mock := newWorkflowStepService(t)
			if tt.wantErr == "" {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflow_steps`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			}

			request, err := workflowStepService.Create(&model.WorkflowStepDTO{
				WorkflowID: "workflow-step-1",
				Level:      tt.level,
				Actor:      tt.actor,
				Conditions: tt.conditions,
			})

			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("Create() error = %v, want %q", err, tt.wantErr)
				}
				if request != nil {
					t.Fatalf("Create() request = %v, want nil", request)
				}
				return
			}

			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if request == nil {
				t.Fatal("Create() returned nil request")
			}
			if request.ID == "" || request.Level != 1 || request.Actor != "actor-1" || request.Conditions["min_amount"] != tt.conditions["min_amount"] {
				t.Errorf("Create() request = %+v, want generated ID, step 1, actor 'actor-1', and amount %d", request, tt.conditions["min_amount"])
			}
		})
	}
}

func TestWorkflowStepServiceCRUD(t *testing.T) {
	workflowStepService, mock := newWorkflowStepService(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps`")).
		WillReturnRows(sqlmock.NewRows(workflowStepColumns).AddRow(
			"workflow-step-1", "workflow-1", 1, "actor-1", `{"min_amount":100}`,
		))
	workflowSteps, err := workflowStepService.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(workflowSteps) != 1 || workflowSteps[0].ID != "workflow-step-1" {
		t.Fatalf("GetAll() = %+v, want the mocked request", workflowSteps)
	}

	expectWorkflowStepByID(mock, "workflow-step-1", 1, "actor-1", `{"min_amount":100}`)
	workflowStep, err := workflowStepService.GetByID("workflow-step-1")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if workflowStep.ID != "workflow-step-1" {
		t.Errorf("GetByID() ID = %q, want %q", workflowStep.ID, "workflow-step-1")
	}

	workflowStep.Actor = "actor-2"
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(workflowStepUpdate)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "actor-2", sqlmock.AnyArg(), "workflow-step-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := workflowStepService.Save(workflowStep); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflow_steps` WHERE id = ?")).
		WithArgs("workflow-step-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := workflowStepService.Delete("workflow-step-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestWorkflowStepServiceCreateRepositoryError(t *testing.T) {
	workflowStepService, mock := newWorkflowStepService(t)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflow_steps`")).
		WillReturnError(errors.New("database insert failed"))
	mock.ExpectRollback()

	_, err := workflowStepService.Create(&model.WorkflowStepDTO{
		WorkflowID: "workflow-step-1",
		Level:      1,
		Actor:      "actor-1",
		Conditions: map[string]interface{}{"min_amount": 100},
	})
	if err == nil || err.Error() != "database insert failed" {
		t.Fatalf("Create() error = %v, want database insert error", err)
	}
}
