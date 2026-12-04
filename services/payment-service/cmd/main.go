package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/contracts/middleware"
	"github.com/Raditfiransah/orderflow/payment-service/internal/handler"
	"github.com/Raditfiransah/orderflow/payment-service/internal/repository"
	"github.com/Raditfiransah/orderflow/payment-service/internal/service"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	h := handler.NewPaymentHandler(service.NewPaymentService(repository.NewPaymentRepository(db)))
	router := gin.Default()
	router.Use(middleware.CORS())
	protected := router.Group("/api/v1", middleware.Auth(os.Getenv("JWT_SECRET")))
	protected.POST("/payments", h.Create)
	protected.GET("/payments/:id", h.Get)
	protected.POST("/payments/:id/refund", middleware.RequireRole("ADMIN", "SUPER_ADMIN"), h.Refund)
	router.GET("/health", h.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8006"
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
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
