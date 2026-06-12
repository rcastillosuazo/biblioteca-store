package domain

import "context"

type BookValidationResult struct {
	Exists           bool `json:"exists"`
	AvailableCopies  int  `json:"availableCopies"`
}

type BookValidator interface {
	Validate(ctx context.Context, bookID string, token string) (*BookValidationResult, error)
	DecrementCopies(ctx context.Context, bookID string, token string) error
	IncrementCopies(ctx context.Context, bookID string, token string) error
}

type AuthValidationResult struct {
	Valid  bool   `json:"valid"`
	UserID string `json:"userId"`
	Role   string `json:"role"`
}

type AuthValidator interface {
	ValidateToken(ctx context.Context, token string) (*AuthValidationResult, error)
}


