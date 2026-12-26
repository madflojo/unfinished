# Unfinished

![Unfinished — For all the PRs your agent forgot about.](docs/assets/unfinished.jpg)

Your agent opens a pull request, moves on to the next task, and misses a failed build. Which session opened it? Has anyone picked up the failure? Is the build still failing?

**Unfinished** is a command-line tool for tracking GitHub pull requests (PRs).

PR tracking is still in development. The current CLI can show help (`unfinished --help`) and report its version (`unfinished version`). Use `unfinished version --json` for scripts. Run `unfinished help completion` for Bash, Zsh, Fish and PowerShell setup. These commands work without GitHub credentials or a local registry.

## Planned PR tracking

Each session registers its PRs in a local registry. A session can check its own PRs, or a coordinator can check all registered PRs on the same machine. Checks run on demand and show what changed, what needs attention, and which session registered each PR.

### What happens when a build fails?

In this planned workflow, PR #42 has one failed build and no other issues.

| Action | What everyone sharing the registry sees |
| --- | --- |
| An agent registers PR #42. | The first check finds the failure. It counts as one pending item, but it predates tracking, so there are no new changes. |
| Another agent accepts the failure for follow-up. | The pending count drops to zero. The build still shows **failed**. |
| You check offline after a rerun. | Unfinished shows the last verified result, **failed**, without contacting GitHub. |
| You refresh and GitHub confirms the rerun passed. | The build now shows **passed**. History keeps the original failure and the acknowledgment. |

## Project status

The examples assume `unfinished` is on your `PATH`. For contributors, [`make build`](Makefile) writes `./unfinished` in the repository root by default. From that directory, use `./unfinished --help` or `./unfinished version --json`. See [go.mod](go.mod) for the minimum Go version.

The [product requirements](docs/prds/001-unfinished.md) and three architecture levels are approved.

| Level | Design question | Decision |
| --- | --- | --- |
| Platform | Who can check a PR? | [Independent callers and optional coordination](docs/decisions/008-platform-boundary.md) |
| Service and deployment | Where do callers share state? | [Local embedded registry](docs/decisions/004-embedded-registry.md) |
| Implementation | How does a check preserve concurrent changes? | [Short registry transactions](docs/decisions/009-transaction-boundary.md) |
