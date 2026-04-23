package usecase

import (
	"fmt"
	"payment-service/internal/domain"
	"payment-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

// PaymentUseCase defines what the Payment domain can do.
type PaymentUseCase interface {
	Authorize(orderID string, amount int64) (*domain.Payment, error)
	GetByOrderID(orderID string) (*domain.Payment, error)
}

type paymentUseCase struct {
	repo repository.PaymentRepository
}

func NewPaymentUseCase(repo repository.PaymentRepository) PaymentUseCase {
	return &paymentUseCase{repo: repo}
}

// Authorize processes a payment request and applies the business limit rule.
// Business Rule: amount > 100000 cents → Declined.
func (u *paymentUseCase) Authorize(orderID string, amount int64) (*domain.Payment, error) {
	if orderID == "" {
		return nil, fmt.Errorf("order_id is required")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	status := domain.StatusAuthorized
	// Business Rule: Payment Limit
	if amount > domain.MaxPaymentAmount {
		status = domain.StatusDeclined
	}

	payment := &domain.Payment{
		ID:            uuid.New().String(),
		OrderID:       orderID,
		TransactionID: uuid.New().String(),
		Amount:        amount,
		Status:        status,
		CreatedAt:     time.Now(),
	}

	if err := u.repo.Create(payment); err != nil {
		return nil, fmt.Errorf("failed to store payment: %w", err)
	}

	return payment, nil
}

func (u *paymentUseCase) GetByOrderID(orderID string) (*domain.Payment, error) {
	return u.repo.FindByOrderID(orderID)
}
