---
id: DEC-004
title: "Use an embedded transactional database for the local registry"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
approved-snapshot-sha256: "955d468587909eca2c5b83dc67a29023b7418f66644f7fc0fb09720b4006e0b2"
---

# DEC-004 — Use an embedded transactional database for the local registry

## Decision

Each Unfinished process must access the local registry through an embedded transactional database. All interfaces share the registry. A command releases write locks before contacting GitHub or waiting for the user.

Accepting one change should update only the relevant records. Removing an eligible objective must commit all related deletions together. Both operations need a consistent result after interruption.

This decision covers the storage architecture. The [engine comparison](../proposals/architecture/registry-engines.md) led to [conditional pairings](005-registry-engine.md). The owner later [chose Go](006-implementation-language.md). Engine validation and journal mode remain open.

## Context

A coordinator can check thousands of pull requests (PRs) while another caller acknowledges a change or clears local data. These operations must preserve one another’s updates. The registry must also work offline on one machine.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| [A. Embedded database](../proposals/architecture/local-registry.md#option-a) | A transaction can cover one change or an entire objective. | Engine and driver choices affect locking, recovery and packaging. | Accepted |
| [B. Replace the registry file](../proposals/architecture/local-registry.md#option-b) | One file contains the complete state. | Each acknowledgment rewrites unrelated history. | Set aside. Reconsider only if the embedded approach fails validation. |

## Consequences

The maintainer must verify the following constraints before adopting the selected engine.

| Concern | Required evidence |
| --- | --- |
| Performance and availability | Run [scoped and full checks](../prds/001-unfinished.md#nfr-001) alongside offline reads and acknowledgments. Measure contention while a terminal session remains open. |
| Recovery | Verify [atomic recovery](../prds/001-unfinished.md#nfr-003), including uncertain commits and stale responses after cleanup. |
| Observability | Distinguish a lock timeout from an uncertain commit. Verify durable state before retrying an uncertain write. |
| Maintainability | Check installation, upgrades and operation on the [supported targets](../prds/001-unfinished.md#fr-049). |
| Security | Apply [local access controls](../prds/001-unfinished.md#nfr-006) to auxiliary files as well as the database. Inspect recovery artifacts after cleanup. |

The existing decisions on [objective locks](001-objective-updates.md), [global acknowledgment](002-global-acknowledgment.md) and [direct GitHub access](003-github-access.md) remain in force.

## Affected architecture state

The [approved platform and deployment model](../../architecture/approved/embedded.calm.json) retains the Option A design approved at revision `38301e7`. The owner’s rename to Unfinished changed only the application name and its identifier. The digest covers the renamed model. No implementation or deployment has been observed. To establish runtime conformance, the maintainer must identify the build and environment and verify the boundaries with concurrent processes.

## Disposition

The Unfinished project owner accepted Option A on 2026-12-19 and requested an engine evaluation. This resolves the architecture choice in [ARCH-PROP-001](../proposals/architecture/local-registry.md). Revisit it if no embedded candidate meets the required recovery and platform checks or if callers need to share state across machines. Changing the boundary requires a new decision.
