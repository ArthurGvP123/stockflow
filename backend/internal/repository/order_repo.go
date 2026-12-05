package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/model"
)

// OrderRepository handles PostgreSQL persistence for sales orders.
type OrderRepository struct {
	pool *pgxpool.Pool
}

// NewOrderRepository creates an OrderRepository backed by pgxpool.
func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

type lockedProduct struct {
	ID    int
	SKU   string
	Price int
	Stock int
}

// Create validates SKU existence, decrements stock atomically using row locks and
// conditional UPDATEs in deterministic SKU order, computes server-side total,
// and records sales_orders, sales_order_items, and stock_movements in one transaction.
func (r *OrderRepository) Create(ctx context.Context, customer string, items []model.OrderItemInput) (model.SalesOrder, error) {
	return r.CreateWithIdempotency(ctx, customer, items, "")
}

// CreateWithIdempotency creates a sales order atomically and enforces Idempotency-Key deduplication when provided.
func (r *OrderRepository) CreateWithIdempotency(ctx context.Context, customer string, items []model.OrderItemInput, idempotencyKey string) (model.SalesOrder, error) {
	sortedItems := make([]model.OrderItemInput, len(items))
	copy(sortedItems, items)
	sort.Slice(sortedItems, func(i, j int) bool {
		return sortedItems[i].SKU < sortedItems[j].SKU
	})

	skus := make([]string, len(sortedItems))
	for i, it := range sortedItems {
		skus[i] = it.SKU
	}

	if idempotencyKey != "" {
		if _, err := r.pool.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS idempotency_keys (
				key           TEXT PRIMARY KEY,
				request_hash  TEXT NOT NULL,
				response_body JSONB NOT NULL,
				created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
			)
		`); err != nil {
			return model.SalesOrder{}, fmt.Errorf("ensure idempotency_keys table: %w", err)
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.SalesOrder{}, fmt.Errorf("begin create order tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	reqHash := ""
	if idempotencyKey != "" {
		reqHash = hashOrderRequest(customer, items)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, idempotencyKey); err != nil {
			return model.SalesOrder{}, fmt.Errorf("acquire idempotency lock: %w", err)
		}

		var storedHash string
		var storedResp []byte
		err := tx.QueryRow(ctx, `
			SELECT request_hash, response_body
			FROM idempotency_keys
			WHERE key = $1
		`, idempotencyKey).Scan(&storedHash, &storedResp)
		if err == nil {
			if storedHash != reqHash {
				return model.SalesOrder{}, model.ErrIdempotencyConflict
			}
			var cached model.SalesOrder
			if unmarshalErr := json.Unmarshal(storedResp, &cached); unmarshalErr != nil {
				return model.SalesOrder{}, fmt.Errorf("decode cached idempotent order: %w", unmarshalErr)
			}
			return cached, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return model.SalesOrder{}, fmt.Errorf("lookup idempotency key: %w", err)
		}
	}

	// Acquire row-level locks in deterministic SKU order to prevent deadlocks
	// and ensure concurrent orders serialize safely on the same SKU.
	rows, err := tx.Query(ctx, `
		SELECT id, sku, price, stock
		FROM products
		WHERE sku = ANY($1)
		ORDER BY sku ASC
		FOR UPDATE
	`, skus)
	if err != nil {
		return model.SalesOrder{}, fmt.Errorf("lock products for order: %w", err)
	}

	prodMap := make(map[string]lockedProduct, len(sortedItems))
	for rows.Next() {
		var p lockedProduct
		if err := rows.Scan(&p.ID, &p.SKU, &p.Price, &p.Stock); err != nil {
			rows.Close()
			return model.SalesOrder{}, fmt.Errorf("scan locked product: %w", err)
		}
		prodMap[p.SKU] = p
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return model.SalesOrder{}, fmt.Errorf("iterate locked products: %w", err)
	}
	rows.Close()

	for _, it := range sortedItems {
		if _, ok := prodMap[it.SKU]; !ok {
			return model.SalesOrder{}, &model.ValidationError{
				Message: fmt.Sprintf("unknown sku: %s", it.SKU),
			}
		}
	}

	total := 0
	for _, it := range sortedItems {
		p := prodMap[it.SKU]
		tag, err := tx.Exec(ctx, `
			UPDATE products
			SET stock = stock - $2
			WHERE id = $1 AND stock >= $2
		`, p.ID, it.Qty)
		if err != nil {
			return model.SalesOrder{}, fmt.Errorf("decrement product stock: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return model.SalesOrder{}, &model.InsufficientStockError{
				SKU:       it.SKU,
				Available: p.Stock,
			}
		}
		total += it.Qty * p.Price
	}

	var order model.SalesOrder
	err = tx.QueryRow(ctx, `
		INSERT INTO sales_orders (customer, status, total)
		VALUES ($1, 'CREATED', $2)
		RETURNING id, customer, status, total, created_at, cancelled_at
	`, customer, total).Scan(
		&order.ID, &order.Customer, &order.Status, &order.Total, &order.CreatedAt, &order.CancelledAt,
	)
	if err != nil {
		return model.SalesOrder{}, fmt.Errorf("insert sales order: %w", err)
	}

	note := fmt.Sprintf("Sales order #%d", order.ID)
	order.Items = make([]model.SalesOrderItem, 0, len(items))
	for _, it := range items {
		p := prodMap[it.SKU]
		var savedItem model.SalesOrderItem
		err = tx.QueryRow(ctx, `
			INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
			VALUES ($1, $2, $3, $4)
			RETURNING id, order_id, sku, qty, unit_price
		`, order.ID, it.SKU, it.Qty, p.Price).Scan(
			&savedItem.ID, &savedItem.OrderID, &savedItem.SKU, &savedItem.Qty, &savedItem.UnitPrice,
		)
		if err != nil {
			return model.SalesOrder{}, fmt.Errorf("insert sales order item: %w", err)
		}
		order.Items = append(order.Items, savedItem)

		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			VALUES ($1, 'out', $2, $3)
		`, p.ID, it.Qty, note); err != nil {
			return model.SalesOrder{}, fmt.Errorf("insert order stock movement: %w", err)
		}
	}

	if idempotencyKey != "" {
		encoded, err := json.Marshal(order)
		if err != nil {
			return model.SalesOrder{}, fmt.Errorf("marshal idempotent order: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO idempotency_keys (key, request_hash, response_body)
			VALUES ($1, $2, $3)
		`, idempotencyKey, reqHash, encoded); err != nil {
			return model.SalesOrder{}, fmt.Errorf("store idempotency key: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return model.SalesOrder{}, fmt.Errorf("commit create order tx: %w", err)
	}
	return order, nil
}

func hashOrderRequest(customer string, items []model.OrderItemInput) string {
	payload, _ := json.Marshal(struct {
		Customer string                 `json:"customer"`
		Items    []model.OrderItemInput `json:"items"`
	}{
		Customer: customer,
		Items:    items,
	})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// List returns sales orders ordered newest first.
func (r *OrderRepository) List(ctx context.Context) (model.SalesOrderListResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, customer, status, total, created_at, cancelled_at
		FROM sales_orders
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return model.SalesOrderListResponse{}, fmt.Errorf("list sales orders: %w", err)
	}
	defer rows.Close()

	orders := make([]model.SalesOrder, 0)
	for rows.Next() {
		var o model.SalesOrder
		if err := rows.Scan(&o.ID, &o.Customer, &o.Status, &o.Total, &o.CreatedAt, &o.CancelledAt); err != nil {
			return model.SalesOrderListResponse{}, fmt.Errorf("scan sales order: %w", err)
		}
		o.Items = make([]model.SalesOrderItem, 0)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return model.SalesOrderListResponse{}, fmt.Errorf("iterate sales orders: %w", err)
	}

	return model.SalesOrderListResponse{Data: orders}, nil
}

// GetByID fetches a sales order and its line items.
func (r *OrderRepository) GetByID(ctx context.Context, id int) (model.SalesOrder, error) {
	var order model.SalesOrder
	err := r.pool.QueryRow(ctx, `
		SELECT id, customer, status, total, created_at, cancelled_at
		FROM sales_orders
		WHERE id = $1
	`, id).Scan(
		&order.ID, &order.Customer, &order.Status, &order.Total, &order.CreatedAt, &order.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SalesOrder{}, model.ErrNotFound
		}
		return model.SalesOrder{}, fmt.Errorf("get sales order: %w", err)
	}

	items, err := fetchOrderItems(ctx, r.pool, id)
	if err != nil {
		return model.SalesOrder{}, err
	}
	order.Items = items
	return order, nil
}

// Cancel marks a CREATED order as CANCELLED, restores stock, and records movements atomically.
func (r *OrderRepository) Cancel(ctx context.Context, id int) (model.SalesOrder, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.SalesOrder{}, fmt.Errorf("begin cancel order tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var order model.SalesOrder
	err = tx.QueryRow(ctx, `
		SELECT id, customer, status, total, created_at, cancelled_at
		FROM sales_orders
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(
		&order.ID, &order.Customer, &order.Status, &order.Total, &order.CreatedAt, &order.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SalesOrder{}, model.ErrNotFound
		}
		return model.SalesOrder{}, fmt.Errorf("lock sales order for cancel: %w", err)
	}

	if order.Status == "CANCELLED" {
		return model.SalesOrder{}, model.ErrOrderAlreadyCancelled
	}

	items, err := fetchOrderItems(ctx, tx, id)
	if err != nil {
		return model.SalesOrder{}, err
	}

	// Restore stock in deterministic SKU order.
	sorted := make([]model.SalesOrderItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SKU < sorted[j].SKU
	})

	note := fmt.Sprintf("Cancel order #%d", order.ID)
	for _, it := range sorted {
		var productID int
		if err := tx.QueryRow(ctx, `
			UPDATE products
			SET stock = stock + $2
			WHERE sku = $1
			RETURNING id
		`, it.SKU, it.Qty).Scan(&productID); err != nil {
			return model.SalesOrder{}, fmt.Errorf("restore product stock on cancel: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			VALUES ($1, 'in', $2, $3)
		`, productID, it.Qty, note); err != nil {
			return model.SalesOrder{}, fmt.Errorf("insert cancel stock movement: %w", err)
		}
	}

	if err := tx.QueryRow(ctx, `
		UPDATE sales_orders
		SET status = 'CANCELLED', cancelled_at = now()
		WHERE id = $1
		RETURNING status, cancelled_at
	`, id).Scan(&order.Status, &order.CancelledAt); err != nil {
		return model.SalesOrder{}, fmt.Errorf("update sales order status to cancelled: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.SalesOrder{}, fmt.Errorf("commit cancel order tx: %w", err)
	}

	order.Items = items
	return order, nil
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func fetchOrderItems(ctx context.Context, q queryer, orderID int) ([]model.SalesOrderItem, error) {
	rows, err := q.Query(ctx, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("query sales order items: %w", err)
	}
	defer rows.Close()

	items := make([]model.SalesOrderItem, 0)
	for rows.Next() {
		var it model.SalesOrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.SKU, &it.Qty, &it.UnitPrice); err != nil {
			return nil, fmt.Errorf("scan sales order item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sales order items: %w", err)
	}
	return items, nil
}
