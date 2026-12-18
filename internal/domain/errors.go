package domain

import (
	"errors"
	"fmt"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrNotFound         = errors.New("not found")
	ErrConflict         = errors.New("conflict")
	ErrValidation       = errors.New("validation error")
	ErrInvalidSignature = errors.New("invalid webhook signature")
)

// AppError wraps a sentinel domain error with a client-safe error code and message.
type AppError struct {
	Err     error
	Code    string
	Message string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewValidationError(message string) error {
	return &AppError{Err: ErrValidation, Code: "VALIDATION_ERROR", Message: message}
}

func NewUnauthorizedError(message string) error {
	return &AppError{Err: ErrUnauthorized, Code: "UNAUTHORIZED", Message: message}
}

func NewForbiddenError(message string) error {
	return &AppError{Err: ErrForbidden, Code: "FORBIDDEN", Message: message}
}

func NewNotFoundError(resource string) error {
	return &AppError{Err: ErrNotFound, Code: "NOT_FOUND", Message: fmt.Sprintf("%s not found", resource)}
}

func NewConflictError(message string) error {
	return &AppError{Err: ErrConflict, Code: "CONFLICT", Message: message}
}
