# Go MQ Notification

Demonstrasi implementasi **Message Queue** menggunakan **Go + RabbitMQ** — berdasarkan materi Modul 4 (Message Queue) Topik Khusus.

## Konsep dari Modul 4

| Konsep | Implementasi |
|---|---|
| **Point-to-Point** | Direct queue: `POST /api/notifications/send` → queue spesifik (sms/email/fcm) |
| **Publish-Subscribe** | Fanout exchange: `POST /api/orders` → `order.events` → broadcast ke semua queue |
| **Async Processing** | Publisher return response langsung, consumer proses di background |
| **Reliability** | Manual ACK/NACK + `DeliveryMode: Persistent` |
| **Scalability** | Multiple consumer workers per queue (configurable concurrency) |
| **Decoupling** | Publisher tidak tahu channel notifikasi — cukup publish ke exchange |

## Case Study: Notification Service (Slide 13-19)

Saat order dibuat, sistem mengirim notifikasi ke **3 channel** secara async:

```
POST /api/orders
      ↓
RabbitMQ Exchange (order.events - fanout)
      ↓           ↓           ↓
Queue SMS     Queue Email   Queue FCM
      ↓           ↓           ↓
Consumer SMS  Consumer Email Consumer FCM
```

## Tech Stack

- **Go 1.21** — chi router, `amqp091-go` (RabbitMQ), pgx
- **RabbitMQ** — Message broker
- **PostgreSQL** — Database
- **Docker Compose** — Orchestrasi container

## Cara Menjalankan

### Hanya Modul 4 (RabbitMQ + Publisher + Consumer)

```bash
docker compose up --build
```

### Gabungan dengan Modul 3 (Redis + PostgreSQL + RabbitMQ + 2 API)

```bash
docker compose --profile full up --build
```

## Endpoints (Publisher — port 8081)

| Method | Path | Deskripsi | Pattern |
|---|---|---|---|
| `POST` | `/api/orders` | Buat order + publish ke exchange | **Pub-Sub** (fanout) |
| `POST` | `/api/orders/bulk` | Bulk order | **Pub-Sub** (fanout) |
| `POST` | `/api/notifications/send` | Kirim notifikasi langsung ke queue tertentu | **Point-to-Point** |

## Contoh Penggunaan

### 1. Publish-Subscribe — Buat Order

```bash
curl -X POST http://localhost:8081/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "CUST-001",
    "customer_phone": "+628123456789",
    "customer_email": "customer@example.com",
    "product_id": "PROD-001",
    "product_name": "Laptop ASUS ROG",
    "quantity": 1,
    "total_price": 15000000
  }' | jq
```

### 2. Point-to-Point — Kirim Notifikasi Langsung

```bash
curl -X POST http://localhost:8081/api/notifications/send \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "O-123",
    "channel": "email",
    "recipient": "user@example.com",
    "title": "Test Notification",
    "body": "This is a test",
    "event_type": "test",
    "customer_id": "CUST-001",
    "product_name": "Test Product"
  }' | jq
```

### 3. Lihat Consumer Log

Di terminal consumer akan terlihat:
```
[CONSUMER:SMS] Processing notification for order ...
[CONSUMER:SMS] Sending SMS to +628123456789
[CONSUMER:SMS] SUCCESS: SMS sent
[CONSUMER:EMAIL] Processing notification for order ...
[CONSUMER:EMAIL] Sending Email to customer@example.com
[CONSUMER:EMAIL] SUCCESS: Email sent
[CONSUMER:FCM] Processing notification for order ...
[CONSUMER:FCM] Sending Push Notification to fcm_token_CUST-001
[CONSUMER:FCM] SUCCESS: Push notification sent
```

### 4. RabbitMQ Management UI

Buka `http://localhost:15672` (login: guest/guest) untuk melihat queues, exchanges, dan messages.

## Struktur Proyek

```
├── cmd/
│   ├── publisher/main.go     # REST API (producer)
│   └── consumer/main.go      # Worker (consumer)
├── internal/
│   ├── config/config.go      # Konfigurasi
│   ├── model/
│   │   ├── order.go          # Order model
│   │   └── notification.go   # Notification model
│   ├── publisher/rabbitmq.go # RabbitMQ publisher
│   ├── consumer/
│   │   ├── worker.go         # Worker pool & message handler interface
│   │   ├── sms.go            # SMS handler
│   │   ├── email.go          # Email handler
│   │   └── fcm.go            # FCM/Push handler
│   └── handler/order.go      # HTTP handlers
├── docker-compose.yml
├── Dockerfile
└── README.md
```

## Integrasi dengan Modul 3 (go-redis-cache-api)

Kedua proyek bisa digabungkan dengan docker-compose yang sama:

| Service | Modul | Port |
|---|---|---|
| `go-redis-cache-api` | 3 (Caching) | 8080 |
| `go-mq-notification` | 4 (Message Queue) | 8081 |
| Redis | 3 | 6379 |
| RabbitMQ | 4 | 5672, 15672 |
| PostgreSQL | Shared | 5432 |

Ketika produk dibuat/diupdate di Modul 3 → publish event ke RabbitMQ → Modul 4 mengirim notifikasi.
