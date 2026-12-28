---
id: IMPL-002
title: "Go project layout"
status: draft
owner: "Unfinished project owner"
---

# IMPL-002 — Go project layout

## Scope and inputs

Build one executable from the module root. Put the reusable packages under `pkg/`. An external program must be able to evaluate a change without starting Unfinished, contacting GitHub or opening SQLite.

The owner approved [option A.2](../../proposals/architecture/project-layout.md#option-a2) in [DEC-010](../../decisions/010-project-layout.md). Package APIs remain under review. This draft maps the [approved components](../../../architecture/approved/transaction.calm.json) to Go packages. It preserves the [CLI contract](cli-contract.md), [terminal boundary](../../decisions/007-cli-and-terminal.md) and [transaction rules](../../decisions/009-transaction-boundary.md). The executable and local CLI commands are implemented.

## Implementation map

Add each file when its first behavior exists. The filenames illustrate where to start. Keep tests beside the code they exercise.

```text
unfinished/
  main.go
  go.mod
  go.sum
  pkg/
    cli/        root.go  add.go  status.go  ack.go  json.go  text.go
    tui/        model.go  update.go  view.go
    app/        register.go  refresh.go  acknowledge.go
    tracking/   item.go  change.go  objective.go  rules.go
    source/     reader.go  evidence.go
      github/   client.go  checks.go  reviews.go
    registry/   sqlite.go  transaction.go  migrations/
  architecture/
  docs/
```

| Location | Responsibility | Dependency rule |
| --- | --- | --- |
| `main.go` | Connect streams, cancellation, terminal detection and constructors. Supply readers by configured host and account. Select CLI or TUI. Return the process exit code. | Only this package wires concrete adapters to application operations. Defer opening resources until the selected operation needs them. |
| `pkg/cli` | Parse commands, render text or compact JSON and map outcomes to exits. | Use Cobra here. Call the [application contract](cli-contract.md#package-class-and-method-interfaces). |
| `pkg/tui` | Manage keyboard input, selection, motion and browser state. | Use Bubble Tea here. Call the same operations directly. Never parse CLI output. |
| `pkg/app` | Select scope, fetch observations, request transactions and return typed results. Consume the shared reader and define the store interface. | Import `source` and `tracking`. Accept adapters through interfaces. Keep GitHub clients, SQL and terminal types out of operation signatures. |
| `pkg/tracking` | Compare `source.Result` values. Decide what changed, what remains pending and what satisfies an objective. | The only permitted Unfinished import is `pkg/source`. Keep provider adapters and I/O outside the rules. |
| `pkg/source` | Define the [work item reader](source.md), reference, evidence and gap types. | Keep provider-specific response types in the adapters. |
| `pkg/source/github` | Use a host-bound transport for HTTP requests and pagination. Convert GitHub results and gaps to observations. | Implement `source.Reader`. Keep application, storage and presentation dependencies out of the adapter. Keep GitHub response types private. Follow the [field selection rules](github.md#data-selection). |
| `pkg/registry` | Own SQLite access, embedded migrations, locking and commit verification. | Implement the store consumed by `app`. Keep SQL types private. |

The arrows in the [component view](../../proposals/architecture/project-layout.md#current-state-diagrams) represent runtime calls. At compile time, `app` consumes interfaces. The adapters implement them. The application never imports its adapters.

## Behavior and invariants

1. The root chooses CLI or TUI using the [launch rules](cli-contract.md#choose-the-interface). Only the executable can terminate the process.
2. Both interfaces submit typed requests to `app`. A refresh selects active registrations and calls the reader for each configured host and account before acquiring a write lock.
3. Inside the registry transaction, `app` rechecks identity, generation, scope and evidence revision. It passes current records and the complete `source.Result` directly to [`tracking.Evaluate`](tracking.md#package-class-and-method-interfaces). It records partial attempts separately and skips comparison.
4. The registry commits the result. The calling interface renders it after the transaction ends.

For example, a passing rerun can arrive while another caller accepts the original failure. The rules must preserve that acceptance and record the verified resolution. Put the matching rule in `pkg/tracking/rules.go`, GitHub normalization in `pkg/source/github/checks.go` and JSON formatting in `pkg/cli/json.go`.

## Service interfaces

[IMPL-001](cli-contract.md#service-interfaces) owns commands, output and exit codes. The GitHub reader uses the [approved read-only access model](../../decisions/003-github-access.md). Reusing a package requires no service or running CLI process.

## Package, class, and method interfaces

### Package contract index

Each major package owns a separate implementation specification. Define its exported Go signatures, inputs, results, errors, side effects, cancellation, concurrency, compatibility and conformance checks before callers depend on it. Record omissions explicitly when a concern does not apply. A provider must satisfy both the shared reader contract and its provider contract.

| Package | Contract scope | Specification |
| --- | --- | --- |
| `pkg/source` | Read one work item and distinguish complete, partial and failed reads. | [IMPL-003](source.md) and [IMPL-005](evidence.md) (drafts) |
| `pkg/tracking` | Define rule inputs, change identity, acknowledgment and objective rules. | [IMPL-006](tracking.md) (draft) |
| `pkg/source/github` | Validate references, use the configured transport, paginate and normalize GitHub evidence. | [IMPL-004](github.md) (draft) |
| `pkg/registry` | Specify transactions, locking, identity, retention and recovery. | [IMPL-007](registry.md) (draft) |
| `pkg/app` | Specify operation inputs, selection, orchestration and commit outcomes. | [IMPL-009](app.md) draft |
| `pkg/cli` | Define the Go adapter, streams, flags and outcome mapping. | [IMPL-010](cli.md) draft. [IMPL-001](cli-contract.md) owns the process contract. |
| `pkg/tui` | Define construction, messages, selection, cancellation and terminal restoration. | [IMPL-011](tui.md) draft |

### Proposed boundaries

| Package or symbol | Declaration or contract | Caller guarantee |
| --- | --- | --- |
| Root | `package main` with `func main()` | Wires dependencies and owns process lifetime. |
| `cli.New` and `(*CLI).Run` | [CLI entry point](cli-contract.md#package-class-and-method-interfaces) | Configure the version and writers once. Each invocation returns an exit status. |
| `pkg/app` | [Runner.Execute, Request and Result](cli-contract.md#package-class-and-method-interfaces) | Shares typed operations across interfaces. The registry can import application contracts. The source adapter needs no application dependency. |
| `pkg/tracking` | Export tracking state, change and objective types with deterministic evaluation functions. | Reuse the [source types](source.md#package-class-and-method-interfaces) for references, work items and evidence. |
| `pkg/source/github`, `pkg/registry`, `pkg/tui` | Export constructors for the reader, store and terminal model as their operations land. | Callers supply dependencies. No package starts work at import time. |

The approved Go module path is `github.com/madflojo/unfinished`. The tracking package will be available at `github.com/madflojo/unfinished/pkg/tracking`. Keep implementation details unexported. Document the supported use of each exported operation and provide an example from an external test package. Callers should pin a tested version. Only APIs explicitly marked stable carry a Go compatibility guarantee. The CLI follows its own [compatibility contract](../../prds/001-unfinished.md#p-006).

## Datastores

| Store | Owning package | Access and recovery |
| --- | --- | --- |
| [Embedded registry](../../decisions/004-embedded-registry.md) | `pkg/registry` owns SQLite connections, transaction handling and embedded files under `migrations/`. | Keep SQL types inside the adapter. Verify uncertain writes before retrying. The layout introduces no data migration. |

## Failure cases

| Trigger | Required behavior | Recovery |
| --- | --- | --- |
| A package opens the database during import. | Fail the isolation test. | Move initialization to explicit construction or first use. |
| A delayed GitHub response arrives after a clear. | Discard stale evidence. Preserve the clear. | Return the [scope recovery result](cli-contract.md#scope-and-pages). |
| A package change breaks an external example. | Stop release checks. | Restore a promised stable API or update the example and document the change for an unstable API. |

## Verification

The [testing draft](testing.md) proposes two importable test helpers. Only test code uses `pkg/source/mock` and `pkg/source/readertest`. Each may import only `pkg/source` from this module. External tests in `tests/acceptance` run the executable without importing project packages.

The maintainer runs these checks once the corresponding code exists. No runtime result is available yet.

| Requirement | Check | Expected evidence |
| --- | --- | --- |
| External reuse | Use a separate temporary Go module with a local replacement for Unfinished. Import each package. Pass a synthetic `source.Result` directly to `tracking.Evaluate`. | The example works with no credentials, registry or terminal. Importing any package has no side effects. |
| Dependency direction | Check direct and indirect production imports against the [three targeted rules](../../proposals/architecture/maintainability.md#automated-checks). | Reject forbidden paths from `pkg/tracking`, `pkg/app` and `pkg/source/github`. Report the full offending path. Review other imports manually. |
| [Interface parity](../../prds/001-unfinished.md#nfr-007) | Use synthetic responses from `pkg/source/github/testdata/` and output fixtures from `pkg/cli/testdata/`. | CLI and TUI produce the same IDs, gaps and durable effects. |
| [Recovery](../../decisions/009-transaction-boundary.md) | Interrupt a refresh before and after commit. Separately retry the same acknowledgment from another process. | No partial observation or duplicate acceptance. A fresh process verifies the committed state after each interruption. |
| [Distribution](../../prds/001-unfinished.md#fr-049) | Run `go install .` with an isolated `GOBIN`. Invoke the installed executable with `--help`. | The installed name is `unfinished` with the platform suffix where applicable. Help opens no registry and sends no requests. |

## Rollout and recovery

Introduce the module with the first working command. Add the other packages as their behavior lands. Before publication, correct any import cycle or installation mismatch and rerun verification. After publication, preserve the executable path. Document any package moves and migration steps before release.

## Open questions

- [x] **Q-001 — Which module path should callers use?**
  - **Resolution** — The project owner approved `github.com/madflojo/unfinished` for the root module. After publication, the source installation command will be `go install github.com/madflojo/unfinished@latest`.
  - **Verification** — Once the executable and packages exist, check the installed command name and import a package from a separate Go module.
