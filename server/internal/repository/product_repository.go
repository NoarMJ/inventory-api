package repository

import (
	"context"
	"errors"
	"github.com/NoarMJ/inventory-api/internal/model"
)

var ErrNotFound = errors.New("product not found")

// ErrProductHasHistory is returned when deleting a product that has stock movements.
var ErrProductHasHistory = errors.New("product has stock history")

type ProductRepository interface {
	Create(ctx context.Context, product model.Product) (model.Product, error)

	GetAll(ctx context.Context) ([]model.Product, error)

	GetByID(ctx context.Context, id int64) (model.Product, error)

	Update(ctx context.Context, id int64, product model.Product) (model.Product, error)

	Delete(ctx context.Context, id int64) error
}
