# DATA — performance at go.\* 1.26.12.1 against 1.26.11.1, and the three proof repositories

> **State: EXECUTED 2026-12-26, the Native AOT column still to come.** Point-in-time measurements for one release, by the protocol of
> [`../PLAN-perf-rebaseline.md`](../PLAN-perf-rebaseline.md). `docs/Performance.md` is written from sections 2 to 4, and the
> three proof repositories' `PERFORMANCE.md` from section 5. Sections are appended and superseded, never overwritten.
>
> **The raw files** are in [`DATA-12612-perf/`](DATA-12612-perf/): the runner's own report (`w1-runner-report.txt`: medians,
> min..max, n), every paired sample of windows 1 to 3 and of the extra run (`w1-*.tsv`, `w2-*.tsv`, `w3a-*.tsv`, `x-*.tsv`),
> the arms files, the source hashes, the window logs (power source, build processes, phase times), the allocation traces'
> summaries (`trace-*.txt`) and the scripts.

## 1. Instrument and legs

**Host:** the performance laptop of the earlier records, an AMD Ryzen 5 PRO 6650U on Windows 11, on mains, Balanced scheme.
**Toolchain:** SDK 10.0.400, runtime 10.0.11. **Runner:** at `a2444c05ce`, the record of 1.26.12.1.

| leg | converter | packages | Go |
|:--|:--|:--|:--|
| `go1.26.12.1` | the published tool, sha256 `54816f38…` | 1.26.12.1 from nuget.org, template-default float | go1.26.12 |
| `go1.26.11.1` | the published tool, sha256 `ff856c5f…` | 1.26.11.1 from nuget.org, `pin=true` | go1.26.11 |

- **The converters are the tools users install.** One built from the record commit calls itself 1.26.12.2-dev and refuses
  `-recurse=nuget`, so the published tools were used for both legs.
- **Defaults:** both releases set a call-counting delay of 0, leave a program's own literals plain and publish its own code
  IL-only. The masked converted source is equal
  between the legs for 8 of the 19 programs (`sources-*.tsv`).

**Windows.**

| window | time (local) | what | box | control (first to last) | same binary against itself |
|:--|:--|:--|:--|:--|:--|
| 1 | 14:19 to 15:05 | the suite, both legs, JIT and ReadyToRun | on mains (Windows event log: no change of source since 12-23); its own process census failed, so "no other build" is the operator's word | Fib −2.06% [−5.74, +1.32]; Sieve 52.4, 72.2, 72.2 ms | at most 0.91% |
| 2 | 15:27 to 16:16 | doubtful rows, TLS cause, proof repositories | mains, 0 build processes, at both ends | Fib −1.64% [−5.96, +1.01]; Sieve −1.02% [−5.01, +1.38] | at most 0.64% |
| extra | 16:16 to 16:21 | Channel with 41 runs, TLS with the old order | 0 build processes at the end | Fib 113.6, 115.1 ms; Sieve 50.7, 51.2 ms | not run |

**The Sieve control moved in window 1**, 52 to 72 ms between its start and its middle, and stayed there. It is a Go binary
that allocates 10 MB arrays; Fib did not move. The two legs alternate run by run, so a shift reaches both alike; an absolute
Sieve time of window 1 should not be compared with one from another window.

## 2. Window 1: the suite

19 programs, output equal to Go in every column, nothing refused. Median of 5 runs, 11 for Startup, Sort, Channel, IfaceCall,
Iface and RefLower. Milliseconds; Startup is wall time. The runner's tables with ratios: `w1-runner-report.txt`.

| Benchmark | Go 1.26.12 | JIT | ReadyToRun | Go 1.26.11 | JIT, 1.26.11.1 | ReadyToRun, 1.26.11.1 | JIT change | ReadyToRun change |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|
| Startup | 25.0 | 588.1 | 437.9 | 25.5 | 515.0 | 387.6 | +14.2% | +13.0% |
| Fib | 114.4 | 96.6 | 100.8 | 115.2 | 97.3 | 100.5 | −0.7% | +0.3% |
| Sieve | 61.3 | 138.3 | 129.3 | 61.2 | 135.5 | 130.0 | +2.1% | −0.5% |
| MatMul | 115.5 | 216.3 | 219.9 | 113.7 | 213.1 | 213.3 | +1.5% | +3.1% |
| String | 103.5 | 271.3 | 269.5 | 103.4 | 358.4 | 1,679.1 | −24.3% | −83.9% |
| StringView | 9.4 | 22.3 | 22.3 | 9.4 | 22.5 | 21.9 | −0.9% | +1.8% |
| StringMatch | 168.2 | 660.5 | 764.7 | 170.2 | 700.3 | 775.2 | −5.7% | −1.4% |
| Map | 646.1 | 243.9 | 240.1 | 646.0 | 244.9 | 240.5 | −0.4% | −0.2% |
| Sort | 135.0 | 254.8 | 254.5 | 139.8 | 255.5 | 254.8 | −0.3% | −0.1% |
| Channel | 40.1 | 89.4 | 107.9 | 40.0 | 83.9 | 103.8 | +6.6% | +3.9% |
| IfaceCall | 184.2 | 383.0 | 395.5 | 181.8 | 360.1 | 397.9 | +6.4% | −0.6% |
| Iface | 83.6 | 387.4 | 383.6 | 82.8 | 379.0 | 375.9 | +2.2% | +2.0% |
| IfaceShell | 22.7 | 549.7 | 544.7 | 21.8 | 518.2 | 517.7 | +6.1% | +5.2% |
| IfaceShellChurn | 36.9 | 875.2 | 940.2 | 36.8 | 1,001.4 | 1,026.3 | −12.6% | −8.4% |
| DeferPanic | 69.0 | 780.3 | 791.4 | 65.3 | 764.0 | 759.5 | +2.1% | +4.2% |
| FieldView | 40.6 | 1,074.4 | 1,039.8 | 41.4 | 1,910.8 | 2,044.6 | −43.8% | −49.1% |
| FuncConv | 81.1 | 563.9 | 566.4 | 79.6 | 11,113.8 | 11,115.1 | −94.9% | −94.9% |
| RefLower | 240.5 | 499.9 | 526.4 | 239.7 | 503.0 | 526.8 | −0.6% | −0.1% |
| TlsHandshake | 189.4 | 1,636.0 | 1,673.1 | 126.2 | 1,098.5 | 1,095.1 | +48.9% | +52.8% |

## 3. The Native AOT column

Not timed yet. The images are built on a second machine from the sources of window 1.

## 4. Window 2 and the extra run: the rows in doubt

| Row | 1.26.11.1 | 1.26.12.1 | change [95% interval] | runs |
|:--|--:|--:|:--|--:|
| IfaceShell, JIT | 515.4 | 537.9 | +4.4% [+3.0, +5.6] | 11 |
| IfaceShell, ReadyToRun | 518.8 | 536.1 | +3.3% [+0.3, +6.4] | 11 |
| IfaceCall, JIT | 368.8 | 354.8 | −3.8% [−11.3, +2.9] | 11 |
| IfaceCall, ReadyToRun | 365.4 | 356.5 | −2.4% [−8.2, +10.0] | 11 |
| Channel, JIT | 85.4 | 107.7 | +26.1% [−2.8, +41.2] | 11 |
| Channel, ReadyToRun | 99.0 | 113.2 | +14.4% [+8.6, +25.0] | 11 |
| Channel, JIT, extra run | 81.6 | 87.7 | **+7.5% [+3.9, +12.1]** | 41 |
| Channel, ReadyToRun, extra run | 92.6 | 106.4 | **+14.8% [+6.5, +28.6]** | 41 |
| TlsHandshake, JIT, new leg with `tlsdemote256ecc=0` | 1,095.0 | 1,164.7 | **+6.4% [+5.0, +7.5]** | 15 |
| TlsHandshake, ReadyToRun, the same | 1,097.3 | 1,178.2 | **+7.4% [+6.6, +7.9]** | 15 |

**The cause of the TlsHandshake row**, 11 runs each: Go 1.26.11 125.3 ms; Go 1.26.12 188.4; Go 1.26.12 with
`GODEBUG=tlsdemote256ecc=0` 125.7. Converted under the JIT: 1,636.6, and 1,170.3 with the same setting. In go1.26.12
`crypto/tls/handshake_client.go`, `clientKeyShares` generates a P-384 key beside the X25519MLKEM768 one for each default
ClientHello. So Go's change is the main part, and 6 to 7% of the row is go2cs's own.

**Slower by more than 5%, each a January item:** Startup, TlsHandshake (its own part), Channel. IfaceShell is slower by 3 to
4%. No cause was looked for here.

## 5. Window 2: the proof repositories

Sources: typescript-go-cs `c8ac069ca8`, sqlite-cs `da85916b3e`, go-sqlite3-cs `73bd9e02c3`; converted by the 1.26.12.1 tool
(go-sqlite3-cs with `-cgo`; C compiler clang 23.1.4, llvm-mingw 20261020), built Release against go.\* 1.26.12.1, 0 errors.
Median wall seconds of 5 runs after 1 warm-up; every output equal to native Go's by SHA-256.

| Case | Go 1.26.12 | converted, JIT | smallest input, Go | smallest input, JIT | peak memory, Go / JIT (MB) |
|:--|--:|--:|--:|--:|--:|
| TypeScript parse | 2.88 | 20.96 | 0.03 | 1.45 | 75 / 1,454 |
| TypeScript type-check | 3.20 | 34.76 | 0.07 | 3.57 | 149 / 7,796 |
| TypeScript type-check, workstation collector | 3.20 | 57.94 | 0.07 | not run | 149 / 602 |
| TypeScript emit | 3.01 | 33.77 | 0.08 | 3.77 | 62 / 7,724 |
| TypeScript multi-file | 0.45 | 10.80 | 0.03 | 2.46 | 108 / 1,067 |
| sqlite-cs, `demo/perf` | 1.58 | 95.62 | 0.73 | 6.14 | 24 / 178 |
| sqlite-cs, its old program | 1.09 | 51.91 | 0.04 | 2.82 | 24 / 183 |
| go-sqlite3-cs, `demo/perf` | 1.15 | 3.09 | 0.67 | 2.26 | 19 / 101 |

- The TypeScript cases take start-up from the same binary on its smallest input. For the SQLite programs an empty table still
  runs 10,000 lookups, so their start-up is each run's wall time minus its own phases: go-sqlite3-cs 0.03 s for Go and 0.82 s
  converted, sqlite-cs 0.04 and 1.57. The phases are in `w2-cgo.tsv.phases` and `w2-sqlite.tsv.phases`.
- The type-check's 57.94 s is `DOTNET_gcServer=0`, the workstation collector.
- **At 1.26.11.1** (2026-11-20, Go 1.26.11, the same laptop, another session): parse 19.98 s, type-check 51.39 (workstation
  90.8), emit 49.34, multi-file 12.77, sqlite-cs's old program 229.88.

**Allocation and collection, traced** (one run each, `dotnet-trace` gc-verbose, read with TraceEvent):

| Run | allocated | collections | pauses, share of the run | largest families of types |
|:--|--:|--:|--:|:--|
| type-check, 101 files, server collector | 7.52 GB | 6 | 2.9 s, 7.8% | field pointers 32.2%, element pointers 17.4%, view entries 3.9% |
| sqlite-cs `demo/perf -rows 20000` | 32.26 GB | 3,948 | 7.3 s, 24.2% | `unsafe.Pointer` 39.1%, `NativeBox` 38.4%, `uintptr[]` 18.7% |
| go-sqlite3-cs `demo/perf -rows 100000` | 0.28 GB | 34 | 14 ms, 0.4% | no family above 11% |
