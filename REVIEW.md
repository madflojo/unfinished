# Review a pull request

As a review agent, try to find a real input or sequence of events that
breaks the change. Then try to prove your finding wrong.

## Does the change solve the problem simply?

Compare the latest commit with its target branch. For a stacked PR, review
only the new layer. Read the [task and its acceptance criteria](docs/specs/implementation/delivery.md).
Trace a caller through the changed code to the result a user sees.

- What could you delete without losing required behavior? Check for an
  existing helper, a standard library function or a simpler control flow
  before suggesting a new dependency, interface or configuration option.
- Which caller needs the abstraction today? If two paths implement the same
  rule, check whether they can share it. If they only look alike, find out
  whether they must change together before asking for a shared helper.
- Does the caller repeat setup that a constructor could handle once?
  Would a method make it clearer which type owns the behavior?
  Check who needs the operation before suggesting an export.
- Can a reader tell who owns the data and handles errors? Check the
  [package boundaries](AGENTS.md#where-to-make-a-change), including indirect
  imports. For example, flag `pkg/app → helper → pkg/source/github` even
  if the helper hides the provider. Wiring the provider in `main` is valid.
  Trace uncertain paths with `go list -deps -json ./...` for each relevant
  build configuration. Match the target OS, architecture, build tags and
  cgo setting. For example, setting only `GOOS=darwin` on Linux can omit
  cgo files. For macOS builds that use cgo, check on macOS with `CGO_ENABLED=1`.
  Report which configurations you checked and what remains unverified.
  For each violation, name the import path and the rule it breaks.
- Keep provider types in adapters. Check that callers can still
  match wrapped sentinel errors with `errors.Is`.
- Explain what the simpler version preserves. A shorter implementation that
  drops cancellation, input validation or recovery fails the same review.
- Can you scan the [logical steps](AGENTS.md#write-code-that-is-easy-to-review)
  and tell what each helper promises? Ask for a comment when a caller
  could miss a constraint or side effect. Name the risk, such as closing
  a stream the caller still needs. Skip requests to restate obvious code.

## What would break it?

Choose cases that apply to the diff. Read the implementation and the
assertions before relying on a passing test.

- **CLI and TUI.** Try empty input, invalid flags, redirected output and
  cancellation. Can a script parse stdout and rely on the exit code?
  Does the terminal recover after an error?
- **Refresh and storage.** What if a page is missing, a request times out
  or an acknowledgment arrives during a refresh? An unknown result must
  not erase a known failure. Accepting a failure must not mark it fixed.
- **Privacy.** Trace credentials and private data through logs, errors
  and subprocesses. Check whether an offline operation can contact GitHub.
- **Tests.** Look for success, failure and recovery cases. Would the test
  still pass if you removed the fix? Try that in a disposable checkout.
  Check relevant fuzz properties and benchmarks before accepting a claim
  about unusual inputs or speed.
- **CI.** Could a required check pass without running its tests? Try an
  empty test selection or a missing dependency. For an executable test,
  confirm that the built command ran and that the test checked its output.

## What did you verify?

Use the [project checks](AGENTS.md#check-the-change) and inspect CI on the
reviewed commit. State what you could not run. A skipped check proves nothing.

Lead with the highest-impact defect. Give the changed file and line, the
rule, the trigger, the expected and observed results, and the consequence.
Check existing guards and callers for counterexamples. Withdraw findings
that do not hold up. Separate unverified risks and optional simplifications
from defects. If you find no defect, say so and name any gaps.

### Example finding

Suppose a PR imports `fmt` and adds `fmt.Println("starting")` as
the first statement in `main`. Run
`go test -count=1 -run '^TestVersion$/^json$' ./tests/acceptance`
on the base and on that change.

> `main.go:16`: `unfinished version --json` prints
> `starting` before the JSON object. The [CLI contract](docs/specs/implementation/cli-contract.md#structured-output)
> requires one JSON object. A script cannot decode the first byte.
> Remove the startup message.
