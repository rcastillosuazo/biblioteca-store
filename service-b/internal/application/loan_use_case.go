package application

import (
	"context"
	"errors"
	"time"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

var (
	ErrBookNotExists      = errors.New("book does not exist")
	ErrNoCopiesAvailable  = errors.New("no copies available")
	ErrLoanNotFound       = errors.New("loan not found")
	ErrLoanAlreadyReturned = errors.New("loan already returned")
	ErrBookNotFound        = errors.New("book not found")
)

type LoanUseCase struct {
	loanRepo      domain.LoanRepository
	bookValidator domain.BookValidator
}

func NewLoanUseCase(loanRepo domain.LoanRepository, bookValidator domain.BookValidator) *LoanUseCase {
	return &LoanUseCase{loanRepo: loanRepo, bookValidator: bookValidator}
}

type RegisterLoanInput struct {
	UserID string
	BookID string
	Token  string
}

func (uc *LoanUseCase) RegisterLoan(ctx context.Context, input RegisterLoanInput) (*domain.Loan, error) {
	result, err := uc.bookValidator.Validate(ctx, input.BookID, input.Token)
	if err != nil {
		return nil, err
	}
	if !result.Exists {
		return nil, ErrBookNotExists
	}
	if result.AvailableCopies <= 0 {
		return nil, ErrNoCopiesAvailable
	}

	if err := uc.bookValidator.DecrementCopies(ctx, input.BookID, input.Token); err != nil {
		if errors.Is(err, ErrBookNotFound) {
			return nil, ErrBookNotExists
		}
		return nil, err
	}

	loan := &domain.Loan{
		UserID:     input.UserID,
		BookID:     input.BookID,
		Status:     domain.LoanStatusActive,
		BorrowedAt: time.Now(),
		CreatedAt:  time.Now(),
	}

	if err := uc.loanRepo.Save(ctx, loan); err != nil {
		uc.bookValidator.IncrementCopies(ctx, input.BookID, input.Token)
		return nil, err
	}

	return loan, nil
}

func (uc *LoanUseCase) ReturnLoan(ctx context.Context, loanID string, token string) (*domain.Loan, error) {
	loan, err := uc.loanRepo.FindByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, ErrLoanNotFound
	}
	if loan.Status == domain.LoanStatusReturned {
		return nil, ErrLoanAlreadyReturned
	}

	now := time.Now()
	loan.Status = domain.LoanStatusReturned
	loan.ReturnedAt = &now

	if err := uc.loanRepo.Save(ctx, loan); err != nil {
		return nil, err
	}

	if err := uc.bookValidator.IncrementCopies(ctx, loan.BookID, token); err != nil {
		return nil, err
	}

	return loan, nil
}

type LoanListResult struct {
	Loans []domain.Loan `json:"loans"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

func (uc *LoanUseCase) ListActiveLoans(ctx context.Context, userID string, page, limit int) (*LoanListResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	loans, total, err := uc.loanRepo.FindActiveByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}
	return &LoanListResult{Loans: loans, Total: total, Page: page, Limit: limit}, nil
}

func (uc *LoanUseCase) ListLoanHistory(ctx context.Context, userID string, page, limit int) (*LoanListResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	loans, total, err := uc.loanRepo.FindHistoryByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}
	return &LoanListResult{Loans: loans, Total: total, Page: page, Limit: limit}, nil
}
