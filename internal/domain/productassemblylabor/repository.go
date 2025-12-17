package productassemblylabor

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

func (r *sqlRepository) GetAll(ctx context.Context) ([]ProductAssemblyLabor, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			ProductCode,
			PartCode,
			PartName,
			OperationNum,
			QuantityPerOper,
			JobCode,
			WorkerGrade,
			TarrifCode,
			PrepTimeInMin,
			PieceTimeInMin
		FROM v_product_assembly_labor
		ORDER BY ProductCode, OperationNum, PartCode;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ProductAssemblyLabor
	for rows.Next() {
		var item ProductAssemblyLabor
		if err := rows.Scan(
			&item.ProductCode,
			&item.PartCode,
			&item.PartName,
			&item.OperationNum,
			&item.QuantityPerOper,
			&item.JobCode,
			&item.WorkerGrade,
			&item.TarrifCode,
			&item.PrepTimeInMin,
			&item.PieceTimeInMin,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *sqlRepository) GetByProductCode(ctx context.Context, productCode string) ([]ProductAssemblyLabor, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			ProductCode,
			PartCode,
			PartName,
			OperationNum,
			QuantityPerOper,
			JobCode,
			WorkerGrade,
			TarrifCode,
			PrepTimeInMin,
			PieceTimeInMin
		FROM v_product_assembly_labor
		WHERE ProductCode = $1
		ORDER BY OperationNum, PartCode;
	`, productCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ProductAssemblyLabor
	for rows.Next() {
		var item ProductAssemblyLabor
		if err := rows.Scan(
			&item.ProductCode,
			&item.PartCode,
			&item.PartName,
			&item.OperationNum,
			&item.QuantityPerOper,
			&item.JobCode,
			&item.WorkerGrade,
			&item.TarrifCode,
			&item.PrepTimeInMin,
			&item.PieceTimeInMin,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}
