# POC: Multi-Connection Database with Hexagonal Architecture

Demonstrates a Go application with hexagonal architecture connecting to two different MySQL versions simultaneously.

## Architecture

```mermaid
graph TB
    subgraph Docker["🐳 Docker Compose"]
        subgraph App["📦 App Container (Go)"]
            subgraph Handler["🟢 Handlers"]
                H1["GetCustomerWithPurchasesHandler"]
            end
            
            subgraph UseCase["🟡 Application Layer"]
                UC1["GetCustomerWithPurchases"]
            end
            
            subgraph Ports["🔵 Domain Ports"]
                P1["CustomerRepository"]
                P2["PurchaseRepository"]
            end
            
            subgraph Adapters["🔴 Infrastructure Adapters"]
                A1["CustomerAdapter<br/>(MySQL)"]
                A2["PurchaseAdapter<br/>(MySQL)"]
            end
        end
        
        subgraph MySQL80["🗄️ MySQL 8.0 Container"]
            DB1["customer_db<br/>:3306"]
        end
        
        subgraph MySQL57["🗄️ MySQL 5.7 Container"]
            DB2["purchase_db<br/>:3307"]
        end
    end
    
    Client["👤 Client"] -->|HTTP| App
    H1 -->|Execute| UC1
    UC1 -->|FindByID| P1
    UC1 -->|FindByCustomerID| P2
    P1 -.->|implements| A1
    P2 -.->|implements| A2
    A1 -->|SQL Query| DB1
    A2 -->|SQL Query| DB2
    
    style Docker fill:#1a1a2e,color:#fff
    style App fill:#16213e,color:#fff
    style MySQL80 fill:#0f3460,color:#fff
    style MySQL57 fill:#0f3460,color:#fff
    style Handler fill:#4ecca3,color:#000
    style UseCase fill:#ffd369,color:#000
    style Ports fill:#3498db,color:#fff
    style Adapters fill:#e74c3c,color:#fff
```

## Component Details

```mermaid
graph LR
    subgraph Domain["🟢 DOMAIN (Core)"]
        E1["Customer Entity"]
        E2["Purchase Entity"]
        E3["Domain Errors"]
        P1["CustomerRepository<br/>(Port)"]
        P2["PurchaseRepository<br/>(Port)"]
    end
    
    subgraph Application["🟡 APPLICATION"]
        UC1["GetCustomerWithPurchases"]
        UC2["GetCustomerWithPurchasesResult"]
    end
    
    subgraph Infrastructure["🔴 INFRASTRUCTURE"]
        subgraph Adapters["Adapters"]
            CA["CustomerAdapter"]
            PA["PurchaseAdapter"]
        end
        subgraph DB["Database"]
            DRV["Driver (MySQL80/MySQL57)"]
            CONN["ConnectionFactory"]
        end
        subgraph Config["Config"]
            CFG["config.yaml"]
            WIRE["wire.go"]
            ROUTES["routes.go"]
        end
        subgraph Handler["Handlers"]
            HAND["GetCustomerWithPurchasesHandler"]
        end
    end
    
    HAND -->|uses| UC1
    UC1 -->|calls| P1
    UC1 -->|calls| P2
    P1 -.->|implemented by| CA
    P2 -.->|implemented by| PA
    CA -->|uses| DRV
    PA -->|uses| DRV
    DRV -->|creates| CONN
    
    style Domain fill:#4ecca3,color:#000
    style Application fill:#ffd369,color:#000
    style Infrastructure fill:#e74c3c,color:#fff
    style Adapters fill:#c0392b,color:#fff
    style DB fill:#8e44ad,color:#fff
    style Config fill:#2980b9,color:#fff
    style Handler fill:#27ae60,color:#fff
```

## Data Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant UC as UseCase
    participant CR as CustomerRepository
    participant PR as PurchaseRepository
    participant DB8 as MySQL 8.0
    participant DB5 as MySQL 5.7
    
    C->>H: GET /api/v1/customers/:id
    H->>H: Validate input
    H->>UC: Execute(customerID)
    UC->>CR: FindByID(customerID)
    CR->>DB8: SELECT customer...
    DB8-->>CR: Customer data
    CR-->>UC: Customer entity
    UC->>PR: FindByCustomerID(customerID)
    PR->>DB5: SELECT purchases...
    DB5-->>PR: Purchase data
    PR-->>UC: Purchase entities
    UC-->>H: CustomerWithPurchasesResult
    H-->>C: JSON Response
```

## Prerequisites

- **Docker** & **Docker Compose** installed and running

## Getting Started

### 1. Levantar todo junto

```bash
docker compose up --build
```

Esto va a:
- Bajar y levantar MySQL 8.0 (customer)
- Bajar y levantar MySQL 5.7 (purchase)
- Crear las bases de datos y tablas automáticamente
- Compilar y correr la aplicación Go

### 2. Verificar que está funcionando

```bash
curl http://localhost:8080/api/v1/customers/550e8400-e29b-41d4-a716-446655440001
```

**Respuesta esperada:**
```json
{
  "customer": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "John Doe",
    "email": "john.doe@example.com",
    "phone": "+1-555-0101",
    "created_at": "2026-03-31T18:37:52Z",
    "updated_at": "2026-03-31T18:37:52Z"
  },
  "purchases": [
    {
      "id": "f47ac10b-58cc-4372-a567-0e02b2c3d001",
      "amount": "150.99",
      "currency": "USD",
      "status": "completed"
    }
  ]
}
```

### 3. Detener todo

```bash
docker compose down
```

### 4. Limpiar datos (borra todo)

```bash
docker compose down -v
```

## Development

### Run locally (con databases en Docker)

```bash
# Solo las bases de datos
docker compose up mysql80 mysql57 -d

# La app localmente
cd src/api
go run main.go
```

## Configuration

Variables de entorno disponibles:

| Variable | Default | Descripción |
|----------|---------|-------------|
| `DB_CUSTOMER_HOST` | localhost | Host de la base de customers |
| `DB_PURCHASE_HOST` | localhost | Host de la base de purchases |
| `CONFIG_PATH` | config.yaml | Ruta al archivo de configuración |

## Docker Services

| Servicio | Imagen | Puerto | Base de datos |
|----------|--------|--------|---------------|
| mysql80 | mysql:8.0 | 3306 | customer_db |
| mysql57 | mysql:5.7 | 3307→3306 | purchase_db |
| app | Dockerfile | 8080 | - |

## Project Structure

```
poc-multi-conn-db/
├── src/api/                 # Aplicación Go
│   ├── domain/            # Capa dominio (entities, ports, errors)
│   ├── application/       # Capa aplicación (use cases)
│   └── infrastructure/    # Capa infraestructura (adapters, config)
├── migrations/              # Schemas de bases de datos
├── scripts/                # Scripts helper
├── config.yaml            # Configuración de la app
├── Dockerfile             # Imagen de la app
└── docker-compose.yml     # Definición de servicios
```

## Testing

```bash
cd src/api
go test ./...
```
