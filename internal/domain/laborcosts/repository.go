package laborcosts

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

func (r *sqlRepository) GetAll(ctx context.Context) ([]Laborcost, error) {
	rows, err := r.db.Query(ctx, `
	SELECT   ProductCode, OperationNum, JobCode, WorkerGrade, TarrifCode, PrepTimeInMin, PieceTimeInMin
	FROM LaborCosts
	ORDER BY ProductCode;
	`)
	if err != nil {
		return nil, r.handleDBError(err)
	}
	defer rows.Close()

	var laborcosts []Laborcost
	for rows.Next() {
		var l Laborcost
		if err := rows.Scan(
			&l.ProductCode,
			&l.OperationNum,
			&l.JobCode,
			&l.WorkerGrade,
			&l.TarrifCode,
			&l.PrepTimeInMin,
			&l.PieceTimeInMin,
		); err != nil {
			return nil, r.handleDBError(err)
		}
		laborcosts = append(laborcosts, l)
	}

	if err := rows.Err(); err != nil {
		return nil, r.handleDBError(err)
	}
	return laborcosts, nil
}

func (r *sqlRepository) GetByCompositeKey(ctx context.Context, productCode string, operationNum int64) (*Laborcost, error) {
	var laborcost Laborcost
	err := r.db.QueryRow(ctx, `
		SELECT   ProductCode, OperationNum, JobCode, WorkerGrade, TarrifCode, PrepTimeInMin, PieceTimeInMin
		FROM LaborCosts
		WHERE ProductCode = $1 AND OperationNum = $2;
	`, productCode, operationNum).Scan(
		&laborcost.ProductCode,
		&laborcost.OperationNum,
		&laborcost.JobCode,
		&laborcost.WorkerGrade,
		&laborcost.TarrifCode,
		&laborcost.PrepTimeInMin,
		&laborcost.PieceTimeInMin,
	)
	if err == pgx.ErrNoRows {
		return nil, ErrLaborCostNotFound
	}
	if err != nil {
		return nil, r.handleDBError(err)
	}
	return &laborcost, nil
}

func (r *sqlRepository) Create(ctx context.Context, l *Laborcost) error {
	_, err := r.db.Exec(ctx, `
	    INSERT INTO LaborCosts (ProductCode, OperationNum, JobCode, WorkerGrade, TarrifCode, PrepTimeInMin, PieceTimeInMin)
        VALUES ($1, $2, $3, $4, $5, $6, $7);
	`, l.ProductCode, l.OperationNum, l.JobCode, l.WorkerGrade, l.TarrifCode, l.PrepTimeInMin, l.PieceTimeInMin)
	if err != nil {
		return r.handleDBError(err)
	}
	return nil
}

func (r *sqlRepository) Update(ctx context.Context, l *Laborcost) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE LaborCosts
		SET JobCode = $1,
		    WorkerGrade = $2,
		    TarrifCode = $3,
		    PrepTimeInMin = $4,
		    PieceTimeInMin = $5
		WHERE ProductCode = $6 AND OperationNum = $7;
	`, l.JobCode, l.WorkerGrade, l.TarrifCode, l.PrepTimeInMin, l.PieceTimeInMin, l.ProductCode, l.OperationNum)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrLaborCostNotFound
	}

	return nil
}

func (r *sqlRepository) Delete(ctx context.Context, productCode string, operationNum int64) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM LaborCosts 
		WHERE ProductCode = $1 AND OperationNum = $2;
	`, productCode, operationNum)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrLaborCostNotFound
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
			if strings.Contains(constraint, "laborcosts_pkey") {
				return ErrLaborCostExists
			}
			return errors.New("unique constraint violation")
		case "23502":
			return ErrFieldIsNull
		case "23514":
			return ErrValidationFailed

		case "23503": // foreign_key_violation
			return ErrRefRecordNotExists
		}
	}
	return err
}
