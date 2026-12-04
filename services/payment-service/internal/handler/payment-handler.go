package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Raditfiransah/orderflow/contracts/middleware"
	"github.com/Raditfiransah/orderflow/payment-service/internal/client"
	"github.com/Raditfiransah/orderflow/payment-service/internal/model"
	"github.com/Raditfiransah/orderflow/payment-service/internal/service"
)

type PaymentHandler struct{ service *service.PaymentService }

func NewPaymentHandler(s *service.PaymentService) *PaymentHandler { return &PaymentHandler{service: s} }

func (h *PaymentHandler) Create(c *gin.Context) {
	if middleware.IsAdmin(c) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admins cannot create payments"})
		return
	}
	var req model.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, ok := middleware.UserID(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	req.CustomerID = userID
	payment, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, payment)
}

func (h *PaymentHandler) Get(c *gin.Context) {
	payment, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	if !middleware.IsAdmin(c) {
		userID, _ := middleware.UserID(c)
		if payment.CustomerID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}
	c.JSON(http.StatusOK, payment)
}

func (h *PaymentHandler) GetByOrder(c *gin.Context) {
	payment, err := h.service.GetByOrder(c.Request.Context(), c.Query("order_id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	if !middleware.IsAdmin(c) {
		userID, _ := middleware.UserID(c)
		if payment.CustomerID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}
	c.JSON(http.StatusOK, payment)
}

func (h *PaymentHandler) Refund(c *gin.Context) {
	var req model.RefundRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	payment, err := h.service.Refund(c.Request.Context(), c.Param("id"), req.RestockItems)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}

func (h *PaymentHandler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func errorStatus(err error) int {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, service.ErrPaymentDeclined):
		return http.StatusPaymentRequired
	case errors.Is(err, service.ErrAmountMismatch),
		errors.Is(err, service.ErrCurrencyMismatch),
		errors.Is(err, service.ErrOrderNotPayable),
		errors.Is(err, service.ErrOrderNotRefundable),
		errors.Is(err, service.ErrAlreadyRefunded):
		return http.StatusConflict
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, pgx.ErrNoRows),
		errors.Is(err, client.ErrOrderNotFound),
		errors.Is(err, service.ErrPaymentNotFound):
		return http.StatusNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "22P02":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
