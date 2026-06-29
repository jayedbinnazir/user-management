package errors

import (
	"fmt"
	"net/http"
)

type AppError struct {
	HTTPStatus int         `json:"-"`
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func New(status int, code, message string) *AppError {
	return &AppError{HTTPStatus: status, Code: code, Message: message}
}

func NewWithDetails(status int, code, message string, details interface{}) *AppError {
	return &AppError{HTTPStatus: status, Code: code, Message: message, Details: details}
}

func NotFound(resource string) *AppError {
	return New(http.StatusNotFound, "ERR_NOT_FOUND", resource+" not found")
}

func BadRequest(message string) *AppError {
	return New(http.StatusBadRequest, "ERR_BAD_REQUEST", message)
}

func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, "ERR_UNAUTHORIZED", message)
}

func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, "ERR_FORBIDDEN", message)
}

func Conflict(message string) *AppError {
	return New(http.StatusConflict, "ERR_CONFLICT", message)
}

func Internal() *AppError {
	return New(http.StatusInternalServerError, "ERR_INTERNAL", "internal server error")
}

func Validation(details interface{}) *AppError {
	return NewWithDetails(http.StatusUnprocessableEntity, "ERR_VALIDATION", "validation failed", details)
}
