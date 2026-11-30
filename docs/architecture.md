
# System Architecture

## Architecture Style: Modular Monolith

The Mini Payment System uses a Modular Monolith architecture.

It runs as one Go application with one PostgreSQL database. The application is divided into separate layers, each with its own responsibility.

Microservices are not required for this project.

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

### 1. HTTP/API Layer

Responsible for receiving and responding to HTTP requests.

Responsibilities:
- Define API routes.
- Receive JSON requests.
- Validate request data.
- Call application services.
- Return JSON responses and HTTP status codes.

### 2. Application Layer

Responsible for coordinating application use cases.

Responsibilities:
- User registration.
- User login.
- Wallet provisioning.
- Simulated funding.
- Money transfers.
- Balance queries.
- Transaction history.

### 3. Domain Layer

Contains the main financial rules of the system.

Responsibilities:
- Money representation and validation.
- Wallet rules.
- Transfer validation.
- Ledger rules.
- Transfer status rules.

### 4. Persistence Layer

Responsible for communicating with PostgreSQL.

Responsibilities:
- Save and retrieve users.
- Save and retrieve wallets.
- Store transfers.
- Store ledger transactions and entries.
- Store idempotency records.
- Store audit events.
- Handle database transactions.

### 5. Security Middleware

Responsible for common security checks around HTTP requests.

Responsibilities:
- JWT authentication.
- Request rate limiting.
- Safe error handling.
- Authorization support.

### 6. Observability

Responsible for making application activity easier to monitor and investigate.

Responsibilities:
- Structured logging.
- Request and correlation IDs.
- Health checks.
- Readiness checks.

## Architecture Rules

1. HTTP handlers must not contain financial business logic.
2. Application services coordinate the use cases.
3. Domain rules determine whether financial operations are valid.
4. Persistence repositories handle database operations.
5. Financial operations must use database transactions.
6. Security middleware processes common request checks.
7. The application remains one deployable Go program.
