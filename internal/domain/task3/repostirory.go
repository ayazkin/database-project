package task3

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type sqlRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *sqlRepository {
	return &sqlRepository{db: db}
}

func (r *sqlRepository) GetTask3ProductCodes(ctx context.Context) ([]Task3ProductCodes, error) {
	rows, err := r.db.Query(ctx, `
	SELECT DISTINCT lc.ProductCode
	FROM LaborCosts lc
	WHERE NOT EXISTS (
    SELECT 1
    FROM LaborCosts ln
    WHERE ln.ProductCode = lc.ProductCode
      AND ln.WorkerGrade < 3
      AND NOT EXISTS (
          SELECT 1
          FROM PartsAssembly pa
          WHERE pa.ProductCode     = ln.ProductCode
            AND pa.OperationNum    = ln.OperationNum
            AND pa.QuantityPerOper > 5
       )
	);`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Task3ProductCodes
	for rows.Next() {
		var item Task3ProductCodes
		if err := rows.Scan(
			&item.ProductCode,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}
