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

func (r *sqlRepository) GetTask3ProductCodesORM(ctx context.Context) ([]Task3ProductCodes, error) {

	type bigQuantity struct {
		productCode  string
		operationNum int
	}
	rows, err := r.db.Query(ctx, `
		SELECT ProductCode, OperationNum
		FROM PartsAssembly
		WHERE QuantityPerOper > 5;
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bigQuantities := make(map[string][]int)

	for rows.Next() {
		var item bigQuantity
		if err := rows.Scan(
			&item.productCode,
			&item.operationNum,
		); err != nil {
			return nil, err
		}
		bigQuantities[item.productCode] = append(bigQuantities[item.productCode], item.operationNum)
	}

	type lowGrades struct {
		productCode  string
		operationNum int
	}

	rows, err = r.db.Query(ctx, `
		SELECT ProductCode, OperationNum
		FROM LaborCosts
		WHERE WorkerGrade < 3
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Task3ProductCodes
	for rows.Next() {
		var item lowGrades
		if err := rows.Scan(
			&item.productCode,
			&item.operationNum,
		); err != nil {
			return nil, err
		}
		_, ok := bigQuantities[item.productCode]
		if ok {
			var hasGoodOperation bool = false
			for _, v := range bigQuantities[item.productCode] {
				if v == item.operationNum {
					hasGoodOperation = true
					break
				}
			}
			if hasGoodOperation {
				t := Task3ProductCodes{ProductCode: item.productCode}
				results = append(results, t)
				delete(bigQuantities, item.productCode)
			}
		}
	}
	return results, nil
}
