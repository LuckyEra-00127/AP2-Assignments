package domain

import "errors"

// Sentinel errors live in the domain layer.
// This way both usecase and repository can import domain without a cycle.
var (
	ErrOrderNotFound             = errors.New("order not found")
	ErrCannotCancelPaidOrder     = errors.New("cannot cancel a paid order")
	ErrInvalidAmount             = errors.New("amount must be greater than 0")
	ErrAlreadyCancelled          = errors.New("order is already cancelled")
	ErrPaymentServiceUnavailable = errors.New("payment service unavailable")
)
