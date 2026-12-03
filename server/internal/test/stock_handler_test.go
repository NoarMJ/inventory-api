package test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NoarMJ/inventory-api/internal/handler"
	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/service"
	"github.com/go-chi/chi/v5"
)

// fakeStockRepo returns err if set, otherwise a movement built from the input.
type fakeStockRepo struct {
	err error
}

func (f fakeStockRepo) AdjustStock(_ context.Context, productID int64, change int, movementType model.MovementType, reason string, reference *string) (model.StockMovement, error) {
	if f.err != nil {
		return model.StockMovement{}, f.err
	}
	return model.StockMovement{
		ID:               1,
		ProductID:        productID,
		MovementType:     movementType,
		QuantityChange:   change,
		PreviousQuantity: 20,
		NewQuantity:      20 + change,
		Reason:           reason,
		Reference:        reference,
	}, nil
}

func (f fakeStockRepo) GetMovementsByProductID(_ context.Context, _ int64) ([]model.StockMovement, error) {
	return nil, f.err
}

// newStockRouter wires the real handler and service to the fake repository.
func newStockRouter(repoErr error) http.Handler {
	h := handler.NewStockHandler(service.NewStockService(fakeStockRepo{err: repoErr}))

	r := chi.NewRouter()
	r.Post("/api/products/{id}/stock/in", h.StockIn)
	r.Post("/api/products/{id}/stock/out", h.StockOut)
	r.Post("/api/products/{id}/stock/adjust", h.AdjustStock)
	r.Get("/api/products/{id}/stock/movements", h.GetMovements)
	return r
}

func TestStockHandlerStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		repoErr    error
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"stock in", nil, "POST", "/api/products/2/stock/in", `{"quantity":10,"reason":"Delivery"}`, 201},
		{"stock out", nil, "POST", "/api/products/2/stock/out", `{"quantity":3,"reason":"Sold"}`, 201},
		{"adjust down", nil, "POST", "/api/products/2/stock/adjust", `{"quantityChange":-2,"reason":"Damaged"}`, 201},
		{"history", nil, "GET", "/api/products/2/stock/movements", ``, 200},

		{"zero quantity", nil, "POST", "/api/products/2/stock/in", `{"quantity":0,"reason":"x"}`, 400},
		{"negative quantity", nil, "POST", "/api/products/2/stock/in", `{"quantity":-5,"reason":"x"}`, 400},
		{"missing reason", nil, "POST", "/api/products/2/stock/in", `{"quantity":5}`, 400},
		{"adjust by zero", nil, "POST", "/api/products/2/stock/adjust", `{"quantityChange":0,"reason":"x"}`, 400},
		{"bad JSON", nil, "POST", "/api/products/2/stock/in", `{"quantity":`, 400},
		{"bad product ID", nil, "POST", "/api/products/abc/stock/in", `{"quantity":5,"reason":"x"}`, 400},

		{"product not found", repository.ErrNotFound, "POST", "/api/products/99/stock/in", `{"quantity":5,"reason":"x"}`, 404},
		{"not enough stock", repository.ErrInsufficientStock, "POST", "/api/products/2/stock/out", `{"quantity":500,"reason":"x"}`, 409},
		{"database failure", context.DeadlineExceeded, "POST", "/api/products/2/stock/in", `{"quantity":5,"reason":"x"}`, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			newStockRouter(tt.repoErr).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestStockOutSendsNegativeChange(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/products/2/stock/out", strings.NewReader(`{"quantity":3,"reason":"Sold"}`))
	rec := httptest.NewRecorder()

	newStockRouter(nil).ServeHTTP(rec, req)

	var movement model.StockMovement
	if err := json.Unmarshal(rec.Body.Bytes(), &movement); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if movement.QuantityChange != -3 || movement.MovementType != model.MovementStockOut {
		t.Errorf("got change %d type %q, want -3 stock_out", movement.QuantityChange, movement.MovementType)
	}
}

func TestGetMovementsEmptyIsArray(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/products/2/stock/movements", nil)
	rec := httptest.NewRecorder()

	newStockRouter(nil).ServeHTTP(rec, req)

	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("body = %s, want []", body)
	}
}
