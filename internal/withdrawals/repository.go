package withdrawals

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, w *Withdraw) error
	GetByUserID(ctx context.Context, userID int64) ([]Withdraw, error)
	SumWithdrawn(ctx context.Context, userID int64) (float64, error)
}