# NexusURL Backend Engineering Specification

Version: 1.0

---

# PURPOSE

This document defines exactly how the backend of NexusURL must be implemented.

This is NOT a feature document.

This is an engineering document.

It specifies:

- Repository layout
- Service boundaries
- Coding standards
- Interfaces
- Dependency Injection
- Repository Pattern
- Database layer
- Redis layer
- Kafka layer
- Middleware
- Error handling
- Logging
- Configuration

Every backend service MUST follow this specification.

---

# TECHNOLOGY STACK

Language

Go 1.24+

Framework

Gin

Database

PostgreSQL 16

Database Library

sqlx

DO NOT use GORM.

Caching

Redis 7

Messaging

Kafka

Configuration

Viper

Logging

Zap

Validation

go-playground/validator

JWT

golang-jwt

Migrations

golang-migrate

Documentation

Swagger

Metrics

Prometheus

Tracing

OpenTelemetry

Containerization

Docker

Testing

Go Testing

Testify

Mockery

k6

---

# REPOSITORY STRUCTURE

The repository must be organized as follows.

```

nexusurl/

apps/

gateway/

auth-service/

url-service/

redirect-service/

analytics-service/

ai-service/

dashboard/

pkg/

internal/

deployments/

docker/

scripts/

docs/

tests/

.github/

docker-compose.yml

Makefile

README.md

```

Every backend service follows the same internal layout.

```

service/

cmd/

main.go

internal/

config/

controller/

middleware/

service/

repository/

model/

dto/

database/

cache/

kafka/

metrics/

logger/

validator/

routes/

utils/

tests/

go.mod

```

Never deviate from this structure.

---

# CLEAN ARCHITECTURE

Every request flows

```

HTTP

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

Rules

Controllers

- Parse Request
- Validate Request
- Call Service
- Return Response

Controllers NEVER

- Access SQL
- Access Redis
- Access Kafka

Repositories

ONLY perform persistence.

Services

Contain ALL business logic.

---

# CONFIGURATION

Create

```

config/

config.go

database.go

redis.go

kafka.go

logger.go

metrics.go

jwt.go

```

Responsibilities

Load .env

Validate required variables

Expose typed configuration

Never call os.Getenv() outside config.

---

# LOGGER

Use Zap.

Create package

```

pkg/logger

```

Logger must support

Structured JSON

Levels

Trace ID

Request ID

Service Name

Latency

Caller

No fmt.Println()

No log.Println()

---

# DATABASE LAYER

Use sqlx.

Implement

```

database/

connection.go

migration.go

health.go

transaction.go

```

Requirements

Connection Pooling

Retry Logic

Graceful Shutdown

Health Check

Prepared Statements

Context Support

Transactions

Repositories receive

```

*sqlx.DB

```

through dependency injection.

---

# REPOSITORY PATTERN

Every entity has

Repository Interface

Repository Implementation

Example

```

type URLRepository interface {

Create()

Update()

Delete()

FindByID()

FindByShortCode()

FindExpired()

}

```

Service depends only on interface.

Never concrete implementation.

---

# SERVICES

Every domain has one service.

Example

```

URLService

AuthService

AnalyticsService

PredictionService

```

Service contains business logic.

Examples

Generate Base62

Generate Snowflake

Validate Alias

Check Expiration

Publish Kafka

Cache URL

Ownership Validation

---

# DEPENDENCY INJECTION

main.go constructs dependencies.

Example

```

Database

↓

Repository

↓

Service

↓

Controller

↓

Routes

```

Never instantiate repositories inside services.

Never instantiate services inside controllers.

---

# DTO

Separate DTO from Database Models.

DTO

```

CreateURLRequest

UpdateURLRequest

RegisterRequest

PredictionResponse

AnalyticsResponse

```

Database Models

```

User

URL

Click

Prediction

Anomaly

```

Never expose database model directly.

---

# VALIDATION

Use

go-playground/validator

Validation occurs inside controllers.

Never inside repositories.

Examples

Required

Email

URL

UUID

Length

Custom Alias

Password Strength

---

# RESPONSE FORMAT

Success

```json
{
  "success": true,
  "data": {}
}
```

Failure

```json
{
  "success": false,
  "error": {
    "code": "URL_NOT_FOUND",
    "message": "URL does not exist",
    "trace_id": ""
  }
}
```

Every endpoint uses identical format.

---

# ERROR HANDLING

Create package

```

pkg/errors

```

Support

Validation Errors

Authentication Errors

Authorization Errors

Database Errors

Redis Errors

Kafka Errors

Internal Errors

Wrap all errors.

Never panic.

---

# MIDDLEWARE

Every service must include

Recovery

Logger

JWT

Request ID

Trace ID

Rate Limiting

Compression

CORS

Metrics

Timeout

Panic Recovery

Every request gets

RequestID

TraceID

---

# ROUTES

Never define routes inside main.go

Create

```

routes/

routes.go

```

Register controllers there.

---

# REDIS LAYER

Create package

```

cache/

redis.go

cache_service.go

```

Capabilities

Get

Set

Delete

Pipeline

TTL

Distributed Lock

Cache Aside

Never call Redis directly from controllers.

---

# REDIS KEYS

```

url:{shortCode}

user:{id}

dashboard:{id}

prediction:{id}

rate:{ip}

apikey:{id}

```

TTL

URL

24h

Dashboard

5 min

Prediction

1h

Rate Limit

60 sec

---

# CACHE PATTERN

Read

Redis

↓

Miss

↓

Database

↓

Populate Cache

↓

Return

Write

Database

↓

Delete Cache

↓

Return

Never

Database

↓

Redis Update

---

# KAFKA

Package

```

kafka/

producer.go

consumer.go

topics.go

serializer.go

```

Every event includes

EventID

Version

Timestamp

TraceID

Payload

Consumers

Must be idempotent.

---

# URL GENERATION

Never use

UUID substring

Random strings

Algorithm

Snowflake

↓

Base62 Encoding

↓

Collision Check

↓

Store

---

# QR CODE

Generate

PNG

SVG

Store

MinIO

Database stores

Object URL

---

# CONCURRENCY

Use goroutines responsibly.

Worker pools

Channels

Context cancellation

Graceful shutdown

Never spawn unlimited goroutines.

---

# HEALTH CHECKS

Expose

```

/health

/live

/ready

```

Verify

Database

Redis

Kafka

Memory

Disk

Dependencies

---

# METRICS

Expose

```

/metrics

```

Collect

HTTP

Latency

Redis Hit Ratio

Redis Miss Ratio

DB Query Time

Kafka Publish Time

CPU

Memory

Goroutines

Prediction Latency

---

# SECURITY

Passwords

Argon2

JWT

Prepared SQL

Rate Limiting

RBAC

API Keys

HTTPS Ready

CORS

CSRF

Input Validation

Secrets in .env only

Never log secrets.

---

# TESTING

Every package

Must include

Unit Tests

Repository Tests

Service Tests

Controller Tests

Coverage

90%+

Mock Redis

Mock Kafka

Mock Database

Use dependency injection for testability.

---

# PERFORMANCE

Target

Redirect

P50 <10ms

P95 <35ms

P99 <60ms

Cache Hit >90%

URL Creation <100ms

Dashboard <250ms

---

# DEFINITION OF DONE

A feature is complete only when

✓ Business logic implemented

✓ Tests written

✓ Swagger updated

✓ Logs added

✓ Metrics added

✓ Errors handled

✓ Documentation updated

✓ Docker builds successfully

✓ Health checks pass

✓ Lint passes

✓ No TODOs remain

---

# FINAL ENGINEERING RULE

Always choose the implementation that a Staff Engineer at Stripe, Uber, Cloudflare, or Databricks would choose.

Prioritize:

- Readability
- Maintainability
- Performance
- Testability
- Scalability

Avoid shortcuts.

Avoid tutorial patterns.

Avoid monolithic functions.

Generate code suitable for production deployment and senior software engineering interviews.

# Backend Engineering Specification (Part 2)

---

# DATABASE IMPLEMENTATION

The persistence layer is one of the most critical parts of NexusURL.

The implementation should prioritize:

- Fast lookups
- Low latency
- Minimal locking
- High read throughput
- Efficient indexing
- Transaction safety
- Easy migrations

Never optimize for simplicity over performance.

---

# DATABASE LAYOUT

The platform contains the following core tables.

Authentication

- users
- organizations
- organization_members
- api_keys
- refresh_tokens

URL Service

- urls
- qr_codes

Analytics

- clicks
- hourly_aggregates
- daily_aggregates

AI

- predictions
- anomalies
- model_versions

Administration

- audit_logs
- system_events

---

# DATABASE MIGRATIONS

Use

golang-migrate

Migration structure

```
migrations/

000001_create_users.up.sql

000001_create_users.down.sql

000002_create_urls.up.sql

000002_create_urls.down.sql
```

Never modify existing migrations.

Every schema modification requires a new migration.

---

# POSTGRESQL INDEX STRATEGY

Indexes should be designed before writing queries.

Primary indexes

```
users(email)

urls(short_code)

urls(user_id)

urls(expires_at)

clicks(url_id)

clicks(timestamp)

predictions(url_id)
```

Composite indexes

```
(url_id,timestamp)

(country,timestamp)

(browser,timestamp)

(user_id,created_at)
```

Use EXPLAIN ANALYZE during development.

No production query should perform unnecessary sequential scans.

---

# PARTITIONING

The clicks table will become extremely large.

Partition by month.

Example

```
clicks_2026_01

clicks_2026_02

clicks_2026_03
```

Benefits

- Faster reporting
- Smaller indexes
- Easier archival
- Better vacuum performance

---

# TRANSACTIONS

Use transactions only where consistency is required.

Example

Create URL

```
Insert URL

↓

Insert Audit Log

↓

Commit
```

Never wrap long-running operations inside transactions.

Kafka publishing must occur AFTER commit.

---

# QUERY DESIGN

Always use

Prepared Statements

Context-aware queries

Pagination

Projection

Avoid

SELECT *

Prefer

```
SELECT

id,

short_code,

original_url
```

instead of

```
SELECT *
```

---

# PAGINATION

All list APIs must support

page

limit

sort

direction

search

Example

```
GET

/api/v1/urls?page=1&limit=20&sort=created_at&direction=desc
```

Maximum page size

100

---

# URL GENERATION

Do NOT generate random strings.

Algorithm

```
Snowflake ID

↓

Base62 Encoding

↓

Collision Check

↓

Persist
```

Advantages

- Ordered IDs

- Distributed

- Collision free

- Fast

---

# BASE62

Characters

```
abcdefghijklmnopqrstuvwxyz

ABCDEFGHIJKLMNOPQRSTUVWXYZ

0123456789
```

Encoding must be reversible.

Average URL length

6-8 characters.

---

# CUSTOM ALIAS

When user requests

```
/google
```

Validation

```
Redis

↓

Database

↓

Reserved Words

↓

Regex Validation

↓

Create
```

Reserved aliases

```
admin

login

register

dashboard

analytics

metrics

health

swagger

api
```

---

# URL VALIDATION

Maximum URL length

2048

Validate

- Scheme
- Host
- DNS (optional)
- Malicious patterns
- Duplicate aliases

Reject

FTP

file://

javascript:

data:

---

# QR CODE

Generate

PNG

SVG

Store

MinIO

Database stores

```
Object URL

Checksum

Created Time
```

---

# REDIS IMPLEMENTATION

Redis acts only as

- Cache
- Rate limiter
- Session storage

Never use Redis as primary database.

---

# CACHE-ASIDE PATTERN

Read

```
Redis

↓

Miss

↓

Database

↓

Cache

↓

Return
```

Write

```
Database

↓

Delete Cache

↓

Return
```

Never

```
Database

↓

Update Redis
```

Always invalidate.

---

# CACHE KEYS

```
url:{code}

dashboard:{user}

prediction:{url}

rate:{ip}

apikey:{key}

session:{user}
```

---

# TTL

```
URL

24 Hours

Dashboard

5 Minutes

Prediction

1 Hour

Rate Limit

60 Seconds

Session

30 Minutes
```

---

# CACHE WARMING

When a URL exceeds

1000 redirects/hour

Automatically preload

Redis

Dashboard

Prediction cache

This prevents cache stampedes.

---

# CACHE STAMPEDE

Implement

SingleFlight

or

Distributed Lock

Only one request should query PostgreSQL during cache miss.

---

# KAFKA DESIGN

Topics

```
click-events

url-created

url-updated

url-deleted

prediction-ready

traffic-alert

notifications
```

Every producer

Must retry

Must log failures

Must expose metrics

---

# EVENT FORMAT

Every Kafka message

```
{
event_id

version

timestamp

trace_id

event_type

payload
}
```

Payload must be versioned.

---

# PRODUCERS

URL Service

Produces

```
url-created

url-updated

url-deleted
```

Redirect Service

Produces

```
click-events
```

AI Service

Produces

```
prediction-ready

traffic-alert
```

---

# CONSUMERS

Analytics

Consumes

```
click-events
```

Notification Worker

Consumes

```
notifications

prediction-ready
```

AI

Consumes

Aggregated historical data

NOT raw redirects.

---

# BACKGROUND WORKERS

Workers

Expired URL Cleanup

Analytics Aggregation

Dashboard Cache Refresh

Prediction Refresh

Audit Cleanup

Each worker

Runs independently

Supports graceful shutdown

Exposes metrics

---

# SCHEDULER

Run

Every Hour

```
Prediction Refresh
```

Every Midnight

```
Aggregate Statistics
```

Every Sunday

```
Model Retraining
```

Every Month

```
Partition Creation

Archive Old Data
```

---

# DEPENDENCY INJECTION

All services should be initialized in main.go.

Example

```
Config

↓

Logger

↓

Database

↓

Redis

↓

Kafka

↓

Repositories

↓

Services

↓

Controllers

↓

Routes

↓

Server
```

Never create services inside handlers.

Never create repositories inside controllers.

---

# PERFORMANCE OPTIMIZATION

Use

Connection Pooling

Prepared Statements

Redis Pipeline

Batch Inserts

Worker Pools

Context Cancellation

Avoid

Global Locks

Blocking Operations

Long Transactions

---

# LOAD TEST TARGETS

Redirect

P50 <10ms

P95 <35ms

P99 <60ms

URL Creation

<100ms

Analytics

<250ms

Prediction

<500ms

---

# PRODUCTION HARDENING

Implement

Graceful Shutdown

Retry Logic

Circuit Breaker

Connection Pool Monitoring

Dead Letter Queue (DLQ)

Request Timeout

Rate Limiting

Health Checks

OpenTelemetry Tracing

Prometheus Metrics

Structured Logging

No component should fail silently.

---

# BACKEND DEFINITION OF DONE

The backend is complete only when:

- All APIs implemented
- Swagger generated
- Database migrations tested
- Redis cache integrated
- Kafka events working
- Background workers operational
- AI service integrated
- Docker Compose starts all services
- Tests passing
- Coverage ≥90%
- k6 load tests documented
- README updated
- No TODO/FIXME comments remain