package domain

import (
	"context"
	"time"
)

type LoanStatus string

const (
	LoanStatusActive   LoanStatus = "ACTIVE"
	LoanStatusReturned LoanStatus = "RETURNED"
)

type Loan struct {
	ID          string     `json:"id"`
	UserID      string     `json:"userId"`
	BookID      string     `json:"bookId"`
	Status      LoanStatus `json:"status"`
	BorrowedAt  time.Time  `json:"borrowedAt"`
	ReturnedAt  *time.Time `json:"returnedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type LoanRepository interface {
	Save(ctx context.Context, loan *Loan) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*Loan, error)
	FindActiveByUserID(ctx context.Context, userID string, page, limit int) ([]Loan, int, error)
	FindHistoryByUserID(ctx context.Context, userID string, page, limit int) ([]Loan, int, error)
}
