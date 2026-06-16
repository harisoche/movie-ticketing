package postgres

import (
	"time"

	"github.com/google/uuid"
)

type userModel struct {
	ID           int64     `gorm:"primaryKey;column:id"`
	Name         string    `gorm:"column:name"`
	Email        string    `gorm:"column:email"`
	PasswordHash string    `gorm:"column:password_hash"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (userModel) TableName() string { return "users" }

type authSessionModel struct {
	ID        uuid.UUID  `gorm:"primaryKey;column:id;type:uuid"`
	UserID    int64      `gorm:"column:user_id"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (authSessionModel) TableName() string { return "auth_sessions" }

type categoryModel struct {
	ID        int64     `gorm:"primaryKey;column:id"`
	Name      string    `gorm:"column:name"`
	Slug      string    `gorm:"column:slug"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (categoryModel) TableName() string { return "categories" }

type venueModel struct {
	ID        int64     `gorm:"primaryKey;column:id"`
	Name      string    `gorm:"column:name"`
	Address   string    `gorm:"column:address"`
	City      string    `gorm:"column:city"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (venueModel) TableName() string { return "venues" }

type eventModel struct {
	ID           int64     `gorm:"primaryKey;column:id"`
	CategoryID   int64     `gorm:"column:category_id"`
	VenueID      int64     `gorm:"column:venue_id"`
	Title        string    `gorm:"column:title"`
	Slug         string    `gorm:"column:slug"`
	Description  string    `gorm:"column:description"`
	PosterURL    *string   `gorm:"column:poster_url"`
	EventAt      time.Time `gorm:"column:event_at"`
	SalesStartAt time.Time `gorm:"column:sales_start_at"`
	SalesEndAt   time.Time `gorm:"column:sales_end_at"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (eventModel) TableName() string { return "events" }

type ticketTypeModel struct {
	ID           int64     `gorm:"primaryKey;column:id"`
	EventID      int64     `gorm:"column:event_id"`
	Name         string    `gorm:"column:name"`
	Price        float64   `gorm:"column:price"`
	Quota        int       `gorm:"column:quota"`
	SoldQuantity int       `gorm:"column:sold_quantity"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (ticketTypeModel) TableName() string { return "ticket_types" }

type orderModel struct {
	ID          int64      `gorm:"primaryKey;column:id"`
	UserID      int64      `gorm:"column:user_id"`
	OrderCode   string     `gorm:"column:order_code"`
	Status      string     `gorm:"column:status"`
	TotalAmount float64    `gorm:"column:total_amount"`
	ExpiredAt   time.Time  `gorm:"column:expired_at"`
	PaidAt      *time.Time `gorm:"column:paid_at"`
	CancelledAt *time.Time `gorm:"column:cancelled_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (orderModel) TableName() string { return "orders" }

type orderItemModel struct {
	ID             int64     `gorm:"primaryKey;column:id"`
	OrderID        int64     `gorm:"column:order_id"`
	TicketTypeID   int64     `gorm:"column:ticket_type_id"`
	Quantity       int       `gorm:"column:quantity"`
	PricePerTicket float64   `gorm:"column:price_per_ticket"`
	Subtotal       float64   `gorm:"column:subtotal"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (orderItemModel) TableName() string { return "order_items" }

type paymentModel struct {
	ID            int64     `gorm:"primaryKey;column:id"`
	OrderID       int64     `gorm:"column:order_id"`
	PaymentCode   string    `gorm:"column:payment_code"`
	PaymentMethod string    `gorm:"column:payment_method"`
	Status        string    `gorm:"column:status"`
	Amount        float64   `gorm:"column:amount"`
	PaidAt        time.Time `gorm:"column:paid_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (paymentModel) TableName() string { return "payments" }

type ticketModel struct {
	ID          int64      `gorm:"primaryKey;column:id"`
	OrderItemID int64      `gorm:"column:order_item_id"`
	UserID      int64      `gorm:"column:user_id"`
	TicketCode  string     `gorm:"column:ticket_code"`
	QRCodeValue string     `gorm:"column:qr_code_value"`
	Status      string     `gorm:"column:status"`
	CheckedInAt *time.Time `gorm:"column:checked_in_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (ticketModel) TableName() string { return "tickets" }
