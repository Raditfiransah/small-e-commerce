package main

import (
	"context"
	"errors"
	"github.com/Raditfiransah/orderflow/contracts/middleware"
	"github.com/Raditfiransah/orderflow/user-service/internal/handler"
	"github.com/Raditfiransah/orderflow/user-service/internal/repository"
	"github.com/Raditfiransah/orderflow/user-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	internalToken := os.Getenv("AUTH_USER_INTERNAL_TOKEN")
	if len(internalToken) < 32 {
		log.Fatal("AUTH_USER_INTERNAL_TOKEN (at least 32 characters) is required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()
	h := handler.NewUserHandler(service.NewUserService(repository.NewUserRepository(db)))
	router := gin.Default()
	router.Use(middleware.CORS())
	protected := router.Group("/api/v1", middleware.Auth(os.Getenv("JWT_SECRET")))
	internal := router.Group("/internal", middleware.InternalToken(internalToken))
	router.POST("/api/v1/users/register", h.Register)
	internal.POST("/users", h.CreatePrivileged)
	internal.GET("/users/by-email/:email", h.Credentials)
	internal.GET("/users/:id/credentials", h.CredentialsByID)
	protected.GET("/users/:id", middleware.RequireOwner("id"), h.Get)
	router.GET("/health", h.Health)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8007"
	}
	serve(router, port, ctx)
}
func serve(router *gin.Engine, port string, ctx context.Context) {
	srv := &http.Server{Addr: ":" + port, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
