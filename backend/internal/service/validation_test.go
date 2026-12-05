package service

import (
	"context"
	"errors"
	"testing"

	"stockflow/backend/internal/model"
)

func intPtr(v int) *int { return &v }

func TestProductServiceCreateValidation(t *testing.T) {
	svc := NewProductService(nil)

	cases := []struct {
		name string
		req  model.CreateProductRequest
	}{
		{"empty sku", model.CreateProductRequest{SKU: "  ", Name: "Tape", Price: intPtr(1000)}},
		{"empty name", model.CreateProductRequest{SKU: "SKU-1", Name: "", Price: intPtr(1000)}},
		{"nil price", model.CreateProductRequest{SKU: "SKU-1", Name: "Tape", Price: nil}},
		{"negative price", model.CreateProductRequest{SKU: "SKU-1", Name: "Tape", Price: intPtr(-1)}},
		{"negative stock", model.CreateProductRequest{SKU: "SKU-1", Name: "Tape", Price: intPtr(1000), Stock: intPtr(-5)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.req)
			if !errors.Is(err, model.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestStockServiceAdjustValidation(t *testing.T) {
	svc := NewStockService(nil)

	cases := []struct {
		name string
		id   int
		req  model.AdjustStockRequest
	}{
		{"invalid id", 0, model.AdjustStockRequest{Type: "in", Qty: intPtr(1)}},
		{"invalid type", 1, model.AdjustStockRequest{Type: "transfer", Qty: intPtr(1)}},
		{"nil qty", 1, model.AdjustStockRequest{Type: "in", Qty: nil}},
		{"zero qty", 1, model.AdjustStockRequest{Type: "out", Qty: intPtr(0)}},
		{"negative qty", 1, model.AdjustStockRequest{Type: "out", Qty: intPtr(-3)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.AdjustStock(context.Background(), tc.id, tc.req)
			if !errors.Is(err, model.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestOrderServiceCreateValidation(t *testing.T) {
	svc := NewOrderService(nil)

	cases := []struct {
		name string
		req  model.CreateOrderRequest
	}{
		{
			"empty customer",
			model.CreateOrderRequest{
				Customer: "   ",
				Items:    []model.CreateOrderItemRequest{{SKU: "SKU-001", Qty: intPtr(1)}},
			},
		},
		{
			"empty items",
			model.CreateOrderRequest{
				Customer: "Acme",
				Items:    []model.CreateOrderItemRequest{},
			},
		},
		{
			"zero qty",
			model.CreateOrderRequest{
				Customer: "Acme",
				Items:    []model.CreateOrderItemRequest{{SKU: "SKU-001", Qty: intPtr(0)}},
			},
		},
		{
			"duplicate sku",
			model.CreateOrderRequest{
				Customer: "Acme",
				Items: []model.CreateOrderItemRequest{
					{SKU: "SKU-001", Qty: intPtr(1)},
					{SKU: "SKU-001", Qty: intPtr(2)},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.req)
			if !errors.Is(err, model.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}
