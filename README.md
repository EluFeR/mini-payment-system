# Mini Payment Processing System

> ⚠️ **This is a SIMULATION.** It uses fake money only. It does not connect to
> real banks, payment systems or real customer accounts.

A backend service (Go + PostgreSQL) for an internal digital wallet: users can
register, log in, hold a wallet, transfer simulated funds, and view history.

## Architecture
Modular monolith: one program divided into layers
(HTTP, application, domain, persistence). See `docs/architecture.md`.

## Documentation
- Design decisions: `docs/decisions.md`
- Database diagram: `docs/erd.md`
- API specification: `docs/openapi.yaml`

## Setup
Coming soon.

## Status
Day 1 complete: planning, structure and design documents.