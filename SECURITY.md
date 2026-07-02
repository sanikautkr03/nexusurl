# Security Policy

NexusURL treats authentication, authorization, secrets, and redirect safety as production-critical concerns.

## Reporting

Report suspected vulnerabilities privately to the project maintainers. Do not open public issues for exploitable findings.

## Baseline Requirements

- No secrets in Git.
- Passwords and API keys stored only as hashes.
- JWT and refresh-token behavior covered by tests.
- SQL access through prepared, context-aware queries.
- Redis-backed rate limiting for public and authenticated surfaces.
- Traceable structured logs without sensitive values.
