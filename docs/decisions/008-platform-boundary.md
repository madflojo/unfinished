---
id: DEC-008
title: "Run Unfinished locally and keep coordination optional"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
approved-snapshots:
  architecture/approved/independent.calm.json: "253c2e2ac703b94c51ab6b434e5ba71c76051fd89392ab2e6f8a49900f92c17a"
  architecture/approved/coordinator.calm.json: "b7da39b3992eeb3581b6fb3524e0010f716aa91128a788a0631787f0893ae1ad"
---

# DEC-008 — Run Unfinished locally and keep coordination optional

## Context

A coding session needs to check its own pull requests (PRs). A coordinator needs to check work across sessions. Both must be able to inspect saved work when GitHub is unavailable. If the coordinator stops, individual callers must still be able to refresh their own PRs.

[PRD 001](../prds/001-unfinished.md#fr-005) defines the scope of each check. [DEC-004](004-embedded-registry.md) establishes a local registry. The [platform proposal](../proposals/architecture/platform.md) compares where coordination can occur.

## Options considered

| Option | Key benefit | Key tradeoff or constraint | Disposition |
| --- | --- | --- | --- |
| [A. Independent callers](../proposals/architecture/platform.md#option-a) | Each caller can inspect or refresh work independently. | Overlapping checks can repeat GitHub requests. | Accepted baseline |
| [B. External coordinator](../proposals/architecture/platform.md#option-b) | One caller can refresh work across sessions. | Saved results age if nobody runs a check. | Accepted as optional with A |
| [C. Shared service](../proposals/architecture/platform.md#option-c) | Clients on different machines can share one registry. | Requires service operation, authentication and offline recovery. | Deferred |

## Decision

Unfinished runs on the caller’s machine. An authorized caller can check one PR, a repository, a session, an objective or all active PRs. An external coordinator can use the same commands. If the coordinator stops, every other caller retains independent access.

```mermaid
flowchart TB
    accTitle: Local callers and the GitHub boundary
    accDescr: An optional coordinator, a coding session and a maintainer can each invoke Unfinished. Only Unfinished reads GitHub for these checks. It shares local state across invocations.
    coord[Optional coordinator] -.->|Contact directly| agent[Coding session]
    coord -->|Check all sessions| app
    agent -->|Register or check| app
    person[Maintainer] -->|Inspect or accept| app
    app[Local Unfinished CLI] -->|Read and update| db[(Local registry)]
    app -->|Read via HTTPS| github[GitHub API]
```

Solid arrows show requests. The dotted arrow shows contact outside Unfinished.

- GitHub supplies PR state through read-only API requests.
- Unfinished stores registrations, objectives, observations, changes and acknowledgments in the local registry. Offline inspection reads those records without contacting GitHub.
- Callers decide when to check, who acts and how to contact a session. A coordinator must verify recipient access before sharing private details. A session ID grants no authority.

For example, a coordinator can forward a failed build to the original session. Forwarding leaves the finding pending. When the session accepts it, the failure stays visible until a check verifies that it has cleared.

## Consequences

| Consequence | Affected scope or artifact | Follow-up | Owner |
| --- | --- | --- | --- |
| Independent checks can duplicate reads. | GitHub request budget | Compare requests and elapsed time for overlapping and combined checks. | Maintainer |
| A coordinator can stop or lose access. | Availability and coverage | Stop the coordinator. Verify offline inspection, independent refresh and visible gaps. | Maintainer |
| Callers share acceptance within one registry. | [DEC-002](002-global-acknowledgment.md) | Accept a change from one session. Verify that another sees the acceptance and the unresolved PR state. | Maintainer |
| Unfinished has no internal scheduler or session launcher. | External coordination | Verify the recipient and decide when to retry or intervene. | Coordinator operator |

## Affected architecture state

| Level | Current CALM state | Approved target or transition | Evidence needed before marking current |
| --- | --- | --- | --- |
| 1. Platform | No observed deployment | Approved [independent callers](../../architecture/approved/independent.calm.json) with [optional coordination](../../architecture/approved/coordinator.calm.json) based on revision `ba9aa6b`. | Identify the build and environment. Observe independent checks with and without the coordinator. |
| 2. Service and deployment | [Embedded registry](../../architecture/approved/embedded.calm.json) approved by DEC-004. Runtime unverified. | Unchanged | Verify concurrent local processes and offline recovery on supported targets. |

## Disposition

- **Outcome** — Accepted for version one. Independent callers share a local registry. External coordination is optional. The shared service is deferred.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — On 2026-12-19, the project owner approved the proposal at revision `de2a7e6`. The owner’s rename to Unfinished changed only the system name and its identifier. The digests cover the renamed models. The platform workload comparison remains open.
- **Revisit when** — Users need a registry across machines or overlapping checks exhaust the request budget.
- **Supersedes** — None.

## Related artifacts

### Requirements and proposals

- [PRD 001](../prds/001-unfinished.md#scope) defines the product boundary.
- [DEC-004](004-embedded-registry.md) defines how local processes share the registry.
- [ARCH-PROP-003](../proposals/architecture/platform.md#options-at-a-glance) shows all three alternatives.

### Implementation and verification

- [DEC-003](003-github-access.md) defines direct GitHub access.
- [Platform verification plan](../proposals/architecture/platform.md#verification-and-tradeoffs) lists the outstanding checks.
