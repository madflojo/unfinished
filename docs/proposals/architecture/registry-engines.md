---
id: ARCH-PROP-002
title: "Database engines for the embedded registry"
status: resolved
owner: "Unfinished project owner"
---

# ARCH-PROP-002 — Database engines for the embedded registry

## Outcome

The [Go decision](../../decisions/006-implementation-language.md) selects SQLite through `modernc.org/sqlite` for validation under [DEC-005](../../decisions/005-registry-engine.md). The maintainer must complete the [storage checks](../../decisions/004-embedded-registry.md#consequences) before adoption.

## Comparison scope

An idle terminal session must leave the registry available to other commands. The initial comparison covered SQLite, bbolt, redb and rqlite. The later [four-engine trial](../../decisions/005-registry-engine.md#scratch-prototype-comparison) tested SQLite, bbolt, BadgerDB and Turso.

## Architecture boundary

[DEC-004](../../decisions/004-embedded-registry.md) approves the [embedded registry model](../../../architecture/approved/embedded.calm.json). All embedded candidates use the same platform and deployment boundaries. No Unfinished implementation exists yet. The Level 3 choice affects database handles, transactions, indexes and recovery.

```mermaid
flowchart LR
    accTitle: Separate processes share a local registry
    tui[Terminal session] --> db[(Local registry)]
    cli[CLI invocation] --> db
```

The processes can overlap. Neither should retain a lock that prevents other commands from using the registry while waiting for GitHub or keyboard input.

## Options at a glance

| Candidate | Process boundary and storage | Main question |
| --- | --- | --- |
| [SQLite](#sqlite) | Each process opens the same local SQL database. | Can the packaged driver maintain short transactions and predictable waits? |
| [bbolt](#bbolt) | A Go process opens a key-value file for each short operation. | Can commands release the file often enough to avoid starving other callers? |
| [redb](#redb) | Rust processes use a compatible file locking mode. | Can the selected mode support targets and upgrades? |
| [rqlite](#rqlite) | Clients send requests to a database server. | Would shared access across machines justify revisiting DEC-004? |

## SQLite

`CLI process → SQLite driver → database and journal files`

SQLite can index session, objective and pending change lookups. In [write-ahead logging (WAL) mode](https://www.sqlite.org/wal.html), readers can overlap a writer on one host. Write transactions still serialize. A long read can impede checkpoint progress, so the terminal should finish the read before displaying a page.

Compare WAL with [rollback journaling](https://www.sqlite.org/lockingv3.html). Verify the SQLite version inside each distributed binary. For WAL, require a build with the documented [WAL-reset fix](https://www.sqlite.org/wal.html). Check busy handling, checkpoint growth and permissions on all side files. The local CLI test below establishes no driver or packaging guarantees.

## bbolt

`Go command → open file → transaction over buckets → close file`

[bbolt](https://github.com/etcd-io/bbolt#opening-a-database) provides a pure Go option. An open read-write handle excludes other processes even between transactions. [Read-only handles](https://github.com/etcd-io/bbolt#read-only-mode) can coexist but block a writer.

Close the handle before waiting for input or fetching a PR. Bound the open wait. Test whether repeated opens delay other processes under a full refresh. Update each record and its secondary lookup keys in the same transaction. Verify that cleanup removes all corresponding keys.

## redb

`Rust command → compatible database handle → transaction over tables`

[redb](https://github.com/cberner/redb) provides a Rust key-value alternative. The [5.0.1 concurrency modes](https://docs.rs/redb/5.0.1/redb/enum.ConcurrencyMode.html) include an exclusive writer by default. MultiWriter allows multiple processes to open for writing and serializes write transactions.

Test MultiWriter on macOS, Linux and Windows. Verify behavior when two CLI versions use different locking protocols. The documented shared modes exclude the additional BSD targets. Test short exclusive opens separately if pursuing BSD support. As with bbolt, include secondary lookup maintenance in each transaction.

## rqlite

`Client → HTTP API → rqlited → SQLite`

The [documented rqlite deployment](https://rqlite.io/docs/quick-start/) requires a running server. Even [single-node operation](https://rqlite.io/docs/faq/) adds a service lifecycle and HTTP boundary. A stopped server would prevent local inspection through that API. Exclude this deployment from the embedded shortlist. Reconsider it if the project owner requests a shared service across machines.

## Local process checks

On 2026-12-19, three repetitions on macOS arm64 used disposable local files and independent processes. The tools were the SQLite 3.55.0 shell in WAL mode and bbolt 1.5.0 with Go 1.27.5. The 250 ms timeout was a test setting. It sets no product latency target.

| First process | Second process | Result in all three repetitions |
| --- | --- | --- |
| SQLite connection open after a completed read | Read the row count, then insert a row from a separate invocation | Both operations succeeded. |
| SQLite transaction open after an uncommitted insert | Read the count, then attempt another insert with a 250 ms busy timeout | The reader saw only committed rows. The write reported a locked database. |
| First SQLite process exited without committing | Insert a row and read the count | The insert succeeded. The count excluded the abandoned insert. |
| bbolt read-write handle open with no active transaction | Try separate read-only and read-write opens with a 250 ms timeout | Both opens timed out. |
| First bbolt process closed the handle | Open for writing and create a bucket if absent | The transaction succeeded. |

To repeat, initialize a table with an integer primary key or an empty bbolt file. Signal readiness after the first process reaches the stated condition. Keep that process alive until each competing invocation exits. For the active SQLite writer, use `BEGIN IMMEDIATE` before inserting. Release the first handle before the recovery step.

These checks distinguish an open handle from an active transaction. They do not measure throughput, crash durability or cross-platform support. The redb and rqlite assessments use upstream documentation only. The later trial measured the modernc driver separately from the SQLite shell.

## Verification before adoption

Test the packaged modernc SQLite driver. If the maintainer revisits the engine choice, compare engines with the same synthetic histories. Use the [architecture recovery cases](local-registry.md#recovery-tests-before-adoption) and [PRD performance workload](../../prds/001-unfinished.md#nfr-001). Record engine, driver, filesystem, durability settings, OS and CPU for every run.

| Concern | Test and decision criterion |
| --- | --- |
| Performance | Compare several thousand active PRs with short and long histories. Measure startup, lock wait, scoped reads, bulk writes and file growth. Report median and 95th percentile. Set budgets from the prototype. |
| Availability | Leave a terminal idle during a slow refresh. Check that independent inspection and acknowledgment can finish. Test bounded waits under active contention. |
| Recovery | Interrupt checks and acknowledgments before and after commit. Verify old or new state before retry. Reject lost updates, duplicate change IDs, partial bulk acceptance or restored deletions. |
| Observability | Distinguish a busy store, an uncertain commit and a failed GitHub read. Verify structured errors and safe retry guidance. |
| Maintainability | Compare driver dependencies, cross-builds, upgrades and the work to maintain indexes. Exercise [supported installations](../../prds/001-unfinished.md#fr-049). |
| Security | Check access to database, journal and temporary files. Inspect recovered state for credentials and previously cleared records. |

## Transition and rollback

Use disposable registries until the selected engine passes validation. Stop a trial on an integrity failure. Preserve test evidence and restart from the same synthetic inputs. Before storing user data, define backup, restore, format checks and a downgrade procedure.

## Remaining checks

The maintainer must test the packaged Go driver on the required platforms. If modernc SQLite fails a required check, revisit [DEC-005](../../decisions/005-registry-engine.md) before changing the engine. Reconsider the language only if the Go toolchain cannot meet a required capability.
