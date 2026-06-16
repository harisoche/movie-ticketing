package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/middleware"
	"github.com/harisoche/ticketing-api/internal/delivery/http/request"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

type AuthHandler struct {
	auth usecase.AuthUseCase
}

func NewAuthHandler(auth usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req request.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.ValidationError(c, response.FromValidator(err))
	}

	result, err := h.auth.Register(c.Request().Context(), req.Name, req.Email, req.Password)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}

	return c.JSON(http.StatusCreated, response.Envelope{
		Data: response.AuthResponse{
			AccessToken: result.AccessToken,
			TokenType:   result.TokenType,
			ExpiresIn:   result.ExpiresIn,
			User:        response.NewUserResponse(result.User),
		},
		Message: "registration successful",
	})
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req request.LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return response.ValidationError(c, response.FromValidator(err))
	}

	result, err := h.auth.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredential) {
			return response.Error(c, http.StatusUnauthorized, "invalid email or password")
		}
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}

	return response.OK(c, response.AuthResponse{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		ExpiresIn:   result.ExpiresIn,
		User:        response.NewUserResponse(result.User),
	}, "login successful")
}

func (h *AuthHandler) Logout(c echo.Context) error {
	sessionID, ok := c.Get(middleware.ContextSessionID).(uuid.UUID)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if err := h.auth.Logout(c.Request().Context(), sessionID); err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return c.JSON(http.StatusOK, response.Envelope{Data: nil, Message: "logout successful"})
}
