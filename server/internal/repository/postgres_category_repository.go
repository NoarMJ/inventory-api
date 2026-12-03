package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCategoryRepository struct {
	db *pgxpool.Pool
}

func NewPostgresCategoryRepository(db *pgxpool.Pool) *PostgresCategoryRepository {
	return &PostgresCategoryRepository{
		db: db,
	}
}

// Create creates a new category.
func (r *PostgresCategoryRepository) Create(
	ctx context.Context,
	category model.Category,
) (model.Category, error) {

	query := `
        INSERT INTO categories (name, description)
        VALUES ($1, $2)
        RETURNING id, name, description
    `

	var createdCategory model.Category

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
	).Scan(
		&createdCategory.ID,
		&createdCategory.Name,
		&createdCategory.Description,
	)

	if err != nil {
		return model.Category{}, fmt.Errorf("create category: %w", err)
	}

	return createdCategory, nil
}

// GetAll retrieves all categories.
func (r *PostgresCategoryRepository) GetAll(
	ctx context.Context,
) ([]model.Category, error) {

	query := `
        SELECT id, name, description
        FROM categories
        ORDER BY name ASC
    `

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	defer rows.Close()

	categories := make([]model.Category, 0)

	for rows.Next() {
		var category model.Category

		if err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
		); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}

	return categories, nil
}

// GetByID retrieves one category.
func (r *PostgresCategoryRepository) GetByID(
	ctx context.Context,
	id int64,
) (model.Category, error) {

	query := `
        SELECT id, name, description
        FROM categories
        WHERE id = $1
    `

	var category model.Category

	err := r.db.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Category{}, ErrNotFound
	}

	if err != nil {
		return model.Category{}, fmt.Errorf("get category by ID: %w", err)
	}

	return category, nil
}

// Update updates an existing category.
func (r *PostgresCategoryRepository) Update(
	ctx context.Context,
	id int64,
	category model.Category,
) (model.Category, error) {

	query := `
        UPDATE categories
        SET
            name = $1,
            description = $2,
            updated_at = NOW()
        WHERE id = $3
        RETURNING id, name, description
    `

	var updatedCategory model.Category

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
		id,
	).Scan(
		&updatedCategory.ID,
		&updatedCategory.Name,
		&updatedCategory.Description,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Category{}, ErrNotFound
	}

	if err != nil {
		return model.Category{}, fmt.Errorf("update category: %w", err)
	}

	return updatedCategory, nil
}

// Delete removes a category.
func (r *PostgresCategoryRepository) Delete(
	ctx context.Context,
	id int64,
) error {

	query := `
        DELETE FROM categories
        WHERE id = $1
    `

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
