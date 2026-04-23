package usecase

import (
	"fmt"
	"order-service/internal/domain"
	"order-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

// OrderUseCase defines what the Order domain can do.
type OrderUseCase interface {
	CreateOrder(customerID, itemName string, amount int64, idempotencyKey string) (*domain.Order, error)
	GetOrder(id string) (*domain.Order, error)
	CancelOrder(id string) error
}

type orderUseCase struct {
	repo          repository.OrderRepository
	paymentClient PaymentClient
}

func NewOrderUseCase(repo repository.OrderRepository, pc PaymentClient) OrderUseCase {
	return &orderUseCase{repo: repo, paymentClient: pc}
}

func (u *orderUseCase) CreateOrder(customerID, itemName string, amount int64, idempotencyKey string) (*domain.Order, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	if idempotencyKey != "" {
		existing, err := u.repo.FindByIdempotencyKey(idempotencyKey)
		if err != nil && err != domain.ErrOrderNotFound {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existing != nil {
			return existing, nil
		}
	}

	order := &domain.Order{
		ID:             uuid.New().String(),
		CustomerID:     customerID,
		ItemName:       itemName,
		Amount:         amount,
		Status:         domain.StatusPending,
		CreatedAt:      time.Now(),
		IdempotencyKey: idempotencyKey,
	}

	if err := u.repo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	resp, err := u.paymentClient.AuthorizePayment(order.ID, order.Amount)
	if err != nil {
		_ = u.repo.UpdateStatus(order.ID, domain.StatusFailed)
		order.Status = domain.StatusFailed
		return order, domain.ErrPaymentServiceUnavailable
	}

	if resp.Status == "Authorized" {
		_ = u.repo.UpdateStatus(order.ID, domain.StatusPaid)
		order.Status = domain.StatusPaid
	} else {
		_ = u.repo.UpdateStatus(order.ID, domain.StatusFailed)
		order.Status = domain.StatusFailed
	}

	return order, nil
}

func (u *orderUseCase) GetOrder(id string) (*domain.Order, error) {
	return u.repo.FindByID(id)
}

func (u *orderUseCase) CancelOrder(id string) error {
	order, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	if order.Status == domain.StatusPaid {
		return domain.ErrCannotCancelPaidOrder
	}
	if order.Status == domain.StatusCancelled {
		return domain.ErrAlreadyCancelled
	}
	return u.repo.UpdateStatus(id, domain.StatusCancelled)
}
