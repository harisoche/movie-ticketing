package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/infrastructure/jwt"
)

const (
	ContextUserID    = "user_id"
	ContextSessionID = "session_id"
)

func RequireAuth(jwtSvc jwt.Service, sessions repository.AuthSessionRepository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				return unauthorized(c, "missing or invalid authorization header")
			}
			tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			if tokenStr == "" {
				return unauthorized(c, "missing or invalid authorization header")
			}

			claims, err := jwtSvc.Parse(tokenStr)
			if err != nil {
				return unauthorized(c, "invalid or expired token")
			}

			session, err := sessions.FindActiveByID(c.Request().Context(), claims.SessionID)
			if err != nil {
				return unauthorized(c, "session not found or revoked")
			}
			if session.UserID != claims.UserID {
				return unauthorized(c, "session does not match user")
			}

			c.Set(ContextUserID, claims.UserID)
			c.Set(ContextSessionID, claims.SessionID)
			return next(c)
		}
	}
}

func unauthorized(c echo.Context, msg string) error {
	_ = domain.ErrUnauthorized
	return c.JSON(http.StatusUnauthorized, map[string]string{"message": msg})
}
