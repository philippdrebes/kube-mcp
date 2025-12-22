package util

import (
	"fmt"
)

// MCPError represents an MCP-specific error that can be returned to the client
type MCPError struct {
	// Code is the error code (similar to HTTP status codes)
	Code int

	// Message is the human-readable error message
	Message string

	// Err is the underlying error (if any)
	Err error

	// Suggestions are optional suggestions for fixing the error
	Suggestions []string
}

// Error implements the error interface
func (e *MCPError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap implements error unwrapping
func (e *MCPError) Unwrap() error {
	return e.Err
}

// ToMCPContent converts the error to MCP content format
func (e *MCPError) ToMCPContent() string {
	msg := e.Message
	if e.Err != nil {
		msg += fmt.Sprintf("\n\nError: %v", e.Err)
	}
	if len(e.Suggestions) > 0 {
		msg += "\n\nSuggestions:"
		for _, suggestion := range e.Suggestions {
			msg += fmt.Sprintf("\n  - %s", suggestion)
		}
	}
	return msg
}

// Common error codes
const (
	ErrCodeBadRequest          = 400
	ErrCodeUnauthorized        = 401
	ErrCodeForbidden           = 403
	ErrCodeNotFound            = 404
	ErrCodeConflict            = 409
	ErrCodeInvalidInput        = 422
	ErrCodeInternalServerError = 500
	ErrCodeServiceUnavailable  = 503
	ErrCodeTimeout             = 504
)

// NewMCPError creates a new MCP error
func NewMCPError(code int, message string, err error) *MCPError {
	return &MCPError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// NewBadRequestError creates a bad request error
func NewBadRequestError(message string, err error) *MCPError {
	return &MCPError{
		Code:    ErrCodeBadRequest,
		Message: message,
		Err:     err,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resourceType, resourceName string) *MCPError {
	return &MCPError{
		Code:    ErrCodeNotFound,
		Message: fmt.Sprintf("%s '%s' not found", resourceType, resourceName),
		Suggestions: []string{
			"Check if the resource name is correct",
			"Verify you're using the correct namespace",
			"Use list command to see available resources",
		},
	}
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(operation, resourceType string, err error) *MCPError {
	return &MCPError{
		Code:    ErrCodeForbidden,
		Message: fmt.Sprintf("permission denied: cannot %s %s", operation, resourceType),
		Err:     err,
		Suggestions: []string{
			"Check your RBAC permissions",
			"Verify the service account has the required roles",
			"Contact your cluster administrator",
		},
	}
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(err error) *MCPError {
	return &MCPError{
		Code:    ErrCodeUnauthorized,
		Message: "authentication failed",
		Err:     err,
		Suggestions: []string{
			"Check your kubeconfig credentials",
			"Verify your authentication token is valid",
			"Run 'kubectl config view' to check your configuration",
		},
	}
}

// NewConflictError creates a conflict error
func NewConflictError(resourceType, resourceName string, err error) *MCPError {
	return &MCPError{
		Code:    ErrCodeConflict,
		Message: fmt.Sprintf("conflict updating %s '%s'", resourceType, resourceName),
		Err:     err,
		Suggestions: []string{
			"The resource may have been modified by another process",
			"Try fetching the latest version and retrying",
			"Use patch instead of update to avoid conflicts",
		},
	}
}

// NewInvalidInputError creates an invalid input error
func NewInvalidInputError(field, reason string) *MCPError {
	return &MCPError{
		Code:    ErrCodeInvalidInput,
		Message: fmt.Sprintf("invalid input for field '%s': %s", field, reason),
	}
}

// NewTimeoutError creates a timeout error
func NewTimeoutError(operation string, err error) *MCPError {
	return &MCPError{
		Code:    ErrCodeTimeout,
		Message: fmt.Sprintf("timeout during %s", operation),
		Err:     err,
		Suggestions: []string{
			"The operation took too long to complete",
			"Try again with a smaller request",
			"Check if the Kubernetes API server is responsive",
		},
	}
}

// WrapError wraps an error with additional context
func WrapError(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}
