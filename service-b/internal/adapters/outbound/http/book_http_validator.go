package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

var ErrBookNotFound = errors.New("book not found")

type BookHTTPValidator struct {
	serviceAURL string
	client      *http.Client
}

func NewBookHTTPValidator(serviceAURL string, client *http.Client) *BookHTTPValidator {
	return &BookHTTPValidator{
		serviceAURL: serviceAURL,
		client:      client,
	}
}

func (v *BookHTTPValidator) Validate(ctx context.Context, bookID string, token string) (*domain.BookValidationResult, error) {
	url := fmt.Sprintf("%s/internal/books/%s/validate", v.serviceAURL, bookID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create validate book request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("validate book request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return &domain.BookValidationResult{Exists: false, AvailableCopies: 0}, nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("validate book failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read validate book response: %w", err)
	}

	var result struct {
		Exists          bool `json:"exists"`
		AvailableCopies int  `json:"availableCopies"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse validate book response: %w", err)
	}
	return &domain.BookValidationResult{Exists: true, AvailableCopies: result.AvailableCopies}, nil
}

func (v *BookHTTPValidator) DecrementCopies(ctx context.Context, bookID string, token string) error {
	url := fmt.Sprintf("%s/internal/books/%s/decrement", v.serviceAURL, bookID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, nil)
	if err != nil {
		return fmt.Errorf("create decrement request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("decrement copies request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrBookNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("decrement copies failed with status %d", resp.StatusCode)
	}

	return nil
}

func (v *BookHTTPValidator) IncrementCopies(ctx context.Context, bookID string, token string) error {
	url := fmt.Sprintf("%s/internal/books/%s/increment", v.serviceAURL, bookID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, nil)
	if err != nil {
		return fmt.Errorf("create increment request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("increment copies request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("increment copies failed with status %d", resp.StatusCode)
	}

	return nil
}
