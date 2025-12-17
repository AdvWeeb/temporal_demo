# 🛒 E-Commerce Auto-Fulfillment - Temporal Demo

Demo này minh họa cách sử dụng Temporal để xây dựng workflow cho use case **E-Commerce Auto-Fulfillment**.

## 📋 Mục lục

- [Kiến trúc](#kiến-trúc)
- [Cài đặt](#cài-đặt)
- [Demo Scenarios](#demo-scenarios)
  - [Happy Path](#1-happy-path)
  - [Worker Crash / Process Failure](#2-worker-crash--process-failure)
  - [API Downtime - Retry Policy](#3-api-downtime---retry-policy)
  - [Unrecoverable Failure](#4-unrecoverable-failure---lỗi-nghiệp-vụ)

## 🏗️ Kiến trúc

```
┌─────────────────────────────────────────────────────────────┐
│                  OrderFulfillmentWorkflow                    │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌───────────────┐   ┌───────────────┐   ┌───────────────┐  │
│  │    Process    │   │    Reserve    │   │    Deliver    │  │
│  │    Payment    │──▶│   Inventory   │──▶│     Order     │  │
│  │      💳       │   │      📦       │   │      🚚       │  │
│  └───────────────┘   └───────────────┘   └───────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Activities

1. **Process Payment** 💳 - Xử lý thanh toán
2. **Reserve Inventory** 📦 - Đặt hàng từ kho
3. **Deliver Order** 🚚 - Lên lịch giao hàng

## 🚀 Cài đặt

### Prerequisites

- Go 1.21+
- Temporal CLI (`brew install temporal`)

### Build

```bash
make build
```

## 📺 Demo Scenarios

### 1. Happy Path

**Mục tiêu:** Demo workflow hoàn thành thành công với 3 activities tuần tự.

#### Terminal 1: Khởi động Temporal Server
```bash
make temporal-start
```
> Temporal UI: http://localhost:8233

#### Terminal 2: Khởi động Worker
```bash
make worker
```

#### Terminal 3: Chạy Demo
```bash
make demo-happy
```

#### Quan sát:
- ✅ Cả 3 activities chạy tuần tự
- 📊 Vào Temporal UI xem Event History
- 🔍 Click vào từng activity để xem Input/Output

---

### 2. Worker Crash / Process Failure

**Mục tiêu:** Demo tính bền vững (durability) của Temporal - workflow vượt qua vòng đời của worker.

#### Kịch bản 2a: 1 Worker chết giữa chừng

##### Terminal 1: Temporal Server (đã chạy)

##### Terminal 2: Worker 1
```bash
make worker1
```

##### Terminal 3: Worker 2
```bash
make worker2
```

##### Terminal 4: Trigger workflow
```bash
make demo-happy
```

**Demo:**
1. Khi thấy "Processing payment..." hoặc "Reserving inventory..."
2. **Kill Worker đang xử lý** (Ctrl+C)
3. Quan sát Worker còn lại tự động takeover
4. Workflow vẫn hoàn thành!

#### Kịch bản 2b: Tất cả Workers chết

##### Bước 1: Chỉ chạy 1 Worker, trigger workflow
```bash
# Terminal 2
make worker

# Terminal 3
make demo-happy-nowait
```

##### Bước 2: Kill worker ngay lập tức (Ctrl+C)

##### Bước 3: Kiểm tra Temporal UI
- Workflow vẫn đang ở trạng thái "Running"
- Không mất trạng thái!

##### Bước 4: Khởi động lại worker
```bash
make worker
```

**Kết quả:** Workflow tiếp tục từ chỗ dở và hoàn thành!

---

### 3. API Downtime - Retry Policy

**Mục tiêu:** Demo Temporal tự động retry khi gặp lỗi tạm thời.

#### Terminal 1: Temporal Server (đã chạy)

#### Terminal 2: Worker với API Downtime simulation
```bash
make worker-api-downtime
```

#### Terminal 3: Trigger workflow
```bash
make demo-api-downtime
```

#### Quan sát:
- ⚠️ Activity `ReserveInventory` thất bại nhiều lần
- 🔄 Temporal tự động retry theo policy
- ✅ Sau 5 lần retry, "API hồi phục", workflow hoàn thành

#### Vào Temporal UI xem:
- Event History với nhiều ActivityTaskFailed
- Retry attempts
- Cuối cùng ActivityTaskCompleted

---

### 4. Unrecoverable Failure - Lỗi nghiệp vụ

**Mục tiêu:** Demo lỗi non-retriable - Temporal không retry với lỗi nghiệp vụ.

#### Terminal 1: Temporal Server (đã chạy)

#### Terminal 2: Worker với Expired Card simulation
```bash
make worker-expired-card
```

#### Terminal 3: Trigger workflow
```bash
make demo-expired-card
```

#### Quan sát:
- ❌ Activity `ProcessPayment` fail ngay lập tức
- 🚫 Không có retry (vì `CreditCardExpiredException` là non-retriable)
- 💥 Workflow fail immediately

#### Key Point:
```go
NonRetryableErrorTypes: []string{
    "CreditCardExpiredException",
    "InsufficientFundsException",
},
```

---

## 📊 Temporal UI

Truy cập: **http://localhost:8233**

### Các thông tin quan sát được:
- **Workflow List:** Danh sách tất cả workflows
- **Event History:** Timeline chi tiết của workflow
- **Activity Details:** Input/Output của từng activity
- **Retry Attempts:** Số lần retry và lỗi
- **Worker Status:** Workers đang chạy

---

## 🔑 Key Takeaways

| Feature | Giải thích |
|---------|------------|
| **Durability** | Workflow bền vững vượt qua vòng đời của worker |
| **Automatic Retry** | Temporal tự động retry theo policy với lỗi tạm thời |
| **Non-Retriable Errors** | Lỗi nghiệp vụ được xử lý đúng cách (không retry vô ích) |
| **Visibility** | Temporal UI cho phép debug chi tiết |
| **Worker Failover** | Multiple workers tự động takeover |

---

## 📁 Project Structure

```
.
├── cmd/
│   ├── worker/         # Worker executable
│   │   └── main.go
│   └── starter/        # Workflow starter
│       └── main.go
├── workflow/
│   ├── fulfillment.go  # Workflow definition
│   └── activities.go   # Activity implementations
├── shared/
│   ├── types.go        # Data types
│   └── errors.go       # Custom errors
├── Makefile            # Build & run commands
└── README.md
```

---

## 🛠️ Commands Reference

```bash
# Build
make build

# Temporal Server
make temporal-start

# Workers
make worker               # Single worker
make worker1              # Worker with ID 'worker-1'
make worker2              # Worker with ID 'worker-2'
make worker-expired-card  # Worker for expired card demo
make worker-api-downtime  # Worker for API downtime demo

# Demo Scenarios
make demo-happy           # Happy path
make demo-expired-card    # Non-retriable error demo
make demo-api-downtime    # Retry policy demo

# Help
make help
```

