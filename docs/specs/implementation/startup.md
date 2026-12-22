---
id: IMPL-013
title: "Prepare the repository for its first executable"
status: draft
owner: "Unfinished project owner"
---

# IMPL-013 — Prepare the repository for its first executable

## Scope and inputs

Start with the README and Markdown lint. Add the Go module, Makefile and both workflows before the executable. The only Go source in this change is a root `doc.go` that declares `package main`. See the [delivery map](delivery.md) for dependencies and the [layout spec](project-layout.md) for the module path. All changes here are proposed.

## Implementation map

### R01 — Explain one PR from registration to resolution

The [global acknowledgment decision](../../decisions/002-global-acknowledgment.md) and [offline check example](cli-contract.md#check-one-session) define this walkthrough.

**Owner:** Documentation agent. **Files:** `README.md` and `.github/workflows/markdown.yml`. **Depends on:** Nothing for local drafting.

Keep the supplied logo, tagline, design status and links. Expand the existing failed-build paragraph into a short walkthrough. Label the example as planned behavior. Leave installation, new assets, generated pages, Go workflows and implementation out of this PR.

| When | What the reader should understand |
| --- | --- |
| A session registers a PR with a failed check | The first read establishes a baseline. The existing failure is pending, without a new failure event. |
| Another caller accepts it | Both callers see zero pending for that failure. The check still shows as failed. |
| A caller inspects the saved state offline | No network request occurs. The result describes the last verified state. |
| A refresh verifies a passing rerun | The check now shows success. History still records the earlier failure and acceptance. |

Run a pinned Markdown linter on `README.md` for every PR and push to main. Use read-only repository access and no secrets. Name the job `markdown-lint`. Run the same command locally. Verify the README passes and a temporary copy with a broken heading fails. Leave other Markdown files unchanged.

**Acceptance.** Ask an independent reader what changed after acceptance and what required a refresh. The reader must distinguish the two. Check the example against [FR-002](../../prds/001-unfinished.md#fr-002), [FR-004](../../prds/001-unfinished.md#fr-004) and [FR-027](../../prds/001-unfinished.md#fr-027). Render the README, follow each local link, confirm the image loads, run `git diff --check` and verify only the README and lint workflow changed. Reject any wording that suggests a release exists.

**Handoff.** Supply the rendered preview, the reader’s answers, checks run and the two-file diff. Correct the walkthrough if it gives an incorrect impression. The merge constraint below applies even to this task.

### C01 and C02 — Check each revision

Use the [workflow design](../../proposals/architecture/maintainability.md#proposed-github-actions-workflows) and [required checks](../../decisions/014-maintainability.md). Give C01 the job name `lint-linux`. C02 must report `tests-linux` and `tests-macos`. Activate both workflows in the same change as the Make targets. Pin actions and give each job read-only access to repository contents.

| Task | Files and scope | After | Independent proof |
| --- | --- | --- | --- |
| C01 | Add `go.mod`, `doc.go`, `Makefile`, `.golangci.yml` and `.github/workflows/lint.yml`. Run `make lint` on Linux for PRs and pushes to main. | R01 | Validate syntax, trigger names, pinned actions and read-only permissions. A missing target must fail. Use an isolated fixture with a failing target to check failure propagation. |
| C02 | Add `.github/workflows/tests.yml` alongside C01. Run `make tests` separately on Linux and macOS with fail-fast off. | R01 | Validate syntax, triggers, both job names and fail-fast settings locally. Run an isolated failing Make target and verify a nonzero exit. |

Run `make lint` and `make tests` on the module. Go reports no test files until contributors add them. In an isolated copy, introduce a formatting error, a lint violation, a compile error and a failing test in a new package. Verify each fails the appropriate target. Never substitute a successful placeholder command.

Before merging the CI baseline, the CI maintainer must demonstrate that a failed Linux job leaves the macOS result visible on an isolated test revision. Require all three jobs on the baseline and every subsequent revision. Neither workflow publishes artifacts. Test an actual docs PR and dependency PR once both workflows operate. Verify that failed, skipped, missing and cancelled results cannot authorize a merge. Record hosted enforcement separately from local syntax checks.

### B01 — Build and identify the first executable

Use the [Go layout](../../decisions/010-project-layout.md), [CLI libraries](../../decisions/007-cli-and-terminal.md) and [local build decision](../../decisions/012-distribution.md). Limit this change to adding CLI dependencies, `main.go`, version handling in `pkg/cli`, build and acceptance targets in the Makefile and corresponding tests. Exclude release packaging, storage, GitHub access and the terminal browser.

## Behavior and invariants

- `make build` produces a named `unfinished` executable with Go alone. Run it from a temporary directory without credentials or configuration.
- `version` prints the build and supported formats. With `--json`, return one [structured result](cli-contract.md#structured-output) with `text` and `write: "none"`. Both forms exit 0.
- `make lint` runs formatting checks, vet and the pinned linter. Inspect the three [import rules](../../proposals/architecture/maintainability.md#automated-checks) manually during initial setup. Add the automated check before introducing restricted dependencies.
- `make tests` builds the executable and runs both [test layers](testing.md). A missing binary, failed build or failure in either layer fails the target.

## Failure cases

An unsupported version argument must return exit 2 without creating files. A missing Make target must fail its job. A passing fixture proves that the workflow calls the target. It cannot establish that the project passed CI.

## Verification

Check the version formatter in Go. Exercise the installed binary with and without JSON, including an invalid argument. Capture stdout, stderr and exit status separately. Prove that failures in each test layer reach the job. Record the commit and results on both systems.

## Rollout and recovery

1. Prepare R01 locally. Before opening it, verify the [repository and Actions permissions](repository.md#github-configuration). Require `markdown-lint` and independent human review before its merge. Confirm the result came from the intended workflow on the reviewed revision.
2. Deliver C01 and C02 together. Keep Markdown lint required. Run the three Go jobs on pull requests and pushes to main. Verify their results on the baseline revision and require them in the effective rules before merge.
3. On B01, build the executable and add both test layers. Reuse the existing workflows and verify all required jobs on that revision.
4. If a required result is missing or broken, stop and repair the workflow. Preserve the previous protections until replacement checks are verified. Never bypass [human review](../../decisions/015-review-authority.md) or enable automatic merge.

## Keep the README current

The [delivery map](delivery.md) assigns R02–R07 to the first build, PR registration, acknowledgment, shared objectives, terminal browser and release. Take each task when its prerequisite is verified. One writer updates `README.md` at a time. Read the latest version before editing so independent milestones can land in either order.

For each change, distinguish what works in a checkout from what users can install. Keep unimplemented behavior labeled as planned. Run examples against the stated revision with disposable data. Remove private URLs, IDs and credentials. Render the Markdown, verify links and images, and run `npx --yes markdownlint-cli@0.47.0 README.md --disable MD013`. Include the example output and negative case in review evidence.

On every later change to public behavior, check affected examples and links in the same PR. If a rollback invalidates an instruction, remove or correct it with the rollback.
