package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/infrastructure/codegen"
)

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) repository.PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) PayOrder(ctx context.Context, in repository.PayOrderInput) (*repository.PayOrderResult, error) {
	var result *repository.PayOrderResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var om orderModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", in.OrderID, in.UserID).
			First(&om).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}

		if om.Status != string(entity.OrderStatusPending) {
			return fmt.Errorf("%w: order is not pending", domain.ErrInvalidInput)
		}

		now := time.Now().UTC()
		if !om.ExpiredAt.IsZero() && now.After(om.ExpiredAt) {
			return fmt.Errorf("%w: order has expired", domain.ErrInvalidInput)
		}

		var items []orderItemModel
		if err := tx.Where("order_id = ?", om.ID).Order("id ASC").Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return fmt.Errorf("%w: order has no items", domain.ErrInvalidInput)
		}

		pm := paymentModel{
			OrderID:       om.ID,
			PaymentCode:   "pending-" + fmt.Sprintf("%d-%d", om.ID, now.UnixNano()),
			PaymentMethod: string(in.PaymentMethod),
			Status:        string(entity.PaymentStatusSuccess),
			Amount:        om.TotalAmount,
			PaidAt:        now,
		}
		if err := tx.Create(&pm).Error; err != nil {
			return err
		}
		finalPaymentCode := codegen.PaymentCode(now, pm.ID)
		if err := tx.Model(&paymentModel{}).
			Where("id = ?", pm.ID).
			Updates(map[string]any{
				"payment_code": finalPaymentCode,
				"updated_at":   gorm.Expr("CURRENT_TIMESTAMP"),
			}).Error; err != nil {
			return err
		}
		pm.PaymentCode = finalPaymentCode

		if err := tx.Model(&orderModel{}).
			Where("id = ?", om.ID).
			Updates(map[string]any{
				"status":     string(entity.OrderStatusPaid),
				"paid_at":    now,
				"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
			}).Error; err != nil {
			return err
		}
		om.Status = string(entity.OrderStatusPaid)
		om.PaidAt = &now

		generated := 0
		for _, it := range items {
			for i := 0; i < it.Quantity; i++ {
				suffix, err := randomSuffix()
				if err != nil {
					return err
				}
				tm := ticketModel{
					OrderItemID: it.ID,
					UserID:      in.UserID,
					TicketCode:  "pending-tix-" + suffix,
					QRCodeValue: "pending-qr-" + suffix,
					Status:      string(entity.TicketStatusActive),
				}
				if err := tx.Create(&tm).Error; err != nil {
					return err
				}
				finalTicketCode := codegen.TicketCode(now, tm.ID)
				qrSuffix, err := randomSuffix()
				if err != nil {
					return err
				}
				finalQR := finalTicketCode + "-" + qrSuffix
				if err := tx.Model(&ticketModel{}).
					Where("id = ?", tm.ID).
					Updates(map[string]any{
						"ticket_code":   finalTicketCode,
						"qr_code_value": finalQR,
						"updated_at":    gorm.Expr("CURRENT_TIMESTAMP"),
					}).Error; err != nil {
					return err
				}
				generated++
			}
		}

		result = &repository.PayOrderResult{
			Order: &entity.Order{
				ID:          om.ID,
				UserID:      om.UserID,
				OrderCode:   om.OrderCode,
				Status:      entity.OrderStatus(om.Status),
				TotalAmount: om.TotalAmount,
				ExpiredAt:   om.ExpiredAt,
				PaidAt:      om.PaidAt,
				CancelledAt: om.CancelledAt,
				CreatedAt:   om.CreatedAt,
				UpdatedAt:   om.UpdatedAt,
			},
			Payment: &entity.Payment{
				ID:            pm.ID,
				OrderID:       pm.OrderID,
				PaymentCode:   pm.PaymentCode,
				PaymentMethod: entity.PaymentMethod(pm.PaymentMethod),
				Status:        entity.PaymentStatus(pm.Status),
				Amount:        pm.Amount,
				PaidAt:        pm.PaidAt,
				CreatedAt:     pm.CreatedAt,
				UpdatedAt:     pm.UpdatedAt,
			},
			GeneratedTicketCount: generated,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func randomSuffix() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
