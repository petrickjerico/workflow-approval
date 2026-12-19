package repository

import (
	"errors"
	"regexp"
	"testing"

	"workflow-approval/model"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const workflowStepRepoSelectByID = "SELECT * FROM `workflow_steps` WHERE id = ? ORDER BY `workflow_steps`.`id` LIMIT ?"
const workflowStepRepoUpdate = "UPDATE `workflow_steps` SET `workflow_id`=?,`level`=?,`actor`=?,`conditions`=? WHERE `id` = ?"

var workflowStepRepoColumns = []string{"id", "workflow_id", "level", "actor", "conditions"}

func newTestWorkflowStepRepo(t *testing.T) (*WorkflowStepRepo, sqlmock.Sqlmock) {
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

	return NewWorkflowStepRepository(db), mock
}

func workflowStepRepoRows(id string, workflowID string, level int, actor string, conditions string) *sqlmock.Rows {
	return sqlmock.NewRows(workflowStepRepoColumns).AddRow(
		id,
		workflowID,
		level,
		actor,
		conditions,
	)
}

func TestWorkflowStepRepoCreate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflow_steps`")).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		step, err := repo.Create(&model.WorkflowStep{
			WorkflowID: "workflow-1",
			Level:      1,
			Actor:      "actor-1",
			Conditions: map[string]interface{}{"min-amount": 100},
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if step.ID == "" {
			t.Error("Create() did not assign an ID")
		}
		if step.WorkflowID != "workflow-1" || step.Level != 1 || step.Actor != "actor-1" || step.Conditions["min-amount"] != 100 {
			t.Errorf("Create() changed step data unexpectedly: %+v", step)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `workflow_steps`")).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		step, err := repo.Create(&model.WorkflowStep{WorkflowID: "workflow-1", Level: 1, Actor: "actor-1", Conditions: map[string]interface{}{"min-amount": 100}})
		if err == nil || err.Error() != "insert failed" {
			t.Fatalf("Create() error = %v, want insert error", err)
		}
		if step == nil || step.ID == "" {
			t.Errorf("Create() step = %+v, want step with generated ID", step)
		}
	})
}

func TestWorkflowStepRepoGetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps`")).
			WillReturnRows(workflowStepRepoRows("step-1", "workflow-1", 1, "actor-1", `{"min-amount": 100}`))

		steps, err := repo.GetAll()
		if err != nil {
			t.Fatalf("GetAll() error = %v", err)
		}
		if len(steps) != 1 || steps[0].ID != "step-1" || steps[0].Level != 1 {
			t.Fatalf("GetAll() = %+v, want mocked step", steps)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps`")).
			WillReturnError(errors.New("select failed"))

		steps, err := repo.GetAll()
		if err == nil || err.Error() != "select failed" {
			t.Fatalf("GetAll() error = %v, want select error", err)
		}
		if steps != nil {
			t.Errorf("GetAll() steps = %+v, want nil", steps)
		}
	})
}

func TestWorkflowStepRepoGetWhere(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`level` = ?")).
			WithArgs(1).
			WillReturnRows(workflowStepRepoRows("step-1", "workflow-1", 1, "actor-1", `{"min-amount": 100}`))

		steps, err := repo.GetWhere(map[string]interface{}{"level": 1})
		if err != nil {
			t.Fatalf("GetWhere() error = %v", err)
		}
		if len(steps) != 1 || steps[0].Level != 1 {
			t.Fatalf("GetWhere() = %+v, want level 1 step", steps)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`level` = ?")).
			WithArgs(1).
			WillReturnError(errors.New("filtered select failed"))

		steps, err := repo.GetWhere(map[string]interface{}{"level": 1})
		if err == nil || err.Error() != "filtered select failed" {
			t.Fatalf("GetWhere() error = %v, want filtered select error", err)
		}
		if steps != nil {
			t.Errorf("GetWhere() steps = %+v, want nil", steps)
		}
	})
}

func TestWorkflowStepRepoGetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(workflowStepRepoSelectByID)).
			WithArgs("step-1", 1).
			WillReturnRows(workflowStepRepoRows("step-1", "workflow-1", 1, "actor-1", `{"min-amount": 100}`))

		step, err := repo.GetByID("step-1")
		if err != nil {
			t.Fatalf("GetByID() error = %v", err)
		}
		if step.ID != "step-1" || step.Level != 1 {
			t.Errorf("GetByID() = %+v, want level 1 step step-1", step)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(workflowStepRepoSelectByID)).
			WithArgs("missing", 1).
			WillReturnRows(sqlmock.NewRows(workflowStepRepoColumns))

		step, err := repo.GetByID("missing")
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("GetByID() error = %v, want record-not-found error", err)
		}
		if step != nil {
			t.Errorf("GetByID() step = %+v, want nil", step)
		}
	})
}

func TestWorkflowStepRepoSave(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(workflowStepRepoUpdate)).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "step-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.Save(&model.WorkflowStep{
			ID:         "step-1",
			WorkflowID: "workflow-1",
			Level:      1,
			Actor:      "actor-1",
			Conditions: map[string]interface{}{"min-amount": 100},
		})
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(workflowStepRepoUpdate)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		err := repo.Save(&model.WorkflowStep{ID: "step-1"})
		if err == nil || err.Error() != "update failed" {
			t.Fatalf("Save() error = %v, want update error", err)
		}
	})
}

func TestWorkflowStepRepoDelete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflow_steps` WHERE id = ?")).
			WithArgs("step-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := repo.Delete("step-1"); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestWorkflowStepRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `workflow_steps` WHERE id = ?")).
			WithArgs("step-1").
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		if err := repo.Delete("step-1"); err == nil || err.Error() != "delete failed" {
			t.Fatalf("Delete() error = %v, want delete error", err)
		}
	})
}
