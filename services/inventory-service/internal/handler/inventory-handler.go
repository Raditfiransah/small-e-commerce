package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/service"
)

type InventoryHandler struct {
	service *service.InventoryService
}

func NewInventoryHandler(service *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (h *InventoryHandler) Create(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Create(c.Request.Context(), product)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *InventoryHandler) GetAll(c *gin.Context) {
	limit, offset := pagination(c)

	products, err := h.service.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}

func (h *InventoryHandler) GetByID(c *gin.Context) {
	product, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *InventoryHandler) GetPrice(c *gin.Context) {
	id := c.Param("id")
	price, currency, err := h.service.GetItemPrice(c.Request.Context(), id, "")
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id, "price": price, "currency": currency})
}

func (h *InventoryHandler) AllocateStock(c *gin.Context) {
	var request struct {
		VariantID string `json:"variant_id"`
		Quantity  int    `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	variant, err := h.service.AllocateStock(c.Request.Context(), c.Param("id"), request.VariantID, request.Quantity)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, variant)
}

func (h *InventoryHandler) GetItemPrice(c *gin.Context) {
	price, currency, err := h.service.GetItemPrice(c.Request.Context(), c.Query("product_id"), c.Query("variant_id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"price": price, "currency": currency})
}

func (h *InventoryHandler) Sync(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.service.SyncProduct(c.Request.Context(), product)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *InventoryHandler) CreateVariant(c *gin.Context) {
	var variant model.Variant
	if err := c.ShouldBindJSON(&variant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	variant.ProductID = c.Param("id")
	result, err := h.service.CreateVariant(c.Request.Context(), variant)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *InventoryHandler) GetVariant(c *gin.Context) {
	variant, err := h.service.GetVariant(c.Request.Context(), c.Param("variant_id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, variant)
}

func (h *InventoryHandler) UpdateStock(c *gin.Context) {
	var request struct {
		QuantityDelta int `json:"quantity_delta"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.service.AdjustStock(c.Request.Context(), c.Param("id"), request.QuantityDelta)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *InventoryHandler) UpdateVariantStock(c *gin.Context) {
	var request struct {
		QuantityDelta int `json:"quantity_delta"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	variant, err := h.service.AdjustVariantStock(c.Request.Context(), c.Param("variant_id"), request.QuantityDelta)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, variant)
}

func (h *InventoryHandler) Health(c *gin.Context) {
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
	case errors.Is(err, service.ErrInvalidInput), errors.Is(err, service.ErrVariantRequired):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrStockBelowZero):
		return http.StatusConflict
	case errors.Is(err, service.ErrProductNotFound), errors.Is(err, service.ErrVariantNotFound), errors.Is(err, pgx.ErrNoRows):
		return http.StatusNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "22P02":
		return http.StatusBadRequest
	case errors.As(err, &pgErr) && (pgErr.Code == "23514" || pgErr.Code == "23505"):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}
