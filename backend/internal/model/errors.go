package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound               = errors.New("resource not found")
	ErrDuplicateSKU           = errors.New("sku already exists")
	ErrProductHasHistory      = errors.New("product has stock movement history")
	ErrValidation             = errors.New("validation error")
	ErrInsufficientStock     = errors.New("insufficient stock")
	ErrOrderAlreadyCancelled = errors.New("order is already cancelled")
	ErrIdempotencyConflict   = errors.New("idempotency key reused with different payload")
)

// ValidationError carries a human-readable message for 400 responses.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// InsufficientStockError carries the available stock (and optional SKU) for 409 responses.
type InsufficientStockError struct {
	SKU       string
	Available int
}

func (e *InsufficientStockError) Error() string {
	if e.SKU != "" {
		return fmt.Sprintf("insufficient stock for %s (available: %d)", e.SKU, e.Available)
	}
	return fmt.Sprintf("insufficient stock (available: %d)", e.Available)
}

func (e *InsufficientStockError) Unwrap() error {
	return ErrInsufficientStock
}
