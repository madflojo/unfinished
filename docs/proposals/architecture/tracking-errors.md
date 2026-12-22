---
id: ARCH-PROP-007
title: "How Go callers distinguish tracking errors"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-007 — How Go callers distinguish tracking errors

## Outcome

The project owner selected [A](#option-a) for [tracking](../../specs/implementation/tracking.md#error-contract) and adopted sentinel errors as a [project-wide engineering principle](../../../architecture/README.md#engineering-principles). Callers use `errors.Is` to select a recovery action. A typed wrapper can supply details while preserving that match.

## Requirements and constraints

| Source | Required behavior |
| --- | --- |
| [Reader contract](../../specs/implementation/source.md#read-outcomes) | A failed build is a fact. A denied review list is a coverage gap. Neither requires a new reader error. |
| [Tracking contract](../../specs/implementation/tracking.md#failure-cases) | On error, return a zero delta, nil receipts or zero progress. Never apply these values as updates. |
| [Transaction boundary](../../decisions/009-transaction-boundary.md) | Preserve prior commits. Reject an invalid acknowledgment batch as a unit. Keep storage and lock failures separate. |
| [CLI contract](../../specs/implementation/cli-contract.md#failure-cases) | Preserve exit codes, write certainty, safe diagnostics and recovery actions. Go packages must work without a terminal. |

## Current architecture

The [platform](../../../architecture/approved/independent.calm.json) and [embedded registry](../../../architecture/approved/embedded.calm.json) stay unchanged. Both options use the same [Level 3 components](../../../architecture/approved/transaction.calm.json). Only the Go contract between application operations and domain rules changes. The diagram shows the proposed flow. Production behavior remains unverified.

### Current-state diagrams

```mermaid
flowchart TD
    R[Reader result] --> A{Application checks coverage}
    A -->|Gap| G[Record attempt and keep baseline]
    A -->|Complete| T[Evaluate against current records]
    T -->|Success| D[Commit delta and observation]
    T -->|Incomplete evidence| G
    T -->|Other error| S[Abort attempted update]
```

The application rechecks registration and scope under lock before writing. A discarded stale response cannot update even the attempt record. A failed attempt write is a storage failure.

## Options at a glance

| Option | Consumer needs | Cost |
| --- | --- | --- |
| [A. Named errors](#option-a) | Choose a recovery action with `errors.Is`. | The caller supplies operation context. Evidence errors also carry coverage gaps. |
| [B. Typed error](#option-b) | Extract a category and a specific field with `errors.As`. | Each producer must supply consistent field names and maintain the public type. |

## Option A

Define three sentinel errors in `pkg/tracking`. Keep the existing function signatures.

```go
var (
    ErrInvalidInput       = errors.New("invalid tracking input")
    ErrIncompleteEvidence = errors.New("incomplete evidence")
    ErrInvalidState       = errors.New("inconsistent saved tracking state")
)
```

Wrap an error only when the extra context helps a caller. For example, `fmt.Errorf("evaluate build links: %w", &EvidenceError{Gaps: gaps})` lets a caller distinguish incomplete evidence after wrapping.

One case needs more detail. Only tracking can detect a cycle that spans saved and incoming builds. The [CLI needs the affected signals](../../specs/implementation/cli-contract.md#scope-and-pages). Keep that information on the evidence error using existing `source.Gap` values.

```go
type EvidenceError struct {
    Gaps []source.Gap
}

func (e *EvidenceError) Error() string { return ErrIncompleteEvidence.Error() }
func (e *EvidenceError) Unwrap() error { return ErrIncompleteEvidence }
```

Every incomplete evaluation returns a nonempty `*EvidenceError`. A caller that only needs the category uses `errors.Is(err, tracking.ErrIncompleteEvidence)`. The application can retrieve details through a wrapper.

```go
delta, err := tracking.Evaluate(ctx, current, next)
if err == nil {
    return saveDelta(delta)
}
var evidence *tracking.EvidenceError
if errors.As(err, &evidence) && len(evidence.Gaps) > 0 {
    return recordGaps(evidence.Gaps)
}
return err
```

These application callbacks save the observation and delta together or record only the incomplete attempt. A successful gap write still yields partial coverage. No tracking function writes to storage.

Preserve verified gaps on direct input. For newly detected inconsistencies, return `incomplete_read` once per affected signal with a count of distinct affected resources. For example, a cycle between two check executions yields `{Signal: "checks", Code: "incomplete_read", Affected: 2}`. Use `item` for an untrusted identity and discard the mismatched facts. Return owned, sorted gaps. Never mutate the reader result.

### Failure and recovery

Classify failures by where the evidence became unreliable. Use the same rules for both options.

| Condition | Go outcome | Application behavior |
| --- | --- | --- |
| Complete result with failed CI | Valid delta, nil error | Show the failure. A complete check exits 0. |
| Reader reports a gap | `source.Result.Gaps`, nil reader error | Skip evaluation. Preserve verified details and prior baseline. Report partial coverage, exit 3. |
| Invalid request, such as an empty acknowledgment selection or unknown objective mode | `ErrInvalidInput` | Reject the entire operation. User input errors exit 2. A programming error inside the application exits 1. |
| Incoming result has a gap, lacks required facts or identifies a different item | `ErrIncompleteEvidence` | Defend direct Go callers. Discard mismatched facts. Preserve the baseline and report incomplete coverage for the requested item. |
| Saved baseline alone is invalid, or saved build links already contain a cycle | `ErrInvalidState` | Stop the update. Report a local failure, exit 1. Preserve records for inspection. Never reset automatically. |
| Saved and incoming links are valid separately but form a cycle together | `ErrIncompleteEvidence` | Record an incomplete attempt, exit 3. Keep prior findings and acceptance. |
| Evaluation stops because its context ended | Preserve `context.Canceled` or `context.DeadlineExceeded` | Stop work. Exit 130 for a handled interrupt. A remote timeout on a live context remains a reader gap. |
| Lock, write or commit fails | Registry error | Report operational failure, exit 1. Inspect local state before retrying an uncertain write. |

Check for cancellation before work and during comparison. During evaluation, validate caller arguments, then saved state, then incoming evidence, then their relationships. A saved-state defect therefore cannot masquerade as a retryable provider gap. A reader gap skips evaluation entirely. It makes no claim about saved-state integrity. The application still follows [command precedence](../../specs/implementation/cli-contract.md#failure-cases) across items. Unknown errors fail the operation. Never classify an error by its text.

`Progress(mode, members)` cannot tell where a slice came from. Reject conflicting members as invalid arguments. If the application loaded that conflict from saved records, it reports a local failure and preserves the records. If a caller proposed conflicting members, reject the request before writing. A stale preview remains a conflict (exit 4).

### Package convention

Each package owns the conditions its callers can act on. Reuse `source.ErrInvalidRef` for an unsupported reference and the standard context errors for cancellation. Keep a single recoverable category per rule error. Use `%w` only for causes that callers may rely on. Keep provider messages, credentials and raw payloads out of public errors.

The application knows the operation, selected IDs and origin of each argument. It supplies those details to the interfaces. For example, it can distinguish a foreign change ID from an expired ID before calling `Acknowledge`. The CLI owns JSON codes and exit status. The TUI can show the same recovery choices without parsing CLI output.

## Option B

Use one typed error with a machine-readable category and an optional field. Both options follow the [same flow](#current-state-diagrams) and [recovery rules](#failure-and-recovery). Context errors still propagate independently.

```go
type RuleError struct {
    Kind  string
    Field string
    Gaps  []source.Gap
}

func (e *RuleError) Error() string { return e.Kind }

var problem *tracking.RuleError
if errors.As(err, &problem) && problem.Kind == "invalid_input" {
    // The caller can highlight problem.Field.
}
```

The type and method belong to `tracking`. The last three lines illustrate a separate caller. Require the same gap details as A for incomplete evidence. Define stable values for `Kind` and `Field` before adoption. Allow only known field names. This option helps when only the rules know which field failed. It duplicates context when the application already validated the selection.

## Rationale

Option A gives callers a stable way to classify failures across packages. Keep the errors local to the package that detects them. A shared error package would add a dependency to both `source` and `tracking` without a common consumer requirement.

Revisit B if several categories need structured fields that only tracking can supply. Keep the existing `errors.Is` matches available to callers.

### Verification and rollout

No stored schema or command format changes. Before publishing the Go API, the maintainer should run these checks.

| Check | Expected result |
| --- | --- |
| Wrap each error twice and vary the surrounding text. | Exactly one expected category matches. Context cancellation and deadline expiry remain distinct. |
| Compare a cycle in saved links with a cycle created by combining valid histories. | Local failure versus partial evidence. Neither updates the baseline. |
| Combine invalid saved links with a mismatched incoming identity in a direct evaluation. Separately return a reader gap. | The direct call returns `ErrInvalidState` and a zero delta. The reader gap skips evaluation. |
| Wrap a cycle error twice. Compare a stale preview with conflicting saved membership. | Recover the check gap and its count. The preview exits 4. The saved conflict exits 1. |
| Mix a valid ID with an expired ID. Cancel a refresh after one item commits. | No partial acknowledgment. The completed item survives cancellation. |
| Fail a gap write and inspect both interfaces. | Operational failure takes precedence. Both interfaces preserve write certainty and omit raw provider data. |
| Replay a large history while checking cancellation. | No additional provider calls. Measure transaction duration and acknowledgment latency against [DEC-009](../../decisions/009-transaction-boundary.md). |

## Open questions and review

| Question | Owner | Next check |
| --- | --- | --- |
| How should the CLI report a caller deadline without a handled interrupt? | CLI maintainer | Verify the command contract before exposing a deadline option. Preserve the Go error in either case. |
