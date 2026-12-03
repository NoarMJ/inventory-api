package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStockRepository struct {
	db *pgxpool.Pool
}

func NewPostgresStockRepository(db *pgxpool.Pool) *PostgresStockRepository {
	return &PostgresStockRepository{
		db: db,
	}
}

// Compile-time check: this repository must implement StockRepository.
var _ StockRepository = (*PostgresStockRepository)(nil)

func (r *PostgresStockRepository) AdjustStock(
	ctx context.Context,
	productID int64,
	quantityChange int,
	movementType model.MovementType,
	reason string,
	reference *string,
) (model.StockMovement, error) {

	if productID <= 0 || quantityChange == 0 {
		return model.StockMovement{}, ErrInvalidStockMovement
	}

	switch movementType {
	case model.MovementInitial,
		model.MovementStockIn,
		model.MovementStockOut,
		model.MovementAdjustment:
		// Supported movement type.
	default:
		return model.StockMovement{}, ErrInvalidStockMovement
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.StockMovement{}, fmt.Errorf("begin stock transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Lock the product row until this transaction finishes.
	var previousQuantity int

	err = tx.QueryRow(ctx, `
		SELECT quantity
		FROM products
		WHERE id = $1
		FOR UPDATE
	`, productID).Scan(&previousQuantity)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.StockMovement{}, ErrNotFound
		}

		return model.StockMovement{}, fmt.Errorf("get product stock: %w", err)
	}

	newQuantity := previousQuantity + quantityChange

	if newQuantity < 0 {
		return model.StockMovement{}, ErrInsufficientStock
	}

	// Update the current product balance.
	_, err = tx.Exec(ctx, `
		UPDATE products
		SET quantity = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, newQuantity, productID)

	if err != nil {
		return model.StockMovement{}, fmt.Errorf("update product stock: %w", err)
	}

	// Record the stock movement in the same transaction.
	var movement model.StockMovement
	var dbReference pgtype.Text

	err = tx.QueryRow(ctx, `
		INSERT INTO stock_movements (
			product_id,
			movement_type,
			quantity_change,
			previous_quantity,
			new_quantity,
			reason,
			reference
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING
			id,
			product_id,
			movement_type,
			quantity_change,
			previous_quantity,
			new_quantity,
			reason,
			reference,
			created_at
	`,
		productID,
		movementType,
		quantityChange,
		previousQuantity,
		newQuantity,
		reason,
		reference,
	).Scan(
		&movement.ID,
		&movement.ProductID,
		&movement.MovementType,
		&movement.QuantityChange,
		&movement.PreviousQuantity,
		&movement.NewQuantity,
		&movement.Reason,
		&dbReference,
		&movement.CreatedAt,
	)

	if err != nil {
		return model.StockMovement{}, fmt.Errorf("record stock movement: %w", err)
	}

	if dbReference.Valid {
		movement.Reference = &dbReference.String
	}

	// Both database operations succeed together.
	if err := tx.Commit(ctx); err != nil {
		return model.StockMovement{}, fmt.Errorf("commit stock transaction: %w", err)
	}

	return movement, nil
}

func (r *PostgresStockRepository) GetMovementsByProductID(
	ctx context.Context,
	productID int64,
) ([]model.StockMovement, error) {

	if productID <= 0 {
		return nil, ErrInvalidStockMovement
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			product_id,
			movement_type,
			quantity_change,
			previous_quantity,
			new_quantity,
			reason,
			reference,
			created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC
	`, productID)

	if err != nil {
		return nil, fmt.Errorf("get stock movements: %w", err)
	}
	defer rows.Close()

	movements := make([]model.StockMovement, 0)

	for rows.Next() {
		var movement model.StockMovement
		var dbReference pgtype.Text

		err := rows.Scan(
			&movement.ID,
			&movement.ProductID,
			&movement.MovementType,
			&movement.QuantityChange,
			&movement.PreviousQuantity,
			&movement.NewQuantity,
			&movement.Reason,
			&dbReference,
			&movement.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan stock movement: %w", err)
		}

		if dbReference.Valid {
			movement.Reference = &dbReference.String
		}

		movements = append(movements, movement)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stock movements: %w", err)
	}

	return movements, nil
}
