package service_test

import (
	"errors"
	"regexp"
	"sync"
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
	return newRequestServiceWithMatcher(t, sqlmock.QueryMatcherRegexp)
}

func newRequestServiceWithMatcher(t *testing.T, matcher sqlmock.QueryMatcher) (*service.RequestService, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(matcher))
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

	return service.NewRequestService(repository.NewRequestRepository(db), repository.NewWorkflowStepRepository(db)), mock
}

func expectRequestByID(mock sqlmock.Sqlmock, id, status string, amount int64) *sqlmock.ExpectedQuery {
	return expectRequestByIDAtStep(mock, id, status, amount, 1)
}

func expectRequestByIDAtStep(mock sqlmock.Sqlmock, id, status string, amount int64, currentStep uint) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(requestSelectByID)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows(requestColumns).AddRow(
			id,
			"workflow-1",
			currentStep,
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

func TestRequestServiceCreateAdvancesWorkflowLevels(t *testing.T) {
	type stepRow struct {
		level      uint
		conditions string
	}
	type testCase struct {
		name       string
		amount     uint
		steps      []stepRow
		wantStep   uint
		wantStatus model.RequestStatus
	}
	steps := []stepRow{
		{3, `{"min_amount":300}`},
		{1, `{"min_amount":100}`},
		{2, `{"min_amount":200}`},
	}
	tests := []testCase{
		{name: "single step auto-approved", amount: 100, steps: []stepRow{{1, `{}`}}, wantStep: 1, wantStatus: model.RequestStatusApproved},
		{name: "single step below threshold stays pending", amount: 100, steps: []stepRow{{1, `{"min_amount":1000}`}}, wantStep: 1, wantStatus: model.RequestStatusPending},
		{name: "single step equal to threshold auto-approves", amount: 100, steps: []stepRow{{1, `{"min_amount":100}`}}, wantStep: 1, wantStatus: model.RequestStatusApproved},
		{name: "missing final threshold auto-approves", amount: 100, steps: []stepRow{{1, `{"min_amount":100}`}, {2, `{}`}}, wantStep: 2, wantStatus: model.RequestStatusApproved},
		{name: "missing final threshold auto-approves above previous threshold", amount: 201, steps: []stepRow{{1, `{"min_amount":100}`}, {2, `{}`}}, wantStep: 2, wantStatus: model.RequestStatusApproved},
		{name: "below first threshold", amount: 99, steps: steps, wantStep: 1, wantStatus: model.RequestStatusPending},
		{name: "equal to first threshold", amount: 100, steps: steps, wantStep: 2, wantStatus: model.RequestStatusPending},
		{name: "above first threshold", amount: 101, steps: steps, wantStep: 2, wantStatus: model.RequestStatusPending},
		{name: "equal to second threshold", amount: 200, steps: steps, wantStep: 3, wantStatus: model.RequestStatusPending},
		{name: "highest level below its threshold", amount: 201, steps: steps, wantStep: 3, wantStatus: model.RequestStatusPending},
		{name: "equal to highest threshold", amount: 300, steps: steps, wantStep: 3, wantStatus: model.RequestStatusApproved},
		{name: "above highest threshold", amount: 301, steps: steps, wantStep: 3, wantStatus: model.RequestStatusApproved},
	}
	largeAmount := uint64(9007199254740993)
	if uint64(uint(largeAmount)) == largeAmount {
		tests = append(tests, testCase{
			name: "large amount above threshold", amount: uint(largeAmount),
			steps:      []stepRow{{1, `{"min_amount":9007199254740992}`}, {2, `{"min_amount":9007199254740992}`}},
			wantStep:   2,
			wantStatus: model.RequestStatusApproved,
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestService, mock := newRequestService(t)
			rows := sqlmock.NewRows([]string{"id", "workflow_id", "level", "actor", "conditions"})
			for _, step := range tt.steps {
				rows.AddRow("step", "workflow-1", step.level, "actor", step.conditions)
			}
			mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`workflow_id` = ?")).
				WithArgs("workflow-1").
				WillReturnRows(rows)
			mock.ExpectBegin()
			mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `requests`")).
				WithArgs(sqlmock.AnyArg(), "workflow-1", tt.wantStep, string(tt.wantStatus), tt.amount, sqlmock.AnyArg()).
				WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectCommit()

			request, err := requestService.Create(&model.RequestDTO{
				WorkflowID: "workflow-1", CurrentStep: 1, Amount: tt.amount,
			})
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if request == nil || request.CurrentStep != tt.wantStep || request.Status != tt.wantStatus {
				t.Errorf("Create() = %+v, want %s request at level %d", request, tt.wantStatus, tt.wantStep)
			}
		})
	}
}

func TestRequestServiceCreateMissingIntermediateThreshold(t *testing.T) {
	requestService, mock := newRequestService(t)
	rows := sqlmock.NewRows([]string{"id", "workflow_id", "level", "actor", "conditions"}).
		AddRow("step-1", "workflow-1", 1, "actor", `{}`).
		AddRow("step-2", "workflow-1", 2, "actor", `{}`)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`workflow_id` = ?")).
		WithArgs("workflow-1").
		WillReturnRows(rows)

	dto := &model.RequestDTO{WorkflowID: "workflow-1", CurrentStep: 1, Amount: 100}
	request, err := requestService.Create(dto)
	if err == nil || err.Error() != "workflow step 1 must have a numeric min_amount" || request != nil {
		t.Errorf("Create() = %+v, %v; want nil request and threshold error", request, err)
	}
	if dto.CurrentStep != 1 {
		t.Errorf("Create() changed DTO step to %d on error, want 1", dto.CurrentStep)
	}
}

func TestRequestServiceCreateInvalidFinalThreshold(t *testing.T) {
	for _, tt := range []struct {
		name       string
		conditions string
	}{
		{name: "non-numeric", conditions: `{"min_amount":"200"}`},
		{name: "null", conditions: `{"min_amount":null}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requestService, mock := newRequestService(t)
			rows := sqlmock.NewRows([]string{"id", "workflow_id", "level", "actor", "conditions"}).
				AddRow("step-1", "workflow-1", 1, "actor", `{"min_amount":100}`).
				AddRow("step-2", "workflow-1", 2, "actor", tt.conditions)
			mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`workflow_id` = ?")).
				WithArgs("workflow-1").
				WillReturnRows(rows)

			dto := &model.RequestDTO{WorkflowID: "workflow-1", CurrentStep: 1, Amount: 201}
			request, err := requestService.Create(dto)
			if err == nil || err.Error() != "workflow step 2 must have a numeric min_amount" || request != nil {
				t.Errorf("Create() = %+v, %v; want nil request and threshold error", request, err)
			}
			if dto.CurrentStep != 1 {
				t.Errorf("Create() changed DTO step to %d on error, want 1", dto.CurrentStep)
			}
		})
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
	if _, err := requestService.Approve("request-1"); err == nil || err.Error() != "request is not pending" {
		t.Errorf("second Approve() error = %v, want not-pending error", err)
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
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `workflow_steps` WHERE `workflow_steps`.`workflow_id` = ?")).
		WithArgs("workflow-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "workflow_id", "level", "actor", "conditions"}))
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

func TestRequestServiceConcurrentApprove(t *testing.T) {
	requestService, mock := newRequestService(t)

	expectRequestByID(mock, "request-1", "PENDING", 100).WillDelayFor(50 * time.Millisecond)
	expectRequestUpdate(mock, "APPROVED")
	for i := 0; i < 4; i++ {
		expectRequestByID(mock, "request-1", "APPROVED", 100)
	}

	var ready, wg sync.WaitGroup
	results := make([]struct {
		err      error
		approved bool
	}, 5)
	ready.Add(len(results))
	wg.Add(len(results))
	start := make(chan struct{})

	for i := range results {
		go func(idx int) {
			defer wg.Done()
			ready.Done()
			<-start
			request, err := requestService.Approve("request-1")
			results[idx].err = err
			results[idx].approved = request != nil && request.Status == model.RequestStatusApproved
		}(i)
	}
	ready.Wait()
	close(start)
	wg.Wait()

	successes := 0
	for i, result := range results {
		if result.err == nil {
			successes++
			if !result.approved {
				t.Errorf("Approve() call %d succeeded without an approved request", i)
			}
		} else if result.err.Error() != "request is not pending" {
			t.Errorf("Approve() call %d error = %v, want not-pending error", i, result.err)
		}
	}
	if successes != 1 {
		t.Errorf("Concurrent Approve() had %d successful calls, want 1", successes)
	}
}

func TestRequestServiceConcurrentReject(t *testing.T) {
	requestService, mock := newRequestService(t)

	expectRequestByID(mock, "request-1", "PENDING", 100).WillDelayFor(50 * time.Millisecond)
	expectRequestUpdate(mock, "REJECTED")
	for i := 0; i < 4; i++ {
		expectRequestByID(mock, "request-1", "REJECTED", 100)
	}

	var ready, wg sync.WaitGroup
	results := make([]struct {
		err      error
		rejected bool
	}, 5)
	ready.Add(len(results))
	wg.Add(len(results))
	start := make(chan struct{})

	for i := range results {
		go func(idx int) {
			defer wg.Done()
			ready.Done()
			<-start
			request, err := requestService.Reject("request-1")
			results[idx].err = err
			results[idx].rejected = request != nil && request.Status == model.RequestStatusRejected
		}(i)
	}
	ready.Wait()
	close(start)
	wg.Wait()

	successes := 0
	for i, result := range results {
		if result.err == nil {
			successes++
			if !result.rejected {
				t.Errorf("Reject() call %d succeeded without a rejected request", i)
			}
		} else if result.err.Error() != "request is not pending" {
			t.Errorf("Reject() call %d error = %v, want not-pending error", i, result.err)
		}
	}
	if successes != 1 {
		t.Errorf("Concurrent Reject() had %d successful calls, want 1", successes)
	}
}

func TestRequestServiceConcurrentApproveAndReject(t *testing.T) {
	for _, tt := range []struct {
		name  string
		first model.RequestStatus
	}{
		{name: "approve wins", first: model.RequestStatusApproved},
		{name: "reject wins", first: model.RequestStatusRejected},
	} {
		t.Run(tt.name, func(t *testing.T) {
			firstQuery := make(chan struct{})
			var once sync.Once
			matcher := sqlmock.QueryMatcherFunc(func(expected, actual string) error {
				err := sqlmock.QueryMatcherRegexp.Match(expected, actual)
				if err == nil {
					once.Do(func() { close(firstQuery) })
				}
				return err
			})
			requestService, mock := newRequestServiceWithMatcher(t, matcher)
			expectRequestByID(mock, "request-1", "PENDING", 100).WillDelayFor(50 * time.Millisecond)
			expectRequestUpdate(mock, string(tt.first))
			for i := 0; i < 4; i++ {
				expectRequestByID(mock, "request-1", string(tt.first), 100)
			}

			type result struct {
				action  model.RequestStatus
				request *model.Request
				err     error
			}
			results := make(chan result, 5)
			run := func(action model.RequestStatus) {
				var request *model.Request
				var err error
				if action == model.RequestStatusApproved {
					request, err = requestService.Approve("request-1")
				} else {
					request, err = requestService.Reject("request-1")
				}
				results <- result{action: action, request: request, err: err}
			}

			go run(tt.first)
			select {
			case <-firstQuery:
			case <-time.After(5 * time.Second):
				t.Fatal("first operation did not reach the database")
			}

			var ready sync.WaitGroup
			ready.Add(4)
			start := make(chan struct{})
			for _, action := range []model.RequestStatus{
				model.RequestStatusApproved, model.RequestStatusRejected,
				model.RequestStatusApproved, model.RequestStatusRejected,
			} {
				go func(action model.RequestStatus) {
					ready.Done()
					<-start
					run(action)
				}(action)
			}
			ready.Wait()
			close(start)

			successes := 0
			for i := 0; i < 5; i++ {
				result := <-results
				if result.err == nil {
					successes++
					if result.action != tt.first || result.request == nil || result.request.Status != tt.first {
						t.Errorf("successful %s call returned %+v, want %s", result.action, result.request, tt.first)
					}
				} else if result.err.Error() != "request is not pending" || result.request != nil {
					t.Errorf("%s call returned request %+v, error %v; want nil and not-pending error", result.action, result.request, result.err)
				}
			}
			if successes != 1 {
				t.Errorf("concurrent Approve and Reject had %d successful calls, want 1", successes)
			}
		})
	}
}
