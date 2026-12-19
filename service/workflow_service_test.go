package service_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"workflow-approval/model"
	"workflow-approval/repository"
	"workflow-approval/service"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const workflowSelectByID = "SELECT * FROM `workflows` WHERE id = ? ORDER BY `workflows`.`id` LIMIT ?"
const workflowUpdate = "UPDATE `workflows` SET `name`=?,`created_at`=? WHERE `id` = ?"

var workflowColumns = []string{"id", "name", "created_at"}

func newWorkflowService(t *testing.T) (*service.WorkflowService, sqlmock.Sqlmock) {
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

	return service.NewWorkflowService(repository.NewWorkflowRepository(db)), mock
}

func expectWorkflowByID(mock sqlmock.Sqlmock, id, name string) {
	mock.ExpectQuery(regexp.QuoteMeta(workflowSelectByID)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows(workflowColumns).AddRow(
			id,
			name,
			time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		))
}

func TestWorkflowServiceCreate(t *testing.T) {
	tests := []struct {
		name    string
		wantErr string
	}{
		{name: "valid workflow"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workflowService, mock := newWorkflowService(t)
			if tt.wantErr == "" {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflows`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			}

			workflow, err := workflowService.Create(&model.WorkflowDTO{
				Name: "workflow-1",
			})

			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("Create() error = %v, want %q", err, tt.wantErr)
				}
				if workflow != nil {
					t.Fatalf("Create() workflow = %v, want nil", workflow)
				}
				return
			}

			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if workflow == nil {
				t.Fatal("Create() returned nil workflow")
			}
			if workflow.ID == "" || workflow.Name != "workflow-1" {
				t.Errorf("Create() workflow = %+v, want generated ID and name 'workflow-1'", workflow)
			}
		})
	}
}

func TestWorkflowServiceCRUD(t *testing.T) {
	workflowService, mock := newWorkflowService(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflows`")).
		WillReturnRows(sqlmock.NewRows(workflowColumns).AddRow(
			"workflow-1",
			"workflow test",
			time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		))
	workflows, err := workflowService.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(workflows) != 1 || workflows[0].ID != "workflow-1" {
		t.Fatalf("GetAll() = %+v, want the mocked workflow", workflows)
	}

	expectWorkflowByID(mock, "workflow-1", "workflow test")
	workflow, err := workflowService.GetByID("workflow-1")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if workflow.ID != "workflow-1" {
		t.Errorf("GetByID() ID = %q, want %q", workflow.ID, "workflow-1")
	}

	workflow.Name = "workflow-1-updated"
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(workflowUpdate)).
		WithArgs("workflow-1-updated", sqlmock.AnyArg(), "workflow-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := workflowService.Save(workflow); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflows` WHERE id = ?")).
		WithArgs("workflow-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := workflowService.Delete("workflow-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestWorkflowServiceCreateRepositoryError(t *testing.T) {
	workflowService, mock := newWorkflowService(t)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflows`")).
		WillReturnError(errors.New("database insert failed"))
	mock.ExpectRollback()

	_, err := workflowService.Create(&model.WorkflowDTO{
		Name: "workflow-1",
	})
	if err == nil || err.Error() != "database insert failed" {
		t.Fatalf("Create() error = %v, want database insert error", err)
	}
}
