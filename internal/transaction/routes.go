package transaction

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("GET /transactions", handler.GetTransactions)
	mux.HandleFunc("GET /transactions/{id}", handler.GetTransactionByID)
	mux.HandleFunc("POST /transactions", handler.CreateTransaction)
	mux.HandleFunc("PATCH /transactions/{id}", handler.UpdateTransaction)
	mux.HandleFunc("DELETE /transactions/{id}", handler.DeleteTransaction)
}
