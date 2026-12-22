---
id: ARCH-PROP-004
title: "Where Unfinished evaluates changes"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-004 — Where Unfinished evaluates changes

## Outcome

The project owner selected [A](#option-a) in [DEC-009](../../decisions/009-transaction-boundary.md). The application reads current records and evaluates changes under a short write lock. GitHub requests and terminal rendering stay outside the transaction.

Consider a refresh of PR #42. An agent accepts a failed build while GitHub is returning a new review comment. The result must show the failed build as accepted and the comment as pending. If a maintainer clears that registration instead, the late response must leave the cleared data alone.

## Requirements and constraints

| Source | Constraint |
| --- | --- |
| [FR-005](../../prds/001-unfinished.md#fr-005) and [FR-027](../../prds/001-unfinished.md#fr-027) | Select active PRs before network access. Keep inspection offline. |
| [FR-002](../../prds/001-unfinished.md#fr-002) and [FR-031](../../prds/001-unfinished.md#fr-031) | Preserve the last complete observation. Accept only the supplied IDs. Reject an invalid batch as a unit. |
| [DEC-001](../../decisions/001-objective-updates.md) and [DEC-002](../../decisions/002-global-acknowledgment.md) | Lock condition replacement exclusively. Share acceptance across callers. Acknowledgment never fixes a failing build. |
| [DEC-003](../../decisions/003-github-access.md) and [DEC-004](../../decisions/004-embedded-registry.md) | Read GitHub directly. Release write locks before network calls or user input. |
| [DEC-007](../../decisions/007-cli-and-terminal.md) and [NFR-007](../../prds/001-unfinished.md#nfr-007) | Both interfaces invoke the same operations. Rules must run without a terminal, database or GitHub connection. |

## Current architecture

No running implementation has been observed. The approved design at revision `59600eb` places the CLI and the optional TUI in one Go executable. Separate invocations share an embedded registry. The arrows below show requests from one invocation.

```mermaid
flowchart LR
    accTitle: Approved local boundary
    accDescr: A caller invokes a local process that reads GitHub on demand and shares a local registry with other processes.
    C[Caller] --> U[Unfinished process]
    U -->|Read over HTTPS| G[GitHub]
    U -->|Local transactions| R[(Embedded registry)]
```

### Affected architecture levels

| Level | Approved design | Effect |
| --- | --- | --- |
| 1. Platform | [Independent callers](../../../architecture/approved/independent.calm.json) and [optional coordination](../../../architecture/approved/coordinator.calm.json) | Unchanged. Callers decide when to check and who acts under [DEC-008](../../decisions/008-platform-boundary.md). |
| 2. Service and deployment | [Embedded registry](../../../architecture/approved/embedded.calm.json) | Unchanged. Both options run in process. [Engine validation](../../decisions/005-registry-engine.md) remains open. |
| 3. Implementation | [Approved transaction model](../../../architecture/approved/transaction.calm.json) | The callback protects [atomic updates](../../prds/001-unfinished.md#nfr-003). Both candidate models expand only the Unfinished application. |

## Options at a glance

| Option | Where rules run | Main benefit | Main risk | Level 3 CALM |
| --- | --- | --- | --- | --- |
| [A. Transaction](#option-a) | After acquiring the writer lock and reading the affected records | One consistent view for evaluation and commit | Expensive rules can delay other writers | [Transaction model](../../../architecture/approved/transaction.calm.json) |
| [B. Change planner](#option-b) | Before acquiring the lock, against a snapshot | A writer can spend less time holding the lock | An omitted dependency can let a stale plan commit | [Planner model](../../../architecture/candidates/planner.calm.json) |

### Shared components and contracts

Each arrow in the component diagrams represents an in-process call. The application defines the operations and the interfaces it needs from the GitHub reader and registry. Startup supplies concrete implementations. Keep terminal events, GitHub payloads and database row types inside their adapters.

| Component | Owns | Boundary |
| --- | --- | --- |
| Cobra CLI | Parsing, plain text, structured output and exit codes | Convert an invocation into one typed request. Map coverage and errors under [FR-035](../../prds/001-unfinished.md#fr-035). |
| Bubble Tea TUI | Launch animation, filters, selection and request identity | Submit the same requests. Ignore a late response for an old view. Confirm the original change IDs even if rows move. |
| Application operations | Registration, scope, refresh scheduling within a command, inspection, acceptance, objective edits and cleanup | Return facts, change IDs, freshness, gaps and recovery steps. Keep progress separate from results. |
| GitHub reader | Host credentials, pagination, rate limits and evidence normalization | Return verified facts and missing signals for a specific PR and head. Treat all remote text as untrusted. |
| Domain rules | Baselines, change classification, pending work, objective completion and retention eligibility | Given records, evidence and an explicit time, return deterministic changes. No I/O. |
| Registry adapter | Identities, registration generations, observations, history, acknowledgments and transaction boundaries | Commit related changes together. Preserve a stable ID per occurrence. Expose no SQL to the interfaces. |

A registration **generation** identifies one lifetime of a tracked PR. Clearing data invalidates that generation even if a placeholder retains the PR identity. A **revision** tracks changes within a lifetime. Keep evidence revisions distinct from acceptance so that accepting a failure never invalidates an otherwise usable GitHub read.

For either option, select each active PR in scope once. Fetch outside write transactions with bounded concurrency. Check the registration generation, scope and evidence revision again before applying results. Commit one PR and any affected objective state together. A full check can report both committed items and gaps. An explicit batch acknowledgment has one transaction for the entire set. For a competing refresh, discard superseded evidence. Retry outside the lock within budget or return a gap.

## Option A

### Application operations with a transaction callback

The application asks the registry to open a short write transaction. The registry supplies a transaction-scoped reader and writer to the application callback. The callback reads only affected records, invokes the rules and writes the result. The registry commits on success and rolls back on error. The callback cannot wait for a remote page, user input or a progress consumer.

![Both interfaces call application operations. The application invokes the rules in a registry transaction.](../../assets/components/transaction.png)

[Mermaid source](../../assets/components/transaction.mmd)

### Refresh after an acknowledgment

![An acknowledgment commits during a fetch. A reads the latest state before adding the new comment.](../../assets/components/transaction-refresh.png)

[Mermaid source](../../assets/components/transaction-refresh.mmd)

**Requirement fit.** A concurrent acceptance is already visible to the rules. If another refresh advanced the evidence revision, release the lock and discard the stale comparison. Retry within the request budget or return a gap. Avoid loading an objective’s entire history under the lock. Measure the cost of updating large objectives before settling on indexes or stored summaries.

## Option B

### Snapshot evaluation with a conditional write

Add a planner between operations and rules. It reads an immutable snapshot supplied by the application and returns proposed writes plus the versions of the records used to derive them. The registry checks all preconditions and applies the writes in one transaction. The plan exists only in memory for this invocation.

![The planner calls the rules outside the lock. The registry checks the plan before writing.](../../assets/components/planner.png)

[Mermaid source](../../assets/components/planner.mmd)

### Refresh after an acknowledgment

![A changed acknowledgment invalidates the first plan. B recomputes it unless the registration was cleared.](../../assets/components/planner-refresh.png)

[Mermaid source](../../assets/components/planner-refresh.mmd)

**Requirement fit.** B can move costly comparisons out of the writer lock. A plan that depends on the members of an objective must check the membership revision too. Checking only the PRs present in the snapshot misses a newly linked PR. On repeated conflicts, stop at the retry limit and report incomplete coverage. Never silently replan a user’s stale condition replacement or expand a confirmed acknowledgment set.

## Prototype evidence

A disposable Go 1.27.5 program used modernc SQLite v1.64.0 in WAL mode on macOS arm64. Each option started with 3,000 synthetic registrations in a fresh database. Two connections in one process performed writes in a fixed order. After selection and before the refresh write, the second connection accepted a failure on 300 items and replaced the generation on 300 different items. The simulated refresh added a comment flag.

| Result | A | B |
| --- | ---: | ---: |
| Simulated rule calls | 2,700 | 3,300 |
| Conditional writes rejected | Not applicable | 600 |
| Old responses discarded after replacement | 300 | 300 |
| Incorrect final rows | 0 | 0 |

Option A read the current row after acquiring the write lock and skipped replaced registrations. Option B planned once per row, then recomputed the 300 plans affected by acceptance. Both preserved all 300 acceptances. The test compared generation, revision, acknowledgment and comment flags on every row.

This experiment used one row revision and a fixed schedule. It did not test simultaneous processes, multi-record dependencies, GitHub, crashes or elapsed time. A narrower B plan that never reads or writes acceptance could avoid those retries. The counts cannot establish a latency advantage.

## Failure and recovery

| Event | Required behavior in both designs |
| --- | --- |
| Missing page or inconsistent head | Return verified facts and explicit gaps. Preserve the last complete observation and pending items. Never infer readiness or stop monitoring from a partial read. |
| One host throttles requests | Continue independent work. Report each deferred PR and known retry time. Test bounded rotation across invocations for starvation. |
| Cleanup overtakes a refresh | Bind confirmation to the previewed records and linked objectives. Reject stale selections under [FR-047](../../prds/001-unfinished.md#fr-047). Reject the old generation before persisting or displaying sensitive results. Only a subsequent scoped fetch with verified identity can reconnect a placeholder. |
| Objective changes during review | Under an exclusive lock, compare the caller’s reviewed condition and membership with current state. Return a conflict with reconciliation details. Neither design overwrites the newer state. |
| Cancellation or lost output | Stop scheduling work. Report confirmed commits and remaining coverage when possible. Inspect saved history after lost output. For an uncertain commit, verify durable state before retrying. |
| Terminal view changes | A late result for objective A cannot replace the active view of B. Registry validity and screen selection are independent checks. |

## P.R.O.M.S. impact

The maintainer must run these checks on each supported target before accepting an implementation and repeat them when the affected boundary changes. The checks below are planned.

| Concern | A compared with B | Acceptance check |
| --- | --- | --- |
| Performance | A holds the lock during evaluation. B pays for snapshots, validation and retries. | Use [NFR-001](../../prds/001-unfinished.md#nfr-001) with 3,000 PRs and a large shared objective. Record median and p95 writer wait, lock duration, acknowledgment latency, memory, retries and API requests. Require zero out-of-scope requests. |
| Availability | A can delay another writer. B can starve a frequently changing item. | Occupy all workers with slow requests to one host. Verify a healthy PR on that host and a second host still get a turn. Verify progress before the delayed reply, bounded cancellation, complete accounting and usable offline inspection under [NFR-002](../../prds/001-unfinished.md#nfr-002). |
| Resiliency | A must roll back failed callbacks. B must reject a stale plan atomically. | Interrupt both sides of commit. Race membership changes, cleanup and bulk acceptance. Require zero partial batches, duplicate occurrences or restored deletions. |
| Observability | A needs lock and callback timing. B needs distinct conflict and retry counts. | Under [NFR-004](../../prds/001-unfinished.md#nfr-004), distinguish never checked, complete and incomplete. No failed write can appear as a successful empty check. |
| Maintainability | A risks long callbacks. B risks missing a version dependency. | Run [NFR-005](../../prds/001-unfinished.md#nfr-005) and NFR-007 with frozen time, shuffled evidence and both interfaces. Require identical IDs, ordering, gaps and persisted effects. |
| Security | A exposes live records to the callback. B keeps extra private copies in memory. | Under [NFR-006](../../prds/001-unfinished.md#nfr-006), test two hosts, hostile terminal text and cleanup. Require zero credential crossover, control-sequence execution or sensitive payloads in diagnostics. |

## Transition and rollback

Start with disposable registries and the same operation tests for both designs. Stop a trial on any lost acknowledgment, stale restoration or partial batch. Before storing user data, define format compatibility and recovery under [NFR-008](../../prds/001-unfinished.md#nfr-008). Switching strategies can preserve the public contract. If the new strategy requires different persisted versions or indexes, verify migration and restore before switching. Neither candidate authorizes a schema change.

## Rationale

A keeps reconciliation in one place. Keep comparison logic pure so that a later experiment can move it outside the transaction without changing either interface. Reconsider [B](#option-b) if measured writer delays exceed the agreed budget, evaluation accounts for those delays, and B meets the same integrity tests with bounded retries.

## Open questions and review

| Question | What it affects | How to resolve | Owner | Needed by |
| --- | --- | --- | --- | --- |
| What writer delay and retry limits are acceptable? | Responsiveness and fairness | Set budgets from concurrent CLI and TUI trials with short and long histories. | Maintainer | Before implementation acceptance |
| What records must each command read or validate? | Atomicity and data layout | Specify change IDs, scope, generations, revisions and failure outcomes for each operation. Include a membership race and a failed bulk request. | Maintainer | Registry and interface specifications |

## Related artifacts

- [Platform proposal](platform.md) defines independent access and optional coordination.
- [Registry recovery cases](local-registry.md#shared-contracts-and-failure-recovery) cover interactions between processes.
- [Engine comparison](registry-engines.md) separates database selection from this component decision.
