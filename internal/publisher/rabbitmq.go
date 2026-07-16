package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"go-mq-notification/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     PublisherConfig
}

type PublisherConfig struct {
	URL          string
	ExchangeName string
	QueueSMS     string
	QueueEmail   string
	QueueFCM     string
}

func NewPublisher(cfg PublisherConfig) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}

	if err := ch.ExchangeDeclare(
		cfg.ExchangeName,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		conn.Close()
		return nil, fmt.Errorf("declare exchange: %w", err)
	}

	queues := []string{cfg.QueueSMS, cfg.QueueEmail, cfg.QueueFCM}
	for _, q := range queues {
		_, err := ch.QueueDeclare(q, true, false, false, false, nil)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("declare queue %s: %w", q, err)
		}
		err = ch.QueueBind(q, "", cfg.ExchangeName, false, nil)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("bind queue %s: %w", q, err)
		}
	}

	return &RabbitMQPublisher{
		conn:    conn,
		channel: ch,
		cfg:     cfg,
	}, nil
}

func (p *RabbitMQPublisher) PublishOrderEvent(ctx context.Context, order *model.Order) error {
	notifications := buildNotifications(order)

	for _, notif := range notifications {
		data, err := json.Marshal(notif)
		if err != nil {
			return fmt.Errorf("marshal notification: %w", err)
		}

		ctxPub, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		err = p.channel.PublishWithContext(ctxPub,
			p.cfg.ExchangeName,
			"",
			false,
			false,
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Timestamp:    time.Now(),
				Body:         data,
			},
		)
		if err != nil {
			return fmt.Errorf("publish message: %w", err)
		}

		log.Printf("[PUBLISHER] Order %s → Exchange '%s' → Queue '%s' | %s → %s",
			order.ID, p.cfg.ExchangeName, notif.Channel,
			notif.Channel, notif.Recipient)
	}

	return nil
}

func (p *RabbitMQPublisher) PublishDirect(ctx context.Context, notif *model.Notification) error {
	data, err := json.Marshal(notif)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	queue := p.queueForChannel(notif.Channel)

	ctxPub, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = p.channel.PublishWithContext(ctxPub,
		"",
		queue,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         data,
		},
	)
	if err != nil {
		return fmt.Errorf("publish direct: %w", err)
	}

	log.Printf("[PUBLISHER] Direct → Queue '%s' | %s → %s", queue, notif.Channel, notif.Recipient)
	return nil
}

func (p *RabbitMQPublisher) queueForChannel(channel string) string {
	switch channel {
	case "sms":
		return p.cfg.QueueSMS
	case "email":
		return p.cfg.QueueEmail
	case "fcm":
		return p.cfg.QueueFCM
	default:
		return p.cfg.QueueSMS
	}
}

func (p *RabbitMQPublisher) Close() {
	p.channel.Close()
	p.conn.Close()
}

func buildNotifications(order *model.Order) []*model.Notification {
	notifications := []*model.Notification{
		{
			OrderID:     order.ID,
			Channel:     "sms",
			Recipient:   order.CustomerPhone,
			Title:       fmt.Sprintf("Order %s Confirmed", order.ID),
			Body:        fmt.Sprintf("Hi! Pesanan %s (%s x%d) sebesar Rp%.0f telah dikonfirmasi. Terima kasih!", order.ProductName, order.ProductName, order.Quantity, order.TotalPrice),
			EventType:   "order.created",
			CustomerID:  order.CustomerID,
			ProductName: order.ProductName,
		},
		{
			OrderID:     order.ID,
			Channel:     "email",
			Recipient:   order.CustomerEmail,
			Title:       fmt.Sprintf("Order Confirmation - %s", order.ID),
			Body:        fmt.Sprintf("Dear Customer,\n\nPesanan Anda telah dikonfirmasi.\n\nProduk: %s\nJumlah: %d\nTotal: Rp%.0f\n\nTerima kasih telah berbelanja!", order.ProductName, order.Quantity, order.TotalPrice),
			EventType:   "order.created",
			CustomerID:  order.CustomerID,
			ProductName: order.ProductName,
		},
		{
			OrderID:     order.ID,
			Channel:     "fcm",
			Recipient:   fmt.Sprintf("fcm_token_%s", order.CustomerID),
			Title:       "Order Confirmed",
			Body:        fmt.Sprintf("Pesanan %s Anda telah dikonfirmasi!", order.ProductName),
			EventType:   "order.created",
			CustomerID:  order.CustomerID,
			ProductName: order.ProductName,
		},
	}
	return notifications
}
