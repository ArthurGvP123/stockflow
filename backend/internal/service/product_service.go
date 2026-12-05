package service

import (
	"context"
	"strings"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

// ProductService enforces business validation for product operations.
type ProductService struct {
	repo *repository.ProductRepository
}

// NewProductService creates a ProductService.
func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// List returns paginated products with normalized pagination bounds.
func (s *ProductService) List(ctx context.Context, search string, page, limit int) (model.ProductListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	return s.repo.List(ctx, strings.TrimSpace(search), page, limit)
}

// Create validates input and creates a new product.
func (s *ProductService) Create(ctx context.Context, req model.CreateProductRequest) (model.Product, error) {
	sku := strings.TrimSpace(req.SKU)
	name := strings.TrimSpace(req.Name)

	if sku == "" {
		return model.Product{}, &model.ValidationError{Message: "sku is required"}
	}
	if name == "" {
		return model.Product{}, &model.ValidationError{Message: "name is required"}
	}
	if req.Price == nil || *req.Price < 0 {
		return model.Product{}, &model.ValidationError{Message: "price must be a non-negative integer"}
	}

	stock := 0
	if req.Stock != nil {
		if *req.Stock < 0 {
			return model.Product{}, &model.ValidationError{Message: "stock must be a non-negative integer"}
		}
		stock = *req.Stock
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	return s.repo.Create(ctx, sku, name, *req.Price, stock, isActive)
}

// Update validates input and updates an existing product.
func (s *ProductService) Update(ctx context.Context, id int, req model.UpdateProductRequest) (model.Product, error) {
	if id <= 0 {
		return model.Product{}, &model.ValidationError{Message: "invalid product id"}
	}

	sku := strings.TrimSpace(req.SKU)
	name := strings.TrimSpace(req.Name)

	if sku == "" {
		return model.Product{}, &model.ValidationError{Message: "sku is required"}
	}
	if name == "" {
		return model.Product{}, &model.ValidationError{Message: "name is required"}
	}
	if req.Price == nil || *req.Price < 0 {
		return model.Product{}, &model.ValidationError{Message: "price must be a non-negative integer"}
	}

	return s.repo.Update(ctx, id, sku, name, *req.Price, req.IsActive)
}

// Delete removes a product if it has no movement history.
func (s *ProductService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &model.ValidationError{Message: "invalid product id"}
	}
	return s.repo.Delete(ctx, id)
}
