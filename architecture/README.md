# Unfinished architecture

## Engineering principles

Use these checks when reviewing a change. The [product principles](../docs/prds/001-unfinished.md#principles) define what callers can rely on. The linked decisions and specifications give the details.

| Principle | Review check |
| --- | --- |
| Design packages for reuse. | Can another Go module evaluate a recorded observation without opening a database or starting a terminal? Document exported behavior and any stability guarantees. The [layout draft](../docs/specs/implementation/project-layout.md#verification) proposes an external import test. |
| Give each domain concept one authoritative Go representation. | Check who owns the type before adding a struct. `source` defines observed facts. [Tracking](../docs/specs/implementation/tracking.md#package-class-and-method-interfaces) uses `source.Result` directly and owns changes and objective progress. `app` coordinates operations and `registry` persists records. Keep wire, storage and display formats at their boundaries. |
| Use sentinel errors for every failure category that callers need to distinguish. | Define the sentinel in the package that detects the failure or reuse an existing sentinel, including context errors. Verify that `errors.Is` still matches after wrapping. When callers need [structured details](../docs/specs/implementation/tracking.md#error-contract), expose them through `errors.As` and preserve the sentinel. Never branch on error text. |
| Give each rule one implementation. | Run the same evidence through the CLI and TUI. Compare selected IDs, status facts, gaps and durable effects under [NFR-007](../docs/prds/001-unfinished.md#nfr-007). Changing a renderer must leave those results intact. |
| Keep external effects explicit. | Importing a package should start no work. Verify that [offline inspection](../docs/prds/001-unfinished.md#fr-027) makes no GitHub requests and leaves observations and acknowledgments unchanged. |
| Separate observation from responsibility. | After a caller accepts a failed build, verify that the failure stays visible. Callers decide who acts. Only [verified resolution](../docs/decisions/002-global-acknowledgment.md#when-github-resolves-a-blocker) clears the failure. |
| Recheck state before committing. | Delay a GitHub read while another caller accepts work or clears a registration. Verify that the [transaction](../docs/decisions/009-transaction-boundary.md#decision) preserves the acceptance and discards invalidated evidence. Keep network calls outside the lock. |
| Make uncertainty visible. | Deny access to one signal. Verify that [both interfaces](../docs/prds/001-unfinished.md#fr-050) show the gap, retain verified facts and never infer success from missing data. |
| Test success, failure and recovery at both layers. | For each behavior, can a reviewer find a successful case and a failure case? Check errors, output and saved state. Show how a caller recovers when a retry is possible. Use named Go table cases for repeated checks in packages and [executable tests](../docs/specs/implementation/testing.md#table-driven-executable-tests). |
| Separate tests by purpose. | Keep ordinary tests, fuzz targets and benchmarks in [separate Go files](../docs/specs/implementation/testing.md#test-file-names) for both packages and the executable. Use `<subject>_test.go`, `<subject>_fuzz_test.go` and `<subject>_bench_test.go` respectively. |
| Fuzz inputs and benchmark representative work. | For each major package and the executable, identify a [fuzz target and a benchmark](../docs/specs/implementation/testing.md#coverage-by-layer). What must remain true for unexpected inputs? Which workload, size and cost does the benchmark measure? Preserve failing inputs as regression cases. |

## Generate the architecture overview

Project Blueprint generates four views from the approved Common Architecture Language Model (CALM) files listed in `architecture/handbook.json`. Two views show independent and coordinated use. The other two show the local registry and the application components. The project context in `architecture/project-context.json` links selected requirements to the embedded registry model.

From the repository root, use Node.js 26.15 or later in the 26.x series and a Project Blueprint installation with its locked dependencies installed. Set `BLUEPRINT` to the skill directory.

```sh
BLUEPRINT="$HOME/.codex/skills/project-blueprint"
out="$(mktemp -d)" &&
node "$BLUEPRINT/scripts/build.mjs" "$PWD" architecture/handbook.json "$out/site" &&
echo "$out/site/index.html"
```

Open the printed path in a browser. Select an approved architecture view to see its diagram. For alternatives and tradeoffs, see [DEC-008](../docs/decisions/008-platform-boundary.md#options-considered), [DEC-004](../docs/decisions/004-embedded-registry.md#options-considered) and [DEC-009](../docs/decisions/009-transaction-boundary.md#options-considered).

The default build reads the committed revision. Append `--draft` to the Node command to preview working changes.

When the PRD changes, check the projected statements against their source sections before updating the review hashes. A change to an approved model requires a new approval for the changed content.
