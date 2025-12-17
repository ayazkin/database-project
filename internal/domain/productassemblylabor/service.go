package productassemblylabor

import (
	"context"
)

type Repository interface {
	GetAll(ctx context.Context) ([]ProductAssemblyLabor, error)
	GetByProductCode(ctx context.Context, productCode string) ([]ProductAssemblyLabor, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]ProductAssemblyLabor, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetByProductCode(ctx context.Context, productCode string) ([]ProductAssemblyLabor, error) {
	return s.repo.GetByProductCode(ctx, productCode)
}
