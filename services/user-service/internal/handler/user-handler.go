package handler

import (
	"errors"
	"github.com/Raditfiransah/orderflow/user-service/internal/model"
	"github.com/Raditfiransah/orderflow/user-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
)

type UserHandler struct{ service *service.UserService }

func NewUserHandler(s *service.UserService) *UserHandler { return &UserHandler{service: s} }

func (h *UserHandler) Register(c *gin.Context)         { h.create(c, false) }
func (h *UserHandler) CreatePrivileged(c *gin.Context) { h.create(c, true) }
func (h *UserHandler) create(c *gin.Context, privileged bool) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.service.Create(c.Request.Context(), req, privileged)
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}
func (h *UserHandler) Get(c *gin.Context) {
	user, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}
func (h *UserHandler) Credentials(c *gin.Context) {
	credentials, err := h.service.Credentials(c.Request.Context(), c.Param("email"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, credentials)
}
func (h *UserHandler) CredentialsByID(c *gin.Context) {
	credentials, err := h.service.CredentialsByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(errorStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, credentials)
}
func (h *UserHandler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func errorStatus(err error) int {
	var pgErr *pgconn.PgError
	if errors.Is(err, service.ErrInvalidInput) {
		return http.StatusBadRequest
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusNotFound
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}
