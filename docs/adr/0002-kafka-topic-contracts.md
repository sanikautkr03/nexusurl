# ADR-0002: Kafka Topic Names and Event Envelope

## Status

Accepted

## Context

The specifications use several overlapping topic names. Stable names are required before producers and consumers are implemented.

## Decision

NexusURL v1 uses these Kafka topics:

- `click-events`
- `url-created`
- `url-updated`
- `url-deleted`
- `prediction-ready`
- `traffic-alert`
- `notifications`
- `dead-letter-events`

Every event uses a versioned envelope:

```json
{
  "event_id": "uuid",
  "event_type": "click.recorded",
  "version": 1,
  "timestamp": "2026-07-02T00:00:00Z",
  "trace_id": "uuid",
  "correlation_id": "uuid",
  "producer": "redirect-service",
  "idempotency_key": "stable-event-key",
  "payload": {}
}
```

## Consequences

Consumers can be idempotent, events can evolve safely, and all cross-service async traffic can be traced.

