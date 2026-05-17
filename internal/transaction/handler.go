package transaction

import (
	"budget-app-api-fs/internal/response"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	transactions := h.service.GetTransactions()

	response.JSON(w, http.StatusOK, transactions)
}

func (h *Handler) GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid transaction id")
	}

	tx, err := h.service.GetTransactionByID(id)
	if err != nil {
		if errors.Is(err, ErrorTransactionNotFound) {
			response.Error(w, http.StatusNotFound, "transaction not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, tx)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tx, err := h.service.CreateTransaction(req)

	if err != nil {
		if errors.Is(err, ErrTitleRequired) ||
			errors.Is(err, ErrAmountMustPositive) ||
			errors.Is(err, ErrInvalidType) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, tx)
}

func (h *Handler) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	var req UpdateTransactionRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
	}

	tx, err := h.service.UpdateTransaction(id, req)
	if err != nil {
		if errors.Is(err, ErrorTransactionNotFound) {
			response.Error(w, http.StatusNotFound, "transaction not found ")
			return
		}

		if errors.Is(err, ErrTitleRequired) ||
			errors.Is(err, ErrAmountMustPositive) ||
			errors.Is(err, ErrInvalidType) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, tx)
}

func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	err = h.service.DeleteTransaction(id)
	if err != nil {
		if errors.Is(err, ErrorTransactionNotFound) {
			response.Error(w, http.StatusNotFound, "transaction not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func getIDFromRequest(r *http.Request) (int, error) {
	idParam := r.PathValue("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return 0, err
	}

	return id, nil
}
