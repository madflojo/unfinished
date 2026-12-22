---
id: ARCH-PROP-003
title: "Independent and coordinated checks across sessions"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-003 — Independent and coordinated checks across sessions

## Outcome

[DEC-008](../../decisions/008-platform-boundary.md) approves independent local callers (A) and optional external coordination (B). The owner deferred a shared service (C). A and B use the same local registry, so a session can check its work when the coordinator stops.

## Requirements and constraints

[PRD 001](../../prds/001-unfinished.md#scope) requires individual and combined checks, offline inspection and no dependency on a session platform. [DEC-002](../../decisions/002-global-acknowledgment.md) shares acceptance within one registry. [DEC-003](../../decisions/003-github-access.md) requires direct GitHub reads. [DEC-004](../../decisions/004-embedded-registry.md) requires direct access to an embedded registry.

## Baseline

There is no observed deployment. In the [original workflow](../../prds/001-unfinished.md#problem-statement), a coordinator has to rediscover the relevant PRs before checking GitHub.

```mermaid
flowchart LR
    accTitle: Finding pull requests without Unfinished
    accDescr: The coordinator searches conversations for pull request references and checks GitHub for current status.
    coordinator[Coordinator] -->|Find PRs| history[Session conversations]
    coordinator -->|Check status| github[GitHub]
```

The Level 1 models show who requests checks. The [Level 2 model](../../../architecture/approved/embedded.calm.json) shows where Unfinished stores the results.

## Options at a glance

| Option | Who initiates routine checks? | If the coordinator stops | Decision impact |
| --- | --- | --- | --- |
| [A. Independent callers](#option-a) | Any person or agent | Every caller can still check its own work. | Fits the approved decisions. |
| [B. External coordinator](#option-b) | A designated external session checks across sessions. | Combined updates stop until another caller requests them. Individual checks remain available. | Fits as a usage pattern of A. |
| [C. Shared service](#option-c) | Clients submit requests to a service that owns shared state. | Clients can still request checks if the service is reachable. | Changes the trust and deployment boundaries. |

## Option A

[Independent caller model](../../../architecture/approved/independent.calm.json)

![A maintainer and a coding session can each invoke Unfinished to check GitHub and share one local registry.](../../assets/alternatives/independent.png)

[Mermaid source](../../assets/alternatives/independent.mmd)

A session registers a PR. Later, any caller with access to the same registry can request status for a session, objective or the entire registry. Unfinished returns evidence and coverage gaps. The caller decides whether to act or contact someone else.

This is the simplest path for one person or a few sessions. Simultaneous requests can repeat GitHub reads. If a host limits requests, show deferred items and preserve the last complete observations. Each caller decides when to try again.

## Option B

[Coordinator model](../../../architecture/approved/coordinator.calm.json)

![An external coordinator checks all sessions and can contact a coding session directly. The session can still inspect or refresh its own work.](../../assets/alternatives/coordinator.png)

[Mermaid source](../../assets/alternatives/coordinator.mmd)

An external coordinator requests one combined check. It reads structured results and decides whether to contact a session. The session can inspect saved facts offline or request a scoped refresh. Forwarding a finding never accepts it. The coordinator locates sessions and verifies recipient access before sharing private details. The model shows only interactions with Unfinished. Contact between callers occurs outside that boundary.

This workflow can reduce duplicate reads when many sessions share a registry. It cannot guarantee that anyone runs the next check. If the coordinator stops, callers see the last successful check time and can refresh independently. No coordinator has special privileges in Unfinished.

## Option C

[Shared service model](../../../architecture/candidates/service.calm.json)

![Clients on separate machines send requests to a service that reads GitHub and owns the shared registry.](../../assets/alternatives/service.png)

[Mermaid source](../../assets/alternatives/service.mmd)

A service accepts requests from multiple machines, checks GitHub and commits shared state before replying. Clients would need authentication and explicit rules for who can read or acknowledge each item. During an outage, clients lose access to the shared registry. Offline inspection would require a local copy and reconciliation rules.

This choice could support cross-machine coordination. It conflicts with direct local registry access and adds an operator, credentials and a network failure mode. Defer it unless cross-machine sharing becomes a requirement.

## Affected architecture levels

| Level | A and B | C |
| --- | --- | --- |
| 1. Platform | Unfinished supplies evidence. External callers own coordination. | A service owns evidence for several clients and enforces access. |
| 2. Service and deployment | Existing local processes and embedded registry | Network service, shared persistence and offline recovery design |
| 3. Implementation | Same operations through the CLI and interactive terminal | Additional client protocol, identity checks and synchronization |

## Verification and tradeoffs

The maintainer should compare A and B with the same set of [several thousand active PRs](../../prds/001-unfinished.md#nfr-001). The team has yet to compare independent and coordinated checks. C would need a new proposal before implementation.

| Concern | A and B | Additional cost for C |
| --- | --- | --- |
| Performance | Compare request counts and elapsed time for overlapping scopes and a combined check. | Measure network latency and service contention. |
| Availability | Stop the coordinator. Verify independent status and offline inspection. | Test loss of service and local copy freshness. |
| Recovery | Interrupt a check. Separately, interrupt output after commit. Recover IDs from [history](../../prds/001-unfinished.md#fr-046) before retrying acknowledgment. Verify no duplicate acceptance or lost work. | Reconcile local and remote changes after disconnection. |
| Observability | Confirm users can distinguish stale results, denied reads and deferred items. | Distinguish service failure from GitHub failure. |
| Maintainability | Run the same scoped cases with and without a coordinator. | Maintain compatible clients and service versions. |
| Security | Isolate credentials by host. Treat PR text as data. Never derive commands or permissions from it. | Authorize each client and protect shared data across users. |

## Transition and rollback

A and B use the same registry. To try B, a coordinator can run a combined check on a disposable registry. If it fails, resume individual checks against the same records. Verify pending IDs and acknowledgments before and after the switch. No data migration is required. C would need a separate migration and rollback plan.

## Remaining checks

The [language](../../decisions/006-implementation-language.md), [database engine](../../decisions/005-registry-engine.md) and [interface libraries](../../decisions/007-cli-and-terminal.md) are separate Level 3 decisions. Revisit C if users need one registry across machines.

Before the CLI contract becomes final, the maintainer must verify that a coordinator can identify incomplete work from structured output alone. The project owner should compare the [triage exercise](../../prds/001-unfinished.md#usability-evaluation) with and without a coordinator before adopting that workflow.
