---
id: DEC-012
title: "Build release packages with GoReleaser OSS"
type: engineering
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-21
---

# DEC-012 — Build release packages with GoReleaser OSS

## Context

[FR-049](../prds/001-unfinished.md#fr-049) requires direct downloads, Homebrew installation and native Debian and RPM packages. Every download must identify its version, operating system and CPU. Contributors also need a local executable for tests.

## Options considered

| Option | Benefit | Cost | Disposition |
| --- | --- | --- | --- |
| [GoReleaser OSS](../proposals/architecture/distribution.md#option-a) | One configuration connects builds, archives, Linux packages, checksums and Homebrew metadata. | Tool upgrades can change names and templates. | Selected |
| [Go and nFPM script](../proposals/architecture/distribution.md#option-b) | Maintainers control each build and signing step. | The project must keep filenames, checksums and Homebrew URLs in sync. | Deferred |

## Decision

Use GoReleaser OSS to build and package releases. Pin its version. Generate the checksums and Homebrew metadata from the final files so the project can maintain one mapping from each target to its download.

Keep `make build` independent of release tooling. It uses Go to produce a local executable. Version management, signing identities and publication permissions remain separate decisions.

## Consequences

| Effect | Follow-up | Owner |
| --- | --- | --- |
| The configuration targets x86-64 and ARM64 on Linux, macOS and Windows. | Stage all six builds without uploading. Verify the installed version, help and registry upgrades on each target. | Release maintainer |
| Linux packages and Homebrew entries refer to specific builds. | Test both package formats on each Linux CPU. Check each cask URL and digest against its archive. Document verified Homebrew platforms. | Release maintainer |
| Packaging can change when the tool changes. | Repeat the staging tests on upgrades. Stop publication on missing files, invalid checksums or data loss. | Release maintainer |

## Disposition

- **Outcome** — Accepted.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — The owner selected GoReleaser after reviewing the distribution proposal. The packaging trial remains outstanding.
- **Revisit when** — The OSS edition cannot produce a required package or preserve a verified binary through signing and packaging.
- **Supersedes** — None.

## Related artifacts

- [Distribution comparison and verification plan](../proposals/architecture/distribution.md#verification-and-recovery)
- [Executable tests](../specs/implementation/testing.md#run-the-executable)
