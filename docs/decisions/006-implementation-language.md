---
id: DEC-006
title: "Implement Unfinished in Go"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
---

# DEC-006 — Implement Unfinished in Go

## Decision

Implement Unfinished in Go. The maintainer will evaluate SQLite through `modernc.org/sqlite` under [DEC-005](005-registry-engine.md). Final database adoption still requires the [DEC-004 checks](004-embedded-registry.md#consequences).

## Context

The project owner expects coding agents to write much of the implementation. The owner has more experience with Go than Rust. That makes Go easier for the owner to review and maintain.

## Options considered

| Pairing | Benefit | Tradeoff | Disposition |
| --- | --- | --- | --- |
| Go with modernc SQLite | The owner can review changes in a familiar language. The scratch build worked with CGO disabled. | The packaged driver still needs validation on each supported target. | Selected |
| Rust with Turso | The project would give the owner practical Rust experience. The prototype handled competing writes well. | Reviews would require more time to learn Rust. The tested multiprocess mode was experimental. | Set aside |

In the [four-writer test](005-registry-engine.md#timings), the median elapsed time was 9.68 ms for Turso and 11.74 ms for SQLite. Both allowed a second process to write while the first held an idle connection. The test changed both the language and the engine, so the timings cannot isolate either effect.

## Consequences

The [embedded registry boundary](004-embedded-registry.md) stays the same. The maintainer must test the Go build and its dependencies on the [supported platforms](../prds/001-unfinished.md#fr-049). The [design and architecture checks](../prds/001-unfinished.md#design-and-architecture-checks) still apply to the CLI, terminal interface and GitHub client. This decision leaves those library choices open.

## Disposition

The project owner chose Go on 2026-12-19. This resolves the language question in DEC-005. If SQLite fails validation, revisit the engine decision first. Revisit Go if a required platform or capability proves impractical with the Go toolchain.
