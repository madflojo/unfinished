# Review Unfinished pull requests

Use the [review checklist](../REVIEW.md). Compare the latest revision with
its target branch. For a stacked PR, focus on what this layer changes.
Find the task in the [delivery plan](../docs/specs/implementation/delivery.md)
and check its acceptance criteria. Avoid requesting features assigned to later tasks.

## What to check

- Trace production imports against the [package map](../AGENTS.md#where-to-make-a-change).
  Check indirect imports too. Within Unfinished, tracking may depend only on
  `pkg/source`. Keep provider response types inside their adapters.
- Check compatibility with existing callers, examples and the
  [CLI contract](../docs/specs/implementation/cli-contract.md).
  A failed build on a tracked PR can still be a successful status check.
  Keep JSON free of progress messages and terminal controls.
- For refresh changes, check that partial reads preserve pending work and
  concurrent acknowledgments. Offline reads must make no network requests.
  Compare coverage gaps across the CLI and TUI when both support the operation.
- Look for tests covering success, failure and recovery. Check relevant fuzz
  properties and benchmarks. Distinguish a skipped check from a passing one.

## How to report a finding

Identify the changed file and line. Link the rule or contract, describe the
expected and observed behavior, explain the impact and give steps to reproduce.
State which checks you could not run and why. Distinguish predictions from
results you verified. Recheck fixes on the latest commit.

Copilot reviews are advisory. Every PR requires
[independent human review](../docs/decisions/015-review-authority.md).
Only the maintainer decides whether to merge.
