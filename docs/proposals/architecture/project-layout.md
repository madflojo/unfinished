---
id: ARCH-PROP-005
title: "Go project layout for Unfinished"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-005 — Go project layout for Unfinished

## Outcome

The project owner selected [A.2](#option-a2) in [DEC-010](../../decisions/010-project-layout.md). Keep `main.go` at the module root and group reusable packages under `pkg/`. [IMPL-002](../../specs/implementation/project-layout.md) describes the proposed package contracts.

## Requirements and constraints

| Source | Constraint |
| --- | --- |
| [Go](../../decisions/006-implementation-language.md) and [distribution](../../prds/001-unfinished.md#fr-049) | Build a single executable for each supported platform. Keep source installation predictable. |
| [CLI and TUI](../../decisions/007-cli-and-terminal.md) | Isolate Cobra and Bubble Tea. Both interfaces call the same application operations. |
| [CLI contract](../../specs/implementation/cli-contract.md#choose-the-interface) | Choose the interface from arguments and terminal capabilities. Help and completion must work without opening the registry. |
| [Transaction boundary](../../decisions/009-transaction-boundary.md) | Fetch GitHub data before acquiring the write lock. Evaluate rules against current records inside the transaction. |
| [Independent tests](../../prds/001-unfinished.md#nfr-007) | Exercise rules without GitHub, SQLite or a terminal. |

## Current architecture

At `0df98db`, Unfinished has an approved design and a draft CLI contract. No production Go module or running implementation has been observed.

### Affected architecture levels

| Level | Approved model | Effect of all three options |
| --- | --- | --- |
| 1. Platform | [Independent callers](../../../architecture/approved/independent.calm.json) and [coordination](../../../architecture/approved/coordinator.calm.json) | Callers still decide when to run Unfinished and who acts. |
| 2. Service and deployment | [Local process](../../../architecture/approved/embedded.calm.json) | One binary reads GitHub and shares the local registry. |
| 3. Implementation | [Application components](../../../architecture/approved/transaction.calm.json) | Map existing responsibilities to Go packages. Runtime dependencies and data ownership stay the same. |

### Current-state diagrams

![Approved design. The CLI and TUI share operations that fetch evidence and evaluate rules in a registry transaction.](../../assets/components/transaction.png)

The [refresh sequence](components.md#refresh-after-an-acknowledgment) applies to every layout. The diagram shows runtime calls. A Go package can call an adapter through an interface without importing the adapter.

### Work item sources

All three layouts use the [same reader contract](../../specs/implementation/source.md). In A.2, `pkg/source` defines how to read one item. Its subpackage `pkg/source/github` implements that contract for GitHub pull requests. The root supplies the reader to the application. The reader cannot acknowledge work or decide whether an objective is complete.

A second pull request provider could return the same normalized evidence. An issue tracker could use a different evidence type without inventing a merge state. Supporting another kind of work also requires its own rules, storage and interface review. Version one covers GitHub pull requests only.

## Options at a glance

| Layout | Main benefit | Main cost | CALM view |
| --- | --- | --- | --- |
| [A.1. Root command, internal packages](#option-a1) | Short install path and compiler-enforced import boundary | External Go programs cannot reuse the packages directly. | [Shared view](#current-state-diagrams) |
| [A.2. Root command, importable packages](#option-a2) | Group reusable packages under `pkg/` | Consumers can depend on implementation details. | [Shared view](#current-state-diagrams) |
| [C. Command under cmd](#option-c) | Leaves the root available for a library and separates future binaries | Longer source install path and another directory today. | [Shared view](#current-state-diagrams) |

### What comparable projects do

Compare the executable location and the packages other Go programs can import. A letter identifies the closest layout on those two dimensions. Qualifiers identify where a project differs.

| Source | Closest option | Observed layout | Lesson for Unfinished |
| --- | --- | --- | --- |
| Benjamin Cane, [How to Structure a Go Command-Line Project](https://medium.com/swlh/how-to-structure-a-go-command-line-project-788c318a1d8c) (2020) | [A.2, flat variant](#variant-with-top-level-packages) | A minimal root entry point calls an application package. Small projects can expose packages directly at the top level. | Keep the short install path and testable core. Decide package visibility separately. |
| Crush [entry point](https://github.com/charmbracelet/crush/blob/main/main.go) and [root command](https://github.com/charmbracelet/crush/blob/main/internal/cmd/root.go) | [A.1](#option-a1) | Root `main.go` calls `internal/cmd`. The root command imports application and UI packages. | One binary can support commands and a rich terminal UI. Keep startup wiring separate from command handlers. |
| Lazygit [entry point](https://github.com/jesseduffield/lazygit/blob/master/main.go) and [application](https://github.com/jesseduffield/lazygit/blob/master/pkg/app/app.go) | [A.2](#option-a2) | Root `main.go` delegates to `pkg/app`, which imports Git commands, configuration and the terminal UI. | Closest directory match. Keep the same short install path. In Unfinished, wire the UI in `main` so importing `pkg/app` leaves terminal dependencies out. |
| [gh-dash](https://github.com/dlvhdr/gh-dash), [root command](https://github.com/dlvhdr/gh-dash/blob/main/cmd/root.go) and [go-gh](https://github.com/cli/go-gh) | [A.1](#option-a1) with an external library | The executable lives at the root. The dashboard imports its own internal TUI and configuration alongside the external `go-gh/v2/pkg/repository` library. | Closest workflow match. A GitHub client can reuse a narrow package independently of another tool’s UI. Keep `pkg/source/github` usable without either interface. |
| Grafana k6 [entry point](https://github.com/grafana/k6/blob/master/main.go), [command wrapper](https://github.com/grafana/k6/blob/master/cmd/execute.go) and [extension API](https://grafana.com/docs/k6/latest/extensions/create/javascript-extensions/) | [A.1](#option-a1) with public extension packages | Root `main.go` calls `cmd.Execute()`. The wrapper delegates to `internal/cmd`. Extensions register through `js/modules`. | A project can expose a small integration surface while keeping command internals private. This suits a defined extension model. Unfinished currently needs direct package reuse. |
| K9s [entry point](https://github.com/derailed/k9s/blob/master/main.go) and [root command](https://github.com/derailed/k9s/blob/master/cmd/root.go) | [A.1](#option-a1) with a top-level command package | Root `main.go` calls `cmd.Execute()`. The command imports internal client, configuration and view packages. | A root executable and a separate command package can coexist. `pkg/cli` already provides this separation for Unfinished. |
| Helm [entry point](https://github.com/helm/helm/blob/main/cmd/helm/helm.go) and [Go SDK](https://helm.sh/docs/sdk/gosdk/) | [C](#option-c) entry point and [A.2](#option-a2) packages | The command lives under `cmd/helm`. External consumers and the CLI share `pkg/action`. Helm documents SDK compatibility. | A documented SDK adds a maintenance commitment. Start with importable packages and make any future stability promise explicit. |
| GitHub CLI [entry point](https://github.com/cli/cli/blob/trunk/cmd/gh/main.go) and [PR status](https://github.com/cli/cli/blob/trunk/pkg/cmd/pr/status/status.go) | [C](#option-c) entry point, mixed visibility | The executable in `cmd/gh` imports `internal/ghcmd`. PR status lives in `pkg/cmd/pr/status`. | Organize commands by task. Start with a file per task until a command warrants a package. |
| Moov Financial [ACH](https://github.com/moov-io/ach/blob/master/cmd/achcli/main.go) and [ISO 8583](https://github.com/moov-io/iso8583#cli) | [C](#option-c) entry point with a root library | Both provide importable libraries. ACH's `cmd/achcli` imports the root library. ISO 8583 installs its command from `cmd/iso8583`. | Keep domain behavior usable without a CLI. A reusable library can also live below the root. |

Five of the nine CLI projects use a root executable. Four place their commands under `cmd/`, counting the two Moov projects separately. This count excludes the article and the go-gh library. Lazygit is the closest match for A.2. Helm illustrates a separate decision about what to support across releases. The directory name alone establishes no compatibility guarantee.

These examples describe individual projects. The [Go module guide](https://go.dev/doc/modules/layout) documents both installation forms and the import restrictions on `internal` packages.

### How to read the trees

Each tree uses the same example files. The directory above each group determines its import path. The examples use the approved Go module path. Tests live beside their source files in every layout. After publication, the first two options would install with `go install github.com/madflojo/unfinished@latest`.

## Option A

Both variants put the executable at the root. They differ in which packages external callers can import.

### Option A.1

**Internal packages**

Place the six package directories under `internal/`. Keep the [same runtime responsibilities](#current-state-diagrams) and a short installation path. This prevents other modules outside the parent tree from importing the packages. It fails the owner’s reuse requirement.

```text
unfinished/
  main.go
  go.mod
  go.sum
  internal/
    cli/        root.go  add.go  status.go  ack.go  json.go  text.go
    tui/        model.go  update.go  view.go
    app/        register.go  refresh.go  acknowledge.go
    tracking/   item.go  change.go  objective.go  rules.go
    source/     reader.go
      github/   client.go  checks.go  reviews.go
    registry/   sqlite.go  transaction.go  migrations/
  architecture/
  docs/
```

An external caller cannot import `github.com/madflojo/unfinished/internal/tracking`. Choose A.1 only if that restriction is desirable.

### Option A.2

**Importable packages**

Keep the [same components](#current-state-diagrams) and make each package importable. The original proposal placed them beside `main.go`. Grouping them under `pkg/` gives contributors one place to find reusable packages. For example, a Go program can import `github.com/madflojo/unfinished/pkg/tracking` to evaluate a recorded observation.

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
    source/     reader.go
      github/   client.go  checks.go  reviews.go
    registry/   sqlite.go  transaction.go  migrations/
  architecture/
  docs/
```

The [implementation map](../../specs/implementation/project-layout.md#implementation-map) assigns each responsibility. Package authors must document which exported operations callers can use. An exported Go API can change between versions unless its documentation promises stability.

#### Variant with top-level packages

This variant of A.2 shortens `github.com/madflojo/unfinished/pkg/tracking` to `github.com/madflojo/unfinished/tracking`. It provides the same import access and adds six directories to the repository root.

```text
unfinished/
  main.go
  go.mod
  go.sum
  cli/        root.go  add.go  status.go  ack.go  json.go  text.go
  tui/        model.go  update.go  view.go
  app/        register.go  refresh.go  acknowledge.go
  tracking/   item.go  change.go  objective.go  rules.go
  source/     reader.go
    github/   client.go  checks.go  reviews.go
  registry/   sqlite.go  transaction.go  migrations/
  architecture/
  docs/
```

## Option C

### Put the executable under cmd

Move only `main.go` from A.1 to `cmd/unfinished/main.go`. Keep the [same components](#current-state-diagrams) under `internal/`. The root can later host an importable package as in Moov's projects. Adding a library would require its own API and compatibility review.

```text
unfinished/
  cmd/
    unfinished/
      main.go
  go.mod
  go.sum
  internal/
    cli/        root.go  add.go  status.go  ack.go  json.go  text.go
    tui/        model.go  update.go  view.go
    app/        register.go  refresh.go  acknowledge.go
    tracking/   item.go  change.go  objective.go  rules.go
    source/     reader.go
      github/   client.go  checks.go  reviews.go
    registry/   sqlite.go  transaction.go  migrations/
  architecture/
  docs/
```

C as drawn also restricts external imports. Moving its six package directories to `pkg/` would allow reuse while preserving the separate executable path.

The installed command still runs as `unfinished`. Source users would install `github.com/madflojo/unfinished/cmd/unfinished@latest`. Release jobs would build `./cmd/unfinished`. This satisfies the distribution requirements if every job targets that directory. It becomes attractive when the project needs several executables or a root library.

## Rationale

The original recommendation favored A.1 because the CLI was the only known consumer. The owner wants other Go projects to be able to reuse packages from the first release, even without a known consumer. A.2 preserves the short installation path and allows that reuse. Grouping packages under `pkg/` keeps the module root small. The [CLI compatibility rules](../../prds/001-unfinished.md#nfr-008) remain in effect.

### Verification and rollback

| Concern | Maintainer check before release |
| --- | --- |
| Performance and availability | With no registry or credentials, run help and completion. Expect zero database opens and network calls. Measure startup and refresh separately. |
| Recovery and observability | Test interrupted refresh and acknowledgment retries separately. Compare durable IDs, gaps and exit codes across interfaces where applicable. |
| Maintainability | Inspect each package’s direct imports with `go list -json ./...`. Run `go test ./...`. Verify that the rules pass with no network, database or terminal. |
| Security | Keep credentials inside the host-specific reader. Test hostile responses and verify that synthetic secrets never enter saved state or output. |
| Distribution | Build either A variant with `go build -o unfinished .` and C with `go build -o unfinished ./cmd/unfinished`. Exercise the installed binary on each supported platform. |

These checks are planned. Before publication, changing layout requires moving source files, adjusting imports and repeating the checks. After publication, preserve existing install paths or publish migration instructions. No option requires a registry migration.

## Module path

The owner approved `github.com/madflojo/unfinished`. The [layout specification](../../specs/implementation/project-layout.md#open-questions) records the installation and import checks.

## Related artifacts

- [CLI contract](../../specs/implementation/cli-contract.md) defines command behavior and the proposed Go interfaces.
- [Component proposal](components.md#option-a) shows the accepted refresh path and its concurrency tradeoffs.
