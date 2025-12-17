package task2

import (
	"context"
)

type Repository interface {
	GetOperationTimeInfo(ctx context.Context) ([]OperationTimeInfo, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetOperationTimeInfo(ctx context.Context) ([]OperationTimeInfo, error) {
	return s.repo.GetOperationTimeInfo(ctx)
}
