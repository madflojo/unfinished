# Working on Unfinished

Unfinished is a Go command-line tool for people and coding agents.
Its goal is to show which GitHub pull requests need attention across
sessions. Callers decide who acts. PR tracking is still planned.

## Start here

- To understand the product, read the [README](README.md) and the
  [product requirements](docs/prds/001-unfinished.md).
- To find your task, open the [delivery plan](docs/specs/implementation/delivery.md).
- To choose a package, use the [ownership table](#where-to-make-a-change)
  and the [architecture decisions](https://github.com/madflojo/unfinished/tree/main/docs/decisions).
- Before opening a PR, [check the change](#check-the-change).

Read the task spec and decisions before editing. Keep each PR to one verifiable change.
Ask the owner before changing an accepted package boundary.

## Write code that is easy to review

- Start with the caller and the smallest change that meets the task.
  Reuse existing code or the standard library before adding a dependency.
- Prefer a constructor when a type needs configuration or dependencies.
  For example, `cli.New` takes the output streams once and `CLI.Run` reuses them.
  Keep a useful zero value easy to use.
- If a helper relies on one type’s state, consider a method on that type.
  Export it only when a caller outside the package needs it.
- Separate setup, execution and result checks with blank lines in longer
  functions and tests. Keep an operation next to its error check.
- Document exported APIs. For private helpers, explain constraints or
  behavior a caller might miss, such as who must close a stream. Clarify
  ambiguous fields. Skip comments that repeat the code.
- Keep each rule in one place. Link tool instructions to the shared guide
  and read tool versions from the existing project files.

## Where to make a change

The executable currently provides help, version and shell completion through `pkg/cli`.
The [package layout](docs/specs/implementation/project-layout.md) also covers planned packages.
Add a package only when the task needs it.

| Owner | Responsibility |
| --- | --- |
| [main.go](main.go) | Connect process input, output and exit status to the CLI. |
| [pkg/cli](docs/specs/implementation/cli.md) | Parse arguments and render text, JSON and exit codes. Follow the [CLI contract](docs/specs/implementation/cli-contract.md). |
| [pkg/tui](docs/specs/implementation/tui.md) | Handle keys and screen updates. Call the same application operations as the CLI. |
| [pkg/app](docs/specs/implementation/app.md) | Select work, call readers and coordinate registry transactions. |
| [pkg/source](docs/specs/implementation/source.md) | Define the reader and shared work item, evidence and gap types. |
| [pkg/source/github](docs/specs/implementation/github.md) | Fetch GitHub data and translate it into shared types. |
| [pkg/tracking](docs/specs/implementation/tracking.md) | Compare observations and decide which changes need acknowledgment and which objectives are complete. |
| [pkg/registry](docs/specs/implementation/registry.md) | Store state in SQLite and verify commits. |

Reuse source types across packages. Keep provider response types inside the adapter.
Use sentinel errors for failures callers need to distinguish. Wrap with `%w`
and match with `errors.Is`. Update examples when an exported API changes.

### Keep package dependencies small

These limits apply to direct and indirect production imports within Unfinished.

- Keep `pkg/tracking` independent of adapters. It may import only `pkg/source`.
- Keep concrete providers, `pkg/registry`, `pkg/cli` and `pkg/tui` out of
  `pkg/app`. Wire concrete implementations in the executable.
- Keep `pkg/source/github` usable without `pkg/app`, `pkg/registry`,
  `pkg/cli` or `pkg/tui`.

## Check the change

Run these checks from the repository root. Use the Go version in [go.mod](go.mod),
a C compiler for race tests, Make, the [pinned golangci-lint version](.golangci-lint-version)
and npm with npx for Markdown.

- `make all` builds the executable, checks formatting, runs vet
  and lint, then runs package tests with race detection and executable acceptance
  tests. It writes `unfinished` in the repository root. Keep that binary out of Git.
- `npx --yes markdownlint-cli@0.47.0 README.md AGENTS.md REVIEW.md --disable MD013`
  checks all three guides. CI currently lints only the README.

Follow the [testing spec](docs/specs/implementation/testing.md) for success
and failure cases. Report the revision, checks, results and anything you could
not verify. Check the [required CI jobs](docs/decisions/014-maintainability.md)
on the latest revision, including for documentation changes.

### Verify offline shell completion

Use both [CI jobs](.github/workflows/tests.yml) to check shell completion.
A local `make tests` can skip missing shells. It does not block network access
on Linux or Windows.

- On Linux, install Bash, Zsh, Fish, PowerShell and strace. Run `go mod download`
  first. If your system permits unprivileged user namespaces, run
  `unshare --user --map-root-user --net -- env CI=true make tests`.
  Otherwise use the Linux CI job. After downloading dependencies, it runs
  the tests without external network access and traces the shell and its
  children for registry and network calls.
- On macOS, the tests sandbox the CLI and shells even outside CI. The sandbox
  stops outbound IP connections and reads of the seeded registry. A missing
  file can return a lookup error before the sandbox sees the request.
  Each shell also runs with a registry link to a missing target. The
  sandbox can intercept the link lookup even when the CLI ignores the
  missing target. Only Linux traces attempts against a completely absent path.

## Review and authority

Use the [review checklist](REVIEW.md) to verify findings and report gaps.

Follow the repository's live review rules and [required checks](docs/decisions/014-maintainability.md).
Copilot and CodeRabbit advise reviewers. Use the permissions assigned for
any publish, merge or other write.
