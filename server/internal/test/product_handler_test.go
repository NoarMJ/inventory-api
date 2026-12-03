package test

import (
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

// Must match maxRequestBodyBytes in handler/product_handler.go.
const productBodyLimit = 1 << 20

// newProductRouter wires the real handler and service to the memory repository.
func newProductRouter() http.Handler {
	h := handler.NewProductHandler(service.NewProductService(repository.NewMemoryProductRepository()))

	r := chi.NewRouter()
	r.Post("/api/products", h.CreateProduct)
	return r
}

// JSON decoding is private to the handler, so it is tested by sending
// real requests to CreateProduct.
func TestCreateProductRequestBody(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid JSON", `{"name":"Pen","priceMinor":150,"quantity":10}`, http.StatusCreated},
		{"invalid JSON", `{"name":`, http.StatusBadRequest},
		{"body too large", `{"name":"` + strings.Repeat("a", productBodyLimit+1) + `"}`, http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/products", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			newProductRouter().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var created model.Product
				if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
					t.Fatalf("invalid JSON response: %v", err)
				}
				if created.Name != "Pen" {
					t.Errorf("name = %q, want %q", created.Name, "Pen")
				}
			}
		})
	}
}
