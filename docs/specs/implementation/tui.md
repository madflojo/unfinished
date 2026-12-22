---
id: IMPL-011
title: "Terminal browser"
status: draft
owner: "Unfinished project owner"
---

# IMPL-011 — Terminal browser

## Scope and inputs

Use the terminal browser to inspect saved pull requests (PRs), refresh a named scope and accept one pending change. This draft proposes the Go interface and keyboard controls for [FR-048](../../prds/001-unfinished.md#fr-048). Registration, batch acceptance and multi-field edits stay in the CLI.

[DEC-007](../../decisions/007-cli-and-terminal.md) selects Bubble Tea v2. The [component model](../../../architecture/approved/transaction.calm.json) connects `tui` to application operations through `tui-to-operations`. The [package layout](project-layout.md) keeps terminal events inside `pkg/tui`.

Use the [shared application interface](app.md#package-class-and-method-interfaces) for operations, progress and write outcomes.

## Implementation map

| Location | Responsibility | Proposed change | Contract |
| --- | --- | --- | --- |
| `main.go` | Select the interface and resolve preferences. | Supply terminal files and the shared runner. | [Launch rules](cli-contract.md#choose-the-interface) |
| `pkg/tui/model.go` | Own one browser session. | Construct the model, run commands and restore the terminal. | [Go API](#package-class-and-method-interfaces) |
| `pkg/tui/update.go` | Translate messages into state changes and requests. | Track selection, request identity and confirmation. | [Refresh](#refresh-without-moving-the-reader) |
| `pkg/tui/view.go` | Render a snapshot without side effects. | Fit content to terminal cells and escape external values. | [Presentation](#presentation-and-motion) |

## Behavior and invariants

### Inspect and accept a failed build

1. Run `unfinished` with all three streams attached to interactive terminals. Load saved status across sessions, including inactive items. Show the last attempt, last complete check, gaps, pending work and unresolved comments separately. Label carried facts as last known.
2. Press `f`, choose objective o1 and apply the filter. Suppose two active PRs match and only p7 has pending work. Choose the pending view. The refresh label still says which objective and that **all active PRs in scope** will be checked. IDs here are abbreviated.
3. Press `r` on the list. Both active PRs qualify. If p9 now lacks review access, keep its gap visible alongside p7. Show coverage for both even if only one row fits.
4. Select p7, press Enter, then `p`. Highlight the failed build c8 and press `a`. Show the preview with the full registry, item and change IDs, reason and “Accept for everyone sharing this registry?” Escape cancels without writing.
5. Preview again and press `y`. Submit only c8. After confirmed acceptance, reload local details. The failure remains visible. A later edit c9 stays pending. Verify with `unfinished show` followed by the full c8 ID and `unfinished pending --item` followed by the full p7 ID.

### Controls and position

| Key | Where | Effect |
| --- | --- | --- |
| Up, Down | List, picker or detail | Move one row or scroll one line. At a page boundary, read the adjacent page offline. |
| Enter | List or change row | Open local details for the highlighted ID. |
| `f` | PR list | Open a picker. Tab cycles current session, objective and status view. Arrows choose values. Enter applies all fields. Escape discards edits. |
| `h`, `p` | PR detail | Open item history or pending changes, including on inactive PRs. |
| Escape | Child view | Return to the parent, restoring its filters, highlighted ID and scroll position. |
| `r` | PR list or active PR detail | Refresh the list scope or just the displayed item within that scope. |
| `x` | During refresh | Cancel the check and remain in the browser. |
| `a`, then `y` | Pending row, then preview | Preview one change and confirm it. Enter never accepts. |
| `?` | Browser | Show controls and contextual examples such as `unfinished add https://github.com/example/lib/pull/42`. Never execute examples. |
| `q`, Ctrl+C | Any screen | Quit normally or interrupt, respectively. |

Show help and exit hints on every screen. Apply session and objective together. Offer saved views `all`, `pending`, `blocked` and `incomplete`. Follow [scope and pages](cli-contract.md#scope-and-pages) for inactive rows, mandatory gaps, sorting, counts and continuations. Keep the page start cursors for backward navigation. Show the visible range, total and how to continue. Never turn a page request into another check.

After reordering, locate the same full ID across saved pages and preserve its screen line where possible. If absent, clear the selection and explain why. Require a new selection before an item action. Keep an empty registry, no matches and no active targets distinct. Never substitute all sessions for a missing selector.

### Refresh without moving the reader

Only the Bubble Tea update loop changes screen state. Capture immutable selectors, view, target ID and a unique request number before starting each asynchronous command. Keep a separate view revision that changes on navigation, filter changes and reloads. Resizing only changes layout.

Allow one refresh or acceptance sequence at a time. Disable repeated starts while it runs. Keep local navigation available during refresh. Cancel obsolete local reads. A completion can replace content only if its request number, view revision and target still match. Never restore the cursor from the request. Use the current highlighted ID.

If a reader switches from o1 to o2, the o1 check may still commit. Show its outcome under o1 in a separate notice. Invalidate affected cached pages and reload the current selection offline. Never paint o1 rows over o2. Preserve recovery instructions even for obsolete views. Discard late progress and duplicate completions. Application operations own [transaction checks](../../decisions/009-transaction-boundary.md). Dropping a message cannot undo a commit.

Keep the preview tied to the exact pending ID and registry. Leaving the preview or losing the target invalidates confirmation. Ignore pasted input, key repeats and unrelated keys as confirmation. Enable `y` only after the full target and effect are visible. Revalidate through the runner on apply. Report `already_accepted`, `resolved` or `informational` without claiming a new acceptance.

### Presentation and motion

Show the list and controls from the first launch frame. Start the one-time wordmark only once rows are ready. Reveal the final D last. The first key ends the reveal and performs its normal action once. Never restart on resize, navigation or refresh.

During a slow fetch, show the [worker straightening the loose D](../../prds/001-unfinished.md#fr-036) alongside stable progress text. Use actual completed and total counts when known, otherwise name the step. Tag timer messages by animation and generation. Invalidate the generation when the wait ends or cancellation starts. Clear transient frames before results, errors or exit.

Use a static title and progress for plain mode, reduced motion or insufficient space. Wrap details and use stacked fields on narrow screens. Keep labels meaningful without color. If essential controls cannot fit, show resize and quit instructions and disable confirmation. Escape control sequences before layout. Treat PR text, links and session metadata as inert data. Never route input, open links or run commands from displayed content.

## Service interfaces

The browser uses the [same operations as the CLI](cli-contract.md#service-interfaces). Besides online status requested by `r`, use offline status, local selector lists, show, history, pending, page and single-ID acknowledgment preview and apply. No subprocess, direct GitHub client or separate protocol is required.

## Package, class, and method interfaces

Proposed additions to `github.com/madflojo/unfinished/pkg/tui`

```go
type Options struct {
    Plain         bool
    ReducedMotion bool
}

type Browser struct { /* private session state */ }

func New(runner app.Runner, options Options) *Browser
func (b *Browser) Run(ctx context.Context, in, out, diagnostics *os.File) int
```

`New` requires a non-nil runner and performs no I/O. Both options default to false. Supply resolved [preferences](cli-contract.md#service-interfaces). Call `Run` once with a live context and borrowed terminal files. It blocks until shutdown, leaves the files open and returns a process code to the caller.

The runner must allow local reads while a refresh is in flight. Call `runner.Execute(ctx, request)` with an `app.Request` and receive an `app.Result`. Use a child context per operation. Forward `Request.Progress` through a nonblocking, bounded mailbox. Keep the latest counts and distinguish successive fetches even if updates coalesce. Schedule a delayed frame only while `Fetching` remains true for that fetch. Deliver final results separately so progress cannot displace them.

On shutdown, stop accepting actions, cancel child contexts and timers, and join started operations. Make final results available to shutdown even if screen updates have stopped. Restore terminal modes, cursor and original screen on every return, including partial startup failure. Write any final recovery diagnostics after restoration. Only the executable exits.

## Datastores

| Store | Schema and access | Invariant | Recovery |
| --- | --- | --- | --- |
| [Registry](registry.md) | Existing operations only. No browser migration. | No transaction spans user input or rendering. | Reopen saved state and inspect history before retrying uncertain writes. |
| Browser memory | Selection, pages, request state and timers for one run. | No persistent cache or saved confirmation. | Rebuild from local reads on launch. |

## Failure cases

| Trigger | Visible result | State and recovery |
| --- | --- | --- |
| Partial check | Verified facts, last known values and named gaps | Preserve pending work. Follow the supplied retry action. |
| Scope changed or selector vanished | Redacted gap with no discarded details | Purge stale details. Reselect only the original scope when allowed. Inspect vanished selectors locally. |
| Expired page or rejected preview | Explain the conflict | Restart paging offline or request a fresh preview. Never replay an apply. |
| Unknown write | Show confirmed and uncertain IDs separately | Follow [offline reconciliation](cli-contract.md#failure-cases). Preserve the warning through exit. |
| Cancel or interrupt | Show completed and unchecked items where available | Keep confirmed writes. Stop scheduling checks. `x` permits a fresh request after completion. Ctrl+C or parent cancellation returns 130. |
| Terminal setup, output, restoration or fatal operation failure | Report the fault where possible | Attempt remaining cleanup. Return 1 ahead of interruption. Inspect saved history after lost output. |

Recoverable action errors stay in the browser. Normal quit returns 0. Follow [process precedence](cli-contract.md#failure-cases) for failure or interruption during shutdown.

## Verification

Use controlled requests and the [terminal acceptance harness](testing.md). These are planned checks.

| Requirement | Scenario | Expected evidence |
| --- | --- | --- |
| FR-048 | Launch with 200 PRs, press Down during reveal, filter, inspect history, resize and return. | One move, same ID and position where space permits, no GitHub requests. |
| FR-005 | Delay o1, switch to o2, then deliver o1 twice. Clear one item during the fetch. | Only active o1 targets requested. No cleared details, duplicate effect or selection jump. |
| FR-031 | Replay the worked example, race another acceptance and inject a later edit. | Escape writes nothing. Only c8 can be accepted. CLI and browser agree on pending work and failure. |
| FR-036 | Stall a fetch, send late frames, interrupt before and after commit, then invalidate a page. | Counts stay accurate, frames stop, committed IDs survive and restart stays offline. |
| NFR-006, NFR-007 | Inject terminal controls and pasted confirmation. Repeat at narrow widths, in plain mode and with reduced motion. | Inert content, no unintended write, static fallback and readable action labels. |
| Terminal lifecycle | Capture modes, cursor and screen before launch, after quit, interrupt and injected failures. | Restored state on usable terminals, correct exit and no surviving workers. |

### Terminal checks

Use a pseudo-terminal with the built executable. Press a key during launch and verify it acts once. Resize during a preview, then remove the target. Paste and repeated keys must never accept a stale selection. Cancel a refresh and deliver a late animation frame. Verify that motion stays stopped and the terminal returns to its previous mode on exit.

A simulation exercised eight confirmation sequences and 192 motion combinations. Only two combinations animated. All 64 JSON combinations suppressed motion. Verify key bindings, label fit and timing with keyboard users before fixing the defaults.

## Rollout and recovery

First exercise model transitions with a fake runner and clock under the race detector. Then compare the built binary with CLI fixtures in a pseudo-terminal on each supported platform. Record build, platform, sanitized screens, request traces and registry differences. Block release on scope expansion, unintended acceptance or broken restoration. Retain the previous compatible binary and use explicit CLI commands during recovery.

## Open questions

- [ ] **Q-001 — Which key bindings and motion settings work across supported terminals?**
  - **Blocks** — Final shortcuts, timing, colors and minimum animated width.
  - **Owner and method** — The project owner reviews the [worked example](#inspect-and-accept-a-failed-build) at representative sizes with keyboard users.
  - **Resolution** — Pending in [controls](#controls-and-position) and [motion](#presentation-and-motion).
