package service

import (
	"context"
	"errors"
	"strings"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
)

var ErrInvalidCategory = errors.New("invalid category")

type CategoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		repo: repo,
	}
}

// Create creates a category after validation.
func (s *CategoryService) Create(
	ctx context.Context,
	category model.Category,
) (model.Category, error) {

	category.Name = strings.TrimSpace(category.Name)
	category.Description = strings.TrimSpace(category.Description)

	if category.Name == "" || len(category.Name) > 100 {
		return model.Category{}, ErrInvalidCategory
	}

	return s.repo.Create(ctx, category)
}

// GetAll retrieves all categories.
func (s *CategoryService) GetAll(
	ctx context.Context,
) ([]model.Category, error) {
	return s.repo.GetAll(ctx)
}

// GetByID retrieves a category by ID.
func (s *CategoryService) GetByID(
	ctx context.Context,
	id int64,
) (model.Category, error) {

	if id <= 0 {
		return model.Category{}, ErrInvalidCategory
	}

	return s.repo.GetByID(ctx, id)
}

// Update validates and updates a category.
func (s *CategoryService) Update(
	ctx context.Context,
	id int64,
	category model.Category,
) (model.Category, error) {

	category.Name = strings.TrimSpace(category.Name)
	category.Description = strings.TrimSpace(category.Description)

	if id <= 0 || category.Name == "" || len(category.Name) > 100 {
		return model.Category{}, ErrInvalidCategory
	}

	return s.repo.Update(ctx, id, category)
}

// Delete removes a category.
func (s *CategoryService) Delete(
	ctx context.Context,
	id int64,
) error {

	if id <= 0 {
		return ErrInvalidCategory
	}

	return s.repo.Delete(ctx, id)
}
