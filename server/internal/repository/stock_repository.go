package repository

import (
	"context"
	"errors"

	"github.com/NoarMJ/inventory-api/internal/model"
)

var (
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrInvalidStockMovement = errors.New("invalid stock movement")
)

type StockRepository interface {
	AdjustStock(
		ctx context.Context,
		productID int64,
		quantityChange int,
		movementType model.MovementType,
		reason string,
		reference *string,
	) (model.StockMovement, error)

	GetMovementsByProductID(
		ctx context.Context,
		productID int64,
	) ([]model.StockMovement, error)
}
