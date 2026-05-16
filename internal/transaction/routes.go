package transaction

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("GET /transactions", handler.GetTransactions)
	mux.HandleFunc("POST /transactions", handler.CreateTransaction)
}
