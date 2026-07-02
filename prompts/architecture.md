# NexusURL Architecture Specification

Version: 1.0

---

# PURPOSE

This document defines the architecture of NexusURL.

It exists to ensure every service follows a consistent architecture.

This document is considered immutable during implementation unless a significantly better production architecture exists.

The AI coding agent should follow this document before generating any source code.

---

# ARCHITECTURE PHILOSOPHY

NexusURL is NOT a CRUD application.

It is a distributed backend system composed of multiple independently deployable services.

The architecture prioritizes

- Scalability
- Maintainability
- Observability
- Testability
- Loose Coupling
- High Cohesion

Every service should be independently deployable.

Every service should own its own responsibility.

No service should directly access another service's database.

Communication should occur only through

- REST APIs
- Kafka Events

Never through shared database tables.

---

# ARCHITECTURAL STYLE

The system combines

- Microservices
- Event Driven Architecture
- Clean Architecture
- Repository Pattern
- Domain Driven Design

Every service follows

```

HTTP Request

↓

Router

↓

Middleware

↓

Controller

↓

Service

↓

Repository

↓

Database

```

Controllers contain zero business logic.

Repositories contain zero business logic.

Business logic belongs only inside Services.

---

# HIGH LEVEL SYSTEM

```

                        Internet

                            │

                            ▼

                     Load Balancer

                            │

                            ▼

                      API Gateway

                            │

────────────────────────────────────────────────────

│                │                 │

▼                ▼                 ▼

Auth          URL Service      Analytics API

│                │                 │

│                │                 │

▼                ▼                 ▼

PostgreSQL     Redis         Kafka Producer

                            │

                            ▼

                     Kafka Cluster

                     │            │

                     ▼            ▼

             Analytics      AI Service

                  │              │

                  ▼              ▼

             PostgreSQL     Model Storage

                     │

                     ▼

                Dashboard API

                     │

                     ▼

                React Frontend

```

---

# MICROSERVICES

The platform contains

## API Gateway

Responsibilities

- Request Routing
- Authentication
- Rate Limiting
- Metrics
- Logging
- Reverse Proxy
- Compression

No business logic.

---

## Auth Service

Responsible for

- Users
- Organizations
- Login
- JWT
- Refresh Tokens
- Roles
- API Keys

Only authentication.

---

## URL Service

Responsible for

- URL Creation
- URL Updates
- URL Deletion
- QR Generation
- Alias Validation
- Ownership Validation
- Expiration

---

## Redirect Service

Most performance critical service.

Responsible for

- Redirect Resolution
- Redis Lookup
- Database Fallback
- Cache Population
- Kafka Publishing

Target latency

P50

<10ms

---

## Analytics Service

Consumes Kafka events.

Responsible for

- Click Storage
- Aggregation
- Reports
- Dashboard APIs
- Scheduled Jobs

---

## AI Service

Python FastAPI

Responsible for

- Feature Engineering
- Model Training
- Prediction
- Forecasting
- Anomaly Detection
- Evaluation
- Model Versioning

Runs independently.

---

## Dashboard

React

Responsible for

- Authentication
- Charts
- URL Management
- Analytics
- AI Predictions
- Administration

---

# REQUEST FLOW

## URL Creation

```

User

↓

Gateway

↓

JWT Validation

↓

URL Service

↓

Validate

↓

Generate Snowflake ID

↓

Base62 Encode

↓

Store PostgreSQL

↓

Cache Redis

↓

Publish Kafka

↓

Response

```

---

## Redirect Flow

```

Browser

↓

Gateway

↓

Redirect Service

↓

Redis Lookup

↓

Hit?

↓

YES

↓

Publish Kafka

↓

301 Redirect

-----------------

NO

↓

Database Lookup

↓

Validate

↓

Cache Redis

↓

Publish Kafka

↓

301 Redirect

```

Redis should always be checked before PostgreSQL.

---

## Analytics Flow

```

Redirect

↓

Kafka Event

↓

Analytics Consumer

↓

Store Click

↓

Aggregate

↓

Dashboard

```

The redirect service must never wait for analytics.

Analytics is fully asynchronous.

---

## AI Flow

```

Click History

↓

PostgreSQL

↓

Feature Engineering

↓

Training

↓

Evaluation

↓

Prediction

↓

Store Results

↓

Dashboard

```

The AI service never blocks user traffic.

---

# SERVICE COMMUNICATION

Preferred communication

REST

Used for

- Authentication
- CRUD
- Dashboard
- Prediction

---

Kafka

Used for

- Click Events
- URL Events
- Notifications
- Predictions
- Alerts

---

Never use

Database polling

Shared tables

Shared transactions

---

# DATABASE OWNERSHIP

Each service owns its own persistence layer.

Example

Auth Service

owns

Users

Organizations

API Keys

URL Service

owns

URLs

Aliases

Redirect Service

owns

Cache

Analytics owns

Clicks

Aggregates

AI owns

Models

Predictions

Anomalies

Never bypass service boundaries.

---

# REDIS STRATEGY

Redis is a cache.

Never use Redis as source of truth.

Primary data always lives in PostgreSQL.

Redis stores

- URL Cache
- Rate Limits
- Dashboard Cache
- Prediction Cache

---

# CACHE STRATEGY

Read

```

Redis

↓

Miss?

↓

Database

↓

Populate Redis

↓

Return

```

Write

```

Database

↓

Delete Cache

↓

Next Read Rebuilds Cache

```

Never update cache directly.

Always invalidate.

---

# KAFKA STRATEGY

Events

- click-events
- url-created
- url-updated
- url-deleted
- prediction-ready
- anomaly-found

Every event contains

- Event ID
- Version
- Timestamp
- Trace ID
- Payload

Consumers must be idempotent.

---

# DEPLOYMENT

Every service runs independently.

Containers

Gateway

Auth

URL

Redirect

Analytics

AI

Redis

Kafka

PostgreSQL

Prometheus

Grafana

MinIO

PgAdmin

Nginx

One Docker Compose command starts everything.

---

# OBSERVABILITY

Every service exposes

```

/health

/live

/ready

/metrics

```

Implement

Prometheus

Grafana

OpenTelemetry

Zap Logging

Trace IDs

Correlation IDs

---

# SCALABILITY

Stateless services.

Horizontal scaling supported.

Redis handles hot reads.

Kafka absorbs analytics spikes.

Background workers process heavy tasks.

AI service scales independently.

---

# FAILURE HANDLING

Every service must support

Retry

Timeout

Circuit Breaker

Graceful Shutdown

Connection Pooling

Health Checks

Structured Logging

Never crash on transient failures.

---

# SECURITY

Authentication

JWT

Refresh Tokens

RBAC

API Keys

Rate Limiting

Prepared SQL

Argon2

HTTPS Ready

Secrets in .env only

---

# DESIGN GOALS

The finished architecture should demonstrate

Distributed Systems

High Performance Backend

Event Driven Architecture

Microservices

Caching

Observability

Cloud Native Design

Machine Learning Integration

Production Engineering

Every architectural decision should prioritize maintainability and scalability over simplicity.

This document is the canonical architectural specification for NexusURL.

All implementation decisions should conform to this document unless a superior production-grade alternative exists.