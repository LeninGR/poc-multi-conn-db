package config

import (
	"context"
	"database/sql"

	"poc-multi-conn-db/src/api/application/usecase"
	"poc-multi-conn-db/src/api/domain/port"
	customeradapter "poc-multi-conn-db/src/api/infrastructure/adapter/customer/mysql"
	purchaseadapter "poc-multi-conn-db/src/api/infrastructure/adapter/purchase/mysql"
	"poc-multi-conn-db/src/api/infrastructure/database"
	"poc-multi-conn-db/src/api/infrastructure/handler"
)

// Container holds all dependencies for the application using interfaces
type Container struct {
	// Handlers (Infrastructure interfaces)
	GetCustomerWithPurchasesHandler handler.Handler

	// Database connections (for graceful shutdown)
	CustomerDB *sql.DB
	PurchaseDB *sql.DB
}

// WireDependencies creates and wires all application dependencies
// Uses interfaces for loose coupling between layers
func WireDependencies(ctx context.Context, cfg *Config) (*Container, error) {
	container := &Container{}

	// Initialize connection factory
	connFactory := database.NewConnectionFactory()

	// Connect to Customer Database (MySQL 8.0)
	customerDB, err := connFactory.CreateConnection(ctx, cfg.Database["customer"])
	if err != nil {
		return nil, err
	}
	container.CustomerDB = customerDB

	// Connect to Purchase Database (MySQL 5.7)
	purchaseDB, err := connFactory.CreateConnection(ctx, cfg.Database["purchase"])
	if err != nil {
		customerDB.Close()
		return nil, err
	}
	container.PurchaseDB = purchaseDB

	// Create adapters (implement port interfaces)
	customerRepo := customeradapter.NewCustomerAdapter(customerDB)
	purchaseRepo := purchaseadapter.NewPurchaseAdapter(purchaseDB)

	// Create use cases and handlers
	container.GetCustomerWithPurchasesHandler = getHandlerGetCustomerWithPurchases(
		getUseCaseGetCustomerWithPurchases(customerRepo, purchaseRepo),
	)

	return container, nil
}

// getUseCaseGetCustomerWithPurchases creates a GetCustomerWithPurchases use case
func getUseCaseGetCustomerWithPurchases(
	customerRepo port.CustomerRepository,
	purchaseRepo port.PurchaseRepository,
) usecase.UseCase {
	return usecase.NewGetCustomerWithPurchases(customerRepo, purchaseRepo)
}

// getHandlerGetCustomerWithPurchases creates a GetCustomerWithPurchasesHandler
func getHandlerGetCustomerWithPurchases(useCase usecase.UseCase) handler.Handler {
	return handler.NewGetCustomerWithPurchasesHandler(useCase)
}

// Close gracefully closes all database connections
func (c *Container) Close() error {
	var errs []error

	if c.CustomerDB != nil {
		if err := c.CustomerDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if c.PurchaseDB != nil {
		if err := c.PurchaseDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}

	return nil
}
