package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

type PostgresLoanRepository struct {
	db *sql.DB
}

func NewPostgresLoanRepository(db *sql.DB) *PostgresLoanRepository {
	return &PostgresLoanRepository{db: db}
}

func (r *PostgresLoanRepository) Save(ctx context.Context, loan *domain.Loan) error {
	if loan.ID == "" {
		return r.insert(ctx, loan)
	}
	return r.update(ctx, loan)
}

func (r *PostgresLoanRepository) insert(ctx context.Context, loan *domain.Loan) error {
	query := `INSERT INTO loans (user_id, book_id, status, borrowed_at, created_at)
	          VALUES ($1, $2, $3, $4, $5)
	          RETURNING id, created_at`
	err := r.db.QueryRowContext(ctx, query, loan.UserID, loan.BookID, loan.Status, loan.BorrowedAt, time.Now()).
		Scan(&loan.ID, &loan.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert loan: %w", err)
	}
	return nil
}

func (r *PostgresLoanRepository) update(ctx context.Context, loan *domain.Loan) error {
	query := `UPDATE loans SET status=$1, returned_at=$2 WHERE id=$3`
	_, err := r.db.ExecContext(ctx, query, loan.Status, loan.ReturnedAt, loan.ID)
	if err != nil {
		return fmt.Errorf("update loan: %w", err)
	}
	return nil
}

func (r *PostgresLoanRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM loans WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete loan: %w", err)
	}
	return nil
}

func (r *PostgresLoanRepository) FindByID(ctx context.Context, id string) (*domain.Loan, error) {
	query := `SELECT id, user_id, book_id, status, borrowed_at, returned_at, created_at
	          FROM loans WHERE id=$1`
	loan := &domain.Loan{}
	var returnedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&loan.ID, &loan.UserID, &loan.BookID, &loan.Status,
		&loan.BorrowedAt, &returnedAt, &loan.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find loan by id: %w", err)
	}
	if returnedAt.Valid {
		loan.ReturnedAt = &returnedAt.Time
	}
	return loan, nil
}

func (r *PostgresLoanRepository) FindActiveByUserID(ctx context.Context, userID string, page, limit int) ([]domain.Loan, int, error) {
	offset := (page - 1) * limit

	var total int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM loans WHERE user_id=$1 AND status=$2`,
		userID, domain.LoanStatusActive).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count active loans: %w", err)
	}

	query := `SELECT id, user_id, book_id, status, borrowed_at, returned_at, created_at
	          FROM loans WHERE user_id=$1 AND status=$2
	          ORDER BY borrowed_at DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.QueryContext(ctx, query, userID, domain.LoanStatusActive, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("find active loans: %w", err)
	}
	defer rows.Close()

	loans, err := scanLoans(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("scan active loans: %w", err)
	}
	return loans, total, nil
}

func (r *PostgresLoanRepository) FindHistoryByUserID(ctx context.Context, userID string, page, limit int) ([]domain.Loan, int, error) {
	offset := (page - 1) * limit

	var total int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM loans WHERE user_id=$1 AND status=$2`,
		userID, domain.LoanStatusReturned).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count loan history: %w", err)
	}

	query := `SELECT id, user_id, book_id, status, borrowed_at, returned_at, created_at
	          FROM loans WHERE user_id=$1 AND status=$2
	          ORDER BY borrowed_at DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.QueryContext(ctx, query, userID, domain.LoanStatusReturned, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("find loan history: %w", err)
	}
	defer rows.Close()

	loans, err := scanLoans(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("scan loan history: %w", err)
	}
	return loans, total, nil
}

func scanLoans(rows *sql.Rows) ([]domain.Loan, error) {
	var loans []domain.Loan
	for rows.Next() {
		var l domain.Loan
		var returnedAt sql.NullTime
		if err := rows.Scan(&l.ID, &l.UserID, &l.BookID, &l.Status,
			&l.BorrowedAt, &returnedAt, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan loan row: %w", err)
		}
		if returnedAt.Valid {
			l.ReturnedAt = &returnedAt.Time
		}
		loans = append(loans, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate loan rows: %w", err)
	}
	return loans, nil
}
