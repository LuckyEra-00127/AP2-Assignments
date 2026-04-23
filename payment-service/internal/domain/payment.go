package domain

import "time"

// Payment is the core Payment domain entity.
// It has NO dependency on HTTP, JSON transport, or any framework.
type Payment struct {
	ID            string
	OrderID       string
	TransactionID string
	Amount        int64 // Amount in cents. NEVER float64 for money.
	Status        string
	CreatedAt     time.Time
}

// Payment statuses
const (
	StatusAuthorized = "Authorized"
	StatusDeclined   = "Declined"
)

// MaxPaymentAmount is the business limit: amounts > 100000 cents ($1000) are declined.
const MaxPaymentAmount int64 = 100000
