---
id: DEC-007
title: "Use Cobra for commands and Bubble Tea v2 for the terminal UI"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-20
---

# DEC-007 — Use Cobra for commands and Bubble Tea v2 for the terminal UI

## Decision

Cobra parses commands. Bubble Tea v2 drives the optional terminal user interface (TUI). Both are Level 3 implementation choices for the [local application](../../architecture/approved/embedded.calm.json).

| Choice | Responsibility | Deciding constraint |
| --- | --- | --- |
| Command parser | Use Cobra for command definitions, flags, help and completion. | Four shells must offer the same commands and flags without reading private data. |
| Interactive terminal | Use Bubble Tea v2 for the optional browser. | Users must retain their selection while they inspect details or wait for a refresh. |

Keep both libraries at the interface boundary. Unfinished owns the operations, output formats, error categories and exit statuses. Command names, the output schema, styling libraries and dependency versions remain open.

## Context

An agent can request structured status with closed standard input. A maintainer can browse the same results and accept one change. Both must select the same work and apply the same [acknowledgment rules](002-global-acknowledgment.md). An ordinary command must never open the browser, even for thousands of results.

## Options considered

### Command parser

| Option | How it handles the task | Cost |
| --- | --- | --- |
| [Cobra](https://github.com/spf13/cobra) | Define a command tree once and generate completion scripts for Bash, Zsh, Fish and PowerShell. | The adapter must suppress default error output and control suggestions. |
| [Go flag](https://pkg.go.dev/flag) | Use a flag set per operation. The standard library covers parsing without another module. | The team must build command routing, contextual suggestions and completion for all four shells. |

Cobra can generate completion scripts from command definitions alone, as [FR-040](../prds/001-unfinished.md#fr-040) requires. If Cobra cannot keep diagnostics out of structured output, revisit the standard library option.

### Interactive terminal

| Option | How it handles the task | Cost |
| --- | --- | --- |
| [Bubble Tea v2](https://pkg.go.dev/charm.land/bubbletea/v2) | Keep filters, selected ID and refresh state in a model. Process keyboard events and completed operations as messages. | The adapter must implement navigation and reject obsolete refresh results. |
| [tview](https://github.com/rivo/tview) | Use a table widget with built-in navigation. Restore selection by ID after updating the table. | The adapter must synchronize widget selection, callbacks and refresh results. |

Bubble Tea v2 lets one model track both the current selection and the refresh in progress. If the user switches from objective A to B, a late result for A must leave B visible. Reconsider tview if its table reduces custom code and passes the same navigation and cancellation tests.

## TUI launch

On explicit launch, animate the [Unfinished wordmark](../../README.md) once in the header. Keep the list and controls available from the first frame. The first keystroke ends the animation and performs its usual action. A late frame must never change the selection or restart the animation.

The visual reference is Crush’s [terminal wordmark](https://github.com/charmbracelet/crush/blob/main/internal/ui/logo/logo.go) and [staggered text animation](https://github.com/charmbracelet/crush/blob/main/internal/ui/anim/anim.go). The prototype reveals cream letters from left to right. The pink D appears last. Use a static title for reduced motion, plain terminals and narrow layouts. The final timing, colors and width threshold remain open.

## Prototype evidence

A disposable Go 1.27.5 test on macOS arm64 exercised the two parsers and two terminal libraries. The tests used synthetic input without GitHub or a registry.

| Test | Result | Design consequence |
| --- | --- | --- |
| Parse a valid session flag, then misspell it. Capture both output streams together. | Both parsers accepted the valid flag. For the typo, Go flag wrote 85 bytes and Cobra v1.10.2 wrote 135. Cobra returned an error and wrote zero bytes with `SilenceErrors` and `SilenceUsage` enabled. | Route parser errors through Unfinished. A silent parser still needs an error formatter. |
| Generate scripts from a sample Cobra command tree. | All four generators produced nonempty scripts. | Verify actual suggestions in each shell before release. |
| Send 17 down-arrow events to a 200-item list, starting at index zero. | A Bubble Tea v2.4.1 model and a tview v0.42.0 table both selected `pr-17`. | Basic navigation worked in both. The test did not exercise a live terminal, accessibility or asynchronous refresh. |

A separate Bubble Tea v2.4.1 experiment used two synthetic PRs. It advanced a title through 12 timer events at a requested interval of 45 ms. The test sent events directly, so it did not measure elapsed time. A down arrow during launch selected the second PR. A late timer event left that selection intact. A narrow resize switched to a static title. Reduced motion, plain mode and a narrow starting width scheduled no animation.

## Consequences and verification

The maintainer owns these checks before the interface becomes final.

1. Send invalid input with structured output requested and standard input closed. Verify one parseable result, the correct exit category and no mutation. Repeat for partial coverage under [FR-034](../prds/001-unfinished.md#fr-034) and [FR-035](../prds/001-unfinished.md#fr-035).
2. Test help and completion with an absent registry and a populated registry. Verify zero network requests, no registry lookups and no private suggestions.
3. Start a refresh for objective A. Switch to B before A returns. Verify that B stays selected and its view contains no results from A.
4. Preview acceptance of one change. Verify that the preview identifies the target and explains the effect on all callers sharing the registry. Reorder the list before confirmation. Verify that the action cannot accept another ID. Cancel and verify that nothing changed.
5. Compare CLI and terminal results under [NFR-007](../prds/001-unfinished.md#nfr-007). Test narrow screens, plain output, untrusted control characters, interruption and terminal restoration on each supported platform.

A user must explicitly start the [terminal browser](../prds/001-unfinished.md#fr-048). Browsing stays offline. Only an explicit refresh contacts GitHub. Registration and multi-field edits stay in the CLI. An idle browser must release write locks and leave other commands usable.

The [progress animation](../prds/001-unfinished.md#fr-036) runs only during a slow interactive fetch. It never restarts the launch sequence.

Before release, the maintainer must run the [launch checks](../prds/001-unfinished.md#fr-048) in real terminals. Verify readable contrast on light and dark backgrounds. Confirm that animation timers stop on exit.

## Disposition

- **Outcome** — Accepted for version one. Both libraries stay inside the local application.
- **Recorded by** — Project owner’s delegate.
- **Evidence** — On 2026-12-20 the project owner approved both choices proposed at revision `bb65bbb` and requested a Crush-inspired launch animation.
- **Revisit when** — Either library prevents accessible operation, reliable automation or distribution on a required platform.
- **Supersedes** — None.
