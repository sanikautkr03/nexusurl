# NexusURL Coding Standards

Version: 1.0

---

# PURPOSE

This document defines the coding conventions for every language, service, and component in NexusURL.

The objective is to produce a repository that resembles production software developed by experienced engineers.

---

# GENERAL PRINCIPLES

Prioritize:

- Readability
- Maintainability
- Simplicity
- Explicitness
- Performance
- Testability

Avoid:

- Clever code
- Deep nesting
- Long functions
- Duplicate logic
- Hidden dependencies
- Magic values

---

# SOLID

Every class/service/package should follow SOLID.

Single Responsibility

One reason to change.

Open Closed

Extend without modifying.

Liskov

Interfaces remain substitutable.

Interface Segregation

Small interfaces.

Dependency Inversion

Depend on abstractions.

---

# CLEAN CODE

Functions should

- do one thing
- have descriptive names
- return early
- avoid nested if statements
- receive minimal parameters

Target

20-40 lines

Maximum

100 lines

---

# FILE SIZE

Target

250-350 lines

Maximum

500 lines

Split files when necessary.

---

# PACKAGE DESIGN

Each package owns one responsibility.

Example

```
auth

url

analytics

cache

database

logger
```

Never mix domains.

---

# NAMING

Go

Struct

PascalCase

Interface

PascalCase

Function

camelCase

Package

lowercase

Database

snake_case

Constants

UPPER_CASE

---

# COMMENTS

Every exported function

Must include GoDoc.

Example

```go
// CreateURL creates a new shortened URL after validating
// alias uniqueness and ownership.
```

Comment WHY.

Not WHAT.

---

# ERROR HANDLING

Always return wrapped errors.

Never panic except during startup.

Never ignore errors.

Every error should include context.

---

# LOGGING

Structured JSON.

Never

fmt.Println()

Never

log.Println()

Always

Zap

Include

TraceID

RequestID

Latency

Status

---

# CONFIGURATION

Everything

Must come from

.env

Never hardcode

Ports

Secrets

Timeouts

URLs

Keys

---

# TESTABILITY

Every service

Must depend on interfaces.

Never instantiate dependencies inside business logic.

Dependency Injection only.

---

# PERFORMANCE

Prefer

Prepared Statements

Connection Pooling

Batch Inserts

Redis Cache

Worker Pools

Avoid

N+1 Queries

Global Locks

Blocking Operations

---

# SECURITY

Passwords

Argon2

Prepared SQL

RBAC

JWT

Rate Limiting

Secrets

Never committed

---

# DOCUMENTATION

Every endpoint

Swagger

Every package

README (if needed)

Every architectural decision

ADR

---

# DEFINITION OF DONE

Code is complete only if

✓ Clean

✓ Tested

✓ Documented

✓ Linted

✓ Observable

✓ Production Ready