package service

import (
	"context"
	"strings"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

// StockService enforces business rules for stock adjustments and movement queries.
type StockService struct {
	repo *repository.StockRepository
}

// NewStockService creates a StockService.
func NewStockService(repo *repository.StockRepository) *StockService {
	return &StockService{repo: repo}
}

// AdjustStock validates direction and quantity before delegating atomic persistence.
func (s *StockService) AdjustStock(ctx context.Context, productID int, req model.AdjustStockRequest) (model.Product, error) {
	if productID <= 0 {
		return model.Product{}, &model.ValidationError{Message: "invalid product id"}
	}

	moveType := strings.TrimSpace(req.Type)
	if moveType != "in" && moveType != "out" {
		return model.Product{}, &model.ValidationError{Message: "type must be 'in' or 'out'"}
	}

	if req.Qty == nil || *req.Qty <= 0 {
		return model.Product{}, &model.ValidationError{Message: "qty must be a positive integer"}
	}

	var note *string
	if req.Note != nil {
		trimmed := strings.TrimSpace(*req.Note)
		if trimmed != "" {
			note = &trimmed
		}
	}

	return s.repo.AdjustStock(ctx, productID, moveType, *req.Qty, note)
}

// ListMovements validates product ID and fetches movement history.
func (s *StockService) ListMovements(ctx context.Context, productID int) (model.StockMovementListResponse, error) {
	if productID <= 0 {
		return model.StockMovementListResponse{}, &model.ValidationError{Message: "invalid product id"}
	}
	return s.repo.ListMovements(ctx, productID)
}
