package psql

import (
	"context"
	"database/sql"
	"fmt"
	"server/Internal/models"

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
		sumPrice NUMERIC(12,2),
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

func (s *Storage) Registration(email string, passwd_hash string, ctx context.Context) error {
	const op = "storage/psql/psql.go/Registragion"

	_, err := s.Db.ExecContext(ctx, `
		INSERT INTO users (email,password_hash)
		VALUES ($1,$2)
	`, email, passwd_hash)
	if err != nil {
		return fmt.Errorf("%v  Insert failed %s", op, err)
	}

	return nil
}

func (s *Storage) GetUserByEmail(email string, ctx context.Context) (models.User, error) {
	const op = "storage/psql/psql.go/GetUserByEmail"
	var user models.User
	err := s.Db.QueryRowContext(ctx, `SELECT id,email,password_hash FROM users WHERE email=$1`, email).Scan(&user.Id, &user.Email, &user.Password)
	if err != nil {
		return user, fmt.Errorf("%v failed query %s", op, err)
	}

	return user, nil
}

func (s *Storage) CreateWarehouse(ownerId string, ctx context.Context, WarehouseName string) (string, error) {
	const op = "storage/psql/psql.go/CreateWarehouse"
	var id string
	err := s.Db.QueryRowContext(ctx, `INSERT INTO warehouse (name,owner_id) VALUES ($1,$2) RETURNING id`, WarehouseName, ownerId).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("%v Error query %s", op, err)
	}
	return id, nil

}

func (s *Storage) GetAllWarehouseFromUserId(owner_id string, ctx context.Context) ([]models.Warehouse, error) {
	const op = "storage/psql/psql.go/GetAllWarehouseFromUserId"
	var AllWarehouse []models.Warehouse

	rows, err := s.Db.QueryContext(ctx, `SELECT * FROM warehouse WHERE owner_id = $1`, owner_id)

	if err != nil {
		return AllWarehouse, fmt.Errorf("Error query: %s", err)
	}
	defer rows.Close()
	for rows.Next() {
		var warehouse models.Warehouse

		if err := rows.Scan(&warehouse.Id, &warehouse.Name); err != nil {
			fmt.Printf("%v error iteration: %s", op, err)
			continue
		}
		AllWarehouse = append(AllWarehouse, warehouse)
	}

	if err := rows.Err(); err != nil {
		return AllWarehouse, fmt.Errorf("Error read rows: %s", err)
	}
	return AllWarehouse, nil
}

func (s *Storage) CreateProduct(nameProduct string, count int, warehouseId string, price string, imageUrl string, ctx context.Context) (string, error) {
	const op = "storage/psql/psql.go/CreateProduct"
	var id string
	err := s.Db.QueryRowContext(ctx, `INSERT INTO product (name,count,warehouse_id,price,image_url) VALUES ($1,$2,$3,$4,$5) RETURNING id`, nameProduct, count, warehouseId, price, imageUrl).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("%v Query failed: %s", op, err)
	}
	return id, nil
}

func (s *Storage) GetProduct(ownerId string, warehouse_id string, ctx context.Context) ([]models.Product, error) {
	const op = "storage/psql/psql.go/GetProduct"

	var products []models.Product

	args := []any{ownerId}

	query := `
	SELECT * FROM product p
	JOIN warehouse w ON p.warehouse_id = w.id
	WHERE w.owner_id = $1
	`
	if warehouse_id != "" {
		query += ` AND w.id = $2`
		args = append(args, warehouse_id)
	}

	rows, err := s.Db.QueryContext(ctx, query, args...)
	if err != nil {
		return products, fmt.Errorf("%v Error query: %s", op, err)
	}

	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.Name, &product.Count, &product.WarehouseId, &product.Image_url); err != nil {
			fmt.Println("Error iteration: ", err)
			continue
		}
		products = append(products, product)

		if err := rows.Err(); err != nil {
			return products, fmt.Errorf("Error read rows: %s", err)
		}
	}
	return products, nil
}

func (s *Storage) GetMetrics(ctx context.Context, ownerId string, warehouseId string) (models.Metrics, error) {
	const op = "storage/psql/psql.go/GetMetrics"
	var metric models.Metrics

	query := `
	SELECT
		COALESCE(SUM(p.count),0)::int,
		COALESCE(SUM(p.count * p.price),0)::float8
	FROM product p
	JOIN warehouse w ON p.warehouse_id = w.id
	WHERE w.owner_id = $1
	`
	args := []any{ownerId}

	if warehouseId != "" {
		query += ` AND w.id = $2`
		args = append(args, warehouseId)
	}
	err := s.Db.QueryRowContext(ctx, query, args...).Scan(&metric.TotalCount, &metric.TotalPrice)
	if err != nil {
		return metric, fmt.Errorf("%v Query failed: %s", op, err)
	}

	return metric, nil

}
