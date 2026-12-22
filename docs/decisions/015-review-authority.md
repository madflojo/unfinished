---
id: DEC-015
title: "Require independent human review for every pull request"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-22
---

# DEC-015 — Require independent human review for every pull request

## Context

Copilot and CodeRabbit can flag defects. Relying on them to decide which changes can skip human review also requires confidence that they can identify consequential changes. The project has yet to establish that confidence.

## Options considered

| Option | Benefit | Risk or cost | Disposition |
| --- | --- | --- | --- |
| A. Advisory reviews | A person checks every change. | Routine updates also need reviewer time. | Selected |
| B. Conditional automated review | Routine changes can proceed without a human reviewer. | An agent could misclassify a risky change as routine. | Deferred |
| C. Automated review for all changes | Requires the least human review time. | Even security and compatibility changes could pass without human scrutiny. | Rejected |

## Decision

Require an independent human reviewer for every pull request, including agent contributions, documentation changes and dependency updates. Copilot and CodeRabbit provide advice. Neither can satisfy the human review requirement, alone or together.

Apply the [required checks for the current stage](014-maintainability.md) as well. Review and CI results do not grant permission to merge.

## Consequences

| Effect | Follow-up | Owner |
| --- | --- | --- |
| A PR with passing checks and favorable bot reviews still needs human review. | Verify this case when configuring repository review rules. | Maintainer |
| A missing bot review does not block an otherwise eligible PR. | Report missing reviewer access separately from a review with no findings. | Maintainer |

## Disposition

- **Outcome** — Accepted.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The owner selected A and deferred B until agents can assess risk more reliably.
- **Revisit when** — Compare agent risk assessments with independent human assessments on representative PRs. Reconsider B when agents reliably identify changes that need human review, especially architectural, security and breaking changes. The owner must approve any policy change.
- **Supersedes** — None.

## Related artifacts

- [Review responsibilities](../proposals/architecture/maintainability.md#development-and-review)
