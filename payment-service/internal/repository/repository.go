package repository

import "payment-service/internal/domain"

// PaymentRepository is the Port for persistence.
type PaymentRepository interface {
	Create(payment *domain.Payment) error
	FindByOrderID(orderID string) (*domain.Payment, error)
}
