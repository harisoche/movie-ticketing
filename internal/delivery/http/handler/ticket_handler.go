package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/middleware"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

type TicketHandler struct {
	tickets usecase.TicketUseCase
}

func NewTicketHandler(tickets usecase.TicketUseCase) *TicketHandler {
	return &TicketHandler{tickets: tickets}
}

func (h *TicketHandler) List(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	tickets, err := h.tickets.List(c.Request().Context(), userID)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	items := make([]response.TicketListItem, len(tickets))
	for i, t := range tickets {
		items[i] = response.NewTicketListItem(t)
	}
	return response.OK(c, items, "success")
}

func (h *TicketHandler) Get(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.Error(c, http.StatusNotFound, "ticket not found")
	}
	t, err := h.tickets.Get(c.Request().Context(), userID, id)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewTicketDetailResponse(t), "success")
}
