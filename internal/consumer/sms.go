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

type SMSWorker struct {
	name string
}

func NewSMSWorker() *SMSWorker {
	return &SMSWorker{name: "SMS"}
}

func (w *SMSWorker) Name() string {
	return w.name
}

func (w *SMSWorker) Handle(ctx context.Context, msg amqp.Delivery) error {
	var notif model.Notification
	if err := json.Unmarshal(msg.Body, &notif); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	log.Printf("----------------------------------------------------------")
	log.Printf("[CONSUMER:SMS] Processing notification for order %s", notif.OrderID)
	log.Printf("[CONSUMER:SMS] Sending SMS to %s", notif.Recipient)
	log.Printf("[CONSUMER:SMS] Message: %s", notif.Body)
	log.Printf("[CONSUMER:SMS] Via: Twilio / SMPP Gateway")

	time.Sleep(500 * time.Millisecond)

	log.Printf("[CONSUMER:SMS] SUCCESS: SMS sent to %s", notif.Recipient)
	log.Printf("----------------------------------------------------------")
	return nil
}
