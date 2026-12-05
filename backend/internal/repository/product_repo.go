package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/model"
)

// ProductRepository handles PostgreSQL persistence for products.
type ProductRepository struct {
	pool *pgxpool.Pool
}

// NewProductRepository creates a ProductRepository backed by pgxpool.
func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

// List returns paginated products matching optional case-insensitive search on sku or name.
// last_movement_at is derived directly from stock_movements via LEFT JOIN.
func (r *ProductRepository) List(ctx context.Context, search string, page, limit int) (model.ProductListResponse, error) {
	offset := (page - 1) * limit

	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM products
		WHERE ($1 = '' OR sku ILIKE '%' || $1 || '%' OR name ILIKE '%' || $1 || '%')
	`
	if err := r.pool.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return model.ProductListResponse{}, fmt.Errorf("count products: %w", err)
	}

	listQuery := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			p.created_at,
			MAX(sm.created_at) AS last_movement_at
		FROM products p
		LEFT JOIN stock_movements sm ON sm.product_id = p.id
		WHERE ($1 = '' OR p.sku ILIKE '%' || $1 || '%' OR p.name ILIKE '%' || $1 || '%')
		GROUP BY p.id
		ORDER BY p.id DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, listQuery, search, limit, offset)
	if err != nil {
		return model.ProductListResponse{}, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	items := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.CreatedAt,
			&p.LastMovementAt,
		); err != nil {
			return model.ProductListResponse{}, fmt.Errorf("scan product: %w", err)
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return model.ProductListResponse{}, fmt.Errorf("iterate products: %w", err)
	}

	return model.ProductListResponse{
		Data:  items,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

// Create inserts a new product row.
func (r *ProductRepository) Create(ctx context.Context, sku, name string, price, stock int, isActive bool) (model.Product, error) {
	query := `
		INSERT INTO products (sku, name, price, stock, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, sku, name, price, stock, is_active, created_at
	`
	var p model.Product
	err := r.pool.QueryRow(ctx, query, sku, name, price, stock, isActive).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Product{}, model.ErrDuplicateSKU
		}
		return model.Product{}, fmt.Errorf("insert product: %w", err)
	}
	return p, nil
}

// Update modifies an existing product by ID and returns the updated record.
func (r *ProductRepository) Update(ctx context.Context, id int, sku, name string, price int, isActive *bool) (model.Product, error) {
	query := `
		UPDATE products
		SET sku = $2,
			name = $3,
			price = $4,
			is_active = COALESCE($5, is_active)
		WHERE id = $1
		RETURNING
			id,
			sku,
			name,
			price,
			stock,
			is_active,
			created_at,
			(SELECT MAX(created_at) FROM stock_movements WHERE product_id = products.id) AS last_movement_at
	`
	var p model.Product
	err := r.pool.QueryRow(ctx, query, id, sku, name, price, isActive).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.LastMovementAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, model.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Product{}, model.ErrDuplicateSKU
		}
		return model.Product{}, fmt.Errorf("update product: %w", err)
	}
	return p, nil
}

// Delete removes a product only if it has no stock movement history.
func (r *ProductRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete product tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`, id).Scan(&exists); err != nil {
		return fmt.Errorf("check product existence: %w", err)
	}
	if !exists {
		return model.ErrNotFound
	}

	var hasHistory bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stock_movements WHERE product_id = $1)`, id).Scan(&hasHistory); err != nil {
		return fmt.Errorf("check product movement history: %w", err)
	}
	if hasHistory {
		return model.ErrProductHasHistory
	}

	if _, err := tx.Exec(ctx, `DELETE FROM products WHERE id = $1`, id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return model.ErrProductHasHistory
		}
		return fmt.Errorf("delete product: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete product tx: %w", err)
	}
	return nil
}
