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

const requestSelectByID = "SELECT * FROM `requests` WHERE id = ? ORDER BY `requests`.`id` LIMIT ?"
const requestUpdate = "UPDATE `requests` SET `workflow_id`=?,`current_step`=?,`status`=?,`amount`=?,`created_at`=? WHERE `id` = ?"

var requestColumns = []string{"id", "workflow_id", "current_step", "status", "amount", "created_at"}

func newRequestService(t *testing.T) (*service.RequestService, sqlmock.Sqlmock) {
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

	return service.NewRequestService(repository.NewRequestRepository(db)), mock
}

func expectRequestByID(mock sqlmock.Sqlmock, id, status string, amount int64) {
	mock.ExpectQuery(regexp.QuoteMeta(requestSelectByID)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows(requestColumns).AddRow(
			id,
			"workflow-1",
			1,
			status,
			amount,
			time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		))
}

func expectRequestUpdate(mock sqlmock.Sqlmock, status string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(requestUpdate)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), status, sqlmock.AnyArg(), sqlmock.AnyArg(), "request-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func TestRequestServiceCreate(t *testing.T) {
	tests := []struct {
		name        string
		currentStep uint
		amount      uint
		wantErr     string
	}{
		{name: "current step must be one", currentStep: 0, amount: 100, wantErr: "current step must be 1 or null for new request"},
		{name: "current step cannot exceed one", currentStep: 2, amount: 100, wantErr: "current step must be 1 or null for new request"},
		{name: "amount must be positive", currentStep: 1, amount: 0, wantErr: "request amount must be greater than 0"},
		{name: "valid request", currentStep: 1, amount: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestService, mock := newRequestService(t)
			if tt.wantErr == "" {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			}

			request, err := requestService.Create(&model.RequestDTO{
				WorkflowID:  "workflow-1",
				CurrentStep: tt.currentStep,
				Amount:      tt.amount,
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
			if request.ID == "" || request.CurrentStep != 1 || request.Status != model.RequestStatusPending || request.Amount != tt.amount {
				t.Errorf("Create() request = %+v, want generated ID, step 1, pending status, and amount %d", request, tt.amount)
			}
		})
	}
}

func TestRequestServiceCRUD(t *testing.T) {
	requestService, mock := newRequestService(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `requests`")).
		WillReturnRows(sqlmock.NewRows(requestColumns).AddRow(
			"request-1", "workflow-1", 1, "PENDING", int64(100),
			time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		))
	requests, err := requestService.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(requests) != 1 || requests[0].ID != "request-1" {
		t.Fatalf("GetAll() = %+v, want the mocked request", requests)
	}

	expectRequestByID(mock, "request-1", "PENDING", 100)
	request, err := requestService.GetByID("request-1")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if request.ID != "request-1" {
		t.Errorf("GetByID() ID = %q, want %q", request.ID, "request-1")
	}

	request.Amount = 250
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(requestUpdate)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), uint(250), sqlmock.AnyArg(), "request-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := requestService.Save(request); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `requests` WHERE id = ?")).
		WithArgs("request-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := requestService.Delete("request-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestRequestServiceApprove(t *testing.T) {
	requestService, mock := newRequestService(t)

	expectRequestByID(mock, "request-1", "PENDING", 100)
	expectRequestUpdate(mock, "APPROVED")
	approved, err := requestService.Approve("request-1")
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	if approved.Status != model.RequestStatusApproved {
		t.Errorf("Approve() status = %q, want %q", approved.Status, model.RequestStatusApproved)
	}

	expectRequestByID(mock, "request-1", "APPROVED", 100)
	if _, err := requestService.Approve("request-1"); err == nil || err.Error() != "request is already approved" {
		t.Errorf("second Approve() error = %v, want already-approved error", err)
	}

	mock.ExpectQuery(regexp.QuoteMeta(requestSelectByID)).
		WithArgs("missing", 1).
		WillReturnRows(sqlmock.NewRows(requestColumns))
	if _, err := requestService.Approve("missing"); err == nil {
		t.Error("Approve() for missing request succeeded, want repository error")
	}
}

func TestRequestServiceReject(t *testing.T) {
	requestService, mock := newRequestService(t)

	expectRequestByID(mock, "request-1", "PENDING", 100)
	expectRequestUpdate(mock, "REJECTED")
	rejected, err := requestService.Reject("request-1")
	if err != nil {
		t.Fatalf("Reject() error = %v", err)
	}
	if rejected.Status != model.RequestStatusRejected {
		t.Errorf("Reject() status = %q, want %q", rejected.Status, model.RequestStatusRejected)
	}

	mock.ExpectQuery(regexp.QuoteMeta(requestSelectByID)).
		WithArgs("missing", 1).
		WillReturnRows(sqlmock.NewRows(requestColumns))
	if _, err := requestService.Reject("missing"); err == nil {
		t.Error("Reject() for missing request succeeded, want repository error")
	}
}

func TestRequestServiceCreateRepositoryError(t *testing.T) {
	requestService, mock := newRequestService(t)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
		WillReturnError(errors.New("database insert failed"))
	mock.ExpectRollback()

	_, err := requestService.Create(&model.RequestDTO{
		WorkflowID:  "workflow-1",
		CurrentStep: 1,
		Amount:      100,
	})
	if err == nil || err.Error() != "database insert failed" {
		t.Fatalf("Create() error = %v, want database insert error", err)
	}
}
