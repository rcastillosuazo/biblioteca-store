package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

type AuthHTTPValidator struct {
	serviceAURL string
	client      *http.Client
}

func NewAuthHTTPValidator(serviceAURL string, client *http.Client) *AuthHTTPValidator {
	return &AuthHTTPValidator{
		serviceAURL: serviceAURL,
		client:      client,
	}
}

func (v *AuthHTTPValidator) ValidateToken(ctx context.Context, token string) (*domain.AuthValidationResult, error) {
	url := fmt.Sprintf("%s/internal/auth/validate", v.serviceAURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create auth validation request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth validation request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read auth validation response: %w", err)
	}

	var result domain.AuthValidationResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse auth validation response: %w", err)
	}

	return &result, nil
}


