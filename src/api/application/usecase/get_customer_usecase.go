package usecase

import (
	"context"

	"poc-multi-conn-db/src/api/domain/entity"
	apperrors "poc-multi-conn-db/src/api/domain/err"
	"poc-multi-conn-db/src/api/domain/port"
)

// GetCustomerWithPurchases retrieves a customer and their purchase history
// by orchestrating calls to two different databases (Customer DB and Purchase DB)
type GetCustomerWithPurchases struct {
	customerRepo port.CustomerRepository
	purchaseRepo port.PurchaseRepository
}

// NewGetCustomerWithPurchases creates a new GetCustomerWithPurchases use case
func NewGetCustomerWithPurchases(
	customerRepo port.CustomerRepository,
	purchaseRepo port.PurchaseRepository,
) *GetCustomerWithPurchases {
	return &GetCustomerWithPurchases{
		customerRepo: customerRepo,
		purchaseRepo: purchaseRepo,
	}
}

// Execute retrieves customer data from DB1 and purchases from DB2
func (uc *GetCustomerWithPurchases) Execute(ctx context.Context, customerID string) (*entity.CustomerResult, error) {
	// Step 1: Get customer from Customer Database
	customer, err := uc.customerRepo.FindByID(ctx, customerID)
	if err != nil {
		return nil, apperrors.ErrCustomerNotFound
	}

	// Step 2: Get purchases from Purchase Database
	purchases, err := uc.purchaseRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		// Graceful degradation: return customer data with empty purchases
		return &entity.CustomerResult{
			Customer:  customer,
			Purchases: []*entity.Purchase{},
			Warning:   "Purchase data unavailable",
		}, nil
	}

	return &entity.CustomerResult{
		Customer:  customer,
		Purchases: purchases,
	}, nil
}
