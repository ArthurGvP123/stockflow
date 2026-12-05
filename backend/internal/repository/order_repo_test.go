package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"stockflow/backend/internal/model"
)

func setupTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_ = godotenv.Load("../../.env")

	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		dbURL = "postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Skipf("skipping integration test (pool error): %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("skipping integration test (database unreachable): %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func insertTestProduct(t *testing.T, pool *pgxpool.Pool, sku string, price, stock int) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(), `
		INSERT INTO products (sku, name, price, stock, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id
	`, sku, "Test "+sku, price, stock).Scan(&id)
	if err != nil {
		t.Fatalf("insert test product %s: %v", sku, err)
	}

	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM stock_movements WHERE product_id = $1`, id)
		_, _ = pool.Exec(ctx, `
			DELETE FROM sales_orders
			WHERE id IN (SELECT order_id FROM sales_order_items WHERE sku = $1)
		`, sku)
		_, _ = pool.Exec(ctx, `DELETE FROM sales_order_items WHERE sku = $1`, sku)
		_, _ = pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	})
	return id
}

func getProductStock(t *testing.T, pool *pgxpool.Pool, productID int) int {
	t.Helper()
	var stock int
	if err := pool.QueryRow(context.Background(), `SELECT stock FROM products WHERE id = $1`, productID).Scan(&stock); err != nil {
		t.Fatalf("query stock for product %d: %v", productID, err)
	}
	return stock
}

func countMovements(t *testing.T, pool *pgxpool.Pool, productID int) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM stock_movements WHERE product_id = $1`, productID).Scan(&count); err != nil {
		t.Fatalf("count movements for product %d: %v", productID, err)
	}
	return count
}

func TestStockAdjust_HappyPath_And_InsufficientStock(t *testing.T) {
	pool := setupTestPool(t)
	repo := NewStockRepository(pool)
	sku := fmt.Sprintf("TEST-STK-%d", time.Now().UnixNano())
	prodID := insertTestProduct(t, pool, sku, 10000, 5)

	noteIn := "Restock test"
	updated, err := repo.AdjustStock(context.Background(), prodID, "in", 3, &noteIn)
	if err != nil {
		t.Fatalf("expected stock in to succeed, got %v", err)
	}
	if updated.Stock != 8 {
		t.Fatalf("expected stock 8, got %d", updated.Stock)
	}
	if countMovements(t, pool, prodID) != 1 {
		t.Fatalf("expected 1 stock movement row")
	}

	noteOut := "Overdraw test"
	_, err = repo.AdjustStock(context.Background(), prodID, "out", 20, &noteOut)
	var stockErr *model.InsufficientStockError
	if !errors.As(err, &stockErr) {
		t.Fatalf("expected InsufficientStockError, got %v", err)
	}
	if stockErr.Available != 8 {
		t.Fatalf("expected available 8, got %d", stockErr.Available)
	}
	if getProductStock(t, pool, prodID) != 8 {
		t.Fatalf("expected stock to remain 8 after rejected overdraw")
	}
	if countMovements(t, pool, prodID) != 1 {
		t.Fatalf("expected no extra movement row on rejected overdraw")
	}
}

func TestOrderCreate_InsufficientStock_NothingWritten(t *testing.T) {
	pool := setupTestPool(t)
	repo := NewOrderRepository(pool)
	ts := time.Now().UnixNano()
	skuA := fmt.Sprintf("TEST-ORD-A-%d", ts)
	skuB := fmt.Sprintf("TEST-ORD-B-%d", ts)
	idA := insertTestProduct(t, pool, skuA, 15000, 10)
	idB := insertTestProduct(t, pool, skuB, 25000, 2)

	_, err := repo.Create(context.Background(), "Rollback Test Customer", []model.OrderItemInput{
		{SKU: skuA, Qty: 4},
		{SKU: skuB, Qty: 5},
	})
	var stockErr *model.InsufficientStockError
	if !errors.As(err, &stockErr) {
		t.Fatalf("expected InsufficientStockError, got %v", err)
	}
	if stockErr.SKU != skuB || stockErr.Available != 2 {
		t.Fatalf("expected sku=%s available=2, got sku=%s available=%d", skuB, stockErr.SKU, stockErr.Available)
	}

	if got := getProductStock(t, pool, idA); got != 10 {
		t.Fatalf("expected product A stock to remain 10, got %d", got)
	}
	if got := getProductStock(t, pool, idB); got != 2 {
		t.Fatalf("expected product B stock to remain 2, got %d", got)
	}
	if countMovements(t, pool, idA) != 0 || countMovements(t, pool, idB) != 0 {
		t.Fatalf("expected 0 stock movements when order fails")
	}
}

func TestOrderCreate_HappyPath_And_Cancel(t *testing.T) {
	pool := setupTestPool(t)
	repo := NewOrderRepository(pool)
	sku := fmt.Sprintf("TEST-ORD-HP-%d", time.Now().UnixNano())
	prodID := insertTestProduct(t, pool, sku, 15000, 10)

	order, err := repo.Create(context.Background(), "Happy Path Customer", []model.OrderItemInput{
		{SKU: sku, Qty: 4},
	})
	if err != nil {
		t.Fatalf("expected order creation to succeed, got %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM sales_order_items WHERE order_id = $1`, order.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sales_orders WHERE id = $1`, order.ID)
	})

	if order.Total != 60000 || order.Status != "CREATED" {
		t.Fatalf("unexpected order total=%d status=%s", order.Total, order.Status)
	}
	if got := getProductStock(t, pool, prodID); got != 6 {
		t.Fatalf("expected stock 6 after order, got %d", got)
	}
	if countMovements(t, pool, prodID) != 1 {
		t.Fatalf("expected 1 stock movement after order")
	}

	cancelled, err := repo.Cancel(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("expected cancel to succeed, got %v", err)
	}
	if cancelled.Status != "CANCELLED" || cancelled.CancelledAt == nil {
		t.Fatalf("expected CANCELLED status and non-nil cancelled_at")
	}
	if got := getProductStock(t, pool, prodID); got != 10 {
		t.Fatalf("expected stock restored to 10, got %d", got)
	}
	if countMovements(t, pool, prodID) != 2 {
		t.Fatalf("expected 2 stock movements after cancel")
	}

	_, err = repo.Cancel(context.Background(), order.ID)
	if !errors.Is(err, model.ErrOrderAlreadyCancelled) {
		t.Fatalf("expected ErrOrderAlreadyCancelled on second cancel, got %v", err)
	}
}

func TestOrderCreate_Concurrency_NeverNegative(t *testing.T) {
	pool := setupTestPool(t)
	repo := NewOrderRepository(pool)
	sku := fmt.Sprintf("TEST-CONC-%d", time.Now().UnixNano())
	prodID := insertTestProduct(t, pool, sku, 20000, 5)

	const goroutines = 10
	const qtyPerOrder = 2

	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	insufficientCount := 0
	otherErrCount := 0
	createdOrderIDs := make([]int, 0)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			order, err := repo.Create(context.Background(), fmt.Sprintf("Concurrent Buyer %d", idx), []model.OrderItemInput{
				{SKU: sku, Qty: qtyPerOrder},
			})

			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successCount++
				createdOrderIDs = append(createdOrderIDs, order.ID)
				return
			}
			var stockErr *model.InsufficientStockError
			if errors.As(err, &stockErr) {
				insufficientCount++
				return
			}
			otherErrCount++
			t.Logf("unexpected error in goroutine %d: %v", idx, err)
		}(i)
	}
	wg.Wait()

	t.Cleanup(func() {
		for _, oid := range createdOrderIDs {
			_, _ = pool.Exec(context.Background(), `DELETE FROM sales_order_items WHERE order_id = $1`, oid)
			_, _ = pool.Exec(context.Background(), `DELETE FROM sales_orders WHERE id = $1`, oid)
		}
	})

	if otherErrCount != 0 {
		t.Fatalf("expected 0 unexpected errors, got %d", otherErrCount)
	}
	if successCount != 2 || insufficientCount != 8 {
		t.Fatalf("expected 2 successes and 8 insufficient-stock rejections, got success=%d insufficient=%d", successCount, insufficientCount)
	}
	if finalStock := getProductStock(t, pool, prodID); finalStock != 1 {
		t.Fatalf("expected final stock to be 1 (never negative), got %d", finalStock)
	}
}

func TestOrderCreate_IdempotencyKey_NoDoubleOrder(t *testing.T) {
	pool := setupTestPool(t)
	repo := NewOrderRepository(pool)
	ts := time.Now().UnixNano()
	sku := fmt.Sprintf("TEST-IDEMP-%d", ts)
	idemKey := fmt.Sprintf("idem-key-%d", ts)
	prodID := insertTestProduct(t, pool, sku, 30000, 10)

	items := []model.OrderItemInput{{SKU: sku, Qty: 3}}
	first, err := repo.CreateWithIdempotency(context.Background(), "Idempotent Buyer", items, idemKey)
	if err != nil {
		t.Fatalf("first idempotent order failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM idempotency_keys WHERE key = $1`, idemKey)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sales_order_items WHERE order_id = $1`, first.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sales_orders WHERE id = $1`, first.ID)
	})

	second, err := repo.CreateWithIdempotency(context.Background(), "Idempotent Buyer", items, idemKey)
	if err != nil {
		t.Fatalf("retry with same idempotency key failed: %v", err)
	}
	if second.ID != first.ID || second.Total != first.Total {
		t.Fatalf("expected same order returned on retry: first=%d second=%d", first.ID, second.ID)
	}
	if got := getProductStock(t, pool, prodID); got != 7 {
		t.Fatalf("expected stock to be deducted only once (7), got %d", got)
	}
	if countMovements(t, pool, prodID) != 1 {
		t.Fatalf("expected only 1 stock movement row on idempotent retry")
	}

	_, err = repo.CreateWithIdempotency(context.Background(), "Different Buyer", items, idemKey)
	if !errors.Is(err, model.ErrIdempotencyConflict) {
		t.Fatalf("expected ErrIdempotencyConflict on payload mismatch, got %v", err)
	}
}
