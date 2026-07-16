package config

import (
	"os"
)

type Config struct {
	ServerPort    string
	DatabaseURL   string
	RabbitMQURL   string
	ExchangeName  string
	QueueSMS      string
	QueueEmail    string
	QueueFCM      string
	ConsumerCount int
}

func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8081"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/cache_demo?sslmode=disable"),
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		ExchangeName:  getEnv("EXCHANGE_NAME", "order.events"),
		QueueSMS:      getEnv("QUEUE_SMS", "order.notification.sms"),
		QueueEmail:    getEnv("QUEUE_EMAIL", "order.notification.email"),
		QueueFCM:      getEnv("QUEUE_FCM", "order.notification.fcm"),
		ConsumerCount: 2,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
