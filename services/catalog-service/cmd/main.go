package main

import (
	"context"
	"errors"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/handler"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/repository"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/service"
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
	h := handler.NewCatalogHandler(service.NewCatalogService(repository.NewProductRepository(db)))
	router := gin.Default()
	router.Use(middleware.CORS())
	protected := router.Group("/api/v1", middleware.Auth(os.Getenv("JWT_SECRET")))
	admin := middleware.RequireRole("ADMIN", "SUPER_ADMIN")
	protected.POST("/products", admin, h.Create)
	protected.PUT("/products/:id", admin, h.Update)
	protected.GET("/products", h.GetAll)
	protected.GET("/products/:id", h.GetByID)
	router.GET("/health", h.Health)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8004"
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
