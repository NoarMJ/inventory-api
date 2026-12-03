package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/go-chi/chi/v5"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/service"
)

// maxRequestBodyBytes limits JSON request bodies to 1 MB.
// A product is a few hundred bytes, so this is generous.
const maxRequestBodyBytes = 1 << 20

// decodeProduct reads a JSON product from the request body.
// If it fails, it writes the error response itself and returns false,
// so the caller only needs to `return`.
func decodeProduct(w http.ResponseWriter, r *http.Request) (model.Product, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		if _, isTooLarge := errors.AsType[*http.MaxBytesError](err); isTooLarge {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return model.Product{}, false
		}

		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return model.Product{}, false
	}

	return product, true
}

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{service: productService}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	product, ok := decodeProduct(w, r)
	if !ok {
		return
	}

	createdProduct, err := h.service.Create(r.Context(), product)
	if err != nil {
		if errors.Is(err, service.ErrInvalidProduct) {
			http.Error(w, "Product name, price or quantity is invalid", http.StatusBadRequest)
			return
		}

		slog.Error("create product failed", "err", err)
		http.Error(w, "Unable to create product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdProduct); err != nil {
		slog.Error("encode create product response failed", "err", err)
	}
}

func (h *ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll(r.Context())
	if err != nil {
		slog.Error("get products failed", "err", err)
		http.Error(w, "Unable to retrieve products", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(products); err != nil {
		slog.Error("encode get products response failed", "err", err)
	}
}

func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}

		slog.Error("get product by ID failed", "id", id, "err", err)
		http.Error(w, "Unable to retrieve product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(product); err != nil {
		slog.Error("encode get product response failed", "id", id, "err", err)
	}
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, ok := decodeProduct(w, r)
	if !ok {
		return
	}

	updatedProduct, err := h.service.Update(r.Context(), id, product)

	if err != nil {
		if errors.Is(err, service.ErrInvalidProduct) {
			http.Error(w, "Invalid product details", http.StatusBadRequest)
			return
		}

		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}

		slog.Error("update product failed", "id", id, "err", err)
		http.Error(w, "Unable to update product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(updatedProduct); err != nil {
		slog.Error("encode update product response failed", "id", id, "err", err)
	}
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	err = h.service.Delete(r.Context(), id)

	if err != nil {
		if errors.Is(err, service.ErrInvalidProduct) {
			http.Error(w, "Invalid product ID", http.StatusBadRequest)
			return
		}

		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}

		if errors.Is(err, repository.ErrProductHasHistory) {
			http.Error(w, "This product has stock history and cannot be deleted", http.StatusConflict)
			return
		}

		slog.Error("delete product failed", "id", id, "err", err)
		http.Error(w, "Unable to delete product", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
