# NexusURL API Guidelines

## Versioning

All public APIs use `/api/v1`.

## Response Envelope

Success responses:

```json
{
  "success": true,
  "data": {}
}
```

Error responses:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable message",
    "trace_id": "uuid"
  }
}
```

## Pagination

List endpoints accept:

- `page`
- `limit`
- `sort`
- `direction`
- `search`

Maximum `limit` is `100`.

## Idempotency

Mutating APIs that create resources must support an `Idempotency-Key` header. The key is scoped to the authenticated principal and request route.

