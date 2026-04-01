package port

import (
	"context"

	"poc-multi-conn-db/src/api/domain/entity"
)

// PurchaseRepository defines the port for purchase data access
// This is an OUTBOUND port - implemented by infrastructure adapters
type PurchaseRepository interface {
	// FindByCustomerID retrieves all purchases for a given customer_id
	FindByCustomerID(ctx context.Context, customerID string) ([]*entity.Purchase, error)
}
