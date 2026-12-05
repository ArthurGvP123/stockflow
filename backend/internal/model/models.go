package model

import "time"

// Product represents an inventory item in the warehouse.
type Product struct {
	ID             int        `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int        `json:"price"`
	Stock          int        `json:"stock"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

// ProductListResponse represents a paginated list of products.
type ProductListResponse struct {
	Data  []Product `json:"data"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int       `json:"total"`
}

// StockMovement represents a single stock change audit entry.
type StockMovement struct {
	ID        int       `json:"id"`
	ProductID int       `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int       `json:"qty"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// StockMovementListResponse wraps product stock movement history.
type StockMovementListResponse struct {
	Data []StockMovement `json:"data"`
}

// SalesOrder represents a customer sales order header.
type SalesOrder struct {
	ID          int              `json:"id"`
	Customer    string           `json:"customer"`
	Status      string           `json:"status"`
	Total       int              `json:"total"`
	CreatedAt   time.Time        `json:"created_at"`
	CancelledAt *time.Time       `json:"cancelled_at"`
	Items       []SalesOrderItem `json:"items"`
}

// SalesOrderItem represents a line item inside a sales order.
type SalesOrderItem struct {
	ID        int    `json:"id"`
	OrderID   int    `json:"order_id"`
	SKU       string `json:"sku"`
	Qty       int    `json:"qty"`
	UnitPrice int    `json:"unit_price"`
}

// SalesOrderListResponse wraps a list of sales orders.
type SalesOrderListResponse struct {
	Data []SalesOrder `json:"data"`
}

// ErrorDetail defines the standard API error payload.
type ErrorDetail struct {
	Code      string `json:"code"`
	SKU       string `json:"sku,omitempty"`
	Available *int   `json:"available,omitempty"`
	Message   string `json:"message,omitempty"`
}

// ErrorResponse wraps ErrorDetail in the standard error envelope.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// CreateProductRequest represents the payload for POST /api/products.
type CreateProductRequest struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int   `json:"price"`
	Stock    *int   `json:"stock"`
	IsActive *bool  `json:"is_active"`
}

// UpdateProductRequest represents the payload for PUT /api/products/{id}.
type UpdateProductRequest struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int   `json:"price"`
	IsActive *bool  `json:"is_active"`
}

// AdjustStockRequest represents the payload for POST /api/products/{id}/stock.
type AdjustStockRequest struct {
	Type string  `json:"type"`
	Qty  *int    `json:"qty"`
	Note *string `json:"note"`
}

// CreateOrderItemRequest represents a single line item in POST /api/orders.
type CreateOrderItemRequest struct {
	SKU string `json:"sku"`
	Qty *int   `json:"qty"`
}

// CreateOrderRequest represents the payload for POST /api/orders.
type CreateOrderRequest struct {
	Customer string                   `json:"customer"`
	Items    []CreateOrderItemRequest `json:"items"`
}

// OrderItemInput represents a validated order item passed from service to repository.
type OrderItemInput struct {
	SKU string
	Qty int
}
