# System Architecture

## Architecture Style: Modular Monolith

The Mini Payment System uses a Modular Monolith architecture.

It runs as one Go application with one PostgreSQL database. The application is divided into separate layers, each with its own responsibility.

Microservices are not required for this project. A modular monolith keeps the transfer inside ONE database transaction, which is the core requirement.

## Architecture Diagram

```mermaid
flowchart TD
    CLIENT["Client: Postman / Application"]
    MW["Security Middleware"]
    HTTP["HTTP/API Layer"]
    APP["Application Layer"]
    DOMAIN["Domain Layer"]
    REPO["Persistence Layer"]
    DB[("PostgreSQL")]
    OBS["Observability"]

    CLIENT --> MW
    MW --> HTTP
    HTTP --> APP
    APP --> DOMAIN
    APP --> REPO
    REPO --> DB

    MW -.-> OBS
    HTTP -.-> OBS
    APP -.-> OBS
```

## Layer Responsibilities

### 1. HTTP/API Layer (`internal/transport/http`)

Responsible for receiving and responding to HTTP requests.

Responsibilities:
- Define API routes.
- Receive JSON requests.
- Validate request data.
- Call application services.
- Return JSON responses and HTTP status codes.

### 2. Application Layer (`internal/app`)

Responsible for coordinating application use cases.

Responsibilities:
- User registration and login.
- Wallet provisioning.
- Simulated funding (development only).
- Money transfers.
- Balance queries.
- Transaction history.

### 3. Domain Layer (`internal/domain`)

Contains the main financial rules of the system. It does not know about HTTP or SQL.

Responsibilities:
- Money representation and validation.
- Wallet rules.
- Transfer validation.
- Ledger rules.
- Transfer status rules.

### 4. Persistence Layer (`internal/repository/postgres`)

Responsible for communicating with PostgreSQL.

Responsibilities:
- Save and retrieve users.
- Save and retrieve wallets.
- Store transfers.
- Store ledger transactions and entries.
- Store idempotency records.
- Store audit events.
- Handle database transactions and row locking.

### 5. Security Middleware (`internal/transport/http/middleware`)

Responsible for common security checks around HTTP requests.

Responsibilities:
- JWT authentication.
- Request rate limiting.
- Safe error handling (panic recovery).
- Authorization support.

### 6. Observability

Responsible for making application activity easier to monitor and investigate.

Responsibilities:
- Structured logging.
- Request and correlation IDs.
- Health checks.
- Readiness checks.

### 7. Composition root (`internal/bootstrap`)

The one place where repositories, services and handlers are connected. `cmd/api/main.go` and the integration tests both use it, so the tests run the same application as production.

## Architecture Rules

1. HTTP handlers must not contain financial business logic.
2. Application services coordinate the use cases.
3. Domain rules determine whether financial operations are valid.
4. Persistence repositories handle database operations. The application layer defines the interfaces, and the repositories implement them.
5. Financial operations must use database transactions.
6. Security middleware processes common request checks.
7. The application remains one deployable Go program.

## Trade-offs

- One process means one scaling unit and a shared failure point.
- In return, a transfer is a single local database transaction, with no distributed transactions.