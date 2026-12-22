---
id: IMPL-014
title: "Set up and verify the GitHub repository"
status: draft
owner: "Unfinished project owner"
---

# IMPL-014 — Set up and verify the GitHub repository

## Scope and inputs

Use [the delivery map](delivery.md) to assign one change at a time. A contributor should be able to find the license, reproduce checks and request review. A maintainer should be able to prove which protections apply to the revision under review.

[DEC-014](../../decisions/014-maintainability.md) requires Markdown lint during setup and three successful Go jobs from the first Go change. [DEC-015](../../decisions/015-review-authority.md) requires independent human review. Neither a reference project nor a bot can relax those requirements. Repository creation, external configuration, publication and merges need separate authorization.

## Reference audit

The read-only GitHub audit compared the main branch of [Testlazy](https://github.com/madflojo/testlazy), [Tasks](https://github.com/madflojo/tasks) and [Testcerts](https://github.com/madflojo/testcerts). The table gives Git tree prefixes for file comparisons. Settings and checks are observations that can change independently of a tree.

| Observed | Testlazy · ba29193 | Tasks · 573321f | Testcerts · f8dc111 |
| --- | --- | --- | --- |
| Classic main protection | GitHub reported no classic protection | Zero required approvals, no required check contexts returned | Zero required approvals, no required check contexts returned |
| Effective ruleset rules on main | Prevent deletion and force pushes, require PR with zero approvals, Copilot | Copilot | Prevent deletion and force pushes, Copilot |
| Default Actions token | Read | Write | Write |
| GitHub license identifier | Apache-2.0 | MIT | MIT |
| CONTRIBUTING.md | Present | Present | Absent |
| Codecov status on sampled main commit | None returned | Patch and project | Patch and project |
| Root codecov.yml | Absent | Absent | Present |

All three were public with issues enabled, wikis disabled, automatic branch deletion enabled, automatic merge disabled and all three merge methods available. Each had a README, LICENSE, Makefile, ignore file, module, changelog, commit lint, Dependabot and Release Please files. Only Testlazy had a separate commit convention guide. Each allowed Actions to approve pull requests. The proposed baseline uses read-only jobs and independent human review. Keep [GoReleaser](../../decisions/012-distribution.md) for packaging. Decide version management separately.

A missing status does not establish that an app is absent. CodeRabbit installation, actual review delivery, and ruleset bypasses still need verification. The lookup for `madflojo/unfinished` returned 404. Verify the account and visibility before creating anything. The local checkout has no remote at the time of this audit.

## Implementation map

### Repository files

The owner chose **Apache License 2.0** for Unfinished. H02 adds the [official license text](https://www.apache.org/licenses/LICENSE-2.0.txt) to `LICENSE` and checks the text against the original. Review third-party notices and logo rights separately.

Use the [startup spec](startup.md) for the README, workflow and build tasks. In the inventory, give each path an owner and one disposition (present, planned, deferred with reason or inapplicable). Record the implementing task or unresolved question. Never copy credentials, identities or copyright notices from reference projects.

| Area | Files to check | Evidence |
| --- | --- | --- |
| Rights and community | LICENSE, third-party notices, CONTRIBUTING.md, SECURITY.md, CODE_OF_CONDUCT.md | Confirm license text, asset rights, reporting route and named contacts before public use. Verify contributor steps. |
| Review | AGENTS.md, REVIEW.md, CODEOWNERS, issue forms, PR template, Copilot instructions, CodeRabbit config | Check reviewer access, template links, escalation steps and whether owner rules would prevent independent approval. |
| Development | .gitignore, .gitattributes, .editorconfig, Makefile, go.mod, go.sum where needed, lint and commit conventions | Inspect a clean checkout, generated output and a sample diff. Never exclude tracked test fixtures. |
| Automation | Workflows, Dependabot, Codecov configuration, release configuration, changelog and packaging metadata | Match job names, permissions and paths to the actual commands. Identify who updates release notes. |

### GitHub configuration

Before each change, record the current value, desired value, rationale, scope and rollback. Record unavailable fields as unknown. Verify settings from GitHub after the change. Record identifiers and permission names only.

1. Confirm namespace, existing repository, visibility, default branch, description, topics, homepage, issue tracking, wiki, discussions, projects and archive settings. Check collaborators, teams, installed apps, deploy keys and webhook scope.
2. Review merge methods, branch deletion, auto-merge, branch updates and merge queue. Compare classic protection with effective branch and tag rulesets. Inspect targeting, enforcement mode, administrator and app bypasses, deletion, force pushes, review freshness, conversations, signing and required check sources.
3. Review Actions allowlists, fork approvals, token permissions, secrets by name, environments, deployment approvals and artifact retention. Check vulnerability reporting, security alerts, dependency updates, secret scanning and push protection where available. Never grant write access to run an untrusted PR.
4. Verify Codecov repository access and uploads against the exact commit. Check report paths, coverage flags, fork behavior and missing uploads. Keep coverage advisory unless a new decision changes required checks.
5. Verify CodeRabbit repository selection and Copilot review rules separately. Check default branch targeting, exclusions, duplicate requests and a real review on an authorized PR. Distinguish a delivered review with no findings from an unavailable reviewer.

## Behavior and invariants

Stage protections before allowing normal contributions. Follow the [first merge procedure](startup.md#rollout-and-recovery). Do not bootstrap by accepting empty checks. Require `markdown-lint` during setup. Starting with the first Go change, require `lint-linux`, `tests-linux` and `tests-macos` from their intended sources. Confirm an eligible independent reviewer is available. A numeric approval count alone cannot prove that a human reviewed the change.

## Failure cases

Stop an affected change if the repository identity, existing access or effective rules cannot be verified. Escalate an unavailable reviewer or runner to the owner. Report missing Codecov uploads or bot access separately from failing tests. Do not grant a bypass to clear a blocked PR.

## Verification

Record the repository, time, revision, effective rule IDs, job URLs, review evidence and remaining gaps. On authorized test revisions, verify that missing, cancelled, skipped and failed required jobs block merge. Confirm that passing jobs and bot reviews alone are insufficient. Check the docs and dependency PR paths. Inspect eligibility without merging. If GitHub cannot enforce a rule, document the manual control and its owner.

## Rollout and recovery

Apply one authorized setting group at a time. Compare effective rules and access with the recorded baseline. On an unintended change, pause merges and restore only the affected values with owner authorization. Recheck overlapping rules. Remove excess integration access and verify the remaining jobs. Keep publication disabled until release permissions are separately approved.

## Delivery issues

Once `madflojo/unfinished` is accessible, verify its owner, repository ID, issue permissions and the revision containing the [delivery map](delivery.md). Confirm each referenced document is readable there before creating issues. Never publish local paths or link to an unpublished commit.

1. Read open and closed issues first. Match the stable delivery ID in each title, such as `[R01]`. Inspect possible matches with renamed titles. Resolve ambiguous matches before creating duplicates.
2. Create one issue for each feature. Attach each story to its feature and each task to its story. Keep one canonical issue per ID. Use GitHub sub-issues where available. Otherwise link parents and children in both directions.
3. Include the intended outcome, linked implementation specs and ADRs at every level. On tasks include the responsible role, dependencies, scope and verification. Link prerequisite issues separately from parent relationships. Keep the owner’s review and merge requirements intact.
4. Read back every issue and relationship. Check each link, reconcile counts with the current map and record the canonical URLs. If creation times out, look up the ID again before retrying. Attach evidence for existing work and distinguish local commits from merged changes.
5. Repeat this check when the map changes. Preserve discussion and human edits. Report missing access or unresolved links. Do not create a second issue for a revised task.
