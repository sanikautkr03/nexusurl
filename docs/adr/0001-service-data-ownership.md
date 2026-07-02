# ADR-0001: Service Data Ownership

## Status

Accepted

## Context

The specifications require microservice boundaries and state that services must not bypass another service's database. They also describe a single PostgreSQL deployment and shared-looking tables for local development.

## Decision

NexusURL v1 uses one PostgreSQL server in Docker Compose, with service-owned schemas and migrations. A service may only read or write tables in its owned schema.

- `auth` owns users, organizations, organization members, API keys, refresh tokens, and auth audit records.
- `url` owns URLs, aliases, QR code metadata, and URL lifecycle audit records.
- `analytics` owns click events, aggregates, dashboard projections, and reporting tables.
- `ai` owns predictions, anomalies, model versions, evaluation metrics, and model metadata.

Cross-service access happens through REST APIs or Kafka events, not direct table access.

## Consequences

Local development remains simple while preserving deployable service boundaries. Future production deployments may split schemas into separate databases without changing ownership rules.

