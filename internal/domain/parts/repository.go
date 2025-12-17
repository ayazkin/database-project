package parts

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

func (r *sqlRepository) GetAll(ctx context.Context) ([]Part, error) {
	rows, err := r.db.Query(ctx, `
        SELECT PartID, PartCode, PartType, PartName, Unit, PlanPrice
        FROM Parts
        ORDER BY PartID;
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var parts []Part
	for rows.Next() {
		var p Part
		if err := rows.Scan(
			&p.PartID,
			&p.PartCode,
			&p.PartType,
			&p.PartName,
			&p.Unit,
			&p.PlanPrice,
		); err != nil {
			return nil, err
		}
		parts = append(parts, p)
	}
	return parts, rows.Err()
}

func (r *sqlRepository) GetByID(ctx context.Context, id int64) (*Part, error) {
	var p Part
	err := r.db.QueryRow(ctx, `
        SELECT PartID, PartCode, PartType, PartName, Unit, PlanPrice
        FROM Parts
        WHERE PartID = $1;
    `, id).Scan(
		&p.PartID,
		&p.PartCode,
		&p.PartType,
		&p.PartName,
		&p.Unit,
		&p.PlanPrice,
	)
	if err == pgx.ErrNoRows {
		return nil, ErrPartNotFound
	}
	if err != nil {
		return nil, r.handleDBError(err)
	}
	return &p, nil
}

func (r *sqlRepository) GetByCode(ctx context.Context, code string) (*Part, error) {
	var p Part
	err := r.db.QueryRow(ctx, `
        SELECT PartID, PartCode, PartType, PartName, Unit, PlanPrice
        FROM Parts
        WHERE PartCode = $1;
    `, code).Scan(
		&p.PartID,
		&p.PartCode,
		&p.PartType,
		&p.PartName,
		&p.Unit,
		&p.PlanPrice,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, r.handleDBError(err)
	}
	return &p, nil
}

func (r *sqlRepository) Create(ctx context.Context, p *Part) (int64, error) {
	err := r.db.QueryRow(ctx, `
        INSERT INTO Parts (PartCode, PartType, PartName, Unit, PlanPrice)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING PartID;
    `, p.PartCode, p.PartType, p.PartName, p.Unit, p.PlanPrice).
		Scan(&p.PartID)
	if err != nil {
		return 0, r.handleDBError(err)
	}
	return p.PartID, nil
}

func (r *sqlRepository) Update(ctx context.Context, p *Part) error {
	tag, err := r.db.Exec(ctx, `
        UPDATE Parts
        SET PartCode = $1,
            PartType = $2,
            PartName = $3,
            Unit     = $4,
            PlanPrice = $5
        WHERE PartID = $6;
    `, p.PartCode, p.PartType, p.PartName, p.Unit, p.PlanPrice, p.PartID)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrPartNotFound
	}

	return nil
}

func (r *sqlRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `
        DELETE FROM Parts WHERE PartID = $1;
    `, id)

	if err != nil {
		return r.handleDBError(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrPartNotFound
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
			if strings.Contains(constraint, "partcode") ||
				strings.Contains(constraint, "part_code") {
				return ErrPartCodeExists
			}
		case "23502":
			column := strings.ToLower(pgErr.ColumnName)
			if strings.Contains(column, "partcode") ||
				strings.Contains(column, "part_code") {
				return ErrInvalidPartCode
			}
			if strings.Contains(column, "partname") ||
				strings.Contains(column, "part_name") {
				return ErrInvalidPartName
			}
			if strings.Contains(column, "unit") {
				return ErrInvalidUnit
			}
			return errors.New("required field cannot be null")
		case "23514":
			constraint := strings.ToLower(pgErr.ConstraintName)
			if strings.Contains(constraint, "planprice") ||
				strings.Contains(constraint, "plan_price") {
				return ErrInvalidPlanPrice
			}
			if strings.Contains(constraint, "parttype") ||
				strings.Contains(constraint, "part_type") {
				return ErrInvalidPartType
			}
			return errors.New("data validation failed")
		case "23503":
			return errors.New("referenced record does not exist")
		}
	}
	return err
}
