package repository

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"workflow-approval/model"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const workflowRepoSelectByID = "SELECT * FROM `workflows` WHERE id = ? ORDER BY `workflows`.`id` LIMIT ?"
const workflowRepoUpdate = "UPDATE `workflows` SET `name`=?,`created_at`=? WHERE `id` = ?"

var workflowRepoColumns = []string{"id", "name", "created_at"}

func newTestWorkflowRepo(t *testing.T) (*WorkflowRepo, sqlmock.Sqlmock) {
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

	return NewWorkflowRepository(db), mock
}

func workflowRepoRows(id string, name string, createdAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(workflowRepoColumns).AddRow(
		id,
		name,
		createdAt,
	)
}

func TestWorkflowRepoCreate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflows`")).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		workflow, err := repo.Create(&model.Workflow{
			Name: "Workflow 1",
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if workflow.ID == "" {
			t.Error("Create() did not assign an ID")
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflows`")).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		workflow, err := repo.Create(&model.Workflow{ID: "workflow-1", Name: "Workflow 1"})
		if err == nil || err.Error() != "insert failed" {
			t.Fatalf("Create() error = %v, want insert error", err)
		}
		if workflow == nil || workflow.ID == "" {
			t.Errorf("Create() workflow = %+v, want workflow with generated ID", workflow)
		}
	})
}

func TestWorkflowRepoGetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflows`")).
			WillReturnRows(workflowRepoRows("workflow-1", "Workflow 1", time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC)))

		workflows, err := repo.GetAll()
		if err != nil {
			t.Fatalf("GetAll() error = %v", err)
		}
		if len(workflows) != 1 || workflows[0].ID != "workflow-1" || workflows[0].Name != "Workflow 1" {
			t.Fatalf("GetAll() = %+v, want mocked workflow", workflows)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflows`")).
			WillReturnError(errors.New("select failed"))

		workflows, err := repo.GetAll()
		if err == nil || err.Error() != "select failed" {
			t.Fatalf("GetAll() error = %v, want select error", err)
		}
		if workflows != nil {
			t.Errorf("GetAll() workflows = %+v, want nil", workflows)
		}
	})
}

func TestWorkflowRepoGetWhere(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflows` WHERE `workflows`.`id` = ?")).
			WithArgs("workflow-1").
			WillReturnRows(workflowRepoRows("workflow-1", "Workflow 1", time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC)))

		workflows, err := repo.GetWhere(map[string]interface{}{"id": "workflow-1"})
		if err != nil {
			t.Fatalf("GetWhere() error = %v", err)
		}
		if len(workflows) != 1 || workflows[0].Name != "Workflow 1" {
			t.Fatalf("GetWhere() = %+v, want mocked workflow", workflows)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflows` WHERE `workflows`.`id` = ?")).
			WithArgs("workflow-1").
			WillReturnError(errors.New("filtered select failed"))

		workflows, err := repo.GetWhere(map[string]interface{}{"id": "workflow-1"})
		if err == nil || err.Error() != "filtered select failed" {
			t.Fatalf("GetWhere() error = %v, want filtered select error", err)
		}
		if workflows != nil {
			t.Errorf("GetWhere() workflows = %+v, want nil", workflows)
		}
	})
}

func TestWorkflowRepoGetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(workflowRepoSelectByID)).
			WithArgs("workflow-1", 1).
			WillReturnRows(workflowRepoRows("workflow-1", "Workflow 1", time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC)))

		workflow, err := repo.GetByID("workflow-1")
		if err != nil {
			t.Fatalf("GetByID() error = %v", err)
		}
		if workflow.ID != "workflow-1" || workflow.Name != "Workflow 1" {
			t.Errorf("GetByID() = %+v, want mocked workflow", workflow)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(workflowRepoSelectByID)).
			WithArgs("missing", 1).
			WillReturnRows(sqlmock.NewRows(workflowRepoColumns))

		workflow, err := repo.GetByID("missing")
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("GetByID() error = %v, want record-not-found error", err)
		}
		if workflow != nil {
			t.Errorf("GetByID() workflow = %+v, want nil", workflow)
		}
	})
}

func TestWorkflowRepoSave(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(workflowRepoUpdate)).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "workflow-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.Save(&model.Workflow{
			ID:        "workflow-1",
			Name:      "Workflow 1",
			CreatedAt: time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(workflowRepoUpdate)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		err := repo.Save(&model.Workflow{ID: "workflow-1"})
		if err == nil || err.Error() != "update failed" {
			t.Fatalf("Save() error = %v, want update error", err)
		}
	})
}

func TestWorkflowRepoDelete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflows` WHERE id = ?")).
			WithArgs("workflow-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := repo.Delete("workflow-1"); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflows` WHERE id = ?")).
			WithArgs("workflow-1").
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		if err := repo.Delete("workflow-1"); err == nil || err.Error() != "delete failed" {
			t.Fatalf("Delete() error = %v, want delete error", err)
		}
	})
}
