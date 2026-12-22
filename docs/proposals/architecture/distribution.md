---
id: ARCH-PROP-010
title: "Building and distributing Unfinished"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-010 — Building and distributing Unfinished

## Outcome

The owner selected [GoReleaser OSS](../../decisions/012-distribution.md) for release builds and packaging. Local builds and tests do not require GoReleaser. The packaging trial remains outstanding.

## Requirements and constraints

[FR-049](../../prds/001-unfinished.md#fr-049) requires installation without compiling Unfinished. It prioritizes x86-64 and ARM64. This proposal targets both CPUs on each operating system.

| Operating system | Direct download per CPU | Additional paths per CPU |
| --- | --- | --- |
| macOS | Compressed tar archive | Homebrew cask |
| Linux | Compressed tar archive | Homebrew cask, Debian package and RPM |
| Windows | ZIP with `unfinished.exe` | Direct download only |

Each archive contains a ready-to-run executable. For example, `unfinished_1.2.3_linux_arm64.tar.gz` identifies the version, operating system and CPU. Document that `amd64` means x86-64. Include a SHA-256 checksum list, verification instructions and installation, version and upgrade instructions for each path. Document the tested Homebrew platforms and minimum versions.

## Current architecture

Unfinished has no distribution pipeline yet. At `7f8ca3a`, the project has no build workflow, downloadable binaries, Linux packages or Homebrew tap configuration. The diagrams below show the proposed release paths.

The [approved layout](../../decisions/010-project-layout.md) defines one executable. Upgrades must preserve the local registry. The [registry adapter](../../specs/implementation/registry.md) owns data migrations.

For either option, `make build` would run `go build -o unfinished .` on Unix and use `unfinished.exe` on Windows. Contributors need no release credentials or packaging tools for this target. The [source installation check](../../specs/implementation/project-layout.md#verification) exercises the module layout separately.

## Options at a glance

| Option | Who coordinates packaging? | Main benefit | Main cost |
| --- | --- | --- | --- |
| [A](#option-a) | GoReleaser OSS | One build matrix supplies archives, native packages, checksums and cask metadata. | Tool upgrades can change templates and defaults. |
| [B](#option-b) | Project script | Maintainers control each build, signing step and handoff. | Maintainers must keep target names, checksums and cask selection consistent. |

## Comparable Go commands

| Project | What to reuse |
| --- | --- |
| [Helm](https://github.com/helm/helm/blob/main/Makefile) and [Lazygit](https://github.com/jesseduffield/lazygit/blob/master/.github/workflows/release.yml) | Keep local Go builds separate from cross-platform release automation. |
| [K9s](https://github.com/derailed/k9s/blob/master/.goreleaser.yml) and [GitHub CLI](https://github.com/cli/cli/blob/trunk/.goreleaser.yml) | Inspect how both configure native packages alongside Go builds. |
| [Crush](https://github.com/charmbracelet/crush/blob/main/.github/workflows/release.yml) and [Moov ACH](https://github.com/moov-io/ach/blob/master/.github/workflows/release.yml) | Crush selects GoReleaser Pro. ACH selects the standard distribution. Verify each feature against the OSS edition. |
| [gh-dash](https://github.com/dlvhdr/gh-dash/blob/main/.goreleaser.yaml) and [Moov ISO 8583](https://github.com/moov-io/iso8583/blob/master/.goreleaser.yml) | Review build metadata and executable paths. Configuration alone does not establish that a release ran. |
| [Grafana k6](https://github.com/grafana/k6/blob/master/build-release.sh) | Compare the maintenance cost of a project-owned build script in option B. |

## Option A

Pin GoReleaser OSS and declare the six builds in one configuration. Generate archives, [nFPM packages](https://goreleaser.com/customization/package/nfpm/) and checksums from the same binaries. Generate a [Homebrew cask](https://goreleaser.com/customization/publish/homebrew_casks/) for a project-maintained tap, a repository of Homebrew installation definitions. Use `homebrew_casks` because [GoReleaser deprecated `brews`](https://goreleaser.com/resources/deprecations/#brews).

```mermaid
flowchart LR
    Source["Tagged source"] --> Tool["GoReleaser OSS"]
    Tool --> Assets["Archives, packages and checksums"]
    Tool --> Cask["Cask for the project tap"]
    Assets --> Check["Verify before publishing"]
    Cask --> Check
```

The [cask generator](https://github.com/goreleaser/goreleaser/blob/main/internal/pipe/cask/cask.go) handles Darwin and Linux archives for both proposed CPUs. Check that the pinned version generates one correct URL and digest per target with uploads disabled. Test installation on each host. Generator support alone cannot establish Homebrew compatibility.

The [lazygit configuration](https://github.com/jesseduffield/lazygit/blob/master/.goreleaser.yml) illustrates why archive names deserve tests. Its installers depend on those names. Compare filenames and cask references against expected values whenever the tool changes.

## Option B

Follow the structure of [Grafana k6’s release script](https://github.com/grafana/k6/blob/e6a12e2130fc81b03949ae7325323a928f09c0e2/build-release.sh) and [package definition](https://github.com/grafana/k6/blob/e6a12e2130fc81b03949ae7325323a928f09c0e2/packaging/nfpm.yaml). A script selects Go targets, runs `go build` and passes each executable to archive tools or standalone nFPM.

```mermaid
flowchart LR
    Source["Tagged source"] --> Script["Project script and target list"]
    Script --> Build["Go compiler"]
    Build --> Pack["Archive tools and nFPM"]
    Pack --> Manifest["Project checksum and cask generator"]
    Manifest --> Check["Verify before publishing"]
```

At the linked revision, k6 builds Windows only for x86-64 and produces Linux ARM64 archives without native packages. Add those missing targets for Unfinished. Generate checksums and the cask from the finished files. Reject missing or duplicate targets before writing tap metadata. This approach can accommodate separate native build hosts, but the project must also test their handoffs.

## Versioning and publication

Either option can consume a version, tag and exact commit from an authorized release process. If adopted, [Release Please](https://github.com/googleapis/release-please-action#attaching-artifacts) would own the version proposal, release notes, tag and GitHub release. Use its release creation output to start packaging in the same workflow. Verify that the tag resolves to the expected commit. Attach assets to that release once. Disable competing release creation and automatic tap uploads. A release entry alone does not establish that downloads are ready.

1. Build in a clean environment without publication credentials. Record the commit, tool versions, target, elapsed time and digest per artifact. Complete any required signing before calculating final checksums.
2. Test the exact staged files. Give only a trusted publishing job permission to upload verified assets. Keep tap write access separate. Checksums detect altered files but cannot authenticate a compromised publisher.
3. Read back each published asset and compare its digest before updating the tap. Before every tap update, including the first attempt, check that the candidate has not been superseded. Write only if the tap revision still matches the one checked. On conflict, read and compare again. Verify the resulting cask and installation. Report availability separately for downloads, packages and Homebrew.

## Verification and recovery

Verify each GoReleaser candidate against the following checks. Windows remains a release target even when [routine CI](../../specs/implementation/testing.md#verification) skips it.

| Check or failure | Expected result and recovery |
| --- | --- |
| Clean install | Test all six direct downloads, four Homebrew combinations and four native packages on compatible hosts. Verify the installed version and run help without credentials. Reject a modified download before extraction. |
| Upgrade | Seed a previous test build with registrations, pending work, history and acknowledgments. Upgrade through each path and compare all four categories offline. Stop on any loss. |
| Interrupted build or upload | Keep the previous verified release available. Compare remote names and digests with the retained manifest. Resume only missing uploads from verified files. Stop on conflicting bytes. |
| Tap update fails | Keep direct downloads available. Check the tap revision before retrying the metadata update. Skip a superseded version. |
| Defect after publication | Withdraw the affected recommendation and publish a corrected version. Restore an older binary only after confirming registry compatibility. Never overwrite a published version or discard user state. |

## Why GoReleaser

Both options can use nFPM. The deciding benefit is that the project avoids maintaining its own mapping from finished downloads to Homebrew URLs and checksums. Revisit B if required native signing or build hosts prevent the pinned OSS tool from assembling the tested files without rebuilding them.

## Open questions and review

| Question | Owner and next check | Needed by |
| --- | --- | --- |
| Can the selected SQLite driver build and run on all six targets? | The Go maintainer should test the real registry on each target and identify any native compiler requirements. | Before fixing the release matrix |
| Can the pinned OSS version produce every required file? | The release maintainer should stage a tagged build without uploads, inspect package metadata, test cask selection and record build times. No timing budget or successful package trial exists yet. | Before the first release |
| Which hosts, signing identities and tap are available? | The project owner should confirm platform trust requirements, minimum supported versions, test hosts and publication authority. Test normal OS security checks without bypasses. | Before advertising installation paths |
