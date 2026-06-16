package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/middleware"
	"github.com/harisoche/ticketing-api/internal/delivery/http/request"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

type ProfileHandler struct {
	profile usecase.ProfileUseCase
}

func NewProfileHandler(profile usecase.ProfileUseCase) *ProfileHandler {
	return &ProfileHandler{profile: profile}
}

func (h *ProfileHandler) Me(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	user, err := h.profile.Get(c.Request().Context(), userID)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewUserResponse(user), "success")
}

func (h *ProfileHandler) Update(c echo.Context) error {
	userID, ok := c.Get(middleware.ContextUserID).(int64)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	var req request.UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.ValidationError(c, response.FromValidator(err))
	}
	user, err := h.profile.UpdateName(c.Request().Context(), userID, req.Name)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewUserResponse(user), "profile updated")
}
