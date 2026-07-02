# NexusURL Service Boundaries

## API Gateway

Owns no business data. It routes requests, enforces edge policies, emits gateway telemetry, and propagates trace context.

## Auth Service

Owns users, organizations, memberships, roles, API keys, refresh tokens, password reset tokens, email verification tokens, and authentication audit records.

## URL Service

Owns URLs, aliases, QR code metadata, expiration policy, password-protected URL settings, archive/delete state, and URL lifecycle audit records.

## Redirect Service

Owns no durable business tables in v1. It reads URL resolution data through the URL Service's approved read path or an explicitly owned read model, uses Redis as cache, and publishes click events.

## Analytics Service

Owns click events, partitions, hourly/daily/monthly aggregates, dashboard projections, and reporting APIs.

## AI Service

Owns feature datasets, predictions, anomalies, model versions, model evaluation records, and model metadata.

## Dashboard

Owns no backend data. It communicates only with the Gateway.

