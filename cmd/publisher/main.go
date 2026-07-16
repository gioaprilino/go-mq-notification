package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-mq-notification/internal/config"
	"go-mq-notification/internal/handler"
	"go-mq-notification/internal/publisher"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Load()

	pubCfg := publisher.PublisherConfig{
		URL:          cfg.RabbitMQURL,
		ExchangeName: cfg.ExchangeName,
		QueueSMS:     cfg.QueueSMS,
		QueueEmail:   cfg.QueueEmail,
		QueueFCM:     cfg.QueueFCM,
	}

	pub, err := publisher.NewPublisher(pubCfg)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer pub.Close()

	log.Println("Connected to RabbitMQ")
	log.Printf("Exchange: %s (fanout)", cfg.ExchangeName)
	log.Printf("Queues: %s, %s, %s", cfg.QueueSMS, cfg.QueueEmail, cfg.QueueFCM)

	orderHandler := handler.NewOrderHandler(pub)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":"Go MQ Notification - Topik Khusus Modul 4 (Message Queue)","patterns":["Point-to-Point (Direct Queue)","Publish-Subscribe (Fanout Exchange)"],"endpoints":["POST /api/orders","POST /api/orders/bulk","POST /api/notifications/send"]}`))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/orders", orderHandler.CreateOrder)
		r.Post("/orders/bulk", orderHandler.CreateBulkOrders)
		r.Post("/notifications/send", orderHandler.SendDirectNotification)
	})

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Publisher API starting on port %s", cfg.ServerPort)
		log.Println("================================================")
		log.Println("  GO MQ NOTIFICATION - PUBLISHER")
		log.Println("  Topik Khusus - Modul 4 (Message Queue)")
		log.Println("================================================")
		log.Println()
		log.Println("  Endpoints:")
		log.Println("  [Pub-Sub]         POST /api/orders")
		log.Println("  [Bulk Pub-Sub]    POST /api/orders/bulk")
		log.Println("  [Point-to-Point]  POST /api/notifications/send")
		log.Println()

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down publisher...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(shutdownCtx)
	log.Println("Publisher stopped")
}
