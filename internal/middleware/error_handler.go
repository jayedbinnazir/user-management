package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
)

// ErrorHandler catches any error attached via c.Error(err) and writes a
// structured JSON response. Handlers should call c.Error(err) then return —
// they must NOT write their own response after that.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err
		response.Error(c, classify(err))
	}
}

// classify converts any error into an AppError.
// Known error types get specific status codes; everything else becomes 500
// so internal details never leak to the client.
func classify(err error) *apperrors.AppError {
	// Already an AppError — pass through.
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	// go-playground/validator field errors (from ShouldBindJSON etc.)
	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		return apperrors.Validation(extractFieldErrors(valErrs))
	}

	// Malformed JSON body.
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return apperrors.BadRequest(fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset))
	}

	// JSON type mismatch (e.g. string where int expected).
	var unmarshalErr *json.UnmarshalTypeError
	if errors.As(err, &unmarshalErr) {
		return apperrors.BadRequest(
			fmt.Sprintf("field '%s' must be %s", unmarshalErr.Field, unmarshalErr.Type),
		)
	}

	// Empty body.
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return apperrors.BadRequest("request body must not be empty")
	}

	// Anything else is an unhandled server error — log it, don't leak it.
	log.Printf("unhandled error: %v", err)
	return apperrors.Internal()
}

// extractFieldErrors converts validator.ValidationErrors into a map of
// json_field_name → human-readable message.
func extractFieldErrors(errs validator.ValidationErrors) map[string]string {
	fields := make(map[string]string, len(errs))
	for _, fe := range errs {
		fields[jsonFieldName(fe)] = fieldMessage(fe)
	}
	return fields
}

// jsonFieldName returns the lowercase field name. Gin's default binding
// engine doesn't expose the json tag directly, so we lowercase the struct
// field name which matches json tag conventions in this project.
func jsonFieldName(fe validator.FieldError) string {
	return strings.ToLower(fe.Field())
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("minimum length is %s", fe.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be >= %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be <= %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "url":
		return "must be a valid URL"
	case "uuid":
		return "must be a valid UUID"
	default:
		return fmt.Sprintf("failed '%s' validation", fe.Tag())
	}
}
