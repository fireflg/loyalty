package withdrawals

import (
	"context"
	"github.com/fireflg/loyalty/internal/order"
)

type Service struct {
	orderRepo      order.Repository
	withdrawalRepo Repository
}

func NewService(orderRepo order.Repository, withdrawalRepo Repository) *Service {
	return &Service{
		orderRepo:      orderRepo,
		withdrawalRepo: withdrawalRepo,
	}
}

func (s *Service) GetBalance(ctx context.Context, userID int64) (*BalanceResponse, error) {
	accrual, err := s.orderRepo.SumAccrual(ctx, userID)
	if err != nil {
		return nil, err
	}

	withdrawn, err := s.withdrawalRepo.SumWithdrawn(ctx, userID)
	if err != nil {
		return nil, err
	}

	current := accrual - withdrawn
	if current < 0 {
		current = 0
	}

	return &BalanceResponse{
		Current:   current,
		Withdrawn: withdrawn,
	}, nil
}

func (s *Service) Withdraw(ctx context.Context, userID int64, req WithdrawRequest) error {
	// Проверяем номер заказа (простая проверка - не пустой)
	if req.Order == "" {
		return ErrInvalidOrder
	}

	// Получаем текущий баланс
	balance, err := s.GetBalance(ctx, userID)
	if err != nil {
		return err
	}

	// Проверяем достаточно ли средств
	if balance.Current < req.Sum {
		return ErrInsufficientFunds
	}

	// Создаём запись о списании
	w := &Withdraw{
		UserID:      userID,
		OrderNumber: req.Order,
		Sum:         req.Sum,
	}

	err = s.withdrawalRepo.Create(ctx, w)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetWithdrawals(ctx context.Context, userID int64) ([]Withdraw, error) {
	withdrawals, err := s.withdrawalRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return withdrawals, nil
}
