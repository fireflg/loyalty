package withdrawals_test

import (
	"context"
	"testing"
	"time"

	ordermocks "github.com/fireflg/loyalty/internal/order/mocks"
	"github.com/fireflg/loyalty/internal/withdrawals"
	withdrawalsmocks "github.com/fireflg/loyalty/internal/withdrawals/mocks"
	"github.com/gojuno/minimock/v3"
)

func TestService_GetBalance(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	orderRepoMock := ordermocks.NewRepositoryMock(mc)
	withdrawalRepoMock := withdrawalsmocks.NewRepositoryMock(mc)
	svc := withdrawals.NewService(orderRepoMock, withdrawalRepoMock)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		orderRepoMock.SumAccrualMock.When(context.Background(), int64(1)).Then(1000.0, nil)
		withdrawalRepoMock.SumWithdrawnMock.When(context.Background(), int64(1)).Then(300.0, nil)

		balance, err := svc.GetBalance(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if balance.Current != 700.0 {
			t.Errorf("expected current 700.0, got %f", balance.Current)
		}
		if balance.Withdrawn != 300.0 {
			t.Errorf("expected withdrawn 300.0, got %f", balance.Withdrawn)
		}
	})

	t.Run("negative balance", func(t *testing.T) {
		t.Parallel()

		orderRepoMock.SumAccrualMock.When(context.Background(), int64(1)).Then(100.0, nil)
		withdrawalRepoMock.SumWithdrawnMock.When(context.Background(), int64(1)).Then(500.0, nil)

		balance, err := svc.GetBalance(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if balance.Current != 0 {
			t.Errorf("expected current 0.0, got %f", balance.Current)
		}
	})
}

func TestService_Withdraw(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	orderRepoMock := ordermocks.NewRepositoryMock(mc)
	withdrawalRepoMock := withdrawalsmocks.NewRepositoryMock(mc)
	svc := withdrawals.NewService(orderRepoMock, withdrawalRepoMock)

	t.Run("empty order", func(t *testing.T) {
		t.Parallel()

		err := svc.Withdraw(context.Background(), 1, withdrawals.WithdrawRequest{
			Order: "",
			Sum:   100.0,
		})
		if err != withdrawals.ErrInvalidOrder {
			t.Errorf("expected ErrInvalidOrder, got %v", err)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		t.Parallel()

		orderRepoMock.SumAccrualMock.When(context.Background(), int64(1)).Then(100.0, nil)
		withdrawalRepoMock.SumWithdrawnMock.When(context.Background(), int64(1)).Then(50.0, nil)

		err := svc.Withdraw(context.Background(), 1, withdrawals.WithdrawRequest{
			Order: "12345678903",
			Sum:   100.0,
		})
		if err != withdrawals.ErrInsufficientFunds {
			t.Errorf("expected ErrInsufficientFunds, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		orderRepoMock.SumAccrualMock.When(context.Background(), int64(1)).Then(1000.0, nil)
		withdrawalRepoMock.SumWithdrawnMock.When(context.Background(), int64(1)).Then(0.0, nil)
		withdrawalRepoMock.CreateMock.Set(func(ctx context.Context, w *withdrawals.Withdraw) error {
			return nil
		})

		err := svc.Withdraw(context.Background(), 1, withdrawals.WithdrawRequest{
			Order: "12345678903",
			Sum:   500.0,
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("exact balance", func(t *testing.T) {
		t.Parallel()

		orderRepoMock.SumAccrualMock.When(context.Background(), int64(1)).Then(500.0, nil)
		withdrawalRepoMock.SumWithdrawnMock.When(context.Background(), int64(1)).Then(0.0, nil)
		withdrawalRepoMock.CreateMock.Set(func(ctx context.Context, w *withdrawals.Withdraw) error {
			return nil
		})

		err := svc.Withdraw(context.Background(), 1, withdrawals.WithdrawRequest{
			Order: "12345678903",
			Sum:   500.0,
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestService_GetWithdrawals(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	orderRepoMock := ordermocks.NewRepositoryMock(mc)
	withdrawalRepoMock := withdrawalsmocks.NewRepositoryMock(mc)
	svc := withdrawals.NewService(orderRepoMock, withdrawalRepoMock)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		now := time.Now()
		withdrawalRepoMock.GetByUserIDMock.When(context.Background(), int64(1)).Then([]withdrawals.Withdraw{
			{OrderNumber: "w1", Sum: 100, ProcessedAt: now.Add(-1 * time.Hour).Format(time.RFC3339)},
			{OrderNumber: "w2", Sum: 200, ProcessedAt: now.Format(time.RFC3339)},
		}, nil)

		withdrawalsList, err := svc.GetWithdrawals(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(withdrawalsList) != 2 {
			t.Errorf("expected 2 withdrawals, got %d", len(withdrawalsList))
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		withdrawalRepoMock.GetByUserIDMock.When(context.Background(), int64(1)).Then([]withdrawals.Withdraw{}, nil)

		withdrawalsList, err := svc.GetWithdrawals(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(withdrawalsList) != 0 {
			t.Errorf("expected 0 withdrawals, got %d", len(withdrawalsList))
		}
	})
}
