package domain

import "time"

// Order is the core domain entity. It has NO dependency on HTTP, JSON, or any framework.
type Order struct {
	ID             string
	CustomerID     string
	ItemName       string
	Amount         int64 // Amount in cents (e.g., 1000 = $10.00). NEVER use float64 for money.
	Status         string
	CreatedAt      time.Time
	IdempotencyKey string // Bonus: for duplicate-request prevention
}

// Possible order statuses
const (
	StatusPending   = "Pending"
	StatusPaid      = "Paid"
	StatusFailed    = "Failed"
	StatusCancelled = "Cancelled"
)
