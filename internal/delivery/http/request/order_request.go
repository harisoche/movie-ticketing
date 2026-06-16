package request

type CreateOrderRequest struct {
	TicketTypeID int64 `json:"ticket_type_id" validate:"required,gt=0"`
	Quantity     int   `json:"quantity" validate:"required,gte=1,lte=10"`
}

type ListOrdersQuery struct {
	Page    int `query:"page"`
	PerPage int `query:"per_page"`
}
