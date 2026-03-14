package postgres

import (
	"context"
	"errors"
	"github.com/fireflg/loyalty/internal/withdrawals"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type WithdrawalsRepository struct {
	db *pgxpool.Pool
}

func NewWithdrawalsRepository(db *pgxpool.Pool) *WithdrawalsRepository {
	return &WithdrawalsRepository{db: db}
}

var _ withdrawals.Repository = (*WithdrawalsRepository)(nil)

func (r *WithdrawalsRepository) Create(ctx context.Context, w *withdrawals.Withdraw) error {
	query := `
		INSERT INTO withdrawals (user_id, order_number, sum, processed_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		ctx,
		query,
		w.UserID,
		w.OrderNumber,
		w.Sum,
		time.Now(),
	).Scan(&w.ID)

	if err != nil {
		return err
	}

	return nil
}

func (r *WithdrawalsRepository) GetByUserID(ctx context.Context, userID int64) ([]withdrawals.Withdraw, error) {
	query := `
		SELECT id, user_id, order_number, sum, processed_at
		FROM withdrawals
		WHERE user_id = $1
		ORDER BY processed_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]withdrawals.Withdraw, 0)

	for rows.Next() {
		var w withdrawals.Withdraw
		var processedAt time.Time
		if err := rows.Scan(&w.ID, &w.UserID, &w.OrderNumber, &w.Sum, &processedAt); err != nil {
			return nil, err
		}
		w.ProcessedAt = processedAt.Format(time.RFC3339)
		result = append(result, w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *WithdrawalsRepository) SumWithdrawn(ctx context.Context, userID int64) (float64, error) {
	query := `
		SELECT COALESCE(SUM(sum), 0)
		FROM withdrawals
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
