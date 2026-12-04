package main

import (
	"context"
	"errors"
	"github.com/Raditfiransah/orderflow/auth-service/internal/client"
	"github.com/Raditfiransah/orderflow/auth-service/internal/handler"
	"github.com/Raditfiransah/orderflow/auth-service/internal/repository"
	"github.com/Raditfiransah/orderflow/auth-service/internal/service"
	"github.com/Raditfiransah/orderflow/contracts/middleware"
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
	secret := os.Getenv("JWT_SECRET")
	users := os.Getenv("USER_SERVICE_URL")
	internalToken := os.Getenv("AUTH_USER_INTERNAL_TOKEN")
	if url == "" || len(secret) < 32 || users == "" {
		log.Fatal("DATABASE_URL, USER_SERVICE_URL, and JWT_SECRET (at least 32 characters) are required")
	}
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
	h := handler.NewAuthHandler(service.NewAuthService(repository.NewAuthRepository(db), client.NewUserClient(users, internalToken), secret))
	router := gin.Default()
	router.Use(middleware.CORS())
	router.POST("/api/v1/auth/register", h.Register)
	router.POST("/api/v1/auth/login", h.Login)
	router.POST("/api/v1/auth/refresh", h.Refresh)
	router.GET("/api/v1/auth/validate", h.Validate)
	router.GET("/health", h.Health)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8008"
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
