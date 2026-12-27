# DATA — performance at go.\* 1.26.12.1 against 1.26.11.1, and the three proof repositories

> **State: EXECUTED 2026-12-26; the Native AOT images of 1.26.11.1 timed 2026-12-27 (section 6).** Point-in-time measurements for one release, by the protocol of
> [`../PLAN-perf-rebaseline.md`](../PLAN-perf-rebaseline.md). `docs/Performance.md` is written from sections 2 to 4, and the
> three proof repositories' `PERFORMANCE.md` from section 5. Sections are appended and superseded, never overwritten.
>
> **The raw files** are in [`DATA-12612-perf/`](DATA-12612-perf/): the runner's own report (`w1-runner-report.txt`: medians,
> min..max, n), every paired sample of windows 1 to 3 and of the extra run (`w1-*.tsv`, `w2-*.tsv`, `w3a-*.tsv`, `x-*.tsv`), and of window 3b (`w3b-*.tsv`),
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
| 3 | 16:48 to 16:55 | the Native AOT column; String and IfaceShellChurn again | mains, 0 build processes, at both ends | Fib −0.44% [−3.93, +2.53]; Sieve +19.46% [+15.83, +24.39] | at most 1.08% |
| 3b | 2026-12-27, 00:11 to 01:13 | Native AOT, both releases (section 6) | mains, 0 build processes, at both ends | Fib +4.59% [−0.76, +5.86]; Sieve −10.68% [−18.49, −3.83] | at most 2.40% |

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

## 3. Window 3: the Native AOT column

The images were compiled on a second machine (Windows, SDK 10.0.400, ILC 10.0.11) from the converted sources of window 1,
one program at a time, by `dotnet publish -c Release -r win-x64 -p:PublishAot=true`: the template's defaults, so method body
folding is off. Each file's SHA-256 was checked on the laptop before anything was timed (`aot-manifest.tsv`). Go is window
1's own binaries, timed again in this window. Milliseconds, median.

| Benchmark | Go | Native AOT | ratio | min..max | runs | image, bytes | publish, s |
|:--|--:|--:|--:|--:|--:|--:|--:|
| Startup | 24.0 | 203.8 | 8.48× | 198.0..217.0 | 11 | 186,764,288 | 355 |
| Fib | 115.4 | 179.4 | 1.55× | 174.6..571.3 | 5 | 186,764,800 | 391 |
| Sieve | 51.3 | 130.0 | 2.53× | 129.9..131.1 | 5 | 186,765,312 | 334 |
| MatMul | 119.5 | 211.8 | 1.77× | 208.9..214.1 | 5 | 186,766,336 | 326 |
| String | 103.2 | 1,055.6 | 10.23× | 1,054.7..1,069.8 | 5 | 186,766,336 | 352 |
| StringView | 9.9 | 19.4 | 1.96× | 19.1..20.0 | 5 | 186,765,312 | 332 |
| StringMatch | 170.6 | 1,296.9 | 7.60× | 1,281.4..1,310.9 | 5 | 188,882,432 | 337 |
| Map | 659.8 | 282.3 | 0.43× | 280.0..294.0 | 5 | 186,764,800 | 308 |
| Sort | 135.7 | 279.1 | 2.06× | 274.5..313.3 | 11 | 187,867,648 | 333 |
| Channel | 42.2 | 115.4 | 2.73× | 106.3..122.0 | 11 | 186,766,336 | 332 |
| IfaceCall | 180.8 | 347.7 | 1.92× | 339.7..350.5 | 11 | 187,155,456 | 310 |
| Iface | 84.7 | 422.8 | 4.99× | 417.9..429.7 | 11 | 187,429,376 | 317 |
| IfaceShell | 22.2 | 734.3 | 33.08× | 733.1..761.4 | 5 | 186,984,960 | 315 |
| IfaceShellChurn | 35.8 | 1,248.3 | 34.82× | 1,240.8..1,259.9 | 5 | 186,981,376 | 331 |
| DeferPanic | 70.0 | 575.5 | 8.22× | 564.8..630.1 | 5 | 186,877,440 | 334 |
| FieldView | 42.4 | 1,114.9 | 26.33× | 1,102.7..1,140.8 | 11 | 187,267,584 | 319 |
| FuncConv | 82.4 | 939.1 | 11.40× | 933.3..969.1 | 5 | 187,069,952 | 313 |
| RefLower | 242.1 | 635.5 | 2.62× | 630.1..643.5 | 11 | 186,869,248 | 338 |
| TlsHandshake | 187.2 | 2,309.0 | 12.34× | 2,291.9..2,320.7 | 5 | 320,532,992 | 729 |

- **DeferPanic** was timed at 16:56, after the window: the timing tool compared its three `elapsed_ns.<part>` lines, which
  differ from run to run, as output and refused it. With those lines skipped, as the runner does, the output is equal to Go's.
  No build ran.
- **The Sieve control jumps** between about 51 and 70 ms in windows 1 and 3, for one and the same Go binary (medians here, first and last: 51.4 to 61.4 ms).
  Fib and the same-binary comparison hold, so the window stands; Go's own Sieve time, and the ratios over it, carry that jump.
- **Against 1.26.10.2** (2026-11-04/05, another session, folded images): Sieve 295.0 to 130.0 ms, MatMul 726.8 to 211.8, Sort
  543.6 to 279.1, FieldView 2,347.1 to 1,114.9, IfaceCall 559.6 to 347.7; Startup 158.8 to 203.8, slower.

**Peak working set**, MB (2^20 bytes), median of 5 further runs of the binaries of windows 1 and 3 (`w3-mem.tsv`), taken after
the window. Native AOT is above the JIT on every row, where it was below on every row of the Go 1.23.1 table. No cause was
looked for: a January item.

| Benchmark | Go | JIT | ReadyToRun | Native AOT |
|:--|--:|--:|--:|--:|
| Startup | 2.6 | 64.1 | 51.4 | 81.5 |
| Fib | 5.6 | 64.3 | 51.5 | 82.1 |
| Sieve | 35.3 | 83.8 | 71.6 | 92.3 |
| MatMul | 10.3 | 70.5 | 58.0 | 88.3 |
| String | 5.5 | 72.9 | 61.1 | 90.8 |
| StringView | 5.5 | 64.2 | 51.5 | 83.1 |
| StringMatch | 5.5 | 64.5 | 56.4 | 83.7 |
| Map | 101.6 | 181.0 | 168.8 | 193.9 |
| Sort | 21.7 | 80.1 | 71.5 | 97.8 |
| Channel | 5.6 | 69.3 | 60.6 | 87.6 |
| IfaceCall | 5.6 | 64.6 | 52.3 | 83.4 |
| Iface | 5.6 | 64.6 | 52.6 | 83.5 |
| IfaceShell | 5.6 | 76.4 | 67.0 | 92.7 |
| IfaceShellChurn | 11.6 | 77.1 | 67.3 | 95.5 |
| DeferPanic | 5.5 | 77.6 | 70.0 | 90.9 |
| FieldView | 5.5 | 73.7 | 64.3 | 91.1 |
| FuncConv | 10.2 | 83.6 | 71.0 | 224.8 |
| RefLower | 5.5 | 64.4 | 55.7 | 83.3 |
| TlsHandshake | 13.7 | 121.9 | 119.4 | 212.0 |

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
| String, JIT | 993.7 | 296.7 | −70.1% [−74.4, −15.5] | 11 |
| String, ReadyToRun | 1,273.2 | 266.3 | −79.1% [−79.4, −78.8] | 11 |
| IfaceShellChurn, JIT | 970.7 | 870.0 | −10.4% [−12.5, +0.4] | 11 |
| IfaceShellChurn, ReadyToRun | 1,010.6 | 944.9 | −6.5% [−13.0, −1.9] | 11 |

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

## 6. Window 3b, 2026-12-27: Native AOT, 1.26.12.1 against 1.26.11.1

The images of 1.26.11.1 were compiled on the second machine with the same SDK and ILC and the same command as section 3's, from
window 1's converted sources. Both releases' images and window 1's Go 1.26.12 binaries ran in turn, run by run; all 42 images were
checked against the manifest first, and every output was equal to Go's. Milliseconds, median; Startup is wall time. Peak is
the median peak working set of the same runs, MB of 2^20 bytes. The current table's Native AOT column is section 3's.

| Benchmark | Go 1.26.12 | 1.26.11.1 | 1.26.12.1 | change [95% interval] | runs | peak, 1.26.11.1 | peak, 1.26.12.1 | image of 1.26.11.1, bytes | its publish, s |
|:--|--:|--:|--:|:--|--:|--:|--:|--:|--:|
| Startup | 25.4 | 161.4 | 208.2 | +29.0% [+25.8, +31.0] | 11 | 72.0 | 82.7 | 138,259,456 | 1028 |
| Fib | 121.5 | 176.9 | 176.8 | −0.0% [−0.9, +146.7] † | 5 | 72.5 | 83.2 | 138,259,968 | 1089 |
| Sieve | 60.6 | 131.9 | 135.8 | +2.9% [−5.8, +4.3] | 5 | 91.6 | 92.3 | 138,260,480 | 1236 |
| MatMul | 115.9 | 213.9 | 211.0 | −1.3% [−1.8, +0.2] † | 5 | 81.2 | 89.4 | 138,262,528 | 1282 |
| String | 104.9 | 1,311.4 | 1,061.5 | −19.1% [−20.0, −18.2] | 5 | 80.9 | 90.8 | 138,261,504 | 1374 |
| StringView | 9.4 | 19.5 | 19.5 | +0.1% [−9.4, +4.0] † | 5 | 72.1 | 83.1 | 138,260,480 | 1199 |
| StringMatch | 164.4 | 1,175.8 | 1,297.7 | +10.4% [+9.3, +12.3] | 5 | 73.1 | 83.9 | 139,968,000 | 1149 |
| Map | 649.5 | 283.2 | 294.4 | +3.9% [−10.6, +13.7] | 5 | 173.9 | 193.9 | 138,260,480 | 1127 |
| Sort | 136.9 | 273.0 | 278.6 | +2.0% [+1.2, +2.9] | 11 | 88.2 | 98.8 | 138,974,720 | 1233 |
| Channel | 39.9 | 113.7 | 113.3 | −0.4% [−4.0, +9.1] † | 11 | 77.6 | 87.7 | 138,260,992 | 1073 |
| IfaceCall | 176.9 | 360.0 | 342.2 | −4.9% [−5.9, −2.6] | 11 | 72.7 | 83.4 | 138,594,304 | 1039 |
| Iface | 88.4 | 487.0 | 420.9 | −13.6% [−15.4, −13.2] | 11 | 72.8 | 83.5 | 138,606,592 | 1031 |
| IfaceShell | 22.1 | 818.0 | 760.2 | −7.1% [−8.5, −5.6] | 5 | 82.5 | 93.0 | 138,429,440 | 1221 |
| IfaceShellChurn | 36.3 | 1,405.2 | 1,276.3 | −9.2% [−10.3, −8.5] | 5 | 82.5 | 95.6 | 138,425,856 | 1152 |
| DeferPanic | 63.3 | 562.5 | 588.6 | +4.6% [+1.4, +16.1] | 5 | 80.8 | 90.9 | 138,345,984 | 1070 |
| FieldView | 46.9 | 2,508.4 | 1,111.0 | −55.7% [−56.1, −55.0] | 11 | 81.0 | 91.1 | 138,647,040 | 1187 |
| FuncConv | 78.5 | 443,713.1 | 925.1 | −99.79% [−99.81, −99.79] | 5 | 95.2 | 224.9 | 138,552,320 | 1081 |
| RefLower | 243.9 | 637.4 | 636.6 | −0.1% [−1.1, +1.0] † | 11 | 72.3 | 83.3 | 138,279,424 | 1172 |
| TlsHandshake | 189.8 | 1,666.1 | 2,282.8 | +37.0% [+35.3, +38.0] | 5 | 139.2 | 211.6 | 230,567,424 | 3425 |

**How far two builds of one source differ.** Iface and RefLower were published twice for each release and all builds timed
together, 11 runs each. The largest difference is 1.5%, and † marks each change smaller than that. Two programs were built twice, so
for the others the figure is an estimate.

| Program | release | first build | second build | difference [95% interval] |
|:--|:--|--:|--:|:--|
| Iface | 1.26.11.1 | 487.0 | 494.4 | +1.5% [+0.0, +2.0] |
| Iface | 1.26.12.1 | 420.9 | 421.0 | +0.0% [−1.3, +1.3] |
| RefLower | 1.26.11.1 | 637.4 | 640.7 | +0.5% [−1.1, +1.4] |
| RefLower | 1.26.12.1 | 636.6 | 635.5 | −0.2% [−1.3, +0.5] |

The second builds give the same answer as the first: Iface −14.8%, RefLower −0.8%.

- **Slower by more than 5%:** TlsHandshake, Startup and StringMatch. No other row is.
- **TlsHandshake is Go's own change.** Measured again after the window, 11 runs each: Native AOT 1,684.0 ms at 1.26.11.1, 2,290.1 at
  1.26.12.1, and 1,696.5 with `GODEBUG=tlsdemote256ecc=0`, which leaves +0.7% [+0.2, +1.3] of the row to go2cs, less than two builds
  differ. Go itself: 1.26.11 126.6 ms, 1.26.12 with the same setting 126.7. Under the JIT and ReadyToRun go2cs's own part was 6 to 7%
  (section 4).
- **StringMatch** became slower only here; its cause is not known (J446). *2026-12-27: found, section 7.*
- **What every program pays (J447):** the image grew from 138 to 187 MB (TlsHandshake 231 to 321), Startup takes 47 ms
  longer, and the peak working set is about 10 MB higher in most rows. The two releases also differ in one publish setting:
  1.26.11.1's folds identical method bodies and 1.26.12.1's does not (356a502825). `docs/Tuning.md` measures that at 11 to
  15% of an image's size, and these grew by 35%. No image of 1.26.12.1 with folding on was timed, so its part in
  StringMatch and Startup is open.
- **FuncConv at 1.26.11.1** took 438 to 485 s in each of its five runs, so the window lasted 62 minutes. No run was dropped.
- **The Sieve control** moved again, 62.6 to 55.9 ms, the jump of windows 1 and 3. Fib and the same-binary comparison hold.
- DeferPanic was timed with the timing tool that skips its `elapsed_ns.<part>` lines (section 3).

## 7. StringMatch under Native AOT, 2026-12-27 (J446)

The +10.4% of section 6 is not a slower release. It is where the two images put their string literals.

**The mechanism.** A C# literal passed as a Go string goes through golib's `StringLiteralCache`: a hash of the literal's address picks a
slot, and a literal whose slot is taken goes to the next free one. A hit in the first slot is inline; any other goes through a call and a
search each time. An image fixes how far apart its literals lie, so it fixes most of who displaces whom. The load address shifts the
rest a little.

**What was ruled out.** The converted C# is the same text in both releases. The loop over the two prefixes, `HasPrefix` and the cache's
slow path were disassembled in both images: the same instructions. Method-body folding, 15 alternated rounds: 1,298.5 ms without,
1,288.1 with (−1.0% [−1.5, 0.0]); 1.26.11.1 took 1,173.8 in the same rounds.

**The program in sections** (the program's own publish settings, 20 million passes; the program itself once, each section best of three; ten
runs of each release alternating, medians in ms, equal checksums):

| Section | 1.26.11.1 | 1.26.12.1 | |
|:--|--:|--:|--:|
| the program itself | 1,086.5 | 1,325.0 | +22.0% |
| classify | 148.2 | 149.2 | +0.7% |
| kindName | 107.5 | 133.8 | +24.4% |
| two prefixes | 315.3 | 474.2 | +50.4% |
| map counters | 1,314.6 | 1,375.4 | +4.6% |
| indexing alone | 33.3 | 33.3 | 0.0% |

`classify` compares with `u8` literals, which use no table. With `TrimMode=full`, and without `fmt` and `time`, the same source went the
other way: 1,223.0 against 1,167.5 ms, −4.5%.

**The proof.** The table was read from the running program: 1,024 slots, 452 taken in 1.26.11.1's image and 455 in 1.26.12.1's. Seven runs
of each release, six of them by copies of the file, which load at other addresses; the section with the two prefixes:

| Slots of `"//go:build"` and `"// "` | runs | ms |
|:--|:--|--:|
| both their own | 7 of 1.26.11.1 | 314 to 323 |
| the first displaced by 2 to 4 | 4 of 1.26.12.1 | 407 to 424 |
| the second displaced by 1 as well | 3 of 1.26.12.1 | 470 to 472 |

**How far it moves the row.** Copies of the images with sections, each steady from run to run, took 1,083 to 1,164 ms (1.26.11.1) and
1,248 to 1,343 ms (1.26.12.1).

**Not measured.** The JIT and ReadyToRun; whether other rows, String first (J407), move for the same reason.
