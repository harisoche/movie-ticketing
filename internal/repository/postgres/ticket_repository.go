package postgres

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) repository.TicketRepository {
	return &ticketRepository{db: db}
}

type ticketJoinRow struct {
	ID              int64      `gorm:"column:id"`
	OrderItemID     int64      `gorm:"column:order_item_id"`
	UserID          int64      `gorm:"column:user_id"`
	TicketCode      string     `gorm:"column:ticket_code"`
	QRCodeValue     string     `gorm:"column:qr_code_value"`
	Status          string     `gorm:"column:status"`
	CheckedInAt     *time.Time `gorm:"column:checked_in_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
	HolderName      string     `gorm:"column:holder_name"`
	HolderEmail     string     `gorm:"column:holder_email"`
	EventID         int64      `gorm:"column:event_id"`
	EventTitle      string     `gorm:"column:event_title"`
	EventAt         time.Time  `gorm:"column:event_at"`
	VenueName       string     `gorm:"column:venue_name"`
	VenueAddress    string     `gorm:"column:venue_address"`
	VenueCity       string     `gorm:"column:venue_city"`
	TicketTypeID    int64      `gorm:"column:ticket_type_id"`
	TicketTypeName  string     `gorm:"column:ticket_type_name"`
	TicketTypePrice float64    `gorm:"column:ticket_type_price"`
}

const ticketJoinSelect = `t.id, t.order_item_id, t.user_id, t.ticket_code, t.qr_code_value,
	t.status, t.checked_in_at, t.created_at, t.updated_at,
	u.name AS holder_name, u.email AS holder_email,
	e.id AS event_id, e.title AS event_title, e.event_at,
	v.name AS venue_name, v.address AS venue_address, v.city AS venue_city,
	tt.id AS ticket_type_id, tt.name AS ticket_type_name, tt.price AS ticket_type_price`

func (r *ticketRepository) baseJoin(tx *gorm.DB) *gorm.DB {
	return tx.Table("tickets AS t").
		Joins("JOIN users u ON u.id = t.user_id").
		Joins("JOIN order_items oi ON oi.id = t.order_item_id").
		Joins("JOIN ticket_types tt ON tt.id = oi.ticket_type_id").
		Joins("JOIN events e ON e.id = tt.event_id").
		Joins("JOIN venues v ON v.id = e.venue_id")
}

func (r *ticketRepository) ListUserTickets(ctx context.Context, userID int64) ([]entity.Ticket, error) {
	var rows []ticketJoinRow
	if err := r.baseJoin(r.db.WithContext(ctx)).
		Select(ticketJoinSelect).
		Where("t.user_id = ?", userID).
		Order("t.created_at DESC, t.id DESC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Ticket, len(rows))
	for i, row := range rows {
		out[i] = rowToTicket(row)
	}
	return out, nil
}

func (r *ticketRepository) FindUserTicketByID(ctx context.Context, userID, ticketID int64) (*entity.Ticket, error) {
	var row ticketJoinRow
	err := r.baseJoin(r.db.WithContext(ctx)).
		Select(ticketJoinSelect).
		Where("t.id = ? AND t.user_id = ?", ticketID, userID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, errors.Join(domain.ErrNotFound)
	}
	t := rowToTicket(row)
	return &t, nil
}

func rowToTicket(row ticketJoinRow) entity.Ticket {
	return entity.Ticket{
		ID:              row.ID,
		OrderItemID:     row.OrderItemID,
		UserID:          row.UserID,
		TicketCode:      row.TicketCode,
		QRCodeValue:     row.QRCodeValue,
		Status:          entity.TicketStatus(row.Status),
		CheckedInAt:     row.CheckedInAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		HolderName:      row.HolderName,
		HolderEmail:     row.HolderEmail,
		EventID:         row.EventID,
		EventTitle:      row.EventTitle,
		EventAt:         row.EventAt,
		VenueName:       row.VenueName,
		VenueAddress:    row.VenueAddress,
		VenueCity:       row.VenueCity,
		TicketTypeID:    row.TicketTypeID,
		TicketTypeName:  row.TicketTypeName,
		TicketTypePrice: row.TicketTypePrice,
	}
}
