package http

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/harisoche/ticketing-api/internal/delivery/http/handler"
	"github.com/harisoche/ticketing-api/internal/delivery/http/middleware"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/infrastructure/jwt"
)

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Educational Ticketing API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <link rel="icon" href="data:," />
  <style>body { margin: 0; }</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
  <script>
    window.addEventListener('load', function () {
      window.ui = SwaggerUIBundle({
        url: '/docs/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        plugins: [SwaggerUIBundle.plugins.DownloadUrl],
        layout: 'BaseLayout',
        persistAuthorization: true
      });
    });
  </script>
</body>
</html>
`

type Dependencies struct {
	AuthHandler    *handler.AuthHandler
	ProfileHandler *handler.ProfileHandler
	EventHandler   *handler.EventHandler
	OrderHandler   *handler.OrderHandler
	PaymentHandler *handler.PaymentHandler
	TicketHandler  *handler.TicketHandler
	JWT            jwt.Service
	Sessions       repository.AuthSessionRepository
}

func NewEcho(deps Dependencies) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = false
	e.Validator = NewEchoValidator()
	e.HTTPErrorHandler = middleware.ErrorHandler

	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(echomw.Logger())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
	}))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, response.Envelope{
			Data:    map[string]string{"status": "ok"},
			Message: "success",
		})
	})

	e.GET("/docs", func(c echo.Context) error {
		return c.HTML(http.StatusOK, swaggerHTML)
	})
	e.GET("/docs/openapi.yaml", func(c echo.Context) error {
		body, err := os.ReadFile("docs/openapi.yaml")
		if err != nil {
			return response.Error(c, http.StatusNotFound, "openapi spec not found")
		}
		return c.Blob(http.StatusOK, "application/yaml", body)
	})

	v1 := e.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.POST("/register", deps.AuthHandler.Register)
	auth.POST("/login", deps.AuthHandler.Login)

	requireAuth := middleware.RequireAuth(deps.JWT, deps.Sessions)
	auth.POST("/logout", deps.AuthHandler.Logout, requireAuth)

	v1.GET("/me", deps.ProfileHandler.Me, requireAuth)
	v1.PATCH("/me", deps.ProfileHandler.Update, requireAuth)

	v1.GET("/categories", deps.EventHandler.ListCategories)
	v1.GET("/events", deps.EventHandler.ListEvents)
	v1.GET("/events/:id", deps.EventHandler.GetEvent)

	orders := v1.Group("/orders", requireAuth)
	orders.POST("", deps.OrderHandler.Create)
	orders.GET("", deps.OrderHandler.List)
	orders.GET("/:id", deps.OrderHandler.Get)
	orders.POST("/:id/cancel", deps.OrderHandler.Cancel)
	orders.POST("/:id/pay", deps.PaymentHandler.Pay)

	tickets := v1.Group("/tickets", requireAuth)
	tickets.GET("", deps.TicketHandler.List)
	tickets.GET("/:id", deps.TicketHandler.Get)

	return e
}
