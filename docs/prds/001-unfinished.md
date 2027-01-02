---
id: PRD-001
title: "Unfinished for pull requests"
status: approved
owner: "Unfinished project owner"
---

# PRD-001 — Unfinished for pull requests

## Summary

Unfinished helps maintainers and coding agents find GitHub pull requests (PRs) that need attention across sessions.

A caller can check one PR, a repository, a session, a shared objective or all active PRs. Unfinished must show what changed, what still needs attention and which session registered each PR.

The approved design runs checks on request. See the [proposed session notifications](#fr-051) for optional monitoring. A change that occurs and disappears between checks can go undetected.

## Problem statement

A coding agent can open a PR, start another task and miss a failed build. A reviewer can also edit a comment after the agent reads it.

Without a shared record, a coordinator must find each PR and identify the session that registered it. Searching conversations and checking GitHub repeatedly costs time and agent tokens, even when nothing changes.

## Enduring intent

Help people and agents find work that needs attention without reading every PR again. The same registrations, previous state and observations must produce the same status and changes. People and agents decide who acts and who takes responsibility for a shared objective.

## Initiative

A session registers a PR and receives a [session ID](#fr-044). Unfinished stores the association locally. The first complete check establishes a baseline. Unfinished compares each later complete observation with the previous complete observation.

A coordinator can use the result to contact the session. If the session ends, a maintainer can still inspect the PR and its history.

## Outcomes and success measures

The targets below are proposals. The project has no baseline measurements yet.

| Outcome | Measure and source | Baseline | Proposed target | When to assess |
| --- | --- | --- | --- | --- |
| Find changed work | Misses and false positives in the [change cases](#fr-002) | Unknown | No errors when all test data is available | Before first release |
| Keep work through interruptions | Lost changes and duplicate identities in [recovery checks](#nfr-003) | Unknown | Zero across tested interruptions | After each change to state handling |
| Preserve attribution | [Triage exercise](#fr-003) with a main session and a subagent | Unknown | Both formats identify the same PRs and session IDs | Before adopting automation |
| Find registered work without scanning conversations | [Session checks](#fr-005) with no access to chat history | Unknown | All selected PRs found, zero unrelated PR queries | Before first release |
| Complete common tasks safely | [Usability evaluation](#usability-evaluation) | Unknown | No unintended changes or false readiness claims | Before first release |

## Scope

### In scope

Version one tracks PRs on [GitHub.com and self-hosted GitHub Enterprise Server](#fr-043). Unfinished compares observations from the same PR on the same host.

Use the command-line interface (CLI) for quick checks or structured output for automation. The [interactive terminal interface (TUI)](#fr-048) lets people browse large sets of PRs. Callers can choose any interface regardless of the number of PRs.

#### Terms

| Term | Meaning |
| --- | --- |
| Caller | A person or program that uses Unfinished. |
| Registry | The local database that callers share. |
| Session | A context in which a person or agent registers work. Unfinished assigns each session an ID within the registry. |
| Work item | A resource that Unfinished tracks. Version one tracks GitHub PRs. |
| Objective | An outcome that can require several PRs to merge. A PR can belong to at most one objective at a time. |
| Baseline | The first complete observation of a PR. It can include problems that already need attention. |
| CI/CD | Continuous integration and continuous delivery. |
| New change | A change that Unfinished detects during the current check. |
| Pending item | A finding or change that still requires acknowledgment. A verified resolution can clear a pending item. |
| Acknowledgment | A caller accepts the work for one change ID or an explicit set of IDs. |
| Resolution | GitHub evidence confirms that a problem no longer exists. |

#### Registration and completion

To register a single PR, a session needs only the PR reference. Unfinished returns a reusable session ID. Monitoring continues until Unfinished verifies that the PR merged or closed. Approval, passing checks and readiness to merge are intermediate states.

A session can also create an objective before it opens any PRs. Multiple sessions can contribute to that objective. For example, a main session can register a library PR. A subagent can register the corresponding application PR.

Only objectives have configurable completion conditions. By default, every linked PR must merge. The caller can select specific PRs instead. Closing a PR without merging ends monitoring for that PR. The objective can remain incomplete.

### Out of scope

A person, agent or external scheduler starts each check. Unfinished does not schedule checks, poll in the background or start retries on a timer. It does not write to GitHub, merge PRs, start agents or assign work. Version one excludes other types of work items.

### Constraints

Unfinished must work without access to conversation history or a particular agent platform. Checking a PR requires read access to GitHub. Offline inspection uses stored observations, change history and acknowledgments. Unfinished generates reports on demand. It does not save the output of a command for later replay.

## Principles

Rules define guarantees that every interface must preserve. Guidelines describe the preferred experience. A design may depart from a guideline if a test with a representative task shows a clearer or safer alternative. Record the tradeoff in the relevant interface specification.

### P-001

**Acceptance of work**

- **Statement** — Acknowledging a change means the caller accepts the follow-up work. Viewing or forwarding a report never acknowledges it. Successful outcomes are informational and require no acknowledgment. Clear a blocker from pending work on the first complete check that verifies its resolution. Preserve its history and any prior acknowledgment. Never attribute automatic resolution to a caller.
- **Strength** — Rule for all callers.
- **Applies to** — Checks, reports and handoffs.
- **Rationale** — Callers coordinate who will act. Unfinished records acknowledgment without assigning work, granting permission or verifying completion.
- **Exceptions** — None proposed.

### P-002

**Session identity**

- **Statement** — A session ID records an association. It neither assigns work nor grants authority.
- **Strength** — Rule.
- **Applies to** — Registration, reporting and any future dispatch.
- **Rationale** — A PR author can supply text and links, and a contributor may no longer have access.
- **Exceptions** — None.

### P-003

**Task-based commands**

- **Statement** — Design commands around the tasks people repeat. A user should be able to check all PRs for one session in one command.
- **Strength** — Guideline.
- **Applies to** — Command structure, help and examples. See [FR-023](#fr-023) and [FR-039](#fr-039).
- **Rationale** — A common task should stay simple as the number of work items grows.
- **Exceptions** — Keep separate steps when they let the caller review scope or confirm a consequential change.

### P-004

**Consistent results across interfaces**

- **Statement** — All interfaces must report the same facts and produce the same effects for an equivalent operation. Every core task must work without an interactive terminal.
- **Strength** — Rule.
- **Applies to** — Plain text, structured output and the interactive terminal interface. See [FR-034](#fr-034) and [NFR-007](#nfr-007).
- **Rationale** — A maintainer and an unattended agent need to reach the same conclusion from the same evidence.
- **Exceptions** — None. A summary may omit detail if it identifies its scope, retains coverage warnings and provides access to the underlying report.

### P-005

**Readable reports**

- **Statement** — Make reports easy to scan. Show what Unfinished checked, when it checked and what it could not verify. Group related facts by work item and use the same words for the same states.
- **Strength** — Guideline.
- **Applies to** — Help, progress, reports and errors. See [FR-028](#fr-028) and [FR-037](#fr-037).
- **Rationale** — Readers need to notice an inaccessible PR as readily as a failed check or a new approval.
- **Exceptions** — A focused view may lead with the selected item. Keep scope and missing evidence visible.

### P-006

**Compatibility**

- **Statement** — Keep the meaning of documented commands and machine-readable results stable within a supported interface version.
- **Strength** — Rule.
- **Applies to** — Selectors, defaults, flags, aliases, exit status, output fields and side effects. See [NFR-008](#nfr-008).
- **Rationale** — A script that still runs after an upgrade can silently select the wrong work or misinterpret a result.
- **Exceptions** — Incompatible changes require an explicit version boundary and migration guidance. Human wording and layout may evolve without changing the underlying facts.

## Functional requirements

| Task | Requirements |
| --- | --- |
| Register work and check objectives | [FR-001](#fr-001) to [FR-007](#fr-007) |
| Interpret GitHub activity | [FR-008](#fr-008) to [FR-022](#fr-022) |
| Use commands, inspect results and recover from errors | [FR-023](#fr-023) to [FR-040](#fr-040) |
| Update objectives and identify hosts and sessions | [FR-041](#fr-041) to [FR-044](#fr-044) |
| Retain history and recover access | [FR-045](#fr-045) to [FR-047](#fr-047) |
| Use the TUI, install Unfinished and connect to GitHub | [FR-048](#fr-048) to [FR-050](#fr-050) |

The requirements describe what Unfinished must do. The verification steps describe how to test each requirement.

### FR-001

**Register a PR and preserve its origin**

- **Requirement** — Unfinished must record the original and current session IDs for each PR. Let callers change the association or retire the PR explicitly.
- **Acceptance criteria**
  - Equivalent references to one PR on the same host yield one local item.
  - Repeating registration preserves pending work.
  - Changing the associated session requires an explicit request.
  - The change preserves origin and pending changes.
  - Retirement stops local checks and preserves pending changes.
  - Retirement never marks a PR complete or satisfies a required merge.
- **Applies to** — Local item management.
- **Verification**
  1. Register the same PR twice.
  2. Restart Unfinished.
  3. Change the associated session.
  4. Retire the PR.
  5. Compare the result with a PR that has the same number in another repository.

### FR-002

**Establish the baseline and detect changes**

- **Requirement** — Unfinished must report the [current PR status](#pull-request-status) and compare each complete observation with the previous complete observation. Include successes, cleared blockers and pending work even when no checks failed.
- **Acceptance criteria** — Use the first complete observation as the baseline. Make it available immediately through status. Give each of the following findings a stable ID so callers can acknowledge it separately.
  - Failed checks
  - Unresolved review comments
  - Active formal requests for changes
  - Confirmed merge conflicts
  - CI/CD approval gates
  - Mandatory branch updates
  - Missing required approvals caused by dismissals
  - PRs closed without merging
- **Baseline count and comparison** — Mark these items as baseline findings. Exclude them from the new change count. Compare stable IDs and revisions. Ignore page order and unrelated timestamps.
- **Incomplete reads** — If a source is unavailable, report its status as unknown. Do not infer an empty list or a successful result. Show verified facts from other sources. Preserve the last complete observation and pending work until a consistent read succeeds.
- **Applies to** — Initial and repeated checks in both formats. Mark a missing initial baseline explicitly. If registration only yields a partial read, establish the baseline once on the first complete retry. Distinguish unavailable evidence from inapplicable checks such as readiness for a merged PR.
- **Verification**
  1. Replay the cases below with an unchanged control, reordered and repeated pages, a missing page and a retry.
  2. Change the head during pagination and require a coherent retry or an incomplete report.
  3. Verify recovery reports each persistent change once.

### FR-003

**Report new changes and pending work**

- **Requirement** — Unfinished must give people and programs the same facts. Separate changes found this run from all pending changes and from check failures.
- **Acceptance criteria**
  - Count each observed change unless the rule only updates the current state, as with [label removals](#fr-014).
  - The pending total includes only actionable findings and changes that still await acceptance.
  - Exclude findings cleared by [verified resolution](#p-001) under the applicable signal rules.
  - A new approval can increase the number of new changes without increasing the pending count.
  - Each change has a stable identity, canonical PR reference, associated session reference, origin, reason and relevant previous and current facts.
  - A repeated check can show zero new changes while still listing pending work.
  - Reporting requires no live session lookup.
  - If a coordinator cannot reach a session, its registered items remain visible.
- **Applies to** — Terminal reports and structured consumers. A caller can read pending work offline.
- **Verification**
  1. Use a main session and a subagent.
  2. Disable session lookup.
  3. Find an edited comment.
  4. Verify both formats identify the same registered session.
  5. Verify that neither result assigns work.

### FR-004

**Share acknowledgments across callers**

- **Requirement** — Unfinished must share one acknowledgment per actionable change ID across callers using the same local registry, including pending baseline findings. See [acknowledgment scope](#fr-031) for explicit bulk acknowledgment.
- **Acceptance criteria**
  - Acknowledging change A twice has the same effect as doing it once.
  - An unknown identity fails safely.
  - If a second edit B arrives before A is acknowledged, B stays pending.
  - A later recurrence of the same transition gets its own identity.
  - Distinguish a caller accepting work from the source resolving it.
  - Both clear pending work.
  - Preserve the reason and evidence for each outcome.
  - Report both merge and unmerged closure.
  - A successful merge needs no acknowledgment.
  - [Closure without merge](#fr-022) requires acknowledgment.
  - Show any unmet objective separately.
- **Applies to** — All current pending views, including session-filtered views. Acknowledgment clears the change for everyone while preserving the PR state, session association and retained history. It does not resolve a thread or prove the work is complete.
- **Verification**
  1. Have a coordinator and originating session inspect the same pending edit.
  2. Forward the report.
  3. Verify the edit stays pending.
  4. Acknowledge the edit from one session.
  5. Restart Unfinished.
  6. Verify that the edit leaves both pending lists.
  7. Replay a later edit, a fail/pass/fail cycle and a terminal transition.

### FR-005

**Select which PRs to check**

- **Requirement** — Full status checks every registered active PR. Scoped status refreshes only active PRs matching the [selection](#fr-026). An objective selects its linked PRs across contributing sessions, including optional PRs. A session selects only its own PRs.
- **Acceptance criteria**
  - Apply scope before contacting GitHub.
  - Attempt every selected active PR on each invocation, including previously inaccessible PRs and active [placeholders](#fr-047).
  - Prior failures alone never suppress a requested check.
  - Respect applicable rate limits and identify deferred items, with retry timing when known.
  - The combined report lists each PR with its session ID and includes unchanged items.
  - Show the last successful check separately from the last observed change, marking unknown history explicitly.
  - A failed check cannot establish inactivity.
- **Applies to** — Individual sessions, human maintainers and coordinators. No conversation history is required to find registered PRs.
- **Verification**
  1. Register PRs A and B under one session.
  2. Register PR C under a second session.
  3. Link A and C to the same objective.
  4. Simulate an edited comment on A, no change on B and a denied read on C.
  5. Run each check in the table and compare the attempted reads with the expected PRs.
  6. Restore access to C.
  7. Verify that the next check that includes C retries the read.

  | Requested scope | PRs to check |
  | --- | --- |
  | Full status | A, B and C |
  | Objective | A and C |
  | Objective and first session | A |
  | Objective and second session | C |
  | Unknown session or objective | None. Unfinished makes no GitHub requests. |

### FR-006

**Monitor a PR until merge or closure**

- **Requirement** — Unfinished must allow quick PR registration without an objective. Track each registered, active PR until GitHub confirms it merged or closed without merging.
- **Acceptance criteria**
  - Continue checking an open PR through approval, passing CI, merge readiness and queue entry.
  - Report changes in either direction.
  - Acknowledgment and completion of a linked objective leave monitoring of open PRs intact.
  - An incomplete read cannot end monitoring.
  - After a verified merge or unmerged closure, stop checking the PR and preserve the distinct outcome and pending changes.
- **Applies to** — Standalone and linked PRs in session and combined reports. A closed, unmerged PR cannot satisfy a required merge.
- **Verification**
  1. Register a standalone PR.
  2. Link a second, optional PR to an objective.
  3. Satisfy the objective while the optional PR stays open.
  4. Replay approval, passing checks, queue entry, a new failing check and an incomplete read.
  5. Confirm both PRs remain monitored across a restart.
  6. Merge one PR.
  7. Close the other without merging.
  8. Verify the next check skips both and their distinct outcomes remain available.

### FR-007

**Track progress toward a shared objective**

- **Requirement** — Unfinished must let callers register an objective independently of any PR. Allow multiple sessions to contribute work items to it. Evaluate progress toward the objective separately from monitoring each PR.
- **Acceptance criteria**
  - A new objective with no PRs remains visible and incomplete.
  - Sessions can associate their own PRs with a shared objective.
  - Each PR retains its associated session.
  - Each work item can belong to at most one objective at a time.
  - Report which required PRs have merged and which remain outstanding.
  - An unmerged closure never counts as a merge.
  - Missing evidence cannot satisfy a required merge.
- **Applies to** — Session and coordinator reports. A PR can leave the active check list while its outcome remains relevant to the objective.
- **Verification**
  1. Create two objectives before opening any PRs.
  2. Register a standalone PR.
  3. Confirm it contributes to neither.
  4. Register a library PR under the first objective from the main session.
  5. From a subagent, register the application update under the same objective.
  6. Check each session separately.
  7. Verify only its own PR is queried.
  8. Confirm the coordinator sees both PRs with their respective sessions.
  9. Register a separate PR under the second objective.
  10. Require both merges for the first objective.
  11. Attempt to associate the library PR with both objectives.
  12. Verify it never counts toward both at once.
  13. Merge the library PR and leave the application PR open.
  14. Verify the objective remains incomplete across a restart.
  15. In separate runs, merge the application PR or close it unmerged.
  16. Verify that only the merge satisfies the condition.

#### Objective completion

| Mode | What satisfies the objective | Effect of adding a PR |
| --- | --- | --- |
| All (default) | At least one PR is associated and every associated PR has a verified merge. | The new PR is required. |
| Specific | Every PR in a nonempty set of explicitly designated PRs has a verified merge. | The new PR contributes to the report but is optional unless explicitly designated. |

Report the mode, required PRs, optional PRs and outstanding merges. Evaluate the current set even after a previous check found the objective satisfied. An empty set never establishes completion. Acknowledging a change leaves the merge requirement intact.

The examples use three linked PRs. In Specific mode, the caller requires A and C.

| Verified merges | All mode | Specific mode |
| --- | --- | --- |
| A and C | Incomplete. B must merge. | Complete |
| A and B | Incomplete. C must merge. | Incomplete. C must merge. |

## Pull request status

For each signal, Unfinished must show the current state and changes since the last complete check. Include supporting identifiers and links when available. Apply the same criteria to single-session and combined results in both human and machine-readable output.

The verification cases use synthetic observations. The maintainer still needs to verify which signals each host and permission level make available.

### FR-008

**PR conversation comments**

- **Requirement** — Unfinished must track comments on the PR conversation separately from reviews and comments on code.
- **Acceptance criteria**
  - Identify new comments and edits by comment ID, author and link, even when the total count stays the same.
  - Existing conversation comments are informational at the first complete observation.
  - Unresolved inline comments remain pending under [FR-002](#fr-002).
  - After the baseline, create a pending change for each new comment and each observed edit.
  - Apply this rule regardless of author or wording.
  - Acknowledging an earlier revision cannot accept a later edit.
- **Verification**
  1. Register a PR with three conversation comments, one unresolved inline comment and no other findings.
  2. Expect zero new changes and one pending item.
  3. Edit a historical conversation comment.
  4. Verify one new change and two pending items.
  5. Acknowledge that edit.
  6. Edit the same comment again.
  7. Repeat the check without further edits.
  8. Verify the edit remains pending under a different change ID and the repeat creates no duplicate.

### FR-009

**Inline comments and replies**

- **Requirement** — Unfinished must track comments on code and replies within review threads.
- **Acceptance criteria** — Identify the comment, thread, author, file and available line or diff reference. Preserve the link when a later push makes the location outdated.
- **Verification**
  1. Edit an inline comment.
  2. Add a reply.
  3. Move the affected line.
  4. Distinguish the edit and reply from a new thread.

### FR-010

**Review thread resolution**

- **Requirement** — Unfinished must report open, resolved and reopened review threads.
- **Acceptance criteria** — Show whether each thread is outdated independently of resolution. Count unresolved threads as blockers only when applicable rules require resolution.
- **Verification** — Push a revision that makes a thread outdated, then resolve and reopen it without adding comments.

When Unfinished verifies resolution, clear the pending comments, replies and edits in that thread. No acknowledgment is necessary. Keep their history and the resolution evidence. An outdated line, a missing comment or an incomplete read cannot prove resolution. Leave separate threads, standalone comments and formal change requests untouched. A verified reopening creates a fresh pending change. The first complete check that verifies a subsequent resolution clears the reopening ID even if nobody added a comment.

Test two threads with pending comments. Resolve one outside Unfinished, then verify only its pending findings clear across callers. Inspect the thread history and confirm no caller receives credit for the resolution. Reopen the thread and verify a new pending ID. Resolve it again without adding comments. Verify the pending count for that thread goes from zero to one to zero. Keep the reopening and resolution in history without recording a caller acknowledgment.

### FR-011

**Pending review requests**

- **Requirement** — Unfinished must show outstanding requests for people and teams and whether required review is pending.
- **Acceptance criteria**
  - Distinguish requested reviewers from missing required approvals.
  - Waiting for review alone is informational at registration and thereafter, even when approval is required to merge.
  - Show the unmet requirement without creating a pending change.
  - A [dismissed approval](#fr-012) that creates a shortfall remains a separate finding.
  - Removing a request does not establish that a review took place.
- **Verification**
  1. Request two reviews.
  2. Simulate one response.
  3. Remove the other request.
  4. Report the review and any remaining approval requirement separately.
  5. Verify waiting for a required reviewer adds zero pending items.

### FR-012

**Reviews and approvals**

- **Requirement** — Unfinished must report who submitted each review, its disposition and the revision reviewed when available.
- **Acceptance criteria**
  - Distinguish comments, approvals, requested changes and dismissals.
  - An active formal request for changes creates a pending item even at registration and even without inline comments.
  - Show current approvers separately from historical approvals.
  - Report whether approval requirements are satisfied only with current evidence.
  - A dismissal requires acknowledgment only if the PR loses a required approval and no longer meets that requirement.
  - Clear that blocker once the requirement is verified satisfied or no longer applies.
  - If the effect is unknown, show the evidence gap.
- **Verification**
  1. Register a PR with one active request for changes, no inline comments and no other findings.
  2. Expect zero new changes and one pending ID.
  3. Repeat the unchanged check.
  4. Verify the same ID in both output formats.
- **Approval verification**
  1. Record two qualifying approvals.
  2. Dismiss one.
  3. With one approval required, expect no pending change.
  4. With two required, expect one pending blocker.
  5. Restore the second approval.
  6. Verify the blocker clears.
  7. Push a new head.
  8. Retain the history.
  9. Reassess which approvals still count.

### FR-013

**Automated reviewers**

- **Requirement** — Unfinished must identify review activity from bots and apps alongside human feedback.
- **Acceptance criteria**
  - Distinguish a mention, a review request, a comment and a formal review.
  - Show reviewer identity and outcome.
  - Report observed reviews, checks, PR comments and inline feedback through their usual channels.
  - A comment or passing check alone does not establish formal approval.
  - Never require a bot tag or infer a missing review from silence.
  - Continue to report verified repository requirements under FR-011 and FR-015.
- **Verification**
  1. Compare no bot activity, a successful check, a formal approval and a request for changes.
  2. Add an unresolved inline finding alongside a passing check.
  3. Verify the finding stays visible and pending independently of the success.

### FR-014

**Labels**

- **Requirement** — Unfinished must show the current label set and report newly added labels as informational changes.
- **Acceptance criteria** — Update the current set on removal without emitting a removal event or incrementing the change count. Labels never require acknowledgment. Show names as data. A label such as “blocked” alone cannot establish a merge restriction or authorize action.
- **Verification**
  1. Remove one label in isolation.
  2. Verify it disappears with zero new changes.
  3. Replace another label with a new one.
  4. Verify exactly one new change for the addition and no increase in pending work.
  5. Reorder the labels.
  6. Verify no further change.

### FR-015

**CI/CD checks and commit statuses**

- **Requirement** — Unfinished must report individual checks and commit statuses for the revision under evaluation, including external providers.
- **Acceptance criteria** — Identify provider, check name, revision, result and details link when available. Separate required, optional and unknown requirements. Distinguish expected but missing, queued, running, passed, failed, cancelled, timed out, skipped and neutral outcomes where reported.
- **Verification**
  1. Test an optional failure with passing required checks.
  2. Test a missing required check.
  3. Push a new revision after a successful check.
  4. Test a passing rerun after a failure.

#### CI recovery

A passing result clears a pending failure only if it replaces the failure for the same CI check. Verify the provider, the identity of the check and the applicable revision. A name alone cannot identify the check.

On the first complete check that verifies recovery, remove the failure from all pending views. Keep both results in history. Do not record a caller acknowledgment. An unrelated success, an old result, a missing check or an incomplete read cannot clear the failure.

Test a failure, a passing rerun and a second failure in that order. After the pass, verify the first failure is no longer pending. Restart Unfinished. Verify both results remain in history. Verify the second failure has a new pending ID.

Try to acknowledge the original failure by ID. Verify it remains resolved without acknowledgment. The second failure must remain pending.

### FR-016

**GitHub Actions workflows and jobs**

- **Requirement** — Unfinished must report workflow runs, attempts and jobs associated with the PR, including workflows outside required CI.
- **Acceptance criteria** — Show workflow, run, attempt, job, revision, status, conclusion and available links. Correlate a job with its check when known so one failure does not appear as two independent blockers.
- **Verification**
  1. Replay a failed job followed by a successful rerun on the same commit.
  2. Distinguish both attempts and show the latest result.

### FR-017

**CI/CD approval gates**

- **Requirement** — Unfinished must identify runs waiting for permission to start and jobs waiting for deployment or environment approval.
- **Acceptance criteria**
  - Report the run or job, approval type and available action link.
  - Distinguish approval from ordinary queuing, an absent run and a PR awaiting code review.
  - Never infer an approval gate from elapsed time.
  - Each confirmed gate requires acknowledgment at baseline or when it appears later.
  - Verified authorization clears only the matching gate, even if execution is still queued.
- **Verification**
  1. Compare a queued run, a run awaiting authorization and a deployment awaiting approval.
  2. Expect two pending gates.
  3. Authorize the run.
  4. Verify only the deployment gate remains pending.
  5. Repeat with both gates present at registration.
  6. Verify zero new changes at baseline.

### FR-018

**Branch freshness**

- **Requirement** — Unfinished must compare the PR head with its actual target branch. Repeat the comparison when the target advances without a new PR commit.
- **Acceptance criteria**
  - Report head and base revisions, target changes, whether the branch is behind and the commit count when known.
  - Branch lag is informational unless an applicable rule requires an update.
  - A verified mandatory update requires acknowledgment.
  - Clear the blocker when the branch catches up or the requirement no longer applies.
  - Unknown policy cannot establish or clear a blocker.
  - Report a required rebase only when policy specifically establishes it.
- **Verification**
  1. Advance a non-default target branch.
  2. For the same lag, expect zero pending findings under an optional policy and one under a mandatory policy.
  3. Update the PR branch.
  4. Verify the lag and blocker clear.
  5. Repeat with the branch already behind at registration.

### FR-019

**Merge conflicts**

- **Requirement** — Unfinished must report whether the current head and base can merge cleanly.
- **Acceptance criteria**
  - Distinguish conflicts, a clean comparison and unknown mergeability.
  - A branch can be behind without conflicts.
  - A clean comparison alone cannot establish readiness.
  - A confirmed conflict requires acknowledgment at baseline or when it arises later.
  - A verified clean comparison of the current head and base clears that conflict.
  - Unknown mergeability leaves pending work intact.
- **Verification**
  1. Replay a clean but behind branch, a conflicting base change, an indeterminate comparison and a verified conflict resolution.
  2. Verify the pending conflict survives the unknown result and clears on resolution without acknowledgment.
  3. Register a separate PR with a conflict.
  4. Expect one pending baseline finding and zero new changes.
  5. If the conflict recurs after resolution, verify it has a new ID.

### FR-020

**Merge readiness and blockers**

- **Requirement** — Unfinished must report whether an open PR is ready to merge, waiting on prerequisites, blocked or still unverified.
- **Acceptance criteria**
  - Show all known reasons together.
  - Include draft status, review requirements and threads that require resolution.
  - Include checks, approval gates, branch rules, conflicts and queue requirements.
  - Preserve known blockers when other evidence is missing.
  - Claim readiness only when all applicable requirements are verified for the current revisions.
  - Readiness grants no permission to merge.
- **Verification**
  1. Start with passing CI, a pending required review and a conflict.
  2. Clear each blocker separately.
  3. Confirm readiness.
  4. Make a required source unavailable.
  5. Verify readiness is no longer asserted.

### FR-021

**Merge queue**

- **Requirement** — Unfinished must report whether queueing is required and whether the PR is currently queued.
- **Acceptance criteria**
  - Distinguish eligibility to enter the queue, confirmed entry, checks on the proposed merge group, removal and actual merge.
  - Include position or removal reason when available.
  - Keep queue checks separate from PR head checks.
  - A confirmed removal without merge creates a pending change.
  - An initial observation outside the queue or missing queue data alone cannot establish removal.
  - Verified re-entry or merge clears the pending removal automatically.
  - Preserve its history and any prior acknowledgment.
- **Verification**
  1. Queue an approved PR.
  2. Simulate a failed check for the merge group.
  3. Remove the PR from the queue.
  4. Verify the removal and failed check have distinct IDs.
  5. Repeat the check without duplicating the removal.
  6. Requeue the PR.
  7. Verify only the removal clears, without attributing acknowledgment to a caller.
  8. Remove it again.
  9. Verify a fresh ID.
  10. Confirm a subsequent merge clears that removal.
  11. Verify that a successful queued merge alone creates no pending removal.
- **Status after acknowledgment** — Acknowledge a queue removal while the PR remains open. Verify both output formats show the PR as open and unmerged, outside the queue, with the removal acknowledged. After re-entry, verify the PR is queued and still unmerged. A required merge remains outstanding in both cases.

### FR-022

**PR lifecycle**

- **Requirement** — Unfinished must track draft, ready for review, closed without merge, reopened and merged states.
- **Acceptance criteria**
  - Show merge status independently of queue membership and acknowledgment.
  - Distinguish an open PR awaiting merge from one closed without merging.
  - Only a verified merge satisfies a required merge, even when no changes await acknowledgment.
  - Distinguish readiness for review from readiness to merge.
  - A verified closure without merge creates one pending item, including at registration.
  - Keep it available for acknowledgment after [monitoring stops](#fr-006) while the record is retained.
  - Acceptance leaves the closed status and any unmet merge requirement intact.
  - Report reopening when both states are observed.
  - On-demand checks skip merged or closed PRs after the terminal observation and cannot detect later reopening automatically.
- **Verification**
  1. Move a draft to review.
  2. Test separate merge and unmerged closure paths.
  3. Verify the merge adds no pending item.
  4. Restart Unfinished after closing the PR without merging.
  5. Inspect the pending item offline.
  6. Acknowledge it twice.
  7. Verify the PR remains closed without merge, no duplicate appears and a required merge remains outstanding.
  8. Explicitly resume monitoring after the closed PR reopens.
  9. Verify it retains the same identity.

## CLI usability

People and agents need the same information about each PR.

- Changes since the last complete check
- Work that still needs attention
- The time of the last successful check

A maintainer should find these facts quickly in a terminal. An agent should obtain them from structured output without interpreting prose or reading session history.

The examples show the information callers need. [FR-034](#fr-034) specifies `--json`. The CLI contract will define the command names, remaining flags, field names and exit codes.

### FR-023

**Discover the workflow**

- **Requirement** — A new user must be able to complete the first check with built-in help alone.
- **Acceptance criteria** — Top-level help groups tasks by purpose and shows a short path from registration to checking and inspecting a PR. Each operation explains required inputs, defaults, examples, output, network access and local changes. Help and version information work offline without credentials, prompts or initialization.
- **Verification**
  1. Start with an empty home directory, outside a Git checkout.
  2. Find the registration instructions in help.
  3. Find the instructions for checking one session and inspecting pending changes.
  4. Verify help makes no writes or network requests.
  5. Then complete those tasks using only the built-in instructions and a configured test source.

### FR-024

**Understand setup and effective settings**

- **Requirement** — Unfinished must let callers inspect which configuration, local records, host and account a command will use.
- **Acceptance criteria**
  - Support persistent preferences.
  - For settings available through several sources, apply explicit flags first, then environment variables, user configuration and built-in defaults.
  - Show the effective value and source for non-sensitive settings.
  - Preferences cannot silently authorize mutations or widen an explicit selection.
  - Explicit false values must override enabled defaults.
  - Distinguish missing credentials, an unknown account, denied access and an unreachable host when evidence permits.
  - Explain how to correct the problem without printing credentials or requesting them in command arguments.
  - Identify any diagnostic that contacts GitHub.
- **Verification**
  1. Compare two configurations from different directories.
  2. Set a different value for one preference at each level.
  3. Remove each override in turn.
  4. Test an explicit false value.
  5. Simulate expired credentials.
  6. Inspect both output streams for secrets.

### FR-025

**Register and correct work**

- **Requirement** — Unfinished must let callers register a PR URL in one invocation with a new or existing [session](#fr-044). Require no separate session setup or objective.
- **Acceptance criteria** — Return a reusable item ID, canonical PR, associated session, optional objective, monitoring state and baseline status. Distinguish created, already registered, saved but awaiting a first read and rejected. A duplicate must not silently change associations. Reject ambiguous references and unsupported per-PR completion conditions with the offending field and a valid example.
- **Verification**
  1. Register a PR by URL.
  2. Retry after a timeout.
  3. Supply an unknown objective.
  4. Retry with another session.
  5. Verify the original registration and pending work survive.
  6. Confirm a saved item can retry the first read without registering again.

### FR-026

**Find the right work without widening scope**

- **Requirement** — Unfinished must let callers list registrations and inspect individual items or objectives offline. Select work by stable identifier, repository, session or objective. Make an all-session check explicit in help and output.
- **Acceptance criteria**
  - Show the effective scope and match count.
  - Select only items that match every filter.
  - Apply selection before GitHub reads.
  - Distinguish an empty registry, no matches, unknown ID, no active items and a successful check with no changes.
  - An invalid selector never falls back to all items.
  - Show how to include retired items and pending changes on closed or merged PRs.
- **Verification**
  1. Use the same PR number in two repositories.
  2. Test an empty objective, an incorrect session ID and a closed PR with pending work.
  3. Check selected identities and GitHub requests for each case.

### FR-027

**Separate refresh from inspection**

- **Requirement** — Status refreshes the requested scope by default. Provide explicit offline inspection of the same scope without GitHub requests. Make it clear which operation updates observations.
- **Acceptance criteria** — Label saved results with their observation time and time zone. Distinguish the latest attempt, latest successful check and last observed change. Show missing history explicitly. Inspecting local state cannot replace the last complete observation, acknowledge a change or trigger a refresh.
- **Verification**
  1. Inspect a saved success offline after a failed refresh.
  2. Confirm both timestamps and the failed attempt remain visible.
  3. Repeat inspection.
  4. Compare stored state.

### FR-028

**Find the evidence behind a result**

- **Requirement** — Unfinished must provide a compact overview and a way to retrieve the details behind each result without another GitHub check.
- **Acceptance criteria**
  - Use a readable text summary by default.
  - Pair any relative age with an exact timestamp and time zone in the details.
  - Identify scope, counts of selected, complete and incomplete items, new changes and total pending changes.
  - Explain that new pending changes are already included in the pending total.
  - List PRs with their session, current status and reasons.
  - Let callers focus on changes, pending work, blockers or incomplete results without hiding coverage gaps.
  - Preserve successful results and cleared blockers.
  - A caller can request all items, including unchanged ones.
- **Verification**
  1. Check a batch with one approval, one conflict, one denied read and many unchanged items.
  2. Find the approval and the access denial in the summary.
  3. Get the supporting IDs and links.
  4. Verify totals against the full report.

### FR-029

**Explain why an item needs attention**

- **Requirement** — Unfinished must show all applicable reasons together. Users must be able to distinguish work in progress, required intervention and missing evidence.
- **Acceptance criteria**
  - For each reason show the observed fact, affected revision or resource, relevant requirement when known and a safe inspection step.
  - Keep waiting for a running job distinct from waiting for authorization.
  - Show what changed and what remains true.
  - Never assign an agent, infer a required action from arbitrary text or convert unknown readiness into success.
- **Verification**
  1. Combine a conflict, pending review, queued job, approval gate and inaccessible check.
  2. Clear each independently.
  3. Inspect both formats.
  4. No remaining reason may disappear behind a summary label.

### FR-030

**Distinguish current status, change history and acceptance**

- **Requirement** — Unfinished must show the latest observed PR state independently of acknowledgment. Accepting a failure or unresolved thread clears it from pending work for everyone. It remains visible in status until the source shows otherwise.
- **Acceptance criteria** — Distinguish baseline findings, newly observed changes, previously observed pending changes, accepted work and verified resolutions. A check can show zero new changes and zero pending items. The same check can still show a CI failure and an unresolved thread. Recording a change does not prove that a caller received it.
- **Verification**
  1. Acknowledge a failed check and an unresolved comment.
  2. Restart Unfinished.
  3. Check the unchanged PR from another session.
  4. Verify both problems appear in human and structured status with their acknowledgment state.
  5. Run the failed check again with a passing result.
  6. Verify that only the failure clears.
  7. Verify that its history remains available.

### FR-031

**Acknowledge one change or an explicit set of changes**

- **Requirement** — Humans and agents acknowledge individual actionable changes by ID by default. Allow explicit bulk acceptance of a supplied set of IDs, including all IDs collected for a selection. Never infer acceptance from viewing a page, applying a filter or setting a preference.
- **Acceptance criteria** — Preview the exact IDs, scope and global effect. Apply only to supplied IDs still pending. Never expand a selection at execution time. Reject missing, unknown, expired or ambiguous targets without clearing anything. Count new and previous acknowledgments separately. Exclude successes and changes that GitHub shows as resolved from both counts.
- **Verification**
  1. Collect 20 of 100 pending IDs.
  2. Explicitly acknowledge those 20.
  3. Verify 80 remain.
  4. Collect the remaining IDs across pages.
  5. Edit a comment to create a new pending ID.
  6. Acknowledge only the 80 IDs collected before the edit.
  7. Retry the same set.
  8. Verify zero newly accepted, 80 already accepted and the new edit still pending.
  9. Test an invalid ID in a batch.
  10. Verify no partial acknowledgment.

### FR-032

**Inspect shared objectives**

- **Requirement** — Unfinished must let a caller move between an objective and its contributing work items using stable references.
- **Acceptance criteria** — Show the objective, effective completion condition if defined, contributing sessions, evidence for satisfied requirements and outstanding or unknown requirements. Distinguish an empty objective from a completed one. Identify partial coverage when a session filter excludes contributors. Do not claim completion from the visible subset.
- **Verification**
  1. Use two sessions and an objective requiring both PRs to merge.
  2. Compare a scoped view with the combined view after one merge.
  3. Close the other PR unmerged.
  4. Verify the unmet requirement remains visible.

### FR-033

**Control local changes and recover from mistakes**

- **Requirement** — Callers must be able to predict what happens when they change an association, retire an item or resume monitoring.
- **Acceptance criteria**
  - Identify the exact target and show the old and proposed values before applying a change.
  - Provide a non-mutating preview.
  - Require an explicit target for mutations.
  - Reject stale updates when the reviewed state has changed.
  - Explain what history and pending work remain and how to resume monitoring.
  - Never imply that a local action changed GitHub.
- **Verification**
  1. Preview retirement.
  2. Change the item as a different caller.
  3. Submit the original retirement request.
  4. Verify the conflict is visible.
  5. Retire the intended item.
  6. Resume monitoring for that item.
  7. Confirm pending work and origin survive.

### FR-034

**Use the CLI from scripts and agents**

- **Requirement** — Unfinished must provide a documented, versioned structured output mode for every operation that returns data, including errors.
- **Acceptance criteria**
  - With `--json`, return one compact JSON result on standard output. Suppress animation, progress and prompts on both streams, even in a terminal.
  - Minimize the tokens agents must read. Report scope and coverage once. Use stable IDs, concise status and reason codes, change and pending counts, gaps and recovery information. Avoid repeated summaries, decorative whitespace and raw comment bodies. Keep [details](#fr-028) available by ID without another GitHub request.
  - Use stable IDs, typed values, unambiguous timestamps and predictable ordering.
  - Mark unknown values explicitly.
  - Keep progress, prompts, color and diagnostic prose out of the data stream.
  - No interactive input is required in automated mode.
  - Document compatibility rules and how a caller detects an unsupported format.
- **Verification**
  1. Pipe output to a strict parser with no terminal and closed standard input.
  2. Exercise success, no results, invalid input, denied access and mixed results.
  3. Confirm a consumer tolerates additional optional fields and rejects an unsupported version safely.
  4. Delay a mixed-result check. Capture both streams with and without a terminal. Parse exactly one JSON result. Verify no animation or progress appears. Compare its byte count and repeated fields with the detailed view. Confirm the compact result preserves coverage gaps and actionable IDs.

### FR-035

**Distinguish command outcomes from PR outcomes**

- **Requirement** — Unfinished must let automation distinguish a successful inspection from partial coverage, invalid input and operational failure without reading human text.
- **Acceptance criteria**
  - A fully observed failing build is a successful inspection.
  - A successful empty selection differs from an unknown explicit ID.
  - Partial results retain healthy items and identify failures.
  - Document each exit status with its machine-readable error category. Indicate whether callers can retry and whether Unfinished saved local changes.
  - If a write to the output stream or local registry fails, report failure when possible.
- **Verification**
  Run each case below. Use only the exit status and structured fields to select the next action.

  | Test case | Expected result |
  | --- | --- |
  | All reads succeed for a PR with a failing build | Successful inspection. The build failure remains visible. |
  | All reads succeed for a clean PR | Successful inspection. No failures appear. |
  | A valid filter matches no PRs | Successful inspection with an empty result |
  | The caller supplies an unknown ID | Input error |
  | One PR is readable and another is inaccessible | Partial coverage. Return the readable PR and identify the failed read. |
  | The local registry is unavailable | Operational failure |

### FR-036

**Handle large result sets and interruptions**

- **Requirement** — Unfinished must bound output without silently dropping work. Let a caller cancel and resume safely.
- **Acceptance criteria**
  - If the output omits results, show how many it includes and how to get the rest.
  - Keep ordering stable across pages of unchanged data.
  - If the selection changes, continue consistently or signal that the caller must restart paging.
  - Distinguish output limits from incomplete source reads.
  - During a slow GitHub fetch in the TUI or interactive CLI, show a worker trying to finish the Unfinished sign. The worker straightens the final D, which slips loose again. Keep progress text readable throughout. Start the loop only while waiting. Keep it separate from the [one-time launch](#fr-048).
  - In the CLI, use one transient line on standard error only when both output streams are terminals. Keep standard output available for results. In the TUI, keep navigation and cancellation responsive.
  - Use static progress for reduced motion, plain mode and narrow terminals. Suppress animation for redirected output and all [JSON requests](#fr-034). Stop the loop and clear transient frames before success, partial results, failure or cancellation. Never wait for the animation to finish.
  - For long checks, show completed and total items on an interactive terminal when the total is known.
  - If the total is unknown, name the current step. Do not estimate a percentage.
  - On cancellation, identify completed and unchecked items when possible.
  - A retry must preserve committed changes and avoid duplicate events.
- **Verification**
  1. Page through pending work while another check adds a change.
  2. Verify consistent results or an explicit restart, with no silent omissions or duplicates.
  3. Interrupt during retrieval, after commit and during output.
  4. Reject truncated structured results.
  5. Recover from saved state.
  6. Stall a fetch in each interactive interface. Verify that the worker can repeat a cycle without advancing the count. Cancel mid-cycle and check for late frames. Repeat with reduced motion, redirection and a narrow terminal.

### FR-037

**Read results in different terminals**

- **Requirement** — Unfinished must keep reports usable in narrow terminals, plain text, screen readers and redirected output.
- **Acceptance criteria**
  - Use text labels for every state.
  - Keep the meaning of styles consistent across commands.
  - Allow callers to select plain, colorless output even in an interactive terminal.
  - Color and symbols are optional.
  - Provide a linear view with meaningful reading order, no cursor redraws and copyable identifiers.
  - Do not silently truncate IDs or recovery instructions.
  - Escape untrusted control characters.
  - Disable interactive decoration and paging when redirected.
- **Verification**
  1. Compare a narrow terminal, a colorless terminal and redirected output with long names, Unicode and hostile control characters.
  2. Include a screen reader walkthrough before claiming accessibility.

### FR-038

**Recover from errors without guessing**

- **Requirement** — Unfinished must explain what failed, what was saved, what remains unknown and how to retry safely.
- **Acceptance criteria** — Identify the affected item or operation and the failed source. Distinguish access, rate limits, connectivity, configuration, incompatible local data and write failures when known. Include a retry time when supplied. Offer a targeted retry that leaves unrelated successes intact. Never silently reset unreadable state or print secrets.
- **Verification**
  1. Simulate a rate limit for one PR.
  2. Deny access to another.
  3. Test an unreadable local registry separately.
  4. Retry only the affected PR after recovery.
  5. Confirm existing records, pending changes and successful observations survive.

### FR-039

**Predict how commands behave**

- **Requirement** — Unfinished must use a consistent command grammar and shared names for common selectors and output options.
- **Acceptance criteria** — Checking one session, viewing pending work and inspecting a saved result each take one invocation without a shell pipeline. Use named options when swapping two arguments could silently change their meaning. An alias must accept the same inputs and have the same effects as its documented full form.
- **Verification**
  1. Compare help and behavior across operations that accept a session, repository or objective.
  2. Reverse the order of named selectors.
  3. Confirm the selection stays the same and ambiguous positional inputs fail before any change.

### FR-040

**Discover commands and correct mistakes safely**

- **Requirement** — Unfinished must provide command and flag completion for Bash, Zsh, Fish and PowerShell. Document how to enable completion in each shell.
- **Acceptance criteria**
  - Generate suggestions from command definitions alone, without network access or registry lookups.
  - Offer only commands and flags valid in the current context.
  - Dynamic suggestions for sessions, objectives and PRs are outside version one.
  - Completion must not expose private work items or credentials.
  - For an unknown command or flag, show a likely correction when one is clear.
  - Never execute a guess or silently broaden a selection.
- **Verification**
  1. Follow the setup instructions for each supported shell.
  2. Outside a repository, complete a partial command.
  3. Complete a partial flag.
  4. Verify identical suggestions with an absent registry and a populated registry.
  5. Misspell an acknowledgment command.
  6. In a separate test, misspell a session filter.
  7. Verify that neither test causes GitHub calls, writes or unintended matches.
  8. Verify that both structured errors remain parseable.

### FR-041

**Update an objective’s completion condition**

- **Requirement** — Unfinished must keep one current completion condition per objective. Replace it on explicit request without maintaining a revision history. Let callers inspect the current condition and associated work items before deciding what to change.
- **Acceptance criteria**
  - Acquire an exclusive lock before comparing the reviewed state with the current state.
  - Hold it through the write.
  - If the reviewed state has changed, reject the update and return the current condition and associated item IDs for reconciliation.
  - Set a time limit for acquiring the lock.
  - If the lock remains unavailable at the time limit, report the timeout without changing the stored state.
  - Release the lock on completion or interruption.
  - Never hold it while awaiting a caller’s decision.
- **Result** — Return the saved condition on success. Preserve work item associations, observations, pending changes and acknowledgments. A caller can review a conflict and submit a revised request.
- **Verification**
  1. Have two CLI processes inspect the same condition and submit different replacements.
  2. Pause the first while it holds the lock.
  3. Verify that the second process cannot write.
  4. Commit the first update.
  5. Verify that the older request cannot overwrite it.
  6. Inspect the returned state.
  7. Retry with a reconciled condition.
  8. Repeat with a lock timeout and an interrupted writer.
  9. Verify recovery leaves one complete condition and allows another update.

### FR-042

**Change one association at a time**

- **Requirement** — Unfinished must let a caller add or remove a work item by objective ID and item ID. In Specific mode, let callers mark individual associated items required or optional. No operation requires resubmitting the whole objective or its membership list.
- **Acceptance criteria**
  - Apply each operation atomically to the latest state.
  - Preserve unrelated contributions and acknowledgments.
  - Retrying an already satisfied request has no additional effect.
  - Removing an association leaves the PR registered.
  - Require explicit confirmation of the effect on a specifically required PR before detaching it.
  - Use [FR-041](#fr-041) locking for changes to the completion condition.
  - Check only the state relevant to the requested operation for conflicts.
- **Verification**
  1. Have two sessions add different PRs while a third caller acknowledges a change by ID.
  2. Verify all three effects survive in either order.
  3. Retry each operation.
  4. Remove one association.
  5. Verify the other PR, pending changes and acknowledgment remain intact.
  6. Verify removing the last required PR never produces a false completion.

### FR-043

**Track PRs across GitHub hosts**

- **Requirement** — Unfinished must support GitHub.com and self-hosted GitHub Enterprise Server in the same registry. Include the host in PR identity, selection and reports.
- **Acceptance criteria** — Identical repository paths and PR numbers on different hosts remain separate. Resolve credentials for the selected host only. Reject ambiguous references before contacting either host. Identify unavailable signals and access failures per host. Preserve verified results from other hosts when one check fails.
- **Verification**
  1. Use synthetic hosts with the same repository path and PR number.
  2. Register both under one session.
  3. Confirm separate links, credentials, baselines and pending changes.
  4. Acknowledge a change on one host.
  5. Verify the other is unaffected.
  6. Deny access to one host.
  7. Verify the combined report identifies the gap alongside the healthy result.

### FR-044

**Identify sessions across agent platforms**

- **Requirement** — Unfinished must generate a stable ID unique within the registry for each new session. Allow callers to supply an external session ID and platform when available. If the caller supplies both, map the pair to one Unfinished ID. Save this mapping in the registry. A platform without session IDs can still register work.
- **Acceptance criteria**
  - Return the Unfinished ID on registration and include it alongside any supplied references in human and structured reports.
  - Callers can reuse it across restarts to register more PRs or scope checks.
  - Registering another PR with the same pair automatically reuses the mapped session even if the caller omits the Unfinished ID.
  - Identical external IDs from different platforms must remain distinguishable.
  - Reject ambiguous selections without changing associations or querying GitHub.
- **Verification**
  1. Register a PR without an external ID.
  2. Simulate a lost response.
  3. Retry registration.
  4. Verify that Unfinished returns the same session ID.
  5. Restart Unfinished.
  6. Use that ID for another PR.
  7. Register PR 42 with platform A and native ID `abc123`.
  8. Restart Unfinished.
  9. Register PR 57 using only that pair for identification.
  10. Verify both registrations return the same Unfinished ID and its scoped report includes both PRs.
  11. Register another PR with platform B and the same native ID.
  12. Verify that each Unfinished ID selects only its own work.

### FR-045

**Keep objective history together**

- **Requirement**
  - Set the default retention period to 30 days.
  - Let callers change the period.
  - For a standalone PR, start the period when Unfinished verifies a merge or closure.
  - For an objective, verify both conditions before starting the full period.
  - The objective must meet [FR-007](#fr-007).
  - Every linked PR must have merged or closed, including optional PRs.
  - Keep the objective, its work items and their history together until Unfinished can remove them as a group.
- **Acceptance criteria**
  - Age and item count cannot evict open PRs or incomplete objectives.
  - A linked PR has no independent expiry, even if it closed before the objective completed.
  - Before purging, recheck eligibility against current saved state.
  - Time spent waiting for an optional PR to close does not count toward retention.
  - Remove the eligible objective, its associated items and their history in one atomic operation.
  - Preserve unrelated work, including other items registered by the same sessions.
- **Verification**
  1. Merge one of two required PRs.
  2. Advance the test clock by 60 days.
  3. Verify that both records remain.
  4. Merge the second PR.
  5. Verify the entire objective remains through day 29 after completion.
  6. Interrupt cleanup at day 30.
  7. Retry cleanup.
  8. Verify either the entire group or none of it remains after each attempt.
  9. In a separate case, leave an optional PR open for 60 days after the required PRs merge.
  10. Verify the objective is complete and its countdown has not started.
  11. Close the optional PR without merging.
  12. Verify the entire group remains 29 days after verified closure and becomes eligible on day 30.
  13. Repeat with a shorter configured period and a standalone closed PR.

### FR-046

**Recover changes without saved reports**

- **Requirement** — Unfinished must persist current observations, individual change history and acknowledgment state. Generate output on demand. Exact replay of earlier output is outside version one.
- **Acceptance criteria** — After an interruption, let callers find retained changes by work item or session. They do not need a change ID. Include stable IDs, observation times, previous and current facts and acceptance or resolution evidence. A later check cannot erase an earlier retained transition. Apply [work item retention](#fr-045) to that history.
- **Verification**
  1. Interrupt a check after committing a CI failure but before printing anything.
  2. Let another check observe a passing rerun.
  3. Inspect history offline and find both transitions once, with the failure cleared by recovery.
  4. Repeat with an unresolved failure.
  5. Confirm it remains pending under its original ID.

### FR-047

**Keep local history when repository access fails**

- **Requirement** — Unfinished must preserve the last complete observation, change history, pending work and acknowledgments when Unfinished loses access. Offer an explicit way to clear retained local data without restoring access or changing GitHub.
- **Acceptance criteria**
  - Identify the host, repository and failed attempt.
  - Show the last successful observation, if available.
  - Explain how to recover.
  - Include these details in both output formats and in offline status.
  - Label prior facts as last known.
  - Report an access denial only when evidence confirms it.
  - A failed check cannot establish closure, resolve work or start a retention countdown.
  - After access returns, compare against the last complete observation and clear the warning for the restored scope.
- **Cleanup** — Separate manual clearing from automatic expiry and retirement. Preview the affected records and linked objectives before explicit confirmation. Reject stale or ambiguous selections. Preserve unrelated records and never count deletion as a successful merge or acknowledgment.
- **Linked PRs**
  - When a caller clears repository data, keep one placeholder per linked PR in its objective.
  - Show it as unverifiable in human and structured output, preserving its required or optional role without displaying cleared details.
  - A required placeholder cannot satisfy a merge requirement.
  - An optional placeholder leaves required merges unchanged.
  - Neither establishes the terminal state needed for [automatic cleanup](#fr-045).
- **Reconnection**
  - Show which identifiers cleanup retains to locate the original PR and preserve its associations.
  - On the next [check that includes the PR](#fr-005), verify its identity.
  - If Unfinished can verify the match and read the current state, reconnect the original item automatically.
  - No new registration is necessary.
  - Keep the placeholder and explain the gap if the identity is ambiguous or access is still unavailable.
  - If cleanup removed the previous observation, establish a [fresh baseline](#fr-002) without reconstructing deleted history.
- **Verification**
  1. Deny access after observing a pending failure and an acknowledged unresolved thread.
  2. Restart offline.
  3. Verify both remain visible with the warning.
  4. Restore access and detect a passing rerun once.
  5. In a separate test, cancel cleanup.
  6. Verify that all data remains intact.
  7. Clear the local data for a standalone PR offline.
  8. Verify that the other repository retains its data.
- **Cross-repository verification**
  1. Link two required PRs from different repositories.
  2. Merge the first PR.
  3. Simulate loss of access to the second repository.
  4. Clear its local data explicitly.
  5. Restart offline.
  6. Verify the first merge remains visible.
  7. Verify that the second PR appears as an unverifiable placeholder.
  8. Verify that the objective remains incomplete.
  9. Repeat with the second PR optional.
  10. Verify the objective is complete but its retention countdown cannot start.
- **Reconnection verification**
  1. Restore access after cleanup.
  2. Check another objective.
  3. Confirm no request for the placeholder.
  4. Check the original objective with an ambiguous result, then a verified match.
  5. Verify the warning remains until the match.
  6. Verify the original item keeps its session and role in the objective.
  7. Repeat the check.
  8. Verify there is no duplicate.
  9. Verify a merge observed on reconnection updates objective status.

#### Failure and recovery cases

Exercise each case in both output formats. For each source failure, verify unaffected PRs still return results and an incomplete read leaves the last complete observation intact.

| Simulated failure | Expected behavior | Recovery check |
| --- | --- | --- |
| Credentials rejected or permission denied | Identify the affected scope and known cause without revealing credentials. | Restore access and retry only the affected scope. |
| PR unavailable with an ambiguous not-found response | Report that the PR cannot be verified. Leave deletion, access loss and closure unconfirmed. | Retry the original reference after verifying the host, repository and access. |
| Timeout, network outage or service error | End the attempt within configured bounds and expose the last successful observation separately. | Repeat the check after recovery and verify no duplicate change IDs. |
| Rate limit | Show the retry time if supplied and distinguish deferred checks from completed ones. | Retry affected items after the limit resets. |
| Missing page, unreadable signal or head change during collection | Identify the gap and separate verified facts from unknowns. Never treat missing feedback as resolved. | Obtain a coherent read and compare once against the prior complete observation. |
| Disk full or interrupted local write | Report the persistence failure. Never present an uncommitted change as saved. | Reopen the registry and verify observation and pending changes are consistent under [NFR-003](#nfr-003). |
| Output interrupted after commit | Keep committed changes available even when the caller received no IDs. | Recover through [change history](#fr-046) without repeating a mutation. |

### FR-048

**Browse work across sessions in the terminal**

- **Requirement** — Unfinished must offer an explicitly invoked TUI alongside the default plain CLI and structured output. Keep a single PR check concise. Never switch interfaces based on the number of results.
- **Acceptance criteria**
  - Animate the Unfinished logo once when the TUI opens. Keep controls usable during the animation. Show a static title when motion is disabled or the terminal cannot display the animation.
  - Support keyboard navigation.
  - Let users filter by session, objective and status.
  - When users return from a PR or its history, restore the filters and position.
  - Keep freshness, incomplete coverage and the distinction between pending and unresolved work visible.
  - Provide discoverable help and exit controls.
  - Browsing stored state does not contact GitHub or acknowledge work.
  - A requested refresh uses [the selected scope](#fr-005).
- **Interactive commands** — Keep actions short and tied to the current selection. Support scoped refresh and explicit acknowledgment of a selected pending change under [FR-031](#fr-031). Show the target and global effect before acceptance. Leave registration and multi-field edits to CLI commands. Provide contextual command examples instead of full forms.
- **Verification**
  1. Run plain and scripted checks with one PR and with 200 PRs across multiple sessions.
  2. Verify that neither command opens the TUI.
  3. Open the larger set in the TUI.
  4. Find an acknowledged failure and a PR that Unfinished cannot read.
  5. Inspect each PR.
  6. Return to the filtered list.
  7. Compare the same selection against CLI results under [NFR-007](#nfr-007).
  8. Verify navigation makes no GitHub requests and refreshing one objective checks only its active PRs.
  9. Cancel an acknowledgment.
  10. Verify nothing changes.
  11. Accept one change.
  12. Verify the CLI shows the same acknowledgment while the underlying failure remains visible.
  13. Confirm registration help leads to a command example without opening a form.
  14. Close the TUI and reopen it. Press Down during launch. Verify the first key moves the selection once and ends the animation. Resize and refresh. Verify the launch animation stays off. A slow refresh can show the [progress animation](#fr-036).
  15. Disable motion and reopen the TUI. Verify the title stays still. Check that plain commands and structured output contain no animation frames.

### FR-049

**Install and upgrade Unfinished**

- **Requirement**
  - Support macOS, Linux and Windows in version one.
  - Prioritize x86-64 and ARM64 on each supported operating system.
  - Distribute Unfinished through Homebrew, direct downloads of versioned binaries and native Linux packages in both `.deb` and `.rpm` formats.
  - Provide a direct download for every supported OS and CPU combination.
  - Document where Homebrew installation is available.
- **Acceptance criteria** — Let users identify the correct artifact by version, OS and architecture. Include checksums and verification instructions for direct downloads. Document installation, version checks and upgrades for every distribution path. No installation path requires compiling Unfinished. Upgrades preserve registrations, pending work, history and acknowledgments.
- **Verification**
  1. In clean environments, test each supported OS and CPU combination using the matching binary.
  2. Test Homebrew where available.
  3. Install each Linux package on a compatible distribution with its native package manager.
  4. Verify the installed version.
  5. Run help without GitHub credentials.
  6. Check that a modified download fails verification.
  7. Upgrade a previous test build with a populated registry through each path.
  8. Compare the retained state offline.

### FR-050

**Check GitHub directly with or without the GitHub CLI**

- **Requirement** — Unfinished must read GitHub APIs directly on each selected host. Support authentication without installing or signing in to the GitHub CLI (`gh`). Allow optional reuse of credentials from `gh` for the intended host and account. See [DEC-003](../decisions/003-github-access.md).
- **Acceptance criteria** — When credentials are missing, continue all permitted reads. Identify which items and signals could not be checked and explain how to provide credentials without requiring `gh`. Preserve offline inspection. Never silently switch accounts or send one host’s credentials to another.
- **Partial coverage**
  - Return verified facts even when another signal on the same PR is unavailable.
  - Show the gap in human and structured results with a reason when known.
  - Distinguish unavailable evidence from a confirmed inapplicable check.
  - Mark incomplete coverage explicitly and preserve the [last complete observation](#fr-002) and pending work.
  - Never infer a pass or merge readiness from missing evidence.
- **Verification**
  1. Run against controlled hosts with `gh` absent, installed but signed out, and available as a credential source.
  2. Verify equivalent results for equivalent permissions.
  3. Remove all credentials.
  4. Test a mix of permitted and restricted reads.
- **Partial coverage test**
  1. Start a separate test with access to reviews and GitHub Actions.
  2. Complete a check on a PR with a verified approval and a failed CI check.
  3. Verify that the failure is pending.
  4. Deny access to GitHub Actions for that PR.
  5. Check the PR again.
  6. Confirm the approval remains visible, CI is unknown and the prior failure remains pending.
  7. Restore access.
  8. Repeat the test with an unsupported signal instead of an access denial.
  9. Verify the tool does not misdiagnose a credential failure.

## Proposed change — Notify a session about an objective

This amendment is under review in [ARCH-PROP-011](../proposals/architecture/session-notifications.md).
The approved scope and [DEC-008](../decisions/008-platform-boundary.md) still apply.
Unfinished would run an optional local server that checks watched objectives
and sends events directly to the registered sessions. Agents would no longer
need to spend turns polling or route each change through a coordinator.
The CLI and TUI would still run on demand without the server.

A developer registers an objective to merge two PRs and leaves the session idle.
One build fails. The developer wants the original session to hear about
the failure without spending turns asking whether anything changed.
When both PRs merge, the session should learn that the objective succeeded.
An idle Codex session may see a queued notice only when someone resumes it.
Queueing alone does not guarantee an automatic wake.

### FR-051

**Choose what to watch and who receives notices**

A user must be able to start, inspect and stop a watch for one objective.
An agent with permission uses the Unfinished skill to register its objective
and subscribe its own session through the CLI. Reuse the existing Unfinished
session for the same platform and native session ID. Persist the watch
across restarts. Repeating the same request must preserve pending notices,
the delivery history and the remaining allowance without creating a second watch.
Bind it to one explicitly authorized local platform, account, workspace
and native session ID. [Session registration](#fr-044) alone grants no
permission to send messages or run an agent turn.

- Start with two objectives. Watch one. Verify that only its linked PRs
  enter scheduled checks. Ordinary status and offline inspection still
  work when the watcher stops.
- Reject an unknown or mismatched destination. Never choose the last
  active session. Revoking a watch stops future dispatches and preserves
  tracking history. Show any attempt already in progress.
  Race revocation against dispatch. If revocation commits first, send
  nothing. Otherwise report the attempt as in flight.

### FR-052

**Record one notice per observed transition**

For each watch, record one notice per eligible transition. Delivery can
remain uncertain. At activation, show current progress and pending work without replaying
history. For subsequent committed changes, notify the designated session
when new work needs acknowledgment or the objective becomes complete.
Use the same rules for changes discovered by manual and scheduled checks.

- Observe one new failure, repeat it and then verify both merges.
  Expect one failure notice and one completion notice. A partial read
  cannot establish completion from missing evidence.
- If access returns after activation, notify for each newly discovered
  pending item on the first complete read. Do not relabel baseline
  findings as new GitHub activity.
- Unlink the only failing PR while all remaining required PRs are merged.
  Cancel its unsent notice for this watch, keep its global pending work
  and emit completion once without another GitHub check.
- Change the failed check while keeping the failure count constant.
  Expect a new notice for the new actionable change. An informational
  success alone sends none. A reopened objective can complete again.
- Suppress unsent notices for work already accepted or resolved and
  for completion that no longer holds. Keep the original change history.
  A delivery receipt never acknowledges, resolves or assigns work.

### FR-053

**Show what happened to each notice**

Expose the event ID, destination, attempt state and last error locally.
Queue notices by default. Distinguish queued messages from completed turns.
Allow delivery to start a turn only with explicit opt-in and a turn limit
for that watch. Require separate permission whenever delivery could start a
turn, consume credits or invoke tools. If the runtime cannot guarantee
passive delivery, keep a queue-only notice pending.
Send a fixed instruction to use the Unfinished skill, followed by compact
JSON with a fixed event category and generated IDs. The skill must check
the current objective and event before deciding what work is still needed
and permitted. A notice grants no new permission to act.

When an objective is cleared or expires, expire its unsent notices. Keep
a local record of any delivery whose outcome is uncertain so the operator
can reconcile it after cleanup. A retained attempt does not authorize
another send for an objective that has been removed.

- Deliver a failure notice after the failure has cleared. Verify that
  the receiving skill finds no current blocker and starts no repair.
  If the skill cannot verify current state, it must defer action.

- Deliver the same event ID twice while the failure remains active.
  Verify that the skill does not start a second repair for that event.
  Repeat with two concurrent copies of a completion notice. At most
  one turn may act on it. Replaying it after a watch is replaced must
  have no effect.
- With delivery settings omitted, verify the notice queues without starting a
  turn. On a runtime with no passive mode, verify it remains pending.
- Restart before dispatch and verify that pending work survives.
  Repeat a completed scan and verify no second dispatch.
- Clear an objective with one unsent notice and one uncertain delivery.
  Verify the unsent notice expires and the uncertain attempt remains
  visible after restart. Repeat for automatic expiry while physical
  cleanup is delayed. Pause a claimed notice before runtime handoff
  and verify that expiry or clearing prevents the launch. If handoff
  happened first and its result is unknown, retain the attempt for
  reconciliation without starting another dispatch.
- Lose the receipt after dispatch. Show an uncertain attempt and require
  explicit reconciliation before resending. Verify the previous sender
  has stopped. A timeout alone is insufficient. Never silently try another
  session. Verify that failure leaves status and acknowledgment usable.
- Limit automatic turns to an allowance the user approves. Exhaust it
  with repeated changes, restart and verify the remaining notices stay
  pending until the user renews permission.
- Include instructions and secrets in a PR comment. Verify that neither
  reaches the message, process arguments or diagnostics.

## Example interactions

### Registering a PR with existing feedback

At registration, PR 41 has two unresolved review comments and one failed check. The first complete read establishes the baseline. Both output formats show **zero new changes and three pending items**. The caller can acknowledge each separately.

| Action | Expected result |
| --- | --- |
| Repeat the check and registration without changing PR 41. | The same three IDs remain pending. |
| Acknowledge one comment. Check again. | Both comments remain unresolved. Only the other comment and the failed check remain pending. |
| Edit the acknowledged comment. | The edit has a new ID. Unfinished counts one new change. |
| Repeat registration in a separate test with an incomplete first read. Retry successfully. | Unfinished establishes the baseline exactly once. |

### Following an inline comment

A session tracks PR 42. The first check establishes a baseline. A reviewer then opens thread T7. The pending column applies to all callers sharing the same registry. The identifiers are illustrative.

| Action | GitHub state | Change detected on this check | Pending changes after the action |
| --- | --- | --- | --- |
| Check after the comment arrives | T7 unresolved | A, new comment | A |
| Check again without acknowledging | T7 unresolved | None | A, previously observed |
| The originating session accepts the work and acknowledges A | T7 unresolved | No check | None |
| The coordinator checks after the reviewer edits the comment | T7 unresolved | B, edited comment | B |
| A reviewer resolves T7 before anyone acknowledges B. Check again. | T7 resolved | C, informational resolution | None. Resolution cleared B. |

If a later complete check finds the thread reopened, the reopening receives its own change ID. Acknowledging an older change ID cannot clear it.

### Checking several sessions

A coordinator asks for a compact report. This illustrative excerpt uses short local references. The detail view supplies the full evidence.

```text
Check         2026-01-12 15:00 UTC    All sessions
3 PRs selected    2 complete    1 incomplete
1 new change    1 pending change from a previous check

example/lib#42   S1   Approved by alex    A new, informational
                      CI still running
example/app#17   S2   Merge conflict      B previously observed, pending
                      Workflow waiting for approval (already acknowledged)
example/api#9    S3   Review data unavailable
                      Last complete check 2026-01-12 13:00 UTC
                      Check read access, then retry this PR
```

In this example, the CI and workflow states were already present at baseline. The coordinator can inspect B without polling GitHub again. It can see the approval on PR 42 even though CI is still running. Unfinished cannot confirm readiness for PR 9 because review data is missing.

## Usability evaluation

Before the interface becomes final, the maintainer should observe a new user, a returning maintainer and an agent. Give each participant the same synthetic test cases. The agent uses structured output.

Record which tasks each participant completes. Note incorrect conclusions, commands attempted, recovery steps and help needed. Compare the IDs and status information that the agent selects with the human results.

- Register a PR and locate it from another directory using built-in help.
- Find a newly approved PR, an unresolved thread whose latest comment change was acknowledged and a run awaiting authorization.
- Inspect a shared objective from one session and explain what the scoped result cannot establish.
- Recover from a partial check and acknowledge a previously collected set of IDs without clearing a later change.
- Process a large report without relying on terminal layout, prompts or chat history.

The proposed release criteria require participants to identify every affected item and recover without editing stored data. No task may cause unintended changes or false readiness claims.

Measure task duration and command count before setting speed targets. These tests are planned. No baseline measurements are available.

## Non-functional requirements

| Concern | Requirement | Target and conditions | Verification |
| --- | --- | --- | --- |
| Performance | [NFR-001](#nfr-001) | One logical check per selected active item per run | Count checks |
| Reliability — availability | [NFR-002](#nfr-002) | All healthy items reported during isolated failure | Mixed batch |
| Reliability — resiliency | [NFR-003](#nfr-003) | Zero lost committed changes after interruption | Fault injection |
| Observability | [NFR-004](#nfr-004) | Every incomplete check identifiable | Error fixtures |
| Maintainability | [NFR-005](#nfr-005) | All change cases reproducible offline | Replay suite |
| Maintainability | [NFR-007](#nfr-007) | Identical decisions across interfaces | Compare independent operation and presentation tests |
| Maintainability | [NFR-008](#nfr-008) | No incompatible changes within a supported version | Replay prior client cases |
| Security | [NFR-006](#nfr-006) | Zero unauthorized actions or credential disclosures | Hostile fixtures |

### NFR-001

**Performance at scale**

Unfinished must support thousands of active PRs in one registry. Local commands must remain responsive. Unfinished must minimize the time it adds to a refresh. Total time also depends on the workload, GitHub response times and rate limits.

During a slow interactive check, Unfinished must show [progress](#fr-036) before the first delayed response arrives. Callers must be able to cancel the check. Unfinished must always show coverage and freshness, even when requests are slow or time out.

**Verify coverage and request counts**

Use several thousand synthetic active PRs across repositories, sessions and objectives. Include duplicate registrations and paginated results. Run full and scoped checks under normal conditions, throttling and timeouts.

- Account for every selected PR, including incomplete and deferred checks.
- Verify that Unfinished makes no requests for unrelated PRs.
- Count one logical comparison attempt per selected active PR, regardless of duplicate inputs. Pagination and bounded retries can require several API requests.
- Repeat the same cases with immediate and delayed responses. Verify that identical complete responses produce equivalent findings.

**Measure performance**

| Operation | Measurements |
| --- | --- |
| Full and scoped checks | Time to first progress, total elapsed time and API request count for each scope and test condition |
| Immediate and delayed responses | Startup time, local processing time and time waiting for GitHub or rate limits, each recorded separately |
| Help, shell completion and offline inspection | Elapsed time for each command. Help and completion must make zero network requests. |

On each supported platform, compare cold and warm runs with empty and populated registries. Record the median and 95th percentile for each local command and for time to first progress during a delayed check.

The maintainer measures latency and request counts with a working interface prototype. The project owner uses these measurements to set budgets before the interface becomes final.

### NFR-002

**Availability during a failure**

If one PR check fails, Unfinished must finish within the configured time limits. It must report each independently readable PR.

Test a denied request, a stalled request and a rate limit separately. Keep a second PR accessible in each case. During a total outage, verify that callers can inspect pending work offline.

### NFR-003

**Recovery after an interruption**

Before reporting success, Unfinished must commit the observation and the resulting pending changes together. An incomplete read must preserve the last complete observation and all pending work.

Unfinished must serialize competing updates or explicitly reject a conflicting update. Updates to completion conditions require the lock and stale-state check in [FR-041](#fr-041).

Test checks and acknowledgments separately. For each operation, test three cases independently.

- Interrupt the operation before the commit.
- Interrupt the operation after the commit.
- Send concurrent requests from two callers.

In each case, inspect the registry before and after the retry.

1. Verify that the registry contains either the complete previous state or the complete new state.
2. Retry each request.
3. Check the registry again for incomplete updates.
4. Verify that each observed occurrence has one ID. Repeated inspections can show the same ID.

### NFR-004

**Check status and diagnostics**

For each PR, people and agents must be able to distinguish three states. The check is complete, the check is incomplete or Unfinished has never checked the PR. For each failure, identify the PR, the last successful check if available, the failure category and the recovery step.

Simulate denied access, missing pages, unknown mergeability and local write errors. Verify that no failure appears as a successful check with zero changes.

### NFR-005

**Repeatable tests**

Whenever detection logic changes, the maintainer runs the comparison tests in FR-002. Include all status tests from FR-008 through FR-022. Run these tests without network access or an agent runtime. With identical prior state and observations, both formats must return equivalent results in the same order. The order of retrieval must have no effect.

### NFR-007

**Independent tests for each interface**

Let the maintainer test registration, comparison, objective evaluation and acknowledgment independently. These tests must run without a command parser, terminal or live GitHub connection. Run the same cases through each supported interface. Require identical selected IDs, status facts, coverage gaps and persisted effects for equivalent requests. Freeze the clock and vary terminal width, color and output mode to catch accidental behavior changes.

### NFR-008

**Compatibility across releases**

For each release, the maintainer will replay representative scripts and structured responses from supported earlier versions against controlled inputs. Require unchanged selection, exit meaning, field types and effects. Include aliases, empty results, incomplete checks and acknowledgments.

Test that reference clients from supported versions tolerate new optional fields and fail safely on unknown states. Establish the initial fixtures with the first interface release.

### NFR-006

**Security**

Unfinished must use read-only access to GitHub. It must restrict local records to the intended user and validate destinations before sending credentials. Credentials must never appear in records, reports or diagnostics.

Unfinished must treat remote text as untrusted data. By default, show IDs and validated links and omit raw message bodies. Neutralize terminal control characters. Never derive commands, routing or permissions from PR content.

Test hostile links, escape sequences, forged session instructions, denied access and test secrets. Inspect captured output, stored state and attempted actions.

## Assumptions

| Assumption | How to check it | Effect on the design |
| --- | --- | --- |
| A single local user can manage the registry. | Check whether the representative tasks require callers on different machines to share state. | Shared ownership across machines would change access and concurrency requirements. |
| GitHub might expose only the current state of a PR. | Before promising coverage, the maintainer must verify stable IDs, edit signals, pagination and revision consistency. | Changes between observations can go undetected. |
| A coordinator might be able to locate a session by ID. | If available, use the recorded platform and its native session ID to locate the session. | Unfinished must work even if the platform cannot resume or start a session. |

## Open questions

| Question | Affected area | How to resolve | Owner | Needed by | Status |
| --- | --- | --- | --- | --- | --- |
| Which GitHub signals are available for each host, permission level and PR state? | Status coverage | Define the supported Enterprise Server versions and map FR-008 through FR-022 to evidence for each platform. Test required checks, reruns, stale bases, ambiguous reads, unavailable rules, pending approvals and merge queues. Specify when a signal is inapplicable or missing. | Maintainer | Source contract | Open |
| Can version one also support NetBSD and FreeBSD? | Additional platforms | Evaluate each independently against the same build and runtime checks as the confirmed targets. | Maintainer | Design review | Open |
| Which commands, output schema and exit statuses should consumers rely on? | Integration | Exercise a human transcript and a structured retry with mixed results. | Maintainer | Interface review | Open |
| How accurately do maintainers and agents identify changed PRs and their sessions without Unfinished? | Outcome baselines | Run the same synthetic triage exercise manually and with the prototype. | Project owner | First evaluation | Open |

## Recorded decisions

| Question | Affected area | Decision | Owner | Needed by | Requirement |
| --- | --- | --- | --- | --- | --- |
| How should changes to an objective’s completion condition be recorded? | Registration updates | Replace the current condition under lock and expose conflicts for reconciliation. | Project owner | Registration contract | [FR-041](#fr-041) · [DEC-001](../decisions/001-objective-updates.md) |
| Can an objective require any two of three PRs, or must the session name the specific PRs that must merge? | Multi-PR completion | Require all associated merges by default or name specific required PRs. Version one excludes count thresholds. | Project owner | Registration contract | [FR-007](#fr-007) |
| When does PR monitoring finish? | PR lifecycle | Track through verified merge or closure. Intermediate states remain reportable. | Project owner | Registration contract | [FR-006](#fr-006) |
| Is acknowledgment shared, per session or per consumer? | Pending visibility and bulk actions | Global per change across callers sharing the same registry. | Project owner | State contract | [FR-004](#fr-004) · [DEC-002](../decisions/002-global-acknowledgment.md) |
| What portion of a paged report can a caller acknowledge? | Acknowledgment scope | Individual changes by default. Bulk acceptance requires explicit IDs from the selected pages. | Project owner | State contract | [FR-031](#fr-031) · [DEC-002](../decisions/002-global-acknowledgment.md) |
| What warrants acknowledgment and who can give it? | Retry behavior | The caller accepting the work explicitly acknowledges it. Callers coordinate responsibility outside Unfinished. | Project owner | State contract | [P-001](#p-001) · [DEC-002](../decisions/002-global-acknowledgment.md) |
| Should existing failures and unresolved reviews enter pending work at registration? | First report | Show existing failures and unresolved review comments as pending baseline items, separate from later changes. | Project owner | Detection contract | [FR-002](#fr-002) |
| Which conversation changes require acknowledgment? | Pending work | Treat every new comment and observed edit after baseline as pending. | Project owner | Detection contract | [FR-008](#fr-008) |
| Should existing conversation comments require acknowledgment at registration? | Initial pending count | Prior conversation is informational. Unresolved inline comments remain pending. | Project owner | Detection contract | [FR-008](#fr-008) |
| Do labels require acknowledgment? | Pending work | Treat all labels and label changes as informational. | Project owner | Detection contract | [FR-014](#fr-014) |
| Should removing a label appear as a separate change? | Change count | Update the current list without a removal event. | Project owner | Detection contract | [FR-014](#fr-014) |
| How should a confirmed merge queue removal without merge be handled? | Pending work | Require acknowledgment unless verified re-entry or merge clears the removal. | Project owner | Detection contract | [FR-021](#fr-021) |
| Does an active formal change request without inline comments count at registration? | Initial pending count | Record one pending baseline item for the request. | Project owner | Detection contract | [FR-012](#fr-012) |
| Does resolving a reopened thread clear the reopening itself? | Pending work | Clear its pending ID on verified resolution even without new comments. | Project owner | Detection contract | [FR-010](#fr-010) |
| Does waiting for a requested review alone require acknowledgment? | Pending work | Waiting alone is informational, even when approval is required. | Project owner | Detection contract | [FR-011](#fr-011) |
| Does closing a PR without merging require acknowledgment? | Pending work | Yes. Keep the closure pending after monitoring stops. | Project owner | Detection contract | [FR-022](#fr-022) |
| When does branch lag need acknowledgment? | Pending work | Only when an applicable rule requires updating the branch. | Project owner | Detection contract | [FR-018](#fr-018) |
| When does a dismissed approval need acknowledgment? | Pending work | Only when the dismissal creates an unmet merge requirement. | Project owner | Detection contract | [FR-012](#fr-012) |
| When do confirmed conflicts and CI/CD approval gates need acknowledgment? | Pending work | Include both at baseline and on later occurrence. Clear each on verified resolution. | Project owner | Detection contract | [FR-017](#fr-017) and [FR-019](#fr-019) |
| How should automated reviews be handled? | Review reporting | Report observed activity without assuming a bot is required. Successful results are informational. | Project owner | Registration contract | [FR-013](#fr-013) · [DEC-002](../decisions/002-global-acknowledgment.md) |
| Which GitHub hosts are in scope for version one? | Platform support | Support GitHub.com and self-hosted GitHub Enterprise Server. | Project owner | Scope agreement | [FR-043](#fr-043) |
| How are sessions identified? | Registration and filtering | Generate an Unfinished ID and reuse it whenever the same platform and native session ID pair recurs. | Project owner | Registration contract | [FR-044](#fr-044) |
| How should Unfinished access GitHub? | Runtime dependencies | Use GitHub APIs directly with independent authentication and optional `gh` credential reuse. | Project owner | Source contract | [FR-050](#fr-050) · [DEC-003](../decisions/003-github-access.md) |
| What if only some PR signals can be checked? | Coverage and permissions | Return verified facts and identify each coverage gap. | Project owner | Source contract | [FR-050](#fr-050) |
| When can tracked work be purged? | Cleanup | Allow 30 days by default after a standalone PR merges or closes. For a group, first verify objective completion and closure or merge of every linked PR. Protect open work. | Project owner | Storage design | [FR-045](#fr-045) |
| When does cleanup become eligible if an optional PR stays open beyond objective completion? | Retention timing | Start the full retention period when Unfinished verifies the last linked PR has merged or closed. | Project owner | Storage design | [FR-045](#fr-045) |
| Should Unfinished persist check output? | Recovery and storage | Generate output on demand and retain individual changes with the work item. | Project owner | Storage design | [FR-046](#fr-046) |
| When should failed checks retry? | Refresh scope | Retry selected active PRs on each caller invocation, subject to rate limits. No background retries. | Project owner | Source contract | [FR-005](#fr-005) |
| How should loss of repository access affect locally retained private metadata? | Privacy | Keep last known state, flag unavailable access and offer explicit local cleanup. | Project owner | Storage design | [FR-047](#fr-047) |
| How should manual cleanup handle a PR linked to an objective spanning several repositories? | Cleanup scope | Keep an unverifiable placeholder for each affected PR and preserve its role in the objective. | Project owner | Storage design | [FR-047](#fr-047) |
| Must callers register a placeholder again when access returns? | Recovery | Reconnect the verified PR automatically on the next check that includes it. | Project owner | Source contract | [FR-047](#fr-047) |
| Which installation paths should version one offer? | Distribution | Support Homebrew, direct binary downloads and native Linux `.deb` and `.rpm` packages. | Project owner | Release design | [FR-049](#fr-049) |
| Which operating systems are confirmed for version one? | Distribution | Support macOS, Linux and Windows. | Project owner | Release design | [FR-049](#fr-049) |
| Which CPU architectures should version one prioritize? | Distribution | Prioritize x86-64 and ARM64 across supported operating systems. | Project owner | Release design | [FR-049](#fr-049) |
| Which shells should version one support for completion? | Interface coverage | Complete commands and flags in Bash, Zsh, Fish and PowerShell. | Project owner | Interface review | [FR-040](#fr-040) |
| Which interfaces belong in version one? | Interface scope | Provide plain commands, structured output and an opt-in TUI for larger workloads. | Project owner | Interface review | [FR-048](#fr-048) |
| How many active PRs should one registry support? | Scale | Support thousands of active PRs. | Project owner | Performance tests | [NFR-001](#nfr-001) |
| How should Unfinished respond when GitHub is slow? | Responsiveness | Minimize local overhead, show progress during slow checks and measure API delays separately. Set numeric budgets from prototype measurements. | Project owner | Performance tests | [NFR-001](#nfr-001) |

## Design and architecture checks

During interface design, walk through [the usability tasks](#usability-evaluation) using help, plain output, the TUI and a scripted caller. Check command structure against P-003. Compare the evidence in each view against P-004. Verify that readers can identify gaps in the evidence under P-005.

During architecture review, trace a single change from observation to display and acknowledgment. Show how the design preserves P-001 and P-002. Check that each interface uses the same operation under NFR-007. Verify that older callers can still use it safely under P-006. A design that needs a live terminal to evaluate an objective fails this check.

Use Go under [DEC-006](../decisions/006-implementation-language.md). Complete storage validation and select the GitHub client library during architecture design. Verify the selected storage driver against [atomic updates and recovery](#nfr-003), concurrent access and retained change history. Evaluate client libraries against [direct API access and partial coverage](#fr-050).

Verify Go builds across supported operating systems and CPU architectures. Test cross-compilation with Cobra, Bubble Tea v2, the storage driver and the GitHub client. Record any native dependencies or target-specific build steps.

Consider GoReleaser as one option for automating builds and packaging. Evaluate release tools against the [installation paths](#fr-049) and supported targets.

Distinguish build targets from officially supported platforms. For each supported OS and CPU combination, run the resulting binary in a matching environment. Verify installation, plain and structured output, local state locking and recovery, and keyboard navigation in the TUI. Record shell completion results for each supported shell separately.

### Design references

- [Emily Goldfein, Designing CLI Tools](https://medium.com/@emilygoldfein/designing-cli-tools-a8e0858f606e) discusses grouping, visual emphasis and consistent command language.
- [Carolyn Van Slyck, Designing Command-Line Tools People Love](https://carolynvanslyck.com/talk/go/cli/#/) covers command design, configuration and tests that run without a command parser.
- [Charm](https://charm.land/) illustrates potential terminal interactions. [Huh’s accessible mode](https://github.com/charmbracelet/huh#accessibility) illustrates an alternative to full-screen forms.

## Related artifacts

### Decision records

- [DEC-001](../decisions/001-objective-updates.md) explains how concurrent callers can update one objective without losing independent changes.
- [DEC-002](../decisions/002-global-acknowledgment.md) explains why acknowledgment is shared and how the set of change IDs limits its scope.
- [DEC-003](../decisions/003-github-access.md) records the GitHub API and credential boundaries.
- [DEC-004](../decisions/004-embedded-registry.md) establishes the local registry.
- [DEC-005](../decisions/005-registry-engine.md) compares the storage prototypes and defines the validation criteria.
- [DEC-006](../decisions/006-implementation-language.md) selects Go.
- [DEC-007](../decisions/007-cli-and-terminal.md) selects Cobra and Bubble Tea v2 and describes the launch animation.
- [DEC-008](../decisions/008-platform-boundary.md) approves independent access and optional coordination.
- [DEC-009](../decisions/009-transaction-boundary.md) places rule evaluation inside a short registry transaction.

### Architecture and proposals

The [platform proposal](../proposals/architecture/platform.md) compares the options for independent and coordinated checks. The [registry proposal](../proposals/architecture/local-registry.md) compares storage designs. The [engine trials](../decisions/005-registry-engine.md#timings) measure local operations. The [component proposal](../proposals/architecture/components.md) traces a refresh that overlaps an acknowledgment.

### Planned artifacts

An implementation specification and CLI contract should cover registration, recovery, change detection and reporting. A recovery guide should explain how to handle interrupted checks and unavailable sessions.
