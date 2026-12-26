---
id: IMPL-005
title: "Normalized work item evidence"
status: draft
owner: "Unfinished project owner"
---

# IMPL-005 — Normalized work item evidence

## Scope and inputs

A reader returns one [work item and result](source.md#package-class-and-method-interfaces). A caller can display the item without knowing the provider. To determine which changes need attention, the caller also needs evidence. For example, the number of failed checks can stay at one while the failing check changes.

[DEC-011](../../decisions/011-work-item-reader.md) settles the reader interface. This draft defines the proposed evidence for [FR-008 through FR-022](../../prds/001-unfinished.md#fr-008). It preserves the [Level 3 component boundaries](../../../architecture/approved/transaction.calm.json). Only GitHub PRs are in scope for version one.

## Implementation map

| Owner | Responsibility |
| --- | --- |
| `pkg/source/evidence.go` | Define the concrete records below and validate their relationships against the expected signals. |
| [`pkg/source/github`](github.md) | Map trusted identities and verified API facts into records. Discard [unused fields](github.md#data-selection) before returning the result. |
| `pkg/app` | Check the result against the requested reference and expected coverage. Pass each complete `source.Result` directly to tracking. Keep partial evidence separate. |
| `pkg/tracking` | Use `source.Evidence` and `source.BuildKey` directly to compare observations and apply pending and resolution rules. Keep provider clients outside this package. |

## Behavior and invariants

1. Read one item outside the registry write transaction. Return its lifecycle in `WorkItem.State` and typed evidence beside the item.
2. Apply the [coverage rules](source.md#coverage-and-validation) before interpreting any empty list. Verify every expected signal, mark a proven exclusion or report a gap. Never infer completeness from the fields present.
3. Scope all resource IDs to provider, host, item and record kind. Use stable IDs for identity and versions for edits. Never match records on display text alone.
4. Return owned slices in stable order. Sort by signal and scoped identity, then by revision and attempt where relevant. Collapse identical copies. Treat contradictory copies of the same version as incomplete evidence.
5. Recheck registration generation, scope and evidence revision under the [write lock](../../decisions/009-transaction-boundary.md). Only a complete, applicable observation can advance the baseline or clear pending work. Acknowledgment remains a separate local operation.

## Service interfaces

`source.Reader.Read` is the only required operation. During refresh, `app` calls `Read` and passes complete results to tracking. Offline commands use saved evidence without calling a reader. The shared model carries no SDK objects, untyped payloads or provider-specific fields.

## Package, class, and method interfaces

Proposed declarations in `pkg/source`. The caller reads the groups it needs without a type assertion. A pointer distinguishes a known zero or false from an absent scalar. Treat all returned text and URLs as untrusted data.

```go
package source

type Evidence struct {
	Messages     []Message
	Threads      []Thread
	Requests     []ReviewRequest
	Reviews      []Review
	Labels       []Label
	Requirements []CheckRequirement
	Builds       []Build
	Gates        []Gate
	Merge        *Merge
}

type Actor struct {
	ID, Name, Kind string
}

type Message struct {
	Mentions                           []Actor
	ID, Version, URL                   string
	Author                             Actor
	ThreadID, ReplyToID, Path, DiffRef string
	Line                               *int
}

type Thread struct {
	ID                                     string
	Resolved, Outdated, ResolutionRequired *bool
}

type ReviewRequest struct {
	ID       string
	Reviewer Actor
	Required *bool
}

type Review struct {
	ID, Decision, Revision, URL string
	Reviewer                    Actor
	Current                     *bool
}

type Label struct{ ID, Name string }

type RequirementKey struct {
	System, ID, Revision, Target string
}

type CheckRequirement struct {
	Key     RequirementKey
	Name    string
	Current *BuildKey
}

type BuildKey struct {
	System, Kind, ID, Revision, Target string
	Attempt                            int
}

type Build struct {
	Key                           BuildKey
	Name, Status, Conclusion, URL string
	LogicalID                     string
	Supersedes                    []BuildKey
	Required                      *bool
	Parent, LinkedCheck           *BuildKey
}

type Gate struct {
	ID, Kind, State, URL string
	Target               BuildKey
}

type Merge struct {
	Head, Base, Target                        string
	Behind                                    *int
	UpdateRequired, RebaseRequired, Conflicts *bool
	Readiness                                 string
	Draft, ApprovalSatisfied                  *bool
	Blockers                                  []Blocker
	QueueState, GroupRevision, RemovalReason  string
	QueueRequired                             *bool
	Position                                  *int
}

type Blocker struct {
	Requirement                *RequirementKey
	Signal, ResourceID, Reason string
	Build                      *BuildKey
}
```

### Field selection

Keep one `Merge` for the head and base under evaluation. Its fields still have independent coverage. A gap in membership evidence leaves `QueueState` unknown and does not invalidate a verified conflict. A clean comparison alone cannot establish readiness. Omit `Merge` when none of its fields are known. An absent record leaves every merge field unknown unless its signal is explicitly inapplicable. For an open PR, `Draft` belongs to lifecycle coverage even if readiness is unavailable.

The existing `Build` covers both checks and workflow jobs. A requirement can exist without a run, and a gate can clear before its job starts. Keep those separate. Keep `Supersedes` because a stable check ID alone cannot prove which attempt replaced a failure. Derive counts and display summaries locally.

For an open PR, set `Readiness` to `blocked` if a blocker prevents merging, `waiting` if only pending prerequisites remain or `ready` if all requirements pass. If required evidence is missing, leave the field empty, report a readiness gap and keep known blockers.

Use `QueueState` to record membership. Keep `QueueRequired` independent.

| Verified facts | QueueState |
| --- | --- |
| The PR is in the queue. | `queued` |
| The PR is outside the queue and can enter. | `eligible` |
| The PR is outside the queue and cannot enter. | `ineligible` |
| The PR is outside the queue. Eligibility is unverified. | `not_queued` |
| Membership is unknown. | Empty string |

Report a queue gap for missing applicable facts. Keep verified facts even when coverage is partial. An initial absence or a change in eligibility does not prove removal. [Tracking](tracking.md) compares verified membership with prior observations and checks whether the PR merged.

### Signal mapping

| Requirement and coverage key | Record and interpretation |
| --- | --- |
| [FR-008](../../prds/001-unfinished.md#fr-008) `comments` | A conversation message has no thread ID. Its version changes on an observed edit even when the timestamp or total stays unchanged. |
| [FR-009](../../prds/001-unfinished.md#fr-009) `inline_comments` | An inline message has a thread ID. Preserve the reply target, link, file and available location. Count each message once in an unresolved thread. |
| [FR-010](../../prds/001-unfinished.md#fr-010) `threads` | Join messages by thread ID. Track resolution separately from an outdated location. A reopened thread can require attention without another message. |
| [FR-011](../../prds/001-unfinished.md#fr-011) `review_requests` | Distinguish people and teams. A pending request does not establish approval or an actionable dismissal. |
| [FR-012](../../prds/001-unfinished.md#fr-012) `reviews` | Preserve the reviewer, decision, reviewed revision and whether the decision still applies. Link a dismissal to a shortfall only when evidence identifies the dismissed approval as its cause. For that blocker, set `Signal` to `reviews`, `ResourceID` to the dismissed review ID and `Reason` to `approval_dismissed`. If attribution is needed but unavailable, report a gap. |
| [FR-013](../../prds/001-unfinished.md#fr-013) `automated_reviews` | Keep verified `Mentions` separate from the author. Use actor kind on the original message, request or review. A mention neither requests a review nor proves one occurred. Build system identifies automated checks. Do not duplicate records or infer approval from a bot comment. |
| [FR-014](../../prds/001-unfinished.md#fr-014) `labels` | Compare the verified set by ID. Report additions only. A label name never establishes a blocker. |
| [FR-015](../../prds/001-unfinished.md#fr-015) `checks` | Use build kinds `check` and `status`. Represent an expected missing check explicitly. Separate PR head and merge group targets. |
| [FR-016](../../prds/001-unfinished.md#fr-016) `workflows` | Use `workflow` and `job`. Link a job to its run and, when verified, to its check. Preserve attempts and conclusions. |
| [FR-017](../../prds/001-unfinished.md#fr-017) `gates` | Identify the approval type and exact run or job. If the target is unverified, omit that gate and report a `gates` gap. Never substitute a zero `BuildKey`. Authorization can clear a gate while execution remains queued. |
| [FR-018](../../prds/001-unfinished.md#fr-018) `freshness` | Compare both commits and the actual target. Record lag separately from mandatory updates and rebases. |
| [FR-019](../../prds/001-unfinished.md#fr-019) `conflicts` | Use the same head and base pair as the branch comparison. A clean comparison alone cannot establish readiness. |
| [FR-020](../../prds/001-unfinished.md#fr-020) `readiness` | Preserve concurrent blockers. A missing check blocker carries only `Requirement` as its identity. An execution blocker carries only `Build`. Other blockers use the scoped `ResourceID`. Report unknown readiness if required evidence is missing. |
| [FR-021](../../prds/001-unfinished.md#fr-021) `queue` | Distinguish eligibility, membership, removal and queue requirements. Preserve position, reason and merge group revision when known. |
| [FR-022](../../prds/001-unfinished.md#fr-022) `lifecycle` | Record open, closed or merged on the item. Derive reopening from history. Use `Merge.Draft` for review readiness independently of merge status. |

A verified reference may point into a collection the caller could not read. For example, keep a verified job and its known check key when `checks` has a denial gap. Leave the check count unknown. Do not synthesize a check, infer success or reject the job. If a required target is absent from an otherwise complete collection, mark that collection incomplete. Reject impossible relationships such as a check link to another item. A supersession link to saved history follows the separate rules below.

A signal can span records. For example, a message can verify a bot comment without verifying a formal review. A gap in one signal must not erase independently verified facts. Require the corresponding singleton or field for a verified scalar. A verified collection can be empty. Never treat a nil approval or conflict flag as false.

For example, review `r7` was dismissed and the PR lacks an approval. Use the existing `Merge.Blockers` list to distinguish these cases. The adapter must verify the relationship before claiming complete coverage.

| Verified evidence | Result | Effect at baseline |
| --- | --- | --- |
| The dismissal caused the shortfall. | Include `Blocker{Signal: "reviews", ResourceID: "r7", Reason: "approval_dismissed"}`. | One pending dismissal for `r7`. |
| The shortfall is unrelated to `r7`. | Preserve the actual blocker. Omit the dismissal blocker for `r7`. | No pending dismissal for `r7`. |
| The cause is unknown. | Return a `reviews/incomplete_read` gap. | No comparison or baseline. |

### Identity and correlation

A requirement exists before a run. Identify it by reporting system, stable rule ID, revision and target within the work item. A nil `Current` means expected but missing only when the reader verified the rule and the full check list. Otherwise report a gap. When the run appears, set `Current` to its verified key. Never synthesize a run ID or match on a display name.

A build key identifies one execution by reporting system, kind, resource ID, revision, target and attempt. Reserve attempt zero for a resource without attempt numbering. A job links to the exact check key returned by the provider. Count one failure for a verified pair. Two otherwise similar records from distinct systems, attempts or revisions stay separate. If the link is uncertain, never invent one from the name.

`LogicalID` identifies a check across executions. A provider can assign a new resource ID on a rerun. Populate `Supersedes` only when the provider establishes which earlier executions the new result replaces. A prior key can refer to saved history. Preserve these links across restart. The reader rejects cycles within a response and links across systems or targets. Before clearing a failure, `tracking` validates the combined incoming and saved links using records supplied by `app` under the registry lock. If the combined graph contains a cycle or inconsistent identity, return an incomplete result, preserve prior state and stop reconciliation for that item.

A pass clears a failure only on a complete observation for the applicable revision. Require the same item, system, kind, target, revision and nonempty logical ID, plus a verified replacement path to that exact failed key. Keep the failure pending when succession is unknown. A linked job and check identify duplicate evidence for one attempt. That link alone never proves replacement across attempts.

For a verified pair reporting the same failure, use the check key as the canonical pending identity. Persist the job key as an alias and retain both records. After a restart, a verified passing successor of the check clears the single finding once. The historical job does not recreate it. A job-only pass cannot clear a paired failure without verified succession for the check. An unlinked job keeps its own identity. A new failed attempt has a new key and can create a separate finding.

For example, the job and check below describe one failure. A job in a second attempt needs a new key and fresh link evidence.

```go
check := BuildKey{System: "ci", Kind: "check", ID: "42", Revision: "head-a", Target: "head", Attempt: 1}
run := BuildKey{System: "ci", Kind: "workflow", ID: "9", Revision: "head-a", Target: "head", Attempt: 1}
job := BuildKey{System: "ci", Kind: "job", ID: "7", Revision: "head-a", Target: "head", Attempt: 1}
builds := []Build{
	{Key: check, Name: "test", Status: "completed", Conclusion: "failed"},
	{Key: job, Name: "test", Status: "completed", Conclusion: "failed", Parent: &run, LinkedCheck: &check},
	{Key: run, Name: "CI", Status: "completed", Conclusion: "failed"},
}
```

## Datastores

These structs describe a read. The registry stores validated facts and their coverage under its own schema. Persist enough identity to compare revisions and reproduce offline details. Never persist provider-only diagnostics or raw responses through this contract. Keep the [CLI summary](cli-contract.md#service-interfaces) compact.

## Failure cases

| Condition | Response |
| --- | --- |
| Missing review page | Retain verified details. Mark `reviews` incomplete and leave the aggregate unknown. |
| Lost thread or build dependency | Mark the affected relationship incomplete if required. Never infer resolution or a matching check from absence. |
| Different head or base during a read | Discard facts bound to the wrong revision. Report affected gaps and preserve the previous baseline. |
| Invalid coverage, wrong identity or conflicting record types | Reject the result before reconciliation. Use the [invalid result policy](source.md#coverage-and-validation). |
| Queue data unavailable but conflict verified | Preserve the conflict and report a queue gap. Do not infer removal. |

## Verification

Run the same fixtures against a fake and the adapter. Repeat with reversed page order. These are planned acceptance tests for the proposed structs.

| Scenario | Expected result |
| --- | --- |
| A human mentions a bot in a message. Later the bot submits a review. | The message has a human author and a bot mention. Only the review establishes a decision. |
| Read a verified job with an inaccessible linked check. Restore access. | Keep the job during the gap and preserve pending work. Count the verified pair once after recovery. |
| Edit one accepted message without changing its timestamp. | One new pending version. Prior acceptance stays on the original. |
| Resolve, reopen and resolve a thread with one comment. | Unresolved counts change from 1 to 0 to 1 to 0. Each resolution clears only the matching pending condition. |
| Link a failing check and job, then vary system, revision or attempt on the referenced check. | One failure for the exact pair. Distinct unlinked failures stay separate. |
| Replace one failing check with another while totals stay constant. | Identify the two resources and preserve their separate histories. |
| Compare empty, denied and truncated review lists. | Zero, unknown and unknown respectively. Only the last retains partial review rows. |
| Two systems require checks with identical names and no runs. | Two distinct requirement keys identify the blockers. The first run links only to its matching expectation. |
| Reload a saved replacement link and receive its inverse. | Tracking detects the combined cycle before clearing either failure. Preserve the baseline. |
| Observe a required check with no run, then a queued run and a failed result. Supply an unrelated same-name pass, then a verified replacement with a new resource ID. | Only the verified replacement on a complete read clears the failure. Preserve both executions without an acknowledgment. |
| Save a paired failure, observe a queued successor and restart before it passes. Replay a passing check twice without a new job. | The queued successor leaves one finding pending. Verified check succession clears it exactly once. The old job remains in history. |
| Restart after recovery and observe a second failure. Retry acceptance of the original ID. | History retains the pass. The second failure has a new pending ID and stays pending. |
| Verify an open PR but deny draft status. Replay it offline. | Preserve `open`, nil `Draft` and a lifecycle gap. Keep the prior baseline and pending work. |
| Skip a signal entirely, then repeat with an explicitly verified empty list. | Reject the incomplete coverage declaration. Only the second run reports zero. |
| Replay one fixture per signal from the table. | Preserve all listed distinctions through the adapter, [tracking evaluation](tracking.md#package-class-and-method-interfaces) and offline read. |

## Rollout and recovery

Before enabling a provider, verify the signal mappings and replay interrupted reads. Stop adoption if a gap becomes a successful check, an edit inherits acceptance or a provider extension becomes necessary for tracking. The [scratch comparison](../../proposals/architecture/work-item-reader.md#evidence-representations) tests candidate representations only.

## Open questions

- [ ] **Q-001 — Which identity and version fields remain stable across supported GitHub versions?**
  - **Blocks** — Final adapter mapping for edits, reruns and cross-resource links.
  - **Owner and method** — The maintainer captures controlled fixtures on each supported host and verifies changes and replay.
  - **Resolution** — Pending in the [GitHub coverage matrix](github.md#service-interfaces).
