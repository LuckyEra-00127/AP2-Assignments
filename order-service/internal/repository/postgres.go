package repository

import (
	"database/sql"
	"errors"
	"order-service/internal/domain"
)

// postgresOrderRepository is the concrete implementation of OrderRepository.
// It lives in the repository layer and is the ONLY place that knows about SQL.
type postgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) OrderRepository {
	return &postgresOrderRepository{db: db}
}

func (r *postgresOrderRepository) FindByID(id string) (*domain.Order, error) {
	query := `
		SELECT id, customer_id, item_name, amount, status, COALESCE(idempotency_key, ''), created_at
		FROM orders WHERE id = $1`
	return r.scanOrder(r.db.QueryRow(query, id))
}

func (r *postgresOrderRepository) FindByIdempotencyKey(key string) (*domain.Order, error) {
	if key == "" {
		return nil, nil
	}
	query := `
		SELECT id, customer_id, item_name, amount, status, COALESCE(idempotency_key, ''), created_at
		FROM orders WHERE idempotency_key = $1`
	return r.scanOrder(r.db.QueryRow(query, key))
}

func (r *postgresOrderRepository) UpdateStatus(id string, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}

func (r *postgresOrderRepository) scanOrder(row *sql.Row) (*domain.Order, error) {
	o := &domain.Order{}
	err := row.Scan(&o.ID, &o.CustomerID, &o.ItemName, &o.Amount, &o.Status, &o.IdempotencyKey, &o.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	return o, nil
}

func (r *postgresOrderRepository) Create(o *domain.Order) error {
	query := `
		INSERT INTO orders (
			id,
			customer_id,
			item_name,
			amount,
			status,
			idempotency_key,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
	`

	_, err := r.db.Exec(
		query,
		o.ID,
		o.CustomerID,
		o.ItemName,
		o.Amount,
		o.Status,
		o.IdempotencyKey,
		o.CreatedAt,
	)
	return err
}
