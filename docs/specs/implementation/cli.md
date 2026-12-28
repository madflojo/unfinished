---
id: IMPL-010
title: "CLI adapter"
status: draft
owner: "Unfinished project owner"
---

# IMPL-010 — CLI adapter

## Scope and inputs

This draft defines how a Go caller runs one Unfinished command through `pkg/cli`. The adapter translates arguments into an application request, writes the response and returns an exit status. The executable selects the interface and owns process termination. Help, version and completion run locally. Application-backed commands are planned.

- [PRD-001](../../prds/001-unfinished.md#fr-034) requires structured results, predictable exits and safe interruption. [FR-040](../../prds/001-unfinished.md#fr-040) covers completion.
- [DEC-007](../../decisions/007-cli-and-terminal.md) selects Cobra. [DEC-010](../../decisions/010-project-layout.md) places it in the [CLI package](project-layout.md#implementation-map).
- The [component model](../../../architecture/approved/transaction.calm.json) connects `cli` to application operations through `cli-to-operations`.

Use the [shared application interface](app.md#package-class-and-method-interfaces) for operations, progress and write outcomes.

## Implementation map

| Proposed location | Responsibility | Contract |
| --- | --- | --- |
| `main.go` | Select CLI or terminal browser, connect streams and supply a runner with lazy access to settings and adapters. | [Launch rules](cli-contract.md#choose-the-interface) |
| `pkg/cli/root.go` and command files | Build the command tree, validate syntax and construct one typed action. | [Invocation](#behavior-and-invariants) |
| `pkg/cli/json.go` and `text.go` | Render the same application result in the requested format. | [Output](#render-the-result) |

## Behavior and invariants

1. Detect a standalone `--json` before the argument separator `--`, even after an unknown option. This selects the response format only. Validate the entire invocation, including repeated flags. A value such as `--name=--json` cannot select JSON.
2. Build a fresh Cobra tree per call. Set `SilenceErrors` and `SilenceUsage`. Supply an explicit argument slice even when empty. Capture help and generated scripts in memory. No command handler writes directly to process streams or executes an operation during parsing.
3. Check arity, flag combinations, bounds and required values. Track occurrences before scalar values can overwrite each other. Preserve explicit false values and reject duplicate trust overrides for the same normalized authority. Reject unsupported commands, including implicit aliases. Generate suggestions only from public definitions.
4. Serve help, version and shell completion locally. Empty arguments reaching this package mean help. For work commands, put the typed operation in `app.Request.Action` and explicit registry and trust overrides in `Options`. Keep output format and motion settings local. Pass every selector and batch ID in one request. Never expand a scope, follow a cursor or apply a preview automatically.
5. Before any insecure text request, write the [trust warning](cli-contract.md#https-trust) to diagnostics. Stop if the warning fails. In JSON, include the selected authorities in the response instead. Call `Execute` once. The runner resolves configuration, validates references and owns all effects. Never make a second call to complete a partial result.

The executable supplies a runner that routes `config show` and `config set` to local settings. It routes `doctor` to an online account check for the requested host. Neither path opens the registry. Only work operations need the application service and its registry.

### Render the result

Use explicit output fields for each operation. Preserve application order, totals, freshness, gaps, recovery instructions and write evidence. Never derive counts from a page or infer success from an empty list. Render discarded and placeholder rows from their allowed fields only.

For example, a verified status row with no checks has `"ci":{}`. Missing CI evidence requires `"ci":null` and a gap. The text equivalent distinguishes “No checks” from “Checks unknown” and identifies the recovery step. A verified failure retains its count after acknowledgment.

- **JSON.** Encode the complete object with one trailing newline before writing to `out`. Use the same envelope for parser errors and local commands. Send nothing to `diagnostics`. Never append a second object after a failed write.
- **Text.** Write linear results to `out`. Send warnings, progress and errors to `diagnostics`. Preserve full IDs and distinguish saved facts from fresh observations. Escape control characters. Use validated links and typed recovery actions. Never interpolate raw parser errors, credentials, remote bodies or untrusted arguments into diagnostics.

### Show progress

Only interactive text requests need a progress callback. While a fetch is slow, display [FR-036 progress](../../prds/001-unfinished.md#fr-036) on one transient diagnostics line. Use completed and total counts when available. Otherwise name the current step. Use static progress for plain mode, reduced motion or insufficient width.

The callback replaces the latest progress snapshot without waiting on a writer. One renderer owns the line. Stop animation when fetching ends. Stop and join the renderer and clear the line before writing a result or returning. Cancellation never waits for a final animation cycle.

## Service interfaces

[IMPL-001](cli-contract.md#service-interfaces) owns the command grammar, [versioned JSON](cli-contract.md#structured-output) and [exit semantics](cli-contract.md#failure-cases). Changes to those contracts require corresponding transcript tests. The Go API below remains provisional.

## Package, class, and method interfaces

Create one CLI and pass each command without the executable name.

```go
cmd := cli.New(cli.Config{Version: version, Stdout: out, Stderr: diagnostics})
code := cmd.Run([]string{"version"})
```

`New` copies the configuration. Each call to `Run` starts with fresh flags.
The caller owns both writers. A missing writer returns exit 1 when the command
needs that stream. Concurrent calls require concurrency-safe writers.
`RunLocal` remains available for existing callers.

Local commands need no registry, network connection or application runner.
When adding application commands, connect the runner and cancellation context
without initializing those dependencies for local commands.
`Run` never reads stdin, closes streams, changes the caller’s arguments or exits the process.

For terminal progress, the executable may supply a diagnostics writer with these additional methods. Ordinary writers get plain, noninteractive output.

```go
TerminalWidth() int
Presentation() (plain, reducedMotion bool)
```

`TerminalWidth` returns zero unless both outputs are terminals. `Presentation` supplies environment, preference and default values in [precedence order](cli-contract.md#help-settings-and-completion). Explicit flags override these values. Query presentation only for interactive work. If settings are unavailable, suppress motion and let the runner report any configuration failure.

Call `runner.Execute(ctx, request)` with a cancellable child of the supplied context. The optional `request.Progress func(app.Progress)` receives serialized updates outside transactions. `Fetching` brackets a read. `Completed` and `Total` describe progress. Render the returned `app.Result` using `Outcome`, `Write`, `Err` and the operation payload. Only this result establishes durable effects.

## Datastores

The adapter owns no storage. The runner supplies [registry and settings operations](cli-contract.md#datastores). Rendering cannot acquire locks or change acknowledgment state.

## Failure cases

| Trigger | Response | State and recovery |
| --- | --- | --- |
| Invalid syntax | Return 2 with a safe field diagnostic. | No runner call. Correct the invocation. |
| Application result | Map `ok` to 0, `failed` to 1, `invalid` to 2, `partial` to 3, `conflict` to 4 and `cancelled` to 130. | Preserve the returned write state. An unknown write requires exit 1 and inspection, even after interruption. |
| Handled interrupt | If already cancelled before dispatch, return 130 without dispatch. During execution, signal cancellation and wait for the runner’s result. | Retain confirmed, uncertain and unchecked work. Never replace a returned failure with a context error. Finish writing an already finalized response if possible. |
| Short write or writer error | Return 1. Cancel outstanding work if progress fails. Stop using the failed stream. | Output can be truncated after commit. Follow [offline reconciliation](cli-contract.md#failure-cases) before retrying. |

## Verification

Use an external `cli_test` example, a recording runner and separate buffers. Run `go test -race ./pkg/cli` after implementation. These checks are planned.

| Scenario | Expected evidence |
| --- | --- |
| Run `status --offline --json` through the planned adapter with a saved gap. | One offline request, one decodable object with a gap, empty diagnostics and exit 3. |
| Run `status --bad --json`, then `--json status --bad` and `status --limit 1 --limit 2`. | Exit 2 each time. Both JSON errors decode. No runner call or leaked flags between calls. |
| Run help and completion with a runner that fails the test if called. | Local output only. Compare all four shells with [IMPL-001 fixtures](cli-contract.md#verification). |
| Replay the [mixed check](cli-contract.md#default-status-summary) in text and JSON. | Same coverage, IDs and exit 3. No active terminal escapes from supplied data. |
| Block a fetch, cancel after a confirmed write, then repeat with an uncertain write. | Renderer stops before output. Exits 130 and 1 respectively. No second request. |
| Fail the insecure warning, then separately truncate JSON after a committed operation. | Exit 1 both times. Zero calls for the warning failure and one for the truncated response. No fallback output. |

## Rollout and recovery

Before freezing the adapter, replay [process transcripts](cli-contract.md#rollout-and-recovery) against the executable with redirected and terminal streams. Block release on mismatched effects, stream contamination or incompatible exits. Use the previous compatible binary and inspect saved state after lost output.

## Open questions

- [ ] **Q-001 — Which command defaults and response fields become stable?**
  - **Blocks** — Freezing parser defaults and golden transcripts.
  - **Owner and method** — The project owner reviews the [process questions](cli-contract.md#open-questions) against representative caller workflows.
  - **Resolution** — Pending in [IMPL-001](cli-contract.md).
