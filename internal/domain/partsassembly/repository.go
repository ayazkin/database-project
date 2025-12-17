package partsassembly

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type sqlRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *sqlRepository {
	return &sqlRepository{db: db}
}

func (r *sqlRepository) GetAll(ctx context.Context) ([]Partsassembly, error) {
	rows, err := r.db.Query(ctx, `
	    SELECT ProductCode, PartCode, OperationNum, QuantityPerOper
        FROM PartsAssembly
        ORDER BY ProductCode;
	`)
	if err != nil {
		return nil, r.handleDBError(err)
	}

	defer rows.Close()

	var partsassemblys []Partsassembly
	for rows.Next() {
		var p Partsassembly
		if err := rows.Scan(
			&p.ProductCode,
			&p.PartCode,
			&p.OperationNum,
			&p.QuantityPerOper,
		); err != nil {
			return nil, r.handleDBError(err)
		}
		partsassemblys = append(partsassemblys, p)
	}
	if err := rows.Err(); err != nil {
		return nil, r.handleDBError(err)
	}
	return partsassemblys, nil
}

func (r *sqlRepository) GetByCompositeKey(ctx context.Context, productCode string, partCode string, operationNum int64) (*Partsassembly, error) {
	var p Partsassembly
	err := r.db.QueryRow(ctx, `
	    SELECT ProductCode, PartCode, OperationNum, QuantityPerOper
        FROM PartsAssembly
		WHERE ProductCode = $1 AND PartCode = $2 AND OperationNum = $3;
	`, productCode, partCode, operationNum).Scan(
		&p.ProductCode,
		&p.PartCode,
		&p.OperationNum,
		&p.QuantityPerOper,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrPartsassemblyNotFound
		}
		return nil, r.handleDBError(err)
	}

	return &p, nil
}

func (r *sqlRepository) Create(ctx context.Context, p *Partsassembly) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO PartsAssembly (ProductCode, PartCode, OperationNum, QuantityPerOper)
		VALUES ($1, $2, $3, $4);
	`, p.ProductCode, p.PartCode, p.OperationNum, p.QuantityPerOper)
	if err != nil {
		return r.handleDBError(err)
	}
	return nil
}

func (r *sqlRepository) Update(ctx context.Context, p *Partsassembly) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE PartsAssembly
		SET QuantityPerOper = $1
		WHERE ProductCode = $2 AND PartCode = $3 AND OperationNum = $4;
	`, p.QuantityPerOper, p.ProductCode, p.PartCode, p.OperationNum)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrPartsassemblyNotFound
	}

	return nil
}

func (r *sqlRepository) Delete(ctx context.Context, productCode string, partCode string, operationNum int64) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM PartsAssembly 
		WHERE ProductCode = $1 AND PartCode = $2 AND OperationNum = $3;
	`, productCode, partCode, operationNum)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrPartsassemblyNotFound
	}

	return nil
}

func (r *sqlRepository) handleDBError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			constraint := strings.ToLower(pgErr.ConstraintName)
			if strings.Contains(constraint, "partsassembly_pkey") {
				return ErrPartsassemblyExists
			}
			return errors.New("unique constraint violation")
		case "23502":
			return ErrFieldIsNull
		case "23514":
			return ErrValidationFailed

		case "23503":
			return ErrRefRecordNotExists
		}
	}
	return err
}
