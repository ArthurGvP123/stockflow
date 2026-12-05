package handler

import (
	"encoding/json"
	"net/http"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/service"
)

// StockHandler exposes HTTP endpoints for stock adjustments and movement history.
type StockHandler struct {
	svc *service.StockService
}

// NewStockHandler creates a StockHandler.
func NewStockHandler(svc *service.StockService) *StockHandler {
	return &StockHandler{svc: svc}
}

// Adjust handles POST /api/products/{id}/stock.
func (h *StockHandler) Adjust(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}

	var req model.AdjustStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON request body")
		return
	}

	product, err := h.svc.AdjustStock(r.Context(), id, req)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, product)
}

// ListMovements handles GET /api/products/{id}/movements.
func (h *StockHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}

	res, err := h.svc.ListMovements(r.Context(), id)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}
