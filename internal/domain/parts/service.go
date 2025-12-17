package parts

import (
	"context"
	"errors"
)

var (
	ErrPartNotFound     = errors.New("part not found")
	ErrPartCodeExists   = errors.New("part with this code already exists")
	ErrInvalidPartCode  = errors.New("part code cannot be empty")
	ErrInvalidPartName  = errors.New("part name cannot be empty")
	ErrInvalidPlanPrice = errors.New("plan price must be positive")
	ErrInvalidPartID    = errors.New("part ID cannot be zero")
	ErrInvalidPartType  = errors.New("invalid part type")
	ErrInvalidUnit      = errors.New("unit cannot be empty")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Part, error)
	GetByID(ctx context.Context, id int64) (*Part, error)
	GetByCode(ctx context.Context, code string) (*Part, error)
	Create(ctx context.Context, p *Part) (int64, error)
	Update(ctx context.Context, p *Part) error
	Delete(ctx context.Context, id int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Part, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetByID(ctx context.Context, id int64) (*Part, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) Create(ctx context.Context, p *Part) (int64, error) {
	return s.repo.Create(ctx, p)
}

func (s *service) Update(ctx context.Context, p *Part) error {
	return s.repo.Update(ctx, p)
}

func (s *service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
