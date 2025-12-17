package workflow

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"

	"ecommerce-fulfillment/shared"
)

// Global counter for simulating API downtime recovery
var inventoryAPIFailureCount int32 = 0

// ResetInventoryAPIFailureCount resets the failure counter (for demo purposes)
func ResetInventoryAPIFailureCount() {
	atomic.StoreInt32(&inventoryAPIFailureCount, 0)
}

// ProcessPayment processes the payment for an order
// This activity can throw CreditCardExpiredException (non-retriable)
func ProcessPayment(ctx context.Context, order shared.Order, card shared.CreditCard) (*shared.PaymentResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("💳 Processing payment...",
		"orderID", order.OrderID,
		"amount", order.TotalPrice,
		"cardHolder", card.HolderName)

	// Simulate processing time
	time.Sleep(2 * time.Second)

	// Check for expired card scenario (based on environment variable)
	simulateExpired := os.Getenv("SIMULATE_EXPIRED_CARD")
	if simulateExpired == "true" {
		logger.Error("❌ Credit card expired!")
		return nil, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("Credit card expired: ****%s (expiry: %s)", 
				card.CardNumber[len(card.CardNumber)-4:], card.ExpiryDate),
			"CreditCardExpiredException",
			&shared.CreditCardExpiredException{
				CardNumber: card.CardNumber,
				ExpiryDate: card.ExpiryDate,
				Message:    "Card has expired, please use a valid card",
			},
		)
	}

	// Simulate successful payment
	result := &shared.PaymentResult{
		TransactionID: fmt.Sprintf("TXN-%s-%d", order.OrderID, time.Now().Unix()),
		Status:        "COMPLETED",
		ProcessedAt:   time.Now(),
		Amount:        order.TotalPrice,
	}

	logger.Info("✅ Payment processed successfully",
		"transactionID", result.TransactionID,
		"amount", result.Amount)

	return result, nil
}

// ReserveInventory reserves inventory items for an order
// This activity can simulate API downtime (retriable error)
func ReserveInventory(ctx context.Context, order shared.Order) (*shared.InventoryResult, error) {
	logger := activity.GetLogger(ctx)
	activityInfo := activity.GetInfo(ctx)
	
	logger.Info("📦 Reserving inventory...",
		"orderID", order.OrderID,
		"attempt", activityInfo.Attempt,
		"itemCount", len(order.Items))

	// Simulate processing time
	time.Sleep(1 * time.Second)

	// Check for API downtime simulation
	simulateDowntime := os.Getenv("SIMULATE_API_DOWNTIME")
	if simulateDowntime == "true" {
		// Get the number of failures to simulate before recovery
		maxFailures := 5
		if maxFailuresStr := os.Getenv("API_DOWNTIME_MAX_FAILURES"); maxFailuresStr != "" {
			if parsed, err := strconv.Atoi(maxFailuresStr); err == nil {
				maxFailures = parsed
			}
		}

		currentCount := atomic.AddInt32(&inventoryAPIFailureCount, 1)
		
		if int(currentCount) <= maxFailures {
			logger.Warn("⚠️ Inventory API is down!",
				"attempt", activityInfo.Attempt,
				"failureCount", currentCount,
				"maxFailures", maxFailures)
			
			return nil, fmt.Errorf("inventory API temporarily unavailable (attempt %d/%d)", 
				currentCount, maxFailures)
		}
		
		logger.Info("🔄 Inventory API recovered after downtime",
			"totalFailures", currentCount-1)
	}

	// Simulate successful inventory reservation
	items := make([]string, len(order.Items))
	for i, item := range order.Items {
		items[i] = fmt.Sprintf("%s (qty: %d)", item.ProductID, item.Quantity)
	}

	result := &shared.InventoryResult{
		ReservationID: fmt.Sprintf("RES-%s-%d", order.OrderID, time.Now().Unix()),
		Status:        "RESERVED",
		ReservedAt:    time.Now(),
		Items:         items,
	}

	logger.Info("✅ Inventory reserved successfully",
		"reservationID", result.ReservationID,
		"items", len(items))

	return result, nil
}

// DeliverOrder schedules delivery for an order
func DeliverOrder(ctx context.Context, order shared.Order) (*shared.DeliveryResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("🚚 Scheduling delivery...",
		"orderID", order.OrderID,
		"customerID", order.CustomerID)

	// Simulate processing time
	time.Sleep(2 * time.Second)

	// Simulate successful delivery scheduling
	result := &shared.DeliveryResult{
		TrackingID:   fmt.Sprintf("TRACK-%s-%d", order.OrderID, time.Now().Unix()),
		Status:       "SHIPPED",
		EstimatedAt:  time.Now().Add(72 * time.Hour), // 3 days from now
		ShippedAt:    time.Now(),
		CarrierName:  "Express Delivery Co.",
	}

	logger.Info("✅ Delivery scheduled successfully",
		"trackingID", result.TrackingID,
		"estimatedDelivery", result.EstimatedAt.Format("2006-01-02"),
		"carrier", result.CarrierName)

	return result, nil
}

