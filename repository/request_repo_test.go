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

const requestRepoSelectByID = "SELECT * FROM `requests` WHERE id = ? ORDER BY `requests`.`id` LIMIT ?"
const requestRepoUpdate = "UPDATE `requests` SET `workflow_id`=?,`current_step`=?,`status`=?,`amount`=?,`created_at`=? WHERE `id` = ?"

var requestRepoColumns = []string{"id", "workflow_id", "current_step", "status", "amount", "created_at"}

func newTestRequestRepo(t *testing.T) (*RequestRepo, sqlmock.Sqlmock) {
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

	return NewRequestRepository(db), mock
}

func requestRepoRows(id string, status model.RequestStatus, amount int64) *sqlmock.Rows {
	return sqlmock.NewRows(requestRepoColumns).AddRow(
		id,
		"workflow-1",
		1,
		string(status),
		amount,
		time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
	)
}

func TestRequestRepoCreate(t *testing.T) {
	t.Run("preserves approved status", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
			WithArgs(sqlmock.AnyArg(), "workflow-1", uint(2), "APPROVED", uint(150), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		request, err := repo.Create(&model.Request{
			WorkflowID: "workflow-1", CurrentStep: 2, Status: model.RequestStatusApproved, Amount: 150,
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if request.Status != model.RequestStatusApproved || request.CurrentStep != 2 {
			t.Errorf("Create() = %+v, want approved request at level 2", request)
		}
	})

	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		request, err := repo.Create(&model.Request{
			WorkflowID: "workflow-1",
			Amount:     150,
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if request.ID == "" {
			t.Error("Create() did not assign an ID")
		}
		if request.CurrentStep != 1 {
			t.Errorf("Create() current step = %d, want 1", request.CurrentStep)
		}
		if request.Status != model.RequestStatusPending {
			t.Errorf("Create() status = %q, want %q", request.Status, model.RequestStatusPending)
		}
		if request.WorkflowID != "workflow-1" || request.Amount != 150 {
			t.Errorf("Create() changed request data unexpectedly: %+v", request)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		request, err := repo.Create(&model.Request{WorkflowID: "workflow-1", Amount: 150})
		if err == nil || err.Error() != "insert failed" {
			t.Fatalf("Create() error = %v, want insert error", err)
		}
		if request == nil || request.ID == "" {
			t.Errorf("Create() request = %+v, want request with generated ID", request)
		}
	})
}

func TestRequestRepoGetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `requests`")).
			WillReturnRows(requestRepoRows("request-1", model.RequestStatusPending, 150))

		requests, err := repo.GetAll()
		if err != nil {
			t.Fatalf("GetAll() error = %v", err)
		}
		if len(requests) != 1 || requests[0].ID != "request-1" || requests[0].Amount != 150 {
			t.Fatalf("GetAll() = %+v, want mocked request", requests)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `requests`")).
			WillReturnError(errors.New("select failed"))

		requests, err := repo.GetAll()
		if err == nil || err.Error() != "select failed" {
			t.Fatalf("GetAll() error = %v, want select error", err)
		}
		if requests != nil {
			t.Errorf("GetAll() requests = %+v, want nil", requests)
		}
	})
}

func TestRequestRepoGetWhere(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `requests` WHERE `requests`.`status` = ?")).
			WithArgs(string(model.RequestStatusPending)).
			WillReturnRows(requestRepoRows("request-1", model.RequestStatusPending, 150))

		requests, err := repo.GetWhere(map[string]interface{}{"status": model.RequestStatusPending})
		if err != nil {
			t.Fatalf("GetWhere() error = %v", err)
		}
		if len(requests) != 1 || requests[0].Status != model.RequestStatusPending {
			t.Fatalf("GetWhere() = %+v, want pending request", requests)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `requests` WHERE `requests`.`status` = ?")).
			WithArgs(string(model.RequestStatusPending)).
			WillReturnError(errors.New("filtered select failed"))

		requests, err := repo.GetWhere(map[string]interface{}{"status": model.RequestStatusPending})
		if err == nil || err.Error() != "filtered select failed" {
			t.Fatalf("GetWhere() error = %v, want filtered select error", err)
		}
		if requests != nil {
			t.Errorf("GetWhere() requests = %+v, want nil", requests)
		}
	})
}

func TestRequestRepoGetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(requestRepoSelectByID)).
			WithArgs("request-1", 1).
			WillReturnRows(requestRepoRows("request-1", model.RequestStatusApproved, 150))

		request, err := repo.GetByID("request-1")
		if err != nil {
			t.Fatalf("GetByID() error = %v", err)
		}
		if request.ID != "request-1" || request.Status != model.RequestStatusApproved {
			t.Errorf("GetByID() = %+v, want approved request request-1", request)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(requestRepoSelectByID)).
			WithArgs("missing", 1).
			WillReturnRows(sqlmock.NewRows(requestRepoColumns))

		request, err := repo.GetByID("missing")
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("GetByID() error = %v, want record-not-found error", err)
		}
		if request != nil {
			t.Errorf("GetByID() request = %+v, want nil", request)
		}
	})
}

func TestRequestRepoSave(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(requestRepoUpdate)).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), string(model.RequestStatusApproved), sqlmock.AnyArg(), sqlmock.AnyArg(), "request-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.Save(&model.Request{
			ID:          "request-1",
			WorkflowID:  "workflow-1",
			CurrentStep: 1,
			Status:      model.RequestStatusApproved,
			Amount:      150,
		})
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(requestRepoUpdate)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		err := repo.Save(&model.Request{ID: "request-1"})
		if err == nil || err.Error() != "update failed" {
			t.Fatalf("Save() error = %v, want update error", err)
		}
	})
}

func TestRequestRepoDelete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `requests` WHERE id = ?")).
			WithArgs("request-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := repo.Delete("request-1"); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newTestRequestRepo(t)
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `requests` WHERE id = ?")).
			WithArgs("request-1").
			WillReturnError(errors.New("delete failed"))
		mock.ExpectRollback()

		if err := repo.Delete("request-1"); err == nil || err.Error() != "delete failed" {
			t.Fatalf("Delete() error = %v, want delete error", err)
		}
	})
}
