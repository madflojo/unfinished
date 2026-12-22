---
id: IMPL-007
title: "Local registry transactions and recovery"
status: draft
owner: "Unfinished project owner"
---

# IMPL-007 — Local registry transactions and recovery

## Scope and inputs

The application uses `View` for a consistent local read and `Update` for an atomic change, including deletion. A refresh operates on one PR and its affected objective. An explicit acknowledgment batch can span many PRs.

This draft applies the [embedded registry decision](../../decisions/004-embedded-registry.md), [transaction boundary](../../decisions/009-transaction-boundary.md) and [package layout](project-layout.md#implementation-map). The project owner approved three interface decisions. The remaining inspection methods, tables and SQLite settings still need verification.

| Decision | What callers can rely on |
| --- | --- |
| [Separate selection and paging](#selection-and-paging-experiment) | `Select` captures every refresh target in one snapshot. `Page` returns a display page. They share filters. Showing 20 of 100 matching active PRs still refreshes all 100. |
| [Four edit methods](#edit-methods) | Use `Move`, `SetMonitoring`, `EditMembership` or `ReplaceCondition`. Each request carries only the facts needed for that edit. Only a condition conflict needs the current condition and member IDs. |
| [Explicit write outcomes](#failure-cases) | `Update` reports whether changes committed, nothing changed or the commit is uncertain. For an uncertain commit, identify what to check and read the saved state before retrying. |

## Implementation map

| Owner | Responsibility |
| --- | --- |
| `pkg/app` | Define the interfaces. Select work, fetch outside transactions, validate previews and apply the rules. |
| `pkg/registry` | Return a concrete store that implements the application interfaces. Own the SQLite connection, schema, migrations, locking, IDs and commit verification. |
| [`pkg/source`](source.md) | Define the observed facts. No registry dependency. |
| [`pkg/tracking`](tracking.md) | Compare current records, classify acceptance and evaluate objective progress. |
| CLI and TUI | Render outcomes after the transaction ends. Keep SQL and transaction handles private to the adapter. |

## Behavior and invariants

### Refresh while another caller accepts a failure

1. In `View`, select active targets for the requested scope. Capture the registry identity, item ID, registration generation and evidence revision. Release the read transaction.
2. Fetch through `source.Reader`. Another process may accept a failure during the request. Acceptance changes the pending view without changing the evidence revision.
3. In `Update`, reload the registration, current findings and objective membership. Recheck scope, generation and revision. Follow the [discard and retry rules](cli-contract.md#select-and-refresh-work). Discard a cleared response without writing even an attempt. Compare [competing observations](app.md#which-observation-wins) before scheduling a retry outside the transaction.
4. For complete evidence, call `tracking.Evaluate` against the latest state. Commit the result, changes, resolutions and affected progress together. If the same failure persists, it remains accepted. If a verified rerun passes, preserve both acceptance and resolution.
5. For incomplete evidence, record only the attempt, verified partial details and gaps. Preserve the last complete result, outstanding work, monitoring and objective progress. A tracking evidence error follows the [same recovery rules](tracking.md#error-contract). Never persist facts from a mismatched identity.

### Register and edit

Look up the canonical `source.Ref` under the write lock before allocating a session. A matching registration returns its existing IDs without a refresh. Reject conflicting explicit associations. Reuse the same platform and native session pair. Commit a new registration before the first network read. A failed read leaves a recoverable ID with no baseline.

Bind previews to the registry, exact targets, proposed values and relevant versions. Revalidate under lock. Reject stale edits without writes. Preserve origin when moving an item. Recompute progress from all linked members after changing membership or roles. Replace objective conditions under the [exclusive lock](../../decisions/001-objective-updates.md). Follow the [resume rules](cli-contract.md#accept-work-and-edit-registrations) for a closed PR.

### Edit methods

A session move and a membership change can affect the same PR without overwriting one another. Check only the reviewed facts that matter to the operation. Always verify the registry, target identity and generation. Reject a preview for a replaced registration, even if the new registration has the same values. For an already satisfied association on the same target, return success without writing.

| Operation | Additional facts to recheck | Result |
| --- | --- | --- |
| Create an objective | Validate the name and mode. Default to All. | Return the new ID after commit. After lost output, inspect existing objectives before repeating creation. |
| Move a registration | Check the current session and destination. | Preserve the original session, evidence and acceptance. |
| Change monitoring | Check lifecycle and monitoring state. | Retire or resume locally when allowed. Reject resumption of a merged PR. |
| Edit one membership | Check the current link, role and objective mode. | Link, unlink or set a role. Reject a second objective. Require explicit removal of a required member in Specific mode. Preserve unrelated members. |
| Replace a condition | Check the objective mode, membership and roles together under the exclusive lock. | On conflict, return the current condition and linked IDs. On success, All requires every member. Entering Specific clears the required set. |

Resuming a closed PR requires a verified reopening. Preview without contacting GitHub. On apply, check the request, fetch outside the transaction, then revalidate the preview under lock. Use the refresh path to commit the verified lifecycle and monitoring state together. A local monitoring edit alone cannot establish a reopening.

### Read and accept changes

Read status, lists, history and pending work from consistent snapshots. Follow the [CLI ordering and cursor rules](cli-contract.md#scope-and-pages). A display limit never limits refresh scope. Bind continuation to the registry, selection, view, ordering, revision and run where applicable. Reconstruct from retained records or require a restart. Never keep a transaction open between user requests. Internal batches for one selection can share a single read snapshot. Finish selection and release that snapshot before any provider call. If a continuation cannot reconstruct the original selection, restart selection before dispatching work. A matching count alone cannot establish that the IDs are unchanged.

Preview the exact IDs in `View`. On apply, reload the entire set in `Update` and call [`tracking.Acknowledge`](tracking.md#acknowledge-an-explicit-set). Reject the whole batch if any ID is invalid. Write only newly accepted occurrences. Return all receipts, including no-ops. A newer edit outside the batch stays pending.

### Clear and purge

| Operation | Guard and atomic effect |
| --- | --- |
| Clear repository data | Confirm the exact [previewed selection](cli-contract.md#accept-work-and-edit-registrations). Reject changed scope or versions. Remove standalone registrations and cleared history. Keep linked placeholders with the minimum [reconnection data](../../prds/001-unfinished.md#fr-047), invalidate old generations and recompute affected progress. |
| Purge one item | Require a standalone PR and the full retention period after verified closure or merge. Reject a linked item even when it closed earlier. |
| Purge an objective | Require completion and verified closure or merge of all members, including optional ones. Start the full period when both conditions hold. Delete the objective, members and history together. |

For [retention cleanup](app.md#retention-cleanup), select expired standalone items and whole objectives separately from the active PRs returned for refresh. Use the same read snapshot. An objective qualifies only if all members match every selector. A session check cannot delete another session’s contribution. A single-item check cannot delete part of a larger objective. If scope cannot be established, retain the group.

Recheck eligibility under lock. The [retention period](../../prds/001-unfinished.md#fr-045) defaults to 30 days. Losing eligibility invalidates the countdown. Never delete shared session records needed by other items. Retirement and unlinking preserve history.

### Recover a cleanup

Use one frozen selection for the batch. Bind its registry, selectors, retention setting, group IDs, member IDs, generations, eligibility dates and revisions to the preview. In one write transaction, validate every group before deleting any. A stale manual selection fails the whole batch. Automatic cleanup may skip changed groups but cannot substitute another target. Publish counts only after commit.

The proposed restart safeguard uses a small local marker. Before deletion, durably reserve a unique operation ID and the target IDs and generations. Reject overlapping reservations. If reservation fails or its commit is uncertain, stop before deletion. Never store PR content in this marker.

For local inspection, use a fresh read transaction. Let the cleanup preview list open reservations for matching targets. Use a local page query to list recent receipts and reservations in the selected registry. Return only operation IDs, timestamps, states and confirmed counts. Never expose target IDs beyond the requested scope. A caller can inspect one operation by ID.

In the deletion transaction, verify the reservation and record the committed counts against its ID atomically with deletion. Remove target identifiers from the committed marker. A fresh reader can confirm that operation from this receipt. Store only the operation ID, counts and commit time in a receipt. Expire it after the configured retention period. A missing receipt alone proves nothing.

An uncertain reservation holds the entire batch across restarts. It never expires. Neither automatic cleanup nor a new purge can replace it. After a confirmed rollback, the original writer can release its own reservation. Otherwise, require [explicit release](cli-contract.md#accept-work-and-edit-registrations).

Bind the release preview to the registry, operation ID, reservation version and complete original target set. Recheck the reservation under lock. Reject partial, stale or committed reservations without changing any hold. A reopened PR or changed membership cannot prevent release of the original hold. Atomically invalidate the operation ID and remove only the hold. A delayed writer must fail its reservation check. Preserve all items, objectives and history. Release never proves the outcome of an earlier deletion. Any future purge must select eligible records again.

## Service interfaces

The registry runs in process. No service, network listener or scheduler is required. Offline reads never call a provider.

## Package, class, and method interfaces

Proposed Go interfaces in `pkg/app` follow. `ReadTx` and `WriteTx` expose operations valid only during the callback. The application owns any returned values after the callback. The caller closes the concrete registry after all operations finish.

```go
type Store interface {
    View(context.Context, func(ReadTx) error) error
    Update(context.Context, func(WriteTx) error) (WriteOutcome, error)
}

type ReadTx interface {
    Select(Scope) (Selection, error)
    LoadItem(string) (ItemState, error)
    LoadChanges([]string) ([]tracking.Change, error)
    Page(Query) (Page, error)
}

type WriteTx interface {
    ReadTx
    Register(Registration) (RegistrationResult, error)
    CreateObjective(NewObjective) (string, error)
    Move(MoveRequest) error
    SetMonitoring(MonitorRequest) error
    EditMembership(MembershipRequest) error
    ReplaceCondition(ConditionRequest) (CurrentCondition, error)
    SaveRefresh(RefreshUpdate) ([]string, error)
    SaveAcceptances([]tracking.Receipt) error
    ClearRepository(ClearSelection) error
    ReserveCleanup(CleanupSelection) (string, error)
    ReleaseCleanup(ReleaseRequest) error
    Purge(CleanupRequest) (CleanupCounts, error)
}
```

| Operation | Why the caller needs it |
| --- | --- |
| `Select` and `Page` | Return lightweight targets for a whole refresh. For a valid empty selection, `Selection` gives the first applicable reason in the same snapshot (`empty_registry`, `no_matches`, `no_active`). Reject unknown IDs. Page retained rows for display. A page can include inactive items and nested details. |
| `LoadItem` and `LoadChanges` | Load the current registration, `tracking.State` and related objective context for one item. An acknowledgment uses exact change IDs without first locating their PRs. |
| `Register` and `CreateObjective` | Registration can reuse an existing ID. Creating an objective allocates a new ID. Both results remain provisional until commit. |
| `Move`, `SetMonitoring` and `EditMembership` | Apply one [guarded edit](#edit-methods). Use a typed request that carries the reviewed targets and applicable versions. |
| `ReplaceCondition` | Check the current condition and member IDs under lock before the first mutation. On conflict, return only that committed snapshot after rollback succeeds. If earlier writes occurred, discard the provisional result and read the committed condition and IDs in a fresh `View` after rollback. Never apply the stale replacement. |
| `SaveRefresh` | Carry the selected target and `source.Result`. Include a delta and affected progress only for a complete comparison. Reject a partial attempt carrying state changes. Return newly assigned change IDs in candidate order. Return none for an attempt alone. IDs remain provisional until commit. Never query the latest changes to infer them. |
| `SaveAcceptances` | Apply only newly accepted receipts from the validated batch. Never replace the entire PR. |
| `ClearRepository` | Apply the [repository clearing rules](#clear-and-purge) independently of expiry. |
| `ReserveCleanup` | Reserve a validated nonempty selection in a separate update. Use the operation ID only after commit. |
| `ReleaseCleanup` | Validate the original writer’s confirmed rollback or a confirmed full release preview. Clear only the matching hold. |
| `Purge` | Supply the operation ID, frozen selection and automatic or confirmed manual mode. Enforce [batch guards](#recover-a-cleanup). Return provisional item and objective counts. |

Invoke a callback at most once. Do not let handles escape, nest transactions, wait for input or call a provider inside a callback. On callback error, roll back. Never retry a callback automatically. Use the supplied context for all database work. Return a [sentinel error](../../../architecture/README.md#engineering-principles) for each condition that requires distinct caller action.

## Datastores

Store stable registry and record identities, session associations, objectives, registration generations, attempts, complete observations, changes, acceptance, resolutions and the revision information needed for recovery. Reuse normalized domain types at the Go boundary. Keep row formats private. Never store rendered reports, credentials or raw provider responses. Refuse incompatible formats without resetting data.

## Failure cases

`WriteOutcome` distinguishes no durable changes, confirmed commit and unknown commit. For an unknown commit, return the registry identity and the affected operation and target references needed for [reconciliation](cli-contract.md#failure-cases). Never report provisional IDs as committed. A successful no-op has no durable change. A commit error alone cannot prove rollback. Preserve earlier confirmed writes and follow [CLI reconciliation](cli-contract.md#failure-cases) before retrying.

| Failure | Caller behavior |
| --- | --- |
| Lock budget exhausted | Return a lock failure. Do not invoke a callback without its transaction. |
| Invalid or stale selection | Reject invalid IDs or edits. A stale refresh follows the scoped discard rules. |
| Cancellation | Stop scheduling work. Roll back uncommitted work where possible. Preserve context errors and any uncertainty about commit. |
| Interrupted output or unknown commit | Inspect durable state from a new transaction. A missing confirmation never authorizes a blind retry. |
| Damaged saved state or failed gap write | Report a local failure. Preserve the prior baseline and avoid automatic repair. |

## Verification

### Scratch evidence

A local Go scratch module used modernc SQLite and temporary files. Twenty repetitions of each scenario passed on one macOS host. The tests used simplified tables and controlled process ordering.

| Scenario | Observed result |
| --- | --- |
| Register twice, move the session and repeat a stale move | Duplicate registration reused the ID. Conflicting associations and stale edits failed. |
| Page history and pending records with equal timestamps | IDs broke ties. A changed revision invalidated a pending cursor. |
| Pause refresh, then accept or clear from another process | The acceptance survived. The old generation could not restore cleared records. |
| Hold a write transaction in another process | The second writer reached its short lock timeout. An explicit retry after release preserved both changes. |
| Kill a process midway through an acknowledgment batch or after commit before output | Reopening showed zero or both acceptances respectively. SQLite integrity checks passed. A separate test verified the exact accepted IDs across two items. |

The earlier in-memory test covered partial attempts and grouped cleanup. The SQLite probe used a simplified revision for paging and a read inside a write transaction. It did not implement these interfaces end to end or establish production settings.

### Selection and paging experiment

In a separate SQLite experiment, a second connection moved one target out of scope and another into scope after the reader reached row 50. The selection still contained 3,000 targets. A single query and batches of 50 within one read transaction retained every original ID in 20 trials. Fresh reads between batches without revision checks silently substituted the new ID in every trial. This control omitted the CLI cursor safeguards.

| Read strategy within one snapshot | Median time per selection | Go bytes allocated per selection |
| --- | ---: | ---: |
| One query | 0.94 ms | 268,187 |
| Batches of 50 | 2.32 ms | 331,877 |
| Batches of 500 | 1.07 ms | 274,352 |

Times and allocations are medians of five runs of 50 selections on one Apple M2 Mac. Each strategy collected all IDs, generations and revisions in a preallocated slice. The benchmark used synthetic rows, SQLite WAL mode and no concurrent writer. It excludes provider requests and rendering. Allocations do not measure peak memory. WAL was an experiment setting.

The experiment is consistent with the separate `Select` and `Page` operations. They can share a scope filter. The consistency requirement is one stable set of refresh targets, regardless of how many queries retrieve it. The experiment did not test a single public method with two modes.

### Edit interface experiment

Three in-memory Go callers exercised the same handlers over 17 requests, including a stale session move, a repeated association, independent role edits, a stale condition replacement and a required unlink. They produced identical records and conflict results. The experiment varied dispatch only. It did not test database isolation or token security.

| Shape | Finding |
| --- | --- |
| One struct with four optional edit fields | Only four of the 16 field-presence combinations represent one operation. The dispatcher must reject the others. |
| One method accepting a typed edit | The caller supplies one edit. The dispatcher still checks the concrete type, and every call shares a result intended for condition conflicts. |
| Four methods with distinct request types | Each caller supplies one operation directly. Only condition replacement needs to return the current condition on conflict. Each adapter implements more methods. |

The owner chose the four methods. Objective creation and verified reopening were separate checks. Creation returned an ID. The reopening fixture rejected incomplete, mismatched and obsolete evidence before accepting a verified open result. The fixture used one synthetic objective ID and simulated a provider response. Real previews, objective progress, ID generation and concurrent edits still need adapter tests.

In a separate SQLite probe, two connections required different members concurrently. Both edits survived. A replacement based on the earlier membership revision failed and returned the current mode and all three member IDs. A replacement with a fresh revision succeeded. A role edit based on the old mode then failed. The sequence passed 20 runs on one Mac. This probe used one objective and two connections in one process. Simultaneous starts do not prove the locks overlapped. A separate rollback test added a third member inside a transaction and aborted. A subsequent conflict check on another connection returned only the two committed members in 20 runs.

### SQLite recovery trial

Test write-ahead logging (WAL) with synchronous mode FULL first. On macOS ARM64 with Go 1.27.5 and modernc.org/sqlite v1.64.0, an open reader kept its snapshot while a second process committed in all ten trials with each WAL setting (FULL and NORMAL). With DELETE and FULL, all ten writes hit the 20 ms lock timeout. Each succeeded after the reader released its snapshot. The timeout was a test input.

All three configurations preserved exactly the expected acknowledgment IDs after process termination before and after commit. One race-enabled WAL/FULL run also passed. These results do not establish power-loss durability. Before choosing defaults, repeat the tests with the production schema and pooled connections on each supported platform. Verify settings on each connection. Exercise disk exhaustion, checkpoint pressure and lost commit confirmation.

For cleanup, reopen an optional PR after selecting an expired objective. Under the write lock, check every member again. Preserve the entire group and restart the retention period when it qualifies again. A separate two-connection simulation lost confirmation before and after commit. Either the whole group survived or the whole group disappeared. The unrelated item and its history survived both cases. Absence alone cannot identify which operation deleted a record.

### Required checks before adoption

Interrupt cleanup after reservation, during deletion and after commit. From another process, inspect the reservation or receipt and repeat status. Verify that no held target is deleted twice. After the retention period, verify the hold still exists. Reopen one member, explicitly release the hold, and reject a delayed writer with the old ID. Verify no records were deleted. Reserve A and B together. Confirm only A and verify that both holds survive a restart. Lose output after a successful commit and find the receipt without its ID. Exercise stale batches, receipt expiry and concurrent membership edits before enabling cleanup.

The maintainer must run the shared contract with the actual adapter and an external Go caller. Verify read-only snapshots during a concurrent write, duplicate registration across processes, session reuse, all edit variants, stale clear previews, rejection of altered targets and cross-registry tokens without writes, complete objective cleanup, bounded paging across restarts and recovery of an uncertain commit. Exercise cancellation, migrations and failure during rollback. Verify that a caller receives only its own committed IDs during concurrent refreshes. Test all three empty selection reasons. Unlink a placeholder and verify that its private matching key still supports reconnection without exposing the cleared PR. Measure acknowledgment latency during large objective edits, lock delay and memory at thousands of active items on each supported platform.

## Rollout and recovery

Keep the adapter experimental until the checks pass. Stop adoption on lost acceptance, restored cleared data, skipped records or partial group deletion. Before a schema change, verify recovery from an interrupted migration against a copy of existing data.

## Open questions

- [x] **Q-001 — Should selection and paging share a method?** The owner chose separate methods with shared filters. See the [selection experiment](#selection-and-paging-experiment).
- [x] **Q-002 — How should callers edit registrations and objectives?** The owner chose [four explicit methods](#edit-interface-experiment). Remaining inspection needs are tracked separately below.
- [ ] **Q-003 — Which SQLite settings and commit evidence meet the recovery requirements?**
  - **Blocks** — Lock budgets, migration policy, journal mode and recovery after uncertain writes.
  - **Owner and method** — The maintainer runs cross-process fault tests on the supported platforms.
  - **Resolution** — Pending in [failure cases](#failure-cases).
- [ ] **Q-004 — Do callers need additional inspection methods?**
  - **Blocks** — Final read interface.
  - **Owner and method** — The maintainer exercises detail views, full previews, cleanup and progress updates through the adapter. Add a method only if a specific caller cannot use the existing reads.
  - **Resolution** — Pending [adapter tests](#required-checks-before-adoption).
