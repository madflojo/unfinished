---
id: DEC-011
title: "Use one reader contract for all work item providers"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-20
---

# DEC-011 — Use one reader contract for all work item providers

## Decision

Adopt [option D](../proposals/architecture/work-item-reader.md#option-d). Each provider implements `source.Reader`. The same `Read` method accepts one reference and returns a concrete `source.Result` and an error. When the reader obtains evidence, the result carries a `source.WorkItem`. Keep provider configuration and API response types inside the adapter.

The owner selected the interface and the work item abstraction. The [field definitions and validation rules](../specs/implementation/source.md#package-class-and-method-interfaces) remain drafts. GitHub PRs remain the only supported kind in version one.

## Context

The [package layout](010-project-layout.md) lets other Go modules reuse providers. Callers need predictable results when some evidence is [unavailable](../prds/001-unfinished.md#fr-050). One contract lets every provider run the same tests and lets callers switch providers without changing the return type.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| [A](../proposals/architecture/work-item-reader.md#option-a) | Type parameters accommodate unrelated evidence. | The caller must select the correct type argument. | Deferred |
| [B](../proposals/architecture/work-item-reader.md#option-b) | Each kind can define its own operations. | Shared behavior must stay consistent across interfaces. | Deferred |
| [C](../proposals/architecture/work-item-reader.md#option-c) | One result carries arbitrary payloads. | Consumers must check the payload type at runtime. | Rejected |
| [D](../proposals/architecture/work-item-reader.md#option-d) | Every reader returns the same concrete type. | A new kind can require changes to the shared schema. | Selected |

## Prototype evidence

The [initial reader experiment](../proposals/architecture/work-item-reader.md#verification-and-rollback) passed the same fixtures through a fake and a GitHub adapter with simulated responses. That demonstrated substitution with a PR-only result. The owner chose consistency over the flexibility of separate types. The experiment did not establish the final work item schema.

## Consequences

| Consequence | Affected scope | Follow-up | Owner |
| --- | --- | --- | --- |
| The shared package owns the evidence contract. | `source` and provider subpackages | Run common fixtures on every adapter. | Maintainer |
| A new kind may need new data and rules. | `source`, `app` and `tracking` | Test the mapping before accepting that kind. Preserve gaps and verified exclusions. | Maintainer |

The [Level 3 model](../../architecture/approved/transaction.calm.json) retains its existing components and transaction boundary. The decision changes the Go contract only.

## Disposition

- **Outcome** — Accepted.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The owner selected D after reviewing `cae97bf` and requested a work item in place of the PR-only payload.
- **Revisit when** — A supported kind cannot represent its evidence without weakening the shared contract.
- **Supersedes** — None.

## Related artifacts

- [Work item reader](../specs/implementation/source.md)
- [GitHub adapter](../specs/implementation/github.md)
