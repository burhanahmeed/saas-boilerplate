package models

import "time"

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

func NewAPIError(code, message string, details interface{}) *ErrorResponse {
	return &ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

// Common error constructors
func BadRequest(message string, details interface{}) *ErrorResponse {
	return NewAPIError("BAD_REQUEST", message, details)
}

func Unauthorized(message string) *ErrorResponse {
	return NewAPIError("UNAUTHORIZED", message, nil)
}

func Forbidden(message string) *ErrorResponse {
	return NewAPIError("FORBIDDEN", message, nil)
}

func NotFound(resource string) *ErrorResponse {
	return NewAPIError("NOT_FOUND", resource+" not found", nil)
}

func Conflict(message string, details interface{}) *ErrorResponse {
	return NewAPIError("CONFLICT", message, details)
}

func ValidationError(details interface{}) *ErrorResponse {
	return NewAPIError("VALIDATION_ERROR", "Validation failed", details)
}

func InternalError(message string) *ErrorResponse {
	return NewAPIError("INTERNAL_ERROR", message, nil)
}

type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Uptime    string            `json:"uptime"`
	Services  HealthServices    `json:"services"`
}

type HealthServices struct {
	Database string `json:"database"`
	Redis    string `json:"redis"`
}
