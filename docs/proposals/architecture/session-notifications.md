---
id: ARCH-PROP-011
title: "Notify a local coding session when an objective changes"
status: draft
owner: "Unfinished project owner"
---

# ARCH-PROP-011 — Notify a local coding session when an objective changes

## Decision needed

Use option B. Unfinished owns the watch. A coding agent uses the Unfinished
skill to register an objective and subscribe its session. An optional local
server checks GitHub and contacts that session when work needs attention
or the objective completes. The agent spends no turns polling. The server
still uses GitHub requests and needs an awake machine.

The owner selected this direction. Review the delivery permissions and
retention rules below before changing [DEC-008](../../decisions/008-platform-boundary.md).
The CLI and TUI continue to work without a server or coordinator.

Queue notices by default. Codex can store a message for a later turn.
An adapter may start a turn when the user explicitly opts in and sets a
turn limit for the watch. Claude Code can resume a conversation and run a
turn immediately. If the adapter cannot guarantee passive delivery, keep
a queue-only notice pending.

## Options at a glance

| Option | Who runs checks and sends notices? | What the user operates |
| --- | --- | --- |
| A. External coordinator | An existing local scheduler and script | A schedule, recipient mapping and delivery history outside Unfinished |
| B. Local watcher | Unfinished while the watch process runs | One optional process and explicit watches in the existing registry |

## Requirements and constraints

[FR-051 through FR-053](../../prds/001-unfinished.md#fr-051) propose scoped
checks, notices for verified changes and visible delivery results.
Neither design assigns work, merges PRs or requires a network listener.
Both can miss a change that appears and disappears between successful checks.

## Current architecture

### Affected architecture levels

[DEC-008](../../decisions/008-platform-boundary.md) gives callers control of
timing and session contact. Option B changes those Level 1 responsibilities.
The [Level 2 registry](../../../architecture/approved/embedded.calm.json)
stays local. Process ownership and storage changes need Level 2 review.
Level 3 must define adapter behavior before implementation.

### Current-state diagrams

The [approved model](../../../architecture/approved/coordinator.calm.json)
describes the intended boundary. At revision `0078ec6` the executable has
no watch or delivery command.

```mermaid
flowchart LR
    accTitle: Caller initiated checks
    accDescr: A coordinator requests status and contacts the coding session separately.
    C[Coordinator] -->|Request status| U[Unfinished]
    U -->|Read| G[GitHub]
    C -->|Contact independently| S[Session]
```

## Detailed comparison

### Option A — External coordinator

#### Candidate CALM state by level

Keep the approved [Level 1 coordinator](../../../architecture/approved/coordinator.calm.json).
The operator owns any new scheduler state.

#### System or container view

```mermaid
flowchart LR
    accTitle: Operator owns the watch
    accDescr: A timed script keeps delivery state and calls both CLIs.
    T[Local timer] --> C[Script]
    C --> D[(Delivery records)]
    C --> U[Unfinished] --> G[GitHub]
    C --> R[Agent CLI]
```

#### Sequence or interaction view

```mermaid
sequenceDiagram
    participant C as Scheduled script
    participant U as Unfinished
    participant R as Agent CLI
    C->>U: Refresh objective and inspect history
    U-->>C: Verified changes and gaps
    C->>C: Check recipient and prior attempts
    C->>R: Send new event ID
    R-->>C: Report result
```

#### Requirement fit

A timer frees the agent from polling. Each operator must implement consent,
recovery and deduplication. A script comparing only pending counts would
miss a replacement failure. It needs stable change IDs and a way to
recognize repeated completions.

#### Components, contracts and data

The script consumes the [CLI contract](../../specs/implementation/cli-contract.md).
It owns the mapping to the local CLI and must protect its own delivery records.
Verify that history exposes every required transition before relying on this path.

#### P.R.O.M.S. impact

| Concern | Effect and check |
| --- | --- |
| Performance | Measure duplicate GitHub reads across overlapping scripts. |
| Availability | Stop the timer and verify manual checks still work. |
| Resiliency | Kill the script after sending. Verify it holds uncertain attempts. |
| Observability | Correlate timer failures with change IDs in two histories. |
| Maintainability | Test each script against changes to CLI output. |
| Security | Verify script permissions and recipient binding for each installation. |

#### Failure and recovery

A missed timer leaves stale status. Inspect the last successful check and
refresh manually. If the script loses its delivery log, reconcile before
sending again. Rebuilding a log from pending counts can repeat work.

#### Transition and rollback

Run the script in observation mode against synthetic changes first.
Enable one destination after checking its event IDs. Disable the timer
and retain the log for reconciliation to return to manual checks.

#### Risks and unresolved assumptions

The operator needs a reliable timer and a recoverable history cursor.
Choose A if an existing coordinator already supplies both.

### Option B — Optional local watcher

#### Candidate CALM state by level

The [Level 1 candidate](../../../architecture/candidates/session-notifications.calm.json)
shows independent callers with a local agent CLI boundary. The optional
coordinator remains available as shown in the approved model. A shared service across machines remains out of scope.

#### System or container view

```mermaid
flowchart TB
    accTitle: Local watches and independent callers
    accDescr: Both paths share tracking and the local registry. Only the watcher dispatches notices.
    A[CLI or TUI] --> U[Unfinished tracking]
    S[Session with Unfinished skill] -->|Register and subscribe| A
    W[Local Unfinished server] -->|Refresh due watches| U
    U -->|Read via HTTPS| G[GitHub]
    U <--> D[(Local registry)]
    W <-->|Claim and record| D
    W -->|Instruction and JSON| R[Local agent CLI]
    R -->|Queue by default, turn by opt-in| S
```

#### Sequence or interaction view

```mermaid
sequenceDiagram
    participant S as Session with skill
    participant W as Local server
    participant U as Unfinished tracking
    participant D as Registry
    participant R as Agent CLI
    S->>U: Register objective and subscribe via CLI
    U->>D: Save authorized session binding and baseline
    W->>U: Refresh due objective
    U->>D: Commit change and pending notice together
    W->>D: Recheck watch and claim one eligible event
    D-->>W: Event ID and authorized destination
    W->>R: Send instruction and JSON outside transaction
    alt Passive queue, the default
        R->>R: Queue the event for this session
    else Explicit opt-in with allowance remaining
        R->>S: Resume with the event
        S->>U: Check event and current objective via CLI
        U-->>S: Current facts and gaps
        S-->>R: Finish the turn
    end
    alt Receipt received
        R-->>W: Queued or turn completed
        W->>D: Record receipt
    else Receipt lost
        W->>D: Hold for reconciliation, outcome unknown
    end
    opt Queued event when the session later resumes
        R->>S: Deliver queued event
        S->>U: Check event and current objective via CLI
        U-->>S: Current facts and gaps
    end
```

#### Requirement fit

Run one optional local process, provisionally `unfinished serve`. A watch
does not start the process. No inbound listener is needed. A user can
still check a single PR, refresh an objective or inspect saved data offline.

Use [madflojo/tasks](https://github.com/madflojo/tasks) to schedule one
periodic scan in the server. Read due watches from the registry on startup
and on each tick. Skip overlapping scans. Bound concurrency, share reads
of the same PR and respect GitHub rate limits. Give other due objectives
a turn before retrying a failure. The registry retains the schedule and
delivery history across restarts. The timer only triggers a scan.

For example, a build fails on one of two required PRs. A manual check
discovers it first. The watcher sends one notice for that change even
if its next poll sees the same failure. Once both PRs merge, it sends a
separate completion notice. The session reads current status before acting.

#### Components, contracts and data

Use the [existing registry](../../specs/implementation/registry.md) and
[tracking rules](../../specs/implementation/tracking.md). Save each notice
with the transition, including transitions observed by ordinary callers.
Key it by watch generation and stable transition ID. A new completion
after reopening has its own ID. Drain pending notices even when every
PR has stopped monitoring.

A committed claim reserves the notice and, for a turn, one unit of the
watch's remaining allowance. At runtime handoff, enforce the current watch
generation, consent, objective membership, event relevance and retention
deadline. Order handoff against revocation and objective cleanup. If the
objective expires or is cleared before handoff, expire the notice without
invoking the runtime. If handoff wins and its outcome is unknown, retain
the attempt and any reservation for reconciliation. A worker timeout
alone cannot release the claim or reservation. Keep delivery pending on
an adapter that cannot enforce this boundary.

**Register the destination.** The skill uses the CLI to register an objective
and request a watch under the user's policy. Match the platform and native
session ID to the Unfinished session. Verify the local account, workspace
and access to the objective. Reject mismatches even if the UUID matches.
A new subscription defaults to passive queueing. Record the user's
explicit opt-in and limit for a subscription that can start turns.
A repeated subscription preserves the watch generation, baseline and
remaining allowance. Revocation invalidates the generation. A later
subscription must obtain fresh permission.

**Deliver the event.** Send this fixed instruction and one JSON object
as a single message through a trusted executable. Pass the destination
separately. Keep provider text, credentials and shell commands out of the
message. The local runtime may send the message to a model provider.

> Use the Unfinished skill to check this event against the registered
> objective and determine the next permitted action.

A failure points to the exact change.

```json
{"event":"needs_attention","id":"e9","objective":"o7","item":"p12","change":"c8"}
```

Completion applies to the whole objective.

```json
{"event":"objective_completed","id":"e10","objective":"o7"}
```

**Handle the event.** When the session runs, the skill looks up the event
by ID through the CLI. Verify the destination and watch generation, then
refresh only the relevant scope. Never reuse an event ID for a new watch.
Before acting, the skill must claim the event once in the registry, even
for completion. This claim is separate from a delivery receipt or a change
acknowledgment. Stop on an unknown, stale or already claimed event.
If a turn stops after claiming, reconcile its work before another attempt. Defer if the
necessary evidence or permission is missing. The session decides what to
do within its existing authority. Delivery never acknowledges a change.

**Future example.** An issue approval could eventually trigger a build
session. First define which signal counts, who can approve, which revision
they approved and how revocation works. Recheck approval and execution
permission before starting work. This proposal covers PR objectives only.

| Adapter | Scratch invocation | Evidence to record |
| --- | --- | --- |
| Codex | `codex queue --thread UUID --message TEXT` | Queue receipt for this thread. No claim that a turn ran. |
| Claude Code | `claude -p --resume UUID --tools "" --output-format json TEXT` | Successful result for the selected session. This starts a turn. With tools disabled, it cannot run a status check. |

#### P.R.O.M.S. impact

| Concern | Effect and check |
| --- | --- |
| Performance | Measure API cost, notification delay and manual status latency with thousands of PRs per [NFR-001](../../prds/001-unfinished.md#nfr-001). |
| Availability | Stop the watcher and verify independent access. Show the last successful watch check. |
| Resiliency | Pause one worker after claim, start a second and resume the first. Expect one claim and no blind resend. |
| Observability | Inspect last check, coverage gaps and delivery by event ID without storing prompts or model output. |
| Maintainability | Share tracking logic. Test each CLI adapter separately when its supported version changes. |
| Security | Verify local account, workspace and destination before dispatch. Deny mismatches and untrusted executable paths. Test with hostile PR content. |

#### Failure and recovery

| Failure | Visible result and recovery |
| --- | --- |
| GitHub is unavailable or rate limited | Retain verified state, show the gap and defer until eligible. Never infer completion. |
| Watch revoked or event obsolete | Recheck before dispatch. Cancel unsent work. Report any in-flight send that can no longer be recalled. |
| Missing executable or unverifiable recipient | Block delivery. Require explicit repair. Never fall back to a different account or session. |
| Crash after claiming or timeout after launch | On recovery, mark an abandoned attempt uncertain. Verify the sender stopped and inspect the destination before explicitly releasing or resending. A repeated turn can cost money. |
| Clear or retention expiry | Expire unsent notices with the objective. Keep uncertain attempts visible for reconciliation after cleanup. Retain the event ID, destination, and attempt state while omitting the removed objective payload. Never resend for a removed objective. Test both cleanup paths with a stopped watcher and a lost receipt. |
| Machine sleeps | Show stale status. Refresh after waking. Do not invent missed transitions. |

#### Transition and rollback

First compare locally recorded events with expected transitions without
dispatch. Then enable one explicitly authorized destination. Stop if any
notice repeats unexpectedly or crosses a recipient boundary. Stop the
watcher, revoke the destination and reconcile pending attempts. Keep the
registry available to the CLI. Test an older CLI against a watched registry before rollout. It must
either preserve the notice with each transition or refuse the write before
changing state.

#### Risks and unresolved assumptions

The maintainer must verify recipient identity, safe execution settings,
active-session behavior and bounded runtime on each supported platform.
If an adapter cannot enforce a requested mode, leave it unavailable.
Do not silently substitute a new turn for a queued message.

## Scratch implementation evidence

On macOS arm64, a Python harness created disposable sessions and served
synthetic model responses on loopback. It seeded each conversation with
a unique marker, sent a synthetic notice and checked for both strings in
the next request. No existing project session was targeted.

| Trial | Observed result | Limit |
| --- | --- | --- |
| Codex CLI 0.180.0 | Queue returned zero. No model request arrived until an explicit `codex exec resume`. The resumed thread included the marker and notice. | Idle queueing alone did not demonstrate automatic wake. |
| Busy Codex exec | Held a model response, queued a notice and released the response. The process exited after one turn with no request containing the notice. | No evidence of automatic wake or of how the desktop app behaves. |
| Claude Code 2.1.358 | Print mode resumed the same ID and returned a successful JSON result. The request contained both strings. | This ran a turn with tools disabled. It did not test attachment to a running terminal. |
| Random unknown UUID | Both commands exited 1. Neither sent the notice to the stub. | Test wrong account and workspace separately. |
| Repeat the identical message | Codex issued two distinct queue receipts. Claude ran twice and the second request contained two copies. | Neither receipt establishes exactly-once handling. |

The trial tested local CLI transport. It did not exercise the skill, the JSON examples or the scheduler. It did not run the proposed watcher,
a live model, a production GitHub check or a cross-process recovery test.
The first Claude stub rejected a query parameter. Matching the URL path
fixed the harness. The early failure also showed why the adapter must
inspect the CLI exit and error fields.

## Recommendation rationale

B removes the need for each operator to build a separate integration. Keeping transitions and notice records together simplifies recovery.
A is cheaper when an existing scheduler already handles delivery safely.
Leaving checks entirely manual preserves the baseline but still requires
someone to remember the next check.

## Owner decisions

- Queue notices by default. A watch may start turns with explicit opt-in
  and a user-set limit, once the adapter can enforce those conditions.
- Expire unsent notices when the objective is cleared or reaches
  [retention expiry](../../prds/001-unfinished.md#fr-045). Keep uncertain
  deliveries for reconciliation after cleanup.

## Open questions and review

| Question | Owner | Needed before |
| --- | --- | --- |
| Can each runtime prove the target and enforce its permissions while busy? | Adapter maintainer | Enabling the corresponding mode |

## Related artifacts

- [Platform decision](../../decisions/008-platform-boundary.md) remains in force.
- [Shared acknowledgment](../../decisions/002-global-acknowledgment.md) defines acceptance.
- [Application contract](../../specs/implementation/app.md) will need watch registration and event lookup before implementation.
