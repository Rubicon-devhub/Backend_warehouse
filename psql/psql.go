package psql

import (
	"context"
	"database/sql"
	"fmt"
	
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Storage struct {
	Db *sql.DB
}

func New(ctx context.Context, ConnectionString string) (*Storage, error) {
	const op = "storage/psql/psql.go/new"

	db, err := sql.Open("pgx", ConnectionString)

	if err != nil {
		return nil, fmt.Errorf("%s:%w", op, err)
	}

	_, err = db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS warehouse
	(
		
	);
	CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);`)

	if err != nil {
		return nil, fmt.Errorf("%s : %w", op, err)
	}


	storage := Storage{
		Db: db,
	}

	return &storage, nil
}
