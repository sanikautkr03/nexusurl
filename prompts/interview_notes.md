# NexusURL Architecture Decision Records (ADR)

Version 1.0

---

# Purpose

This document explains WHY each architectural decision was made.

During interviews, engineering managers care much more about *why* a technology was selected than whether you know how to use it.

These notes serve as Architectural Decision Records (ADR) and discussion material for software engineering interviews.

---

# ADR-001

## Why Go?

Alternatives

- Java
- Python
- Node.js

Decision

Go

Reason

The redirect service is CPU-light but highly concurrent.

Go provides

- goroutines
- channels
- low memory footprint
- fast startup
- native concurrency
- excellent networking
- easy Docker deployment

Compared to Python

Go handles thousands of concurrent requests more efficiently.

Compared to Java

Go is significantly simpler to deploy while providing comparable backend performance.

---

# ADR-002

## Why sqlx instead of GORM?

Alternatives

- GORM
- Bun
- Ent

Decision

sqlx

Reason

This project focuses on backend engineering.

Using sqlx demonstrates

- SQL knowledge
- query optimization
- indexing awareness
- explicit joins
- transaction management

It also provides lower overhead than ORM abstraction.

---

# ADR-003

## Why PostgreSQL?

Alternatives

MySQL

MongoDB

SQLite

Decision

PostgreSQL

Reason

Supports

- ACID transactions
- indexing
- JSON
- partitioning
- extensions
- mature optimizer

Future roadmap includes

Read Replicas

TimescaleDB

pgvector

---

# ADR-004

## Why Redis?

Alternatives

Memcached

In-process cache

Decision

Redis

Reason

Needed for

High-speed redirects

Rate limiting

Dashboard cache

Prediction cache

Session cache

Redis reduces database reads dramatically while supporting expiration and atomic operations.

---

# ADR-005

## Why Cache Aside?

Alternatives

Write Through

Write Behind

Read Through

Decision

Cache Aside

Reason

Simpler

Reliable

Easy invalidation

Database remains source of truth.

---

# ADR-006

## Why Kafka?

Alternatives

RabbitMQ

Redis Streams

Decision

Kafka

Reason

Redirect requests should never wait for analytics.

Kafka decouples

Redirect

Analytics

AI

Notifications

Each consumer can evolve independently.

Kafka also provides replay capability.

---

# ADR-007

## Why Snowflake IDs?

Alternatives

UUID

Random Strings

Auto Increment

Decision

Snowflake

Reason

Distributed

Ordered

No central coordination

Fast generation

Excellent for URL shortening.

---

# ADR-008

## Why Base62?

Reason

Produces

Short URLs

Human readable

URL safe

Smaller than hexadecimal.

---

# ADR-009

## Why Microservices?

Alternatives

Monolith

Decision

Microservices

Reason

Independent scaling

Independent deployment

Independent ownership

Separate AI service

Better system design demonstration.

---

# ADR-010

## Why REST?

Alternatives

GraphQL

gRPC

Decision

REST

Reason

Simple

Universally understood

Swagger support

Excellent portfolio visibility.

Future roadmap

gRPC internally.

---

# ADR-011

## Why Docker?

Reason

Consistent development

Simple deployment

Easy onboarding

Portable

Reproducible.

---

# ADR-012

## Why OpenTelemetry?

Reason

Distributed tracing.

A request should be traceable across

Gateway

↓

URL

↓

Redis

↓

PostgreSQL

↓

Kafka

↓

Analytics

↓

AI

Essential for debugging distributed systems.

---

# ADR-013

## Why Prometheus + Grafana?

Reason

Industry standard.

Allows

Latency monitoring

Error monitoring

Infrastructure dashboards

AI metrics

Business metrics

---

# ADR-014

## Why an Independent AI Service?

Reason

Separate scaling

Different dependencies

Model retraining

Python ecosystem

GPU compatibility

Independent deployment.

---

# ADR-015

## Why Feature Engineering?

Reason

Raw clicks provide poor predictive performance.

Engineered features improve

Forecast accuracy

Generalization

Explainability

---

# ADR-016

## Why Multiple ML Models?

Reason

Never assume a single algorithm is best.

Benchmark

Random Forest

XGBoost

Prophet

Automatically select the best model.

---

# ADR-017

## Why Version Models?

Reason

Rollback

Reproducibility

Auditability

Comparison

Production ML systems never overwrite models.

---

# ADR-018

## Why Background Workers?

Reason

Long-running operations should never block user requests.

Examples

Analytics aggregation

Prediction refresh

Model retraining

Cleanup

---

# ADR-019

## Why Layered Architecture?

Reason

Improves

Testing

Maintainability

Dependency management

Mocking

Extensibility

Business logic remains isolated.

---

# ADR-020

## Why Repository Pattern?

Reason

Business logic becomes independent of database implementation.

Allows

Mock repositories

Better testing

Future database replacement

Cleaner architecture.

---

# Future Architecture

Potential v2

- Kubernetes
- Helm
- gRPC
- Redis Cluster
- ClickHouse
- TimescaleDB
- MLflow
- Ray
- ONNX Runtime
- Grafana Loki
- Tempo
- OAuth
- CDN
- GraphQL
- WebSockets

The current architecture intentionally leaves room for these improvements without requiring major redesign.