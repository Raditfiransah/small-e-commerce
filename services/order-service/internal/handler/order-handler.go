package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Raditfiransah/orderflow/contracts/middleware"
	"github.com/Raditfiransah/orderflow/order-service/internal/client"
	"github.com/Raditfiransah/orderflow/order-service/internal/model"
	"github.com/Raditfiransah/orderflow/order-service/internal/service"
)

type OrderHandler struct {
	service *service.OrderService
}

func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !middleware.IsAdmin(c) {
		userID, ok := middleware.UserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		req.CustomerID = userID
	}

	order, err := h.service.CreateOrder(c.Request.Context(), req)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	limit, offset := pagination(c)

	var orders []model.Order
	var err error
	if middleware.IsAdmin(c) {
		orders, err = h.service.GetAllOrders(c.Request.Context(), limit, offset)
	} else {
		userID, ok := middleware.UserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		orders, err = h.service.GetCustomerOrders(c.Request.Context(), userID, limit, offset)
	}
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	order, err := h.service.GetOrderByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	if !middleware.IsAdmin(c) {
		userID, _ := middleware.UserID(c)
		if order.CustomerID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) GetOrderStatus(c *gin.Context) {
	id := c.Param("id")

	if !middleware.IsAdmin(c) {
		order, err := h.service.GetOrderByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(errorStatus(err), gin.H{"error": err.Error()})
			return
		}
		userID, _ := middleware.UserID(c)
		if order.CustomerID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}

	status, err := h.service.GetOrderStatus(c.Request.Context(), id)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order_id": id, "status": status})
}

func (h *OrderHandler) RequestRefund(c *gin.Context) {
	var req model.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, ok := middleware.UserID(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	order, err := h.service.RequestRefund(c.Request.Context(), c.Param("id"), userID, req.Reason)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	order, err := h.service.CancelOrder(c.Request.Context(), c.Param("id"), userID, middleware.IsAdmin(c))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) MarkReturnReceived(c *gin.Context) {
	order, err := h.service.MarkReturnReceived(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) GetPaymentContext(c *gin.Context) {
	context, err := h.service.GetPaymentContext(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, context)
}

func (h *OrderHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

const (
	defaultLimit = 50
	maxLimit     = 200
)

// pagination reads ?limit=&offset=, clamping the page size so a list cannot ask for the whole table.
func pagination(c *gin.Context) (limit, offset int) {
	limit, offset = defaultLimit, 0
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		limit = min(v, maxLimit)
	}
	if v, err := strconv.Atoi(c.Query("offset")); err == nil && v > 0 {
		offset = v
	}

	return limit, offset
}

func errorStatus(err error) int {
	var pgErr *pgconn.PgError

	switch {
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, service.ErrInvalidState), errors.Is(err, service.ErrPaymentMismatch):
		return http.StatusConflict
	case errors.Is(err, service.ErrInvalidInput), errors.Is(err, client.ErrVariantRequired):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrOrderNotFound), errors.Is(err, pgx.ErrNoRows):
		return http.StatusNotFound
	case errors.Is(err, client.ErrProductNotFound):
		return http.StatusNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "22P02":
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}
