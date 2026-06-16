package response

import (
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/domain"
)

type Envelope struct {
	Data    any            `json:"data"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
	Message string         `json:"message"`
}

type ErrorEnvelope struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors,omitempty"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func OK(c echo.Context, data any, message string) error {
	return c.JSON(http.StatusOK, Envelope{Data: data, Message: message})
}

func Created(c echo.Context, data any, message string) error {
	return c.JSON(http.StatusCreated, Envelope{Data: data, Message: message})
}

func List(c echo.Context, data any, meta PaginationMeta, message string) error {
	return c.JSON(http.StatusOK, Envelope{Data: data, Meta: &meta, Message: message})
}

func Error(c echo.Context, status int, message string) error {
	return c.JSON(status, ErrorEnvelope{Message: message})
}

func ValidationError(c echo.Context, fieldErrors map[string][]string) error {
	return c.JSON(http.StatusUnprocessableEntity, ErrorEnvelope{
		Message: "validation failed",
		Errors:  fieldErrors,
	})
}

func FromValidator(err error) map[string][]string {
	result := make(map[string][]string)
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			field := jsonField(fe.Field())
			result[field] = append(result[field], buildMessage(fe))
		}
	}
	return result
}

func MapDomainError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrEmailTaken):
		return http.StatusConflict, err.Error()
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrInvalidCredential), errors.Is(err, domain.ErrSessionRevoked):
		return http.StatusUnauthorized, err.Error()
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func buildMessage(fe validator.FieldError) string {
	field := jsonField(fe.Field())
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email"
	case "min":
		return field + " must be at least " + fe.Param() + " characters"
	case "max":
		return field + " must be at most " + fe.Param() + " characters"
	case "oneof":
		return field + " must be one of: " + fe.Param()
	case "gte":
		return field + " must be greater than or equal to " + fe.Param()
	case "lte":
		return field + " must be less than or equal to " + fe.Param()
	default:
		return field + " is invalid"
	}
}

func jsonField(field string) string {
	out := make([]byte, 0, len(field)+4)
	for i, r := range field {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				out = append(out, '_')
			}
			out = append(out, byte(r-'A'+'a'))
		} else {
			out = append(out, byte(r))
		}
	}
	return string(out)
}
