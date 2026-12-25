---
id: IMPL-012
title: "Deliver Unfinished in small changes"
status: draft
owner: "Unfinished project owner"
---

# IMPL-012 — Deliver Unfinished in small changes

## Scope and inputs

Start with [R01, the README walkthrough](startup.md#r01--explain-one-pr-from-registration-to-resolution). Then deliver both Go workflows with the Makefile and a documentation-only Go package. Follow the [staged checks](startup.md#rollout-and-recovery) from the first PR. This draft describes planned changes. It grants no authority to publish or merge.

## Implementation map

Each feature groups user stories. Each story gives the agent a goal. Each file change gets one proposed PR with a check the reviewer can repeat. Record administrative changes beside the related PR. Follow the spec and decision links in the same row. A shared spec covers tasks with the same contract. Add a separate spec when a change introduces behavior, failure modes or recovery steps that its parent cannot explain clearly.

Read **After** as a dependency on verified work. Stacking a PR for review adds no task dependency. During initial setup use separately reviewed local changes until CI is available. The sequence below covers the first usable workflows and later increments. Before assigning a task, resolve any open contract choices it depends on. The [application](app.md), [CLI](cli.md) and [terminal browser](tui.md) contracts remain drafts. Review those interfaces before assigning work that uses them.

### F01 — Understand the product

[Startup](startup.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-008](../../decisions/008-platform-boundary.md)

**S01** · As a maintainer, I can tell what accepting a failure changes before I install anything.

[Startup](startup.md#r01--explain-one-pr-from-registration-to-resolution) · [DEC-002](../../decisions/002-global-acknowledgment.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| R01 | None | Docs · Expand the README example and add Markdown lint. | A reader explains acceptance. Lint passes on the README and rejects a broken fixture. | [Startup](startup.md#r01--explain-one-pr-from-registration-to-resolution) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-014](../../decisions/014-maintainability.md) |

### F02 — Review changes safely

[Startup](startup.md) [Tests](testing.md) · [DEC-013](../../decisions/013-testing-strategy.md) [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md)

**S13** · As a maintainer, I can verify repository access, contributor guidance and merge controls before accepting changes.

[Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| H01 | R01 | Maintainer · Reconcile repository files and settings against the audit. | List every gap, owner and disposition. Distinguish unknown from absent. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H02 | H01 | Docs · Add the Apache License 2.0 text in LICENSE. | Check project and asset rights separately. Block public use if unresolved. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H03 | H01 | Docs · Define private reporting in SECURITY.md. | Confirm the channel reaches the maintainer without a public issue. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H04 | H01 | Admin · Confirm or create the authorized repository with restricted initial access. | Read back owner, visibility, default branch and merge defaults. Stop on ambiguous identity. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H05 | H04 | Admin · Restrict Actions permissions and review fork policy. | Verify untrusted jobs lack write access and secrets before hosted runs. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H06 | H05 | Admin · Stage main protection and rulesets before merge. | Verify exact job sources, human review and bypasses. Check actual enforcement once jobs exist. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H07 | B01, H12 | CI · Add Codecov reporting for the tested revision. | Upload separate unit and executable reports for one commit. Verify both flags and root coverage. Surface an upload failure without changing the three required Go job results. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H08 | B07, H06 | Admin · Enable Copilot for the authorized repository. | Record a delivered advisory review on the intended PR. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H09 | B08, H06 | Admin · Enable CodeRabbit independently. | Verify access and one review without duplicate requests. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H10 | B06, H02, H03 | Docs · Write CONTRIBUTING.md. | Reproduce the check and review steps from a clean checkout. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H11 | H06, C01 and C02 draft | Admin · Verify Go protections for the CI baseline. | Prove a missing check or bot-only approval is insufficient. Record all three real passes separately. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H12 | H05 | Admin · Verify Codecov repository access. | Read back selected repository and permissions. Do not expose tokens. | [Repository](repository.md) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| H13 | H04, published planning revision | Maintainer · Create and verify the [issue hierarchy](repository.md#delivery-issues) in `madflojo/unfinished`. | Match every feature, story and task ID once. Check parents, dependencies, spec and ADR links. Reconcile completed work. | [Repository](repository.md#delivery-issues) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |

H tasks that change GitHub or an external service need separate authorization. Record each settings change as evidence beside the related PR. H02 and H03 precede public release. H05 precedes hosted execution. R01 as a prerequisite means the local draft for H01. H06 verifies Markdown lint and independent review before R01 merges. H11 checks which protections applied when [the CI baseline](https://github.com/madflojo/unfinished/pull/113) merged. Record gaps in the historical evidence. Verify current protections separately.

**S02** · As a contributor, I can tell which check failed and reproduce it locally.

[Startup](startup.md#c01-and-c02--check-each-revision) · [DEC-014](../../decisions/014-maintainability.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| C01 | R01 | CI · Add the module, root `doc.go`, Makefile, lint configuration and Linux lint workflow alongside C02. | A failed lint target fails `lint-linux`. | [Startup](startup.md#c01-and-c02--check-each-revision) · [DEC-014](../../decisions/014-maintainability.md) |
| C02 | R01 | CI · Add the two test jobs in a separate workflow in the same PR as C01. | Validate both job names and fail-fast settings locally. An isolated failing target returns nonzero. | [Startup](startup.md) [Tests](testing.md) · [DEC-013](../../decisions/013-testing-strategy.md) [DEC-014](../../decisions/014-maintainability.md) |

**S03** · As a reviewer, I can trace an automated finding to a rule and identify who can approve the PR.

[Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| B03 | B06 | Docs · Verify the package guidance in B05 and B06. | Trace a direct and indirect violation and distinguish valid wiring in the executable. | [Delivery](delivery.md#review-tools) [Layout](project-layout.md) · [DEC-010](../../decisions/010-project-layout.md) [DEC-014](../../decisions/014-maintainability.md) |
| B04 | B01 | CI · Add daily Dependabot checks for Go modules and Actions. | Validate both entries. An update requires the same reviews as a code PR. | [Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| B05 | B01 | Docs · Write `AGENTS.md` with package ownership and local commands. | Run each command from a clean checkout. | [Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| B06 | B05 | Docs · Add `REVIEW.md` and link it from the agent guide. | An independent reader can reproduce a finding and identify who approves. | [Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| B07 | B06 | Tools · Add Copilot review instructions. | Compare a sample finding to the checklist. It cannot count as human approval. | [Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |
| B08 | B06 | Tools · Configure CodeRabbit guidance separately. | Apply the same sample and check that the recommendation stays advisory. | [Delivery](delivery.md#review-tools) · [DEC-014](../../decisions/014-maintainability.md) [DEC-015](../../decisions/015-review-authority.md) |

**S14** · [Tune the shared lint rules after C01](https://github.com/madflojo/unfinished/issues/114). Reproduce each defect and its correction locally and in CI. Keep package boundaries in manual review.

### F03 — Run the first command

[Startup](startup.md) [CLI](cli-contract.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-010](../../decisions/010-project-layout.md) [DEC-012](../../decisions/012-distribution.md)

**S04** · As a script author, I can identify the build and discover commands without contacting GitHub.

[CLI](cli-contract.md) · [DEC-007](../../decisions/007-cli-and-terminal.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| B01 | C01, C02 | Build · Ship `version` and extend the Makefile to build and test the executable. | Text and JSON agree outside the checkout. Bad arguments exit 2. | [Startup](startup.md#b01--build-and-identify-the-first-executable) [CLI](cli-contract.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-010](../../decisions/010-project-layout.md) [DEC-012](../../decisions/012-distribution.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| B02 | B01 | CLI · Add help and bare noninteractive invocation. | Redirect stdin. Help exits without a prompt or registry writes. | [CLI](cli-contract.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) |
| B09 | B02 | CLI · Generate static completion for each supported shell. | Load each script. Complete flags without reading the registry or calling GitHub. | [CLI](cli-contract.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) |
| R02 | B02 | Docs · Document local build, help and version. | Follow the commands from a clean checkout. Keep release installation out. | [README](startup.md#keep-the-readme-current) [Contract](project-layout.md) · [DEC-010](../../decisions/010-project-layout.md) |

### F04 — Track one pull request

[Source](source.md) [Registry](registry.md) [Tracking](tracking.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-009](../../decisions/009-transaction-boundary.md) [DEC-011](../../decisions/011-work-item-reader.md)

**S05** · As a session, I can register a PR once and retrieve its identity after restarting.

[Registry](registry.md#register-and-edit) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| P01 | B03 | Source · Define the reader and typed evidence in `pkg/source`. | An external module implements the interface without a GitHub dependency. | [Source](source.md) · [DEC-011](../../decisions/011-work-item-reader.md) |
| P02 | P01 | Tests · Add the reusable mock reader. | Run success, partial and error cases from a second package. | [Source](source.md) [Tests](testing.md) · [DEC-011](../../decisions/011-work-item-reader.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| P03 | B03 | Registry · Open and initialize a temporary SQLite registry. | Reopen valid data and reject incompatible data without overwriting it. With permissive defaults and a custom path, verify private access to the database and auxiliary files during writes and after a crash. | [Registry](registry.md) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-005](../../decisions/005-registry-engine.md) |
| P04 | P03 | Registry · Map platform and native IDs to local sessions. | Same pair reuses one ID. Different platforms stay distinct. | [Registry](registry.md#register-and-edit) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P05 | P04, P01 | Registry · Save a canonical PR registration. | Two concurrent registrations return one item. A conflicting association preserves the original. | [Registry](registry.md#register-and-edit) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P06 | P01 | GitHub · Parse supported PR URLs and select the configured authority. | Check cloud and Enterprise URLs. Reject an unknown host before authentication. | [GitHub](github.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| P07 | P06 | GitHub · Resolve credentials for that host. | Test direct access without gh and optional reuse. Redact secrets on failure. | [GitHub](github.md) · [DEC-003](../../decisions/003-github-access.md) |
| P08 | P07 | GitHub · Apply per-host TLS options. | Test a custom CA and an unrelated CA. Confirm overrides cannot cross hosts. | [GitHub](github.md) [CLI](cli-contract.md) [Tests](testing.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| P21 | B02, P05, P07 | CLI · Save and inspect local preferences offline. | Save a preference with `config set`. Restart and run `config show` from another directory. Verify flag, environment, file and default precedence, including explicit false. Show value sources, registry, host, credential availability and account or unknown. Warn before shortening retention. Keep scope and permissions unchanged. Check both streams for secrets and assert zero requests. | [CLI](cli-contract.md#help-settings-and-completion) [Setup](../../prds/001-unfinished.md#fr-024) · [DEC-003](../../decisions/003-github-access.md) [DEC-007](../../decisions/007-cli-and-terminal.md) |
| P22 | P21, P08 | CLI · Diagnose the selected account with `doctor --host HOST`. | Label the online check. Test missing and expired credentials, unknown identity, denial and an unreachable host. Distinguish causes only when verified. Show safe corrections. Verify unchanged registry data and no secrets in either output stream. | [CLI](cli-contract.md#help-settings-and-completion) [Setup](../../prds/001-unfinished.md#fr-024) · [DEC-003](../../decisions/003-github-access.md) [DEC-007](../../decisions/007-cli-and-terminal.md) |
| P09 | P08 | GitHub · Read PR identity and lifecycle from a fixture. | Distinguish closed from merged. Missing access proves neither. | [GitHub](github.md) [Evidence](evidence.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-011](../../decisions/011-work-item-reader.md) |

**S06** · As an agent, I can see an existing failure even if my first check only partly succeeds.

[Tracking](tracking.md) [Evidence](evidence.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| P10 | P09 | GitHub · Map check results for the current revision. | A failed check is a successful read. Denied checks leave a coverage gap. | [GitHub](github.md) [Evidence](evidence.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| P11 | P02 | Tracking · Compare the first verified check with its rerun. | A baseline failure is pending once. A pass clears it. Missing evidence preserves it. | [Tracking](tracking.md) [Evidence](evidence.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| P12 | P05, P11 | Registry · Save observations and changes atomically. | Kill the writer around commit. Reopen and compare exact IDs, evidence and pending counts. | [Registry](registry.md) [Tests](testing.md) · [DEC-005](../../decisions/005-registry-engine.md) [DEC-009](../../decisions/009-transaction-boundary.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| P13 | P12, P10 | App · Register and attempt the first read outside the transaction. | A failed read retains the ID with a missing baseline. Duplicate registration skips the read. | [Registry](registry.md) [CLI](cli-contract.md) · [DEC-008](../../decisions/008-platform-boundary.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P14 | P13, P22 | CLI · Wire registration into the executable. | Show the verified CI failure, unknown reviews and saved IDs in text and JSON. A partial first read creates no pending ID. Restart and register again without another fetch. Reuse the IDs. Disclose unsupported signals. | [CLI](cli-contract.md) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |

**S07** · As a coordinator, I can check one session and accept work without hiding failed checks.

[CLI](cli-contract.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-009](../../decisions/009-transaction-boundary.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| P15 | P12 | Registry · Select active items in one snapshot. | Swap two items between pages. Verify the original IDs even when counts agree. | [Registry](registry.md) · [DEC-009](../../decisions/009-transaction-boundary.md) |
| P16 | P14, P15 | App · Refresh only selected items. | Record requested URLs. Test denial and a stalled first read separately. Limit each attempt so a healthy PR can finish within the run budget. Show progress and incomplete coverage. Account for deferred work. | [Registry](registry.md) [GitHub](github.md) · [DEC-003](../../decisions/003-github-access.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P17 | P16 | CLI · Expose scoped status and offline inspection. | Incomplete coverage exits 3. Offline inspection makes zero requests. | [CLI](cli-contract.md) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| R03 | P17 | Docs · Add the first registration and offline status walkthrough. | Replay from a fresh registry. Identify partial results and verify zero offline requests. | [README](startup.md#keep-the-readme-current) [Contract](cli-contract.md) · [DEC-003](../../decisions/003-github-access.md) |
| P18 | P12 | Registry · Accept an explicit set atomically. | An expired ID prevents every write. A racing refresh preserves accepted IDs. | [Registry](registry.md) [Tests](testing.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P20 | P17, G23 | CLI · Read pending items and history after interrupted output. | Interrupt output after a committed change. Restart offline and recover the exact ID and reason without a saved report or a network call. | [CLI](cli-contract.md) [Registry](registry.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| P19 | P18, G23, P20 | CLI · Preview and apply acknowledgment by ID. | Preview writes nothing. Interrupt before and after commit. Check the same registry offline. Replay only the original IDs. A later edit stays pending and an acknowledged failure stays failed. | [CLI](cli-contract.md) [Tests](testing.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-007](../../decisions/007-cli-and-terminal.md) |
| R04 | P19, P20 | Docs · Replace the planned failure example with tested acknowledgment and history commands. | Check the same pending ID across preview, acceptance and restart. The failed build remains visible. | [README](startup.md#keep-the-readme-current) [Contract](cli-contract.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) |

### F05 — Explain what changed

[Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md)

**S08** · As a reviewer, I can distinguish pending work from an informational change even when totals stay the same.

[Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| G08 | P17 | Signals · [Conversation](../../prds/001-unfinished.md#fr-008) | An edit at the same timestamp becomes pending. Old baseline comments stay informational. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G09 | P17 | Signals · [Inline replies](../../prds/001-unfinished.md#fr-009) | A new reply keeps its parent thread ID. Duplicate pages yield one comment. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G10 | G09 | Signals · [Resolution](../../prds/001-unfinished.md#fr-010) | Reopen and resolve without replies. Only that thread clears. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G11 | P17 | Signals · [Review requests](../../prds/001-unfinished.md#fr-011) | Waiting for review alone creates no pending action. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G12 | G11 | Signals · [Approvals](../../prds/001-unfinished.md#fr-012) | A formal change request without comments is pending at registration. Approval is informational. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G13 | G12, G15 | Signals · [Automated reviews](../../prds/001-unfinished.md#fr-013) | A bot comment cannot become an approval. No missing bot is inferred. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G14 | P17 | Signals · [Labels](../../prds/001-unfinished.md#fr-014) | Report additions. Removal updates the list without a separate notice. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G15 | P17 | Signals · [Check attempts](../../prds/001-unfinished.md#fr-015) | Replace one failure with another. Equal counts preserve distinct identities. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G16 | G15 | Signals · [Workflow jobs](../../prds/001-unfinished.md#fr-016) | A job and its linked check count as one failure. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G17 | G16 | Signals · [Authorization](../../prds/001-unfinished.md#fr-017) | A verified authorization clears the wait even while CI runs. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G18 | P17 | Signals · [Branch freshness](../../prds/001-unfinished.md#fr-018) | Behind is informational unless a rule requires an update. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G19 | P17 | Signals · [Conflicts](../../prds/001-unfinished.md#fr-019) | Unknown mergeability preserves a conflict. Confirmed resolution clears it. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G20 | G12, G17, G18, G19 | Signals · [Merge readiness](../../prds/001-unfinished.md#fr-020) | Clear one of two blockers. Never report ready while the other remains. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G21 | P17 | Signals · [Queue membership](../../prds/001-unfinished.md#fr-021) | Unexpected removal is pending. Re-entry clears it without claiming a merge. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G22 | P17 | Signals · [Terminal state](../../prds/001-unfinished.md#fr-022) | Stop polling on unmerged closure. Keep the pending change after restart. | [Evidence](evidence.md) [Tracking](tracking.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-011](../../decisions/011-work-item-reader.md) |
| G23 | G08, G10, G13, G14, G20, G21, G22 | Tests · Exercise all 15 signals through the binary and an isolated HTTPS server. | Assert a visible result for every signal from G08 through G22. Complete the partial registration from P14 on the next status check. One failed build yields exit 0 and one baseline pending ID. Hide reviews on refresh. Expect exit 3 and the same ID. | [Tests](testing.md#serve-controlled-github-responses) [Tracking](tracking.md) · [DEC-011](../../decisions/011-work-item-reader.md) [DEC-013](../../decisions/013-testing-strategy.md) |

### F06 — Coordinate work across sessions

[Registry](registry.md) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md)

**S09** · As a maintainer, I can group related PRs without losing concurrent edits.

[Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| O00 | B02 | Contracts · Specify objective creation in the CLI contract before coding. | Obtain owner agreement on syntax, default All mode, duplicate handling and JSON errors. | [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-007](../../decisions/007-cli-and-terminal.md) |
| O01 | P17, O00 | App · Create and inspect a shared objective. | An empty objective cannot claim a successful merge. | [Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O02 | O01 | App · Link a PR with a preview and apply token. | A conflicting link cannot assign a second objective. | [Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O04 | O02, G23 | App · Replace the completion condition. | Switch from All to Specific with no required members. A stale member list rejects the edit. Return only committed facts. | [Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O03 | O04 | App · Change one member role. | Reject role edits in All. In Specific, parallel edits to distinct members both survive. | [Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O05 | O03 | App · Inspect progress across sessions. | A required unmerged closure leaves the objective incomplete. | [Registry](registry.md#edit-methods) [CLI](cli-contract.md) · [DEC-001](../../decisions/001-objective-updates.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| R05 | O05 | Docs · Explain a shared objective with two PRs. | Replay a required unmerged closure. Verify the objective remains incomplete. | [README](startup.md#keep-the-readme-current) [Contract](tracking.md) · [DEC-001](../../decisions/001-objective-updates.md) |
| O09 | O03 | App · Unlink one member. | Require `--remove-required` at preview and apply for a required member. Preserve registration. | [CLI](cli-contract.md) [Registry](registry.md) · [DEC-001](../../decisions/001-objective-updates.md) |
| O10 | P19 | App · Move a PR to another session. | Reject stale previews. Keep origin and pending IDs intact. | [CLI](cli-contract.md) [Registry](registry.md) · [DEC-009](../../decisions/009-transaction-boundary.md) |
| O11 | P20 | App · Retire a registration. | Check that refresh skips the item and history remains. | [CLI](cli-contract.md) [Registry](registry.md) · [DEC-009](../../decisions/009-transaction-boundary.md) |
| O12 | O11, P20 | App · Resume monitoring. | Restore retired work. Reject merged PRs. Only a verified reopening on apply can reactivate a closed PR. | [CLI](cli-contract.md) [Registry](registry.md) · [DEC-009](../../decisions/009-transaction-boundary.md) |

**S10** · As a maintainer, I can remove local evidence without a late check restoring it.

[Registry](registry.md#clear-and-purge) [CLI](cli-contract.md) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| O06 | O02, P20 | Registry · Apply scoped cleanup after preview. | Keep placeholders. Reject a changed selection and discard a delayed read. | [Registry](registry.md#clear-and-purge) [CLI](cli-contract.md) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O07 | O06 | App · Reconnect on the next verified read. | Recover only a matching PR. Never restore previously cleared history. | [Registry](registry.md#clear-and-purge) [CLI](cli-contract.md) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md) |
| O08 | O05, O06 | Registry · Purge an eligible objective as a unit. | Check expiry on both sides of the boundary and delay it for an open optional PR. Crash after reservation. Restart, inspect and release the hold without deletion. In a separate run, suspend the old writer and reject its late commit after release. Recheck eligibility before a fresh purge. | [Registry](registry.md#clear-and-purge) [CLI](cli-contract.md) · [DEC-004](../../decisions/004-embedded-registry.md) [DEC-009](../../decisions/009-transaction-boundary.md) |

### F07 — Browse large registries

[CLI](cli-contract.md) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md)

**S11** · As a terminal user, I can inspect and accept the same changes I see in JSON.

[CLI](cli-contract.md#terminal-behavior) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| U01 | P17 | TUI · Open saved results on bare interactive launch. | Drive a pseudo-terminal. Quit restores terminal state. Pipes still get help. | [CLI](cli-contract.md#terminal-behavior) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| U02 | U01 | TUI · Filter and inspect an item. | Resize the terminal. Keep selection by ID and escape control characters. | [CLI](cli-contract.md#terminal-behavior) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| U03 | U01 | TUI · Refresh and cancel. | A slow fixture remains interruptible. No progress frames enter JSON. | [CLI](cli-contract.md#terminal-behavior) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| U04 | U02, P19 | TUI · Accept selected IDs. | Restart the CLI. Only selected IDs are accepted and current failures remain visible. | [CLI](cli-contract.md#terminal-behavior) [Tests](testing.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| U05 | U04, P20, G23 | Tests · Replay the [restart scenario](testing.md#accept-a-failure-across-restarts) across JSON, text and TUI. | Only registration contacts the fixture. A repeated acknowledgment leaves exactly one acceptance in history. | [Tests](testing.md) [CLI](cli-contract.md) · [DEC-002](../../decisions/002-global-acknowledgment.md) [DEC-013](../../decisions/013-testing-strategy.md) |
| R06 | U05 | Docs · Document interactive launch, navigation and safe exit. | Check keys against a terminal run and confirm piped invocation stays noninteractive. | [README](startup.md#keep-the-readme-current) [Contract](tui.md) · [DEC-007](../../decisions/007-cli-and-terminal.md) |

### F08 — Verify installable builds

[Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md)

**S12** · As an installer, I can verify that a package contains the intended build.

[Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md)

| Task | After | Owner and change | Proof | Spec and ADRs |
| --- | --- | --- | --- | --- |
| D01 | B02 | Release · Stage six archives with pinned GoReleaser OSS. | Check architecture, file names and checksums without uploading. | [Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |
| D02 | D01 | Release · Stage Debian packages. | Install on both Linux architectures. Check version and help. | [Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |
| D03 | D01 | Release · Stage RPM packages. | Repeat the install checks in clean RPM environments. | [Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |
| D04 | D01 | Release · Generate Homebrew metadata. | Match each URL and digest to its final archive. Reject a mismatched digest. | [Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |
| D05 | D02, D03, D04 | CI · Add a separate packaging rehearsal workflow. | Reject missing artifacts and prevent publishing. Check six archives and the package formats. Before release, record installation and recovery results on Linux, macOS and Windows separately from build results. Test upgrades when a compatible predecessor exists. | [Delivery](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |
| R07 | D05, verified published release | Docs · Document verified installation paths. Add upgrades once a compatible prior build exists. | Install from published assets. Check version and help. For upgrades, verify saved work survives. | [README](startup.md#keep-the-readme-current) [Contract](delivery.md#staged-packages) · [DEC-012](../../decisions/012-distribution.md) |

## Behavior and invariants

Assign one agent per task. Give it the base revision, linked spec, ADRs, acceptance case and exact file list. Work in parallel only after prerequisites pass and paths are disjoint. Serialize changes to shared files such as `go.mod`, the Makefile and command wiring. Keep regression tests with each behavior. Split the work again if one part can ship independently and needs different evidence.

For G08–G22, extend the GitHub adapter, tracker and fixture for just the named signal. Use the [coverage rules](source.md#coverage-and-validation). Partial coverage must stay visible. Use complete synthetic observations for package tests. Before P19, repeat G23 with a fresh registry to obtain a pending ID through the public CLI. Never write test data directly into the black-box registry. For O01–O05 and O09–O12, include the smallest CLI path that exercises the operation.

### Review tools

Follow the [maintainability design](../../proposals/architecture/maintainability.md#automated-checks). B05 documents the three boundaries and B06 explains how to review them. Complete B03 only after both guides merge and the examples pass review. Keep B04 in `.github/dependabot.yml`, B07 in `.github/copilot-instructions.md` and B08 in `.coderabbit.yaml`. Validate local configuration separately from service activation. Neither bot can authorize a merge.

### Staged packages

Use the [distribution proposal](../../proposals/architecture/distribution.md#option-a). D01–D04 change the release configuration in sequence when they share a file. Target Linux, macOS and Windows on x86-64 and ARM64. Compare installed version and help with the build manifest. Test registry upgrades on each target once a previous compatible build exists. Keep signing, publication and credentials out of rehearsal.

## Failure cases

If a prerequisite changes or a spec leaves a required behavior open, pause only affected tasks. Record the missing decision and continue independent work. If a test cannot run, report the gap. Never replace it with a passing stub.

## Verification

Use [package and executable tests](testing.md) where applicable. Exercise both success and failure. Keep fuzz tests and benchmarks in separate files per [DEC-013](../../decisions/013-testing-strategy.md). Record the revision, commands, actual results and remaining gaps. Have another agent challenge the failure case. Recheck fixes.

## Rollout and recovery

After [initial setup](startup.md#rollout-and-recovery), propose one PR per file-changing task. Require [all three checks](../../decisions/014-maintainability.md) and [independent human review](../../decisions/015-review-authority.md). Keep automatic merge off. If a change fails after integration, pause dependent work and restore the last verified behavior. For registry changes, verify data compatibility before reverting binaries. Preserve pending work and history.
