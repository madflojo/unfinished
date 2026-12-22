---
id: ARCH-PROP-008
title: "How we test Unfinished"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-008 — How we test Unfinished

## Outcome

A build fails. You acknowledge it in the terminal browser, quit, and ask the CLI for status. **The build must still show as failed. The pending count must be zero.** Only a successful rerun can show that the build passed.

The owner approved [two layers of tests](../../decisions/013-testing-strategy.md) to check that promise. Test the Go code that decides what to save. Then run the built program and check what a person or script sees. One command, `make tests`, runs both layers.

**Use Go table tests in both layers.** Keep package tests beside the code. Group black-box tests by user workflow under `tests/acceptance/`. Each row names a case, supplies inputs and states what the caller should observe. Most cases need no files.

## Requirements and constraints

| What can go wrong? | How we catch it |
| --- | --- |
| Acknowledging a failure makes the build look green. | Check the [tracking rules](../../specs/implementation/tracking.md) with a failed build, an acknowledgment and a later passing build. |
| The terminal browser and a script disagree. | Use both on the same saved PR. Compare [IDs, counts and effects](../../prds/001-unfinished.md#nfr-007) after restarting. |
| A test depends on a real account or a live PR. | Supply [repeatable GitHub responses](../../prds/001-unfinished.md#nfr-005). Use temporary files and fake credentials. |
| A crash loses an acknowledgment. | Stop a writer before and after it commits. Reopen [SQLite](../../specs/implementation/registry.md#verification) in a fresh process and check exactly which changes survived. |

## Current architecture

Unfinished is still in design. The [application](../../../architecture/approved/transaction.calm.json) shares tracking rules and a local registry across both interfaces. The tests leave the [caller](../../../architecture/approved/independent.calm.json) and [local deployment](../../../architecture/approved/embedded.calm.json) unchanged.

```mermaid
flowchart TB
    Run["make tests"] --> P["1 · Test the Go packages"]
    Run --> E["2 · Run the executable"]
    P --> Rules["Supply a failed check and acknowledge it"]
    E --> Action["Acknowledge in the terminal browser and quit"]
    Rules --> Saved["Inspect the saved result"]
    Action --> Read["Start a new process and read text and JSON"]
    Saved --> Expected["Build failed · zero pending"]
    Read --> Expected
```

### 1. Test the Go packages

A tracking test can supply a failed check directly. An application test can use the reusable mock reader to return that failure. The GitHub reader needs a different test. Give it a sample GitHub response and verify that it reports the failed check once, even when a workflow job describes the same failure.

### 2. Run the executable

Start with an empty registry and a local server that acts like GitHub. Register the PR, preview the acknowledgment in text, then confirm it in the terminal browser. Quit and run `status --offline --json` in a new process. Check the failed build, the pending count and the exit code. Verify that the offline command made no requests.

This catches mistakes a package test can miss. For example, the browser could display the right count but exit without saving the acknowledgment. The next command would still report one pending change.

## Options at a glance

A test can run the program exactly as a user would and still use a Go table. The choice is where to keep the example data.

| Option | When it helps | Cost |
| --- | --- | --- |
| [A. Inline table rows](#option-a) | A few arguments and expected values describe each case. | Long responses make a table hard to scan. |
| [B. Table rows with files](#option-b) | Several tests need the same large response or sequence of pages. | Readers have to open another file. |

## Option A

For example, run the same acknowledgment command against a fresh copy of the same starting state in each case. One build failed and one finding is pending.

| Case | Input | Expected result |
| --- | --- | --- |
| Preview | The pending ID with `--preview` | Exit 0. One finding remains pending. |
| Accept | The pending ID | Exit 0. No findings remain pending. The build still shows as failed. |
| Invalid batch | The pending ID and an unknown ID | Exit 2. The valid finding stays pending. |

Each row launches the executable and checks the result through a second command. Package tests can check the same rule directly in Go.

## Option B

A test that simulates several pages of GitHub reviews can reference files in `testdata/`. Use one file for a single response. Group related files in a folder only when they are easier to review together. Keep expected outcomes in the table. JSON, text and terminal tests can share the same inputs while checking different output.

## Verification under either option

Run both layers on Linux and macOS in [routine CI](maintainability.md#proposed-github-actions-workflows). Windows runs are optional there. [Release checks](distribution.md#verification-and-recovery) still cover Windows.

- **Missing reviews.** An empty, complete response means zero reviews. A denied or incomplete response means the count is unknown. Preserve pending work until a complete read verifies what changed.
- **Concurrent changes.** Pause a refresh. Acknowledge or clear the PR in another process. Resume the refresh. It must preserve the acknowledgment and leave cleared data absent.
- **Usability.** Ask people and agents to find and acknowledge a failure. Record missed items, mistakes and requests for help. A passing script cannot tell us whether a new user can find the command.

The [implementation draft](../../specs/implementation/testing.md) describes mock readers, terminal input, HTTPS certificates and crash tests. Its [worked example](../../specs/implementation/testing.md#accept-a-failure-across-restarts) lists each command and expected result.

## When to use each option

Start with A and use B when the data outgrows a row. Write a separate Go test for a sequence that needs its own setup, such as interrupting a writer during a commit. Keep successful and unsuccessful cases visible in both layers. Add [fuzz tests and benchmarks](../../specs/implementation/testing.md#coverage-by-layer) for each major package and the executable. Keep ordinary tests, fuzz targets and benchmarks in [separate files](../../specs/implementation/testing.md#test-file-names).

## Remaining verification

The maintainer verifies [GitHub permissions and runner support](../../specs/implementation/testing.md#open-questions) separately. No production test suite has run yet.
