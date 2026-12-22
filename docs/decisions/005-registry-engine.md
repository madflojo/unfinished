---
id: DEC-005
title: "Match the embedded registry engine to the implementation language"
type: architecture
status: accepted
decision_owner: "Unfinished project owner"
decision_date: 2026-12-19
---

# DEC-005 — Match the embedded registry engine to the implementation language

## Decision

The project owner approved two conditional choices for the [embedded registry](004-embedded-registry.md).

| If Unfinished uses | Use |
| --- | --- |
| Go | SQLite through `modernc.org/sqlite` |
| Rust | Turso Database through the embedded `turso` crate |

The owner later [selected Go](006-implementation-language.md). The maintainer must validate SQLite through `modernc.org/sqlite` before adoption. Either engine must pass the [DEC-004 checks](004-embedded-registry.md#consequences). Both pairings preserve the [approved architecture](../../architecture/approved/embedded.calm.json). Each process opens a local database without a server. The decision leaves the journal mode and release versions open.

## Context and options considered

A maintainer can leave the terminal interface open while agents check PRs or accept changes. An idle connection must allow another command to make progress. The [engine comparison](../proposals/architecture/registry-engines.md) identified database locking as a risk. The test used separate processes to expose contention between commands.

SQLite and Turso allowed concurrent access in the idle test. Both also completed the competing writes faster than bbolt and Badger in this experiment. The owner set aside bbolt and Badger for this design. Both would require closing writable handles between operations or coordinating access separately. The server boundary excluded rqlite. The owner ruled out the C++ dependency for RocksDB. The owner selected Turso for Rust. The experiment did not test redb.

## Scratch prototype comparison

On 2026-12-19, four disposable adapters ran on macOS 26.6.2 arm64. The Go 1.27.5 binary included three adapters with CGO disabled. Rust 1.91.1 built the Turso adapter in release mode.

| Adapter | Test configuration |
| --- | --- |
| modernc.org/sqlite v1.64.0 | Write-ahead logging (WAL), FULL synchronous mode, table without row IDs |
| go.etcd.io/bbolt v1.5.0 | Native transactions, default sync, same module and version as Hord at `0fc2ee4` |
| BadgerDB v4.9.6 | Native transactions, synchronous writes, 5 ms directory lock retry interval |
| Turso 0.9.0-pre.10 | Experimental multiprocess WAL, standard primary key table |

The fixture used 391 distinct pull request (PR) references from local Git histories for Hord, Tarmac, Tasks and Testcerts. It retained the repository, PR number, commit ID and timestamp. Replication produced 3,000 simulated active PRs. Sessions, objectives, check states, counters and four history entries per PR were synthetic. The fixture contained 21,000 records.

Each of four rounds used fresh databases and rotated the engine order. For each single-command case in each round, the test harness discarded one warm-up and timed ten invocations. Read tests retrieved the payloads for one session or all PRs and checked byte counts. Each acknowledgment transaction checked the supplied ID. For a new ID, it incremented a shared PR counter and recorded acceptance.

### Timings

Each cell shows two times in milliseconds across 40 samples. The median appears first, followed by the 95th percentile. Single commands include startup, open, operation, close and exit. Each four-writer sample measures elapsed time from releasing four ready processes until all exit. That interval excludes startup and includes opening the database. All four writers used distinct IDs for the same PR.

| Engine | Read 30 PRs | Read 3,000 PRs | Accept one ID | Four writers |
| --- | ---: | ---: | ---: | ---: |
| SQLite | 6.25 / 7.04 | 6.98 / 7.43 | 6.29 / 6.47 | 11.74 / 12.15 |
| bbolt | 5.23 / 5.34 | 5.54 / 5.76 | 11.02 / 12.01 | 164.48 / 166.45 |
| BadgerDB | 6.56 / 6.76 | 7.97 / 8.61 | 16.21 / 19.05 | 50.46 / 55.62 |
| Turso | 5.07 / 5.30 | 6.09 / 6.68 | 4.94 / 5.09 | 9.68 / 9.85 |

### Concurrency and recovery

| Test | Observed result |
| --- | --- |
| Keep a writable handle open without an active transaction. Attempt a read and a write from separate processes with a 500 ms target wait. | SQLite and Turso allowed both operations in every round. The original connection saw the new count. bbolt and Badger blocked both operations in every round. |
| Run ten four-writer groups per round after closing the idle handle. | Each engine committed all 160 distinct IDs. |
| Race four processes accepting the same ID once per round. | Exactly one process accepted the ID in each race. |
| Kill the writer after both updates and before commit. Inspect the database before retrying. | SQLite, bbolt and Turso returned the prior count immediately. Badger required log truncation and rejected all four initial read-only opens. Writable recovery returned the prior count each time. |
| Retry the interrupted ID twice and audit the final registry. | Each first retry succeeded and each second retry added nothing. All 16 databases contained the expected event IDs, values and counts. SQLite and Turso had 54 IDs per round. The other two had 53 because the idle test write failed. |

## Consequences and remaining checks

The results describe these adapters on one machine. Runtime startup, table layout, retry intervals and durability settings differ. The experiment measured local storage operations without GitHub calls, full status evaluation or a live terminal interface. Because the tests varied both engine and language, the timings cannot isolate the effect of language.

Before final engine adoption, the maintainer must test packaged builds, long-lived readers, full refreshes, stale cleanup, bulk acceptance, failures during commit and lost replies after commit. Verify diagnostics, file permissions and recovery on each supported platform.

For Rust, review [Turso’s multiprocess support](https://github.com/tursodatabase/turso/blob/main/docs/manual.md) for the release version. The tested mode was experimental. For Go, verify the packaged SQLite version and applicable [WAL fixes](https://www.sqlite.org/wal.html). Neither pairing has demonstrated production readiness.

## Disposition

The Unfinished project owner accepted both conditional pairings after reviewing the benchmark results on 2026-12-19. The pairings resolve which engine to validate for each language. Final adoption remains pending under DEC-004. Reopen the decision if a pairing cannot meet the required platform, concurrency or recovery guarantees.
