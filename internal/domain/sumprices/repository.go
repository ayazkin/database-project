package sumprices

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
)

type sqlRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *sqlRepository {
	return &sqlRepository{db: db}
}

func (r *sqlRepository) GetSumPrice(ctx context.Context, productCode string) (*SumPrice, error) {
	var total sql.NullFloat64

	err := r.db.QueryRow(ctx, `CALL public.get_sum_price($1, NULL)`, productCode).Scan(&total)
	if err != nil {
		return nil, err
	}

	if !total.Valid {
		return &SumPrice{Total: 0.0}, nil
	}

	return &SumPrice{Total: total.Float64}, nil
}
