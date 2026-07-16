package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"go-mq-notification/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
)

type FCMWorker struct {
	name string
}

func NewFCMWorker() *FCMWorker {
	return &FCMWorker{name: "FCM"}
}

func (w *FCMWorker) Name() string {
	return w.name
}

func (w *FCMWorker) Handle(ctx context.Context, msg amqp.Delivery) error {
	var notif model.Notification
	if err := json.Unmarshal(msg.Body, &notif); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	log.Printf("----------------------------------------------------------")
	log.Printf("[CONSUMER:FCM] Processing notification for order %s", notif.OrderID)
	log.Printf("[CONSUMER:FCM] Sending Push Notification to %s", notif.Recipient)
	log.Printf("[CONSUMER:FCM] Title: %s", notif.Title)
	log.Printf("[CONSUMER:FCM] Body: %s", notif.Body)
	log.Printf("[CONSUMER:FCM] Via: Firebase Cloud Messaging (FCM)")

	time.Sleep(300 * time.Millisecond)

	log.Printf("[CONSUMER:FCM] SUCCESS: Push notification sent to %s", notif.Recipient)
	log.Printf("----------------------------------------------------------")
	return nil
}
