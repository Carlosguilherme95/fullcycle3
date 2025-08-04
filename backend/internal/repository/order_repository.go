package repository

import (
	"database/sql"
	"fmt"
	"fullcycle3/backend/internal/models"
)

// OrderRepository interface para operações de banco de dados
type OrderRepository interface {
	ListOrders() ([]models.Order, error)
	CreateOrder(order *models.Order) error
}

// orderRepository implementação do repositório
type orderRepository struct {
	db *sql.DB
}

// NewOrderRepository cria uma nova instância do repositório
func NewOrderRepository(db *sql.DB) OrderRepository {
	return &orderRepository{db: db}
}

// ListOrders lista todas as orders
func (r *orderRepository) ListOrders() ([]models.Order, error) {
	query := `
		SELECT id, customer_name, product_name, quantity, total_price, status, created_at, updated_at
		FROM orders
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.CustomerName,
			&order.ProductName,
			&order.Quantity,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear order: %w", err)
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// CreateOrder cria uma nova order
func (r *orderRepository) CreateOrder(order *models.Order) error {
	query := `
		INSERT INTO orders (id, customer_name, product_name, quantity, total_price, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(query,
		order.ID,
		order.CustomerName,
		order.ProductName,
		order.Quantity,
		order.TotalPrice,
		order.Status,
		order.CreatedAt,
		order.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("erro ao criar order: %w", err)
	}

	return nil
}
