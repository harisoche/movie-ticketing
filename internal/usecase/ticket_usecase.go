package usecase

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type TicketUseCase interface {
	List(ctx context.Context, userID int64) ([]entity.Ticket, error)
	Get(ctx context.Context, userID, ticketID int64) (*entity.Ticket, error)
}

type ticketUseCase struct {
	tickets repository.TicketRepository
}

func NewTicketUseCase(tickets repository.TicketRepository) TicketUseCase {
	return &ticketUseCase{tickets: tickets}
}

func (u *ticketUseCase) List(ctx context.Context, userID int64) ([]entity.Ticket, error) {
	return u.tickets.ListUserTickets(ctx, userID)
}

func (u *ticketUseCase) Get(ctx context.Context, userID, ticketID int64) (*entity.Ticket, error) {
	return u.tickets.FindUserTicketByID(ctx, userID, ticketID)
}
