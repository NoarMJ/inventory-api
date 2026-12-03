package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres error code for a foreign key violation.
const pgForeignKeyViolation = "23503"

type PostgresProductRepository struct {
	db *pgxpool.Pool
}

func NewPostgresProductRepository(db *pgxpool.Pool) *PostgresProductRepository {
	return &PostgresProductRepository{
		db: db,
	}
}

func (r *PostgresProductRepository) Create(
	ctx context.Context,
	product model.Product,
) (model.Product, error) {
	query := `
		INSERT INTO products (name, description, price_minor, quantity)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		ctx,
		query,
		product.Name,
		product.Description,
		product.PriceMinor,
		product.Quantity,
	).Scan(&product.ID)

	if err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) GetAll(
	ctx context.Context,
) ([]model.Product, error) {
	query := `
		SELECT id, name, description, price_minor, quantity
		FROM products
		ORDER BY id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)

	for rows.Next() {
		var product model.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.PriceMinor,
			&product.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *PostgresProductRepository) GetByID(
	ctx context.Context,
	id int64,
) (model.Product, error) {
	query := `
		SELECT id, name, description, price_minor, quantity
		FROM products
		WHERE id = $1
	`

	var product model.Product

	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.PriceMinor,
		&product.Quantity,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}

	if err != nil {
		return model.Product{}, fmt.Errorf("get product by ID: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) Update(
	ctx context.Context,
	id int64,
	product model.Product,
) (model.Product, error) {
	// quantity is not updated here: stock changes go through stock movements.
	query := `
		UPDATE products
		SET
			name = $1,
			description = $2,
			price_minor = $3,
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, name, description, price_minor, quantity
	`

	var updatedProduct model.Product

	err := r.db.QueryRow(
		ctx,
		query,
		product.Name,
		product.Description,
		product.PriceMinor,
		id,
	).Scan(
		&updatedProduct.ID,
		&updatedProduct.Name,
		&updatedProduct.Description,
		&updatedProduct.PriceMinor,
		&updatedProduct.Quantity,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}

	if err != nil {
		return model.Product{}, fmt.Errorf("update product: %w", err)
	}

	return updatedProduct, nil
}

func (r *PostgresProductRepository) Delete(
	ctx context.Context,
	id int64,
) error {

	query := `
        DELETE FROM products
        WHERE id = $1
    `

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		// stock_movements references products with ON DELETE RESTRICT,
		// so Postgres refuses to delete a product that has stock history.
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == pgForeignKeyViolation {
			return ErrProductHasHistory
		}
		return fmt.Errorf("delete product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
