---
id: IMPL-009
title: "Application operations"
status: draft
owner: "Unfinished project owner"
---

# IMPL-009 — Application operations

## Scope and inputs

Both interfaces ask `pkg/app` to perform one operation. The application selects work, coordinates reads and returns the facts it can confirm. A check can save changes for one pull request (PR) even if another PR in the same session remains unreadable.

This draft follows the [Go layout](project-layout.md#implementation-map), [transaction decision](../../decisions/009-transaction-boundary.md) and [approved operations component](../../../architecture/approved/transaction.calm.json). It covers [scoped checks](../../prds/001-unfinished.md#fr-005), [acceptance](../../prds/001-unfinished.md#fr-031) and [interruption](../../prds/001-unfinished.md#fr-036). Neither interface dispatches work to another session.

## Implementation map

| Location | Responsibility | Contract |
| --- | --- | --- |
| `main.go` | Supply the registry and readers for the selected hosts and accounts when needed. | [Construction](#construction) |
| `pkg/app/register.go` | Register once. Fetch only after a new registration commits. | [Registration](registry.md#register-and-edit) |
| `pkg/app/refresh.go` | Select targets, read evidence and reconcile each response against current state. | [Refresh](#refresh-a-selection) |
| `pkg/app/acknowledge.go` | Validate and accept an exact set in one transaction. | [Receipts](tracking.md#acknowledge-an-explicit-set) |
| `pkg/app` queries and edits | Read saved pages, preview changes and apply guarded edits. | [Store methods](registry.md#package-class-and-method-interfaces) |

## Behavior and invariants

### Refresh a selection

1. Validate the action and options. In one `Store.View`, call `Select` with the intersection of all selectors. Resolve explicit IDs before any network call. Reject unknown IDs. For a valid empty selection, skip the fetch and preserve the registry’s reason. See the [cleanup rules](#retention-cleanup) before returning.
2. Freeze the registry identity and each active target’s ID, reference, generation and evidence revision. Include active placeholders and optional members. Release the snapshot. An inactive row requested for display never enters the fetch count.
3. For each target, call `source.Reader.Read` outside the transaction. Use only the selected reference. Validate [identity and coverage](source.md#coverage-and-validation). Treat remote text as data. It cannot choose credentials, sessions, commands or additional targets.
4. Inside one `Store.Update` per PR, call `LoadItem`. Check the registry, generation, identity, monitoring state, original selectors and evidence revision again. Handle stale results [before evaluation](#failure-cases). Use current acceptances and membership even if they changed during the fetch.
5. For complete evidence, call `tracking.Evaluate`. Use the resulting state and all linked members for `tracking.Progress`. Save the observation, changes, resolutions, monitoring and affected progress together through `SaveRefresh`. A first baseline contributes zero new transitions. A session subset alone cannot prove completion.
6. For incomplete evidence, save only the attempt, verified partial facts and gaps. Preserve the last complete observation, pending work and progress. Never reconnect a placeholder without verifying its retained identity. Continue with independent targets.
7. After commit, associate the returned IDs with candidates in order. Count each target once, including PRs that stopped during this check. Apply the [view and page rules](cli-contract.md#scope-and-pages) after computing full coverage. Keep incomplete rows eligible in every view. A continuation reads saved data only.

### Example with two PRs

A caller checks session `s1`. A second caller accepts failed build `c8` on `p7` while GitHub responds. The build still fails and a new approval arrives. On `p9`, GitHub denies access to reviews.

| Target | Saved result | What both callers can inspect offline |
| --- | --- | --- |
| `p7` | One new informational approval. The existing failure remains accepted. | The failed build and the approval, with no pending work on this PR. |
| `p9` | An attempt with a review gap. The previous pending comment remains. | The last complete observation, the denial and the pending ID. |

The result is `partial` with `committed` writes. Two PRs were selected, one complete and one incomplete. After restoring access, the caller can check just `p9`. This example uses abbreviated IDs.

### Other operations

| Request | Sequence and result |
| --- | --- |
| Add | Call `Register` before fetching. Return matching IDs immediately for a duplicate. For a new item, refresh only the committed registration. A failed first read leaves its ID available for retry. |
| Offline status, list, show, pending, history or page | Use `View` and `Page`. Preserve known gaps and timestamps. Offline status counts zero new changes. Reject an unreconstructable cursor with `restart_page`. |
| Acknowledge | Deduplicate in request order. Load all IDs and call `tracking.Acknowledge` in `View` for preview or `Update` for apply. Save only newly accepted receipts. Return every classification. One invalid ID rejects the batch. |
| Create objective | Call `CreateObjective` in one update. Return the ID only after commit. |
| Move, change monitoring, edit membership, replace a condition, clear data, release a hold or run manual cleanup | Preview in `View`. Issue a token only on the final unchanged page. Recheck the reviewed request and versions in `Update` under the [operation’s lock](registry.md#edit-methods). Preserve unrelated edits. Apply [deletion guards](registry.md#clear-and-purge) for clear and retention cleanup. |
| Resume a closed PR | Preview offline. Validate the apply token before fetching and again under lock. Commit verified lifecycle and monitoring together. Only a verified reopening restores activity. A stale apply returns conflict. |

### Which observation wins?

The registry records when Unfinished observed a result. The provider can report when a specific resource changed. Use a source time to order versions only when the provider guarantees that ordering for the same resource and revision. An edit can share its timestamp with an earlier version. A later fetch can return older data. Neither clock orders the entire PR.

Use the saved evidence revision to detect competing writes. If both reads are complete and the current committed observation matches the incoming identity, provider revision, coverage and all normalized facts, reuse it after the usual identity and scope checks. Return no new changes from this caller and leave the saved verification time intact. If evidence differs, discard the superseded read. Never assemble a complete snapshot by picking the latest timestamp for each signal. If a provider version proves a signal regressed, preserve the verified facts and report a gap.

### Retry budget

For conflicting observations that still need verification, fetch again outside the transaction. Give every selected PR a first attempt before retrying any PR. Allow at most one extra read per superseded PR if time and rate limits permit. Recheck identity, generation, scope and monitoring before the retry and again under the write lock. Count the target once. If the budget runs out or the retry loses another race, keep the newer facts and report a gap. This budget excludes access failures, discarded targets and uncertain writes.

In a simulation with 3,000 continuously contested PRs and 3,150 provider reads, immediate retries reached 1,575 distinct PRs. Deferred retries reached all 3,000. A provider read can use several HTTP requests. The trial measured coverage, not GitHub latency.

### Retention cleanup

After a successful online status refresh, check expired records within the original scope before returning. A full check covers the registry. A scoped check intersects all selectors. A successful check with no active PRs can still find expired records. Display limits never expand or shrink the scope. Skip automatic cleanup for offline reads, partial checks, cancellations, uncertain writes, page continuations, inactive views and views other than `all`.

Use the [same eligibility rules](registry.md#clear-and-purge) for automatic and [manual cleanup](cli-contract.md#accept-work-and-edit-registrations). Exclude empty objectives from scoped cleanup unless selected by objective ID alone. Capture eligible groups separately from active fetch targets in the original snapshot. Recheck scope, identity, membership and eligibility under lock. Never add newly eligible records to a frozen selection. Skip changed groups during automatic cleanup. Reject a stale manual batch before deleting anything.

Return [confirmed cleanup counts](cli-contract.md#structured-output) even with no active PRs. Use the [registry recovery protocol](registry.md#recover-a-cleanup) for both paths. Preserve the original selection counts and empty reason. Stop on an uncertain commit. Keep automatic cleanup disabled until a fresh process can detect an unresolved purge and prevent another deletion of the affected targets. Verify [recovery](#failure-cases) before enabling either path.

## Service interfaces

[IMPL-001](cli-contract.md#service-interfaces) owns invocation, settings, output and exit codes. Both adapters consume the same Go results. The application exposes no network endpoint. The [reader](source.md#package-class-and-method-interfaces) owns provider access.

## Package, class, and method interfaces

### Construction

Proposed declarations in `pkg/app` use the [application-owned Store, ReadTx and WriteTx](registry.md#package-class-and-method-interfaces) unchanged.

```go
type Runner interface {
    Execute(context.Context, Request) Result
}

func New(store Store, reader source.Reader) *Service
func (s *Service) Execute(ctx context.Context, request Request) Result

type Request struct {
    Action   Action
    Options  Options
    Progress func(Progress)
}

type Progress struct {
    Completed, Total int
    Fetching         bool
}

type Result struct {
    Outcome  Outcome
    Write    WriteOutcome
    Data     Data
    Recovery *Recovery
    Err      error
}
```

The entry point supplies a lazy `Runner` to both adapters. It resolves explicit `Options` (registry path and per-host trust overrides) against settings before opening resources. It handles settings and account checks separately from PR reads. Help, completion and version bypass the runner. Never attach credentials to a request.

For registry operations, the entry point constructs a service with a store and a reader that routes by configured authority to the [host-bound reader](github.md#package-class-and-method-interfaces). Offline operations need no reader. Reject missing online dependencies before writing. Pass only the action and progress callback to the bound service. Reject unresolved overrides on a direct service call so a registry choice cannot be silently ignored. Construction starts no work. The caller owns resource lifetimes and closes them after calls finish.

### Inputs and outcomes

Use Go interfaces with package-private marker methods for `Action` and `Data`. Each request supplies one concrete value. Reject missing actions and incompatible options before effects. Reuse the registry’s operation types and domain values. The following pairs define the proposed variants.

| Action | Data |
| --- | --- |
| `ConfigShow`, `ConfigSet` or `Doctor` with the [requested host or setting](cli-contract.md#help-settings-and-completion) | `Settings` or `Diagnosis` with nonsecret values, provenance or account check outcome. The entry point handles these before constructing the registry service. |
| `Refresh{Scope, View, Limit, Details, IncludeInactive}` | `Report` with scope, whole-selection counts, page, per-item gaps, retry instructions and any committed cleanup counts. |
| `Query` with local operation, selectors or cursor and display limits | `Page` with typed rows, coverage where applicable and continuation. |
| `Registration` with normalized reference and associations | `RegistrationResult` with identity, baseline and first attempt when available. |
| `Ack{IDs, Preview}` | `Acceptance` with registry, preview flag and ordered `[]AcceptanceEntry`. |
| `NewObjective` with name and mode | `ObjectiveCreated` with ID. |
| `Edit` with one typed [edit request](registry.md#package-class-and-method-interfaces) and optional apply token | `EditResult` with affected IDs, reviewed or committed values, continuation and token when applicable. |

Each `AcceptanceEntry` pairs the original `tracking.Receipt` with `ItemID` and a normalized `Reason` code. Join by change ID against `LoadChanges` in the same transaction. Preserve first-request order even if the store returns a different order. Expose no provisional acceptance on rollback or uncertain commit. The CLI and terminal browser can render the preview without another query.

`Outcome` uses the [six CLI categories](cli-contract.md#failure-cases). `Write` aggregates confirmed changes independently of coverage. Any uncertain commit takes precedence over committed, which takes precedence over none. Return usable data even on failure when safe. `Err` preserves the operation-level cause for `errors.Is` and `errors.As`. Per-item gaps explain partial results without requiring an operation error. Never print raw errors or serialize internal types directly.

### Progress and cancellation

Start with sequential reads per request. Keep state local to each call. Concurrent callers need concurrency-safe dependencies. Return caller-owned values. No transaction handle, worker or callback may outlive its operation.

When supplied, call `Progress` synchronously outside transactions with `Fetching` true before each read and false immediately after it returns, including on error. Send updated counts after each final disposition. A retry never advances the count twice. The callback must return promptly. The interface owns animation and may coalesce updates.

Propagate the context through selection, reads, evaluation and writes. On cancellation, stop scheduling, discard unfinished reads and request rollback where possible. Preserve confirmed writes. Count targets without a final disposition as unchecked. Complete plus incomplete plus unchecked equals selected. A local failure outranks cancellation, which outranks partial coverage.

## Datastores

The [registry](registry.md#datastores) owns the only application datastore. Every callback runs at most once. Never hold a transaction across a fetch, progress callback or user interaction. Retain run identifiers on changes for paging. Never persist rendered reports.

## Failure cases

| Trigger | Result and recovery |
| --- | --- |
| Target left scope or changed generation | Save nothing. Return a redacted incomplete row with `scope_changed` and `reselect`. If an explicit selector vanished, use `selector_gone` and `inspect_first`. Never retry the discarded ID. |
| Conflicting evidence won the race | Release the lock. Retry only the same eligible target within budget using its current revision. On exhaustion report a gap without replacing newer facts. |
| Denial, timeout or rate limit | Preserve verified facts and gaps. Defer affected reads and honor known reset times. Continue independent work. |
| Malformed or mismatched result, or [tracking evidence error](tracking.md#error-contract) | Discard unsafe facts. Preserve the requested identity and report the affected gaps. Never infer resolution. |
| Invalid saved state, failed attempt write or lock timeout | Return `failed`. Preserve confirmed work. Do not reset storage or replay the callback. |
| Unknown commit | Stop writes. Return `failed`, `unknown` and `commit_unknown`. Supply registry, operation, safe confirmed and uncertain references separately in `Recovery`. Never promote provisional IDs. Follow [bounded reconciliation](cli-contract.md#failure-cases) before retrying. |

For an uncertain purge, return the registry and affected IDs for offline inspection. Inspect surviving registrations and objectives offline. Missing history alone cannot prove the purge committed. Keep the outcome unknown if the evidence is inconclusive. Never retry a deletion automatically, including after restart.

## Verification

Use the [test reader and executable harness](testing.md#coverage-by-layer). Record requests, callback order, results and reopened registry state. These checks are planned.

| Invariant | Scenario | Expected evidence |
| --- | --- | --- |
| Selection | Select two active items and one retired item with a page limit of one. Repeat with an unknown selector. | Two reads, one displayed row and full counts. Invalid input makes zero reads and writes. |
| Competing reads | Return equal timestamps for distinct edits. Repeat with identical complete evidence after another writer commits. | Distinct edits do not collapse. Identical evidence adds no change, retry or freshness update. |
| Scope | Check one session in a two-session objective. Repeat for the entire expired objective with no active PRs. | The first check preserves both members. The second can purge both together. Neither fetches inactive PRs. |
| Manual cleanup | Preview two groups. Reopen a member of the second group before applying. | Exit 4. Both groups survive. No deletion counts appear. |
| Empty status | Select an expired two-PR objective with no active PRs. | No GitHub calls. Report zero selected, `no_active`, a committed write and two removed items in one removed objective. |
| Recovery after restart | Lose purge confirmation, restart, then repeat status. | No second deletion of uncertain targets. Missing history alone never proves success. |
| Retention | Interrupt a purge before and after commit. Reopen the registry independently. | The whole group survives or disappears together. An inconclusive inspection leaves the outcome unknown. |
| Reconciliation | Replay the two-PR example. Separately clear, move or supersede the target during a blocked read. | Preserved acceptance and pending IDs. No resurrection, broader retry or leaked facts. |
| Cancellation | Block the second read, cancel after the first commit and release the reader. | Progress precedes the response, fetching ends, one unchecked item remains and no late write occurs. |
| Recovery | Lose commit confirmation, then independently lose output after a confirmed commit. | Reopen offline. Verify durable changes before retry. No duplicate occurrence or automatic clear. |
| Preview | Reverse the storage order for two changes on different PRs. Preview both in the CLI and each individually in the browser. | Each ID retains the correct item and reason. No second lookup, write or network request. |
| Atomic acceptance | Fuzz batches with duplicate, foreign and expired IDs. Benchmark selection and acceptance separately at increasing sizes. | Invalid sets never partially commit. Record latency and allocations. |
| Interface parity | Run the same requests through both adapters against equivalent fixtures under the race detector. | Matching selections, gaps, receipts and effects. No shared mutable result. |

## Rollout and recovery

Exercise offline reads first, then registration and refresh, then acceptance and guarded edits. Stop on wider scope, lost pending work or false commit confirmation. Reconcile from the original registry after lost output. Never automatically repeat a clear. Record the tested revision, platforms and recovery traces before claiming the modeled flow is observed.

## Open questions

- [x] **Q-001 — How many superseded reads can a check retry?**
  - **Resolution** — The project owner approved [one deferred retry](#retry-budget) for conflicting observations. Reuse identical complete evidence without retrying. Measure the cost under [NFR-001](../../prds/001-unfinished.md#nfr-001).
- [x] **Q-002 — Which invocation should start retention cleanup?**
  - **Resolution** — The owner chose full and scoped refreshes plus a manual option. See [retention cleanup](#retention-cleanup). The exact command syntax remains draft.
- [x] **Q-003 — When does an uncertain cleanup hold expire?**
  - **Resolution** — The owner chose [explicit reconciliation](registry.md#recover-a-cleanup). A caller can inspect and release the hold without deleting any records. No timeout releases it.
