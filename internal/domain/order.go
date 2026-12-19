package domain

import (
	"fmt"
	"strings"
	"time"
)

const MaxDistinctItemsPerOrder = 10

type OrderStatus string

const (
	StatusCompleted OrderStatus = "completed"
	StatusFailed    OrderStatus = "failed"
	StatusTimedOut  OrderStatus = "timed_out"
)

type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID            string      `json:"id"`
	CustomerName  string      `json:"customer_name"`
	PaymentMethod string      `json:"payment_method"`
	Items         []OrderItem `json:"items"`
}

type OrderResult struct {
	OrderID     string        `json:"order_id"`
	Status      OrderStatus   `json:"status"`
	Reason      string        `json:"reason,omitempty"`
	TotalAmount float64       `json:"total_amount"`
	Duration    time.Duration `json:"duration"`
	ProcessedAt time.Time     `json:"processed_at"`
}

func ValidateOrderStructure(order Order, knownProduct func(id string) bool, knownPayment func(method string) bool) error {
	if strings.TrimSpace(order.ID) == "" {
		return fmt.Errorf("order ID must not be empty")
	}
	if strings.TrimSpace(order.CustomerName) == "" {
		return fmt.Errorf("order %s: customer name must not be empty", order.ID)
	}
	if len(order.Items) == 0 {
		return fmt.Errorf("order %s: order must contain at least one item", order.ID)
	}
	if knownPayment == nil || !knownPayment(order.PaymentMethod) {
		return fmt.Errorf("order %s: unknown payment method %q", order.ID, order.PaymentMethod)
	}

	seenProducts := make(map[string]struct{}, len(order.Items))
	for _, item := range order.Items {
		if strings.TrimSpace(item.ProductID) == "" {
			return fmt.Errorf("order %s: item product ID must not be empty", order.ID)
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("order %s: item %q quantity must be greater than zero", order.ID, item.ProductID)
		}
		if knownProduct == nil || !knownProduct(item.ProductID) {
			return fmt.Errorf("order %s: unknown product %q", order.ID, item.ProductID)
		}
		seenProducts[item.ProductID] = struct{}{}
	}

	if len(seenProducts) > MaxDistinctItemsPerOrder {
		return fmt.Errorf("order %s: exceeds maximum of %d distinct products (got %d)", order.ID, MaxDistinctItemsPerOrder, len(seenProducts))
	}

	return nil
}
