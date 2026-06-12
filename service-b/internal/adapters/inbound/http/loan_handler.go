package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/grupo-mariposa/service-b/internal/application"
)

type LoanHandler struct {
	loanUseCase *application.LoanUseCase
}

func NewLoanHandler(loanUseCase *application.LoanUseCase) *LoanHandler {
	return &LoanHandler{loanUseCase: loanUseCase}
}

func (h *LoanHandler) RegisterLoan(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	token := ExtractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		writeError(w, http.StatusUnauthorized, "Missing authorization token")
		return
	}

	var req struct {
		BookID string `json:"bookId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.BookID == "" {
		writeError(w, http.StatusUnprocessableEntity, "bookId is required")
		return
	}

	loan, err := h.loanUseCase.RegisterLoan(r.Context(), application.RegisterLoanInput{
		UserID: userID,
		BookID: req.BookID,
		Token:  token,
	})
	if err != nil {
		switch err {
		case application.ErrBookNotExists:
			writeError(w, http.StatusUnprocessableEntity, "Book does not exist")
		case application.ErrNoCopiesAvailable:
			writeError(w, http.StatusUnprocessableEntity, "No copies available")
		default:
			writeError(w, http.StatusInternalServerError, "Failed to register loan")
		}
		return
	}

	writeJSON(w, http.StatusCreated, loan)
}

func (h *LoanHandler) ReturnLoan(w http.ResponseWriter, r *http.Request) {
	_, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	token := ExtractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		writeError(w, http.StatusUnauthorized, "Missing authorization token")
		return
	}

	loanID := chi.URLParam(r, "id")
	if loanID == "" {
		writeError(w, http.StatusBadRequest, "Loan ID is required")
		return
	}

	loan, err := h.loanUseCase.ReturnLoan(r.Context(), loanID, token)
	if err != nil {
		switch err {
		case application.ErrLoanNotFound:
			writeError(w, http.StatusNotFound, "Loan not found")
		case application.ErrLoanAlreadyReturned:
			writeError(w, http.StatusUnprocessableEntity, "Loan already returned")
		default:
			writeError(w, http.StatusInternalServerError, "Failed to return loan")
		}
		return
	}

	writeJSON(w, http.StatusOK, loan)
}

func (h *LoanHandler) ListActiveLoans(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}
	page, limit := parsePagination(r)

	result, err := h.loanUseCase.ListActiveLoans(r.Context(), userID, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list active loans")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *LoanHandler) ListLoanHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}
	page, limit := parsePagination(r)

	result, err := h.loanUseCase.ListLoanHistory(r.Context(), userID, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list loan history")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func parsePagination(r *http.Request) (int, int) {
	page := 1
	limit := 20

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	return page, limit
}
