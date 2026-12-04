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

	"github.com/Raditfiransah/orderflow/contracts/bus"
	"github.com/Raditfiransah/orderflow/contracts/events"
	"github.com/Raditfiransah/orderflow/contracts/middleware"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/handler"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/messaging"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/repository"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/service"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		log.Fatal("RABBITMQ_URL is required")
	}
	internalToken := os.Getenv("ORDER_INVENTORY_INTERNAL_TOKEN")
	if len(internalToken) < 32 {
		log.Fatal("ORDER_INVENTORY_INTERNAL_TOKEN (at least 32 characters) is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	publisher, err := bus.NewPublisher(rabbitURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer publisher.Close()

	repo := repository.NewInventoryRepository(db)
	svc := service.NewInventoryService(repo)
	h := handler.NewInventoryHandler(svc)

	consumer := bus.NewConsumer(
		rabbitURL,
		"inventory.order-created",
		[]string{events.OrderCreated},
		messaging.OrderCreatedHandler(svc, publisher),
	)
	go consumer.Run(ctx)

	releaseConsumer := bus.NewConsumer(
		rabbitURL,
		"inventory.order-stock-release",
		[]string{events.OrderStockRelease},
		messaging.OrderStockReleaseHandler(svc),
	)
	go releaseConsumer.Run(ctx)

	router := gin.Default()
	router.Use(middleware.CORS())
	protected := router.Group("/api/v1", middleware.Auth(os.Getenv("JWT_SECRET")))

	admin := middleware.RequireRole("ADMIN", "SUPER_ADMIN")
	protected.POST("/products", admin, h.Create)
	protected.POST("/products/sync", admin, h.Sync)
	protected.GET("/products", h.GetAll)
	protected.GET("/products/:id", h.GetByID)
	protected.POST("/products/:id/variants", admin, h.CreateVariant)
	protected.GET("/variants/:variant_id", h.GetVariant)
	protected.PATCH("/products/:id/stock", admin, h.UpdateStock)
	protected.POST("/products/:id/allocate-stock", admin, h.AllocateStock)
	protected.PATCH("/variants/:variant_id/stock", admin, h.UpdateVariantStock)

	internal := router.Group("/internal", middleware.InternalToken(internalToken))
	internal.GET("/products/:id/price", h.GetPrice)
	internal.GET("/items/price", h.GetItemPrice)

	router.GET("/health", h.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}

	serve(router, port, ctx)
}

// serve runs the HTTP server until ctx is cancelled, then drains in-flight requests so a restart does
// not cut them off.
func serve(router *gin.Engine, port string, ctx context.Context) {
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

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
