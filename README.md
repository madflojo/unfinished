# Unfinished

![Unfinished — For all the PRs your agent forgot about.](docs/assets/unfinished.jpg)

Your agent opens a pull request, moves on to the next task, and misses a failed build. Which session opened it? Has anyone picked up the failure? Is the build still failing?

**Unfinished** is a planned command-line tool that helps people and coding agents answer those questions across GitHub pull requests (PRs). The CLI is not available yet.

Each session registers its PRs in a local registry. A session can check its own PRs, or a coordinator can check all registered PRs on the same machine. Checks run on demand and show what changed, what needs attention, and which session registered each PR.

## What happens when a build fails?

In this planned workflow, PR #42 has one failed build and no other issues.

| Action | What everyone sharing the registry sees |
| --- | --- |
| An agent registers PR #42. | The first check finds the failure. It counts as one pending item, but it predates tracking, so there are no new changes. |
| Another agent accepts the failure for follow-up. | The pending count drops to zero. The build still shows **failed**. |
| You check offline after a rerun. | Unfinished shows the last verified result, **failed**, without contacting GitHub. |
| You refresh and GitHub confirms the rerun passed. | The build now shows **passed**. History keeps the original failure and the acknowledgment. |

## Project status

The [product requirements](docs/prds/001-unfinished.md) and three architecture levels are approved.

| Level | Design question | Decision |
| --- | --- | --- |
| Platform | Who can check a PR? | [Independent callers and optional coordination](docs/decisions/008-platform-boundary.md) |
| Service and deployment | Where do callers share state? | [Local embedded registry](docs/decisions/004-embedded-registry.md) |
| Implementation | How does a check preserve concurrent changes? | [Short registry transactions](docs/decisions/009-transaction-boundary.md) |
