---
id: DEC-009
title: "Evaluate changes in a short registry transaction"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-20
approved-snapshot-sha256: "09cdadbb5bda2c850e24f2e2771543d4cc0ec5153eb590227380f19a84408a27"
---

# DEC-009 — Evaluate changes in a short registry transaction

## Context

While one process waits for GitHub, another can accept a failed check or clear a registration. The refresh must preserve the acceptance. If the registration was cleared, the refresh must discard the old response. Both [interfaces](007-cli-and-terminal.md) need the same result.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| [A. Transaction callback](../proposals/architecture/components.md#option-a) | Evaluate against current records under one lock. | Expensive rules delay other writers. | Accepted |
| [B. Change planner](../proposals/architecture/components.md#option-b) | Move evaluation outside the lock. | Check every dependency and recompute stale plans. | Set aside |

## Prototype evidence

In the [controlled SQLite trial](../proposals/architecture/components.md#prototype-evidence), both options preserved 300 acceptances and discarded 300 responses for replaced registrations. A made 2,700 simulated rule calls. B made 3,300. The fixed schedule tested single-row correctness. It provides no latency comparison.

## Decision

Use A. The application reconciles changes against one consistent view without maintaining a separate list of version dependencies for each plan.

1. Select active PRs. Fetch and normalize GitHub evidence outside the write transaction.
2. Open a short transaction for one PR and its affected objective. Read the current records. Recheck the registration generation, scope and evidence revision.
3. Discard evidence for a cleared registration. For superseded evidence, release the lock before retrying within budget. Report a gap if the check cannot finish.
4. Apply deterministic rules to current state. Preserve acknowledgments. Commit the observation and related changes together. An incomplete read preserves the last complete observation and pending work.
5. Release the lock before reporting results. Verify an uncertain commit against durable state before retrying.

An explicit [batch acknowledgment](../prds/001-unfinished.md#fr-031) uses one transaction for the whole set. [Objective replacement](001-objective-updates.md) still requires an exclusive lock and a stale-input check.

## Consequences

| Consequence | Scope | Verification | Owner |
| --- | --- | --- | --- |
| A slow callback can block other writers. | Shared registry | Measure lock duration and acknowledgment latency with large objectives and concurrent processes. | Maintainer |
| Progress can outlive a request. | CLI and TUI | Keep network calls, rendering and waits for input outside the callback. Cancel during a delayed fetch and verify no late frames or stale writes. | Maintainer |
| Rules must work independently of the UI. | Domain logic | Run the same evidence through both interfaces and compare IDs, gaps and durable state under [NFR-007](../prds/001-unfinished.md#nfr-007). | Maintainer |

## Affected architecture state

The [approved Level 3 model](../../architecture/approved/transaction.calm.json) expands the application in [DEC-004](004-embedded-registry.md). Levels 1 and 2 stay unchanged. No deployed implementation has been observed. Verify the [failure and recovery cases](../proposals/architecture/components.md#failure-and-recovery) on each supported platform before claiming conformance.

## Disposition

- **Outcome** — Accepted for version one.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The project owner selected A on 2026-12-20. The model matches the candidate at revision `2ae5ac2`.
- **Revisit when** — Measurements attribute excessive writer delays to rule evaluation and B passes the same integrity checks with bounded retries.
- **Supersedes** — None.
