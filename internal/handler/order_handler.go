package handler

import (
	"ecommerce/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type orderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required"`
}

type createOrderReq struct {
	Items []orderItemInput `json:"items" binding:"required,min=1"`
}

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(s *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: s}
}

// CreateOrder 创建订单
//
//	@Summary		创建订单
//	@Tags			订单
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		createOrderReq	true	"订单信息"
//	@Success		201		{object}	model.Order
//	@Failure		400		{object}	map[string]string
//	@Router			/api/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID") // 由 JWT 中间件注入

	inputs := make([]service.OrderItemInput, len(req.Items))
	for i, item := range req.Items {
		inputs[i] = service.OrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	order, err := h.orderService.CreateOrder(userID, inputs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// PayOrder 支付订单
//
//	@Summary		支付订单
//	@Tags			订单
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		object{order_id=int}	true	"订单ID"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	map[string]string
//	@Router			/api/orders/pay [post]
func (h *OrderHandler) PayOrder(c *gin.Context) {
	var req struct {
		OrderID uint `json:"order_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.orderService.PayOrder(req.OrderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "pay success"})
}
