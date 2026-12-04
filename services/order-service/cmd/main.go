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

	"github.com/Raditfiransah/orderflow/order-service/internal/client"
	"github.com/Raditfiransah/orderflow/order-service/internal/handler"
	"github.com/Raditfiransah/orderflow/order-service/internal/messaging"
	"github.com/Raditfiransah/orderflow/order-service/internal/repository"
	"github.com/Raditfiransah/orderflow/order-service/internal/service"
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

	inventoryURL := os.Getenv("INVENTORY_URL")
	if inventoryURL == "" {
		inventoryURL = "http://localhost:8002"
	}
	inventoryToken := os.Getenv("ORDER_INVENTORY_INTERNAL_TOKEN")
	if len(inventoryToken) < 32 {
		log.Fatal("ORDER_INVENTORY_INTERNAL_TOKEN (at least 32 characters) is required")
	}
	paymentToken := os.Getenv("PAYMENT_ORDER_INTERNAL_TOKEN")
	if len(paymentToken) < 32 {
		log.Fatal("PAYMENT_ORDER_INTERNAL_TOKEN (at least 32 characters) is required")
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

	repo := repository.NewOrderRepository(db)
	svc := service.NewOrderService(repo, publisher, client.NewInventory(inventoryURL, inventoryToken))
	h := handler.NewOrderHandler(svc)

	consumer := bus.NewConsumer(
		rabbitURL,
		"order.inventory-result",
		[]string{events.InventoryReserved, events.InventoryRejected},
		messaging.InventoryResultHandler(svc),
	)
	go consumer.Run(ctx)

	paymentConsumer := bus.NewConsumer(
		rabbitURL,
		"order.payment-result",
		[]string{events.PaymentVerified, events.PaymentRefunded, events.PaymentFailed},
		messaging.PaymentResultHandler(svc),
	)
	go paymentConsumer.Run(ctx)

	go expireLoop(ctx, svc)

	router := gin.Default()
	router.Use(middleware.CORS())
	protected := router.Group("/api/v1", middleware.Auth(os.Getenv("JWT_SECRET")))

	protected.POST("/orders", h.CreateOrder)
	protected.GET("/orders", h.GetAllOrders)
	protected.GET("/orders/:id", h.GetOrderByID)
	protected.GET("/orders/:id/status", h.GetOrderStatus)
	protected.POST("/orders/:id/refund-request", h.RequestRefund)
	protected.POST("/orders/:id/cancel", h.CancelOrder)
	protected.POST("/orders/:id/return-received", middleware.RequireRole("ADMIN", "SUPER_ADMIN"), h.MarkReturnReceived)

	internal := router.Group("/internal", middleware.InternalToken(paymentToken))
	internal.GET("/orders/:id/payment-context", h.GetPaymentContext)

	router.GET("/health", h.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}

	serve(router, port, ctx)
}

// expireLoop closes unpaid orders past their TTL. Each tick is independent so a transient database error
// does not stop the loop.
func expireLoop(ctx context.Context, svc *service.OrderService) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := svc.ExpireOrders(ctx); err != nil {
				log.Printf("expire orders: %v", err)
			}
		}
	}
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
