package workflow

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"ecommerce-fulfillment/shared"
)

// OrderFulfillmentWorkflow orchestrates the e-commerce order fulfillment process
// It executes 3 activities sequentially: ProcessPayment -> ReserveInventory -> DeliverOrder
func OrderFulfillmentWorkflow(ctx workflow.Context, input shared.WorkflowInput) (*shared.FulfillmentResult, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("🚀 Starting OrderFulfillmentWorkflow",
		"orderID", input.Order.OrderID,
		"customerID", input.Order.CustomerID,
		"totalPrice", input.Order.TotalPrice)

	// Activity options with retry policy
	// Non-retriable errors will fail immediately
	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    1 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    10,
			// Non-retriable error types - business logic errors
			NonRetryableErrorTypes: []string{
				"CreditCardExpiredException",
				"InsufficientFundsException",
			},
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	result := &shared.FulfillmentResult{
		OrderID: input.Order.OrderID,
	}

	// ========== Step 1: Process Payment ==========
	logger.Info("💳 Step 1: Processing payment...", "orderID", input.Order.OrderID)

	var paymentResult shared.PaymentResult
	err := workflow.ExecuteActivity(ctx, ProcessPayment, input.Order, input.CreditCard).Get(ctx, &paymentResult)
	if err != nil {
		logger.Error("❌ Payment failed", "error", err)
		return nil, err
	}

	result.Payment = paymentResult
	logger.Info("✅ Payment processed successfully",
		"transactionID", paymentResult.TransactionID,
		"amount", paymentResult.Amount)

	// ========== Step 2: Reserve Inventory ==========
	logger.Info("📦 Step 2: Reserving inventory...", "orderID", input.Order.OrderID)

	var inventoryResult shared.InventoryResult
	err = workflow.ExecuteActivity(ctx, ReserveInventory, input.Order).Get(ctx, &inventoryResult)
	if err != nil {
		logger.Error("❌ Inventory reservation failed", "error", err)
		// In a real scenario, we might want to compensate (refund payment)
		return nil, err
	}

	result.Inventory = inventoryResult
	logger.Info("✅ Inventory reserved successfully",
		"reservationID", inventoryResult.ReservationID)

	// ========== Step 3: Deliver Order ==========
	logger.Info("🚚 Step 3: Scheduling delivery...", "orderID", input.Order.OrderID)

	var deliveryResult shared.DeliveryResult
	err = workflow.ExecuteActivity(ctx, DeliverOrder, input.Order).Get(ctx, &deliveryResult)
	if err != nil {
		logger.Error("❌ Delivery scheduling failed", "error", err)
		// In a real scenario, we might want to compensate (release inventory, refund payment)
		return nil, err
	}

	result.Delivery = deliveryResult
	result.FulfilledAt = workflow.Now(ctx)
	result.Status = "FULFILLED"

	logger.Info("🎉 Order fulfillment completed!",
		"orderID", input.Order.OrderID,
		"trackingID", deliveryResult.TrackingID,
		"status", result.Status)

	return result, nil
}
