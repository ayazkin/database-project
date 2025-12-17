package task2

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

func (r *sqlRepository) GetOperationTimeInfo(ctx context.Context) ([]OperationTimeInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			ProductCode,
			OperationNum,
			PrepTimeInMin,
			PieceTimeInMin,
			CASE 
				WHEN SUM(PrepTimeInMin + PieceTimeInMin) OVER (PARTITION BY ProductCode) > 0
				THEN (PrepTimeInMin + PieceTimeInMin)::NUMERIC / 
					 SUM(PrepTimeInMin + PieceTimeInMin) OVER (PARTITION BY ProductCode)
				ELSE 0
			END AS time_share,
			MAX(PieceTimeInMin) OVER (PARTITION BY ProductCode) AS max_piece_time
		FROM LaborCosts
		ORDER BY ProductCode, OperationNum;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []OperationTimeInfo
	for rows.Next() {
		var item OperationTimeInfo
		if err := rows.Scan(
			&item.ProductCode,
			&item.OperationNum,
			&item.PrepTimeInMin,
			&item.PieceTimeInMin,
			&item.TimeShare,
			&item.MaxPieceTime,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}
