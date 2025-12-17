package task1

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

func (r *sqlRepository) GetPartsByProductSQL(ctx context.Context, productCode string) ([]PartUsageInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			p.PartName,
			pa.OperationNum,
			p.PartType,
			pa.QuantityPerOper
		FROM PartsAssembly pa
		JOIN Parts p ON p.PartCode = pa.PartCode
		WHERE pa.ProductCode = $1
		ORDER BY pa.OperationNum, p.PartName;
	`, productCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []PartUsageInfo
	for rows.Next() {
		var item PartUsageInfo
		if err := rows.Scan(
			&item.PartName,
			&item.OperationNum,
			&item.PartType,
			&item.QuantityPerOper,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *sqlRepository) GetPartsByProductORM(ctx context.Context, productCode string) ([]PartUsageInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT PartCode, OperationNum, QuantityPerOper
		FROM PartsAssembly
		WHERE ProductCode = $1
		ORDER BY OperationNum;
	`, productCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type assemblyRow struct {
		PartCode        string
		OperationNum    int64
		QuantityPerOper int64
	}

	var assemblies []assemblyRow
	for rows.Next() {
		var a assemblyRow
		if err := rows.Scan(&a.PartCode, &a.OperationNum, &a.QuantityPerOper); err != nil {
			return nil, err
		}
		assemblies = append(assemblies, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// К этому моменту получили все partsassembly для нужного нам ПродуктКода

	// просто для каждых данных находим в таблице парт недостающие данные
	var results []PartUsageInfo
	for _, assembly := range assemblies {
		var partName, partType string
		err := r.db.QueryRow(ctx, `
			SELECT PartName, PartType
			FROM Parts
			WHERE PartCode = $1;
		`, assembly.PartCode).Scan(&partName, &partType)
		if err != nil {
			return nil, err
		}

		results = append(results, PartUsageInfo{
			PartName:        partName,
			OperationNum:    assembly.OperationNum,
			PartType:        partType,
			QuantityPerOper: assembly.QuantityPerOper,
		})
	}
	
	return results, nil
}
