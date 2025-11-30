package models

import "net/http"

// APIError represents a common error response structure
type APIError struct {
	Code    int    // HTTP Status code (400, 409, 500)
	Message string // Error message
}

// Error implements the error interface
func (e *APIError) Error() string {
	return e.Message
}

// NewConflictError creates an error when resource is duplicated (409)
func NewConflictError(msg string) *APIError {
	return &APIError{Code: http.StatusConflict, Message: msg}
}

// NewInternalError creates an internal system error (500)
func NewInternalError(msg string) *APIError {
	return &APIError{Code: http.StatusInternalServerError, Message: msg}
}

// NewBadRequestError creates a bad request error (400)
func NewBadRequestError(msg string) *APIError {
	return &APIError{Code: http.StatusBadRequest, Message: msg}
}

// NewUnauthorizedError creates an authentication error (401)
func NewUnauthorizedError(msg string) *APIError {
	return &APIError{Code: http.StatusUnauthorized, Message: msg}
}
