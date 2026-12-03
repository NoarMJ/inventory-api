package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/service"
	"github.com/go-chi/chi/v5"
)

type CategoryHandler struct {
	service *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		service: categoryService,
	}
}

// CreateCategory handles category creation.
func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category model.Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	createdCategory, err := h.service.Create(r.Context(), category)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCategory) {
			http.Error(w, "Invalid category details", http.StatusBadRequest)
			return
		}

		http.Error(w, "Unable to create category", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdCategory); err != nil {
		return
	}
}

// GetCategories retrieves all categories.
func (h *CategoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetAll(r.Context())

	if err != nil {
		http.Error(w, "Unable to retrieve categories", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(categories); err != nil {
		return
	}
}

// GetCategoryByID retrieves one category.
func (h *CategoryHandler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	category, err := h.service.GetByID(r.Context(), id)

	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Category not found", http.StatusNotFound)
			return
		}

		if errors.Is(err, service.ErrInvalidCategory) {
			http.Error(w, "Invalid category ID", http.StatusBadRequest)
			return
		}

		http.Error(w, "Unable to retrieve category", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(category); err != nil {
		return
	}
}

// UpdateCategory updates a category.
func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	var category model.Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	updatedCategory, err := h.service.Update(r.Context(), id, category)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCategory) {
			http.Error(w, "Invalid category details", http.StatusBadRequest)
			return
		}

		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Category not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Unable to update category", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(updatedCategory); err != nil {
		return
	}
}

// DeleteCategory removes a category.
func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	err = h.service.Delete(r.Context(), id)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCategory) {
			http.Error(w, "Invalid category ID", http.StatusBadRequest)
			return
		}

		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Category not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Unable to delete category", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
