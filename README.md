# NexusURL

NexusURL is an enterprise-grade distributed URL shortening platform with real-time analytics, AI-powered traffic forecasting, anomaly detection, and production-grade infrastructure.

This repository is being built incrementally from the specifications in `docs/` and `prompts/`. The current state contains the canonical repository layout, architecture decision records, and normalized contracts required before service implementation begins.

## Architecture

NexusURL is composed of independently deployable services:

- API Gateway for routing, auth enforcement, rate limiting, metrics, and tracing.
- Auth Service for users, organizations, RBAC, JWTs, refresh tokens, and API keys.
- URL Service for URL lifecycle management, aliases, expiration, password protection, and QR codes.
- Redirect Service for Redis-first redirects, PostgreSQL fallback, latency metrics, and click-event publishing.
- Analytics Service for click ingestion, aggregation, reporting, and dashboard APIs.
- AI Service for forecasting, anomaly detection, evaluation, and model versioning.
- Dashboard for the React-based SaaS user experience.

Supporting infrastructure includes PostgreSQL, Redis, Kafka, MinIO, Prometheus, Grafana, Nginx, and Docker Compose.

## Repository Layout

```text
apps/              Independently deployable services
pkg/               Shared Go packages
internal/          Repository-level internal tooling and glue
deployments/       Deployment descriptors
docker/            Docker build and runtime assets
monitoring/        Prometheus and Grafana configuration
migrations/        Database migrations
scripts/           Operational scripts
tests/             Cross-service tests and load tests
docs/              Product, architecture, ADR, and contract docs
prompts/           Source engineering specifications
```

## Canonical Decisions

Implementation must follow the normalized decisions in `docs/adr/` and `docs/contracts/` when older specifications overlap or conflict.

## Local Development

The final platform target is:

```bash
docker compose up --build
```

Service implementation, dependency wiring, migrations, and runtime health checks will be added phase by phase.

