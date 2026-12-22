---
id: IMPL-003
title: "Work item reader contract"
status: draft
owner: "Unfinished project owner"
---

# IMPL-003 — Work item reader contract

## Scope and inputs

[DEC-011](../../decisions/011-work-item-reader.md) selects one concrete reader interface for all providers. This draft proposes the returned fields and validation rules.

A caller gives a reader one work item reference. The reader returns verified facts and identifies missing evidence. The caller decides how to store and compare those facts.

The [package layout](project-layout.md#package-contract-index) places the contract in `pkg/source`. Version one supports GitHub pull requests (PRs) only. The [approved component model](../../../architecture/approved/transaction.calm.json) shows the GitHub reader. This proposal introduces no new process, plugin loader or service.

- [FR-002](../../prds/001-unfinished.md#fr-002) defines complete observations and baselines.
- [FR-043](../../prds/001-unfinished.md#fr-043) requires host-specific identity.
- [FR-050](../../prds/001-unfinished.md#fr-050) requires verified facts even when some reads fail.
- [DEC-009](../../decisions/009-transaction-boundary.md) keeps remote reads outside write transactions.

## Implementation map

| Package | Responsibility | Proposed contract |
| --- | --- | --- |
| `source` | Define the reference, result and reader. | [Reader interface](#package-class-and-method-interfaces) |
| `source/github` | Validate the host and PR key, collect evidence and normalize it. | Implement `source.Reader`. |
| `tracking` | Evaluate changes against current records. | Accept a complete `source.Result` directly in [`tracking.Evaluate`](tracking.md#package-class-and-method-interfaces). |
| `app` | Select registrations, call the supplied reader and reconcile results. | Follow the [refresh sequence](cli-contract.md#select-and-refresh-work). |

## Behavior and invariants

1. The caller selects a reader for a configured provider, host and work item kind. Only trusted configuration selects credentials and destinations.
2. The reader validates the entire reference before making a request. Reject mismatched providers, hosts, kinds and malformed keys locally.
3. Read the requested item once as a logical operation. A provider may need several pages or endpoints. Honor the context throughout.
4. Return a result for the original reference. The caller rejects mismatched identities. It rechecks the registration and evidence revision under the registry lock before committing.

For example, GitHub can verify a passing check while denying access to reviews. Return the check and a review gap. Keep review state unknown. The caller can display the check immediately. Only a complete observation can clear the matching failure from pending work.

## Service interfaces

The reader is an in-process Go interface. Only a provider implementation performs network I/O. The GitHub package follows [DEC-003](../../decisions/003-github-access.md). The [GitHub reader contract](github.md) defines how the adapter validates targets, handles credentials and reports incomplete reads.

## Package, class, and method interfaces

Proposed declarations for `pkg/source/reader.go`

```go
package source

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidRef = errors.New("invalid work item reference")

type Ref struct {
	Provider string
	Host     string
	Kind     string
	Key      string
}

type Gap struct {
	Signal   string
	Code     string
	Affected int
	RetryAt  *time.Time
}

type Result struct {
	Ref          Ref
	Item         *WorkItem
	Evidence     Evidence
	Verified     []string
	Inapplicable []string
	Gaps         []Gap
}

type WorkItem struct {
	ID    string
	State string
}

type Reader interface {
	Read(ctx context.Context, ref Ref) (Result, error)
}
```

A GitHub example uses `Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "example/lib#42"}`. All fields are required. The host includes a configured port where applicable. The key is canonical within that provider, host and kind. Never include credentials or a session ID.

Every provider and test double implements `source.Reader` and returns `source.Result`. The caller can swap providers without changing its signature or inspecting a provider-specific payload. Each adapter owns its constructor, configuration and wire formats.

### Returned work items

When `Read` returns a nil error, its result identifies exactly one requested reference. A non-nil error requires a zero result. A multi-item refresh calls `Read` for each selected item and keeps outcomes separate. The application owns ordering and aggregation. The Go structs are independent of the [CLI JSON contract](cli-contract.md#service-interfaces).

`Result.Ref` identifies the provider, host, kind and key even when the item is unavailable. Use this reference to display the PR and the validated registration to link to it. `Item.ID` is the opaque resource identity within its provider and host. Verify both identities before comparing stored work. Return an unavailable result when identity cannot be verified.

`Item.State` describes the current lifecycle. Use [typed evidence](evidence.md) for everything needed to explain a change. The registry supplies session, objective, acknowledgment and observation times. A provider update timestamp cannot establish when Unfinished last checked an item.

| Example reference | Item | Evidence |
| --- | --- | --- |
| `github / github.com / pull_request / example/lib#42` | `pr-42`, open | Failed check, review thread, queue position |
| `gitlab / gitlab.example / pull_request / example/lib!17` | `mr-17`, open | Head and base, pipeline build, review |
| `jira / jira.example / ticket / OPS-81` | `issue-81`, in progress | Messages and labels, with no branch or build requirements |

The last two examples test the design only. A new kind needs an agreed signal set and tracking rules. Version one rejects those references. A future ticket priority that drives common behavior would need a normalized field.

### Provider data

Request only the [data needed for saved status and display](github.md#data-selection). Providers may implement additional methods independently. No current caller requires an extra method. Only `app` calls `Read` in the refresh workflow. Tracking receives the resulting data and performs no I/O.

Treat returned text and URLs as untrusted data. Keep SDK objects, raw bodies and credentials inside the adapter. If the lifecycle state itself is unknown, leave `State` empty and report a `lifecycle` gap. If only draft status is missing on an open PR, keep `State: "open"`, leave `Merge.Draft` nil and report the same gap. Never infer readiness from an absent draft flag. Only tracking rules decide whether an objective is complete.

### Coverage and validation

Define the expected signals and coverage checks once in `source`. Both `app` and `tracking` use those checks for the supported provider and kind. For GitHub use the [15 signal names](github.md#service-interfaces). When `Item` is present, classify each expected signal exactly once. Sort each list by signal name. Reject duplicates, overlaps, unknown names and omissions. Never derive the expected set from what a provider happened to return. `Verified` records completed reads locally. Inferring it from the absence of gaps would make a skipped review request look like a verified empty list.

| Evidence | Result representation | Caller interpretation |
| --- | --- | --- |
| The reader retrieved every review and found none. | `reviews` appears in `Verified` and `Reviews` is empty. | Zero reviews. |
| A later page failed after the first review. | `Evidence.Reviews` retains that review. `Gaps` includes `reviews/incomplete_read`. | Show the verified detail. The total is unknown. |
| GitHub denied access to reviews. | `Gaps` includes `reviews/denied`. | The empty slice supplies no count. |
| Evidence proves a gate cannot apply. | `gates` appears in `Inapplicable`. | Exclude the gate from required checks. Lack of permission never proves exclusion. |

Each verified signal must include the facts required by its schema. A verified empty collection may be nil or empty. The coverage list determines its meaning. An inapplicable signal must have no corresponding facts. A gap may retain verified details from an incomplete collection. The application passes complete results unchanged to tracking. It keeps partial details for display and skips evaluation when coverage is incomplete.

Reject an unsupported reference with `ErrInvalidRef` before I/O. Validate returned identity, [evidence relationships](evidence.md#signal-mapping) and coverage before using evidence. A link to a resource hidden by a declared gap is valid. For malformed output, discard the item and report `item/incomplete_read` against the requested reference. Preserve previous state. Never treat a zero value as a successful read.

For example, a complete check list can show one failed build while reviews remain inaccessible. Return the failed check in `Evidence.Builds`, put `checks` in `Verified` and add `Gap{Signal: "reviews", Code: "denied", Affected: 1}`. Account for the other 13 signals separately. The result is partial. The application can show the failure but cannot use this read to clear a finding.

This abbreviated example shows a verified check and an unavailable review list. It assumes the other signals have matching evidence and the reader proved that gates do not apply. The omitted evidence is required for a real read.

```go
pr := WorkItem{ID: "pr-42", State: "open"}
result := Result{
	Ref:  Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "example/lib#42"},
	Item: &pr,
	Evidence: Evidence{Builds: []Build{{
		Key:  BuildKey{System: "ci", Kind: "check", ID: "42", Revision: "head-a", Target: "head", Attempt: 1},
		Name: "test", Status: "completed", Conclusion: "failed",
	}}},
	Verified: []string{
		"automated_reviews", "checks", "comments", "conflicts", "freshness",
		"inline_comments", "labels", "lifecycle", "queue", "readiness",
		"review_requests", "threads", "workflows",
	},
	Inapplicable: []string{"gates"},
	Gaps:         []Gap{{Signal: "reviews", Code: "denied", Affected: 1}},
}
```

The caller checks the error first, then validates the result before using it. The application derives coverage from the validated fields. It never sends these full lists in the default CLI summary.

### Design references

| Example | What to reuse |
| --- | --- |
| [Go `fs.FS`](https://go.dev/src/io/fs/fs.go), [`fstest.MapFS`](https://go.dev/src/testing/fstest/mapfs.go) and [`fstest.TestFS`](https://go.dev/src/testing/fstest/testfs.go) | Keep one required operation. Run the same behavior tests against a test implementation and each adapter. |
| [Go `http.RoundTripper`](https://go.dev/src/net/http/client.go) | Separate the outcome a provider reports from failure to perform the operation. Unfinished also represents missing remote evidence as gaps so other facts survive. |
| [Hord `Database`](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/hord.go) and [bbolt driver](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/drivers/bbolt/bbolt.go) | Put the interface in the parent package. Let a driver own its configuration and concrete type. Keep one Go module for Unfinished. |
| [Tarmac SDK `kv`](https://github.com/tarmac-project/sdk/blob/43453b1db20e999b4f7347fa3d3a0aaf17900699/kv/kv.go) | Return a concrete pointer from `New` and check interface conformance at compile time. The SDK places its interface beside the client. Unfinished shares the interface across providers. |
| [go-billy](https://github.com/go-git/go-billy/blob/master/fs.go) and [`memfs`](https://github.com/go-git/go-billy/blob/master/memfs/memory.go) | Callers can substitute an in-memory implementation. Here the caller chooses the interface at the point of use. |
| [Zap `Core`](https://github.com/uber-go/zap/blob/master/zapcore/core.go) and [`observer`](https://github.com/uber-go/zap/blob/master/zaptest/observer/observer.go) | Tests can inspect effects through a test implementation. Keep inspection methods off the shared interface. |

### Read outcomes

| Result | Required values | Caller behavior |
| --- | --- | --- |
| Complete | Non-nil `Item`, no gaps, nil error | Compare against the last complete observation. Establish the baseline if needed. |
| Partial | Non-nil `Item`, at least one gap, nil error | Report verified facts and gaps. Preserve the baseline, last complete observation and pending work. |
| Unavailable | Nil `Item`, empty `Evidence`, one `item` gap, no coverage lists, nil error | Record the failed attempt. Keep prior facts labeled as last known. |
| Invalid request, cancellation or local failure | Zero result and non-nil error | Discard the result. Use the error category to select the [CLI outcome](cli-contract.md#failure-cases). |

Every nil-error result must echo the exact reference. A nil item without an item gap is invalid. Reserve the `item` gap for unavailable reads. A provider must verify all applicable signals for a complete result. Represent verified exclusions in `Inapplicable`. Never fill unknown fields with successful or empty values.

Use `errors.Is(err, source.ErrInvalidRef)` for a rejected reference. Return context errors for cancellation or deadline expiry. Treat other non-nil errors as local failures. A valid read that reveals a failed build succeeds.

Each gap names an affected signal and a stable [failure code](cli-contract.md#failure-cases). Use `item` for a whole-item gap. Include a UTC retry time only when known. Return one gap per signal in ascending byte order of the lowercase ASCII signal name. Count distinct affected resources in `Affected`. If a page fails and the affected resources are unknown, count the collection once. Never count retries as more failures. The [GitHub adapter](github.md#failure-cases) selects the primary reason. Keep provider messages, raw bodies and secrets out of errors and gaps.

Accept a non-nil context. Preserve cancellation and caller deadlines for `errors.Is`. A remote timeout while the caller context remains valid is a coverage gap. Reserve CLI exit 130 for a handled interrupt. Test caller deadline expiry separately from both cases. Readers must support concurrent calls. Return caller-owned items, nested pointers and slices. Do not mutate returned values or start background polling.

## Datastores

The reader owns no durable state. It never opens the registry, records acceptance or updates an objective. The [registry adapter](project-layout.md#datastores) owns persistence.

## Failure cases

| Trigger | Result | Recovery |
| --- | --- | --- |
| Untrusted host or invalid key | Local validation error before network access | Correct the reference. Never try another account automatically. |
| Missing page or inconsistent revision | Partial or unavailable with `incomplete_read` | Discard inconsistent facts. Retry the selected item outside the transaction. |
| Rate limit | Gap with `rate_limited` and retry time if supplied | Let the caller decide when to retry. |
| Identity mismatch or invalid result shape | Caller rejects the evidence and reports a gap | Preserve current records. Verify the mapping before accepting evidence. |
| Context cancellation | Return the context error | Stop outstanding work. The caller preserves earlier commits. |

## Verification

| Requirement | Planned check | Expected evidence |
| --- | --- | --- |
| Independent reuse | From another module, pass a fake and a GitHub reader to the same function accepting `source.Reader`. | Run identical fixtures for both. Compare facts, gap order and error categories without type assertions. |
| Provider isolation | Test the GitHub subpackage with a synthetic HTTP transport and the application with a fake reader. | No registry or CLI required for provider tests. No GitHub client required for application tests. |
| Determinism | Reverse the order in which failed pages complete. | Signal order, primary codes, counts, retry times and CLI output remain identical. |
| Coverage | Exercise all four result categories and a zero result with nil error. | Only complete evidence advances the comparison point. The zero result fails closed. |
| Ownership | Read twice. Mutate nested fields, slices and retry times in one result. | The other result and subsequent reads remain unchanged. |
| Identity and cancellation | Substitute a host, cancel during pagination and run concurrent reads under the race detector. | No cross-host requests, accepted mismatches, leaked secrets or data races. |

## Rollout and recovery

Review this interface before implementing the first reader. The maintainer must run the same contract tests for every provider. Block adoption if an incomplete read can erase pending work. Keep the [CLI compatibility policy](../../prds/001-unfinished.md#p-006) independent of Go package stability.

The [signal mapping and verification cases](evidence.md#signal-mapping) address Q-003. The complete provider mapping still requires host fixtures.

## Open questions

- [ ] **Q-001 — Which signals establish a complete PR observation on each supported GitHub host?**
  - **Blocks** — GitHub reader conformance.
  - **Owner and method** — The maintainer maps each PR signal to host capabilities, permissions and fixtures.
  - **Resolution** — Record the coverage matrix in the [GitHub coverage matrix](github.md#service-interfaces).
- [ ] **Q-002 — Which CLI outcome applies when the caller’s own deadline expires?**
  - **Blocks** — Application error mapping.
  - **Owner and method** — The maintainer tests expiry before the first read and after one committed item.
  - **Resolution** — Pending in [CLI failure cases](cli-contract.md#failure-cases).
