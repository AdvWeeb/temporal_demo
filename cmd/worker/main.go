package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"ecommerce-fulfillment/shared"
	wf "ecommerce-fulfillment/workflow"
)

func main() {
	// Get worker ID from environment or generate default
	workerID := os.Getenv("WORKER_ID")
	if workerID == "" {
		workerID = "worker-1"
	}

	log.Printf("🚀 Starting Worker: %s", workerID)

	// Create Temporal client with extended timeout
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

	// Create worker with identity
	w := worker.New(c, shared.TaskQueueName, worker.Options{
		Identity: workerID,
	})

	// Register workflow and activities
	w.RegisterWorkflow(wf.OrderFulfillmentWorkflow)
	w.RegisterActivity(wf.ProcessPayment)
	w.RegisterActivity(wf.ReserveInventory)
	w.RegisterActivity(wf.DeliverOrder)

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigChan
		log.Printf("⚠️ Received signal %v, shutting down worker...", sig)
		w.Stop()
	}()

	// Start worker
	log.Printf("✅ Worker %s started successfully on task queue: %s", workerID, shared.TaskQueueName)
	log.Printf("📊 Temporal UI: http://localhost:8233")
	log.Println("📝 Environment variables for demo scenarios:")
	log.Println("   SIMULATE_EXPIRED_CARD=true     - Simulate expired credit card (non-retriable error)")
	log.Println("   SIMULATE_API_DOWNTIME=true     - Simulate inventory API downtime (retriable error)")
	log.Println("   API_DOWNTIME_MAX_FAILURES=5    - Number of failures before API recovers")
	log.Println("")
	log.Println("Press Ctrl+C to stop the worker")

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalf("❌ Worker failed to start: %v", err)
	}

	log.Printf("👋 Worker %s stopped", workerID)
}

func getTemporalAddress() string {
	addr := os.Getenv("TEMPORAL_ADDRESS")
	if addr == "" {
		// Use 127.0.0.1 instead of localhost to avoid IPv6 issues
		return "127.0.0.1:7233"
	}
	return addr
}

