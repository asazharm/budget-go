package category

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
    mux.HandleFunc("GET /categories", handler.GetCategories)
    mux.HandleFunc("GET /categories/{id}", handler.GetCategoryByID)
    mux.HandleFunc("POST /categories", handler.CreateCategory)
    // mux.HandleFunc("PATCH /categories/{id}", handler.UpdateCategory)
    // mux.HandleFunc("DELETE /categories/{id}", handler.DeleteCategory)

}