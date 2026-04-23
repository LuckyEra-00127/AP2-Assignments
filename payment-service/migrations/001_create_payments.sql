-- Payment Service Migration: 001_create_payments.sql
-- Run this against the payment_db database ONLY.
-- This database is COMPLETELY separate from order_db (Database-per-Service pattern).

CREATE TABLE IF NOT EXISTS payments (
    id             VARCHAR(36)  PRIMARY KEY,
    order_id       VARCHAR(36)  NOT NULL UNIQUE,  -- One payment per order
    transaction_id VARCHAR(36)  NOT NULL,
    amount         BIGINT       NOT NULL CHECK (amount > 0),
    status         VARCHAR(50)  NOT NULL,          -- "Authorized" or "Declined"
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index for fast lookups by order_id (used in GET /payments/:order_id)
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
