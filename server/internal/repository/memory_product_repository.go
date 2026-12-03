package repository

import (
	"context"
	"sort"
	"sync"

	"github.com/NoarMJ/inventory-api/internal/model"
)

// Fails the build if this type stops matching the ProductRepository interface.
var _ ProductRepository = (*MemoryProductRepository)(nil)

type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[int64]model.Product
	nextID   int64
}

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: make(map[int64]model.Product),
		nextID:   1,
	}
}

func (r *MemoryProductRepository) Create(_ context.Context, product model.Product) (model.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	product.ID = r.nextID
	r.nextID++

	r.products[product.ID] = product

	return product, nil
}

func (r *MemoryProductRepository) GetAll(_ context.Context) ([]model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]model.Product, 0, len(r.products))

	for _, product := range r.products {
		products = append(products, product)
	}

	sort.Slice(products, func(i, j int) bool {
		return products[i].ID < products[j].ID
	})

	return products, nil
}

func (r *MemoryProductRepository) GetByID(
	_ context.Context,
	id int64,
) (model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return model.Product{}, ErrNotFound
	}

	return product, nil
}

func (r *MemoryProductRepository) Update(
	_ context.Context,
	id int64,
	product model.Product,
) (model.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.products[id]
	if !exists {
		return model.Product{}, ErrNotFound
	}

	product.ID = id
	// Keep the current stock: quantity only changes through stock movements.
	product.Quantity = existing.Quantity
	r.products[id] = product

	return product, nil
}

func (r *MemoryProductRepository) Delete(
	_ context.Context,
	id int64,
) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return ErrNotFound
	}

	delete(r.products, id)

	return nil
}
