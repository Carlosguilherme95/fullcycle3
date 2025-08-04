package handlers

import (
	"context"
	"fullcycle3/backend/internal/service"
	// "fullcycle3/backend/proto"
)

// GrpcHandler handler para gRPC
type GrpcHandler struct {
	// proto.UnimplementedOrderServiceServer
	orderService service.OrderService
}

// NewGrpcHandler cria uma nova instância do handler gRPC
func NewGrpcHandler(orderService service.OrderService) *GrpcHandler {
	return &GrpcHandler{
		orderService: orderService,
	}
}

// ListOrders implementa o método ListOrders do gRPC
func (h *GrpcHandler) ListOrders(ctx context.Context, req interface{}) (interface{}, error) {
	orders, err := h.orderService.ListOrders()
	if err != nil {
		return nil, err
	}

	// Retornando orders sem conversão protobuf
	return orders, nil
}

// CreateOrder implementa o método CreateOrder do gRPC
func (h *GrpcHandler) CreateOrder(ctx context.Context, req interface{}) (interface{}, error) {
	// Método desabilitado - requer implementação protobuf
	return nil, nil
}
