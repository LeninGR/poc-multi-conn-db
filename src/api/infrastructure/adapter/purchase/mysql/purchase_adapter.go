package mysql

import (
	"context"
	"database/sql"

	"poc-multi-conn-db/src/api/domain/entity"
	apperrors "poc-multi-conn-db/src/api/domain/err"
	"poc-multi-conn-db/src/api/domain/port"
)

// PurchaseAdapter implements the PurchaseRepository port using MySQL
type PurchaseAdapter struct {
	db *sql.DB
}

// Ensure PurchaseAdapter implements the interface at compile time
var _ port.PurchaseRepository = (*PurchaseAdapter)(nil)

// NewPurchaseAdapter creates a new PurchaseAdapter with the given database connection
func NewPurchaseAdapter(db *sql.DB) *PurchaseAdapter {
	return &PurchaseAdapter{db: db}
}

// FindByCustomerID retrieves all purchases for a given customer_id
func (a *PurchaseAdapter) FindByCustomerID(ctx context.Context, customerID string) ([]*entity.Purchase, error) {
	if customerID == "" {
		return nil, apperrors.ErrInvalidCustomerID
	}

	query := `SELECT purchase_id, customer_id, amount, currency, status, created_at, updated_at 
			  FROM purchases 
			  WHERE customer_id = ?
			  ORDER BY created_at DESC`

	rows, err := a.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, apperrors.ErrPurchaseDatabaseUnavailable
	}
	defer rows.Close()

	var purchases []*entity.Purchase
	for rows.Next() {
		var d PurchaseDTO
		if err := rows.Scan(
			&d.ID,
			&d.CustomerID,
			&d.Amount,
			&d.Currency,
			&d.Status,
			&d.CreatedAt,
			&d.UpdatedAt,
		); err != nil {
			return nil, apperrors.ErrPurchaseDatabaseUnavailable
		}
		purchases = append(purchases, d.ToPurchase())
	}

	if err := rows.Err(); err != nil {
		return nil, apperrors.ErrPurchaseDatabaseUnavailable
	}

	return purchases, nil
}
