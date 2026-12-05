# StockFlow Work Breakdown Structure

This document outlines the phased execution plan used to build **StockFlow** (an Inventory & Sales mini ERP module) from initial infrastructure setup to automated testing, bonus features, and final documentation.

## Project Context
* The repository (`https://github.com/ArthurGvP123/stockflow.git`) follows a clean separation between the Go + PostgreSQL backend (`backend/`), the React + TypeScript frontend (`frontend/`), and Docker orchestration (`docker-compose.yml`).
* All frontend screens consume the live Go API backed by PostgreSQL with no mock or stub data.

## Phase Breakdown

### Phase 1: Infrastructure, Database, and Backend Skeleton
*Target Commit:* `chore(backend): setup database migrations, seed data, and go service skeleton`
* **1.1** Create SQL schema migration (`backend/migrations/001_init.sql`) defining `products`, `stock_movements`, `sales_orders`, and `sales_order_items` with `CHECK` and `FOREIGN KEY` constraints.
* **1.2** Create SQL seed script (`backend/migrations/002_seed.sql`) with 14 realistic warehouse products and 2 sample sales orders.
* **1.3** Configure `docker-compose.yml` at the repository root to start PostgreSQL and automatically apply migrations and seed data.
* **1.4** Initialize `backend/go.mod`, `backend/.env.example`, `cmd/api/main.go`, and `internal/` layers (`config`, `model`, `repository`, `service`, `handler`), including a `pgxpool` connection and `/health` endpoint.
* **1.5** Verify database connectivity and confirm `/health` returns `{"database":"connected","status":"ok"}`.

### Phase 2: Product Management (Backend API)
*Target Commit:* `feat(backend): implement product CRUD API and validation`
* **2.1** Add CORS middleware and standardized JSON error envelope responses (`{"error":{"code":...}}`).
* **2.2** Implement `GET /api/products?search=&page=&limit=` with case-insensitive `sku`/`name` search, pagination (`{data, page, limit, total}`), and `last_movement_at` derived from `stock_movements`.
* **2.3** Implement `POST /api/products` validating required unique `sku`, required `name`, and non-negative integer `price` (`201 Created`).
* **2.4** Implement `PUT /api/products/{id}` (`404` when missing) and `DELETE /api/products/{id}` (`204` on success, `409 PRODUCT_HAS_HISTORY` when movement history exists).
* **2.5** Verify all product endpoints (`200`, `201`, `204`, `400`, `404`, `409`) via `curl`.

### Phase 3: Stock Adjustments and Movement History (Backend API)
*Target Commit:* `feat(backend): add atomic stock adjustment and movement history endpoints`
* **3.1** Implement `POST /api/products/{id}/stock` (`in`/`out`, `qty > 0`, `note`) updating `products.stock` and inserting into `stock_movements` in a single database transaction.
* **3.2** Guard against negative stock inside the `UPDATE` query and return `409` `{"error":{"code":"INSUFFICIENT_STOCK","available":n}}` on overdraw.
* **3.3** Implement `GET /api/products/{id}/movements` returning history ordered newest first (`{"data": [...]}`).
* **3.4** Verify stock-in, stock-out, `409` rejection, and movement history ordering via `curl`.

### Phase 4: Sales Orders and Concurrency Safety (Backend API)
*Target Commit:* `feat(backend): implement sales order creation, cancellation, and concurrency safety`
* **4.1** Implement pre-write validation on `POST /api/orders` (unknown SKU, `qty <= 0`, duplicate SKUs in one order, or empty items return `400`).
* **4.2** Fetch `unit_price` from `products`, compute `total` server-side, and decrement stock while recording `stock_movements` atomically using deterministic SKU ordering, `SELECT ... FOR UPDATE` row locks, and conditional `UPDATE` guards.
* **4.3** Guarantee full transaction rollback and `409` `{"error":{"code":"INSUFFICIENT_STOCK","sku":"...","available":n}}` if any item lacks stock.
* **4.4** Implement `GET /api/orders/{id}` and `POST /api/orders/{id}/cancel` (restoring stock atomically or returning `409` if already `CANCELLED`).
* **4.5** Verify order creation, `400` validation, `409` atomic rollback, order lookup, and cancellation via `curl`.

### Phase 5: Frontend Foundation, Centralized Types, and API Client
*Target Commit:* `feat(frontend): add strict API types, centralized API client, and formatters`
* **5.1** Install frontend dependencies in `frontend/`, configure Vite proxy to the Go backend, and enable TypeScript `strict: true` with zero `any` on domain data.
* **5.2** Create a centralized API types module (`src/types/api.ts`) matching all backend request, response, and error contracts.
* **5.3** Create a centralized API client (`src/api/client.ts`) owning all `fetch` calls and error envelope parsing (`400`, `404`, `409`).
* **5.4** Add formatting utilities (`formatIDR` for `Rp 1.234.567` and `formatRelativeTime` for labels like `"2h ago"`).
* **5.5** Verify `npx tsc -b --noEmit` and `npm run build` pass without errors.

### Phase 6: Products Page and Summary Cards (Frontend)
*Target Commit:* `feat(frontend): build products table, filters, summary cards, and product CRUD`
* **6.1** Build the Products page table (`SKU`, `Name`, left-aligned `Price` and `Stock` with brown/amber highlight for `stock <= 10`, `Status` badge, `Last Movement`, `Actions`), debounced search (`useDebounce`), filters (`All`, `Active`, `Inactive`, `Low stock <= 10`), and pagination.
* **6.2** Implement reachable loading, empty, and error states with a `Retry` button.
* **6.3** Build the Add/Edit Product modal (with automatic thousand-separator formatting on price input) and Delete confirmation handling `409 PRODUCT_HAS_HISTORY`.
* **6.4** Build the 4 server-derived Summary Cards (`Total Products`, `Active Products`, `Total Stock Value`, `Low Stock <= 10`) with a Warm Alabaster & Stone theme and custom scrollbar.
* **6.5** Verify product CRUD, search, filtering, and error/retry states in the browser against the live backend.

### Phase 7: Adjust Stock Modal and Movement History (Frontend)
*Target Commit:* `feat(frontend): add adjust stock modal with 409 error handling and movement history`
* **7.1** Build the Adjust Stock modal (`in`/`out` direction, integer `qty > 0` validation, `note`, submit disabled while saving).
* **7.2** Surface `409 INSUFFICIENT_STOCK` with the `available` quantity directly inside the modal UI.
* **7.3** Build the Stock Movements modal (with center-aligned `Qty` column) and refresh the products table and summary cards after mutations.
* **7.4** Verify stock-in, stock-out, `409` UI feedback, and movement history in the browser.

### Phase 8: Order Creation Flow and Order Detail (Frontend)
*Target Commit:* `feat(frontend): implement order creation flow and order detail cancellation`
* **8.1** Build the Create Sales Order form (`customer` input, dynamic `SKU - Name` item rows, `qty` input, and server-computed total display on success).
* **8.2** Highlight the exact failing SKU row with its `available` quantity on `409` and display validation messages on `400`.
* **8.3** Add `GET /api/orders` on the backend, build the Sales Orders History table (with `Desc`/`Asc` sort toggle and left-aligned `Total`), build the Order Detail panel with `Cancel Order` confirmation that restores stock, and standardize seed data and placeholders in English.
* **8.4** Verify end-to-end order creation, `409` SKU highlighting, and order cancellation restoring product stock in the browser.

### Phase 9: Automated Testing (Backend and Frontend)
*Target Commit:* `test: add backend concurrency/transaction tests and frontend Vitest suite`
* **9.1** Write backend integration tests for insufficient stock rollback (zero writes), happy-path order/stock mutations, and `Idempotency-Key` deduplication.
* **9.2** Write backend concurrency tests (10 concurrent goroutines on the same SKU) verified with `go test -v ./...` (and `-race` where `gcc`/CGO is available).
* **9.3** Configure Vitest in `frontend/` and write unit tests for formatters (`format.test.ts`) and error envelope parsing (`client.test.ts`).
* **9.4** Verify all backend (`go test -v ./...`) and frontend (`npm test`) suites pass cleanly.

### Phase 10: Bonus Features and Final Documentation
*Target Commit:* `docs: complete README, bonus features, and full-stack docker compose`
* **10.1** Implement `Idempotency-Key` support on `POST /api/orders` (`idempotency_keys` table, `pg_advisory_xact_lock`, and frontend UUID header), full-stack `docker-compose.yml` (`postgres` + `backend` + `frontend` via Dockerfiles and Nginx), and skeleton loading rows on the Products table.
* **10.2** Complete `README.md` with step-by-step setup (Docker Compose and local), `curl` examples for all endpoints, design decisions, future improvements, and honest hours spent.
* **10.3** Verify full-stack clean run via `docker compose up --build -d`.
