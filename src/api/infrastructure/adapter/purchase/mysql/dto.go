package mysql

import (
	"database/sql"

	"github.com/shopspring/decimal"

	"poc-multi-conn-db/src/api/domain/entity"
)

// PurchaseDTO represents the database row for purchases table
type PurchaseDTO struct {
	ID         string       `db:"purchase_id"`
	CustomerID string       `db:"customer_id"`
	Amount     float64      `db:"amount"` // DB returns float, convert to decimal
	Currency   string       `db:"currency"`
	Status     string       `db:"status"`
	CreatedAt  sql.NullTime `db:"created_at"`
	UpdatedAt  sql.NullTime `db:"updated_at"`
}

// ToPurchase maps PurchaseDTO to entity.Purchase
func (dto *PurchaseDTO) ToPurchase() *entity.Purchase {
	purchase := &entity.Purchase{
		ID:         dto.ID,
		CustomerID: dto.CustomerID,
		Amount:     decimal.NewFromFloat(dto.Amount),
		Currency:   dto.Currency,
		Status:     entity.PurchaseStatus(dto.Status),
	}

	if dto.CreatedAt.Valid {
		purchase.CreatedAt = dto.CreatedAt.Time
	}

	if dto.UpdatedAt.Valid {
		purchase.UpdatedAt = dto.UpdatedAt.Time
	}

	return purchase
}
