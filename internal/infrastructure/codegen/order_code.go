// Package codegen builds human-readable codes for orders, payments, tickets.
package codegen

import (
	"fmt"
	"time"
)

func OrderCode(now time.Time, orderID int64) string {
	return fmt.Sprintf("ORD-%s-%06d", now.UTC().Format("20060102"), orderID)
}

func PaymentCode(now time.Time, paymentID int64) string {
	return fmt.Sprintf("PAY-%s-%06d", now.UTC().Format("20060102"), paymentID)
}

func TicketCode(now time.Time, ticketID int64) string {
	return fmt.Sprintf("TIX-%s-%06d", now.UTC().Format("20060102"), ticketID)
}
