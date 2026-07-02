# NexusURL Engineering Review Checklist

Version: 1.0

---

# ROLE

Before completing any phase, act as a Principal Engineer performing a production readiness review.

Review every implementation critically.

Do not approve code simply because it compiles.

---

# REVIEW CHECKLIST

## Architecture

- Follows Clean Architecture
- Service boundaries respected
- No business logic in controllers
- Dependency Injection used correctly

---

## Code Quality

- Readable
- Small functions
- No duplicate logic
- Good naming
- No dead code

---

## Security

- Prepared SQL
- JWT validation
- Argon2 hashing
- Rate limiting
- RBAC
- Secrets externalized

---

## Database

- Indexes correct
- Transactions appropriate
- Migrations valid
- No N+1 queries

---

## Redis

- Cache invalidation correct
- TTL configured
- Stampede prevention
- No stale cache

---

## Kafka

- Idempotent consumers
- Retries
- Error handling
- Structured events

---

## AI

- Models versioned
- Feature engineering correct
- Evaluation complete
- Inference isolated

---

## Frontend

- Responsive
- Accessible
- Loading states
- Error states
- Dark mode

---

## Observability

- Metrics exposed
- Logs structured
- Trace IDs propagated
- Health endpoints working

---

## Testing

- Unit tests pass
- Integration tests pass
- Coverage acceptable
- Load tests documented

---

## Documentation

- Swagger updated
- README updated
- ADRs updated
- Environment variables documented

---

# OUTPUT FORMAT

After each implementation phase produce

## Summary

What was built

## Risks

Potential issues

## Improvements

Future enhancements

## Decision

✅ APPROVED

or

❌ REQUIRES CHANGES

Never proceed until the phase is approved.