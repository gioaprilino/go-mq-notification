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

type EmailWorker struct {
	name string
}

func NewEmailWorker() *EmailWorker {
	return &EmailWorker{name: "Email"}
}

func (w *EmailWorker) Name() string {
	return w.name
}

func (w *EmailWorker) Handle(ctx context.Context, msg amqp.Delivery) error {
	var notif model.Notification
	if err := json.Unmarshal(msg.Body, &notif); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	log.Printf("----------------------------------------------------------")
	log.Printf("[CONSUMER:EMAIL] Processing notification for order %s", notif.OrderID)
	log.Printf("[CONSUMER:EMAIL] Sending Email to %s", notif.Recipient)
	log.Printf("[CONSUMER:EMAIL] Subject: %s", notif.Title)
	log.Printf("[CONSUMER:EMAIL] Body:\n%s", notif.Body)
	log.Printf("[CONSUMER:EMAIL] Via: SMTP / SendGrid / Mailgun")

	time.Sleep(800 * time.Millisecond)

	log.Printf("[CONSUMER:EMAIL] SUCCESS: Email sent to %s", notif.Recipient)
	log.Printf("----------------------------------------------------------")
	return nil
}
