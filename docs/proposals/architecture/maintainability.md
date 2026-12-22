---
id: ARCH-PROP-009
title: "Maintainability checks and code review"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-009 — Maintainability checks and code review

## Outcome

Start with [README lint](../../specs/implementation/startup.md#rollout-and-recovery). From the first Go change, [every PR](../../decisions/014-maintainability.md) must pass Linux lint and the full test suite on both Linux and macOS. Option B applies to the [three package boundaries](#automated-checks). Review other imports manually.

This proposal describes the GitHub Actions checks. The [testing strategy](testing-strategy.md) defines test organization. The [distribution decision](../../decisions/012-distribution.md) selects GoReleaser OSS for packaging. Publication remains separate.

## Requirements and constraints

| Source | What contributors need to preserve |
| --- | --- |
| [DEC-010](../../decisions/010-project-layout.md) and [NFR-005](../../prds/001-unfinished.md#nfr-005) | Other Go programs can reuse packages. Detection cases run offline without an agent. |
| [DEC-009](../../decisions/009-transaction-boundary.md) and [NFR-007](../../prds/001-unfinished.md#nfr-007) | Both interfaces use the same operations. Remote reads finish before the write lock. |
| [NFR-008](../../prds/001-unfinished.md#nfr-008) | Supported scripts retain selection, exit meanings, field types and effects. |

## Current architecture

At `7f8ca3a`, Unfinished has no Go module or automated checks. The [approved layout](../../decisions/010-project-layout.md) and [draft package rules](../../specs/implementation/project-layout.md#implementation-map) define which imports contributors need to check. The [workflow diagram](#proposed-github-actions-workflows) shows how the proposed checks fit into PR review.

## Options at a glance

| Option | Required checks before acceptance | Tradeoff |
| --- | --- | --- |
| A. Manual import review | Formatting, compilation, vet and independent review of the dependency graph | Least tooling. Each reviewer must trace indirect imports for every change. |
| B. Targeted import checks | Automate three package rules and review behavior independently | Catches forbidden paths consistently. Maintainers must keep rules aligned with package contracts. |
| C. Additional lint thresholds | B plus required complexity and duplication limits | Flags growing functions early. Arbitrary limits can encourage splitting a coherent rule or merging unrelated cases. |

All three require reviewers to verify offline behavior, interface parity and compatibility. For example, both interfaces can import the correct packages while only one silently drops a coverage gap.

## Adoption plan

Apply **B** when the first package boundaries exist. Use A during initial module setup. Defer C until recurring defects justify a specific rule and maintainers can measure false positives on real changes.

### Repository setup shared by all options

The [Tasks workflow](https://github.com/madflojo/tasks/blob/main/.github/workflows/lint.yml) pins the lint action to a commit. The [Testcerts configuration](https://github.com/madflojo/testcerts/blob/main/.golangci.yml) adds `misspell` and `revive` to the default Go linters. Start with those two conventions. Keep the same linter version and configuration locally and in CI. Review version changes in a separate PR.

| File or setting | Proposed behavior |
| --- | --- |
| `.golangci.yml` | Use the Testcerts v2 configuration. Run it on Go code and tests. Fail the check if the linter is missing or reports a violation. |
| `.github/dependabot.yml` | Check Go modules and GitHub Actions daily, as [Tasks](https://github.com/madflojo/tasks/blob/main/.github/dependabot.yml) does. Add other ecosystems only when the project uses them. Apply normal PR checks to updates. Leave automatic merging off. |
| GitHub Copilot and CodeRabbit | Configure both for PR review. Give each the same review criteria through its supported settings. Verify both on a sample PR. Record missing access separately from a review with no findings. |
| `AGENTS.md` | Map packages to their contracts and identify the commands for each change. Include sentinel errors, reuse of source types and the limits on agent actions. Link to `REVIEW.md`. |
| `REVIEW.md` | Give reviewers a common checklist and an example finding. List the affected contract, observed behavior, impact and reproduction steps. Record checks skipped and why. |

Every PR requires [independent human review](../../decisions/015-review-authority.md). Copilot and CodeRabbit provide advice. Neither bot can satisfy that requirement or authorize a merge. Omit scheduled Code Hunters.

### Contributor commands

Follow the [Testcerts Makefile](https://github.com/madflojo/testcerts/blob/main/Makefile) naming convention. Keep the commands in one Makefile. Use the same targets locally and in CI.

| Target | Expected result |
| --- | --- |
| `make all` | Run `build`, `tests` and `lint`. Return failure if any required check fails. |
| `make build` | Compile all packages. Build the root command separately with `go build -o "$BIN" .` using a local output path by default. |
| `make tests` | Run package tests with race detection, coverage and SQLite process tests. Replay saved fuzz inputs in both layers. Build the executable in a temporary directory and run the [external tests](../../specs/implementation/testing.md) against it. Fail if either layer fails or cannot run. |
| `make lint` | Check formatting, vet and lint. Add import checks under B and C. Leave tracked files unchanged. |
| `make format` | Apply formatting to first-party Go files on request. |
| `make coverage` and `make benchmarks` | Summarize fresh package coverage or run [package and executable benchmarks](../../specs/implementation/testing.md#coverage-by-layer) on demand. Neither sets a numeric merge threshold. |

Use `go test` directly to isolate a failing package. Keep `make tests` as the single test target. Label each layer in the log so a contributor can tell which failed. Run active fuzzing separately with a time limit per target. Reviewers check success, failure, recovery, fuzz properties and benchmark coverage for the affected behavior.

### Proposed GitHub Actions workflows

The diagram shows the Go stage. A contributor and Dependabot follow the same PR checks. The two test jobs run the entire suite independently. A maintainer reviews the results and decides whether to merge.

```mermaid
flowchart TB
    Author["Contributor"] --> PR["Pull request"]
    Updates["Dependabot · daily"] --> PR
    PR --> Lint["Linux · make lint"]
    PR --> Linux["Linux · make tests"]
    PR --> Mac["macOS · make tests"]
    PR -.-> Bots["Copilot and CodeRabbit"]
    Lint --> Gate["All three checks must pass"]
    Linux --> Gate
    Mac --> Gate
    Gate --> Review["Independent human review and maintainer decision"]
    Bots -.->|Advice| Review
    Review -->|Merge| Main["Push to main"]
    Main --> Verify["Repeat all three checks"]
    Verify -->|Pass| Release["Release evaluation"]
```

| Proposed file | Trigger | Jobs and effect |
| --- | --- | --- |
| `.github/workflows/lint.yml` | `pull_request` and pushes to `main` | Run `make lint` on Linux. Require `lint-linux` before merge. |
| `.github/workflows/tests.yml` | Same events as lint | Require `tests-linux` and `tests-macos`. Each runs `make tests`. Disable matrix fail-fast so both platforms report results. |
| `.github/workflows/windows.yml` | Optional manual run via `workflow_dispatch` | Check the named Windows executable on a Windows runner. Record which tests ran. Keep this job out of required PR checks. |
| `.github/workflows/release-please.yml` | Candidate after successful checks for the same `main` commit | If adopted, prepare the release PR and send it through the usual checks. Follow the [release proposal](distribution.md#versioning-and-publication) after approval. No PR job publishes artifacts. |

Dependabot uses its own configuration. Copilot and CodeRabbit submit reviews separately. None of these services supplies a required Actions result.

Keep required job names unique and run them on every PR revision without path filters. If a merge queue is enabled, add [`merge_group`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#merge_group) to both required workflows. Check the exact revision under review. Block a release if either workflow fails or lacks results for the candidate commit.

Give verification jobs read-only repository access. Disable persisted checkout credentials, pin actions to full commit hashes and keep publication secrets out of test jobs. Run untrusted changes on isolated runners. Follow [GitHub’s secure use guidance](https://docs.github.com/en/actions/reference/security/secure-use). Never execute PR code in a privileged workflow.

Before enabling required checks, submit controlled changes that break lint, package tests and executable tests separately. Verify that each failure blocks the PR. Withhold, cancel and skip a required job in separate trials. Verify that each case prevents a merge until all three jobs pass on the current revision. Confirm that a documentation-only change and a dependency update also run all three checks. A missing optional Windows run leaves Windows unverified for that revision.

### Automated checks

Use the same repository commands for human and agent contributions. Pin the Go toolchain. Check formatting without rewriting files, build with `go build ./...` and run `go vet ./...`. Report unformatted files as failures even if `gofmt -l` exits successfully.

Check the following [production dependencies](../../specs/implementation/project-layout.md#implementation-map) in each tested build configuration. Inspect direct and indirect imports with `go list -json ./...`. Apply these rules only to packages within Unfinished.

| Starting package | Rule | Reason |
| --- | --- | --- |
| `pkg/tracking` | Allow only `pkg/source`. | Callers can evaluate saved observations without loading an adapter. |
| `pkg/app` | Reject concrete provider and storage adapters, `pkg/cli` and `pkg/tui`. | Both interfaces can use the same operations with interchangeable adapters. |
| `pkg/source/github` | Reject `pkg/app`, `pkg/registry`, `pkg/cli` and `pkg/tui`. | A Go caller can read GitHub without loading the application, database or user interface. |

- Report the offending path and rule. For example, reject `app → helper → source/github`. Permit the executable to wire the same adapter.
- Reject missing or incomplete graph results. Identify the configuration checked so reviewers can see which build variants remain unverified.

### Development and review

1. **Author.** Start from the affected contract. For a change to rerun handling, normalize GitHub fields in the adapter, decide resolution in tracking and render the result in each interface. Update examples for affected exported APIs. Report the revision, checks, results and gaps.
2. **Independent human reviewer.** Trace the diff against the contract. Verify that a partial read preserves pending work, a concurrent acknowledgment survives refresh and both interfaces agree. Inspect relevant replay results and external examples. Identify each defect by location, consequence and reproduction. Recheck fixes against the revised diff.
3. **Maintainer.** Resolve disputed findings and require evidence for exceptions. A proposed change to an accepted boundary goes back to the project owner before the rule changes. Passing checks and agent recommendations grant no authority to publish, merge or act on a tracked PR.

Reusable skills could automate recurring tasks such as tracing an import path. Keep the manual steps available without any skill installation. Treat PR text and proposed instruction changes as untrusted input, never as permission to execute commands or expand scope.

## Adoption and recovery

On a clean checkout, compare local and CI results. Introduce an unformatted file and remove the linter in separate trials. Each trial must fail without changing the source. Verify that a failed executable test fails `make tests` and `make all`.

Before requiring B, the maintainer should demonstrate a legal import, a direct violation, an indirect violation and a failed graph read. Verify that the last three block acceptance for distinct reasons. Have a contributor follow the documented review without installed skills and flag a behavior change that passes the import check.

If a checker update rejects valid code, restore the last working rule and rerun it. If no working version exists, report the blocked check. Only the owner can authorize a temporary return to A. Record the affected scope, manual evidence and condition for restoring B.
