package routine

import (
	"context"
	"database/sql"
)

type Repository interface {
	Create(ctx context.Context, routine *Routine) error

	GetAll(ctx context.Context) ([]*Routine, error)
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{
		db: db,
	}
}

func (r *postgresRepository) Create(ctx context.Context, routine *Routine) error {
	const query = `
		INSERT INTO routines (name, repeat)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		routine.Name,
		routine.Repeat,
	).Scan(
		&routine.ID,
		&routine.CreatedAt,
	)
}

func (r *postgresRepository) GetAll(ctx context.Context) ([]*Routine, error) {
	const query = `
		SELECT id, name, repeat, created_at
		FROM routines
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	routines := make([]*Routine, 0)

	for rows.Next() {
		routine := &Routine{}

		if err := rows.Scan(
			&routine.ID,
			&routine.Name,
			&routine.Repeat,
			&routine.CreatedAt,
		); err != nil {
			return nil, err
		}

		routines = append(routines, routine)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return routines, nil
}
