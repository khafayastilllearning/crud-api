package models

type ProductStatus string

const (
	ProductAvailable ProductStatus = "available"
	ProductOrdered   ProductStatus = "ordered"
	ProductShipped   ProductStatus = "shipped"
)

type Product struct {
	
	ID     uint          `json:"id" gorm:"primaryKey"`
	Name   string        `json:"name"`
	Price  float64       `json:"price"`
	Status ProductStatus `json:"status"`
	Image  string        `json:"image"`
	Stock  int           `json:"stock"`
}