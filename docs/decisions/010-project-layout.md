---
id: DEC-010
title: "Keep the executable at the root and reusable packages under pkg"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-20
---

# DEC-010 — Keep the executable at the root and reusable packages under pkg

## Decision

Use [A.2](../proposals/architecture/project-layout.md#option-a2). Keep one Go module with `main.go` at the root. Group importable packages under `pkg/`. Other Go programs can reuse these packages even before a specific external consumer exists.

## Context

The CLI and terminal browser share [application operations](009-transaction-boundary.md). The owner also wants a Go caller to use a package independently of the executable. A root command keeps the installation path short. The directory chosen for supporting packages determines whether Go permits external imports.

## Options considered

| Layout | Benefit | Tradeoff | Outcome |
| --- | --- | --- | --- |
| [A.1](../proposals/architecture/project-layout.md#option-a1) | Short install path | `internal/` restricts reuse outside the parent tree. | Rejected |
| [A.2](../proposals/architecture/project-layout.md#option-a2) | Short install path and reusable packages | External callers can depend on evolving APIs. | Accepted |
| [Flat A.2](../proposals/architecture/project-layout.md#variant-with-top-level-packages) | Shorter imports | Adds a root directory per package. | Set aside |
| [C](../proposals/architecture/project-layout.md#option-c) | Leaves room for a library at the root | Adds a command path to source installation. | Deferred |

## Consequences

| Scope | Effect | Maintainer check |
| --- | --- | --- |
| Package reuse | Exported Go APIs may evolve unless explicitly designated stable. | Compile an external consumer and document supported entry points. |
| Installation | The root module builds the executable. | Verify the installed name on each supported platform. |
| CLI compatibility | The [CLI compatibility rule](../prds/001-unfinished.md#p-006) still applies. | Replay supported client fixtures when packages change. |

The [component model](../../architecture/approved/transaction.calm.json) retains its existing responsibilities and transaction boundaries. This record settles source layout only. The [package specification](../specs/implementation/project-layout.md) and individual Go contracts remain drafts.

## Disposition

- **Outcome** — Accepted for the initial project layout.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — On 2026-12-20 the owner approved the proposal after reviewing revision `6ef9847` and requested the A.1 and A.2 labels for the two root variants. A.2 was previously labeled B.
- **Revisit when** — A root library or additional executables change the installation requirements.
- **Supersedes** — None.
