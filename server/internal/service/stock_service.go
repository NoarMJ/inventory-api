package service

import (
	"context"
	"errors"
	"strings"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
)

var ErrInvalidStockOperation = errors.New("invalid stock operation")

type StockService struct {
	repo repository.StockRepository
}

func NewStockService(repo repository.StockRepository) *StockService {
	return &StockService{
		repo: repo,
	}
}

func (s *StockService) AddStock(
	ctx context.Context,
	productID int64,
	quantity int,
	reason string,
	reference *string,
) (model.StockMovement, error) {
	if productID <= 0 || quantity <= 0 {
		return model.StockMovement{}, ErrInvalidStockOperation
	}

	return s.adjustStock(
		ctx,
		productID,
		quantity,
		model.MovementStockIn,
		reason,
		reference,
	)
}

func (s *StockService) RemoveStock(
	ctx context.Context,
	productID int64,
	quantity int,
	reason string,
	reference *string,
) (model.StockMovement, error) {
	if productID <= 0 || quantity <= 0 {
		return model.StockMovement{}, ErrInvalidStockOperation
	}

	return s.adjustStock(
		ctx,
		productID,
		-quantity,
		model.MovementStockOut,
		reason,
		reference,
	)
}

// AdjustStock accepts a signed quantity change.
// Positive values increase stock; negative values decrease it.
func (s *StockService) AdjustStock(
	ctx context.Context,
	productID int64,
	quantityChange int,
	reason string,
	reference *string,
) (model.StockMovement, error) {
	if productID <= 0 || quantityChange == 0 {
		return model.StockMovement{}, ErrInvalidStockOperation
	}

	return s.adjustStock(
		ctx,
		productID,
		quantityChange,
		model.MovementAdjustment,
		reason,
		reference,
	)
}

func (s *StockService) GetMovementHistory(
	ctx context.Context,
	productID int64,
) ([]model.StockMovement, error) {
	if productID <= 0 {
		return nil, ErrInvalidStockOperation
	}

	return s.repo.GetMovementsByProductID(ctx, productID)
}

func (s *StockService) adjustStock(
	ctx context.Context,
	productID int64,
	quantityChange int,
	movementType model.MovementType,
	reason string,
	reference *string,
) (model.StockMovement, error) {
	reason = strings.TrimSpace(reason)

	if reason == "" {
		return model.StockMovement{}, ErrInvalidStockOperation
	}

	if reference != nil {
		trimmedReference := strings.TrimSpace(*reference)

		if trimmedReference == "" {
			reference = nil
		} else {
			reference = &trimmedReference
		}
	}

	return s.repo.AdjustStock(
		ctx,
		productID,
		quantityChange,
		movementType,
		reason,
		reference,
	)
}
