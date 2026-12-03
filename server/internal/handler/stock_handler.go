package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/service"
	"github.com/go-chi/chi/v5"
)

type StockHandler struct {
	service *service.StockService
}

func NewStockHandler(stockService *service.StockService) *StockHandler {
	return &StockHandler{service: stockService}
}

// Body for stock in / stock out: quantity is always positive.
type stockChangeRequest struct {
	Quantity  int     `json:"quantity"`
	Reason    string  `json:"reason"`
	Reference *string `json:"reference"`
}

// Body for adjustments: quantityChange can be positive or negative.
type stockAdjustRequest struct {
	QuantityChange int     `json:"quantityChange"`
	Reason         string  `json:"reason"`
	Reference      *string `json:"reference"`
}

// StockIn handles POST /api/products/{id}/stock/in
func (h *StockHandler) StockIn(w http.ResponseWriter, r *http.Request) {
	productID, ok := parseProductID(w, r)
	if !ok {
		return
	}

	var req stockChangeRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}

	movement, err := h.service.AddStock(r.Context(), productID, req.Quantity, req.Reason, req.Reference)
	if err != nil {
		writeStockError(w, err, productID)
		return
	}

	writeJSON(w, http.StatusCreated, movement)
}

// StockOut handles POST /api/products/{id}/stock/out
func (h *StockHandler) StockOut(w http.ResponseWriter, r *http.Request) {
	productID, ok := parseProductID(w, r)
	if !ok {
		return
	}

	var req stockChangeRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}

	movement, err := h.service.RemoveStock(r.Context(), productID, req.Quantity, req.Reason, req.Reference)
	if err != nil {
		writeStockError(w, err, productID)
		return
	}

	writeJSON(w, http.StatusCreated, movement)
}

// AdjustStock handles POST /api/products/{id}/stock/adjust
func (h *StockHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	productID, ok := parseProductID(w, r)
	if !ok {
		return
	}

	var req stockAdjustRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}

	movement, err := h.service.AdjustStock(r.Context(), productID, req.QuantityChange, req.Reason, req.Reference)
	if err != nil {
		writeStockError(w, err, productID)
		return
	}

	writeJSON(w, http.StatusCreated, movement)
}

// GetMovements handles GET /api/products/{id}/stock/movements
func (h *StockHandler) GetMovements(w http.ResponseWriter, r *http.Request) {
	productID, ok := parseProductID(w, r)
	if !ok {
		return
	}

	movements, err := h.service.GetMovementHistory(r.Context(), productID)
	if err != nil {
		writeStockError(w, err, productID)
		return
	}

	// Ensure an empty history is sent as [] rather than null.
	if movements == nil {
		movements = []model.StockMovement{}
	}

	writeJSON(w, http.StatusOK, movements)
}

// writeStockError maps stock errors to HTTP status codes.
func writeStockError(w http.ResponseWriter, err error, productID int64) {
	switch {
	case errors.Is(err, service.ErrInvalidStockOperation),
		errors.Is(err, repository.ErrInvalidStockMovement):
		http.Error(w, "Invalid stock request: quantity and reason are required", http.StatusBadRequest)

	case errors.Is(err, repository.ErrNotFound):
		http.Error(w, "Product not found", http.StatusNotFound)

	case errors.Is(err, repository.ErrInsufficientStock):
		http.Error(w, "Not enough stock for this change", http.StatusConflict)

	default:
		slog.Error("stock operation failed", "productId", productID, "err", err)
		http.Error(w, "Unable to process stock request", http.StatusInternalServerError)
	}
}

// parseProductID reads {id} from the URL. On failure it writes a 400 and returns false.
func parseProductID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// decodeJSONBody reads a JSON body (max 1 MB) into dst.
// On failure it writes the error response and returns false.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if _, isTooLarge := errors.AsType[*http.MaxBytesError](err); isTooLarge {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return false
		}
		http.Error(w, "Invalid JSON request body", http.StatusBadRequest)
		return false
	}
	return true
}

// writeJSON sends data as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("encode response failed", "err", err)
	}
}
