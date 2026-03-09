package models

import (
	"gorm.io/gorm"
	"time"
)

const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusShipped   = "shipped"
	StatusRejected  = "rejected"
	StatusCompleted = "completed"
)

type Order struct {
	gorm.Model

	CustomerName string  `json:"customer_name"`
	Payment      string  `json:"payment_method"`
	Status       string  `json:"status"`
	Total        float64 `json:"total"`

	ShippedAt    *time.Time `json:"shipped_at"`
	CompletedAt  *time.Time `json:"completed_at"`
    RejectAt     *time.Time `json:"reject_at"`
    RejectReason *string    `json:"reject_reason"`

	Items []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
}