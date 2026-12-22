---
id: IMPL-004
title: "GitHub pull request reader"
status: draft
owner: "Unfinished project owner"
---

# IMPL-004 — GitHub pull request reader

## Scope and inputs

Use `pkg/source/github` to read one pull request (PR) from GitHub.com or a configured GitHub Enterprise Server. The reader implements [IMPL-003](source.md) and follows [DEC-003](../../decisions/003-github-access.md). A caller can reuse the reader without a registry, terminal or running Unfinished process.

## Implementation map

| Location | Responsibility |
| --- | --- |
| `main.go` | Select a trusted host and account. Construct the reader and pass it to the application. |
| `pkg/source/github/client.go` | Validate references, construct requests, check response identity and collect pages. |
| `pkg/source/github/checks.go` and `reviews.go` | Translate GitHub responses into typed facts and gaps. Keep wire types private. |
| `pkg/app` | Call the [shared interface](source.md#package-class-and-method-interfaces). Check the selected registration again before writing. |
| `pkg/tracking` | Decide which changes require attention from the observations supplied by the application. |

For a refresh across hosts, `main` supplies a lookup function to `app`. For each selected registration, `app` uses its trusted host and account settings to obtain a `source.Reader`. Never use PR text to select an account. A denied read on one host leaves other hosts available.

## Behavior and invariants

1. `New` accepts one canonical host with an optional port and one trusted HTTP transport. Reject missing dependencies or invalid configuration before I/O. Construction makes no requests.
2. `Read` requires provider `github`, kind `pull_request`, the configured host and a canonical `owner/repo#number` key. Require two nonempty path segments and a positive decimal PR number. Reject dot segments, escapes, extra separators, queries and user information before calling the transport.
3. Derive HTTPS API destinations from trusted host configuration. Use the GitHub.com API origin for `github.com`. Keep Enterprise requests on the configured authority, including its port. The caller supplies a concurrency-safe transport bound to that API origin and account. It can use independent credentials or credentials from `gh`. It must reject other origins before adding credentials. Without credentials, continue permitted anonymous reads on that host. Never switch accounts.
4. Disable automatic redirects. Build subsequent requests from validated cursors or page numbers for the same operation. Never follow a supplied URL verbatim. Stop on repeated cursors, inconsistent identity or cancellation. Treat provider text as untrusted data.
5. Match the returned repository and PR to the request. Check the head and base revisions across dependent reads. Discard any facts that rely on a mismatched revision. A consistent revision alone cannot prove that every page arrived.
6. Return fresh caller-owned data. Never log raw requests, credentials or response bodies. A caller can reuse the reader concurrently. The caller retains ownership of the transport.

## Service interfaces

Use direct read-only GitHub API operations. The table defines required evidence. Host versions, endpoint choices and minimum permissions still need verification.

| Requirement | Evidence to collect | Example of incomplete coverage |
| --- | --- | --- |
| [FR-008 to FR-010](../../prds/001-unfinished.md#fr-008) | Conversation comments, inline replies, edits, thread membership and resolution | A missing reply page leaves the affected total unknown. |
| [FR-011 to FR-013](../../prds/001-unfinished.md#fr-011) | Review requests, decisions, dismissals, reviewer identity and [verified dismissal effects](evidence.md#signal-mapping) | A bot comment alone cannot establish approval. An approval shortfall alone cannot establish its cause. |
| [FR-014](../../prds/001-unfinished.md#fr-014) | Current labels | A missing page cannot establish removal. |
| [FR-015 to FR-017](../../prds/001-unfinished.md#fr-015) | Checks, statuses, runs, jobs, attempts and approval gates for the relevant revision | An unreadable gate cannot establish authorization. |
| [FR-018 to FR-021](../../prds/001-unfinished.md#fr-018) | Branch freshness, required updates, conflicts, merge rules and queue membership | A missing rule leaves the update requirement unknown. |
| [FR-022](../../prds/001-unfinished.md#fr-022) | Open, closed, merged or reopened state and stable identity | An ambiguous lookup cannot establish closure. |

Use these gap names for FR-008 through FR-022 in requirement order.

```text
comments, inline_comments, threads, review_requests, reviews, automated_reviews,
labels, checks, workflows, gates, freshness, conflicts, readiness, queue, lifecycle
```

Use `item` when the entire lookup fails. For a returned item, account for all 15 signals under the [coverage contract](source.md#coverage-and-validation). Populate [typed evidence](evidence.md#signal-mapping) alongside the item. Keep verified data from incomplete pages when the revision still matches.

## Package, class, and method interfaces

Private helpers handle validation and collection. The constructor returns a concrete reader. The compile-time check catches changes to either side of the contract.

```go
package github

import (
	"context"
	"net/http"

	"github.com/madflojo/unfinished/pkg/source"
)

type Config struct {
	Host      string
	Transport http.RoundTripper
}

type Reader struct {
	host   string
	client *http.Client
}

var _ source.Reader = (*Reader)(nil)

func New(cfg Config) (*Reader, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	return &Reader{
		host: cfg.Host,
		client: &http.Client{
			Transport: cfg.Transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (r *Reader) Read(ctx context.Context, ref source.Ref) (source.Result, error) {
	if err := ctx.Err(); err != nil {
		return source.Result{}, err
	}
	if !validRef(r.host, ref) {
		return source.Result{}, source.ErrInvalidRef
	}
	return r.collect(ctx, ref)
}
```

A caller can supply a fake reader to this function. For adapter tests, supply a fake `http.RoundTripper` to `github.New` instead. Both approaches exercise the same application signature.

```go
func refresh(ctx context.Context, reader source.Reader, ref source.Ref) (source.Result, error) {
	return reader.Read(ctx, ref)
}
```

For example, `reader, err := github.New(github.Config{Host: "github.com", Transport: transport})` creates a reader. Check `err` before calling `refresh(ctx, reader, ref)`. Inspect `result.Gaps` even when the call succeeds. A partial result can contain verified checks and no verified reviews.

### Data selection

Start with the requested scope and the [signal matrix](#service-interfaces). Fetch a field only when it supplies a saved fact, a displayed value or evidence needed to verify one of them. Use the same refresh for summary and detail views. [Offline details](cli-contract.md#service-interfaces) must work after the refresh without another request.

| Purpose | Request or reuse | Keep out of the registry |
| --- | --- | --- |
| Identify and display the PR | Verify the provider ID, repository, number and lifecycle. Reuse the registered host, key and validated PR link. | Duplicate PR URL, title, description and general update time. |
| Identify edits and review activity | Keep resource IDs, versions, relevant actors, links, decisions, mentions and code locations. Use a reliable revision when available. | Raw bodies, diffs, full profiles and unrelated mentions. Never request a profile just to decorate output. |
| Report builds and recovery | Keep the [required keys and relationships](evidence.md#identity-and-correlation), conclusions, gate state and available links. | Logs, artifacts, annotations and full workflow definitions. |
| Report merge conditions | Keep target and revision facts, governing requirements, blockers, queue state, position and removal reason. | Unrelated rules, repository history and diagnostic queue entry IDs. |
| Verify coverage | Use pagination cursors, selected host identity, revision checks and rate-limit headers while reading. Save coverage, gaps and retry bounds. | Raw responses, cursors, credentials and headers. |

Select the smallest field set the endpoint supports. Discard unavoidable extra response fields at the adapter boundary. Read raw comment text only when necessary to derive a required edit marker or reviewer mention. Discard it immediately after extraction. If a required fact cannot be verified, return a gap. Never use the lack of a display field as evidence that a required signal is absent.

Apply the [link rules](cli-contract.md#terminal-behavior) before returning evidence. Construct HTTPS links from the validated registered host and verified resource IDs. Never copy a remote URL with signed parameters or credentials. Omit a link if reconstruction is unsafe. Keep the verified status and ID.

### Optional provider data

A future consumer may define a narrow interface and test for it on the reader. Defer the method and any extra fetch until that consumer has a concrete need. The current contract has no diagnostics request. The CLI `--details` flag only changes presentation.

## Datastores

The adapter owns no durable state. Keep network reads outside the [registry transaction](../../decisions/009-transaction-boundary.md). Discard a delayed response if the registration changed or disappeared. The application handles [selection changes](cli-contract.md#select-and-refresh-work).

### Transport trust

Apply the [HTTPS trust rules](cli-contract.md#https-trust) in the caller’s transport. Isolate connection pools by origin, account and trust settings. Do not change global TLS defaults. Check the configured destination before attaching credentials, even when the caller explicitly bypasses certificate checks. Reject redirects and never derive trust settings from remote data.

## Failure cases

Use the [four read outcomes](source.md#read-outcomes). For a missing item, return an `item` gap without facts. A denied review request can leave other signals intact. The adapter reports codes and retry times. The application maps them to [CLI retry values](cli-contract.md#failure-cases).

| Evidence | Gap code | Retry |
| --- | --- | --- |
| Required credentials missing for this signal | `credentials_missing` | `after_fix` |
| Confirmed access denial | `denied` | `after_fix` |
| Missing or hidden resource | `not_found_or_hidden` | `inspect_first` |
| Confirmed rate limit | `rate_limited` | `at_time` with a known reset, otherwise `inspect_first` |
| Remote timeout or transport outage | `timeout` or `unreachable` | `now` on caller request |
| Inconsistent revision, redirect or unfinished page set | `incomplete_read` | `inspect_first` |

When one signal has several failures, use the first applicable code in table order. Prefer `timeout` over `unreachable`. For each signal, preserve the latest known reset in `RetryAt` even if another reset is unknown or a different error takes precedence. This time sets the earliest permissible retry. It cannot guarantee that all limits have expired. Omit it only when no reset is known. Never retry automatically. If the caller cancels, discard the in-flight result and preserve the context error.

## Verification

| Scenario | Expected result |
| --- | --- |
| Compare captured requests for identical fresh status and detailed status. Then open offline details. | Both refreshes select the same fields and pages. Offline details make no requests. No diagnostic, log, artifact or profile calls occur. |
| Supply signed, cross-host and credential-bearing links. Reopen the saved details offline. | Only safely reconstructed links survive. No secret appears in the result, registry, history or output. |
| Return a PR title, raw comment, oversized diff and unrelated headers as extra fields. | No raw values appear in results, history or output. Preserve the required edit and mention facts. |
| Import the reader from another module and substitute a fake in `refresh`. | Both compile. Neither needs the CLI or registry. |
| Refresh two hosts with different accounts. Deny reviews on one. Repeat without credentials for a public PR. | No account crossover. Keep permitted public checks and identify only the unavailable signals. |
| Try a mismatched port, encoded separator or wrong kind. Return a redirect or an off-host page link. | No request for an invalid reference. No credentials reach another origin. |
| Return a failed check, then deny reviews. Repeat with all signals verified. | First read retains the failed check and a review gap. The second reports the failure without a gap. |
| Repeat a failed page, then change the head between pages. | No inflated count or mixed-revision baseline. |
| Return two known resets and one unknown reset for the same signal in different orders. | Keep the later known time in both runs. If all resets are unknown, omit the time and use `inspect_first`. |
| Cancel during pagination and run concurrent calls under the race detector. | Cancellation propagates. Calls share no mutable results. |

### Coverage tests by host

Run these fixtures separately for GitHub.com and each supported Enterprise Server version. Record the API operation, permissions, pagination limits and observed gaps. Schema inspection alone cannot establish coverage.

| Fixture | Expected result |
| --- | --- |
| Edit a comment without changing the total. Deny the last reply page. | Detect the edit on a complete read. On the partial read, preserve pending work and explain the unknown count. |
| Deny reviews while threads and inline comments remain readable. | Keep the verified unresolved count. A bot comment alone never establishes approval. |
| Put the only failure in the oldest of 1,001 check suites. Test check runs and commit statuses with separate permissions. | Enumerate suites and runs or report a checks gap. Exhausting the [reference endpoint](https://docs.github.com/en/rest/checks/runs#list-check-runs-for-a-git-reference) alone cannot prove coverage. |
| Return no pending deployments while workflow authorization is outstanding. | Verify the workflow gate separately or report it as unknown. |
| Deny access to classic protection on a branch behind its base. | Report the drift. Require an update only if another verified rule establishes that requirement. |
| Confirm a merge while queue access is denied. | Report the merge and queue gap together. Preserve the last complete baseline. |

## Rollout and recovery

Before enabling a host version, verify each evidence group with controlled fixtures. Keep unknown signals visible as gaps. If a mapping fails, preserve prior observations and rerun the scoped check after correction.

## Open questions

- [ ] **Q-001 — Which API operations and permissions cover each supported host version?**
  - **Blocks** — Claims of complete coverage.
  - **Owner and method** — The maintainer verifies endpoints, permissions, identity checks and verified exclusions with host fixtures.
  - **Resolution** — Pending in [service interfaces](#service-interfaces).
- [ ] **Q-002 — How does a transport identify unavailable credentials?**
  - **Blocks** — Final authentication error mapping.
  - **Owner and method** — The maintainer tests a typed failure for both credential paths without parsing provider messages.
  - **Resolution** — Pending in [failure cases](#failure-cases).
