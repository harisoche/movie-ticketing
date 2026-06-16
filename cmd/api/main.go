package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/harisoche/ticketing-api/config"
	"github.com/harisoche/ticketing-api/database"
	httpdelivery "github.com/harisoche/ticketing-api/internal/delivery/http"
	"github.com/harisoche/ticketing-api/internal/delivery/http/handler"
	"github.com/harisoche/ticketing-api/internal/infrastructure/jwt"
	"github.com/harisoche/ticketing-api/internal/infrastructure/password"
	pgrepo "github.com/harisoche/ticketing-api/internal/repository/postgres"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewPostgres(cfg.DatabaseURL, cfg.AppEnv != "production")
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	userRepo := pgrepo.NewUserRepository(db)
	sessionRepo := pgrepo.NewAuthSessionRepository(db)
	eventRepo := pgrepo.NewEventRepository(db)
	orderRepo := pgrepo.NewOrderRepository(db)
	paymentRepo := pgrepo.NewPaymentRepository(db)
	ticketRepo := pgrepo.NewTicketRepository(db)

	hasher := password.NewBcryptHasher()
	jwtSvc := jwt.NewService(cfg.JWTSecret, cfg.JWTIssuer)

	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, hasher, jwtSvc, cfg.JWTAccessTokenTTL)
	profileUC := usecase.NewProfileUseCase(userRepo)
	eventUC := usecase.NewEventUseCase(eventRepo)
	orderUC := usecase.NewOrderUseCase(orderRepo, cfg.OrderExpirationMinutes)
	paymentUC := usecase.NewPaymentUseCase(paymentRepo)
	ticketUC := usecase.NewTicketUseCase(ticketRepo)

	e := httpdelivery.NewEcho(httpdelivery.Dependencies{
		AuthHandler:    handler.NewAuthHandler(authUC),
		ProfileHandler: handler.NewProfileHandler(profileUC),
		EventHandler:   handler.NewEventHandler(eventUC),
		OrderHandler:   handler.NewOrderHandler(orderUC),
		PaymentHandler: handler.NewPaymentHandler(paymentUC),
		TicketHandler:  handler.NewTicketHandler(ticketUC),
		JWT:            jwtSvc,
		Sessions:       sessionRepo,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           e,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("%s listening on :%s (env=%s)", cfg.AppName, cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown signal received")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}
