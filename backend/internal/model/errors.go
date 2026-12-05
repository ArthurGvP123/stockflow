package model

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrDuplicateSKU      = errors.New("sku already exists")
	ErrProductHasHistory = errors.New("product has stock movement history")
	ErrValidation        = errors.New("validation error")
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
