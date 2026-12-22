---
id: DEC-001
title: "Protect objective updates with an exclusive lock"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
---

# DEC-001 — Protect objective updates with an exclusive lock

## Decision

Unfinished keeps one current completion condition per objective. Callers can inspect that condition and the associated work items. They can add or remove individual associations and change which pull requests (PRs) are required without submitting the full list.

When a caller replaces the completion condition, Unfinished must check for conflicting edits.

1. Acquire an exclusive lock. If the lock times out, leave the saved state unchanged.
2. Compare the relevant saved state with the state the caller reviewed.
3. Write the replacement only if the two states match. On a mismatch, leave the condition unchanged and return the current condition and associated item IDs.
4. Release the lock before the caller reconciles any differences.

Callers can still make unrelated edits independently. The lock mechanism, timeout and representation of the reviewed state remain open.

## Context

Two sessions can contribute PRs to one objective. If each submits its own copy of the entire objective, the last write can erase the other session’s contribution. A lock serializes writes. Checking the reviewed state also prevents a later writer from replacing a newer condition with an outdated one.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| Replace the condition without checking the caller’s view | Simple writes | A stale request can overwrite a newer decision | Rejected |
| Keep a revision history | Callers can reconstruct past decisions | Adds retention and history management | Rejected for version one |
| Make conditions immutable | The original rule stays fixed | Changing the rule requires a new objective | Rejected |
| Keep one condition and lock the comparison and write | Preserves independent edits and exposes conflicts | Callers may need to refresh and retry | Selected |

## Consequences

| Consequence | Affected scope | Follow-up | Owner |
| --- | --- | --- | --- |
| Independent changes must survive concurrent calls | Membership and acknowledgment | Race two additions with an acknowledgment and repeat the requests | Maintainer |
| Locking alone cannot detect stale input | Condition updates | Submit two replacements based on the same prior state. Verify the second caller receives a conflict after the first commits | Maintainer |
| An interrupted writer must not block later work | Recovery | Interrupt before and after commit. Check for a complete condition and a successful subsequent update | Maintainer |

## Disposition

- **Outcome** — Accepted for version one. The decision covers update behavior and exclusive locking. The owner chose the [storage architecture](004-embedded-registry.md) later.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The project owner chose replacement with locking and independent item operations on 2026-12-19. PRD revisions `0458414` and `a41f0fb` capture those choices. Revision `6a8fc2d` limits configurable completion conditions to objectives.
- **Revisit when** — Multiple machines need to edit one registry, audit history becomes necessary or lock contention prevents timely updates.

## Related artifacts

- [PRD 001, FR-041](../prds/001-unfinished.md#fr-041) defines the replacement and conflict response.
- [FR-042](../prds/001-unfinished.md#fr-042) covers individual membership changes.
- [NFR-003](../prds/001-unfinished.md#nfr-003) defines recovery expectations.
