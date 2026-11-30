package models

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
	Count       int `json:"count"`
	WarehouseId string `json:"warehouse_id"`
	Image_url   string `json:"image_url,omitempty"`
}

type Metrics struct {
	TotalPrice int `json:"totalprice"`
	TotalCount int `json:"totalcount"`
}
