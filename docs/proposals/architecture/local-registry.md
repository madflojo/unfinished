---
id: ARCH-PROP-001
title: "Local registry for concurrent Unfinished commands"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-001 — Local registry for concurrent Unfinished commands

## Outcome

A coordinator checks thousands of pull requests (PRs). While GitHub responds, a maintainer acknowledges one failure and clears data for another repository. When the check finishes, both changes must survive.

The owner chose [an embedded transactional database](../../decisions/004-embedded-registry.md) for this workload. A short transaction can change one PR without rewriting unrelated history. Replacing a whole file remains a fallback if the embedded approach fails validation.

This Level 2 proposal compares how local processes share state. The [engine comparison](registry-engines.md) addresses Level 3.

## Requirements and constraints

| Source | Constraint |
| --- | --- |
| [Scope](../../prds/001-unfinished.md#fr-005) and [scale](../../prds/001-unfinished.md#nfr-001) | Select active PRs before remote reads. Account for every selected PR, including deferred work. |
| [DEC-001](../../decisions/001-objective-updates.md) | Lock an objective exclusively for condition replacement. Reject stale input. |
| [DEC-002](../../decisions/002-global-acknowledgment.md) | Share acceptance by change ID. Preserve the source state and unrelated changes. |
| [DEC-003](../../decisions/003-github-access.md) | Read GitHub APIs directly. Keep credential reuse from the GitHub CLI optional. |
| [Recovery](../../prds/001-unfinished.md#nfr-003) and [cleanup](../../prds/001-unfinished.md#fr-047) | Commit related changes together. Prevent an earlier read from restoring cleared history. |
| [Interfaces](../../prds/001-unfinished.md#nfr-007) | Plain output, structured output and the interactive terminal must apply the same rules. |

## Baseline

At local revision `1b9c792`, the tracked project contained the [approved PRD](../../prds/001-unfinished.md) and three decisions. No deployed implementation was available for comparison. This diagram shows the surrounding workflow described in the PRD.

```mermaid
flowchart LR
    accTitle: PR discovery before Unfinished
    agent[Coding session] -->|Open PR| github[GitHub]
    coordinator[Coordinator] -->|Find PRs| history[Session history]
    coordinator -->|Read status| github
```

### Affected architecture levels

Both candidate models combine levels 1 and 2. Neither represents a deployed system.

| Level | Proposed responsibility |
| --- | --- |
| Platform | People and agents invoke Unfinished. Callers retain responsibility for coordination. GitHub supplies PR facts. |
| Service and deployment | Each invocation runs locally and accesses one shared registry. Neither option needs a scheduler or a database service. |
| Implementation | A later specification must define the storage interface, record layout, lock lifecycle and migration rules. |

## Options at a glance

| Option | Unit of update | Main tradeoff | CALM model |
| --- | --- | --- | --- |
| [A](#option-a) | Transaction over affected records | Local updates can stay small. The engine and driver must work across supported targets. | [Embedded database](../../../architecture/approved/embedded.calm.json) |
| [B](#option-b) | Replacement of the entire registry file | One file is simple to inspect. Every write must preserve all unrelated records. | [File snapshot](../../../architecture/candidates/snapshot.calm.json) |

## Option A

Use an embedded database such as SQLite. Each process opens the local registry. A short transaction publishes each complete PR observation with its changes. A separate transaction can acknowledge selected IDs while a check waits for GitHub.

![Each process reads GitHub and commits a transaction to the local database.](../../assets/alternatives/embedded.png)

[Mermaid source](../../assets/alternatives/embedded.mmd)

1. Read the selected PR identity, its evidence revision and its registration generation.
2. Fetch the PR outside the write transaction.
3. Start a transaction and compare those identifiers with current records.
4. Discard a result for a cleared registration. If the evidence revision changed, release the lock before retrying. Retry only within scope and budget. Otherwise report the gap.
5. Apply the comparison to current records under [DEC-009](../../decisions/009-transaction-boundary.md). An acknowledgment alone does not invalidate the evidence. Preserve it.
6. Commit before reporting success. A confirmed rollback preserves the prior committed records. If the outcome is uncertain, report the error and verify durable state before retrying. Stop if verification fails.

This option fits independent PR updates and atomic cleanup of a whole objective. A single writer can still delay other commands. Measure lock waits during large cleanups and concurrent checks. Test database recovery and file permissions on every supported target, including auxiliary files.

## Option B

Keep the same records in one versioned file. Use a separate, stable lock file so replacement cannot change the lock identity. A snapshot contains registry state. Command output remains transient.

![Each process locks and replaces the whole registry file after reading GitHub.](../../assets/alternatives/snapshot.png)

[Mermaid source](../../assets/alternatives/snapshot.mmd)

1. Read a consistent snapshot and select PRs. Fetch GitHub evidence without holding the writer lock.
2. Acquire the exclusive writer lock. Read the latest registry again.
3. Reject stale results using the same checks as option A. Apply valid changes to the latest state.
4. Write the replacement to a protected temporary file on the same filesystem.
5. Flush the file and replace the registry atomically. Complete the platform’s durability steps before releasing the lock and reporting success.
6. If replacement fails or its outcome is uncertain, release the lock and verify the registry before retrying. Stop if the committed state cannot be established.

This option can preserve the same invariants if every supported filesystem provides the required locking and replacement behavior. Even a single acknowledgment requires a full rewrite. Measure the cost with retained history and test interruptions during replacement.

## Shared contracts and failure recovery

The application owns selection, evidence comparison, objective evaluation and acknowledgment. The registry owns durable identities, observations, history, pending items and acknowledgments. Interface code only requests operations and presents results. Offline inspection reads the registry without contacting GitHub.

| Event | Required result in either option |
| --- | --- |
| Two callers observe the same change | Commit one occurrence. A stale comparison must never create a second ID. |
| An acknowledgment arrives during a check | Preserve acceptance for that ID. A later edit gets its own ID. A failed check stays visibly failed until verified resolution. |
| An objective condition changes during review | Under the exclusive lock, compare the reviewed state with the current state. Return the current condition and associated item IDs on a mismatch. Release the lock before reconciliation. A timeout makes no change. |
| Cleanup races with a fetch | Invalidate the registration generation during cleanup. Never reuse it after deletion. Discard earlier responses. Only a subsequent check that includes the item and verifies identity can reconnect a placeholder and establish a fresh baseline. |
| A signal is unavailable | Return verified facts with the gap and last successful check. Preserve the last complete observation and pending work. An incomplete read cannot establish merge readiness or end monitoring under [FR-006](../../prds/001-unfinished.md#fr-006). |
| A host reaches its rate limit | Report deferred PRs and known retry timing. Continue other hosts. Test rotating the starting PR across invocations to avoid repeatedly skipping the same items. |
| Output fails after commit | Return an error when possible. Recover through offline state and change history. Repeating an acknowledgment by ID is safe. |
| Cleanup becomes eligible | Recheck eligibility under the write lock. Remove the objective, linked PRs and history together under [FR-045](../../prds/001-unfinished.md#fr-045). |

## P.R.O.M.S. impact

Validate the embedded registry first. If the maintainer reconsiders file replacement, use the same synthetic inputs for both designs. The [engine trials](../../decisions/005-registry-engine.md#timings) measured embedded libraries. They did not compare the database against whole-file replacement.

| Concern | Difference to test | Acceptance check |
| --- | --- | --- |
| Performance | Transaction size versus file rewrite cost | Use [NFR-001](../../prds/001-unfinished.md#nfr-001) at several thousand PRs. Measure local time, bytes written and lock waits separately from GitHub delays. |
| Availability | Database contention versus whole-file locking | Stall one host. Verify offline reads and independent results within configured limits. |
| Resiliency | Transaction recovery versus replacement recovery | Interrupt writes before and after publication. Inspect state before retry. Verify zero lost committed changes and no duplicate IDs. |
| Observability | Engine errors versus filesystem errors | Distinguish contention, incomplete reads and uncertain writes in both output formats. Include safe recovery steps. |
| Maintainability | Driver packaging versus custom locking and recovery | Exercise the same cases through every interface. Test upgrades and supported operating systems with the proposed dependencies. |
| Security | Database side files versus temporary copies | Restrict all local files to the intended user. Inspect artifacts and diagnostics for test credentials and cleared content. |

On lock timeout, leave the registry unchanged. Release locks on every exit path. Check the registration generation before saving partial results or reporting details from an earlier fetch.

For both options, validate the destination host and account before sending credentials. Keep credentials out of the registry. Treat PR text as untrusted data under [NFR-006](../../prds/001-unfinished.md#nfr-006). A session ID grants no authority.

### Recovery tests before adoption

- Interrupt each candidate during publication. Reopen the registry before retrying and check for a complete old or new state under [NFR-003](../../prds/001-unfinished.md#nfr-003).
- Delete one target between preview and bulk acknowledgment. Verify that the entire request fails without accepting any other ID under [FR-031](../../prds/001-unfinished.md#fr-031).
- Interrupt cleanup and inspect recovered records, journals and temporary files. Reject any candidate that restores previously committed deletions.

## Transition and rollback

Use a disposable registry for each trial. Compare the recovered state against the same expected records. If either candidate loses work, restores cleared data or fails a supported target, stop that trial. Discard only its synthetic registry.

Before any release that stores user data, the maintainer must specify format compatibility, backup, restore and downgrade checks. Reject an unsupported format without modifying it. A later change of storage engine requires a verified migration and recovery procedure.

## When to reconsider

Revisit [DEC-004](../../decisions/004-embedded-registry.md) if embedded dependencies prevent a supported build or if the registry fails recovery tests. Consider file replacement only if it passes the same recovery and scale tests. Neither result would authorize a migration.

## Open questions and review

| Question | Owner and check | Needed by |
| --- | --- | --- |
| Does the embedded registry preserve state under races and interruption? | Maintainer. Race two checks, acknowledgment, cleanup and re-registration. Compare IDs and retained data after restart. | Final engine validation |
| Which builds and filesystems provide the required guarantees? | Maintainer. Test the embedded registry on the [distribution targets](../../prds/001-unfinished.md#fr-049). Measure the cost of local updates as history grows. | Final engine validation |
| Which signals still apply after GitHub reports a merge? | Project owner and maintainer. Compare terminal evidence with partial reads under [FR-022](../../prds/001-unfinished.md#fr-022) and [FR-050](../../prds/001-unfinished.md#fr-050). | GitHub contract |
| Which credentials, host capabilities and retry ordering can callers rely on? | Maintainer. Test isolated accounts, missing credentials, incomplete pages and repeated throttling with a fixed budget. | GitHub contract |
