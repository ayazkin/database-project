package sumprices

import (
	"context"
	"errors"
)

var (
	ErrSumPriceCalculationFailed = errors.New("failed to calculate sum price")
)

type Repository interface {
	GetSumPrice(ctx context.Context, productCode string) (*SumPrice, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetSumPrice(ctx context.Context, productCode string) (*SumPrice, error) {
	return s.repo.GetSumPrice(ctx, productCode)
}
