package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/model"
)

// StockRepository handles PostgreSQL persistence for stock adjustments and movement history.
type StockRepository struct {
	pool *pgxpool.Pool
}

// NewStockRepository creates a StockRepository backed by pgxpool.
func NewStockRepository(pool *pgxpool.Pool) *StockRepository {
	return &StockRepository{pool: pool}
}

// AdjustStock atomically updates product stock and inserts a stock_movements record.
// For 'out' adjustments, stock >= qty is guarded directly inside the UPDATE statement.
func (r *StockRepository) AdjustStock(ctx context.Context, productID int, moveType string, qty int, note *string) (model.Product, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Product{}, fmt.Errorf("begin adjust stock tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var p model.Product
	if moveType == "in" {
		query := `
			UPDATE products
			SET stock = stock + $2
			WHERE id = $1
			RETURNING id, sku, name, price, stock, is_active, created_at
		`
		err = tx.QueryRow(ctx, query, productID, qty).Scan(
			&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.IsActive, &p.CreatedAt,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.Product{}, model.ErrNotFound
			}
			return model.Product{}, fmt.Errorf("increment stock: %w", err)
		}
	} else {
		query := `
			UPDATE products
			SET stock = stock - $2
			WHERE id = $1 AND stock >= $2
			RETURNING id, sku, name, price, stock, is_active, created_at
		`
		err = tx.QueryRow(ctx, query, productID, qty).Scan(
			&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.IsActive, &p.CreatedAt,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				var available int
				checkErr := tx.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1`, productID).Scan(&available)
				if errors.Is(checkErr, pgx.ErrNoRows) {
					return model.Product{}, model.ErrNotFound
				}
				if checkErr != nil {
					return model.Product{}, fmt.Errorf("check available stock: %w", checkErr)
				}
				return model.Product{}, &model.InsufficientStockError{Available: available}
			}
			return model.Product{}, fmt.Errorf("decrement stock: %w", err)
		}
	}

	var movementCreatedAt time.Time
	insertMovement := `
		INSERT INTO stock_movements (product_id, type, qty, note)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`
	if err := tx.QueryRow(ctx, insertMovement, productID, moveType, qty, note).Scan(&movementCreatedAt); err != nil {
		return model.Product{}, fmt.Errorf("insert stock movement: %w", err)
	}
	p.LastMovementAt = &movementCreatedAt

	if err := tx.Commit(ctx); err != nil {
		return model.Product{}, fmt.Errorf("commit adjust stock tx: %w", err)
	}
	return p, nil
}

// ListMovements returns stock movement history for a product, newest first.
func (r *StockRepository) ListMovements(ctx context.Context, productID int) (model.StockMovementListResponse, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`, productID).Scan(&exists); err != nil {
		return model.StockMovementListResponse{}, fmt.Errorf("check product existence: %w", err)
	}
	if !exists {
		return model.StockMovementListResponse{}, model.ErrNotFound
	}

	query := `
		SELECT id, product_id, type, qty, note, created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC
	`
	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return model.StockMovementListResponse{}, fmt.Errorf("query stock movements: %w", err)
	}
	defer rows.Close()

	movements := make([]model.StockMovement, 0)
	for rows.Next() {
		var m model.StockMovement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt); err != nil {
			return model.StockMovementListResponse{}, fmt.Errorf("scan stock movement: %w", err)
		}
		movements = append(movements, m)
	}
	if err := rows.Err(); err != nil {
		return model.StockMovementListResponse{}, fmt.Errorf("iterate stock movements: %w", err)
	}

	return model.StockMovementListResponse{Data: movements}, nil
}
