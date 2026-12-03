
-- +goose Up

CREATE TABLE stock_movements (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    product_id BIGINT NOT NULL,

    movement_type VARCHAR(20) NOT NULL,

    quantity_change INTEGER NOT NULL,

    previous_quantity INTEGER NOT NULL,

    new_quantity INTEGER NOT NULL,

    reason TEXT NOT NULL DEFAULT '',

    reference VARCHAR(100),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_stock_movements_product
        FOREIGN KEY (product_id)
        REFERENCES products(id)
        ON DELETE RESTRICT,

    CONSTRAINT stock_movement_type_valid
        CHECK (
            movement_type IN (
                'initial',
                'stock_in',
                'stock_out',
                'adjustment'
            )
        ),

    CONSTRAINT stock_movement_quantity_change_nonzero
        CHECK (quantity_change <> 0),

    CONSTRAINT stock_movement_previous_quantity_valid
        CHECK (previous_quantity >= 0),

    CONSTRAINT stock_movement_new_quantity_valid
        CHECK (new_quantity >= 0),

    CONSTRAINT stock_movement_balance_consistent
        CHECK (new_quantity = previous_quantity + quantity_change)
);

-- Speeds up retrieval of a product's stock history.
CREATE INDEX idx_stock_movements_product_created
ON stock_movements (product_id, created_at DESC);


-- Preserve existing stock balances by recording opening stock.
INSERT INTO stock_movements (
    product_id,
    movement_type,
    quantity_change,
    previous_quantity,
    new_quantity,
    reason
)
SELECT
    id,
    'initial',
    quantity,
    0,
    quantity,
    'Opening stock balance'
FROM products
WHERE quantity > 0;


-- +goose Down

DROP TABLE stock_movements;
