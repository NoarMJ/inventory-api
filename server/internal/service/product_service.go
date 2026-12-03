package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
)

var ErrInvalidProduct = errors.New("invalid product")

// maxNameLength must match VARCHAR(150) in migrations/00001_create_products.sql.
const maxNameLength = 150

// validateProduct cleans up and checks a product before it is saved.
// It takes a pointer so the trimmed name is kept in the caller's product.
func validateProduct(product *model.Product) error {
	product.Name = strings.TrimSpace(product.Name)

	if product.Name == "" || utf8.RuneCountInString(product.Name) > maxNameLength {
		return ErrInvalidProduct
	}

	if product.PriceMinor <= 0 || product.Quantity < 0 {
		return ErrInvalidProduct
	}

	return nil
}

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

func (s *ProductService) Create(ctx context.Context, product model.Product) (model.Product, error) {
	if err := validateProduct(&product); err != nil {
		return model.Product{}, err
	}

	return s.repo.Create(ctx, product)
}

func (s *ProductService) GetAll(ctx context.Context) ([]model.Product, error) {
	return s.repo.GetAll(ctx)
}

func (s *ProductService) GetByID(
	ctx context.Context,
	id int64,
) (model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) Update(
	ctx context.Context,
	id int64,
	product model.Product,
) (model.Product, error) {
	if id <= 0 {
		return model.Product{}, ErrInvalidProduct
	}

	if err := validateProduct(&product); err != nil {
		return model.Product{}, err
	}

	return s.repo.Update(ctx, id, product)
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidProduct
	}

	return s.repo.Delete(ctx, id)
}
