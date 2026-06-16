package request

type PayOrderRequest struct {
	PaymentMethod string `json:"payment_method" validate:"required,oneof=bank_transfer e_wallet virtual_account"`
}
