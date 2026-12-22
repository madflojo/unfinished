---
id: DEC-003
title: "Read GitHub APIs directly and keep GitHub CLI credentials optional"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
---

# DEC-003 — Read GitHub APIs directly and keep GitHub CLI credentials optional

## Decision

Unfinished reads GitHub APIs directly. Callers must be able to authenticate without the GitHub CLI (`gh`). They can also reuse credentials from `gh` for the selected host and account.

Unfinished must report the same findings for identical evidence across authentication methods. If access is incomplete, return verified observations and identify each unavailable signal. Missing evidence cannot establish success.

## Context

A maintainer might already use `gh` to sign in. A scheduled job might have its own credentials and no GitHub CLI installation. Either account might have access to only some pull request data.

## Options considered

| Approach | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| Delegate all reads to `gh` | Reuse its account setup | Requires a working installation for every check | Rejected |
| Use direct API reads with independent credentials only | One authentication path | Users with an existing login must configure access again | Rejected |
| Use direct API reads with optional `gh` credential reuse | Works independently and can reuse an existing login | Requires explicit host and account selection safeguards | Selected |

## Consequences

Unfinished sends requests, reads all pages, handles rate limits and interprets partial responses. A credential lookup failure must leave unrelated hosts and local inspection usable. Before implementation, the maintainer must specify which credentials Unfinished accepts, their order of precedence and how callers select an account. The maintainer still needs to select the API library and verify which GitHub Enterprise Server versions to support.

## Validation and revisit conditions

Test [FR-050](../prds/001-unfinished.md#fr-050) with `gh` absent and with `gh` installed but signed out. Compare both authentication methods with equivalent permissions. Verify [host isolation](../prds/001-unfinished.md#fr-043) and [access recovery](../prds/001-unfinished.md#fr-047). Revisit this boundary if a supported host requires a different authentication intermediary.
