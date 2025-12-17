package task3

import "context"

type Repository interface {
	GetTask3ProductCodes(ctx context.Context) ([]Task3ProductCodes, error)
	GetTask3ProductCodesORM(ctx context.Context) ([]Task3ProductCodes, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetTask3ProductCodes(ctx context.Context) ([]Task3ProductCodes, error) {
	return s.repo.GetTask3ProductCodes(ctx)
}

func (s *service) GetTask3ProductCodesORM(ctx context.Context) ([]Task3ProductCodes, error) {
	return s.repo.GetTask3ProductCodesORM(ctx)
}
