# ADR-0004: sqlx for Go Persistence

## Status

Accepted

## Context

The backend specification explicitly requires `sqlx` and forbids GORM. One implementation section mentions `sqlx or gorm`, preferring `sqlx`.

## Decision

All Go services use `sqlx` for PostgreSQL access. GORM is not used.

## Consequences

The project demonstrates explicit SQL, query planning, transaction control, prepared statements, and index-aware persistence code.

