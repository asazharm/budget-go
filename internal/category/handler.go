package category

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

func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetCategories(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, categories)
}

func (h *Handler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id")
	}

	ctg, err := h.service.GetCategoryByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrorCategoryNotFound) {
			response.Error(w, http.StatusNotFound, "category not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "itnernal server error")
		return
	}

	response.JSON(w, http.StatusOK, ctg)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req CreateCategoryRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctg, err := h.service.CreateCategory(r.Context(), req)
	if err != nil {
		if errors.Is(err, ErrorNameRequired) || errors.Is(err, ErrorInvalidType) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, ctg)
}

// func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
// 	id, err := getIDFromRequest(r)
// 	if err != nil {
// 		response.Error(w, http.StatusBadRequest, "invalid category id")
// 	}
// 	var req UpdateCategoryRequest

// 	err = json.NewDecoder(r.Body).Decode(&req)
// 	if err != nil {
// 		response.Error(w, http.StatusBadRequest, "invalid request body")
// 	}

// 	ctg, err := h.service.UpdateCategory(id, req)
// 	if err != nil {
// 		if errors.Is(err, ErrorCategoryNotFound) {
// 			response.Error(w, http.StatusNotFound, "category not found")
// 			return
// 		}

// 		if errors.Is(err, ErrorNameRequired) || errors.Is(err, ErrorInvalidType) {
// 			response.Error(w, http.StatusBadRequest, err.Error())
// 			return
// 		}

// 		response.Error(w, http.StatusInternalServerError, "internal server error")
// 		return
// 	}

// 	response.JSON(w, http.StatusOK, ctg)
// }

// func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
// 	id, err := getIDFromRequest(r)
// 	if err != nil {
// 		response.Error(w, http.StatusBadRequest, "invalid category id")
// 	}

// 	err = h.service.DeleteCategory(id)
// 	if err != nil {
// 		if errors.Is(err, ErrorCategoryNotFound) {
// 			response.Error(w, http.StatusNotFound, err.Error())
// 			return
// 		}

// 		response.Error(w, http.StatusInternalServerError, "internal server error")
// 		return
// 	}
// 	w.WriteHeader(http.StatusNoContent)
// }

func getIDFromRequest(r *http.Request) (int, error) {
	idParam := r.PathValue("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return 0, err
	}

	return id, nil
}
