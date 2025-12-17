package shared

import "time"

// Order represents an e-commerce order
type Order struct {
	OrderID    string      `json:"order_id"`
	CustomerID string      `json:"customer_id"`
	Items      []OrderItem `json:"items"`
	TotalPrice float64     `json:"total_price"`
	CreatedAt  time.Time   `json:"created_at"`
}

// OrderItem represents an item in the order
type OrderItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

// CreditCard represents payment information
type CreditCard struct {
	CardNumber string `json:"card_number"`
	ExpiryDate string `json:"expiry_date"` // MM/YY format
	CVV        string `json:"cvv"`
	HolderName string `json:"holder_name"`
}

// PaymentResult represents the result of payment processing
type PaymentResult struct {
	TransactionID string    `json:"transaction_id"`
	Status        string    `json:"status"`
	ProcessedAt   time.Time `json:"processed_at"`
	Amount        float64   `json:"amount"`
}

// InventoryResult represents the result of inventory reservation
type InventoryResult struct {
	ReservationID string    `json:"reservation_id"`
	Status        string    `json:"status"`
	ReservedAt    time.Time `json:"reserved_at"`
	Items         []string  `json:"items"`
}

// DeliveryResult represents the result of order delivery
type DeliveryResult struct {
	TrackingID   string    `json:"tracking_id"`
	Status       string    `json:"status"`
	EstimatedAt  time.Time `json:"estimated_at"`
	ShippedAt    time.Time `json:"shipped_at"`
	CarrierName  string    `json:"carrier_name"`
}

// FulfillmentResult represents the final result of the entire workflow
type FulfillmentResult struct {
	OrderID       string          `json:"order_id"`
	Payment       PaymentResult   `json:"payment"`
	Inventory     InventoryResult `json:"inventory"`
	Delivery      DeliveryResult  `json:"delivery"`
	FulfilledAt   time.Time       `json:"fulfilled_at"`
	Status        string          `json:"status"`
}

// WorkflowInput represents the input to the fulfillment workflow
type WorkflowInput struct {
	Order      Order      `json:"order"`
	CreditCard CreditCard `json:"credit_card"`
}

// Scenario flags for demo purposes
type ScenarioFlags struct {
	SimulateAPIDowntime       bool `json:"simulate_api_downtime"`
	SimulateExpiredCard       bool `json:"simulate_expired_card"`
	APIDowntimeDurationSec    int  `json:"api_downtime_duration_sec"`
	APIDowntimeRetryCount     int  `json:"api_downtime_retry_count"`
}

const (
	TaskQueueName = "ecommerce-fulfillment"
	WorkflowName  = "OrderFulfillmentWorkflow"
)

