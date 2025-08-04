package handlers

import (
	"fullcycle3/backend/internal/models"
	"fullcycle3/backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RestHandler handler para APIs REST
type RestHandler struct {
	orderService service.OrderService
}

// NewRestHandler cria uma nova instância do handler REST
func NewRestHandler(orderService service.OrderService) *RestHandler {
	return &RestHandler{
		orderService: orderService,
	}
}

// ListOrders lista todas as orders via REST
func (h *RestHandler) ListOrders(c *gin.Context) {
	orders, err := h.orderService.ListOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Erro ao listar orders: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"count":  len(orders),
	})
}

// CreateOrder cria uma nova order via REST
func (h *RestHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Dados inválidos: " + err.Error(),
		})
		return
	}

	order, err := h.orderService.CreateOrder(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Erro ao criar order: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order criada com sucesso",
		"order":   order,
	})
}

// HealthCheck endpoint de health check
func (h *RestHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Serviço funcionando corretamente",
	})
}
