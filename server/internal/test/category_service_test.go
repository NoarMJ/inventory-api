package test

import (
	"context"
	"testing"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/service"
)

type mockCategoryRepository struct {
	createdCategory model.Category
	createCalled    bool
}

func (m *mockCategoryRepository) Create(
	_ context.Context,
	category model.Category,
) (model.Category, error) {
	m.createCalled = true
	m.createdCategory = category
	return category, nil
}

func (m *mockCategoryRepository) GetAll(
	_ context.Context,
) ([]model.Category, error) {
	return []model.Category{}, nil
}

func (m *mockCategoryRepository) GetByID(
	_ context.Context,
	_ int64,
) (model.Category, error) {
	return model.Category{}, nil
}

func (m *mockCategoryRepository) Update(
	_ context.Context,
	_ int64,
	category model.Category,
) (model.Category, error) {
	return category, nil
}

func (m *mockCategoryRepository) Delete(
	_ context.Context,
	_ int64,
) error {
	return nil
}

func TestCategoryServiceCreate(t *testing.T) {
	repo := &mockCategoryRepository{}
	categoryService := service.NewCategoryService(repo)

	category := model.Category{
		Name:        " Electronics ",
		Description: " Electronic products ",
	}

	createdCategory, err := categoryService.Create(
		context.Background(),
		category,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if createdCategory.Name != "Electronics" {
		t.Errorf("expected trimmed name, got %q", createdCategory.Name)
	}

	if createdCategory.Description != "Electronic products" {
		t.Errorf("expected trimmed description, got %q", createdCategory.Description)
	}

	if !repo.createCalled {
		t.Error("expected repository Create to be called")
	}
}

func TestCategoryServiceCreateInvalidName(t *testing.T) {
	repo := &mockCategoryRepository{}
	categoryService := service.NewCategoryService(repo)

	category := model.Category{
		Name: "   ",
	}

	_, err := categoryService.Create(
		context.Background(),
		category,
	)

	if err != service.ErrInvalidCategory {
		t.Errorf("expected service.ErrInvalidCategory, got %v", err)
	}

	if repo.createCalled {
		t.Error("repository should not be called for invalid category")
	}
}

func TestCategoryServiceGetByIDInvalidID(t *testing.T) {
	repo := &mockCategoryRepository{}
	categoryService := service.NewCategoryService(repo)

	_, err := categoryService.GetByID(context.Background(), 0)

	if err != service.ErrInvalidCategory {
		t.Errorf("expected service.ErrInvalidCategory, got %v", err)
	}
}

func TestCategoryServiceDeleteInvalidID(t *testing.T) {
	repo := &mockCategoryRepository{}
	categoryService := service.NewCategoryService(repo)

	err := categoryService.Delete(context.Background(), -1)

	if err != service.ErrInvalidCategory {
		t.Errorf("expected service.ErrInvalidCategory, got %v", err)
	}
}
