package repository

import (
	"context"

	"github.com/NoarMJ/inventory-api/internal/model"
)

type CategoryRepository interface {
	Create(ctx context.Context, category model.Category) (model.Category, error)
	GetAll(ctx context.Context) ([]model.Category, error)
	GetByID(ctx context.Context, id int64) (model.Category, error)
	Update(ctx context.Context, id int64, category model.Category) (model.Category, error)
	Delete(ctx context.Context, id int64) error
}
