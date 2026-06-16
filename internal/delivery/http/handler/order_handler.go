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

type OrderHandler struct {
	orders usecase.OrderUseCase
}

func NewOrderHandler(orders usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{orders: orders}
}

func (h *OrderHandler) Create(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	var req request.CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.ValidationError(c, response.FromValidator(err))
	}
	order, err := h.orders.Create(c.Request().Context(), userID, req.TicketTypeID, req.Quantity)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return c.JSON(http.StatusCreated, response.Envelope{
		Data:    response.NewOrderResponse(order),
		Message: "order created successfully",
	})
}

func (h *OrderHandler) List(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	var q request.ListOrdersQuery
	if err := c.Bind(&q); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid query parameters")
	}
	orders, meta, err := h.orders.List(c.Request().Context(), userID, q.Page, q.PerPage)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	items := make([]response.OrderResponse, len(orders))
	for i := range orders {
		items[i] = response.NewOrderResponse(&orders[i])
	}
	return response.List(c, items, response.PaginationMeta{
		Page:       meta.Page,
		PerPage:    meta.PerPage,
		Total:      meta.Total,
		TotalPages: meta.TotalPages,
	}, "success")
}

func (h *OrderHandler) Get(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.Error(c, http.StatusNotFound, "order not found")
	}
	order, err := h.orders.Get(c.Request().Context(), userID, id)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewOrderResponse(order), "success")
}

func (h *OrderHandler) Cancel(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.Error(c, http.StatusNotFound, "order not found")
	}
	order, err := h.orders.Cancel(c.Request().Context(), userID, id)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewOrderResponse(order), "order cancelled")
}
