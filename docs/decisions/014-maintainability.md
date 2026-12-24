---
id: DEC-014
title: "Require Linux lint and tests on Linux and macOS before merge"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-22
---

# DEC-014 — Require Linux lint and tests on Linux and macOS before merge

## Context

A change can pass on Linux and break terminal handling on macOS. It can also introduce an indirect dependency that prevents callers from reusing a [Go package](010-project-layout.md). Reviewers need repeatable checks for both risks.

## Options considered

| Approach | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| Manual import review | Requires no custom check. | Reviewers must trace indirect imports. | Selected on 2026-12-24. |
| Targeted import checks | Identifies the exact path that violates a package rule. | Maintainers must update the rules when boundaries change. | Deferred. |
| Additional complexity and duplication limits | Flags code that may warrant inspection. | Thresholds can reject clear code without evidence of a defect. | Deferred |

## Decision

Start with the README and a Markdown lint workflow. Require a passing Markdown check on the revision under review for each setup PR. Add the lint and test workflows with the Go module before the first executable. The [startup spec](../specs/implementation/startup.md#rollout-and-recovery) describes the transition. [Independent human review](015-review-authority.md) applies from the first PR.

Starting with the first PR that adds Go code or a Go module, require all three checks below to pass on the revision under review for every PR, including subsequent documentation and Dependabot changes. Never return to setup rules after that transition. A missing, skipped or cancelled check does not count as a pass.

| Required check | What runs |
| --- | --- |
| `lint-linux` | Run `make lint` on Linux. Check formatting, run vet and run the pinned linter. |
| `tests-linux` | Run `make tests` on Linux. |
| `tests-macos` | Run `make tests` on macOS. |

During the [documentation-only setup](../specs/implementation/startup.md#c01-and-c02--check-each-revision), each test job verifies compilation and reports that no application tests ran. The first application change must replace this guard and run [both test layers](013-testing-strategy.md) in each job.

Authors follow the [package rules](../../AGENTS.md#keep-package-dependencies-small). Reviewers trace direct and indirect production imports when a dependency changes. A helper can hide a forbidden dependency even when the build passes. Report the import path and the violated rule.

## Consequences

| Effect | Follow-up | Owner |
| --- | --- | --- |
| A failed or unavailable runner blocks merge. | Restore the runner or correct the failure and rerun the affected check on the same revision. | CI maintainer |
| Windows remains optional in routine CI. | Verify Windows separately for [releases](012-distribution.md). | Release maintainer |
| Passing checks alone cannot authorize a merge. | Require [independent human review](015-review-authority.md). Copilot and CodeRabbit remain advisory. | Project owner |

## Disposition

- **Outcome** — Accepted.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The owner selected Markdown lint for initial setup and approved the three targeted import rules and all three required checks. On 2026-12-24 the owner moved enforcement to author guidance and review. The proposed checker in [PR #119](https://github.com/madflojo/unfinished/pull/119) required 276 lines of Go tests before any of the three packages existed. The rules and required CI jobs remain unchanged.
- **Revisit when** — Consider automation if reviews repeatedly miss boundary violations. Reassess required jobs if they repeatedly block valid changes.
- **Supersedes** — None.

## Related artifacts

- [Workflow diagram and jobs](../proposals/architecture/maintainability.md#proposed-github-actions-workflows)
- [Enforcement tests](../proposals/architecture/maintainability.md#adoption-and-recovery)
