---
id: ARCH-PROP-006
title: "How work item readers return evidence"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-006 — How work item readers return evidence

## Outcome

The owner selected [D](#option-d) in [DEC-011](../../decisions/011-work-item-reader.md). Every provider returns a common result that carries a work item when evidence is available. The [proposed fields and examples](../../specs/implementation/source.md#returned-work-items) remain open for review.

## Requirements and constraints

| Source | What the reader must preserve |
| --- | --- |
| [DEC-010](../../decisions/010-project-layout.md) | Other Go modules can use the contract and GitHub adapter without starting Unfinished. |
| [DEC-003](../../decisions/003-github-access.md) and [FR-043](../../prds/001-unfinished.md#fr-043) | Read GitHub directly. Bind each request to the configured host and account. |
| [FR-050](../../prds/001-unfinished.md#fr-050) and [FR-002](../../prds/001-unfinished.md#fr-002) | Preserve verified facts from a partial read. Only complete evidence can establish or advance a baseline. |
| [DEC-009](../../decisions/009-transaction-boundary.md) | Finish remote reads before the write transaction. Recheck the selected registration and evidence revision under the lock. |

Version one supports GitHub PRs. A hypothetical ticket tests whether the design forces an unrelated work item to carry PR fields. Adding a ticket provider, a plugin loader or a new CLI command is outside this decision.

## Current architecture

At `ec23a66`, the repository contains an approved component design and two draft reader contracts. No production Go implementation exists. Those drafts illustrated option A. The revised drafts illustrate option D. [DEC-010](../../decisions/010-project-layout.md#consequences) leaves the Go API open.

### Affected architecture levels

| Level | Approved CALM model | Effect of all options |
| --- | --- | --- |
| 1. Platform | [Independent callers](../../../architecture/approved/independent.calm.json) and [coordination](../../../architecture/approved/coordinator.calm.json) | Callers still choose when to refresh and who acts. |
| 2. Service and deployment | [Local process](../../../architecture/approved/embedded.calm.json) | One executable reads GitHub and uses the embedded registry. |
| 3. Implementation | [Application components](../../../architecture/approved/transaction.calm.json) | The Go signature on `operations-to-github-reader` changes. The components, call direction and transaction boundary stay the same. |

### Current-state diagrams

![The CLI and TUI call shared operations. Operations call the GitHub reader and apply tracking rules inside the registry transaction.](../../assets/components/transaction.png)

![A refresh reads GitHub while another caller accepts a finding. The transaction rechecks the registration before comparing current records.](../../assets/components/transaction-refresh.png)

Both views apply to all four options. The reader returns evidence. The application checks whether it still applies. Tracking rules determine what changed.

## Options at a glance

| Option | What the caller receives | Main benefit | Main cost | Level 3 model |
| --- | --- | --- | --- | --- |
| [D. Shared concrete contract](#option-d) | `source.Result` with a `*source.WorkItem` | One signature and one conformance suite for every provider. | A new kind may require a shared schema change. | [Same components](../../../architecture/approved/transaction.calm.json) |
| [A. Generic reader](#option-a) | `source.Result[tracking.PullRequest]` | One read contract with typed facts | Each kind needs its own typed caller. | [Same components](../../../architecture/approved/transaction.calm.json) |
| [B. Dedicated PR reader](#option-b) | `pullrequest.Result` | Simple signatures for the only supported kind | A second kind needs a separate result and interface. | [Same components](../../../architecture/approved/transaction.calm.json) |
| [C. Common result](#option-c) | `source.Observation` with a kind and payload | A single collection can hold readers for different kinds. | Callers must check the payload type at runtime. | [Same components](../../../architecture/approved/transaction.calm.json) |

All examples use the same [reference and gap definitions](../../specs/implementation/source.md#package-class-and-method-interfaces). The examples omit imports. Options A through C illustrate alternatives to the drafts.

### How open source Go projects use these patterns

The examples show selected method signatures. They illustrate the type choices, independent of how each project handles transport or storage.

| Option | Code to inspect | What the caller gains |
| --- | --- | --- |
| **D. One shared result** | Go’s [`http.RoundTripper`](https://go.dev/src/net/http/client.go#L118) defines `RoundTrip(*Request) (*Response, error)`. Hord’s [`Database.Get`](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/hord.go#L84) returns `([]byte, error)` in both [bbolt](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/drivers/bbolt/bbolt.go#L153) and [Redis](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/drivers/redis/redis.go#L242). | A caller can replace the implementation without changing how it invokes the operation. HTTP also illustrates a shared response structure. Hord leaves the meaning of the bytes to the caller. |
| **A. Generic result** | [gRPC-Go](https://github.com/grpc/grpc-go/blob/master/stream_interfaces.go) defines `Recv() (*Res, error)` on `ServerStreamingClient[Res]`. | One interface describes the operation for many message types. The compiler knows the response type before the call. |
| **B. Separate interfaces** | Kubernetes [`PodInterface.Get`](https://github.com/kubernetes/client-go/blob/master/kubernetes/typed/core/v1/pod.go) returns `*corev1.Pod`. [`ServiceInterface.Get`](https://github.com/kubernetes/client-go/blob/master/kubernetes/typed/core/v1/service.go) returns `*corev1.Service`. | Each resource can expose its own operations. A pod caller can [request logs](https://github.com/kubernetes/client-go/blob/master/kubernetes/typed/core/v1/pod_expansion.go) without imposing that method on services. |
| **C. Runtime payload** | Go’s [`xml.TokenReader`](https://go.dev/src/encoding/xml/xml.go#L142) returns `(Token, error)`. [`Token`](https://go.dev/src/encoding/xml/xml.go#L52) can hold a start element, text or another token type. | One loop can process different kinds of values in order. Code that interprets a token must check its type. |

**Adding another PR provider** tests whether adapters are interchangeable. All four options can run the same PR conformance tests. In A, both implement the same instantiation of `Reader`. In B, both implement `pullrequest.Reader`. In C and D, both implement `source.Reader`. Only C requires a runtime check of the payload type.

**Adding a ticket** tests whether the contract can represent a different kind of evidence. A changes the type argument. B adds a ticket interface. C can carry a ticket in the existing result, but consumers must recognize it. D requires a decision about how to extend the common result. Every option still needs ticket-specific tracking rules.

## Option D

### Share one interface and one concrete result

Follow [Hord’s `Database` interface](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/hord.go) and its [bbolt driver](https://github.com/tarmac-project/hord/blob/0fc2ee454878f911ed45fdeaf9772f75cd64f755/drivers/bbolt/bbolt.go). The parent package defines the operations and common errors. Each provider supplies its own configuration, constructor and implementation.

In `pkg/source`, every reader returns the same result.

```go
type Reader interface {
    Read(ctx context.Context, ref Ref) (Result, error)
}

type Result struct {
    Ref          Ref
    Item         *WorkItem
    Evidence     Evidence
    Verified     []string
    Inapplicable []string
    Gaps         []Gap
}
```

In `pkg/source/github`, the constructor returns a concrete reader. The compiler checks the adapter against the interface.

```go
type Config struct {
    Host      string
    Transport http.RoundTripper
}

type Reader struct {
    host   string
    client *http.Client
}

var _ source.Reader = (*Reader)(nil)
```

The [GitHub constructor and Read method](../../specs/implementation/github.md#package-class-and-method-interfaces) show how the adapter validates the reference and collects evidence. The application can pass any implementation to the same function.

```go
func refresh(ctx context.Context, reader source.Reader, ref source.Ref) (source.Result, error) {
    return reader.Read(ctx, ref)
}
```

`source` owns the normalized evidence. `app` passes complete `source.Result` values directly to [`tracking.Evaluate`](../../specs/implementation/tracking.md#package-class-and-method-interfaces) and keeps partial evidence for display. `tracking` imports `source` for its data types. Neither package depends on a provider adapter. Use the same evidence fixtures for readers and rules.

A second PR provider must satisfy the same [read outcomes](../../specs/implementation/source.md#read-outcomes). The [work item examples](../../specs/implementation/source.md#returned-work-items) show how a ticket could carry its own facts. Reject unsupported kinds before I/O.

### Evidence representations

The [evidence spec](../../specs/implementation/evidence.md) proposes typed records beside a small work item. `Result.Ref` identifies the provider, host, kind and key. `Item` holds the provider ID and lifecycle state. `Evidence` groups saved facts and combines branch, readiness and queue data in one merge record. The [adapter](../../specs/implementation/github.md#data-selection) reuses registered identifiers and fetches only what stored status and offline details require. Defer optional methods until a consumer needs them. This leaves the approved component diagram and normal refresh sequence unchanged.

The scratch comparison used Go 1.27.5 on Apple M2. All three shapes detected 15 direct state changes. A second test varied one fact per signal, including the reviewed revision, thread membership and build attempt. The scores count distinguishable fixture pairs after a JSON round trip. They measure representation loss, not PRD compliance.

| Candidate | Targeted pairs distinguished | Median projection time | Tradeoff |
| --- | --- | --- | --- |
| Minimal observation | 3 of 15 | 3.18 ms | Lost relationships. One linked check and job counted twice. |
| Expanded observation | 15 of 15 | 4.56 ms | Retained unrelated fields, including an attempt number on a label. |
| Typed groups | 15 of 15 | 7.19 ms | Separate collections restrict field combinations but require relationship checks. |

Each iteration constructed results for 3,000 synthetic items with 27 records each. Each median covers five runs of ten iterations. The two flat forms preallocated their slices. Typed groups grew independently. Timings exclude network access, serialization, comparisons, storage and rendering. The experiment used simplified records and a conversion helper for comparison. It did not benchmark the final Go contract.

Prefer typed groups because a reviewer can see which fields belong together. Both richer forms tracked an edit after acknowledgment and followed a thread through resolution and reopening. Use the [verification cases](../../specs/implementation/evidence.md#verification) to test the proposed relationships before adoption.

### Simplification check

A second scratch consumer projected the 15 targeted pairs into the smaller Go structs. Each pair remained distinguishable after serialization. Removing `Verified` made a skipped review read indistinguishable from a verified empty collection. Keep that explicit local record. It requires no additional GitHub request.

The check used synthetic inputs, stubbed transport and JSON replay. It establishes representation behavior only. Verify actual field selection and request counts with the [adapter tests](../../specs/implementation/github.md#verification).

## Option A

### Use a generic reader with typed facts

In `pkg/source`, the type parameter identifies the evidence the caller expects. The package has no dependency on GitHub or tracking.

```go
type Reader[T any] interface {
    Read(ctx context.Context, ref Ref) (Result[T], error)
}

type Result[T any] struct {
    Ref   Ref
    Facts *T
    Gaps  []Gap
}
```

A second PR provider could reuse the same type if it supplies equivalent evidence. A ticket provider could implement `source.Reader[Ticket]`. The compiler rejects a ticket reader passed to a PR operation. It cannot check the strings inside `Ref`, so the adapter must still validate them.

## Option B

### Define one reader for each kind

Keep `Ref` and `Gap` in `pkg/source`. Put the PR interface and result in `pkg/source/pullrequest`. The application and GitHub adapter both import this package.

```go
type Reader interface {
    Read(ctx context.Context, ref source.Ref) (Result, error)
}

type Result struct {
    Ref   source.Ref
    Facts *tracking.PullRequest
    Gaps  []source.Gap
}
```

A PR reader stays type-safe without generics. The adapter checks conformance with `var _ pullrequest.Reader = (*Reader)(nil)`. This adds a package per kind to the [draft layout](../../specs/implementation/project-layout.md#implementation-map). Each package must keep the same rules for unavailable evidence, cancellation and gaps unless the contracts intentionally diverge.

Choose this approach if different kinds need fundamentally different operations, such as streaming a sequence of changes instead of fetching one observation.

## Option C

### Return one common result and check the facts at runtime

In `pkg/source`, every reader returns the same type. The reference supplies the kind.

```go
type Reader interface {
    Read(ctx context.Context, ref Ref) (Observation, error)
}

type Observation struct {
    Ref   Ref
    Facts any
    Gaps  []Gap
}
```

A dispatcher can store all implementations in one `map[string]source.Reader`. Before using PR evidence, the caller must check the reference, assert `*tracking.PullRequest` and reject a typed nil pointer. A nil interface with gaps still represents an unavailable read.

This flexibility benefits a caller that must forward unrelated observations without interpreting them. Unfinished must interpret each kind to apply tracking rules. A mismatched payload would surface during a refresh, after the caller has already spent time fetching it.

## Rationale

The owner chose **D** for a consistent provider contract. A and B also allow strongly typed tests. D lets every provider run the same tests through one interface without type parameters, with no per-kind adapter in the test harness. Reconsider A if a supported kind cannot express its evidence safely under the shared contract.

The standard library provides the model for the small interface and shared conformance tests. [Go’s `fs.FS`](https://go.dev/src/io/fs/fs.go) requires one method. [`fstest.TestFS`](https://go.dev/src/testing/fstest/testfs.go) checks different implementations against common behavior. Hord provides the model for organizing providers. The [design references](../../specs/implementation/source.md#design-references) compare Hord’s driver packages, the standalone Tarmac SDK and other Go projects.

### Failure and recovery

Suppose PR 42 has a failed build. GitHub denies access to reviews. All four options must return the failed check and a `reviews` gap with code `denied`. The CLI reports incomplete coverage and exits 3. A later complete read that still shows the failed build exits 0. The build remains failed in both views.

| Case | Required response |
| --- | --- |
| No facts and no gaps with a nil error | Reject the result. Preserve the last complete state. |
| A caller clears the registration during the read | Discard the late response. Return the [redacted selection gap](../../specs/implementation/cli-contract.md#select-and-refresh-work). |
| A caller requests a ticket | D rejects the kind before network access. A and B reject incompatible reader types at compile time but still validate references. C must also check the payload at runtime. |

### P.R.O.M.S. impact

| Concern | Effect and verification |
| --- | --- |
| [Performance](../../prds/001-unfinished.md#nfr-001) | No option requires extra GitHub calls. Measure request counts and local overhead separately with thousands of PRs. No speed advantage is assumed. |
| [Availability](../../prds/001-unfinished.md#nfr-002) | Deny access on one host. Verify the other host still returns facts. |
| [Resiliency](../../prds/001-unfinished.md#nfr-003) | Cancel during pagination. Verify that earlier commits survive and the interrupted read cannot advance its baseline. |
| [Observability](../../prds/001-unfinished.md#nfr-004) | Reverse page completion order. Compare gap codes, counts and retry times. |
| [Maintainability](../../prds/001-unfinished.md#nfr-007) | Compile an external consumer. A, B and D expose typed facts. C needs additional malformed-payload tests. |
| [Security](../../prds/001-unfinished.md#nfr-006) | Exercise wrong hosts, ports and redirects with a recording transport. Verify that credentials never cross origins. |

### Verification and rollback

For the original PR-only version of D, a separate Go module ran the same tests against a fake reader and a GitHub reader with stub helpers and a simulated transport. Both passed under the race detector. The tests covered a failed check with and without review access, an unsupported kind and cancellation before the read. The example uses a partial PR schema. It does not verify live GitHub coverage, production concurrency safety or performance.

The earlier A prototype compiled a separate ticket reader and PR adapter. B and C remain design sketches.

Before adoption, the maintainer must run the [reader tests](../../specs/implementation/source.md#verification) and [adapter tests](../../specs/implementation/github.md#verification) against the implementation. Stop if partial results can clear pending work or if the adapter leaks credentials. Before implementation, switching options requires revising the draft contracts and callers. No persisted data needs migration.

## Open questions and review

| Question | Owner and next check | Needed by |
| --- | --- | --- |
| Does the [evidence mapping](../../specs/implementation/evidence.md#signal-mapping) preserve unknown, verified empty and inapplicable signals? | Maintainer tests a denied review list, a complete empty list and a verified exclusion against [FR-050](../../prds/001-unfinished.md#fr-050). Missing evidence must never clear pending work. | Before adopting the PR evidence type |
| Which host versions and permissions support complete reads? | Maintainer verifies the [coverage matrix](../../specs/implementation/github.md#service-interfaces) and missing-credential behavior. | Before claiming host support |
| How does a caller deadline map to CLI status? | Maintainer tests [deadline expiry](../../specs/implementation/source.md#open-questions) separately from an interrupt and a remote timeout. | Before finalizing application error handling |

## Related artifacts

- [Approved project layout](../../decisions/010-project-layout.md)
- [Work item reader contract](../../specs/implementation/source.md)
- [GitHub reader contract](../../specs/implementation/github.md)
