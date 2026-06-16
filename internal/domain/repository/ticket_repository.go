package repository

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type TicketRepository interface {
	ListUserTickets(ctx context.Context, userID int64) ([]entity.Ticket, error)
	FindUserTicketByID(ctx context.Context, userID, ticketID int64) (*entity.Ticket, error)
}
