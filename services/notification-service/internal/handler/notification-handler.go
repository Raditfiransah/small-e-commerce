package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Raditfiransah/orderflow/notification-service/internal/service"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

func (h *NotificationHandler) GetAll(c *gin.Context) {
	limit, offset := pagination(c)

	notifications, err := h.service.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

func (h *NotificationHandler) GetByID(c *gin.Context) {
	notification, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notification)
}

func (h *NotificationHandler) Health(c *gin.Context) {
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
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrNotificationNotFound), errors.Is(err, pgx.ErrNoRows):
		return http.StatusNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "22P02":
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}
