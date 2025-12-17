package partsassembly

import (
	"context"
	"errors"
)

var (
	ErrPartsassemblyNotFound = errors.New("parts assembly not found")
	ErrPartsassemblyExists   = errors.New("parts assembly with this product code and operation number already exists")
	ErrFieldIsNull           = errors.New("required field cannot be null")
	ErrValidationFailed      = errors.New("data validation failed")
	ErrRefRecordNotExists    = errors.New("referenced record does not exist")
)

type Repository interface {
	GetAll(ctx context.Context) ([]Partsassembly, error)
	GetByCompositeKey(ctx context.Context, productCode string, partCode string, operationNum int64) (*Partsassembly, error)
	Create(ctx context.Context, p *Partsassembly) error
	Update(ctx context.Context, p *Partsassembly) error
	Delete(ctx context.Context, productCode string, partCode string, operationNum int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Partsassembly, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetByCompositeKey(ctx context.Context, productCode string, partCode string, operationNum int64) (*Partsassembly, error) {
	return s.repo.GetByCompositeKey(ctx, productCode, partCode, operationNum)
}

func (s *service) Create(ctx context.Context, p *Partsassembly) error {
	return s.repo.Create(ctx, p)
}

func (s *service) Update(ctx context.Context, p *Partsassembly) error {
	return s.repo.Update(ctx, p)
}

func (s *service) Delete(ctx context.Context, productCode string, partCode string, operationNum int64) error {
	return s.repo.Delete(ctx, productCode, partCode, operationNum)
}
