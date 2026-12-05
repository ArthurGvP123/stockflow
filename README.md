# StockFlow: Inventory & Sales Mini ERP

StockFlow is a full-stack mini ERP module for warehouse supervisors to manage products, adjust stock with an audit trail, and record sales orders with concurrency-safe stock deduction.

## Tech Stack
* **Backend:** Go (`net/http`, `pgx/v5`, `godotenv`) + PostgreSQL 16
* **Frontend:** React 19 + TypeScript (`strict: true`) + Vite + Vitest
* **Infrastructure:** Docker Compose (PostgreSQL + Go API + Nginx SPA)

## Repository Layout
```text
stockflow/
├── backend/
│   ├── cmd/api/            # Go HTTP server entrypoint
│   ├── internal/           # config, model, repository, service, handler
│   ├── migrations/         # 001_init.sql (schema) & 002_seed.sql (14 products, 2 orders)
│   ├── Dockerfile
│   └── .env.example
├── frontend/
│   ├── src/
│   │   ├── api/            # Centralized fetch client & error envelope parser
│   │   ├── components/     # ProductsPage, OrdersPage, modals, SummaryCards
│   │   ├── hooks/          # useDebounce
│   │   ├── types/          # Shared strict TypeScript API contracts
│   │   └── utils/          # IDR & relative time formatters
│   ├── Dockerfile
│   └── nginx.conf
├── docker-compose.yml
└── README.md
```

## How to Run

### Option A: One-Command Run via Docker Compose (Recommended)
1. Ensure Docker Desktop is running and ports `5432`, `8080`, and `5173` are free.
2. From the repository root, start PostgreSQL (with migrations and seed data applied automatically), the Go backend, and the React frontend:
```bash
docker compose up --build -d
```
3. Open the application in your browser at `http://localhost:5173`.
4. To stop and reset the database volume cleanly:
```bash
docker compose down -v
```

### Option B: Local Development (Native Go + PostgreSQL + Node)
1. **Database Setup:** Create a PostgreSQL database named `stockflow`, then apply the schema and seed scripts:
```bash
psql -U postgres -c "CREATE DATABASE stockflow;"
psql -U postgres -d stockflow -f backend/migrations/001_init.sql
psql -U postgres -d stockflow -f backend/migrations/002_seed.sql
```
2. **Backend Setup:** Copy `backend/.env.example` to `backend/.env`, update `DATABASE_URL` with your local credentials, and start the Go API:
```bash
cd backend
cp .env.example .env
go run ./cmd/api
```
3. **Frontend Setup:** Install dependencies and start the Vite dev server (proxies `/api` and `/health` to `http://localhost:8080`):
```bash
cd frontend
npm install
npm run dev
```
4. Open `http://localhost:5173` in your browser.

## Running Automated Tests
* **Backend (unit, transaction rollback, concurrency, and idempotency tests):**
```bash
cd backend
go test -v ./...
# With Go race detector (requires gcc/CGO):
go test -v -race ./...
```
* **Frontend (Vitest unit tests, type check, and production build):**
```bash
cd frontend
npm test
npx tsc -b --noEmit
npm run build
```

## API Examples (`curl`)
* **Health Check:**
```bash
curl -s http://localhost:8080/health
```
* **List Products (search + pagination):**
```bash
curl -s "http://localhost:8080/api/products?search=tape&page=1&limit=10"
```
* **Create Product:**
```bash
curl -i -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{"sku":"SKU-015","name":"Heavy Duty Packing Tape","price":18000,"stock":25,"is_active":true}'
```
* **Update Product:**
```bash
curl -i -X PUT http://localhost:8080/api/products/15 \
  -H "Content-Type: application/json" \
  -d '{"sku":"SKU-015","name":"Heavy Duty Packing Tape 48mm","price":19500,"is_active":true}'
```
* **Delete Product (`204` if unused, `409 PRODUCT_HAS_HISTORY` if movements exist):**
```bash
curl -i -X DELETE http://localhost:8080/api/products/15
```
* **Adjust Stock (`in` or `out`):**
```bash
curl -i -X POST http://localhost:8080/api/products/3/stock \
  -H "Content-Type: application/json" \
  -d '{"type":"out","qty":2,"note":"Branch dispatch"}'
```
* **List Stock Movements (newest first):**
```bash
curl -s http://localhost:8080/api/products/3/movements
```
* **Create Sales Order (with optional `Idempotency-Key`):**
```bash
curl -i -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{"customer":"Acme Logistics Ltd.","items":[{"sku":"SKU-001","qty":2},{"sku":"SKU-003","qty":1}]}'
```
* **List Sales Orders / Get Order Detail / Cancel Order:**
```bash
curl -s http://localhost:8080/api/orders
curl -s http://localhost:8080/api/orders/1
curl -i -X POST http://localhost:8080/api/orders/1/cancel
```

## Design Decisions
* **Deriving `last_movement_at`:** Rather than maintaining a denormalized timestamp column on `products`, `last_movement_at` is derived directly from `MAX(stock_movements.created_at)` via `LEFT JOIN` (on `GET /api/products`) and correlated subquery (on `PUT /api/products/{id}`). An index on `stock_movements (product_id, created_at DESC)` keeps this fast while preserving `stock_movements` as the single source of truth.
* **Concurrency-Safe Stock Deduction:** `POST /api/orders` sorts requested SKUs deterministically before acquiring `SELECT ... FOR UPDATE` row locks, then executes `UPDATE products SET stock = stock - $2 WHERE id = $1 AND stock >= $2`. This prevents deadlocks across multi-item orders and guarantees stock never goes negative under concurrent requests without using `SELECT`-then-`UPDATE`.
* **Idempotency-Key Support:** `POST /api/orders` accepts an optional `Idempotency-Key` header. Inside the order transaction, `pg_advisory_xact_lock(hashtext(key))` serializes retries and checks `idempotency_keys` (storing the SHA-256 request hash and JSONB response) so network retries never double-order or double-deduct stock.
* **Integer Currency (IDR):** All prices, unit prices, and totals use integer arithmetic across PostgreSQL, Go, and TypeScript to avoid floating-point rounding drift.
* **Dev Proxy & CORS:** Vite dev server (`vite.config.ts`) proxies `/api` and `/health` to `http://localhost:8080`, and Nginx (`frontend/nginx.conf`) mirrors this in the Docker build. CORS middleware is also enabled on the Go server for direct API access.

## What I Would Improve Next
* Add server-side status/low-stock query filters and a dedicated `GET /api/products/summary` endpoint so summary metrics and filters scale beyond 100 products without loading a larger page size.
* Add `httptest` unit tests for `internal/handler` and end-to-end browser tests.
* Implement `GET /api/reports/daily-sales?date=` with a daily revenue summary card.
* Add a scheduled cleanup or TTL policy for expired rows in `idempotency_keys`.

## Hours Spent
* **Total:** ~7.5 hours (database schema/migrations and Go API with concurrency safety: ~3.5 hours; React + TypeScript UI and UX refinements: ~2.5 hours; automated tests, bonus features, Docker setup, and documentation: ~1.5 hours).
