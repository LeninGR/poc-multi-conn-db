package port

import (
	"context"

	"poc-multi-conn-db/src/api/domain/entity"
)

// CustomerRepository defines the port for customer data access
// This is an OUTBOUND port - implemented by infrastructure adapters
type CustomerRepository interface {
	// FindByID retrieves a customer by their customer_id
	FindByID(ctx context.Context, customerID string) (*entity.Customer, error)

	// FindAll retrieves all customers with pagination
	FindAll(ctx context.Context, limit, offset int) ([]*entity.Customer, error)
}
