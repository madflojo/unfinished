---
id: IMPL-008
title: "Testing Go contracts and the Unfinished executable"
status: draft
owner: "Unfinished project owner"
---

# IMPL-008 — Testing Go contracts and the Unfinished executable

## Scope and inputs

Run `make tests` to check the Go packages and the built program. The command must fail if either layer fails or cannot run. The [approved testing strategy](../../decisions/013-testing-strategy.md) explains why we need both. Start with the [failed build example](#accept-a-failure-across-restarts) to see what a user should observe.

The [Go layout](../../decisions/010-project-layout.md), [reader](../../decisions/011-work-item-reader.md) and [transaction boundary](../../decisions/009-transaction-boundary.md) stay intact. The harness adds no service or test switch to the [runtime model](../../../architecture/approved/transaction.calm.json). Examples describe planned tests.

## Implementation map

```mermaid
flowchart TB
    subgraph Internal["Go package tests"]
        Cases["Reader contract cases"] --> Mock["pkg/source/mock"]
        Cases --> Adapter["pkg/source/github"]
        Adapter --> Transport["Scripted HTTP transport"]
        App["Operation tests"] --> Mock
        Workers["Helper processes"] --> Store["Registry adapter and temporary SQLite"]
    end
    subgraph External["Executable tests"]
        Driver["Go test driver"] -->|argv and pipes| Binary["Built unfinished"]
        Driver -->|keys and resize| PTY["Pseudo-terminal"]
        PTY --> Binary
        Binary -->|terminal output| Screen["Screen emulator"]
        Binary -->|HTTPS| Server["Isolated GitHub fixture server"]
        Binary --> DB["Private SQLite registry"]
    end
```

Only the executable opens the external test registry. Inside package tests, helpers can inspect transaction boundaries directly.

| Proposed location | Responsibility |
| --- | --- |
| `pkg/source/mock/reader.go` | Supply one reusable Go reader for application tests and external Go callers. Keep it out of the executable. |
| `pkg/source/readertest/contract.go` | Run shared assertions from `pkg/source/mock` and `pkg/source/github` tests. Import only the source contract and standard library. |
| `pkg/source/github/testdata/` | Store synthetic request and response sequences by host, version and case. |
| `pkg/{tracking,app,registry,cli,tui}/*_test.go` | Test rules, operations, transactions and each presentation independently. Keep shared expectations beside their owning contract. |
| `tests/acceptance/*_test.go` | Drive the binary without importing Unfinished packages. Read public results and count fixture requests. |

### Test file names

Group tests by subject. Keep ordinary tests, fuzz targets and benchmarks in separate files within the same Go package. Each file can contain several related functions of its kind.

| Function | Package example in `pkg/tracking/` | Black-box example in `tests/acceptance/` |
| --- | --- | --- |
| `Test…` | `changes_test.go` | `status_test.go` |
| `Fuzz…` | `changes_fuzz_test.go` | `status_fuzz_test.go` |
| `Benchmark…` | `changes_bench_test.go` | `status_bench_test.go` |

Keep successful and unsuccessful cases together in the ordinary test table. Create each file when it has a test, fuzz target or benchmark to run.

## Package, class, and method interfaces

### Supply one reader function

The [reader interface](source.md#package-class-and-method-interfaces) has one method. A caller supplies its behavior directly.

```go
package mock

import (
    "context"
    "errors"

    "github.com/madflojo/unfinished/pkg/source"
)

type Reader struct {
    ReadFunc func(context.Context, source.Ref) (source.Result, error)
}

var ErrMissingReadFunc = errors.New("mock reader has no ReadFunc")

var _ source.Reader = Reader{}

func (r Reader) Read(ctx context.Context, ref source.Ref) (source.Result, error) {
    if err := ctx.Err(); err != nil {
        return source.Result{}, err
    }
    if r.ReadFunc == nil {
        return source.Result{}, ErrMissingReadFunc
    }
    return r.ReadFunc(ctx, ref)
}
```

The supplied function checks the reference, handles cancellation during the read and returns a fresh result each time. Synchronize any shared counters. A test may deliberately return a mismatched identity to exercise caller defenses. Keep such cases outside reader conformance tests.

### Run one suite against both readers

Proposed test helper and example calls from separate test packages

```go
func Run(t *testing.T, newReader func(t *testing.T, scenario string) source.Reader)

// In mock_test, construct a fresh scripted reader for each subtest.
readertest.Run(t, func(t *testing.T, scenario string) source.Reader {
    return mock.Reader{ReadFunc: scriptedRead(t, scenario)}
})

// In github_test, replay HTTP pages through the real adapter.
readertest.Run(t, func(t *testing.T, scenario string) source.Reader {
    host, transport := replay(t, scenario)
    r, err := github.New(github.Config{Host: host, Transport: transport})
    if err != nil {
        t.Fatal(err)
    }
    return r
})
```

For each scenario, `Run` supplies the reference and checks independently authored [expected facts and gaps](evidence.md#verification). Use the same host and reference in both constructors. Check complete, denied, truncated, invalid-reference and cancelled reads. A denied review page preserves verified checks and leaves reviews unknown. A cancelled call returns a zero result and the context error.

The adapter transport checks origin, method, path, query and request body against the script. Reject unexpected requests and fail on unused required pages. Repeat with reordered pages, duplicate records, a changed head, hostile redirects and a wrong port. Keep provider payloads out of the mock.

## Service interfaces

### Table-driven executable tests

Group related cases in a Go test under `tests/acceptance/`. Black-box tests use only the built program and its public inputs and outputs. A Go table controls how often the test runs. It does not change what the test can inspect.

For example, this table belongs in a test that starts each case with one pending failure. The helper names illustrate the steps the test driver performs.

```go
cases := []struct {
    name        string
    preview     bool
    addUnknown  bool
    wantExit    int
    wantPending int
}{
    {name: "preview", preview: true, wantExit: 0, wantPending: 1},
    {name: "accept", wantExit: 0, wantPending: 0},
    {name: "unknown ID rejects batch", addUnknown: true, wantExit: 2, wantPending: 1},
}
for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
        cli, id := registerFailedBuild(t, t.TempDir())
        args := []string{"ack", id}
        if tc.preview {
            args = append(args, "--preview")
        }
        if tc.addUnknown {
            args = append(args, unusedChangeID(t, id))
        }
        args = append(args, "--json")
        cli.checkExitAndJSON(t, tc.wantExit, args...)
        cli.checkOfflineStatus(t, tc.wantPending, 1) // One check still fails.
    })
}
```

Use a valid, absent change ID for the rejected batch. Check that the original ID remains pending after preview or rejection. Each subtest gets a disposable registry. Only steps within the same case share state. The temporary directory holds runtime data. No case needs a matching directory in Git.

Keep small inputs inline. Reference larger inputs by name under `tests/acceptance/testdata/`. For a multi-page response, one row can name the files in order. Share inputs across text, JSON and terminal tests. Give each interface its own assertions. Use a standalone test when a table would hide the sequence of commands.

### Run the executable

Build the ordinary root command once per test run into a temporary directory. Pass its absolute path to `os/exec`. Start each scenario outside the checkout with a private working directory, home, configuration and data directories. Set `UNFINISHED_REGISTRY` to a fresh path. Allowlist environment variables, including platform equivalents of `HOME`. Exclude ambient credentials, proxy settings and access to user credential stores.

```go
func run(ctx context.Context, bin, dir string, env []string, args ...string) (
    stdout, stderr []byte, code int, err error,
) {
    if len(env) == 0 {
        return nil, nil, -1, errors.New("isolated environment required")
    }
    cmd := exec.CommandContext(ctx, bin, args...)
    cmd.Dir, cmd.Env = dir, env
    var out, diag bytes.Buffer
    cmd.Stdout, cmd.Stderr = &out, &diag
    err = cmd.Run()
    var exit *exec.ExitError
    if ctx.Err() != nil {
        return nil, nil, -1, ctx.Err()
    }
    if err != nil && (!errors.As(err, &exit) || !exit.Exited()) {
        return nil, nil, -1, err
    }
    return out.Bytes(), diag.Bytes(), cmd.ProcessState.ExitCode(), nil
}
```

Use bounded contexts and a nonempty isolated environment. Treat launch errors, timeouts and unexpected signals as harness failures. Compare ordinary exits with the [outcome table](cli-contract.md#failure-cases), including nonzero exits. Pass arguments separately without a shell.

### Serve controlled GitHub responses

Use a disposable network environment with outbound traffic denied. Resolve the GitHub.com API origin and a configured GitHub Enterprise Server (GHES) host to local HTTPS fixtures inside that environment. Trust a temporary test authority only for the configured fixture host. Validate hostnames normally. Never change workstation DNS or trust settings. Block the test if isolation or certificate validation cannot be established.

Use `github.com/madflojo/testcerts` in the test driver. For a loopback GHES fixture, configure the server as follows.

```go
ca := testcerts.NewCA()
kp, err := ca.NewKeyPair()
if err != nil {
    t.Fatal(err)
}
server := httptest.NewUnstartedServer(handler)
t.Cleanup(server.Close)
server.TLS, err = kp.ConfigureTLSConfig(&tls.Config{})
if err != nil {
    t.Fatal(err)
}
server.StartTLS()
if err := os.WriteFile(caPath, ca.PublicKey(), 0600); err != nil {
    t.Fatal(err)
}
```

The default certificate covers localhost and loopback addresses. For isolated DNS names, supply the exact fixture hostname to `NewKeyPair`. Keep both private keys in the driver. Supply only the public CA certificate in PEM format through normal host-specific trust configuration. Verify rejection with an unrelated CA or mismatched hostname. Keep verification enabled for all normal scenarios.

Use [`--host-ca`](cli-contract.md#https-trust) with the loopback host, port and temporary CA file on each online command. Use the equivalent verified host configuration for interactive refreshes. Run a separate negative-control case with an unrelated CA. Check that only an explicit `--insecure HOST:PORT` bypass permits that connection. Use synthetic credentials and disposable data. Verify the text warning and JSON field, refusal of conflicting options, rejection on a second port and restored verification in a fresh process. Exclude the bypass case from evidence of verified HTTPS.

Record sanitized request counts and reject other destinations. Replay [adapter cases](github.md#verification) through the production client. Label fixtures with host type, GHES version or GitHub.com observation date, permissions and PR state. Mark synthetic assumptions explicitly. Before claiming support, the maintainer must separately verify each [host mapping](github.md#service-interfaces) with controlled, authorized observations. Local replay cannot establish live compatibility.

## Behavior and invariants

| Interface | Drive | Assert |
| --- | --- | --- |
| JSON | Run with `--json`, including invalid input and denied reads. Supply no interactive input. | Exactly one compact UTF-8 object followed by a newline, empty stderr, the expected command fields and exit code. Verify format compatibility through the [CLI contract](cli-contract.md#read-a-command-result). Check partial coverage and unconfirmed saves separately. Reject prompts, escapes that activate the terminal and trailing output. |
| Text | Pipe each stream separately. Repeat on a terminal with a delayed response. | Linear results on stdout, diagnostics on stderr. No redraw in pipes. On terminals, progress appears before releasing the response and clears on exit. |
| Terminal browser | Attach all three streams to a controlling pseudo-terminal (PTY) and launch bare `unfinished`. Redirect one stream at a time in separate runs. | Only the fully interactive invocation opens the browser. Redirected invocations print help without reading the registry or GitHub. |

Feed PTY output into a terminal emulator that tracks cells, cursor and alternate screen. Wait for a visible condition with a deadline before sending the next key. Use the keys documented in help. Press Down during launch and verify exactly one move. Filter, open history, return, resize and refresh into a different order. Check the selected ID, filters and position. Compare reduced motion with normal launch. Verify no request during browsing and only selected active items on refresh.

On quit and handled interruption, verify terminal modes, cursor visibility and screen restoration. Always close descriptors, stop fixture servers and reap children, including on timeout. Record the last sanitized screen on failure. Test each supported platform with its native terminal facility.

### Accept a failure across restarts

Use a complete baseline with one failed check. Each command starts a new process on the same private registry. Replace the illustrative configured GHES authority `localhost:8443` with the HTTPS fixture authority. Set `caPath` to the public certificate file. Substitute the full returned IDs for `$item` and `$change`.

1. Run `unfinished add https://localhost:8443/example/lib/pull/42 --host-ca localhost:8443="$caPath" --json`. Require exit 0, a committed write and one pending failure. Save `item.id` and `item.pending_id`.
2. Run `unfinished ack "$change" --preview` through pipes. Check the ID and global effect. Open `unfinished` in the PTY, select that finding, cancel acceptance and quit.
3. Run `unfinished pending --item "$item" --json`. Require the original ID. Reopen the browser, confirm that ID for all callers and quit normally.
4. Run `unfinished status --item "$item" --offline --json`. Require `ci.failed` and `accepted` to equal one on the item and zero pending in the envelope. The row omits zero pending and its pending ID.
5. Run `unfinished ack "$change" --json`. Expect `already_accepted`. Verify one acceptance through `unfinished history --item "$item" --json`. Only registration contacted the fixture server.

## Datastores

Use disposable, file-backed SQLite registries with production migrations. Seed and inspect external cases exclusively through commands. Internal registry tests may inspect saved records. Never reuse a developer registry or migrate fixtures in place across unrelated cases.

## Failure cases

| Trigger | Expected result and recovery |
| --- | --- |
| Deny reviews after a complete read | Exit 3. Preserve pending IDs and the previous baseline. Restore access and refresh only the affected item. |
| Lose output after a write | Discard truncated JSON. Inspect history before retrying acknowledgment. Never infer rollback from a missing response. |
| Interrupt refresh or acknowledgment | In internal tests, signal from a helper before commit or after commit before output. Terminate it, reopen independently and verify complete old or new state respectively. Retry and inspect again. |
| Two writers contend | Exercise refresh and acknowledgment separately. Require serialization or explicit conflict. Pause a fetch, accept or clear elsewhere, then resume. Preserve acceptance and discard cleared work. |

Use synchronization signals with deadlines. A missed boundary invalidates the interruption test. External tests can interrupt a delayed HTTP request but cannot identify the exact SQLite commit point. Process termination does not simulate power loss.

## Verification

Run both test layers on Linux and macOS in routine CI. Windows is optional for routine CI. Record a skipped Windows run as untested. Verify each [supported release target](../../prds/001-unfinished.md#fr-049) separately before claiming compatibility.

- **Package changes.** Run the relevant Go tests and supported race checks. Replay [all detection cases](../../prds/001-unfinished.md#nfr-005) with a fixed clock whenever comparison rules change. Verify the [registry contract](registry.md#verification) against both a test double and SQLite.
- **Executable changes.** Build from the tested revision. Run `go test -count=1 ./tests/acceptance` in the isolated environment. Compare equivalent requests across interfaces, including [one and 200 PRs](../../prds/001-unfinished.md#fr-048), hostile input and [supported client fixtures](../../prds/001-unfinished.md#nfr-008). Record revision, platform, fixture version, exits, sanitized screens and observed effects.
- **Usability.** Observe a new user, returning maintainer and agent completing the [same tasks](../../prds/001-unfinished.md#usability-evaluation). Include discovery from another directory, scoped objectives, partial recovery and acknowledgment after a later edit. The agent uses JSON. Compare selected IDs, mistakes, help needed, duration and command count. Flag unintended changes, missed work and false readiness. Scripted replay cannot establish usability.

### Coverage by layer

Cover success, failure and recovery for each operation. Include benchmarks and fuzz tests for every major package and the executable. The following examples show what to measure and what a generated input must never break.

| Area | Success and failure | Fuzz property | Benchmark workload |
| --- | --- | --- | --- |
| Source and GitHub reader | Complete pages and a denied page | Malformed responses cannot produce a verified empty list. | Decode one page and many pages from memory. |
| Tracking | Resolve a failure and reject stale evidence | Duplicate observations cannot create extra pending IDs. | Compare unchanged and changed observations across 3,000 items. |
| Registry and application | Accept a batch and reject a stale preview | A rejected batch cannot leave a partial write. | Measure selection and acknowledgment separately at several registry sizes. |
| CLI and terminal browser | Render status and recover from invalid input | Remote text cannot inject terminal controls. | Render small and large result sets at fixed widths. |
| Built executable | Read saved status and reject an unknown ID | Vary an offline selector as one argument. Invalid selectors must leave the registry unchanged. | Time a fresh process reading offline status, including startup. |

Use `make tests` to run ordinary cases and replay fuzz seeds. For active fuzzing, select one package and one fuzz target per bounded run. Start with valid and invalid inputs. Save minimized failures as sanitized regression cases. For executable fuzzing, keep the command fixed, pass generated values as data and isolate each run. Never execute generated shell text.

Use `make benchmarks` to compare the same workload before and after a change. Build once and prepare data outside the timed loop. Reset mutable inputs between iterations. Record the platform, Go version, workload size and time per operation. Report allocations for in-process Go benchmarks. Parent-process allocations do not measure child memory.

### Prototype evidence

A separate Go client accepted a loopback HTTPS server signed by a temporary Testcerts CA and rejected an unrelated CA. A stand-in terminal process handled input, resizing and exit in ten runs. The comparison of terminal settings excluded the transient `PENDIN` flag. These probes establish harness feasibility only. They leave the production trust settings, screen rendering and executable behavior unverified.

### Additional checks

- Run two refreshes together, then two acknowledgments. Require complete writes in order or an explicit conflict. Compare the exact IDs and pending work after a retry.
- At [several thousand PRs](../../prds/001-unfinished.md#nfr-001), count one logical attempt per selected active PR. Measure cold and warm runs separately from network delays.
- Pair a healthy PR with a denied, stalled or rate-limited request. Check that the healthy PR returns within the test deadline. Distinguish never checked, incomplete and complete results. Check the last successful read and retry instructions.
- Fix the clock and vary terminal width, color and output format. Compare IDs, ordering, gaps and saved changes. Inject hostile links, control characters and fake secrets. Check requests, output and saved data for leaks or unexpected actions.

## Rollout and recovery

Start with the reader suite, then verify SQLite interruptions and the cross-interface case. Keep failures reproducible with the smallest synthetic fixture. Stop the affected compatibility or recovery claim until the maintainer reproduces and corrects the failure. Discard the isolated environment after collecting sanitized evidence.

## Open questions

- [ ] **Q-001 — Which GitHub API features and permissions have we verified?**
  - **Blocks** — Coverage claims for GitHub.com and individual GitHub Enterprise Server versions.
  - **Owner and method** — The adapter maintainer checks each signal against the [reader requirements](github.md#open-questions). Record required permissions and gaps.
  - **Resolution** — Pending per-version evidence.
- [ ] **Q-002 — Which operating systems can run the complete harness?**
  - **Blocks** — Claims about the test layers that have yet to run on each system.
  - **Owner and method** — The maintainer verifies isolated routing, HTTPS trust, terminal restoration and [both commit boundaries](registry.md#verification) on Linux and macOS first. Record Windows results separately when available.
  - **Resolution** — Pending runs against the actual executable.
