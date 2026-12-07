package models

import "errors"

var ErrWarehouseNotFound = errors.New("warehouse not found")

type User struct {
	Id       string
	Email    string
	Password string
}

type Warehouse struct {
	Id      string
	Name    string
	OwnerId string
}

type Product struct {
	Name        string `json:"name"`
	Count       int    `json:"count"`
	WarehouseId string `json:"warehouse_id"`
	Image_url   string `json:"image_url,omitempty"`
}

type Metrics struct {
	TotalPrice float64 `json:"totalprice"`
	TotalCount int     `json:"totalcount"`
}

// InvoiceItem — одна позиция из PDF-накладной.
type InvoiceItem struct {
	Name  string `json:"name"`            // обязательное (NOT NULL)
	Count int    `json:"count"`           // в БД DEFAULT 0
	Price string `json:"price,omitempty"` // NUMERIC(12,2), может быть пустым
}
