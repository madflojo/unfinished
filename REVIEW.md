# Review a pull request

An [independent human reviewer](docs/decisions/015-review-authority.md)
reviews every PR, including documentation and dependency updates. The maintainer
decides whether to merge. Copilot and CodeRabbit can suggest changes. Neither
can approve on the human reviewer’s behalf.

## Check the latest revision

1. Record the commit SHA and base branch. For a stacked PR, compare it with
   the preceding branch. Find the task in the [delivery plan](docs/specs/implementation/delivery.md)
   and check the diff against its contract and acceptance criteria.
2. Use the [package map](AGENTS.md#where-to-make-a-change) to check ownership
   and imports. Check compatibility with existing callers and examples.
   Refer changes to accepted boundaries to the project owner.
3. Run the [local checks](AGENTS.md#check-the-change). For changed behavior,
   inspect success, failure and recovery tests, relevant fuzz properties and
   benchmarks. For example, a partial refresh must preserve pending work and
   concurrent acknowledgments. Check that offline reads avoid network calls
   and that the CLI and TUI report the same gaps when both are available.
4. Verify `markdown-lint`, `lint-linux`, `tests-linux` and `tests-macos` on
   the latest commit. A missing, skipped or cancelled job cannot count as a
   [pass](docs/decisions/014-maintainability.md). Record any checks you skipped
   and why. Distinguish an unavailable bot from a completed review with no findings.
5. Reproduce each reported defect. Link the rule, identify the file and line,
   and give the steps, expected result, observed result and impact. Ask the
   maintainer to resolve disputes. Recheck fixes and CI on the revised commit.

## Example finding

Suppose a change adds a CLI import to `pkg/tracking/repro.go` on line 3.
The [package contract](docs/specs/implementation/project-layout.md) permits
tracking to import only `pkg/source` within Unfinished. Pulling in the CLI
makes the tracking rules depend on the presentation layer.

To reproduce this example, start in the root of a disposable checkout of
`ef80c65`, before the tracking package exists. Use the Go toolchain from
[go.mod](go.mod). Run the first command alone and confirm it passes.

```sh
go test -count=1 -run '^TestProductionImports$' ./tests/imports
```

Introduce the forbidden import in that checkout only.

```sh
mkdir pkg/tracking
printf 'package tracking\n\nimport _ "github.com/madflojo/unfinished/pkg/cli"\n' > pkg/tracking/repro.go
go test -count=1 -run '^TestProductionImports$' ./tests/imports
```

The test now fails with `pkg/tracking must not depend on pkg/cli: pkg/tracking -> pkg/cli`.
Keep formatting in the CLI. Discard the disposable checkout after the exercise.
