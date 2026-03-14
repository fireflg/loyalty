package order

import (
	"context"
)

type Repository interface {
	Upload(ctx context.Context, o *Order) error
	GetByUserID(ctx context.Context, userID int64) ([]Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*Order, error)
	SumAccrual(ctx context.Context, userID int64) (float64, error)
	GetExistingOrder(ctx context.Context, orderNumber string) (*Order, error)
}
