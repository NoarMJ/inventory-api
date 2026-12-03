package model

import "time"

type MovementType string

const (
	MovementInitial    MovementType = "initial"
	MovementStockIn    MovementType = "stock_in"
	MovementStockOut   MovementType = "stock_out"
	MovementAdjustment MovementType = "adjustment"
)

type StockMovement struct {
	ID               int64        `json:"id"`
	ProductID        int64        `json:"productId"`
	MovementType     MovementType `json:"movementType"`
	QuantityChange   int          `json:"quantityChange"`
	PreviousQuantity int          `json:"previousQuantity"`
	NewQuantity      int          `json:"newQuantity"`
	Reason           string       `json:"reason"`
	Reference        *string      `json:"reference,omitempty"`
	CreatedAt        time.Time    `json:"createdAt"`
}
