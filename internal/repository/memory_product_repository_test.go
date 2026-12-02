package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/NoarMJ/inventory-api/internal/model"
)

func TestMemoryProductRepositoryCreate(t *testing.T) {
	repo := NewMemoryProductRepository()

	product := model.Product{
		Name:        "Samsung TV",
		Description: "50-inch Smart TV",
		PriceMinor:  8500000,
		Quantity:    5,
	}

	created, err := repo.Create(context.Background(), product)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.ID != 1 {
		t.Errorf("expected ID 1, got %d", created.ID)
	}

	if created.Name != product.Name {
		t.Errorf("expected name %q, got %q", product.Name, created.Name)
	}
}

func TestMemoryProductRepositoryGetAll(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	_, _ = repo.Create(ctx, model.Product{Name: "Laptop"})
	_, _ = repo.Create(ctx, model.Product{Name: "Keyboard"})

	products, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(products))
	}

	if products[0].ID != 1 || products[1].ID != 2 {
		t.Errorf("expected products ordered by ID, got IDs %d and %d",
			products[0].ID, products[1].ID)
	}
}

func TestMemoryProductRepositoryGetByID(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Product{Name: "Mouse"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	found, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found.Name != "Mouse" {
		t.Errorf("expected Mouse, got %q", found.Name)
	}
}

func TestMemoryProductRepositoryGetByIDNotFound(t *testing.T) {
	repo := NewMemoryProductRepository()

	_, err := repo.GetByID(context.Background(), 999)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryProductRepositoryUpdate(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Product{Name: "Old Name"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	updated, err := repo.Update(ctx, created.ID, model.Product{Name: "New Name"})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updated.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, updated.ID)
	}

	if updated.Name != "New Name" {
		t.Errorf("expected New Name, got %q", updated.Name)
	}
}

func TestMemoryProductRepositoryUpdateNotFound(t *testing.T) {
	repo := NewMemoryProductRepository()

	_, err := repo.Update(
		context.Background(),
		999,
		model.Product{Name: "Unknown"},
	)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryProductRepositoryDelete(t *testing.T) {
	repo := NewMemoryProductRepository()
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Product{Name: "Monitor"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = repo.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after deletion, got %v", err)
	}
}

func TestMemoryProductRepositoryDeleteNotFound(t *testing.T) {
	repo := NewMemoryProductRepository()

	err := repo.Delete(context.Background(), 999)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
