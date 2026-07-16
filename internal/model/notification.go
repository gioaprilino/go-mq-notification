package model

type Notification struct {
	OrderID     string `json:"order_id"`
	Channel     string `json:"channel"`     // sms, email, fcm
	Recipient   string `json:"recipient"`   // phone number, email, or FCM token
	Title       string `json:"title"`
	Body        string `json:"body"`
	EventType   string `json:"event_type"`  // order.created, order.confirmed, order.shipped
	CustomerID  string `json:"customer_id"`
	ProductName string `json:"product_name"`
}

func (n *Notification) FormatMessage() string {
	switch n.Channel {
	case "sms":
		return n.Body
	case "email":
		return n.Body
	case "fcm":
		return n.Body
	default:
		return n.Body
	}
}
