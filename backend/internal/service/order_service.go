package service

import (
	"fullcycle3/backend/internal/models"
	"fullcycle3/backend/internal/repository"
)

// OrderService interface para serviços de order
type OrderService interface {
	ListOrders() ([]models.Order, error)
	CreateOrder(req models.CreateOrderRequest) (*models.Order, error)
}

// orderService implementação do service
type orderService struct {
	repo repository.OrderRepository
}

// NewOrderService cria uma nova instância do service
func NewOrderService(repo repository.OrderRepository) OrderService {
	return &orderService{repo: repo}
}

// ListOrders lista todas as orders
func (s *orderService) ListOrders() ([]models.Order, error) {
	return s.repo.ListOrders()
}

// CreateOrder cria uma nova order
func (s *orderService) CreateOrder(req models.CreateOrderRequest) (*models.Order, error) {
	order := models.NewOrder(req)

	err := s.repo.CreateOrder(order)
	if err != nil {
		return nil, err
	}

	return order, nil
}
