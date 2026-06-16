package response

import (
	"time"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type TicketEventListItem struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	VenueName string    `json:"venue_name"`
	City      string    `json:"city"`
	EventAt   time.Time `json:"event_at"`
}

type TicketListItem struct {
	ID         int64               `json:"id"`
	TicketCode string              `json:"ticket_code"`
	Status     string              `json:"status"`
	Event      TicketEventListItem `json:"event"`
}

func NewTicketListItem(t entity.Ticket) TicketListItem {
	return TicketListItem{
		ID:         t.ID,
		TicketCode: t.TicketCode,
		Status:     string(t.Status),
		Event: TicketEventListItem{
			ID:        t.EventID,
			Title:     t.EventTitle,
			VenueName: t.VenueName,
			City:      t.VenueCity,
			EventAt:   t.EventAt.UTC(),
		},
	}
}

type TicketHolder struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type TicketEventDetail struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	VenueName    string    `json:"venue_name"`
	VenueAddress string    `json:"venue_address"`
	City         string    `json:"city"`
	EventAt      time.Time `json:"event_at"`
}

type TicketTypeMini struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type TicketDetailResponse struct {
	ID          int64             `json:"id"`
	TicketCode  string            `json:"ticket_code"`
	QRCodeValue string            `json:"qr_code_value"`
	Status      string            `json:"status"`
	Holder      TicketHolder      `json:"holder"`
	Event       TicketEventDetail `json:"event"`
	TicketType  TicketTypeMini    `json:"ticket_type"`
}

func NewTicketDetailResponse(t *entity.Ticket) TicketDetailResponse {
	return TicketDetailResponse{
		ID:          t.ID,
		TicketCode:  t.TicketCode,
		QRCodeValue: t.QRCodeValue,
		Status:      string(t.Status),
		Holder: TicketHolder{
			Name:  t.HolderName,
			Email: t.HolderEmail,
		},
		Event: TicketEventDetail{
			ID:           t.EventID,
			Title:        t.EventTitle,
			VenueName:    t.VenueName,
			VenueAddress: t.VenueAddress,
			City:         t.VenueCity,
			EventAt:      t.EventAt.UTC(),
		},
		TicketType: TicketTypeMini{
			ID:    t.TicketTypeID,
			Name:  t.TicketTypeName,
			Price: t.TicketTypePrice,
		},
	}
}
