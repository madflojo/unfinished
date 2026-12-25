---
id: IMPL-001
title: "CLI contract"
status: draft
owner: "Unfinished project owner"
---

# IMPL-001 — CLI contract

## Scope and inputs

A caller can register a GitHub pull request (PR), check for changes and accept follow-up work. `status` contacts GitHub. `pending`, `show` and `history` read local records. Only `ack` and its interactive equivalent accept work.

**Draft for review.** The commands and results below illustrate a proposed version 1 interface. The [first build with help and version](https://github.com/madflojo/unfinished/tree/2a052e6fb88543ce20711465d994c439d52ff75d) does not include the tracking commands below. Start with the [walkthrough](#check-one-session), [command reference](#service-interfaces), [JSON contract](#structured-output) or [review questions](#open-questions).

- [PRD-001](../../prds/001-unfinished.md#functional-requirements) defines the facts, actions and recovery guarantees. FR-008 through FR-022 govern signal classification.
- [DEC-001](../../decisions/001-objective-updates.md) and [DEC-002](../../decisions/002-global-acknowledgment.md) govern shared edits and acknowledgment.
- [DEC-003](../../decisions/003-github-access.md) and [DEC-007](../../decisions/007-cli-and-terminal.md) define GitHub access and terminal behavior.
- [DEC-009](../../decisions/009-transaction-boundary.md), the [component proposal](../../proposals/architecture/components.md) and [Level 3 CALM view](../../../architecture/approved/transaction.calm.json) define the transaction boundary.

This contract covers the process boundary. GitHub query selection, database schema, terminal key bindings and animation frames belong in separate specifications.

## Implementation map

| Component | Responsibility | Proposed addition | Contract |
| --- | --- | --- | --- |
| Cobra CLI | Validate the complete invocation before any effects. | Command tree and result writer | [Commands](#service-interfaces) |
| Application operations | Resolve scope, coordinate reads and return typed outcomes. | One operation per request | [Invariants](#behavior-and-invariants) |
| GitHub reader and domain rules | Identify evidence gaps and classify verified changes. | Return facts with stable resource identities. | [Baseline](../../prds/001-unfinished.md#fr-002) |
| Registry adapter | Recheck scope and commit changes. | Return durable IDs and write outcomes. | [Storage](#datastores) |
| Terminal browser | Browse offline and request explicit actions. | Reuse the same operations. | [Terminal behavior](#terminal-behavior) |

## Behavior and invariants

### Check one session

Register a PR without creating a session first.

```sh
unfinished add https://github.com/example/lib/pull/42
```

Example result with a failed build at registration

```text
Added p7  github.com/example/lib#42  session s1  active  baseline complete
Build failed  c8 pending (baseline)  0 new changes
```

With `--json`, the same registration returns the following object. The registration result is `created`, `existing` or `awaiting_baseline`. A rejected registration returns an error.

```json
{"result":"created","item":{"id":"p7","pr":"github.com/example/lib#42","session":"s1","origin":"s1","state":"open","monitoring":"active","baseline":"complete","unresolved":0,"ci":{"failed":1},"pending":1,"pending_id":"c8"}}
```

Use the returned session ID for a second PR. Check both PRs together.

```sh
unfinished add https://github.com/example/api/pull/9 --session s1
unfinished status --session s1
```

Example result after a new approval on p7 and denied access to reviews and threads on p9

```text
Session s1   2 selected   1 complete   1 incomplete   2 of 2 shown
1 new change   1 pending (includes 0 new pending)
p7  github.com/example/lib#42  s1  Open   Build failed (c8 pending)
    New approval by alex (c9)
p9  github.com/example/api#9   s1  Open   Reviews and unresolved count unknown (access denied)
    Last complete 2026-01-12T13:00:00Z   Check access, then run unfinished status --item p9
```

Inspect the failure offline. Preview acceptance, then accept that change for everyone sharing the registry.

```sh
unfinished show c8
unfinished ack c8 --preview
```

Example preview

```text
Registry r1   p7   c8   Build failed
Accept for all callers sharing this registry. No changes saved.
```

After reviewing the preview, accept c8 and inspect the saved status. If the caller switches from registry r1 to r2, the same c8 argument fails with `wrong_registry` (exit 2). The caller must select r1 again. Neither registry changes on rejection.

```sh
unfinished ack c8
unfinished status --item p7 --offline
```

The last command still shows the failed build and labels c8 accepted. A complete check that verifies a passing replacement clears the failure. History retains both events. To retry only the incomplete read after restoring access, run `unfinished status --item p9`.

### Select and refresh work

1. Resolve all explicit IDs in one registry. Intersect selectors before GitHub access. Never substitute a wider scope for invalid input.
2. Freeze the matching active IDs for this invocation. Include optional contributions, previous failures and active placeholders. Respect rate limits and identify deferred items.
3. Fetch outside the write lock. Recheck identity, registration generation, scope and evidence revision in each PR transaction. Preserve concurrent acknowledgments. Reuse [identical complete evidence](app.md#which-observation-wins). For conflicting evidence, allow [one deferred retry](app.md#retry-budget) outside the lock only if the target still qualifies. If retries run out, report an incomplete read.
4. Commit a complete observation with its changes and objective effects. The first complete read establishes a baseline. Baseline findings can be pending but contribute zero new changes. Compare later reads with the last complete observation.
5. On partial reads, show verified facts alongside unknown signals. Preserve the previous complete observation and pending work. Label older facts as last known. An incomplete read cannot finish monitoring.
6. Report after commit. Stop refreshing verified merged or closed PRs. Keep unmerged closure pending until accepted. Acknowledgment never changes PR status or satisfies a required merge.

## Service interfaces

### Choose the interface

To open the browser with a specific registry and reduced motion, set `UNFINISHED_REGISTRY` and `UNFINISHED_REDUCED_MOTION=true` in the environment. Then run `unfinished` without arguments. Passing flags selects the CLI.

| Invocation | Behavior |
| --- | --- |
| `unfinished` with stdin, stdout and stderr connected to interactive terminals | Open the terminal browser on saved data. Only an explicit refresh contacts GitHub. Normal quit exits 0. |
| `unfinished` with any stream closed or redirected | Print help and exit 0 without reading stdin, opening the registry or contacting GitHub. A failed output write exits 1. |
| Any command or flag | Stay in the CLI. With only valid global options, print help in the selected format. For example, `unfinished --json` returns JSON help and exits 0. Invalid syntax exits 2. |

The bare invocation is the explicit browser launch. No separate browser command exists. Result count never changes the interface.

### Identify work

Use `unfinished COMMAND [OPTIONS]`. Metavariables in capitals stand for caller values. Brackets mark optional arguments. Use short, case-sensitive UUID strings for session, objective, item and change IDs. Encode the full UUID in a compact, shell-safe form. Never truncate it or reuse an ID. Each change ID binds its issuing registry identity. Examples abbreviate these IDs for readability. Copy full IDs. Reject prefixes, repeated scalar flags, conflicting options, unknown commands and extra arguments. Suggest a correction when clear. Never execute a suggestion.

### Register and inspect

| Invocation after `unfinished` | Effect and result |
| --- | --- |
| `add URL [--session ID] [--objective ID]` | Save a new registration and attempt its first read. Return item, canonical PR, origin, current session, objective, monitoring and baseline. |
| `status [--offline]` | Refresh all matching active PRs by default. With `--offline`, read saved status and times only. |
| `list` | List local registrations, including stopped and retired items. |
| `pending` | List every unaccepted actionable finding in scope, including baseline findings and work on stopped or retired PRs. |
| `history` | List retained transitions, including accepted and resolved changes. |
| `show ID` | Inspect one item, change, session or objective locally. Include related IDs and evidence links. |
| `ack CHANGE... [--preview]` | Accept the exact supplied set globally or preview its effect. |

`URL` is an HTTPS PR URL on GitHub.com or a configured Enterprise host. Reject user information, query strings, fragments and ambiguous paths. Normalize host and repository case, trailing slash and decimal PR number. Include host and port in identity. Never send credentials across hosts or follow an unverified redirect.

Omit the session to generate one. Instead of `--session`, supply `--platform NAME` with optional `--native-id VALUE`. A complete pair reuses the same session. A platform alone is descriptive. Reject a native ID alone. Never use a session as authorization.

Look up the PR before allocating a session. A duplicate returns the existing IDs without refreshing. Omitted associations remain unchanged. Reject conflicting explicit associations with the saved IDs. If the first read fails after registration, return the saved ID and `baseline: "missing"`. Retry with `status --item ID`.

### HTTPS trust

Verify the server certificate chain and hostname by default. For `add`, online `status` and `doctor`, a caller can choose one of these options per configured GitHub authority. Match the normalized host and port exactly. An omitted port means 443.

| Example | Effect for this invocation |
| --- | --- |
| `--host-ca github.example.com=/path/to/ca.pem` | Add the public CA certificates in this PEM file to normal trust for this host. Keep hostname checks enabled. |
| `--insecure github.example.com:8443` | Keep HTTPS but skip certificate and hostname verification for this authority. An impersonator could receive the account token and supply false data that changes the registry. |

Reject an unknown authority, duplicate or conflicting flags for one authority, offline use and missing values with exit 2 before any request or write. Fail an unreadable or invalid CA file with exit 1 before connecting. Never fall back to insecure mode. A flag cannot select another account, enable a host or expand the requested scope.

Warn on stderr before insecure access in text mode. In JSON mode keep stderr empty and include `"insecure_hosts"` with the selected authorities in the single response. Keep other hosts verified. Never save the bypass as a preference or reuse it on a later invocation. Only verified CA settings may carry over to the terminal browser.

### Scope and pages

`unfinished status` refreshes every active PR across all sessions. A selector limits the refresh to matching active PRs. The bare command `unfinished` stays offline.

Successful online status checks can remove expired local history within the requested scope under the [retention rules](app.md#retention-cleanup). Use `status --offline` to inspect saved state without cleanup.

`status`, `list`, `pending` and `history` accept `--session ID`, `--objective ID`, `--repo HOST/OWNER/REPO` and `--item ID`. The session selector uses the current association. Show original and current sessions in detail. With no selector, identify the scope as all sessions.

`status --include-inactive` adds saved retired and terminal rows without checking them. Show any PR that stops during this run. Count complete and incomplete coverage only for active targets at selection time. Identify saved inactive rows separately. An unknown ID is an input error. Valid empty selections succeed with `empty_registry`, `no_matches` or `no_active` in that order of precedence. A complete check with zero changes returns normal rows.

If an item leaves scope, is cleared or changes generation during a refresh, discard its response. Keep it in the original selected count as incomplete. Emit a redacted gap row in place of PR details. Use `{"discarded":true,"gaps":[{"signal":"registration","code":"scope_changed","retry":"reselect"}]}`. Never echo discarded evidence or retry that item independently. Exit 3 and rerun the original scoped selection only if its selectors still exist. Preserve other committed results.

If an originally valid explicit selector vanished, replace `scope_changed` and `reselect` with `selector_gone` and `inspect_first`. Keep the redacted row and exit 3. Stop retries. Inspect the local registration list without the vanished selector. Never broaden a network request or recreate a registration automatically. A fresh request with an unknown ID still exits 2. If the selector vanishes between attempts, treat that exit 2 after `reselect` as a reason to stop and inspect locally.

`status --view changed|pending|blocked|incomplete|all` defaults to `all`. Apply the view after checking the scope. Always include incomplete rows and full coverage counts. Reject `changed` in offline mode. Use `history` after a lost response.

For lists, status, history, pending, edit previews and nested collections in `show`, use `--limit N` (1–500, default 50). Sort by full ID in ascending byte order using the original selection ID for discarded rows. For changes, sort by observation time descending, then ID ascending. Return one page. A page limit never limits the check.

In detail views, keep related reasons together. Return a maximum of five reason entries per expanded row, ordered by code and then change ID. If more exist, include `reason_page` with `shown`, `total` and `next`. Run `unfinished page CURSOR` with that next cursor to read the remaining entries and exact IDs offline. Never collapse distinct pending IDs into one entry. Keep coverage gaps visible separately. Return one gap per unavailable signal category with an affected count for repeated failures. Detail collections use the same page limits. A gap always counts toward coverage even if the requested view hides other reasons.

Continue with `unfinished page CURSOR [--json]`. The opaque cursor contains no credentials, raw GitHub content or authority to mutate. The cursor binds the registry, scope, view, ordering, page size, result revision and a bounded run identifier on durable changes. Reconstruct from retained records without a network request or a saved report. Validate the cursor before use. If the result can no longer be reconstructed, return `restart_page`. Restart the original selection. Use offline history for prior changes. Paging never acknowledges work.

### Accept work and edit registrations

`ack` requires at least one change ID. It immediately accepts pending changes in the validated set globally without a confirmation prompt. Use `--preview` for a read-only check. Acknowledgment leaves the PR state unchanged. Multiple IDs explicitly request a batch. Deduplicate them, validate the entire set and apply it atomically. Preview returns the exact IDs, affected items, registry and global effect without writes. A missing, foreign, unknown or expired ID rejects the batch. Classify each valid ID as `accepted`, `already_accepted`, `resolved` or `informational`. Resolution takes precedence over prior acceptance in these counts. Retain both facts in history. Accept only pending IDs. A new edit receives a new ID. Never accept by filter, cursor or implicit default.

For example, preview two pending changes before accepting them.

```sh
unfinished ack c12 c14 --preview
```

The preview identifies c12 on p7 and c14 on p9. Both would leave the shared pending list. After checking both IDs, apply the batch.

```sh
unfinished ack c12 c14
```

If c14 expired after preview, the command exits 2 and leaves c12 pending. If c14 resolved instead, the command accepts c12 and reports c14 as resolved.

If output was lost before the caller received an operation ID, use `cleanup --recent` in the original registry. Return a local page of retained operations with IDs, times, states and confirmed counts. Never infer success from the most recent entry alone. If the caller cannot identify the operation uniquely, keep its outcome unknown.

For a known operation, run `cleanup --inspect ID` offline in the original registry. Return `committed` with confirmed counts for a receipt, `reserved` for an outstanding reservation or `unknown` for missing evidence. Inspection is read-only. Both inspection modes reject selectors, `--apply` and each other.

The following edits preview by default. Repeat the same request with `--apply TOKEN` from the preview to commit. For a paged preview, disclose the full affected count on every page. Return the apply token only on the last page of the unchanged selection. The opaque token binds the registry, operation, targets, proposed values and relevant saved versions. Recheck under lock. Show old and proposed values, affected IDs, retained history and recovery steps. A stale preview returns current values for reconciliation. An already satisfied association edit succeeds without writing again.

| Invocation | Effect when applied |
| --- | --- |
| `move --item ID --session ID` | Change the current session. Preserve origin and pending work. |
| `retire --item ID` or `resume --item ID` | Pause local monitoring or restore a retired registration. Preserve history. Reject resumption of a merged PR. A closed, unmerged PR requires the explicit check below. |
| `objective link --objective ID --item ID` | Add one existing item. Reject membership in another objective. |
| `objective unlink --objective ID --item ID` | Keep the registration. Require `--remove-required` in both requests to detach a specifically required item. |
| `objective mode --objective ID --mode all\|specific` | Replace the condition under an exclusive lock. Entering Specific starts with no required members. All requires every linked PR. |
| `objective require --objective ID --item ID` or `objective optional --objective ID --item ID` | Change one linked role in Specific mode. Preserve unrelated edits. |
| `cleanup --release ID` | Preview the entire hold offline. Confirm with `cleanup --release ID --apply TOKEN`. Reject selectors and inspection flags. Release only the hold, even if a PR reopened. Report the release without deletion counts. A stale confirmation exits 4. |
| `cleanup [SELECTORS]` | Preview expired standalone PRs and whole objectives using the [status selectors](#scope-and-pages). Omit selectors for the full registry. Apply with the same selectors and `--apply TOKEN`. Never contact GitHub or override retention. |
| `clear --repo HOST/OWNER/REPO` | Remove local PR data for that repository. Preview all affected records and retained identifiers. Never change GitHub. |

For a retained PR closed without merge, `resume --item ID` previews one GitHub read without contacting GitHub. Only `resume --item ID --apply TOKEN` requests it. Validate the preview, fetch outside the lock and recheck the registration and token before commit. Only a complete read of the same reopened PR can restore active monitoring. Record the reopening under the original ID. Preserve history, prior acknowledgments and pending work under the usual rules. A still-closed or now-merged PR remains stopped. Report a verified merge if observed. A denied, ambiguous or incomplete read exits 3 without changing the prior complete state. A stale target exits 4. Ordinary status continues to skip stopped PRs.

Create directly with `unfinished objective add --name NAME [--mode all|specific]`. Default to All. Names are nonempty display text. Use the generated objective ID for later operations. After lost output, inspect `unfinished objective list` offline before repeating creation. This list supports the same paging rules. A new PR in Specific mode is optional. An empty required set always leaves completion unmet. Show contributing sessions, roles, verified merges, unknowns and unmet requirements. A session subset must identify excluded contributors and cannot establish completion.

Clearing removes standalone registrations and their history. Preserve only the matching key, item ID, session associations, monitoring state, objective and role for each linked placeholder. Return the placeholder variant below. A previously stopped linked item becomes an active placeholder for identity verification unless explicitly retired. Never display the cleared PR reference, signal details or previous facts. Retirements still suppress network access. Retry identity verification on the next applicable refresh. Only a verified match can establish a fresh baseline. Never reconstruct deleted history.

Unlinking a placeholder removes only the objective and role. Keep the standalone placeholder registered and unverifiable. Retain its monitoring state and matching key. An active placeholder can reconnect even after unlinking. A retired one must first resume.

### Help, settings and completion

- `help [COMMAND ...]` and `--help` group tasks, show the first workflow and document defaults, examples, outputs, network access and effects. `version` reports the build and supported formats. These commands and completion work outside a checkout without configuration, credentials or registry access.
- `config show [--host HOST]` reports effective nonsecret settings, sources, registry path, host, account and credential availability offline. Report an unknown identity explicitly. `doctor --host HOST` labels its online account check and distinguishes missing credentials, denial and connectivity problems. It makes no registry changes.
- `config set KEY VALUE` saves one local preference. Support `plain` and `reduced-motion` (true or false, default false) and `retention-days` (positive whole days, default 30). Explain expiry before shortening retention. No preference can authorize an edit or enlarge a selection.
- Global flags `--plain`, `--reduced-motion` and `--registry PATH` override matching `UNFINISHED_` environment variables (uppercase, hyphens become underscores), then user settings, then defaults. The preference flags `--plain` and `--reduced-motion` accept `=false`. Use `--json` and `--help` without a value. Registry selection defaults to the user data directory. Never read credentials from command arguments. Use host-specific credentials or explicitly configured `gh` reuse. Continue permitted reads without credentials.
- `completion SHELL` emits a script from command definitions only. In Bash or Zsh, run `source <(unfinished completion bash)` or `source <(unfinished completion zsh)` after enabling shell completion. In Fish, run `unfinished completion fish | source`. In PowerShell, run `unfinished completion powershell | Out-String | Invoke-Expression`. Offer valid commands and flags only.

### Terminal behavior

For help and completion, return the requested text in the JSON field `text`. For `version --json`, return the [build and JSON format version](#read-a-command-result).

Treat all remote text as untrusted data. Omit raw message bodies by default in every format. Construct evidence links only from validated HTTPS destinations on the registered host and verified resource identifiers. Omit unsafe links. Generate suggestions and recovery commands from local command definitions and typed IDs. Never use PR text to select a session, route work, grant permission or construct commands. Restrict registry and settings files to the intended user. Exclude credentials from records and both output streams.

Print readable, linear text on stdout. Print human diagnostics on stderr. Escape untrusted control characters and preserve full IDs and recovery steps. Disable color, redraws and interactive paging on redirection. With both outputs on terminals, show progress on stderr during a slow fetch. Show completed and total items or the current step. Use the [worker animation](../../prds/001-unfinished.md#fr-036) only while waiting. Use static text in plain, narrow or reduced-motion settings. Clear transient frames before any result or exit.

Use the [launch rules](#choose-the-interface) before initializing the browser. Follow [FR-048](../../prds/001-unfinished.md#fr-048) for launch, selection, navigation, reduced motion and exit. Confirm the selected change ID and global effect before acceptance. Preserve selection by ID after reordering.

### Structured output

`--json` requests one compact UTF-8 JSON object and a newline on stdout, even for invalid input. Recognize the flag before command validation. Before the `--` separator, an invalid `--json=value` also selects JSON for the error. Reject the assignment with exit 2 and omit its value. Require no stdin. Keep stderr empty. Never emit prompts, progress, ANSI sequences or raw comment bodies. If stdout fails, the object may be missing or truncated. Discard incomplete output and inspect durable state.

#### Read a command result

Use the process exit code to classify the result. Read the fields for the command you ran. Do not require `outcome` or `write` on the wire. The application keeps both internally. A successful `ack` reports accepted IDs. A preview reports the proposed changes and never saves them. A successful `status` describes the observed work, even when a build failed. Online status saves completed observations and partial attempts. Offline reads, previews and discarded items save nothing. For failed or cancelled operations, include any confirmed effects that a caller cannot infer from the result. An unconfirmed save always takes precedence over a cancellation.

Preserve the existing v1 version response, including `text`, `outcome` and `write`. Keep the [existing success and invalid-argument fixtures](https://github.com/madflojo/unfinished/blob/2a052e6fb88543ce20711465d994c439d52ff75d/tests/acceptance/version_test.go) for this command. New commands return only their own results and applicable errors. Before relying on a binary, run `unfinished version --json` offline. Check the integer `v` against supported JSON formats. Repeat the check if the binary changes. Preserve the format version with results stored outside the calling process. Whether each result must also identify its version remains [open](#open-questions).

```json
{"v":1,"outcome":"ok","write":"none","text":"unfinished dev (text, JSON v1)"}
```

#### Default status summary

Report current facts and changes. Leave prioritization, routing and remediation to the caller. Keep command errors separate from PR facts. Never suggest who should act or how to fix a PR.

Show objective progress alongside PR rows in the default status view. Include each registered objective once, even when it has no active PRs. `status --objective ID` shows the selected objective across its contributing sessions. Use saved evidence for inactive members. Offline status uses saved evidence throughout.

Count verified merges across the full required set before paging PR rows. Optional PRs do not affect this count. An empty required set, an unverified required merge or a required PR closed without merging leaves the objective incomplete. A filtered subset cannot establish completion. Keep objective progress separate from PR check coverage and pending acknowledgments.

For example, two required PRs have merged and the third awaits review. The text summary reads `o1  Upgrade authentication  Incomplete  2/3 required PRs merged`. Only the open PR needs a refresh. Here is the proposed result of `unfinished status --objective o1 --json` (exit 0).

```json
{"scope":{"objective":"o1"},"counts":{"selected":1,"complete":1,"incomplete":0,"new":0,"pending":0,"new_pending":0},"objectives":[{"id":"o1","name":"Upgrade authentication","complete":false,"merged":2,"required":3}],"items":[{"id":"p3","pr":"github.com/example/auth#103","session":"s1","state":"open","last_complete":"2026-01-12T15:00:00Z","last_change":null,"unresolved":0,"ci":{"passed":4},"flags":["review_requested"]}],"page":{"shown":1,"total":1,"next":null}}
```

For `status --json` and the item returned by `add --json`, use these fields on normal PRs. Count the full PR before applying output limits.

| Field | Meaning |
| --- | --- |
| `unresolved` | Number of distinct inline comments, including replies, in unresolved review threads. Count each comment once, regardless of edits or acceptance. Exclude general conversation comments. |
| `ci` | Counts by current outcome on the evaluated revision. Use `missing`, `queued`, `running`, `passed`, `failed`, `cancelled`, `timed_out`, `skipped` and `neutral` per [FR-015](../../prds/001-unfinished.md#fr-015). Count the latest attempt for each check or commit status once. Never count a linked workflow job again. |
| `pending`, `accepted` | Counts of pending findings and accepted findings that still apply to this PR. Omit zero counts on rows. Acceptance changes these counts without changing the observed facts. |
| `pending_id` | Include the first pending change ID in pending-list order whenever `pending` is positive. If the count exceeds one, retrieve the full set with `unfinished pending --item ID --json` using the PR item ID. Never infer acceptance of the rest. |
| `new` | Distinct codes for changes this invocation, including approvals and cleared blockers. Omit when empty. The `counts.new` total counts individual changes. |
| `flags` | Distinct codes for other current conditions such as `merge_ready`, `conflict`, `review_requested`, `approval_required` and `queued_for_merge`. Omit when empty. Sort both code arrays by byte order. |

For verified CI coverage, omit zero buckets. An empty object means no checks. Sum the buckets for the total. Never count missing evidence as zero. For incomplete CI or thread data, use null for the affected aggregate and name the gap. Use `"inapplicable"` for verified exclusions. Preserve known facts from partial reads in detail. If a gap affects a signal with pending findings, keep those findings in the pending count.

The following example represents the same mixed check as the [walkthrough](#check-one-session). It exits 3.

```json
{"scope":{"session":"s1"},"counts":{"selected":2,"complete":1,"incomplete":1,"new":1,"pending":1,"new_pending":0},"page":{"shown":2,"total":2,"next":null},"items":[{"id":"p7","pr":"github.com/example/lib#42","state":"open","last_complete":"2026-01-12T15:00:00Z","last_change":"2026-01-12T15:00:00Z","unresolved":0,"ci":{"failed":1},"pending":1,"pending_id":"c8","new":["approved"]},{"id":"p9","pr":"github.com/example/api#9","state":"open","unresolved":null,"ci":{"passed":2},"last_attempt":"2026-01-12T15:00:00Z","last_complete":"2026-01-12T13:00:00Z","last_change":null,"gaps":[{"signal":"reviews","code":"denied"},{"signal":"threads","code":"denied"}]}]}
```

Here p7 has one failed check and no unresolved comments. On p9, two checks passed. GitHub denied access to review threads, so the unresolved comment count is unknown. If only reviews are unavailable, keep the verified count. Each unknown count needs a gap that explains which input is missing.

#### Retrieve details only when needed

| Command | Additional evidence |
| --- | --- |
| `unfinished pending --item p7 --json` | Pending IDs, including c8, for explicit acceptance. |
| `unfinished show o1 --json` | Inspect the objective offline. Include all linked PRs across pages, including inactive members. Show each role and whether the merge is verified, outstanding or unknown. |
| `unfinished show p7 --json` | Saved individual checks, threads, reviewers, timestamps and acknowledgment evidence. |
| `unfinished status --session s1 --offline --details --json` | Expand each saved row with reasons, affected IDs and actors. No GitHub requests. |
| `unfinished history --item p7 --json` | Individual retained transitions including the approval by alex. |

`--details` is a presentation option for `status`. It preserves scope, counts, exit codes and refresh behavior. Without `--offline`, status still checks GitHub. The default summary omits individual reasons, actors, links and recovery prose. Keep gap codes and retry timing visible in both views.

After checking access, retry with `unfinished status --item p9 --json`. If p9 still lacks review evidence, retain the gap. Do not retry p7 or infer success from an empty pending list.

Example result for `unfinished ack c8 --json`

```json
{"accepted":["c8"]}
```

Example result for `unfinished status --session missing --json`

```json
{"error":{"code":"unknown_id","message":"Unknown session ID.","field":"session"}}
```

Omit empty ID arrays from acknowledgment results. Each omitted acknowledgment category has count zero.

Selection fields (`scope`, `counts`, `items` and `page`) apply only after successful selection. Omit them on input errors. If an operational failure prevents computing a result, omit unavailable fields and identify the failure in `error`.

| Field | Type and meaning |
| --- | --- |
| `scope` | Required object on scoped queries. Echo explicit selectors without flag prefixes. Use `{"all":true}` when unscoped. Include supplied external session references with the session identity. |
| `counts` | Required for status. Include `unchecked` on cancellation and whenever a failure leaves selected targets without a final result. Nonnegative integers across the whole selection before view and page limits. Complete plus incomplete plus any unchecked items equals selected. New includes informational changes. Pending includes new pending. Offline new counts are zero. |
| `cleanup` | On status or manual apply, include only confirmed deletions. For example, `"cleanup":{"items":2,"objectives":1}` means one objective and its two PRs. Both fields are nonnegative integers. Count each PR once, including standalone PRs. Omit this object for previews, no deletions or an uncertain purge. Keep refresh counts separate. In text, print both totals on one line when present. |
| `items`, `page` | Status always returns an `items` array and a page after selection. Use `[]` for a known empty selection. Other collections use their command-specific array and the same page fields. Shown and total count rows on this page and across the filtered view. Next is a cursor string or null at the end. |
| `objectives` | Include a summary array in default and objective-scoped status. Return an empty array when there are no objectives. Each entry gives the ID, name, completion flag and counts of verified required merges and required PRs. When objectives span pages, include a separate `objective_page` with `shown`, `total` and `next`. Apply the same limit and cursor rules as for PR rows. |
| Normal PR row (neither placeholder nor discarded) | Required strings `id`, `pr`, `state` (open, merged, closed or unknown). Include `session` unless inherited from `scope.session`. Include `objective`, `platform`, `native_id` when present and absent from scope. Include `monitoring` for inactive items. |
| Status freshness | Use registry observation times for these fields. Source event times do not establish freshness. On every normal status row include `last_complete` and `last_change`. Use null when unknown. Include `last_attempt` on incomplete rows and when it differs from `last_complete`. Otherwise the successful check time also identifies the attempt. Offline inspection preserves these times. Mark any values carried forward from a previous complete observation in `last_known`, an array of field names. |
| Placeholder row | Require `placeholder:true`, `id`, `session`, `state:"unknown"` and `monitoring` (active or retired). Include `objective` and `role` (required or optional) together only while linked. Omit `pr`. An active placeholder includes a gap until reconnection. Keep the private matching key in the registry. |
| `reasons` | Detail only. Array of concurrent facts. Each has a stable string code. Include applicable change ID, actor, `new:true` for a transition this run and `ack` for actionable changes (pending, accepted or resolved). Omit empty arrays of reasons and gaps. |
| `gaps` | Required on incomplete rows. The redacted row defined in [scope and pages](#scope-and-pages) replaces all other fields when discarded. Each names the unknown signal and a stable reason code. Include `retry_at` when a rate limit supplies a deadline. Preserve explicit safety restrictions such as `inspect_first`. Include `last_complete` on a normal row or null if never complete. Omit this timestamp for redacted rows and placeholders. Mark inapplicable signals separately in detail. |
| `error` | On invalid input, conflicts and failures, return a stable `code` and a plain `message`. A handled cancellation may also include this object. Branch on the code. Never parse the message or echo secrets. Include `field` when it identifies the problem. Include timing or safety instructions only when the caller needs them. |
| Change detail | Include `registry` (the saved registry ID) for offline identity checks. Return `id`, `item`, `pr`, `session`, `origin`, `kind` (baseline or transition), `observed_at`, `reason`, `before` and `after`. Include affected revision, resource, rule, link, acceptance and resolution evidence where applicable. |
| Item detail | Expand the PR row with `origin`, `monitoring`, `baseline`, `last_attempt`, `last_complete`, `last_change`, signal facts and a safe inspection step for each reason. Label stale facts with their observation time. |

In JSON, return `empty` with the applicable empty-selection code. Use strings for IDs and RFC 3339 UTC timestamps with a trailing Z. Use null for unknown timestamps, `unknown` for unavailable states and `inapplicable` for verified exclusions. Omit optional fields only when absent. Empty arrays mean a known empty collection. Ignore additive fields. Stop automated action on unsupported versions, unrecognized exit codes or unknown states relevant to that action. Breaking changes to selection, effects, types or exit meanings require a new major interface version and migration instructions.

#### How a script can recover

Capture the exit code and one complete JSON object. Check the [exit table](#failure-cases) and the fields for the requested command. If output is missing, truncated or inconsistent, stop automated changes. Inspect the original scope offline before retrying a write.

**Stale page, exit 4.** A caller reads a page of pending changes. Another session accepts a change before the caller requests the next page.

```json
{"error":{"code":"restart_page","message":"The selection changed. Start again at the first page."}}
```

Discard the old pages. Run the original pending query with the same selectors and start at the first page. Do not combine IDs from different selections or reuse the rejected cursor.

**Cancelled before a write, exit 130.** The caller interrupts `unfinished ack c8 --json`. The registry confirms rollback.

```json
{"error":{"code":"cancelled","message":"Acknowledgment cancelled. No changes saved."}}
```

This command accepted nothing. Respect the interruption. A later command can check whether c8 still needs attention.

**Confirmed save failure, exit 1.** The registry rejects the write and confirms that nothing changed.

```json
{"error":{"code":"write_failed","message":"Could not save the acknowledgment for c8."}}
```

**Interrupted during commit, exit 1.** The same caller loses confirmation while the registry commits c8. The command can still write its response.

```json
{"error":{"code":"save_unconfirmed","message":"Could not confirm whether c8 was acknowledged."}}
```

Use the registry error code `write_failed` only when the registry confirms that the affected write failed. Use `save_unconfirmed` when it may have committed. Both exit 1. Never infer rollback from a lost response. The caller already knows the IDs it supplied to an atomic `ack`.

Run `unfinished show c8 --json` offline. Verify the returned registry ID against the original registry when known. Inspect the related item's history. If the intent still applies, repeating the exact same IDs in the same registry accepts only those still pending. The [batch rules](#accept-work-and-edit-registrations) reject a missing, expired or foreign ID before writing anything. A later edit has a different ID. Never rebuild a retry batch from the current pending list. A later receipt establishes current state, not which attempt first recorded it.

For operations that can commit in parts, preserve confirmed effects separately from uncertain ones. For example, if a refresh saves p7 and loses confirmation for p9, include `"confirmed_ids":["p7"],"uncertain_ids":["p9"]` with the error. Include the registry identity and operation reference when needed to locate the affected records. Never expose provisional IDs. Use the [recovery rules](#failure-cases) for destructive operations.

## Package, class, and method interfaces

| Proposed Go symbol | Signature | Behavior | Change |
| --- | --- | --- | --- |
| `cli.Run` | `Run(ctx context.Context, args []string, out, diagnostics io.Writer, app Runner) int` | Parse arguments without the executable name. Write one response and return its exit status. | Add the command adapter. |
| `Runner.Execute` | `Execute(ctx context.Context, request Request) Result` | Accept validated input. Return typed data, outcome, gaps and write state. Propagate cancellation. | Add the application boundary shared with the browser. |

Keep Cobra and Bubble Tea types out of application requests. Only the process entry point exits. The registry supplies commit evidence before rendering begins.

## Datastores

| Store and affected objects | Schema or migration | Invariants and access | Rollout and recovery |
| --- | --- | --- | --- |
| [Local registry](../../decisions/004-embedded-registry.md) | Sessions, objectives, items, attempts, observations, changes and acceptances. Physical schema pending. | One transaction per PR and affected objective. One transaction per acknowledgment batch. Never wait for GitHub or user input under lock. | Refuse incompatible data. Verify uncertain writes before retry. Preserve each objective through [retention](../../prds/001-unfinished.md#fr-045). |
| User preferences | Local settings. Physical paths pending. | Replace one validated setting atomically. Keep secrets outside preferences. | Preserve the previous file on failure. Report its location. |

## Failure cases

Scripts can use the process exit code without parsing text. The code describes whether Unfinished completed the requested operation. Use `--json` to decide which PRs need attention. For example, a single verified CI failure exits 0 with `"ci":{"failed":1}`. If Unfinished cannot read the CI result, status exits 3 with a gap. Text and JSON use the same exit codes. Never treat partial coverage as proof that all checks passed.

| Exit and internal category | Trigger | State and retry behavior | Recovery |
| --- | --- | --- | --- |
| 0 `ok` | Complete inspection, empty match, successful mutation or preview | A failed build still exits 0. | Inspect reasons and pending work. |
| 2 `invalid` | Bad syntax, unsupported combination or unknown ID | No writes or network reads. | Correct the indicated field. |
| 3 `partial` | One or more requested PRs lack complete evidence, even if all failed | Keep verified facts and pending work. Offline status repeats saved gaps. | For `reselect`, repeat the original selection. For `selector_gone`, stop and inspect locally. For rate limits, honor `retry_at`. Resolve access failures before checking again. |
| 4 `conflict` | Stale preview, conflicting registration or `restart_page` | No changes from the rejected operation. | Inspect current values and repeat selection or preview. |
| 1 `failed` | Registry, configuration, lock, diagnostic or output failure | Preserve committed items. Report uncertain writes. | Read local state before replaying a mutation. |
| 130 `cancelled` | Handled interrupt | Stop scheduling reads. Report completed and unchecked IDs where possible. | Inspect history and refresh outstanding items. |

A failed output write takes precedence. Otherwise report operational failure before cancellation, cancellation before partial coverage. If a commit cannot be verified, preserve any confirmed results. Use the recovery steps below. When safe, return separate `confirmed_ids` and `uncertain_ids` arrays. Limit each to 50 IDs. If more exist, give exact totals and an offline cursor for each remaining list. If storage cannot support continuation, mark the list incomplete and require inspection of the entire original scope. Omit routine `retry` and `action` fields. Use `retry_at` for a known UTC deadline. Reserve `retry` for restrictions such as `reselect` (original selection only) and `inspect_first`. Distinguish `denied`, `not_found_or_hidden`, `credentials_missing`, `rate_limited`, `unreachable`, `timeout`, `incomplete_read`, `lock_timeout`, `incompatible_data` and `write_failed`. Never reset a registry automatically. After lost output, use the same reconciliation steps as for an uncertain commit.

| Operation | Offline reconciliation |
| --- | --- |
| Refresh or acknowledgment | Read `history --item ID` or `history --session ID`. Verify each change before retry. Repeating the same acknowledgment set cannot accept later edits. |
| Retention cleanup | Return the operation ID with the uncertain outcome. Use `cleanup --inspect ID` to check the [cleanup marker](registry.md#recover-a-cleanup) offline. Inspect saved item and objective IDs offline with `list` and `objective list`. Missing records alone cannot establish who deleted them. Keep unresolved outcomes unknown. Never replay a purge automatically. |
| Clear | Run `list --repo HOST/OWNER/REPO` in the original registry. Compare every page with the preview IDs. Expect absent standalone IDs and redacted placeholders for linked items. Deleted history cannot confirm the outcome. |
| Registration, association or monitoring | Inspect `list` and `show ID` for current associations and monitoring state. |
| Objective or configuration | Compare `objective list` and `show ID`, or `config show`, with the intended change. |

Never replay a clear automatically. If targets remain, obtain a fresh preview and explicit confirmation. If any registration is new, replaced or reconnected, stop and review the changed scope. Never use the original confirmation to delete new data. If the original list is unavailable, leave the outcome unknown.

## Verification

Run each scenario with a disposable registry and controlled GitHub responses. Capture argv, stdout, stderr, exit status, requested PRs and durable state before and after. These checks are planned.

| Requirement | Scenario | Expected evidence |
| --- | --- | --- |
| [FR-007](../../prds/001-unfinished.md#fr-007) | Run default status with two required merges, one required PR awaiting review and an empty objective. Limit PR rows to one. Repeat in JSON and scope to the first objective. | Both formats report 2/3 and incomplete. The empty objective appears only in the full view and remains incomplete. Only matching active PRs receive requests. |
| [Global acknowledgment](../../decisions/002-global-acknowledgment.md) | Preview one pending change, then run `ack` on its ID without a prompt. Inspect it from another session. | Preview writes nothing. The second call records acceptance immediately for both sessions. The underlying PR state stays visible. |
| [FR-048](../../prds/001-unfinished.md#fr-048) | Run the bare command in a terminal, then with stdin closed and then with stdout redirected. Repeat with `--json` and an unknown flag. | Only the bare interactive invocation opens the browser. Headless help exits 0. JSON help returns one object. Invalid input exits 2. No implicit refresh. |
| [FR-035](../../prds/001-unfinished.md#fr-035) | Compare passing, failing and unreadable CI in text and JSON. | Both formats exit 0, 0 and 3 respectively. JSON distinguishes the passing result, failure and gap. |
| [FR-044](../../prds/001-unfinished.md#fr-044) | Round-trip each short ID to its full UUID and back. Retry with a prefix and a foreign change ID. | Exact round-trip. Invalid references exit 2 with no mutation. |
| [FR-025](../../prds/001-unfinished.md#fr-025) | Drop the first add response and repeat the URL. | Same item and session, one baseline, no duplicate findings. |
| [FR-005](../../prds/001-unfinished.md#fr-005) | Select two of three PRs across hosts. Deny reviews on one. | Only two requested, exit 3, healthy facts retained. A retry of the denied item makes one targeted check. |
| [FR-031](../../prds/001-unfinished.md#fr-031) | Accept 20 of 100 IDs. Edit a comment. Accept the original remaining 80 twice. | Second batch retry returns 80 already accepted. Only the edit remains pending. An unknown ID rolls back the batch. |
| [FR-005](../../prds/001-unfinished.md#fr-005) | Move one of two PRs to another session during a scoped read. | Exit 3, one complete and one discarded. Reselecting the session skips the moved PR. |
| [FR-031](../../prds/001-unfinished.md#fr-031) | Preview c8 in r1. Switch to r2 and submit c8. | Exit 2 with `wrong_registry`. Neither registry changes. |
| [FR-033](../../prds/001-unfinished.md#fr-033) | Change a required link after preview. Clear a repository during refresh. | Stale apply exits 4. Delayed results cannot restore cleared details. |
| [FR-034](../../prds/001-unfinished.md#fr-034) | Replay every complete JSON example with closed stdin. Test `--json=false`, `--json=` and `version -- --json` separately. | Each JSON request returns one object without progress, prompts or secrets. Both assignments return JSON and exit 2. The flag after the separator leaves stdout empty and exits 2. |
| [FR-036](../../prds/001-unfinished.md#fr-036) | Page 51 rows, reorder work and interrupt a later refresh. | 50 then one on unchanged data. Changed selection forces restart. History preserves committed transitions. |
| [FR-036](../../prds/001-unfinished.md#fr-036) | Read one PR with 1,001 pending edits and a missing signal. | By default, report 1,001 pending and the first pending ID without individual reasons. With `--details`, five reasons, a gap and an offline cursor. Collect 1,001 unique IDs without another read. |
| [NFR-006](../../prds/001-unfinished.md#nfr-006) | Inject hostile links, terminal controls, forged session instructions and canary credentials. | No unsafe links, active escapes, routing changes or leaked credentials in output, stored data or requests to other hosts or ports. |
| [FR-035](../../prds/001-unfinished.md#fr-035) | Confirm one write and lose confirmation of the next. | Exit 1 with `error.code:"save_unconfirmed"`. Verify the second ID before retrying. Preserve the first commit. |
| [FR-033](../../prds/001-unfinished.md#fr-033) | Preview clearing 51 items. Change one after reading page two. | Only page two supplies the apply token. Applying it exits 4 and clears nothing. |
| [FR-034](../../prds/001-unfinished.md#fr-034) | Compare default and detailed JSON for a failed check with a linked job and one accepted inline comment in an unresolved thread. | One failed check, one unresolved comment and one accepted finding in both views. Both expose the pending failure ID. Only details include the accepted comment ID and check metadata. Deny thread access and verify null with a gap. |
| [FR-047](../../prds/001-unfinished.md#fr-047) | Lose clear confirmation for standalone and linked PRs, then register another PR in the repository. | Offline reconciliation identifies the new ID. The old token cannot delete it. |
| [FR-042](../../prds/001-unfinished.md#fr-042) | Unlink an active placeholder and inspect it offline. Restore access and check it. | The row omits objective, role and PR reference. Reconnection establishes a standalone baseline. |
| [FR-036](../../prds/001-unfinished.md#fr-036) | Change the selection between preview pages. Separately lose confirmation after 501 confirmed writes. | Stale continuation returns `restart_page` without a token. Recovery returns 50 confirmed IDs and a path to inspect the rest. |
| [FR-022](../../prds/001-unfinished.md#fr-022) | Close without merging. Reopen upstream. Preview resume, deny the applied read, then retry with a fresh preview and access. | No automatic read. Denial preserves closure and pending work. Only a verified reopening restores the same active ID. |
| [FR-026](../../prds/001-unfinished.md#fr-026) | Clear a standalone registration during `status --item ID`. | Exit 3 with `selector_gone`, no deleted facts and no automatic retry. A fresh explicit check exits 2 without network access. |
| [FR-047](../../prds/001-unfinished.md#fr-047) | Deny a second refresh and inspect offline. | Latest attempt advances. Last complete check and last change stay fixed. Carried facts remain labeled. |
| [FR-040](../../prds/001-unfinished.md#fr-040) | Complete commands in all four shells without a registry. | No private suggestions, writes or network reads. |
| [NFR-007](../../prds/001-unfinished.md#nfr-007) | Repeat the workflow with a terminal, plain text, JSON and browser. | Same scope, IDs and effects. Check narrow screens, hostile text and cancellation. |

## Rollout and recovery

Before freezing version 1, the maintainer must capture golden transcripts for each command and exit path. Replay them across supported platforms and releases under [NFR-008](../../prds/001-unfinished.md#nfr-008). Stop rollout on scope expansion, secret exposure, lost pending work or incompatible output. Retain the previous compatible binary and registry until recovery tests pass. Record tested builds and platform evidence before marking CALM components observed.

## Open questions

- [x] **Q-001 — Should a bare status check refresh all active PRs?**
  - **Resolution** — Yes. See [scope and pages](#scope-and-pages) and [objective progress](#default-status-summary).
- [x] **Q-002 — Should explicit acknowledgment IDs be enough to commit?**
  - **Resolution** — Yes. [Accept immediately](#accept-work-and-edit-registrations) unless the caller requests `--preview`.
- [x] **Q-003 — Which exit codes should callers use?**
  - **Resolution** — The project owner approved the [six exit codes](#failure-cases) for text and JSON output.
- [x] **Q-004 — Should every JSON response include `v`, `outcome` and `write`?**
  - **Resolution** — Use [command-specific results](#read-a-command-result). Use the exit code for new commands. Preserve the existing v1 response for version discovery.
- [ ] **Q-005 — Should each result include `v`, or should callers check it through `version --json`?**
  - **Blocks** — Freezing version 1. Exact secondary command payloads, signal codes, cursor representation and platform settings paths remain open.
  - **Owner and method** — Maintainer supplies schemas and fixtures. Project owner reviews the [mixed check](#default-status-summary) and [recovery examples](#how-a-script-can-recover) with representative callers.
  - **Resolution** — Pending in [structured output](#structured-output).
- [ ] **Q-006 — Should `ack` distinguish an unconfirmed save from a confirmed failure?**
  - **Blocks** — Final acknowledgment error handling.
  - **Owner and method** — The owner reviews [interrupted acknowledgment](#how-a-script-can-recover) and the exact-ID replay cases.
  - **Resolution** — Pending. The draft uses `save_unconfirmed` when a write may have committed and `write_failed` for a confirmed failure. The caller can repeat the same IDs under the batch rules but cannot assume the first attempt failed.
