package handler

import (
	"encoding/json"
	"net/http"

	"go-mq-notification/internal/model"
	"go-mq-notification/internal/publisher"

	"github.com/google/uuid"
)

type OrderHandler struct {
	pub *publisher.RabbitMQPublisher
}

func NewOrderHandler(pub *publisher.RabbitMQPublisher) *OrderHandler {
	return &OrderHandler{pub: pub}
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	order := &model.Order{
		ID:            uuid.New().String(),
		CustomerID:    req.CustomerID,
		CustomerPhone: req.CustomerPhone,
		CustomerEmail: req.CustomerEmail,
		ProductID:     req.ProductID,
		ProductName:   req.ProductName,
		Quantity:      req.Quantity,
		TotalPrice:    req.TotalPrice,
		Status:        "confirmed",
	}

	if err := h.pub.PublishOrderEvent(r.Context(), order); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respond(w, http.StatusCreated, model.OrderResponse{
		Message: "Order created — notifications published to RabbitMQ (Pub-Sub)",
		Data:    order,
		Queue:   "order.events (fanout) → sms, email, fcm",
	})
}

func (h *OrderHandler) CreateBulkOrders(w http.ResponseWriter, r *http.Request) {
	var reqs []model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&reqs); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	results := make([]map[string]interface{}, 0)
	for i, req := range reqs {
		order := &model.Order{
			ID:            uuid.New().String(),
			CustomerID:    req.CustomerID,
			CustomerPhone: req.CustomerPhone,
			CustomerEmail: req.CustomerEmail,
			ProductID:     req.ProductID,
			ProductName:   req.ProductName,
			Quantity:      req.Quantity,
			TotalPrice:    req.TotalPrice,
			Status:        "confirmed",
		}

		err := h.pub.PublishOrderEvent(r.Context(), order)
		results = append(results, map[string]interface{}{
			"index": i,
			"order_id": order.ID,
			"status": "published",
			"error":  err != nil,
		})
	}

	respond(w, http.StatusCreated, map[string]interface{}{
		"message":  "Bulk orders published to RabbitMQ",
		"total":    len(reqs),
		"results":  results,
	})
}

func (h *OrderHandler) SendDirectNotification(w http.ResponseWriter, r *http.Request) {
	var notif model.Notification
	if err := json.NewDecoder(r.Body).Decode(&notif); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	if err := h.pub.PublishDirect(r.Context(), &notif); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respond(w, http.StatusAccepted, model.OrderResponse{
		Message: "Direct notification sent to queue",
		Data:    notif,
		Queue:   notif.Channel,
	})
}
