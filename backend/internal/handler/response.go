package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"stockflow/backend/internal/model"
)

// WriteJSON serializes payload as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteError writes a standardized error envelope response.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, model.ErrorResponse{
		Error: model.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

// HandleDomainError maps domain/service errors into standardized HTTP responses.
func HandleDomainError(w http.ResponseWriter, err error) {
	var valErr *model.ValidationError
	var stockErr *model.InsufficientStockError
	switch {
	case errors.As(err, &valErr):
		WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
	case errors.As(err, &stockErr):
		avail := stockErr.Available
		WriteJSON(w, http.StatusConflict, model.ErrorResponse{
			Error: model.ErrorDetail{
				Code:      "INSUFFICIENT_STOCK",
				SKU:       stockErr.SKU,
				Available: &avail,
				Message:   stockErr.Error(),
			},
		})
	case errors.Is(err, model.ErrNotFound):
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, model.ErrDuplicateSKU):
		WriteError(w, http.StatusConflict, "DUPLICATE_SKU", "sku already exists")
	case errors.Is(err, model.ErrProductHasHistory):
		WriteError(w, http.StatusConflict, "PRODUCT_HAS_HISTORY", "product has stock movement history and cannot be deleted")
	case errors.Is(err, model.ErrOrderAlreadyCancelled):
		WriteError(w, http.StatusConflict, "ORDER_ALREADY_CANCELLED", "order is already cancelled")
	case errors.Is(err, model.ErrIdempotencyConflict):
		WriteError(w, http.StatusConflict, "IDEMPOTENCY_KEY_CONFLICT", "idempotency key already used with a different request payload")
	default:
		log.Printf("internal error: %v", err)
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
