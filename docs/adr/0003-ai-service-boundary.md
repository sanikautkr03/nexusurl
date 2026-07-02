# ADR-0003: AI Service Boundary

## Status

Accepted

## Context

Some specifications describe the AI service as a Kafka consumer, while the later implementation guide says the AI service should not consume Kafka directly in v1.

## Decision

NexusURL v1 keeps the AI service isolated behind REST APIs and its own PostgreSQL-owned persistence. The Analytics Service consumes raw click events and materializes analytics data. The AI Service trains and predicts from persisted analytics datasets, not from raw redirect Kafka events.

## Consequences

The redirect path remains protected from ML workload spikes, AI retraining can be scheduled independently, and future Kafka or feature-store integration remains possible without changing v1 redirect semantics.

