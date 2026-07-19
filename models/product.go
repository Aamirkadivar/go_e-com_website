package models

import (
	"time"
)

type Product struct {
	ID          string  `gorm:"primaryKey" json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Order struct {
	ID            string      `gorm:"primaryKey" json:"id"`
	TotalAmount   float64     `json:"total_amount"`
	Status        string      `json:"status"` // e.g., "pending", "completed", "cancelled"
	Items         []OrderItem `json:"items"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type OrderItem struct {
	ID        uint    `gorm:"primaryKey"`
	OrderID   string  `json:"order_id"`
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"` // Price at the time of purchase
	Order     Order   `gorm:"foreignKey:OrderID"`
}
