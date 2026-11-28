package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Raditfiransah/orderflow/cart-service/internal/model"
	"github.com/Raditfiransah/orderflow/cart-service/internal/service"
)

type CartHandler struct {
	service *service.CartService
}

func NewCartHandler(service *service.CartService) *CartHandler { return &CartHandler{service: service} }

func (h *CartHandler) Get(c *gin.Context) {
	cart, err := h.service.Get(c.Request.Context(), c.Param("customer_id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *CartHandler) SetItem(c *gin.Context) {
	var item model.CartItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	customerID := c.Param("customer_id")
	item.ProductID = c.Param("product_id")
	cart, err := h.service.SetItem(c.Request.Context(), customerID, item)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *CartHandler) Clear(c *gin.Context) {
	if err := h.service.Clear(c.Request.Context(), c.Param("customer_id")); err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *CartHandler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func errorStatus(err error) int {
	var pgErr *pgconn.PgError
	if errors.Is(err, service.ErrInvalidInput) {
		return http.StatusBadRequest
	}
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}
