package models


type User struct{
	Id string
	Email string
	Password string
}

type Warehouse struct{
	Id string
	Name string
	OwnerId string
}

type Product struct{
	Name string
	Count int
	WarehouseId string
	Image_url string
}