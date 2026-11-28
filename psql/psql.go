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

func (s *Storage) CreateWarehouse(ownerId string, ctx context.Context, WarehouseName string) error {
	const op = "storage/psql/psql.go/CreateWarehouse"

	_, err := s.Db.ExecContext(ctx, `INSERT INTO warehouse (name,owner_id) VALUES ($1,$2)`, WarehouseName, ownerId)
	if err != nil {
		return fmt.Errorf("%v Error query %s", op, err)
	}
	return nil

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

		if err := rows.Scan(&warehouse.Id, &warehouse.Name, &warehouse.OwnerId); err != nil {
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

func (s *Storage) GetProduct(id string, ctx context.Context) (models.Product, error) {
	const op = "storage/psql/psql.go/GetProduct"

	var prod models.Product
	err := s.Db.QueryRowContext(ctx, `SELECT * FROM product WHERE id = $1`, id).Scan(&prod.Name, &prod.Count, &prod.WarehouseId, &prod.Image_url)
	if err != nil {
		return prod, fmt.Errorf("%v error query: %s", op, err)
	}

	return prod, nil
}
func (s *Storage) AllproductCount(warehouseId string,ctx context.Context)(int,error){
	const op = "storage/psql/psql.go/AllproductCount"
	var count int
	err:= s.Db.QueryRowContext(ctx,`SELECT sum(count) FROM product WHERE warehouse_id = $1`,warehouseId).Scan(&count)
	if err != nil{
		return 0,fmt.Errorf("%v failed query: %s",op,err)
	}

	return count,nil
}

func (s *Storage) ProductSumPrice(warehouseId string,ctx context.Context)(int,error){
	const op = "storage/psql/psql.go/ProductSumPrice"
	var sumPrice int
	err:= s.Db.QueryRowContext(ctx,`SELECT sum(price) FROM product WHERE warehouse_id = $1`,warehouseId).Scan(&sumPrice)
	if err != nil{
		return 0,fmt.Errorf("%v failed query: %s",op,err)
	}

	return sumPrice,nil
}

