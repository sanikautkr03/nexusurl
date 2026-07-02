# Contributing

NexusURL follows the engineering standards in `prompts/` and the canonical decisions in `docs/adr/`.

## Development Flow

1. Keep changes scoped to one implementation phase.
2. Run formatting, linting, tests, and Docker validation before review.
3. Update ADRs or contracts when architectural behavior changes.
4. Use Conventional Commits for all commit messages.

## Quality Bar

Changes should preserve service boundaries, dependency injection, structured errors, observability, and testability.
