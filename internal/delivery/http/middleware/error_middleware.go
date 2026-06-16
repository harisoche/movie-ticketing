package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
)

func ErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	if he, ok := err.(*echo.HTTPError); ok {
		msg := http.StatusText(he.Code)
		if m, ok := he.Message.(string); ok {
			msg = m
		}
		_ = response.Error(c, he.Code, msg)
		return
	}

	status, msg := response.MapDomainError(err)
	_ = response.Error(c, status, msg)
}
