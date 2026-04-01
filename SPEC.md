# POC: Multi-Connection Database with Hexagonal Architecture

## Overview

Application that demonstrates hexagonal architecture connecting to two different MySQL versions simultaneously. The system retrieves customer basic data from one database and purchase history from another, serving everything through a single REST endpoint.

**Key Challenge**: Support different MySQL driver implementations to handle breaking changes between versions (e.g., MySQL 5.7 vs 8.0 authentication, connection protocols, SQL feature sets).

---

## Architecture Principles

### Dependency Rule
Dependencies always point inward. Outer layers depend on inner layers, never the reverse.

```
┌─────────────────────────────────────────────────────────────┐
│                      HANDLERS (Inbound)                      │
│            Validates inputs, delegates to use cases          │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                       APPLICATION                            │
│                    Use Cases (Business Logic)                │
│              Orchestrates ports, returns results             │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                         DOMAIN                               │
│       Entities          Ports (Interfaces)      Errors       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    INFRASTRUCTURE (Outbound)                 │
│     Adapters implement ports     Drivers     Config/Wiring   │
└─────────────────────────────────────────────────────────────┘
```

### Key Design Decisions

1. **Interfaces define boundaries**: Every layer communicates through interfaces
2. **Handlers validate inputs**: HTTP validation happens at the handler level
3. **Use cases contain business logic**: Orchestration of ports happens here
4. **Adapters implement ports**: Infrastructure implements domain interfaces

---

## Project Structure

```
poc-multi-conn-db/
├── src/
│   └── api/
│       ├── main.go                         # Entry point
│       │
│       ├── domain/                        # 🟢 DOMAIN (innermost)
│       │   ├── entity/
│       │   │   ├── customer.go           # Customer entity
│       │   │   └── purchase.go           # Purchase entity
│       │   ├── err/
│       │   │   └── errors.go            # Domain errors
│       │   └── port/
│       │       ├── customer_repository.go # Outbound port
│       │       └── purchase_repository.go # Outbound port
│       │
│       ├── application/                   # 🟡 APPLICATION
│       │   ├── usecase.go               # UseCase interface
│       │   └── get_customer_usecase.go  # Concrete implementation
│       │
│       └── infrastructure/               # 🔴 INFRASTRUCTURE (outermost)
│           ├── adapter/                   # Organized by functionality
│           │   ├── customer/
│           │   │   └── mysql/
│           │   │       ├── dto.go              # CustomerDTO with mapping
│           │   │       └── customer_adapter.go # Implements CustomerRepository
│           │   └── purchase/
│           │       └── mysql/
│           │           ├── dto.go              # PurchaseDTO with mapping
│           │           └── purchase_adapter.go # Implements PurchaseRepository
│           │
│           ├── config/
│           │   ├── config.go            # YAML config loader
│           │   ├── routes.go           # Route definitions
│           │   └── wire.go             # Dependency injection
│           │
│           └── database/
│               ├── driver.go            # Driver interface, MySQL 8.0/5.7 drivers
│               └── connection.go        # Connection factory
│           │
│           └── handler/
│               ├── handler.go           # Handler interface
│               ├── contract/
│               │   └── response.go      # Response DTOs
│               └── get_customer_with_purchases_handler.go
│
├── migrations/
│   ├── 01_db1_customer.sql             # Customer DB schema
│   └── 02_db2_purchase.sql            # Purchase DB schema
│
├── config.yaml                         # Application config
├── go.mod
└── go.sum
```

---

## Dependency Injection Flow

The `wire.go` file wires all dependencies using interfaces:

```
wire.go
    │
    ├── getUseCaseGetCustomerWithPurchases()
    │       │
    │       └── returns: usecase.UseCase (interface)
    │               └── implemented by: GetCustomerWithPurchases
    │
    └── getHandlerGetCustomerWithPurchases(usecase.UseCase)
            │
            └── returns: handler.Handler (interface)
                    └── implemented by: GetCustomerWithPurchasesHandler
```

### Wire Functions

```go
// Creates use case implementation
func getUseCaseGetCustomerWithPurchases(
    customerRepo port.CustomerRepository,
    purchaseRepo port.PurchaseRepository,
) usecase.UseCase {
    return usecase.NewGetCustomerWithPurchases(customerRepo, purchaseRepo)
}

// Creates handler implementation
func getHandlerGetCustomerWithPurchases(useCase usecase.UseCase) handler.Handler {
    return handler.NewGetCustomerWithPurchasesHandler(useCase)
}
```

---

## Interfaces

### Domain Ports (Outbound)

Defined in `domain/port/`:

```go
// CustomerRepository defines the port for customer data access
type CustomerRepository interface {
    FindByID(ctx context.Context, customerID string) (*entity.Customer, error)
    FindAll(ctx context.Context, limit, offset int) ([]*entity.Customer, error)
}

// PurchaseRepository defines the port for purchase data access
type PurchaseRepository interface {
    FindByCustomerID(ctx context.Context, customerID string) ([]*entity.Purchase, error)
}
```

### Application UseCase Interface

Defined in `application/usecase/usecase.go`:

```go
type UseCase interface {
	Execute(ctx context.Context, customerID string) (*entity.CustomerResult, error)
}
```

**Note**: There's no need for separate marker and use-case-specific interfaces. A single `UseCase` interface defines the contract that all use cases must implement. Each concrete use case (e.g., `GetCustomerWithPurchases`) implements this interface.

### Infrastructure Handler Interface

Defined in `infrastructure/handler/`:

```go
// Handler defines the interface for all HTTP handlers
type Handler interface {
    Handle(c echo.Context) error
}
```

---

## Handler Layer (Inbound)

**Responsibility**: Input validation, HTTP response formatting

### GetCustomerWithPurchasesHandler

```go
type GetCustomerWithPurchasesHandler struct {
    useCase usecase.GetCustomerWithPurchasesUseCase
}

func (h *GetCustomerWithPurchasesHandler) Handle(c echo.Context) error {
    customerID := c.Param("id")

    // Input validation
    if customerID == "" {
        return c.JSON(http.StatusBadRequest, ErrorResponse{
            Error:   "invalid_request",
            Message: "Customer ID is required",
        })
    }

    // Delegate to use case
    result, err := h.useCase.Execute(c.Request().Context(), customerID)
    if err != nil {
        // Map domain errors to HTTP responses
        return c.JSON(http.StatusNotFound, ErrorResponse{...})
    }

    // Format and return response
    return c.JSON(http.StatusOK, CustomerWithPurchasesResponse{...})
}
```

### Response DTOs

Defined in `infrastructure/handler/contract/response.go`:

```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
}

type CustomerWithPurchasesResponse struct {
    Customer  *CustomerDTO   `json:"customer"`
    Purchases []*PurchaseDTO `json:"purchases"`
}

type CustomerDTO struct {
    ID, Name, Email, Phone, CreatedAt, UpdatedAt string `json:"..."`
}

type PurchaseDTO struct {
    ID, CustomerID, Amount, Currency, Status, CreatedAt, UpdatedAt string `json:"..."`
}

// Conversion functions
func ToCustomerDTO(*entity.Customer) *CustomerDTO
func ToPurchaseDTOs([]*entity.Purchase) []*PurchaseDTO
```

---

## Application Layer (Use Cases)

**Responsibility**: Business logic orchestration, port coordination

### GetCustomerWithPurchases Use Case

```go
type GetCustomerWithPurchases struct {
    customerRepo port.CustomerRepository
    purchaseRepo port.PurchaseRepository
}

func (uc *GetCustomerWithPurchases) Execute(ctx context.Context, customerID string) (*entity.CustomerResult, error) {
    // Step 1: Get customer from Customer Database
    customer, err := uc.customerRepo.FindByID(ctx, customerID)
    if err != nil {
        return nil, apperrors.ErrCustomerNotFound
    }

    // Step 2: Get purchases from Purchase Database
    purchases, err := uc.purchaseRepo.FindByCustomerID(ctx, customerID)
    if err != nil {
        // Graceful degradation: return customer with empty purchases
        return &entity.CustomerResult{
            Customer:  customer,
            Purchases: []*entity.Purchase{},
            Warning:   "Purchase data unavailable",
        }, nil
    }

    return &entity.CustomerResult{Customer: customer, Purchases: purchases}, nil
}
```

Note: `entity.CustomerResult` is defined in `domain/entity/customer.go`.

---

## Domain Layer

**Responsibility**: Pure business logic, no external dependencies

### Entities

```go
// Customer represents basic customer information
type Customer struct {
    ID, Name, Email, Phone string
    CreatedAt, UpdatedAt time.Time
}

// CustomerResult represents the combined result of customer + purchases
type CustomerResult struct {
    Customer  *Customer
    Purchases []*Purchase
    Warning   string
}

// Purchase represents a customer purchase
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

### Domain Errors

```go
var (
    ErrCustomerNotFound = errors.New("customer not found")
    ErrInvalidCustomerID = errors.New("invalid customer ID format")
    ErrDatabaseConnection = errors.New("database connection error")
)
```

---

## Infrastructure Layer (Outbound)

**Responsibility**: External connections (databases, APIs, files)

### MySQL Adapters

Implement the domain port interfaces. DTOs are defined in `adapter/{functionality}/mysql/dto.go`:

**Mapping Pattern: Row → DTO (with `db` tags) → Entity**

DTO files in `adapter/customer/mysql/dto.go`:
```go
type CustomerDTO struct {
    ID        string         `db:"customer_id"`
    Name      string         `db:"name"`
    Email     string         `db:"email"`
    Phone     sql.NullString `db:"phone"`
    CreatedAt sql.NullTime   `db:"created_at"`
    UpdatedAt sql.NullTime   `db:"updated_at"`
}

func (dto *CustomerDTO) ToCustomer() *entity.Customer {
    // Mapping logic
}
```

Adapter uses DTO (in same package):
```go
func (a *CustomerAdapter) FindByID(ctx context.Context, customerID string) (*entity.Customer, error) {
    var d CustomerDTO
    err := a.db.QueryRowContext(ctx, query, customerID).Scan(&d.ID, &d.Name, ...)
    if err != nil {
        return nil, err
    }
    return d.ToCustomer(), nil
}
```

### Driver Abstraction

Support for different MySQL versions (in `infrastructure/database/driver.go`):

```go
type DatabaseDriver interface {
    Open(dsn string) (*sql.DB, error)
    Name() string
    SupportsFeature(feature Feature) bool
}

type Feature string

const (
    FeatureWindowFunctions Feature = "window_functions"
    FeatureCTE Feature = "cte"
    FeatureJSONTable Feature = "json_table"
)
```

---

## API Endpoints

### GET /api/v1/customers/:id

**Response 200 OK**:
```json
{
    "customer": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "John Doe",
        "email": "john@example.com",
        "phone": "+1-555-0123",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
    },
    "purchases": [
        {
            "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
            "customer_id": "550e8400-e29b-41d4-a716-446655440000",
            "amount": "150.99",
            "currency": "USD",
            "status": "completed",
            "created_at": "2024-01-20T14:22:00Z",
            "updated_at": "2024-01-20T14:22:00Z"
        }
    ]
}
```

**Response 400 Bad Request**:
```json
{
    "error": "invalid_request",
    "message": "Customer ID is required"
}
```

**Response 404 Not Found**:
```json
{
    "error": "customer_not_found",
    "message": "Customer not found"
}
```

**Response 503 Service Unavailable**:
```json
{
    "error": "service_unavailable",
    "message": "Unable to connect to database"
}
```

---

## Configuration

```yaml
app:
  host: "0.0.0.0"
  port: 8080

database:
  customer:
    host: "localhost"
    port: 3306
    user: "root"
    password: "password"
    name: "customer_db"
    driver: "mysql80"
    max_open_conns: 25
    max_idle_conns: 5
    conn_max_lifetime: 5m

  purchase:
    host: "localhost"
    port: 3307
    user: "root"
    password: "password"
    name: "purchase_db"
    driver: "mysql57"
    max_open_conns: 25
    max_idle_conns: 5
    conn_max_lifetime: 5m
```

---

## Acceptance Criteria

### Must Have
- [x] Hexagonal architecture with clear separation of layers
- [x] Customer data retrieved from DB1 (MySQL 8.0)
- [x] Purchase data retrieved from DB2 (MySQL 5.7)
- [x] Single endpoint returning combined data
- [x] Driver abstraction supporting different MySQL versions
- [x] Proper error handling with appropriate HTTP status codes
- [x] Configuration via YAML file
- [x] Handler validates inputs (400 for bad request)
- [x] Use case handles business logic
- [x] Interfaces for loose coupling between layers

### Should Have
- [x] Graceful shutdown
- [x] Connection pooling configured
- [ ] Unit tests for use case
- [ ] Repository interface tests (mocking)

### Could Have
- [x] Docker compose with both MySQL versions
- [ ] Integration tests with real databases
- [ ] OpenAPI/Swagger documentation
- [ ] Metrics (Prometheus)

---

## Docker Setup

### docker-compose.yml

```yaml
services:
  mysql80:
    image: mysql:8.0
    ports:
      - "3306:3306"
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: customer_db
    volumes:
      - ./migrations/01_db1_customer.sql:/docker-entrypoint-initdb.d/01_customer.sql:ro

  mysql57:
    image: mysql:5.7
    ports:
      - "3307:3306"
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: purchase_db
    volumes:
      - ./migrations/02_db2_purchase.sql:/docker-entrypoint-initdb.d/02_purchase.sql:ro

  app:
    build: ./src/api
    ports:
      - "8080:8080"
    environment:
      DB_CUSTOMER_HOST: mysql80
      DB_PURCHASE_HOST: mysql57
```

### Running

```bash
# Start all services
docker-compose up --build

# Start only databases (for local development)
docker-compose up mysql80 mysql57

# Stop and remove volumes
docker-compose down -v
```

### Environment Variables

The config.yaml supports `${VAR:-default}` syntax for environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_CUSTOMER_HOST` | localhost | Customer database host |
| `DB_PURCHASE_HOST` | localhost | Purchase database host |
| `CONFIG_PATH` | config.yaml | Path to config file |

---

## Dependencies

```go
require (
    github.com/labstack/echo/v4          // HTTP framework
    github.com/go-sql-driver/mysql       // MySQL driver
    github.com/shopspring/decimal        // Decimal precision
    gopkg.in/yaml.v3                     // YAML config
)
```
