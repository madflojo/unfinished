---
id: PRD-002
title: "Track GitHub issues"
status: draft
owner: "Unfinished project owner"
---

# PRD-002 — Track GitHub issues

## Summary

A maintainer registers a bug and asks an agent to investigate it. A contributor
then edits a comment to add reproduction steps. The comment count stays the
same. On the next check, both the maintainer and the agent should see what
changed and whether someone has accepted the follow-up.

This backlog proposal adds GitHub issues as a work item after version one.
It leaves the approved [pull request scope](001-unfinished.md#scope) intact.

## Enduring intent

Extend [Unfinished’s purpose](001-unfinished.md#enduring-intent) to work
that starts before a pull request (PR) exists. Callers decide who acts.

## Initiative

Let a session track an issue by URL. A coordinator can then check issues
and PRs together without searching session transcripts. For example,
if GitHub closes a bug as a duplicate, the coordinator needs to see why it
closed before deciding whether the original problem is fixed.

## Outcomes and success measures

| Outcome | Measure | Baseline | Proposed target | When |
| --- | --- | --- | --- | --- |
| Find new work without rereading a discussion | Missed edits and duplicate pending changes in [FR-003](#fr-003) | Unknown | Zero of either in a full replay | Before issue support ships |
| Understand why work stopped | Incorrect completion claims across the [FR-002](#fr-002) cases | Unknown | Zero in each interface | Before issue support ships |

## Scope

### In scope

- Register individual GitHub issues and retain their session association.
- Inspect state, closure reason, labels and conversation changes in text,
  JSON and the terminal browser.
- Check registered issues on demand, including closed issues so a later
  check can detect reopening. Inspect saved results offline.

### Out of scope

- Creating or editing issues on GitHub, importing a repository’s backlog,
  following duplicate links automatically or monitoring in the background.
- Tracking assignees, milestones, projects or linked PRs.
- Counting issues toward an objective or changing PR completion rules.

### Constraints

Use the existing [GitHub access rules](../decisions/003-github-access.md)
for GitHub.com and GitHub Enterprise Server. Report missing information when
a host cannot supply it. Checks can miss changes reversed between reads.

## Principles

[Acceptance of work](001-unfinished.md#p-001) applies across sessions.
Acknowledging a comment accepts follow-up work. It leaves the issue unchanged.

## Functional requirements

### FR-001

**Register the right item.** Registering the same issue twice in one session
must return the same identity and preserve history. Include the host,
repository, issue number and work item kind in status. If GitHub identifies
the resource as a PR, explain the mismatch and create no issue registration.

**Verification.** Register issue 42 and record a change. Register it again and
compare its identity and history. Then register issue 42 in a
different repository and on another host. Expect three distinct items.
Try an issue URL that returns a PR and confirm the total stays at three.

### FR-002

**Show the observed state.** After each complete read, all interfaces must
agree on the following results.

| GitHub observation | Expected status |
| --- | --- |
| Open | Open |
| Closed as completed | Closed, completed |
| Closed as not planned | Closed, not planned |
| Closed as a duplicate | Closed, duplicate |
| Closed with missing or unfamiliar reason | Closed, reason unknown |
| Open after a verified closure | Open, with a reopening in history |

**Verification.** Replay each closure followed by reopening. Only an explicit
completed reason may produce a completed label. Retain earlier closures in
history and remove the old reason from current status on reopening.

### FR-003

**Identify changes that need attention.** Existing comments at the first
complete read are informational. A new comment or an edit to an existing
comment requires acknowledgment. Label and lifecycle changes are informational.
Show current labels and report additions. A removed label disappears from
the list without a separate alert.

**Verification.** Start with one historical comment. Edit its text without
changing its timestamp. Check twice. Each interface must identify the edited
comment and link to it. Expect one pending change, even after closing and
reopening the issue. Accept it in another session and confirm both sessions
show zero pending changes. Edit the same comment again. Retrying the first
acknowledgment must leave only the second edit pending. Accept that edit,
add a new comment and change a label. Only the new comment needs acknowledgment.

### FR-004

**Respect the selected scope.** An unfiltered status check includes registered
issues alongside active PRs. An issue, repository or session filter must
restrict the refresh to matching items. An offline check must show when the
caller last verified the saved data.

**Verification.** Register two issues in separate sessions and a PR.
Compare the displayed identities and requests for each scope. Check a closed
issue again after reopening it. Confirm offline inspection sends no requests.

## Non-functional requirements

| Concern | Target and acceptance check |
| --- | --- |
| Performance | In the scoped check in FR-004, record zero requests for unrelated items. |
| Reliability — availability | Deny access to one issue. Return the other selected results and identify the unavailable issue in the same check. |
| Reliability — resiliency | Fail the second page of comments. Preserve the prior complete comment baseline and pending work. On recovery, report each new change once. |
| Observability | In that partial check, identify the comment gap in text, JSON and the terminal browser. Show the verified state without claiming zero comments. |
| Maintainability | Run the same [reader contract](../decisions/011-work-item-reader.md) checks for issues and PRs. Neither caller needs provider-specific data to interpret status. |
| Security | Reject an unconfigured host before sending credentials. Use a test token and confirm no disclosure to other hosts, logs or saved results. |

**Recovery example.** Start with a closed issue. If the next check sees it
open but cannot read all comments, display open with a coverage warning.
Keep the last complete observation for comparison. If the issue is still
open on the next complete check, record one reopening. A closure seen only
during a partial check cannot establish a reopening in history.

Apply [the security requirements](001-unfinished.md#nfr-006) to issue data.
Replay hostile label and comment text online and offline. Verify that no
terminal controls run, no actions start and raw comment bodies stay hidden
by default.

## Assumptions

A caller can triage an issue from its identity, state, labels and comment
changes. The initial proposal leaves assignment and milestone tracking out
until a triage exercise shows a task that needs them.

## Open questions

| Question | Why it matters | How to resolve | Owner | Needed by | Status |
| --- | --- | --- | --- | --- | --- |
| Do maintainers need assignment or milestone changes? | Determines which events to track | Walk through a reassigned bug and a postponed release with a maintainer | Project owner | Scope review | Open |
| What are the baseline error counts? | Both outcome measures lack a baseline | Record the first replay against fixed cases and repeat on the release candidate | Test maintainer | Issue release evaluation | Open |
| How many closed issues can a full check afford to refresh? | Reopening detection consumes API requests | Measure calls and duration with mixed open and closed items under host limits | GitHub adapter maintainer | Before implementation | Open |

## Related artifacts

- [Global acknowledgment](../decisions/002-global-acknowledgment.md) governs shared acceptance.
- [Source contract](../specs/implementation/source.md) defines work items and coverage gaps.
- [GitHub reader](../specs/implementation/github.md) covers PRs today.
  Issue behavior needs its own acceptance cases before implementation.
