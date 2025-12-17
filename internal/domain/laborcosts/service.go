package laborcosts

import (
	"context"
	"errors"
)

var (
	ErrLaborCostNotFound  = errors.New("labor cost not found")
	ErrLaborCostExists    = errors.New("labor cost with this product code and operation number already exists")
	ErrFieldIsNull        = errors.New("required field cannot be null")
	ErrValidationFailed   = errors.New("data validation failed")
	ErrRefRecordNotExists = errors.New("referenced record does not exist")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Laborcost, error)
	GetByCompositeKey(ctx context.Context, productCode string, operationNum int64) (*Laborcost, error)
	Create(ctx context.Context, l *Laborcost) error
	Update(ctx context.Context, l *Laborcost) error
	Delete(ctx context.Context, productCode string, operationNum int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Laborcost, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetByCompositeKey(ctx context.Context, productCode string, operationNum int64) (*Laborcost, error) {
	return s.repo.GetByCompositeKey(ctx, productCode, operationNum)
}

func (s *service) Create(ctx context.Context, l *Laborcost) error {
	return s.repo.Create(ctx, l)
}

func (s *service) Update(ctx context.Context, l *Laborcost) error {
	return s.repo.Update(ctx, l)
}

func (s *service) Delete(ctx context.Context, productCode string, operationNum int64) error {
	return s.repo.Delete(ctx, productCode, operationNum)
}
