# Project Context for Agents

## Overview

Go application with hexagonal architecture connecting to two different MySQL versions simultaneously:
- **MySQL 8.0** → `customer_db` (puerto 3306)
- **MySQL 5.7** → `purchase_db` (puerto 3307)

## Architecture

```
Handlers (Inbound) → Application (Use Cases) → Domain (Ports/Entities) → Infrastructure (Adapters)
```

### Key Principles
- **Dependency Rule**: Dependencies always point inward. Outer layers depend on inner layers, never the reverse.
- **Interfaces everywhere**: Every layer communicates through interfaces
- **No framework dependencies in domain**: Domain layer has zero external imports

## Project Structure

```
src/api/
├── main.go                           # Entry point
├── domain/                           # 🟢 DOMAIN (innermost)
│   ├── entity/
│   │   ├── customer.go              # Customer, CustomerResult entities
│   │   └── purchase.go              # Purchase entity, PurchaseStatus
│   ├── err/
│   │   └── errors.go                # Domain errors (ErrCustomerNotFound, etc.)
│   └── port/
│       ├── customer_repository.go   # Outbound port interface
│       └── purchase_repository.go  # Outbound port interface
│
├── application/                     # 🟡 APPLICATION
│   ├── usecase/
│   │   ├── usecase.go               # UseCase interface
│   │   └── get_customer_usecase.go  # GetCustomerWithPurchases implementation
│
└── infrastructure/                   # 🔴 INFRASTRUCTURE (outermost)
    ├── adapter/
    │   ├── customer/mysql/          # CustomerAdapter (implements CustomerRepository)
    │   └── purchase/mysql/         # PurchaseAdapter (implements PurchaseRepository)
    ├── config/
    │   ├── config.go                # YAML config loader
    │   ├── routes.go                # Route definitions
    │   └── wire.go                  # Dependency injection
    ├── database/
    │   ├── driver.go                # DatabaseDriver interface, MySQL 8.0/5.7 drivers
    │   └── connection.go            # Connection factory
    └── handler/
        ├── handler.go               # Handler interface
        ├── get_customer_with_purchases_handler.go
        └── contract/response.go     # Response DTOs
```

## Key Interfaces

### Domain Ports (Outbound)
```go
type CustomerRepository interface {
    FindByID(ctx context.Context, customerID string) (*entity.Customer, error)
    FindAll(ctx context.Context, limit, offset int) ([]*entity.Customer, error)
}

type PurchaseRepository interface {
    FindByCustomerID(ctx context.Context, customerID string) ([]*entity.Purchase, error)
}
```

### Application UseCase Interface
```go
type UseCase interface {
    Execute(ctx context.Context, customerID string) (*entity.CustomerResult, error)
}
```

### Handler Interface
```go
type Handler interface {
    Handle(c echo.Context) error
}
```

## Domain Entities

```go
type Customer struct {
    ID, Name, Email, Phone string
    CreatedAt, UpdatedAt time.Time
}

type CustomerResult struct {
    Customer  *Customer
    Purchases []*Purchase
    Warning   string  // Graceful degradation message
}

type Purchase struct {
    ID, CustomerID, Currency string
    Amount decimal.Decimal
    Status PurchaseStatus
    CreatedAt, UpdatedAt time.Time
}

type PurchaseStatus string

const (
    StatusPending   PurchaseStatus = "pending"
    StatusCompleted PurchaseStatus = "completed"
    StatusCancelled PurchaseStatus = "cancelled"
    StatusRefunded  PurchaseStatus = "refunded"
)
```

## Database Configuration

Two separate database connections in `config.yaml`:
- `database.customer` → MySQL 8.0, port 3306
- `database.purchase` → MySQL 5.7, port 3307

## API Endpoint

**GET** `/api/v1/customers/:id`

Responses:
- **200**: `{ "customer": {...}, "purchases": [...] }`
- **400**: `{ "error": "invalid_request", "message": "..." }`
- **404**: `{ "error": "customer_not_found", "message": "..." }`
- **503**: `{ "error": "service_unavailable", "message": "..." }`

## Running

```bash
# Start databases only
docker compose up mysql80 mysql57 -d

# Run app locally
cd src/api && go run main.go

# Full stack
docker compose up --build
```

## Current Implementation

- Single use case: `GetCustomerWithPurchases`
- Single handler: `GetCustomerWithPurchasesHandler`
- Two adapters: `CustomerAdapter` (MySQL 8.0) and `PurchaseAdapter` (MySQL 5.7)