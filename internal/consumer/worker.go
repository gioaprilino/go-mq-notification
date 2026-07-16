package consumer

import (
	"context"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MessageHandler interface {
	Name() string
	Handle(ctx context.Context, msg amqp.Delivery) error
}

type WorkerPool struct {
	conn        *amqp.Connection
	queueName   string
	handlers    []MessageHandler
	concurrency int
}

func NewWorkerPool(rabbitMQURL, queueName string, handlers []MessageHandler, concurrency int) (*WorkerPool, error) {
	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("declare queue %s: %w", queueName, err)
	}

	return &WorkerPool{
		conn:        conn,
		queueName:   queueName,
		handlers:    handlers,
		concurrency: concurrency,
	}, nil
}

func (wp *WorkerPool) Start() {
	log.Printf("[WORKER] Starting %d worker(s) for queue '%s'", wp.concurrency, wp.queueName)
	for _, h := range wp.handlers {
		log.Printf("[WORKER] Handler: %s → %s", wp.queueName, h.Name())
	}

	for i := 0; i < wp.concurrency; i++ {
		go wp.runWorker(i)
	}
}

func (wp *WorkerPool) Close() {
	wp.conn.Close()
	log.Printf("[WORKER] Connection closed for queue '%s'", wp.queueName)
}

func (wp *WorkerPool) runWorker(id int) {
	ch, err := wp.conn.Channel()
	if err != nil {
		log.Printf("[WORKER-%d] Failed to open channel: %v", id, err)
		return
	}
	defer ch.Close()

	err = ch.Qos(1, 0, false)
	if err != nil {
		log.Printf("[WORKER-%d] Failed to set QoS: %v", id, err)
		return
	}

	msgs, err := ch.Consume(
		wp.queueName,
		fmt.Sprintf("worker-%d", id),
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Printf("[WORKER-%d] Failed to register consumer: %v", id, err)
		return
	}

	log.Printf("[WORKER-%d] Listening on queue '%s'", id, wp.queueName)

	for msg := range msgs {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		var lastErr error
		for _, handler := range wp.handlers {
			if err := handler.Handle(ctx, msg); err != nil {
				lastErr = err
				log.Printf("[WORKER-%d] %s handler error: %v", id, handler.Name(), err)
			}
		}

		if lastErr != nil {
			msg.Nack(false, true)
			log.Printf("[WORKER-%d] Message NACK (requeue)", id)
		} else {
			msg.Ack(false)
			log.Printf("[WORKER-%d] Message ACK", id)
		}

		cancel()
	}
}
