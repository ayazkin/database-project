package task1

import (
	"context"
)

type Repository interface {
	GetPartsByProductSQL(ctx context.Context, productCode string) ([]PartUsageInfo, error)
	GetPartsByProductORM(ctx context.Context, productCode string) ([]PartUsageInfo, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetPartsByProductSQL(ctx context.Context, productCode string) ([]PartUsageInfo, error) {
	return s.repo.GetPartsByProductSQL(ctx, productCode)
}

func (s *service) GetPartsByProductORM(ctx context.Context, productCode string) ([]PartUsageInfo, error) {
	return s.repo.GetPartsByProductORM(ctx, productCode)
}
