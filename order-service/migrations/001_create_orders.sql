-- Order Service Migration: 001_create_orders.sql
-- Run this against the order_db database ONLY.
-- Each service owns its own database (no shared schemas).

CREATE TABLE IF NOT EXISTS orders (
    id               VARCHAR(36)  PRIMARY KEY,
    customer_id      VARCHAR(36)  NOT NULL,
    item_name        VARCHAR(255) NOT NULL,
    amount           BIGINT       NOT NULL CHECK (amount > 0),  -- Amount in cents, int64, never float
    status           VARCHAR(50)  NOT NULL DEFAULT 'Pending',
    idempotency_key  VARCHAR(255) UNIQUE,                       -- Bonus: prevents duplicate orders
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index for fast lookup by idempotency key (Bonus feature)
CREATE INDEX IF NOT EXISTS idx_orders_idempotency_key ON orders(idempotency_key)
    WHERE idempotency_key IS NOT NULL;
