package models

import (
	"time"

	"github.com/google/uuid"
)

// Order representa uma order no sistema
type Order struct {
	ID           string    `json:"id" db:"id"`
	CustomerName string    `json:"customer_name" db:"customer_name"`
	ProductName  string    `json:"product_name" db:"product_name"`
	Quantity     int       `json:"quantity" db:"quantity"`
	TotalPrice   float64   `json:"total_price" db:"total_price"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// CreateOrderRequest representa a requisição para criar uma order
type CreateOrderRequest struct {
	CustomerName string  `json:"customer_name" binding:"required"`
	ProductName  string  `json:"product_name" binding:"required"`
	Quantity     int     `json:"quantity" binding:"required,min=1"`
	TotalPrice   float64 `json:"total_price" binding:"required,min=0"`
	Status       string  `json:"status" binding:"required"`
}

// NewOrder cria uma nova instância de Order
func NewOrder(req CreateOrderRequest) *Order {
	return &Order{
		ID:           uuid.New().String(),
		CustomerName: req.CustomerName,
		ProductName:  req.ProductName,
		Quantity:     req.Quantity,
		TotalPrice:   req.TotalPrice,
		Status:       req.Status,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}
