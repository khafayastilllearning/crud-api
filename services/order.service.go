package services

import (
	"errors"

	"crud-api/database"
	"crud-api/models"
)

type ItemRequest struct {
	ProductID uint `json:"product_id"`
	Quantity  int `json:"quantity"`
}

func CreateOrder(customer string, payment string, itemsReq []ItemRequest) (*models.Order, error) {

	tx := database.DB.Begin()

	order := models.Order{
		CustomerName: customer,
		Payment:      payment,
		Status:       models.StatusPending,
	}

	var total float64
	var items []models.OrderItem

	for _, item := range itemsReq {

		var product models.Product

		if err := tx.First(&product, item.ProductID).Error; err != nil {
			tx.Rollback()
			return nil, errors.New("product not found")
		}

		if product.Stock < item.Quantity {
			tx.Rollback()
			return nil, errors.New("not enough stock")
		}

		subtotal := product.Price * float64(item.Quantity)
		total += subtotal

		product.Stock -= item.Quantity
		tx.Save(&product)

		items = append(items, models.OrderItem{
			ProductID: product.ID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})
	}

	order.Total = total

	tx.Create(&order)

	for i := range items {
		items[i].OrderID = order.ID
		tx.Create(&items[i])
	}

	tx.Commit()

	order.Items = items

	return &order, nil
}