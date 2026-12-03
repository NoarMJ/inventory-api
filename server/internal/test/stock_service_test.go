package test

import (
	"context"
	"errors"
	"testing"

	"github.com/NoarMJ/inventory-api/internal/model"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/service"
)

type mockStockRepository struct {
	movement       model.StockMovement
	movements      []model.StockMovement
	err            error
	called         bool
	productID      int64
	quantityChange int
	movementType   model.MovementType
	reason         string
	reference      *string
}

func (m *mockStockRepository) AdjustStock(
	_ context.Context,
	productID int64,
	quantityChange int,
	movementType model.MovementType,
	reason string,
	reference *string,
) (model.StockMovement, error) {
	m.called = true
	m.productID = productID
	m.quantityChange = quantityChange
	m.movementType = movementType
	m.reason = reason
	m.reference = reference

	return m.movement, m.err
}

func (m *mockStockRepository) GetMovementsByProductID(
	_ context.Context,
	productID int64,
) ([]model.StockMovement, error) {
	m.called = true
	m.productID = productID

	return m.movements, m.err
}

var _ repository.StockRepository = (*mockStockRepository)(nil)

func TestStockServiceAddStock(t *testing.T) {
	repo := &mockStockRepository{}
	stockService := service.NewStockService(repo)

	_, err := stockService.AddStock(
		context.Background(),
		1,
		20,
		"  New delivery  ",
		nil,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !repo.called {
		t.Fatal("expected repository to be called")
	}

	if repo.quantityChange != 20 {
		t.Errorf("expected quantity change 20, got %d", repo.quantityChange)
	}

	if repo.movementType != model.MovementStockIn {
		t.Errorf("expected stock_in, got %q", repo.movementType)
	}

	if repo.reason != "New delivery" {
		t.Errorf("expected trimmed reason, got %q", repo.reason)
	}
}

func TestStockServiceRemoveStock(t *testing.T) {
	repo := &mockStockRepository{}
	stockService := service.NewStockService(repo)

	_, err := stockService.RemoveStock(
		context.Background(),
		1,
		5,
		"Customer purchase",
		nil,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.quantityChange != -5 {
		t.Errorf("expected quantity change -5, got %d", repo.quantityChange)
	}

	if repo.movementType != model.MovementStockOut {
		t.Errorf("expected stock_out, got %q", repo.movementType)
	}
}

func TestStockServiceAdjustStock(t *testing.T) {
	repo := &mockStockRepository{}
	stockService := service.NewStockService(repo)

	_, err := stockService.AdjustStock(
		context.Background(),
		1,
		-3,
		"Physical stock count correction",
		nil,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.quantityChange != -3 {
		t.Errorf("expected quantity change -3, got %d", repo.quantityChange)
	}

	if repo.movementType != model.MovementAdjustment {
		t.Errorf("expected adjustment, got %q", repo.movementType)
	}
}

func TestStockServiceRejectsInvalidOperations(t *testing.T) {
	tests := []struct {
		name      string
		productID int64
		quantity  int
	}{
		{"invalid product ID", 0, 5},
		{"negative product ID", -1, 5},
		{"zero quantity", 1, 0},
		{"negative quantity", 1, -5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &mockStockRepository{}
			stockService := service.NewStockService(repo)

			_, err := stockService.AddStock(
				context.Background(),
				test.productID,
				test.quantity,
				"Test",
				nil,
			)

			if !errors.Is(err, service.ErrInvalidStockOperation) {
				t.Errorf("expected service.ErrInvalidStockOperation, got %v", err)
			}

			if repo.called {
				t.Error("repository should not be called for invalid input")
			}
		})
	}
}

func TestStockServiceRejectsEmptyReason(t *testing.T) {
	repo := &mockStockRepository{}
	stockService := service.NewStockService(repo)

	_, err := stockService.AddStock(
		context.Background(),
		1,
		5,
		"   ",
		nil,
	)

	if !errors.Is(err, service.ErrInvalidStockOperation) {
		t.Errorf("expected service.ErrInvalidStockOperation, got %v", err)
	}

	if repo.called {
		t.Error("repository should not be called")
	}
}

func TestStockServiceGetMovementHistory(t *testing.T) {
	expected := []model.StockMovement{
		{ID: 1, ProductID: 10, QuantityChange: 20},
		{ID: 2, ProductID: 10, QuantityChange: -5},
	}

	repo := &mockStockRepository{
		movements: expected,
	}

	stockService := service.NewStockService(repo)

	movements, err := stockService.GetMovementHistory(
		context.Background(),
		10,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(movements) != 2 {
		t.Fatalf("expected 2 movements, got %d", len(movements))
	}

	if movements[0].QuantityChange != 20 {
		t.Errorf("expected first movement to be +20")
	}
}

func TestStockServicePropagatesRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &mockStockRepository{
		err: expectedErr,
	}

	stockService := service.NewStockService(repo)

	_, err := stockService.AddStock(
		context.Background(),
		1,
		10,
		"Restock",
		nil,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected repository error to be propagated, got %v", err)
	}
}
