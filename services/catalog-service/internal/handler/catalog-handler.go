package handler

import (
	"errors"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/model"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"strconv"
)

type CatalogHandler struct{ service *service.CatalogService }

func NewCatalogHandler(s *service.CatalogService) *CatalogHandler { return &CatalogHandler{service: s} }

func (h *CatalogHandler) Create(c *gin.Context) {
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
func (h *CatalogHandler) Update(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	product.ID = c.Param("id")
	result, err := h.service.Update(c.Request.Context(), product)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *CatalogHandler) GetAll(c *gin.Context) {
	limit, offset := pagination(c)
	products, err := h.service.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}
func (h *CatalogHandler) GetByID(c *gin.Context) {
	product, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, product)
}
func (h *CatalogHandler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func pagination(c *gin.Context) (int, int) {
	limit, offset := 50, 0
	if value, err := strconv.Atoi(c.Query("limit")); err == nil && value > 0 {
		if value > 200 {
			value = 200
		}
		limit = value
	}
	if value, err := strconv.Atoi(c.Query("offset")); err == nil && value > 0 {
		offset = value
	}
	return limit, offset
}
func errorStatus(err error) int {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrProductNotFound), errors.Is(err, pgx.ErrNoRows):
		return http.StatusNotFound
	case errors.As(err, &pgErr) && (pgErr.Code == "22P02" || pgErr.Code == "23514"):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
