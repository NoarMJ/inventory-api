package test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/service"
)

// Validation is private to the service, so it is tested through Create,
// which runs the validation before saving.
func TestProductServiceCreateValidation(t *testing.T) {
	tests := []struct {
		name     string
		product  model.Product
		wantErr  bool
		wantName string
	}{
		{"valid product", model.Product{Name: "Pen", PriceMinor: 150, Quantity: 10}, false, "Pen"},
		{"name is trimmed", model.Product{Name: "  Pen  ", PriceMinor: 150}, false, "Pen"},
		{"zero quantity is allowed", model.Product{Name: "Pen", PriceMinor: 150, Quantity: 0}, false, "Pen"},
		{"empty name", model.Product{Name: "", PriceMinor: 150}, true, ""},
		{"whitespace-only name", model.Product{Name: "   ", PriceMinor: 150}, true, ""},
		{"name at limit (150)", model.Product{Name: strings.Repeat("a", 150), PriceMinor: 1}, false, strings.Repeat("a", 150)},
		{"name over limit (151)", model.Product{Name: strings.Repeat("a", 151), PriceMinor: 1}, true, ""},
		{"150 accented chars is allowed", model.Product{Name: strings.Repeat("é", 150), PriceMinor: 1}, false, strings.Repeat("é", 150)},
		{"zero price", model.Product{Name: "Pen", PriceMinor: 0}, true, ""},
		{"negative price", model.Product{Name: "Pen", PriceMinor: -5}, true, ""},
		{"negative quantity", model.Product{Name: "Pen", PriceMinor: 150, Quantity: -1}, true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			productService := service.NewProductService(repository.NewMemoryProductRepository())

			created, err := productService.Create(context.Background(), tt.product)

			if tt.wantErr {
				if !errors.Is(err, service.ErrInvalidProduct) {
					t.Fatalf("expected ErrInvalidProduct, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if created.Name != tt.wantName {
				t.Errorf("name = %q, want %q", created.Name, tt.wantName)
			}
		})
	}
}
