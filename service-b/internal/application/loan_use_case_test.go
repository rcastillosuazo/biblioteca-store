package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

type mockLoanRepository struct {
	saveErr           error
	findByIDResult    *domain.Loan
	findByIDErr      error
	findActiveResult  []domain.Loan
	findActiveTotal  int
	findActiveErr    error
	findHistoryResult []domain.Loan
	findHistoryTotal int
	findHistoryErr   error
	deleteErr        error

	savedLoans         []*domain.Loan
	findByIDCalls      []string
	findActiveCalls    []findActiveCall
	findHistoryCalls   []findHistoryCall
	deletedIDs         []string
}

type findActiveCall struct {
	userID string
	page   int
	limit  int
}

type findHistoryCall struct {
	userID string
	page   int
	limit  int
}

func (m *mockLoanRepository) Save(ctx context.Context, loan *domain.Loan) error {
	m.savedLoans = append(m.savedLoans, loan)
	if m.saveErr != nil {
		return m.saveErr
	}
	if loan.ID == "" {
		loan.ID = "generated-uuid"
	}
	return nil
}

func (m *mockLoanRepository) Delete(ctx context.Context, id string) error {
	m.deletedIDs = append(m.deletedIDs, id)
	return m.deleteErr
}

func (m *mockLoanRepository) FindByID(ctx context.Context, id string) (*domain.Loan, error) {
	m.findByIDCalls = append(m.findByIDCalls, id)
	return m.findByIDResult, m.findByIDErr
}

func (m *mockLoanRepository) FindActiveByUserID(ctx context.Context, userID string, page, limit int) ([]domain.Loan, int, error) {
	m.findActiveCalls = append(m.findActiveCalls, findActiveCall{userID, page, limit})
	return m.findActiveResult, m.findActiveTotal, m.findActiveErr
}

func (m *mockLoanRepository) FindHistoryByUserID(ctx context.Context, userID string, page, limit int) ([]domain.Loan, int, error) {
	m.findHistoryCalls = append(m.findHistoryCalls, findHistoryCall{userID, page, limit})
	return m.findHistoryResult, m.findHistoryTotal, m.findHistoryErr
}

type mockBookValidator struct {
	validateResult *domain.BookValidationResult
	validateErr   error
	decrementErr  error
	incrementErr  error

	validateCalls   []string
	decrementCalls []string
	incrementCalls []string
}

func (m *mockBookValidator) Validate(ctx context.Context, bookID string, token string) (*domain.BookValidationResult, error) {
	m.validateCalls = append(m.validateCalls, bookID)
	return m.validateResult, m.validateErr
}

func (m *mockBookValidator) DecrementCopies(ctx context.Context, bookID string, token string) error {
	m.decrementCalls = append(m.decrementCalls, bookID)
	return m.decrementErr
}

func (m *mockBookValidator) IncrementCopies(ctx context.Context, bookID string, token string) error {
	m.incrementCalls = append(m.incrementCalls, bookID)
	return m.incrementErr
}

func TestRegisterLoan_Success(t *testing.T) {
	mockRepo := &mockLoanRepository{}
	mockValidator := &mockBookValidator{
		validateResult: &domain.BookValidationResult{AvailableCopies: 5},
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	loan, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
		Token:  "test-token",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan == nil {
		t.Fatal("expected loan, got nil")
	}
	if loan.UserID != "user-123" {
		t.Errorf("expected UserID 'user-123', got '%s'", loan.UserID)
	}
	if loan.BookID != "book-456" {
		t.Errorf("expected BookID 'book-456', got '%s'", loan.BookID)
	}
	if loan.Status != domain.LoanStatusActive {
		t.Errorf("expected status ACTIVE, got '%s'", loan.Status)
	}
	if len(mockRepo.savedLoans) != 1 {
		t.Errorf("expected 1 save call, got %d", len(mockRepo.savedLoans))
	}
	if len(mockValidator.validateCalls) != 1 {
		t.Errorf("expected 1 validate call, got %d", len(mockValidator.validateCalls))
	}
	if len(mockValidator.decrementCalls) != 1 {
		t.Errorf("expected 1 decrement call, got %d", len(mockValidator.decrementCalls))
	}
	if mockValidator.decrementCalls[0] != "book-456" {
		t.Errorf("expected decrement called with 'book-456', got '%s'", mockValidator.decrementCalls[0])
	}
}

func TestRegisterLoan_BookNotExists(t *testing.T) {
	mockRepo := &mockLoanRepository{}
	mockValidator := &mockBookValidator{
		validateErr: errors.New("connection refused"),
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
		Token:  "test-token",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
		t.Errorf("expected error '%v', got '%v'", mockValidator.validateErr, err)
	}
	if len(mockRepo.savedLoans) != 0 {
		t.Errorf("expected 0 save calls, got %d", len(mockRepo.savedLoans))
	}
}

func TestRegisterLoan_NoCopiesAvailable(t *testing.T) {
	mockRepo := &mockLoanRepository{}
	mockValidator := &mockBookValidator{
		validateResult: &domain.BookValidationResult{AvailableCopies: 0},
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
		Token:  "test-token",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrNoCopiesAvailable) {
		t.Errorf("expected ErrNoCopiesAvailable, got '%v'", err)
	}
	if len(mockRepo.savedLoans) != 0 {
		t.Errorf("expected 0 save calls, got %d", len(mockRepo.savedLoans))
	}
}

func TestRegisterLoan_DecrementFailsBeforeSave(t *testing.T) {
	mockRepo := &mockLoanRepository{}
	mockValidator := &mockBookValidator{
		validateResult: &domain.BookValidationResult{AvailableCopies: 5},
		decrementErr:   errors.New("service unavailable"),
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
		Token:  "test-token",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if len(mockRepo.savedLoans) != 0 {
		t.Errorf("expected 0 save calls, got %d", len(mockRepo.savedLoans))
	}
	if len(mockValidator.incrementCalls) != 0 {
		t.Errorf("expected 0 increment calls (no compensation needed), got %d", len(mockValidator.incrementCalls))
	}
}

func TestRegisterLoan_SaveFailsAfterDecrement(t *testing.T) {
	mockRepo := &mockLoanRepository{
		saveErr: errors.New("database error"),
	}
	mockValidator := &mockBookValidator{
		validateResult: &domain.BookValidationResult{AvailableCopies: 5},
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
		Token:  "test-token",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, mockRepo.saveErr) {
		t.Errorf("expected save error, got '%v'", err)
	}
	if len(mockValidator.decrementCalls) != 1 {
		t.Errorf("expected 1 decrement call, got %d", len(mockValidator.decrementCalls))
	}
	if len(mockValidator.incrementCalls) != 1 {
		t.Errorf("expected 1 increment call (compensation), got %d", len(mockValidator.incrementCalls))
	}
	if mockValidator.incrementCalls[0] != "book-456" {
		t.Errorf("expected increment called with 'book-456', got '%s'", mockValidator.incrementCalls[0])
	}
}

func TestRegisterLoan_CompensationFailsIncrement(t *testing.T) {
	mockRepo := &mockLoanRepository{
		saveErr: errors.New("database error"),
	}
	mockValidator := &mockBookValidator{
		validateResult: &domain.BookValidationResult{AvailableCopies: 5},
		incrementErr:   errors.New("increment failed"),
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.RegisterLoan(context.Background(), RegisterLoanInput{
		UserID: "user-123",
		BookID: "book-456",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, mockRepo.saveErr) {
		t.Errorf("expected save error, got '%v'", err)
	}
	if len(mockValidator.incrementCalls) != 1 {
		t.Errorf("expected 1 increment call (compensation attempted), got %d", len(mockValidator.incrementCalls))
	}
}

func TestReturnLoan_Success(t *testing.T) {
	now := time.Now()
	existingLoan := &domain.Loan{
		ID:         "loan-123",
		UserID:     "user-123",
		BookID:     "book-456",
		Status:     domain.LoanStatusActive,
		BorrowedAt: now,
	}

	mockRepo := &mockLoanRepository{
		findByIDResult: existingLoan,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	loan, err := useCase.ReturnLoan(context.Background(), "loan-123")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan.Status != domain.LoanStatusReturned {
		t.Errorf("expected status RETURNED, got '%s'", loan.Status)
	}
	if loan.ReturnedAt == nil {
		t.Error("expected ReturnedAt to be set")
	}
	if len(mockValidator.incrementCalls) != 1 {
		t.Errorf("expected 1 increment call, got %d", len(mockValidator.incrementCalls))
	}
	if mockValidator.incrementCalls[0] != "book-456" {
		t.Errorf("expected increment called with 'book-456', got '%s'", mockValidator.incrementCalls[0])
	}
}

func TestReturnLoan_NotFound(t *testing.T) {
	mockRepo := &mockLoanRepository{
		findByIDResult: nil,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.ReturnLoan(context.Background(), "loan-999")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrLoanNotFound) {
		t.Errorf("expected ErrLoanNotFound, got '%v'", err)
	}
}

func TestReturnLoan_AlreadyReturned(t *testing.T) {
	now := time.Now()
	existingLoan := &domain.Loan{
		ID:          "loan-123",
		UserID:      "user-123",
		BookID:      "book-456",
		Status:      domain.LoanStatusReturned,
		BorrowedAt:  now,
		ReturnedAt:  &now,
	}

	mockRepo := &mockLoanRepository{
		findByIDResult: existingLoan,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.ReturnLoan(context.Background(), "loan-123")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrLoanAlreadyReturned) {
		t.Errorf("expected ErrLoanAlreadyReturned, got '%v'", err)
	}
	if len(mockValidator.incrementCalls) != 0 {
		t.Errorf("expected 0 increment calls (already returned), got %d", len(mockValidator.incrementCalls))
	}
}

func TestReturnLoan_IncrementFails(t *testing.T) {
	now := time.Now()
	existingLoan := &domain.Loan{
		ID:         "loan-123",
		UserID:     "user-123",
		BookID:     "book-456",
		Status:     domain.LoanStatusActive,
		BorrowedAt: now,
	}

	mockRepo := &mockLoanRepository{
		findByIDResult: existingLoan,
	}
	mockValidator := &mockBookValidator{
		incrementErr: errors.New("service unavailable"),
	}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	_, err := useCase.ReturnLoan(context.Background(), "loan-123")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, mockValidator.incrementErr) {
		t.Errorf("expected increment error, got '%v'", err)
	}
}

func TestListActiveLoans(t *testing.T) {
	now := time.Now()
	mockRepo := &mockLoanRepository{
		findActiveResult: []domain.Loan{
			{ID: "loan-1", Status: domain.LoanStatusActive, BorrowedAt: now},
			{ID: "loan-2", Status: domain.LoanStatusActive, BorrowedAt: now},
		},
		findActiveTotal: 2,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	result, err := useCase.ListActiveLoans(context.Background(), "user-123", 1, 20)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result.Loans) != 2 {
		t.Errorf("expected 2 loans, got %d", len(result.Loans))
	}
	if result.Total != 2 {
		t.Errorf("expected total 2, got %d", result.Total)
	}
	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
	if result.Limit != 20 {
		t.Errorf("expected limit 20, got %d", result.Limit)
	}
}

func TestListActiveLoans_PaginationDefaults(t *testing.T) {
	mockRepo := &mockLoanRepository{
		findActiveResult: []domain.Loan{},
		findActiveTotal:  0,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	result, err := useCase.ListActiveLoans(context.Background(), "user-123", 0, 0)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Page != 1 {
		t.Errorf("expected page 1 (default), got %d", result.Page)
	}
	if result.Limit != 20 {
		t.Errorf("expected limit 20 (default), got %d", result.Limit)
	}
	if len(mockRepo.findActiveCalls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mockRepo.findActiveCalls))
	}
	call := mockRepo.findActiveCalls[0]
	if call.page != 1 || call.limit != 20 {
		t.Errorf("expected call with page=1, limit=20, got page=%d, limit=%d", call.page, call.limit)
	}
}

func TestListActiveLoans_PaginationLimitCapped(t *testing.T) {
	mockRepo := &mockLoanRepository{
		findActiveResult: []domain.Loan{},
		findActiveTotal:  0,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	result, err := useCase.ListActiveLoans(context.Background(), "user-123", 1, 500)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Limit != 20 {
		t.Errorf("expected limit capped at 20, got %d", result.Limit)
	}
	call := mockRepo.findActiveCalls[0]
	if call.limit != 20 {
		t.Errorf("expected call with limit=20, got limit=%d", call.limit)
	}
}

func TestListLoanHistory(t *testing.T) {
	now := time.Now()
	mockRepo := &mockLoanRepository{
		findHistoryResult: []domain.Loan{
			{ID: "loan-1", Status: domain.LoanStatusReturned, BorrowedAt: now, ReturnedAt: &now},
			{ID: "loan-2", Status: domain.LoanStatusReturned, BorrowedAt: now, ReturnedAt: &now},
		},
		findHistoryTotal: 2,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	result, err := useCase.ListLoanHistory(context.Background(), "user-123", 1, 20)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result.Loans) != 2 {
		t.Errorf("expected 2 loans, got %d", len(result.Loans))
	}
	if result.Total != 2 {
		t.Errorf("expected total 2, got %d", result.Total)
	}
}

func TestListLoanHistory_PaginationDefaults(t *testing.T) {
	mockRepo := &mockLoanRepository{
		findHistoryResult: []domain.Loan{},
		findHistoryTotal:  0,
	}
	mockValidator := &mockBookValidator{}

	useCase := NewLoanUseCase(mockRepo, mockValidator)

	result, err := useCase.ListLoanHistory(context.Background(), "user-123", 0, 0)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Page != 1 {
		t.Errorf("expected page 1 (default), got %d", result.Page)
	}
	if result.Limit != 20 {
		t.Errorf("expected limit 20 (default), got %d", result.Limit)
	}
}