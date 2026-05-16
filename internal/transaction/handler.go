package transaction

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	transactions []Transaction
	nextID       int
}

func NewHandler() *Handler {
	return &Handler{
		transactions: []Transaction{
			{
				ID:          1,
				Title:       "Salary",
				Amount:      1000000,
				Type:        Income,
				CategoryID:  1,
				Description: "Monthly salary",
			},
			{
				ID:          2,
				Title:       "Rent",
				Amount:      130000,
				Type:        Expense,
				CategoryID:  2,
				Description: "Apartment rent",
			},
		},
		nextID: 3,
	}
}

func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.transactions)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
	}

	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
	}

	if req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "amount must be positive")
	}

	if req.Type != Income && req.Type != Expense {
		writeError(w, http.StatusBadRequest, "invalid transaction type")
	}

	tx := Transaction{
		ID:          h.nextID,
		Title:       req.Title,
		Amount:      req.Amount,
		Type:        req.Type,
		CategoryID:  req.CategoryID,
		Description: req.Description,
	}

	h.transactions = append(h.transactions, tx)
	h.nextID++

	writeJSON(w, http.StatusCreated, tx)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
