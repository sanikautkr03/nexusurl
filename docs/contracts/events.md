# NexusURL Event Contracts

## Envelope

All Kafka messages must use this envelope:

```json
{
  "event_id": "uuid",
  "event_type": "domain.event",
  "version": 1,
  "timestamp": "2026-07-02T00:00:00Z",
  "trace_id": "uuid",
  "correlation_id": "uuid",
  "producer": "service-name",
  "idempotency_key": "stable-key",
  "payload": {}
}
```

## Topics

| Topic | Producer | Consumers | Purpose |
| --- | --- | --- | --- |
| `click-events` | Redirect Service | Analytics Service | Asynchronous redirect analytics ingestion |
| `url-created` | URL Service | Analytics Service, Notification Worker | URL lifecycle projection and notifications |
| `url-updated` | URL Service | Analytics Service, Redirect Service | Cache invalidation and projections |
| `url-deleted` | URL Service | Analytics Service, Redirect Service | Cache invalidation and projections |
| `prediction-ready` | AI Service | Analytics Service, Notification Worker | New prediction availability |
| `traffic-alert` | AI Service, Analytics Service | Notification Worker | Anomaly and abuse alerts |
| `notifications` | Auth, URL, Analytics, AI | Notification Worker | Email and user-facing notifications |
| `dead-letter-events` | All consumers | Operators | Failed event diagnostics |

## Idempotency

Consumers must persist processed `event_id` values or deterministic `idempotency_key` values before applying non-repeatable side effects.

