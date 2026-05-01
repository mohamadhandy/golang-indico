# golang-indico

A Golang backend service demonstrating two core engineering challenges:
1. **Concurrent Order Management** — safe stock deduction under high concurrency using `SELECT FOR UPDATE`
2. **Settlement Background Job** — batch-processing 1M+ transactions with a worker pool, cancellation support, and CSV export

---

## Tech Stack

| Component | Library |
|---|---|
| HTTP Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL (via [pgx/v5](https://github.com/jackc/pgx)) |
| Logger | [Zerolog](https://github.com/rs/zerolog) |
| UUID | [google/uuid](https://github.com/google/uuid) |
| Testing | [Testify](https://github.com/stretchr/testify) |
| Container | Docker Compose |

---

## Project Structure

```
golang-indico/
├── cmd/
│   ├── app/                    # Main server entry point
│   └── migrator/               # Migration & seeder entry point
├── config/                     # App & database config (env-based)
├── global/                     # Global error constants
├── internal/
│   ├── app/                    # Bootstrap: DB, router, server, graceful shutdown
│   ├── entity/
│   │   ├── domain/             # Domain models: Product, Order, Transaction, Settlement, Job
│   │   └── web/                # Request/response DTOs
│   ├── handler/http/v1/        # HTTP handlers & router
│   ├── interfaces/             # Repository & service interfaces
│   ├── migration/              # DDL migrations + seeders
│   ├── mocks/                  # Mock implementations for unit tests
│   ├── repository/
│   │   ├── ordering_repository/
│   │   └── settlement_repository/
│   ├── service/
│   │   ├── ordering_service/
│   │   └── settlement_service/
│   └── integration/            # Integration/concurrency tests
├── .env.example
├── docker-compose.yml
└── Dockerfile
```

---

## Getting Started

### Prerequisites

- Go 1.23+
- Docker & Docker Compose

### 1. Clone & configure environment

```bash
cp .env.example .env
```

`.env` defaults:

```env
APP_PORT=8080
APP_ENV=development
LOG_LEVEL=info
DB_HOST=localhost
DB_PORT=5432
DB_NAME=golang_indico
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSLMODE=disable
```

### 2. Start PostgreSQL

```bash
docker-compose up -d
```

### 3. Run migrations & seed data

```bash
go run ./cmd/migrator/
```

This will:
- Create all tables (`products`, `orders`, `transactions`, `settlements`, `jobs`)
- Seed 1 product with **stock = 100**
- Seed **1,000,000 transactions** across 8 merchants over 90 days (~10–15s)

### 4. Start the server

```bash
go run ./cmd/app
```

Server starts on `http://localhost:8080`.



## API Endpoints

### Orders

#### `POST /api/v1/orders` — Create an order

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "<uuid>",
    "user_id": "user-123",
    "quantity": 1
  }'
```

**Success (201):**
```json
{
  "code": "SUCCESS",
  "message": "OK",
  "data": {
    "id": "abc-123",
    "product_id": "<uuid>",
    "user_id": "user-123",
    "quantity": 1,
    "total_price": 150000,
    "status": "confirmed"
  }
}
```

**Out of stock (409):**
```json
{
  "code": "OUT_OF_STOCK",
  "message": "stock is not enough"
}
```

---

#### `GET /api/v1/orders/:id` — Get order by ID

```bash
curl http://localhost:8080/api/v1/orders/<order-id>
```

---

### Products

#### `GET /api/v1/products` — List all products

```bash
curl http://localhost:8080/api/v1/products
```

---

### Settlement Jobs

#### `POST /api/v1/jobs/settlement` — Trigger settlement job

Returns **202 Accepted** immediately. Job runs in background.

```bash
curl -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{
    "from": "2025-01-01",
    "to": "2025-03-31"
  }'
```

**Response (202):**
```json
{
  "code": "SUCCESS",
  "message": "job queued",
  "data": {
    "job_id": "job_abc-123",
    "status": "QUEUED"
  }
}
```

---

#### `GET /api/v1/jobs/:id` — Get job status & progress

```bash
curl http://localhost:8080/api/v1/jobs/job_abc-123
```

**While running:**
```json
{
  "code": "SUCCESS",
  "data": {
    "job_id": "job_abc-123",
    "status": "RUNNING",
    "progress": 63,
    "processed": 630000,
    "total": 1000000
  }
}
```

**When done:**
```json
{
  "code": "SUCCESS",
  "data": {
    "job_id": "job_abc-123",
    "status": "DONE",
    "progress": 100,
    "processed": 1000000,
    "total": 1000000,
    "download_url": "/downloads/job_abc-123.csv"
  }
}
```

---

#### `POST /api/v1/jobs/:id/cancel` — Cancel a running job

```bash
curl -X POST http://localhost:8080/api/v1/jobs/job_abc-123/cancel
```

---

#### `GET /downloads/:file` — Download settlement CSV

```bash
curl http://localhost:8080/downloads/job_abc-123.csv -o settlement.csv
```

**CSV format:**
```
merchant_id,date,gross,fee,net,txn_count
merchant-001,2025-01-01,52341200,1046824,51294376,142
merchant-001,2025-01-02,48923100,978462,47944638,131
...
```

---

## Testing

### Unit Tests

```bash
go test ./internal/service/... -v
```

### Concurrent Order Test (Integration)

Verifies that with 500 concurrent buyers and stock = 100, **exactly 100 orders succeed** and 400 get `OUT_OF_STOCK`. No overselling.

**Prerequisites:** server must be running and stock must be reset to 100.

```bash
# Reset stock before each test run
docker exec golang_indico_db psql -U postgres -d golang_indico \
  -c "UPDATE products SET stock = 100; DELETE FROM orders;"

# Run integration test
go test ./internal/integration/... -v -timeout 60s
```

**Expected output:**
```
=== RUN   TestConcurrentOrders
    Mengirim 500 request concurrent ke POST /api/v1/orders (productId: xxxx)
    Total request  : 500
    Berhasil (201) : 100
    Gagal          : 400 (OUT_OF_STOCK: 400)
=== RUN   TestConcurrentOrders/VerifyOrdersSavedInDB
    order abc-123 → status=confirmed total_price=150000
    ... (5 orders verified via GET /orders/:id)
--- PASS: TestConcurrentOrders/VerifyOrdersSavedInDB
--- PASS: TestConcurrentOrders
```

**How concurrency safety works:**

All 500 goroutines are created first, then released simultaneously via `close(ready)`. The `DeductStock` function uses `SELECT ... FOR UPDATE` inside a transaction, so PostgreSQL serializes access to the product row — only one transaction holds the lock at a time.

```
500 goroutines created → all block on <-ready channel
                                      ↓
                           close(ready) → all unblock simultaneously
                                      ↓
                           POST /api/v1/orders (500 concurrent)
                                      ↓
                      SELECT stock FOR UPDATE (serialized by PostgreSQL)
                                      ↓
                      100 succeed → 400 OUT_OF_STOCK
```

### Settlement Job End-to-End Test

```bash
# 1. Trigger job
curl -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{"from":"2025-01-01","to":"2025-03-31"}'

# 2. Poll until DONE (repeat every few seconds)
curl http://localhost:8080/api/v1/jobs/<job_id>

# 3. Download CSV
curl http://localhost:8080/downloads/<job_id>.csv -o settlement.csv

# 4. Verify: should be 721 lines (1 header + 720 rows = 8 merchants × 90 days)
wc -l settlement.csv
```

### Test Cancel

```bash
# Trigger job
JOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{"from":"2025-01-01","to":"2025-03-31"}' | jq -r '.data.job_id')

# Immediately cancel
curl -X POST http://localhost:8080/api/v1/jobs/$JOB_ID/cancel

# Check status → CANCELLED
curl http://localhost:8080/api/v1/jobs/$JOB_ID
```

### Idempotency Test

Running the same date range twice should produce identical settlement values — no double-counting.

```bash
# Run twice with same date range
curl -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{"from":"2025-01-01","to":"2025-01-31"}'

# Wait for DONE, then run again
curl -X POST http://localhost:8080/api/v1/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{"from":"2025-01-01","to":"2025-01-31"}'
```

The `settlements` table uses `ON CONFLICT (merchant_id, date) DO UPDATE` — the second run overwrites with the same values, never duplicates rows.

---

## Architecture

### Concurrent Order Safety

```
POST /orders
    ↓
orderService.CreateOrder()
    ↓
productRepo.DeductStock()
    ↓
BEGIN TRANSACTION
  SELECT stock FROM products WHERE id = $1 FOR UPDATE  ← row-level lock
  if stock < quantity → return OUT_OF_STOCK
  UPDATE products SET stock = stock - quantity
COMMIT
    ↓
orderRepo.CreateOrder()
```

### Settlement Job Architecture

```
POST /jobs/settlement
    ↓ 202 immediately
    go runJob() ─────────────────────────────────────────┐
         ↓                                               │
    COUNT transactions                                   │
         ↓                                               │
    FetchBatch(10k rows) → jobQueue channel              │
         ↓ fan-out                                       │
    [Worker 0] [Worker 1] [Worker 2] [Worker 3]          │
    aggregateBatch()                                     │
         ↓                                               │
    UpsertBatch() ← sorted + single transaction          │
    ON CONFLICT (merchant_id, date) DO UPDATE            │
         ↓                                               │
    FetchByRunID() → writeCSV()                          │
         ↓                                               │
    SET result_path, status=DONE ────────────────────────┘

GET /jobs/:id → progress polling
POST /jobs/:id/cancel → context.CancelFunc() → workers stop between batches
GET /downloads/:file → serve CSV file
```

### Why No Deadlocks

Settlement upserts are protected by two mechanisms:
1. **Sort** — settlements sorted by `(merchant_id, date)` before upsert ensures all workers acquire locks in the same order
2. **Single transaction per batch** — all upserts in one batch commit atomically, reducing lock contention window

---

## Docker

### Run with Docker Compose (PostgreSQL only)

```bash
docker-compose up -d
```

### Build application image

```bash
docker build -t golang-indico .
docker run --env-file .env golang-indico
```

---


