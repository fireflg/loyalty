package postgres

import (
	"context"
	"errors"
	"github.com/fireflg/loyalty/internal/order"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

var _ order.Repository = (*OrderRepository)(nil)

func (r *OrderRepository) Upload(ctx context.Context, o *order.Order) error {
	query := `
		INSERT INTO orders (user_id, number, status, uploaded_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (number) DO UPDATE 
		SET number = orders.number
		RETURNING user_id
	`
	var existingUserID int64
	err := r.db.QueryRow(
		ctx,
		query,
		o.UserID,
		o.Number,
		o.Status,
		time.Now(),
	).Scan(&existingUserID)
	if err != nil {
		return err
	}
	if existingUserID != o.UserID {
		return order.ErrInvalidOrderNumber
	}
	return nil
}

func (r *OrderRepository) GetByUserID(ctx context.Context, userID int64) ([]order.Order, error) {
	query := `
        SELECT id, user_id, number, status, accrual, uploaded_at
        FROM orders
        WHERE user_id = $1
        ORDER BY uploaded_at ASC
    `

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]order.Order, 0)

	for rows.Next() {
		var o order.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Number, &o.Status, &o.Accrual, &o.UploadedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*order.Order, error) {
	query := `
		SELECT id, user_id, number, status, accrual, uploaded_at
		FROM orders
		WHERE number = $1
	`

	var o order.Order

	err := r.db.QueryRow(ctx, query, orderNumber).
		Scan(&o.ID, &o.UserID, &o.Number, &o.Status, &o.Accrual, &o.UploadedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // или своя ErrNotFound
		}
		return nil, err
	}

	return &o, nil
}

func (r *OrderRepository) GetExistingOrder(ctx context.Context, orderNumber string) (*order.Order, error) {
	return r.GetByOrderNumber(ctx, orderNumber)
}

func (r *OrderRepository) SumAccrual(ctx context.Context, userID int64) (float64, error) {
	query := `
		SELECT COALESCE(SUM(accrual), 0)
		FROM orders
		WHERE user_id = $1
	`

	var sum float64
	err := r.db.QueryRow(ctx, query, userID).Scan(&sum)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}

	return sum, nil
}
