package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/middleware"
	"github.com/harisoche/ticketing-api/internal/delivery/http/request"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

type PaymentHandler struct {
	payments usecase.PaymentUseCase
}

func NewPaymentHandler(payments usecase.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

func (h *PaymentHandler) Pay(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.Error(c, http.StatusNotFound, "order not found")
	}
	var req request.PayOrderRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.ValidationError(c, response.FromValidator(err))
	}
	result, err := h.payments.Pay(c.Request().Context(), userID, id, req.PaymentMethod)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewPayOrderResponse(result), "payment successful")
}
