---
id: DEC-002
title: "Share acknowledgment across callers of one registry"
type: product
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
---

# DEC-002 — Share acknowledgment across callers of one registry

## Decision

Acknowledging a change means accepting the follow-up work. Every caller who uses the same registry sees that acceptance. Reading or forwarding a result does not change its acknowledgment state.

People and agents coordinate responsibility outside Unfinished. Acknowledgment grants no permissions and assigns no session. It proves neither delivery nor completion.

Approvals, passing checks and cleared blockers are informational. Failed checks and requests for changes create pending work. The same rule applies to human and automated reviews. At registration, an active formal request for changes is pending even if it has no inline comments.

### When GitHub resolves a blocker

On the first complete check that verifies resolution, clear only the matching pending items. Keep unrelated findings pending. For example, a passing build leaves an unresolved review thread open.

| Pending item | Evidence that clears it |
| --- | --- |
| Failed check | A passing result supersedes the same failure. |
| Comments, replies, edits and reopening ID in a review thread | GitHub shows that thread as resolved, even if nobody added a comment after it reopened. |
| CI/CD approval gate | The matching run or deployment receives authorization. |
| Merge conflict | The current head and base can merge cleanly. |
| Mandatory branch update or approval requirement left unmet by a dismissal | The requirement is satisfied or no longer applies. |
| Removal from the merge queue | GitHub confirms queue re-entry or merge. |

Unfinished needs an explicit resolution rule before it can clear any other type of change automatically.

Preserve the history and distinguish source resolution from a caller accepting work. Submitting an older change ID cannot turn a source resolution into a caller acknowledgment.

### Which changes a caller accepts

By default, a caller accepts one actionable change by ID. Bulk acceptance requires an explicit set of IDs. Unfinished generates output from stored observations, change history and acknowledgments. Storing entire reports would allow exact replay but would duplicate information and require separate retention rules. Stable change IDs let callers retry safely without saving output.

For example, a caller accepts 20 of 100 pending changes, then collects the remaining 80 IDs. If another edit arrives before bulk acceptance, submitting those 80 IDs leaves the new edit pending. An accepted failure still appears as failed in status until a verified result supersedes it.

## Context

A coordinator and a contributing session can both see the same review comment. The coordinator may forward it without accepting the work. The contributing session can accept the work while the thread remains unresolved on GitHub. Both callers need a consistent view of what remains pending.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| Separate acknowledgment per session | Each session has its own reading position | The same accepted change can still look unclaimed elsewhere | Rejected |
| Separate acknowledgment per consumer | People and scripts can keep independent inboxes | Requires consumer identity and separate state for each reader | Rejected |
| Share one acknowledgment per change within the registry | Every caller sees the same pending set for the same scope | A mistaken acknowledgment affects everyone | Selected |
| Limit acknowledgment to individual changes | Precisely targets accepted work | Large reports require repeated actions | Default, with explicit bulk acceptance by ID |

## Consequences

| Consequence | Affected scope | Follow-up | Owner |
| --- | --- | --- | --- |
| One caller’s action changes every current pending view | Session and coordinator reports | Verify both views after restart while the GitHub thread stays unresolved | Maintainer |
| A selection can differ from the current pending set | Bulk acknowledgment | Preview the supplied IDs and reject expired or ambiguous references without clearing work | Maintainer |
| Repeating a request must not accept a later edit | Change identity and retries | Retry individual and bulk operations after a new edit and compare affected counts | Maintainer |
| Accepting work does not ensure someone completes it | Coordination | Establish who will act before acknowledging on behalf of a workflow | Caller |

## Disposition

- **Outcome** — Accepted for callers sharing one local registry. Exact replay is outside version one. CLI syntax remains open.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — On 2026-12-19, the owner chose global acknowledgment. Initially, people and agents had to accept a whole report explicitly to acknowledge all its changes. PRD revisions `599654d` and `78705f2` record these choices. The owner later replaced saved reports with individual change history and explicit bulk acceptance by ID. The project owner also clarified that successes require no acknowledgment, replacing the earlier treatment of successful checks and approvals in [FR-031](../prds/001-unfinished.md#fr-031).
- **Revisit when** — Independent inboxes, multiple trust boundaries or synchronization across stores become necessary.

## Related artifacts

- [PRD 001, P-001](../prds/001-unfinished.md#p-001) defines acceptance of work. [P-002](../prds/001-unfinished.md#p-002) limits the meaning of a session ID.
- [FR-004](../prds/001-unfinished.md#fr-004) defines shared acknowledgment and retries.
- [FR-010](../prds/001-unfinished.md#fr-010) defines which findings a resolved thread clears.
- [FR-015](../prds/001-unfinished.md#fr-015) defines when a passing result clears a pending CI failure.
- [FR-030](../prds/001-unfinished.md#fr-030) distinguishes current state from change history. [FR-031](../prds/001-unfinished.md#fr-031) defines selection boundaries.
