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
	CREATE TABLE IF NOT EXISTS users
	(
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) NOT NULL UNIQUE,
		password_hash VARCHAR(255) NOT NULL
		
	);
	CREATE TABLE IF NOT EXISTS warehouse
	(
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(75) NOT NULL,
		owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		UNIQUE(owner_id,name)

	);

	CREATE TABLE IF NOT EXISTS product
	(
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(100) NOT NULL,
		count INT NOT NULL DEFAULT 0,
		warehouse_id UUID NOT NULL REFERENCES warehouse(id) ON DELETE CASCADE,
		price NUMERIC(12,2),
		image_url TEXT

		
	)
	
	`)

	if err != nil {
		return nil, fmt.Errorf("%s : %w", op, err)
	}

	storage := Storage{
		Db: db,
	}

	return &storage, nil
}
