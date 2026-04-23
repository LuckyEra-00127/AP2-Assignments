package repository

import "order-service/internal/domain"

// OrderRepository is the Port for persistence. The use case depends on this interface,
// NOT on the concrete PostgreSQL implementation.
type OrderRepository interface {
	Create(order *domain.Order) error
	FindByID(id string) (*domain.Order, error)
	FindByIdempotencyKey(key string) (*domain.Order, error)
	UpdateStatus(id string, status string) error
}
