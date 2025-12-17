package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"ecommerce-fulfillment/shared"
	wf "ecommerce-fulfillment/workflow"
)

func main() {
	// Parse command line flags
	scenario := flag.String("scenario", "happy", "Demo scenario: happy, expired-card, api-downtime")
	orderID := flag.String("order-id", "", "Custom order ID (optional)")
	wait := flag.Bool("wait", true, "Wait for workflow completion")
	flag.Parse()

	log.Printf("🛒 E-Commerce Fulfillment Demo")
	log.Printf("📌 Scenario: %s", *scenario)

	// Create Temporal client with retry logic
	var c client.Client
	var err error
	
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		c, err = client.Dial(client.Options{
			HostPort: getTemporalAddress(),
			ConnectionOptions: client.ConnectionOptions{
				DialOptions: []grpc.DialOption{
					grpc.WithTransportCredentials(insecure.NewCredentials()),
				},
			},
		})
		if err == nil {
			break
		}
		log.Printf("⏳ Waiting for Temporal server... (attempt %d/%d)", i+1, maxRetries)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("❌ Failed to create Temporal client: %v", err)
	}
	defer c.Close()

	// Create workflow input based on scenario
	input := createWorkflowInput(*scenario, *orderID)

	// Print input for demo visibility
	inputJSON, _ := json.MarshalIndent(input, "", "  ")
	log.Printf("📝 Workflow Input:\n%s", string(inputJSON))

	// Generate workflow ID
	workflowID := fmt.Sprintf("order-%s", input.Order.OrderID)

	// Start workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: shared.TaskQueueName,
	}

	log.Printf("🚀 Starting workflow: %s", workflowID)
	we, err := c.ExecuteWorkflow(context.Background(), workflowOptions, wf.OrderFulfillmentWorkflow, input)
	if err != nil {
		log.Fatalf("❌ Failed to start workflow: %v", err)
	}

	log.Printf("✅ Workflow started!")
	log.Printf("   Workflow ID: %s", we.GetID())
	log.Printf("   Run ID: %s", we.GetRunID())
	log.Printf("📊 View in Temporal UI: http://localhost:8233/namespaces/default/workflows/%s", workflowID)

	if !*wait {
		log.Println("👋 Not waiting for completion (--wait=false)")
		return
	}

	// Wait for workflow completion
	log.Println("⏳ Waiting for workflow completion...")
	
	var result shared.FulfillmentResult
	err = we.Get(context.Background(), &result)
	
	if err != nil {
		log.Printf("❌ Workflow failed: %v", err)
		printScenarioExplanation(*scenario, false)
		os.Exit(1)
	}

	// Print result
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	log.Printf("🎉 Workflow completed successfully!")
	log.Printf("📦 Result:\n%s", string(resultJSON))
	printScenarioExplanation(*scenario, true)
}

func createWorkflowInput(scenario, customOrderID string) shared.WorkflowInput {
	// Generate order ID
	orderID := customOrderID
	if orderID == "" {
		orderID = fmt.Sprintf("%d", time.Now().Unix())
	}

	// Create sample order
	order := shared.Order{
		OrderID:    orderID,
		CustomerID: "CUST-001",
		Items: []shared.OrderItem{
			{
				ProductID: "PROD-001",
				Name:      "iPhone 15 Pro",
				Quantity:  1,
				Price:     999.99,
			},
			{
				ProductID: "PROD-002",
				Name:      "AirPods Pro",
				Quantity:  2,
				Price:     249.99,
			},
		},
		TotalPrice: 1499.97,
		CreatedAt:  time.Now(),
	}

	// Create credit card based on scenario
	var creditCard shared.CreditCard
	switch scenario {
	case "expired-card":
		creditCard = shared.CreditCard{
			CardNumber: "4111111111111111",
			ExpiryDate: "01/20", // Expired date
			CVV:        "123",
			HolderName: "John Doe",
		}
	default:
		creditCard = shared.CreditCard{
			CardNumber: "4111111111111111",
			ExpiryDate: "12/28", // Valid date
			CVV:        "123",
			HolderName: "John Doe",
		}
	}

	return shared.WorkflowInput{
		Order:      order,
		CreditCard: creditCard,
	}
}

func printScenarioExplanation(scenario string, success bool) {
	fmt.Println("")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	
	switch scenario {
	case "happy":
		fmt.Println("📚 DEMO: Happy Path")
		fmt.Println("───────────────────────────────────────────────────────────────")
		fmt.Println("✅ Tất cả 3 activities chạy tuần tự thành công:")
		fmt.Println("   1. Process Payment - Xử lý thanh toán")
		fmt.Println("   2. Reserve Inventory - Đặt hàng từ kho")
		fmt.Println("   3. Deliver Order - Giao hàng")
		fmt.Println("")
		fmt.Println("👉 Kiểm tra Temporal UI để xem:")
		fmt.Println("   - Event History: Timeline của workflow")
		fmt.Println("   - Input/Output của từng activity")
		
	case "expired-card":
		fmt.Println("📚 DEMO: Unrecoverable Failure - Lỗi nghiệp vụ")
		fmt.Println("───────────────────────────────────────────────────────────────")
		if !success {
			fmt.Println("❌ Workflow fail ngay tại bước Process Payment")
			fmt.Println("")
			fmt.Println("🔑 Key Points:")
			fmt.Println("   - CreditCardExpiredException là non-retriable error")
			fmt.Println("   - Temporal KHÔNG retry vì retry vô nghĩa với lỗi nghiệp vụ")
			fmt.Println("   - Workflow fail immediately")
		}
		
	case "api-downtime":
		fmt.Println("📚 DEMO: API Downtime - Retry Policy")
		fmt.Println("───────────────────────────────────────────────────────────────")
		if success {
			fmt.Println("✅ Workflow hoàn thành sau nhiều lần retry")
			fmt.Println("")
			fmt.Println("🔑 Key Points:")
			fmt.Println("   - Reserve Inventory activity thất bại nhiều lần (API down)")
			fmt.Println("   - Temporal tự động retry theo retry policy")
			fmt.Println("   - Sau khi API 'hồi phục', workflow tiếp tục")
			fmt.Println("   - Phù hợp với lỗi tạm thời (transient errors)")
		}
	}
	
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("")
}

func getTemporalAddress() string {
	addr := os.Getenv("TEMPORAL_ADDRESS")
	if addr == "" {
		// Use 127.0.0.1 instead of localhost to avoid IPv6 issues
		return "127.0.0.1:7233"
	}
	return addr
}

