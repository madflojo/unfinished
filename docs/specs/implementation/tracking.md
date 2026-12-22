---
id: IMPL-006
title: "Track changes, acknowledgment and objective progress"
status: draft
owner: "Unfinished project owner"
---

# IMPL-006 — Track changes, acknowledgment and objective progress

## Scope and inputs

`pkg/tracking` compares a complete observation with the last complete observation of the same registered work item. It identifies changes, decides which ones require attention and recognizes verified resolutions. It also classifies explicit acknowledgments and evaluates objective progress.

For example, a caller accepts a failed check. The pending count falls to zero. Status still shows a failed check. A later passing rerun can resolve that failure while preserving the caller’s acceptance in history.

The package implements the [baseline and change rules](../../prds/001-unfinished.md#fr-002), [global acknowledgment](../../decisions/002-global-acknowledgment.md) and [objective conditions](../../prds/001-unfinished.md#objective-completion). It owns the `rules` component in the [Level 3 model](../../../architecture/approved/transaction.calm.json).

## Implementation map

| Owner | Responsibility |
| --- | --- |
| [Reader](source.md#read-outcomes) | Return verified evidence and identify missing coverage. |
| `pkg/app` | Validate identity and coverage, pass complete `source.Result` values to tracking and coordinate the [transaction](../../decisions/009-transaction-boundary.md). Retain verified partial details for display. |
| `pkg/tracking` | Evaluate current records and return changes, resolutions, acknowledgment outcomes or objective progress. |
| `pkg/registry` | Enforce locking, allocate durable IDs and atomically save the selected updates. |
| CLI and TUI | Display the committed result. Use the same rules and IDs. |

## Behavior and invariants

### Compare one work item

1. Fetch outside the write lock. Under the lock, recheck scope, registration generation and evidence revision. The application discards stale responses under the [refresh contract](cli-contract.md#select-and-refresh-work).
2. For an unavailable or partial result, save the attempt, coverage and permitted details. Skip comparison. Leave the last complete observation, monitoring, pending work and objective progress unchanged.
3. On the first complete read, save the baseline. Give each actionable baseline finding its own ID. Count none as new changes. Historical conversation comments are informational.
4. On subsequent complete reads, compare stable resource identities and versions. Ignore retrieval order, unrelated timestamps and display formatting. A repeat produces zero new changes. A recurrence after recovery is a new occurrence.
5. Apply explicit resolution rules to the current findings, including accepted findings. Save the observation, changes, resolutions and affected objective progress in one transaction. Publish only after commit.

A complete merge or unmerged closure ends automatic monitoring. Preserve outstanding findings. Only an explicit [resume](cli-contract.md#service-interfaces) can reactivate a stopped, reopened PR. A replaced registration cannot inherit the old baseline.

### Determine what needs attention

Use the [signal mapping](evidence.md#signal-mapping) for identities and facts. Report material transitions even when they require no acknowledgment. A condition that stays true across refreshes does not create a new finding unless its rule identifies a new occurrence.

| Evidence | Create pending work | Verified resolution |
| --- | --- | --- |
| Conversation comment | Each new comment or edit after baseline, regardless of author. | No automatic resolution. |
| Inline comment or thread | Each unresolved comment or reply at baseline, later unresolved additions and edits, and each reopening. | Resolve only the matching thread’s comments, replies, edits and reopening IDs. An outdated location is insufficient. |
| Formal review | Active requests for changes, even at baseline without inline comments. A dismissal qualifies only if it causes a required approval shortfall. | Clear a dismissal blocker when the requirement is satisfied or removed. No implicit clearance of a formal request. |
| Check or workflow | One finding per failure occurrence. Keep a verified job and check pair together. | Require a [verified passing successor](evidence.md#identity-and-correlation). A queued rerun or an unrelated pass cannot clear it. |
| Approval gate | A confirmed wait for authorization on a run or job. | Authorization of that same gate, even while the job remains queued. |
| Branch and merge | A mandatory update or confirmed conflict. Both may coexist. | The update requirement ends or the branch catches up. A verified clean comparison clears the conflict independently. |
| Merge queue | Verified removal without merging after membership. Initial absence alone is informational. | Verified re-entry or merge. |
| PR lifecycle | Closed without merge, including at baseline. | Stopping monitoring, reopening and acceptance do not establish a merge or silently resolve the finding. |

Use the same rules for human and automated activity. Review requests, approvals, optional branch lag, passing checks and label additions are informational. A label removal only updates the current set. A readiness summary must not duplicate its underlying blockers. Preserve unrelated findings when one condition clears. [DEC-002](../../decisions/002-global-acknowledgment.md) requires an explicit rule for any additional automatic resolution.

If a failed attempt and its verified passing successor first appear together, retain both results. Mark the failure resolved in the same commit. No caller accepted it. Resolve links across the entire observation before counting pending work, regardless of page order.

For a dismissed approval, require evidence linking the unmet requirement to that review, such as a verified blocker naming its ID. A dismissal and an unsatisfied approval count alone do not prove causation. If attribution is necessary but unavailable, report a coverage gap. Never infer a new blocker or request extra data from tracking.

### Worked example

Each row starts from the preceding committed state. IDs are illustrative. One review thread contains one comment.

| Operation | New changes | Pending IDs | Saved facts |
| --- | ---: | --- | --- |
| Establish baseline with the thread open. | 0 | `c1` | One unresolved comment. |
| Accept `c1`. | 0 | None | The comment remains unresolved. |
| Observe an edit to that comment. | 1 | `c2` | The earlier acceptance applies only to `c1`. |
| Retry acceptance of `c1`. | 0 | `c2` | The retry reports `already_accepted`. |
| Read only the first page of replies. | 0 | `c2` | The current total is unknown. The last complete observation survives. |
| Verify thread resolution. | 1 | None | Both versions are resolved. Only `c1` was accepted. |
| Verify reopening without a new reply. | 1 | `c4` | The resolution was informational change `c3`. |
| Verify resolution again. | 1 | None | The reopening resolves without acknowledgment. |

### Evaluate objectives

In All mode, require every linked item. In Specific mode, require only designated items. A complete objective needs a nonempty required set and a verified merge for every required item. Recompute after membership or role changes, including after completion. Use saved outcomes for stopped items. A cleared placeholder remains unknown. A session subset cannot establish completion.

An optional open PR can keep monitoring and delay retention even after the objective completes. Apply the [retention rules](../../prds/001-unfinished.md#fr-045) separately.

## Service interfaces

The package performs no I/O. No provider clients, persistence handles, terminal types or session callbacks enter its API. The application passes the latest acknowledgment state from the transaction. For example, if another caller accepts a failure during the fetch, a repeated failure stays accepted. A verified recovery preserves that acceptance and records the resolution.

## Package, class, and method interfaces

Reuse the [source contract](source.md#package-class-and-method-interfaces) for both observations. A second observation type would require `app` to copy every change to the evidence schema. Under the [package dependency rules](project-layout.md#implementation-map), `pkg/source` is the only Unfinished package that `pkg/tracking` can import. Tracking never calls a reader.

These Go excerpts show the inputs and the pending rule. The `Change` excerpt shows only the fields that `Pending` needs.

```go
type State struct {
	Ref      source.Ref
	Previous *source.Result
	Changes  []Change
	Builds   []source.Build
}

type Change struct {
	// Identity and evidence fields omitted.
	Actionable bool
	Accepted   bool
	Resolved   bool
}

func (c Change) Pending() bool {
	return c.Actionable && !c.Accepted && !c.Resolved
}

func Evaluate(ctx context.Context, current State, next source.Result) (Delta, error)
func Acknowledge(ids []string, records []Change) ([]Receipt, error)
func Progress(mode string, members []Member) (ObjectiveProgress, error)
```

| Input or output | Contract |
| --- | --- |
| `State.Ref` | Expected reference from the registration. Check it even on the first read. |
| `State.Previous` | Last complete result for this registration. Nil means no baseline. |
| `State.Changes` | Relevant saved changes, including accepted findings that can still resolve. |
| `State.Builds` | Only the saved executions needed to validate [replacement and alias links](evidence.md#identity-and-correlation) beyond the previous result. Reuse `source.BuildKey` for execution identity. |
| `next` | Complete result for the registered reference. Preserve verified exclusions and [typed evidence](evidence.md#signal-mapping). |
| `Delta` | Ordered new change candidates and resolutions of existing IDs. Include origin (baseline or transition), reason, resource identity, applicable version, before and after facts, and whether the change needs acceptance. Preserve evidence for each resolution. A new candidate can carry its own verified resolution before it has a durable ID. |
| `Change` | Durable ID, actionable flag and independent acceptance and resolution facts. The application supplies only records in the current registry. |
| `Receipt` | One requested ID and its outcome. Only `accepted` requests a new acceptance write. |
| `Member` | Unique registered item ID, required role and last verified merge outcome, including unknown. |
| `ObjectiveProgress` | Required, optional, merged, unknown and outstanding IDs plus the completion result. Unknown required items remain outstanding. |

`app` handles incomplete reads before evaluation. `Evaluate` must also reject incomplete or inconsistent results from direct callers. Check arguments first, then saved state, incoming evidence and finally their relationships. Apply the [coverage rules](source.md#coverage-and-validation) to both results. Match both references to `State.Ref`. When a baseline exists, require the same `Item.ID`. The application verifies any retained resource identity before reconnecting a placeholder.

For example, if a job and a check describe the same execution, use their verified link to identify one failure. Check saved and incoming links together before resolving a failure. Never fetch additional data for comparison.

### Identity and ordering

Scope a change to the registration generation, observation sequence, reason, resource and applicable version. Use a stable order by signal, resource identity, version and reason. Include the attempt and revision where applicable. A repeated complete observation creates no new occurrence. A later transition back to an earlier value receives a fresh ID. The registry assigns the [short public IDs](cli-contract.md#identify-work) when saving candidates. Do not derive IDs from mutable text or use a timestamp as the only version.

### Acknowledge an explicit set

Deduplicate IDs in request order. Validate the entire set against the current registry before returning any receipts. Empty, foreign, missing or expired IDs reject the whole request. Classify each valid record in the following order.

| First matching condition | Receipt | Effect |
| --- | --- | --- |
| Already resolved | `resolved` | Preserve prior acceptance if present. |
| Informational | `informational` | No write. |
| Previously accepted | `already_accepted` | No write. |
| Still pending | `accepted` | Record acceptance for this occurrence only. |

Preview uses the same classification without writing. Recheck the entire set under lock at apply time. A later edit outside that set stays pending. Acknowledgment applies to all callers of one registry and assigns no session.

### Execution guarantees

Functions must be safe for concurrent callers with independent inputs. Use no wall clock, global mutable state or random IDs. Never mutate inputs. Return caller-owned results. Copy any nested slices or pointers retained in the output so later input edits cannot change it. Check context cancellation during comparison and preserve context errors. The application checks cancellation before applying other operations. Return no usable updates on error.

### Error contract

Follow the [sentinel error convention](../../../architecture/README.md#engineering-principles). The owner selected [option A](../../proposals/architecture/tracking-errors.md#option-a). Use `errors.Is` for classification, even when the caller wraps an error.

```go
var (
    ErrInvalidInput       = errors.New("invalid tracking input")
    ErrIncompleteEvidence = errors.New("incomplete evidence")
    ErrInvalidState       = errors.New("inconsistent saved tracking state")
)
```

```go
type EvidenceError struct {
    Gaps []source.Gap
}

func (e *EvidenceError) Error() string { return ErrIncompleteEvidence.Error() }
func (e *EvidenceError) Unwrap() error { return ErrIncompleteEvidence }
```

Return `ErrInvalidInput` for invalid arguments and `ErrInvalidState` for inconsistent saved tracking state. If `Progress` receives conflicting members, only the application knows whether the records came from a request or storage. It treats invalid stored membership as a local failure.

For incomplete evidence, return an `*EvidenceError` with a nonempty, sorted, caller-owned list of [coverage gaps](source.md#coverage-and-validation). Preserve existing gaps. For a newly detected inconsistency, report `incomplete_read` for each affected signal and count distinct affected resources. Use an `item` gap for an identity mismatch. Callers can retrieve the gaps with `errors.As`. Preserve `context.Canceled` and `context.DeadlineExceeded`. Storage failures and CLI exit codes stay outside tracking.

## Datastores

Tracking owns no tables. The application commits one item and affected objective together. An acknowledgment batch uses one transaction across the selected IDs. The registry records timestamps, history and stable IDs. Offline reads must preserve those IDs, evidence and acceptance. Do not store a copy of the rendered report.

## Failure cases

| Situation | Required behavior |
| --- | --- |
| Invalid saved observation or cycle in saved links alone | Return `ErrInvalidState`. Preserve records for inspection. |
| Invalid incoming observation, mismatched identity or cycle formed only by combining valid histories | Return an `*EvidenceError` that matches `ErrIncompleteEvidence`. Preserve the baseline and pending work. |
| Selection changed during fetch | Reject the stale response before invoking the rules. Never restore cleared evidence. |
| Invalid acknowledgment batch | Return no receipts and write nothing. |
| Unknown objective mode or conflicting member records | Reject the operation without changing membership or progress. |
| Cancellation or uncertain commit | Abort uncommitted changes. Follow [CLI recovery](cli-contract.md#failure-cases) before retrying a write whose outcome is unknown. |

## Verification

Use deterministic fixtures and the [error recovery cases](../../proposals/architecture/tracking-errors.md#verification-and-rollout). These checks are planned.

| Scenario | Expected result |
| --- | --- |
| Replay the worked example, reverse page order and restart after each step. | Identical history and pending IDs for the same persisted sequence. |
| Fail a paginated registration, then verify a failure and an unresolved thread. | No baseline on the failed attempt. The first complete read creates two pending IDs and zero new changes. |
| Compare two snapshots with the same failure count but different failing checks. | Identify both transitions. Clear only a failure with proven recovery. |
| Accept a failure while a refresh is in flight, then verify a passing rerun. | Keep the acceptance and resolution. Repeating the original ID returns `resolved`. |
| Mix a valid ID with an expired ID. Retry with the valid ID twice. | First batch writes nothing. Second batch returns one receipt and records one acceptance. |
| Require A and C. Merge both while optional B stays open. Switch to All. | Specific completes. All remains incomplete. B continues monitoring throughout. |
| Read a failure and its verified passing successor together. Reverse the input order and restart. | Both results survive. The failure is resolved with no acceptance and zero pending IDs. |
| Clear the evidence for a required merged member of a complete objective. Receive a partial read, then verify the merge again. | The placeholder blocks completion until a complete read restores the merge evidence. Cleared history stays absent. |
| Pause a refresh, clear the PR and reconnect it before the old response arrives. | Discard the old response without comparison. It cannot restore history or change progress. |
| At baseline, compare a dismissal that caused a shortfall with one unrelated to an existing shortfall. Also omit attribution. | One dismissal finding in the first case, none in the second. Unknown attribution leaves the comparison incomplete. |
| Interrupt before commit and after commit before output. Recover by item without the response IDs. | History shows either no update or one complete update. Retry creates no duplicate. Measure acknowledgment latency during concurrent refreshes. |
| Run the [15 signal cases](evidence.md#verification) through `Evaluate` with the original `source.Result`. | No lost identity, false resolutions, duplicated blockers or additional provider requests. |
| Supply a different reference on the first read, then a different item ID against a baseline. Omit a signal from a saved result. | Reject each case without updates. |
| Change nested `Supersedes` links after evaluation. Replay a saved link and its inverse after restart. | The returned delta stays unchanged. The combined cycle prevents any update. |

## Rollout and recovery

Before implementation, verify the evidence fixtures. Before adoption, the maintainer must replay the same fixtures through the registry, CLI and TUI. Stop adoption if an incomplete read moves the baseline, a retry accepts a later edit or a stale response restores cleared work.

## Open questions

- [x] **Q-001 — What is the smallest Go input that preserves all required evidence?**
  - **Resolution** — The owner selected [direct reuse of `source.Result`](#package-class-and-method-interfaces). `State` adds the registered reference and relevant saved context. No separate observation schema is needed.
- [x] **Q-002 — How should callers classify rule errors?**
  - **Resolution** — Use [package-level sentinel errors](#error-contract). Wrap incomplete evidence to preserve signal details.
