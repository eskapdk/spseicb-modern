# ADR 0001 — Generated proto code lives in a shared module

**Status:** Accepted
**Date:** 2026-07-27
**Affects:** `proto/`, every service that speaks gRPC, constitution §1.4

## Context

Task 4 generated the Go stubs for `proto/auth/auth.proto` into
`services/auth-service/internal/handler/grpc/pb/`, and tasks 5 and 6 both
instructed the gateway to import that package:

```go
// services/gateway/cmd/main.go — as written in the plan
import "github.com/eskapdk/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
```

That import can never compile. Go enforces that a package under `internal/` is
importable only by code rooted at the parent of that `internal/` directory —
here, `services/auth-service/`. The gateway is a different module in a different
directory tree, so the compiler rejects it outright.

The contradiction was invisible because no snippet in the plans was ever built.

Two properties are in tension:

1. gRPC stubs are a **contract between services**, so more than one module must
   import them.
2. Clean Architecture puts handler-adjacent code inside the service, and
   `internal/` is the idiomatic way to keep a service's guts private.

Property 1 wins: a contract that only one side can import is not a contract.

## Decision

Generated Go code lives in a dedicated shared module, **not** inside any
service:

```text
proto/
├── go.mod              # module github.com/eskapdk/spseicb-modern/proto
├── auth/auth.proto     # the contract (unchanged location, per constitution §1.4)
└── gen/auth/           # generated stubs — never edited by hand
```

- `option go_package` in each `.proto` points at `.../proto/gen/<package>`.
- `scripts/proto-gen.sh` (`make proto-gen`) writes only into `proto/gen/`.
- Services depend on it through their `go.mod` with a `replace` directive to
  `../../proto`, so builds work both in the Go workspace and inside a Docker
  image, where `go.work` is absent.

This also matches the Docker layout that task 8 already assumed: its builder
stage copies `pkg/` and `proto/` into the image alongside a single service.

## Consequences

**Positive**

- The gateway and every future service import identical, single-sourced stubs.
- Regeneration is one command and cannot silently diverge per service; CI fails
  the build if `proto/gen/` drifts from the `.proto` files.
- A service's `internal/` stays genuinely private, as intended.

**Negative**

- One more Go module to keep tidy (`make tidy` covers it).
- The generated package sits outside the service that owns the domain, so the
  Clean Architecture tree in the constitution no longer tells the whole story
  for gRPC handlers. The handler itself still lives in the service; only the
  wire types moved.

**Follow-up**

Every new gRPC service must generate into `proto/gen/` — this is a rule, so it
belongs in the constitution. Constitution §1.4 currently governs only where
`.proto` files live and forbids hand-editing generated code. Proposed amendment,
to be raised as its own PR under the Amendments process (2 approvals required):

> - Generated Go code lives in the shared `proto/` module under `proto/gen/`,
>   never inside a service's `internal/` tree — a service-local package cannot
>   be imported across module boundaries.

## Alternatives considered

| Alternative | Rejected because |
|---|---|
| Generate into `pkg/` | `pkg/` is infrastructure (logger, response, database). Service contracts are not infrastructure, and constitution §12.1 explicitly excludes domain-specific content. |
| Generate a copy per service | Two sources of truth for one contract; they drift the moment one side regenerates. |
| Move stubs out of `internal/` but keep them in auth-service | Makes the gateway depend on the auth service's module for the lelang contract too, inverting ownership as services are added. |
