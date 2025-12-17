.PHONY: all build clean temporal-start temporal-stop worker worker1 worker2 demo-happy demo-expired-card demo-api-downtime help

# Build targets
all: build

build:
	@echo "📦 Building binaries..."
	go build -o bin/worker ./cmd/worker
	go build -o bin/starter ./cmd/starter
	@echo "✅ Build complete!"

clean:
	@echo "🧹 Cleaning..."
	rm -rf bin/
	@echo "✅ Clean complete!"

# Temporal server
temporal-start:
	@echo "🚀 Starting Temporal dev server..."
	@echo "📊 UI will be available at: http://localhost:8233"
	temporal server start-dev

temporal-stop:
	@echo "🛑 Stopping Temporal server..."
	@pkill -f "temporal server" || true

# Worker targets
worker: build
	@echo "🏃 Starting worker..."
	./bin/worker

worker1: build
	@echo "🏃 Starting Worker 1..."
	WORKER_ID=worker-1 ./bin/worker

worker2: build
	@echo "🏃 Starting Worker 2..."
	WORKER_ID=worker-2 ./bin/worker

# Demo scenarios
demo-happy: build
	@echo ""
	@echo "═══════════════════════════════════════════════════════════════"
	@echo "  📌 DEMO: Happy Path - Workflow chuẩn"
	@echo "═══════════════════════════════════════════════════════════════"
	@echo ""
	./bin/starter -scenario=happy

demo-expired-card: build
	@echo ""
	@echo "═══════════════════════════════════════════════════════════════"
	@echo "  📌 DEMO: Unrecoverable Failure - Credit Card Expired"
	@echo "  ⚠️  Đảm bảo worker chạy với: SIMULATE_EXPIRED_CARD=true"
	@echo "═══════════════════════════════════════════════════════════════"
	@echo ""
	./bin/starter -scenario=expired-card

demo-api-downtime: build
	@echo ""
	@echo "═══════════════════════════════════════════════════════════════"
	@echo "  📌 DEMO: API Downtime - Retry Policy"
	@echo "  ⚠️  Đảm bảo worker chạy với: SIMULATE_API_DOWNTIME=true"
	@echo "═══════════════════════════════════════════════════════════════"
	@echo ""
	./bin/starter -scenario=api-downtime

# Worker with specific scenarios
worker-expired-card: build
	@echo "🏃 Starting worker with SIMULATE_EXPIRED_CARD=true..."
	SIMULATE_EXPIRED_CARD=true ./bin/worker

worker-api-downtime: build
	@echo "🏃 Starting worker with SIMULATE_API_DOWNTIME=true..."
	SIMULATE_API_DOWNTIME=true API_DOWNTIME_MAX_FAILURES=5 ./bin/worker

# Start workflow without waiting
demo-happy-nowait: build
	./bin/starter -scenario=happy -wait=false

demo-expired-card-nowait: build
	./bin/starter -scenario=expired-card -wait=false

demo-api-downtime-nowait: build
	./bin/starter -scenario=api-downtime -wait=false

# Help
help:
	@echo "╔═══════════════════════════════════════════════════════════════╗"
	@echo "║        E-Commerce Fulfillment - Temporal Demo                ║"
	@echo "╠═══════════════════════════════════════════════════════════════╣"
	@echo "║ Build & Clean:                                                ║"
	@echo "║   make build          - Build all binaries                   ║"
	@echo "║   make clean          - Remove built binaries                ║"
	@echo "║                                                               ║"
	@echo "║ Temporal Server:                                              ║"
	@echo "║   make temporal-start - Start Temporal dev server            ║"
	@echo "║                                                               ║"
	@echo "║ Workers:                                                      ║"
	@echo "║   make worker         - Start a worker                       ║"
	@echo "║   make worker1        - Start worker with ID 'worker-1'      ║"
	@echo "║   make worker2        - Start worker with ID 'worker-2'      ║"
	@echo "║   make worker-expired-card  - Worker for expired card demo   ║"
	@echo "║   make worker-api-downtime  - Worker for API downtime demo   ║"
	@echo "║                                                               ║"
	@echo "║ Demo Scenarios:                                               ║"
	@echo "║   make demo-happy           - Happy path demo                ║"
	@echo "║   make demo-expired-card    - Expired card (non-retriable)   ║"
	@echo "║   make demo-api-downtime    - API downtime (with retry)      ║"
	@echo "╚═══════════════════════════════════════════════════════════════╝"

