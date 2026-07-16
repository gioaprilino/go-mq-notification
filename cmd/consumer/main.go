package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go-mq-notification/internal/config"
	"go-mq-notification/internal/consumer"
)

func main() {
	cfg := config.Load()

	smsWorker := consumer.NewSMSWorker()
	emailWorker := consumer.NewEmailWorker()
	fcmWorker := consumer.NewFCMWorker()

	queues := []struct {
		name     string
		handlers []consumer.MessageHandler
	}{
		{cfg.QueueSMS, []consumer.MessageHandler{smsWorker}},
		{cfg.QueueEmail, []consumer.MessageHandler{emailWorker}},
		{cfg.QueueFCM, []consumer.MessageHandler{fcmWorker}},
	}

	var pools []*consumer.WorkerPool
	for _, q := range queues {
		wp, err := consumer.NewWorkerPool(
			cfg.RabbitMQURL,
			q.name,
			q.handlers,
			cfg.ConsumerCount,
		)
		if err != nil {
			log.Fatalf("Failed to create worker pool for %s: %v", q.name, err)
		}
		pools = append(pools, wp)
		wp.Start()
	}

	log.Println("================================================")
	log.Println("  GO MQ NOTIFICATION - CONSUMERS")
	log.Println("  Topik Khusus - Modul 4 (Message Queue)")
	log.Println("================================================")
	log.Println()
	log.Printf("  Queues:")
	log.Printf("  → %s  (SMS workers)", cfg.QueueSMS)
	log.Printf("  → %s  (Email workers)", cfg.QueueEmail)
	log.Printf("  → %s  (FCM workers)", cfg.QueueFCM)
	log.Printf("  Concurrency: %d per queue", cfg.ConsumerCount)
	log.Println()
	log.Println("  Waiting for messages... Press Ctrl+C to stop.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down consumers...")
	for _, wp := range pools {
		wp.Close()
	}
	log.Println("Consumers stopped")
}
