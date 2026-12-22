---
id: DEC-013
title: "Test Go packages and the built executable together"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-22
---

# DEC-013 — Test Go packages and the built executable together

## Context

A package can apply an acknowledgment correctly while the terminal browser fails to save it. A fresh process can expose that failure. Unfinished needs [repeatable tests](../prds/001-unfinished.md#nfr-005) that verify [consistent results across interfaces](../prds/001-unfinished.md#nfr-007).

## Options considered

| Approach | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| [A. Inline Go tables](../proposals/architecture/testing-strategy.md#option-a) | Readers can compare inputs and expected results together. | Large responses obscure the cases. | Default for both layers |
| [B. Tables with fixture files](../proposals/architecture/testing-strategy.md#option-b) | Related tests can reuse large responses. | Readers must open the referenced files. | Use when the data is easier to review separately |

## Decision

Use one command, `make tests`, to run both layers. Fail the command if either layer fails or cannot run.

1. Keep package tests beside the code. Share reader checks across the mock and the GitHub adapter. Use real SQLite processes to test locking and recovery.
2. Run the built executable from `tests/acceptance/`. Exercise JSON, text and terminal behavior through public interfaces. Give each case an isolated registry and controlled GitHub responses.

Use named Go table cases for repeated checks. Give complex sequences their own test when that makes the steps clearer. A case needs no dedicated folder.

Cover success, failure and recovery. Keep ordinary tests, fuzz targets and benchmarks in [separate files](../specs/implementation/testing.md#test-file-names). Replay fuzz seeds during normal tests. Run active fuzzing with a time limit and measure representative workloads separately.

## Consequences

| Effect | Follow-up | Owner |
| --- | --- | --- |
| Both layers run on Linux and macOS in routine CI. | Verify terminal control, isolated HTTPS and process recovery on each runner. Report skipped tests. | Test maintainer |
| Windows is optional in routine CI. | Retain [Windows release verification](012-distribution.md). | Release maintainer |
| Each major package and the executable need fuzz and benchmark coverage. | Document what must hold for generated inputs and which workload each benchmark measures. | Package maintainer |

## Disposition

- **Outcome** — Accepted.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The owner approved the strategy after reviewing the table examples and file conventions. The production test suite has yet to run.
- **Revisit when** — The two layers miss recurring user-visible failures or cannot run reliably in isolation.
- **Supersedes** — None.

## Related artifacts

- [Testing strategy and alternatives](../proposals/architecture/testing-strategy.md)
- [Implementation and verification](../specs/implementation/testing.md#verification)
