package service

import (
	"context"
	"fmt"
	"strings"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

// OrderService validates sales order requests before executing atomic persistence.
type OrderService struct {
	repo *repository.OrderRepository
}

// NewOrderService creates an OrderService.
func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// Create validates customer, non-empty items, positive quantities, and unique SKUs.
func (s *OrderService) Create(ctx context.Context, req model.CreateOrderRequest) (model.SalesOrder, error) {
	return s.CreateWithIdempotency(ctx, req, "")
}

// CreateWithIdempotency validates the order request and passes an optional Idempotency-Key.
func (s *OrderService) CreateWithIdempotency(ctx context.Context, req model.CreateOrderRequest, idempotencyKey string) (model.SalesOrder, error) {
	customer := strings.TrimSpace(req.Customer)
	if customer == "" {
		return model.SalesOrder{}, &model.ValidationError{Message: "customer is required"}
	}
	if len(req.Items) == 0 {
		return model.SalesOrder{}, &model.ValidationError{Message: "items must not be empty"}
	}

	seenSKUs := make(map[string]struct{}, len(req.Items))
	validatedItems := make([]model.OrderItemInput, 0, len(req.Items))

	for i, raw := range req.Items {
		sku := strings.TrimSpace(raw.SKU)
		if sku == "" {
			return model.SalesOrder{}, &model.ValidationError{
				Message: fmt.Sprintf("items[%d].sku is required", i),
			}
		}
		if raw.Qty == nil || *raw.Qty <= 0 {
			return model.SalesOrder{}, &model.ValidationError{
				Message: fmt.Sprintf("items[%d].qty must be a positive integer", i),
			}
		}
		if _, dup := seenSKUs[sku]; dup {
			return model.SalesOrder{}, &model.ValidationError{
				Message: fmt.Sprintf("duplicate sku in order: %s", sku),
			}
		}
		seenSKUs[sku] = struct{}{}
		validatedItems = append(validatedItems, model.OrderItemInput{
			SKU: sku,
			Qty: *raw.Qty,
		})
	}

	return s.repo.CreateWithIdempotency(ctx, customer, validatedItems, strings.TrimSpace(idempotencyKey))
}

// List returns all sales orders ordered newest first.
func (s *OrderService) List(ctx context.Context) (model.SalesOrderListResponse, error) {
	return s.repo.List(ctx)
}

// GetByID returns a sales order with its line items.
func (s *OrderService) GetByID(ctx context.Context, id int) (model.SalesOrder, error) {
	if id <= 0 {
		return model.SalesOrder{}, &model.ValidationError{Message: "invalid order id"}
	}
	return s.repo.GetByID(ctx, id)
}

// Cancel cancels an existing order and restores its item stock.
func (s *OrderService) Cancel(ctx context.Context, id int) (model.SalesOrder, error) {
	if id <= 0 {
		return model.SalesOrder{}, &model.ValidationError{Message: "invalid order id"}
	}
	return s.repo.Cancel(ctx, id)
}
