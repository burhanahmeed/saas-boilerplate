package middleware

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler is a custom error handler for Fiber
func ErrorHandler(c *fiber.Ctx, err error) error {
	// Default status code
	code := fiber.StatusInternalServerError

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// Log the error
	if code >= 500 {
		log.Printf("Error: %v", err)
	}

	// Return error response
	return c.Status(code).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    getErrorCode(code),
			"message": getErrorMessage(err),
		},
	})
}

func getErrorCode(code int) string {
	switch code {
	case 400:
		return "BAD_REQUEST"
	case 401:
		return "UNAUTHORIZED"
	case 403:
		return "FORBIDDEN"
	case 404:
		return "NOT_FOUND"
	case 409:
		return "CONFLICT"
	case 422:
		return "VALIDATION_ERROR"
	case 429:
		return "RATE_LIMIT_EXCEEDED"
	case 500:
		return "INTERNAL_ERROR"
	default:
		return "UNKNOWN_ERROR"
	}
}

func getErrorMessage(err error) string {
	if e, ok := err.(*fiber.Error); ok {
		return e.Message
	}
	if err != nil {
		return err.Error()
	}
	return "An unexpected error occurred"
}

// HTTPError is a custom error type for API errors
type HTTPError struct {
	Code    int
	Message string
	Details interface{}
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(code int, message string, details interface{}) *HTTPError {
	return &HTTPError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// Helper functions for common errors
func BadRequest(message string, details interface{}) error {
	return &HTTPError{Code: 400, Message: message, Details: details}
}

func Unauthorized(message string) error {
	return &HTTPError{Code: 401, Message: message}
}

func Forbidden(message string) error {
	return &HTTPError{Code: 403, Message: message}
}

func NotFound(resource string) error {
	return &HTTPError{Code: 404, Message: fmt.Sprintf("%s not found", resource)}
}

func Conflict(message string, details interface{}) error {
	return &HTTPError{Code: 409, Message: message, Details: details}
}

func ValidationError(details interface{}) error {
	return &HTTPError{Code: 422, Message: "Validation failed", Details: details}
}
