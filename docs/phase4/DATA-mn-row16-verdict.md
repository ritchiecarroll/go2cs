# M:N row 16 (16a-16e): section 4's T1-T5, scored, and the owner's rulings (record)

**G, 2026-11-29.** This is row 16e: the verdict on DESIGN-mn-stdlib-twins.md section 4 (T1-T5), the gate row 7 (the
standard library built and packed with twins) ships on in .5. It collects legs 16a-16d, which ran on three boxes and
two trees, says where each reading came from, and records the owner's rulings in his words. Section 4 says a miss
stops for an owner ruling, not for tuning. Every miss below went to the owner and has a ruling.

## The verdict

| # | bar (section 4) | reading | score |
|---|---|---|---|
| T1 | stdlib assemblies, summed, twinned at most +8% over plain | windows +10.70%, linux +10.90%, darwin +10.79% | MISSED, ACCEPTED BY OWNER 2026-11-28 |
| T2 | `-stdlib` build at most 1.8x plain | 1.380x / 1.403x / 1.476x | MET on all three |
| T3 | a consumer that does not opt in: +3% time (JIT, AOT), AOT exe +1% | JIT MET 18/18; AOT time MISSED on 2 (Startup +4.4%, StringView +23.8%); AOT exe +6.16% on 15 of 18, up to +9.12% | MISSED, ACCEPTED BY OWNER 2026-11-29, DISCLOSED |
| T4 | opted in, `GO2CS_MN=1`: closure peak OS threads at least 25% lower, EQUAL to Go | median 55 -> 39 (-29.1%) on both twinned arms, worst run -25.5%; 15/15 EQUAL | MET (scored by the median, owner 2026-11-26) |
| T5 | opted in, scheduler off: +5% of plain, JIT and AOT | JIT MET 18/18; AOT MISSED on the same 2 rows (Startup +6.4%, StringView +24.8%) | MISSED on 2 AOT rows; same cause as T3's (below) |

T3's legs beyond the suite: sqlite-cs JIT MET (-0.63% beyond A/A); TypeScript-go-cs JIT MET on R's one-window
control (+0.28%). Native AOT for both was NOT MEASURED, by the owner's ruling of 2026-11-28 (below).

**What ships.** The owner ruled (2026-11-27 05:30Z, via COORD) that .5 ships with async twins: the `go.*` packages
are packed twinned, O3 accepted, and M:N stays opt-in for user code. T1 and T3's misses are accepted, and T3's AOT
size is disclosed: P4 writes the KnownIssues entry and the release-note draft from the figures in this record.
The fix for the AOT size is route 1 after .5: S-1 (twins out of the extension host's reflection reach) plus `go.*`
trimmable through PLAN-golib-full-trim stage 5. Both are in DECISION-twins-aot-size.md.

**Open, for COORD:** T5's two AOT misses are the same two rows as T3's, with the same causes (below). An opted-in
program carries the same twinned standard library. The 2026-11-29 ruling names T3. I read it as covering T5's
two rows too, but no ruling says so. COORD to confirm, or put them to the owner.

**Answered, 2026-11-29 (the owner, via COORD):** "Yes, always disclose things we cannot fix, that's the whole AOT
size thing, yes?" T5's two AOT rows (Startup +6.4%, StringView +24.8%) are DISCLOSED under T3's AOT-size ruling.

## The owner's rulings (verbatim, relayed by COORD)

- **T4, 2026-11-26:** "Median is fine. Not necessarily beholden to a previously selected target." T4 is scored by
  the median of 5+ runs per arm on one tree, against the relative bar (at least 25% fewer threads than plain on the
  SAME tree), with the spread reported. The absolute "38-40" baseline and R7-3's "30 or fewer" are dropped, because
  16a found them stale (below).
- **T1, 2026-11-28:** "No prob on T1 size miss, expected, honestly. Proceed." No trim seat.
- **T3 AOT size, 2026-11-29**, after he first asked for a fix before .5 and a two-pack route was drafted: "I don't
  like that option, honestly, things are getting complicated from a deployment perspective with two outputs. Let's
  rewind to the 'fix before .5' on AOT size costs. I am not sure this is a good direction. I am thinking disclosure
  is OK for now." COORD's ruling from it: no route 3; T3 AOT size MISSED, ACCEPTED, DISCLOSED (about +6%, about
  8 MB on a default AOT publish that does not opt in); Startup +4.4% likely rides on it; StringView is placement
  noise; row 10 resumes.
- **TS and sqlite-cs AOT, 2026-11-28:** their Native AOT runs were STOPPED (7.2 h per publish). Their T3 is JIT only.
  Their AOT T3 is NOT MEASURED by ruling; the suite's AOT columns stand for AOT.

## Where each leg ran

| leg | what | box | tree |
|---|---|---|---|
| 16a | why the closure has ~40 threads | G's box, 12 cores | the closure fold e004f5665e |
| 16b | T1 size, T2 build, three targets | COORD's i7, 12 cores | 4a56f17a3a (train 18's tip) |
| 16c suite | T3 on the Performance suite | G's box, 12 cores (Ryzen 5 PRO 6650U) | ab72932491 = 4a56f17a3a + C1's kit (scripts and docs only) |
| 16c sqlite-cs | T3 JIT | R's laptop, 16 logical cores | b78f45cb76 |
| 16c TypeScript-go-cs | T3 JIT, one-window control | R's laptop, quiet | the .5 twins and plain packs |
| 16d | T4, T5, the wake tail | G's box | T4 and wake at 4a56f17a3a; T5 in the 16c suite battery at ab72932491 |

T1 and T2 are ratios between plain and twinned arms on ONE box, so running them on a different box from the suite is
acceptable (COORD, 2026-11-26). Every timed leg has an A/A pair of the plain arm on its own box and tree.

## 16a: the closure's threads (finding)

MnHttpClosure, GOMAXPROCS=12, `GO2CS_MN=1`, 5 runs per arm, every run EQUAL to Go.

1. The long steps are JIT. With `DOTNET_TieredCompilation=0`, steps over 10 ms rose from 38-40 to 50-54, and the
   longest step from about 230 to about 330 ms.
2. Preemption injection does not drive the thread count. With `GO2CS_MN_PREEMPT_MS=0` there were 0 injections and
   still 39-42 peak threads at 21-23 peak carriers. That is about 21 carriers (12 P plus replacements for carriers
   blocked in golib's plain-only waits) and about 19 runtime threads, in a burst at start-up.
3. T4's "38-40" was row 6's arm S (the closure twinned), not a plain reading. On one tree: P (program twinned,
   stdlib plain) 54/55/54 threads, 130 thread-blocks, 0 parks; S 39-42 (median 40), 0 thread-blocks, 60-61 parks.
   That is a 27% cut at the medians. This is the reason for the T4 ruling above.

The floor that remains is golib's plain-only waits (WaitGroup.Wait, Cond, the poller). Each one is a carrier
replacement. That is a post-.5 row.

## 16b: T1 and T2 (COORD, the i7, 4a56f17a3a)

The plain A/A pairs are byte-identical on every target, so the build is deterministic.

| target | plain bytes | twinned bytes | T1 (+8%) | T2 build (1.8x) | T2 net of the A/A band |
|---|---:|---:|---|---|---|
| windows | 161,342,976 | 178,614,272 | +10.70% MISSED | 1.380x MET | 1.204x (band 17.6%) |
| linux | 161,113,088 | 178,673,664 | +10.90% MISSED | 1.403x MET | 1.245x (band 15.7%) |
| darwin | 161,213,440 | 178,601,472 | +10.79% MISSED | 1.476x MET | 1.291x (band 18.5%) |

- Twin names: 39 plain, 35,604 twinned. GO2CS0017/18/21 = 0 in every arm.
- 293 of 363 assemblies grow. The top 20 make 57% of the delta: net/http +1.64 MB (+57%), runtime +1.53 MB (+38%),
  go/types +1.33 MB (+73%), crypto/tls +0.88 MB (+64%), net +0.78 MB (+62%).
- Stage (c) read +5.4-6.1% on an earlier, smaller population. Coverage grew since then: the N2 box twins, the N3
  pairs, the func-value fix, and 7a's whole-set rule (row 14: 6,295 twins in the closure against 3,232).
- A forwarder-pricing arm (forwarders off) read +10.56% against +10.70%: 1,611 forwarders, 228 KB. No cheap trim.

## 16c: T3, a consumer that does not opt in

### The Performance suite (G's box, ab72932491, 5 runs, JIT and AOT)

Four arms, every one exit 0: plainA 26,818 s, plainB 24,033 s, twins 24,732 s, opted 25,105 s (T5's arm, in 16d).
The twins arm set `GoStdlibTwins=true` in the environment; the consumers stayed plain. Times are in milliseconds,
the median of the runner's runs.

| Benchmark | leg | plainA | plainB | A/A band | twins | twins / plain mean | beyond A/A | T3 (+3%) |
|---|---|---:|---:|---:|---:|---:|---:|---|
| Startup | JIT | 515.0 | 508.7 | 1.23% | 514.9 | 1.0060 | -0.63% | MET |
| Startup | AOT | 161.5 | 160.0 | 0.93% | 167.8 | 1.0439 | 3.45% | MISSED |
| Fib | JIT | 97.7 | 99.0 | 1.32% | 95.8 | 0.9741 | -3.91% | MET |
| Fib | AOT | 176.1 | 175.2 | 0.51% | 175.3 | 0.9980 | -0.71% | MET |
| Sieve | JIT | 194.4 | 159.3 | 19.85% | 149.0 | 0.8425 | -35.60% | MET |
| Sieve | AOT | 209.6 | 153.7 | 30.77% | 157.2 | 0.8654 | -44.23% | MET |
| MatMul | JIT | 211.4 | 210.5 | 0.43% | 209.5 | 0.9931 | -1.11% | MET |
| MatMul | AOT | 211.5 | 210.3 | 0.57% | 208.0 | 0.9862 | -1.94% | MET |
| String | JIT | 316.8 | 307.5 | 2.98% | 309.8 | 0.9925 | -3.73% | MET |
| String | AOT | 1,255.6 | 1,264.5 | 0.71% | 1,223.5 | 0.9710 | -3.61% | MET |
| StringView | JIT | 22.4 | 22.5 | 0.45% | 22.6 | 1.0067 | 0.22% | MET |
| StringView | AOT | 19.3 | 19.0 | 1.57% | 23.7 | 1.2376 | 22.19% | MISSED |
| StringMatch | JIT | 735.0 | 711.0 | 3.32% | 673.7 | 0.9318 | -10.14% | MET |
| StringMatch | AOT | 1,195.5 | 1,179.5 | 1.35% | 1,220.2 | 1.0275 | 1.41% | MET |
| Map | JIT | 259.3 | 245.0 | 5.67% | 241.4 | 0.9574 | -9.93% | MET |
| Map | AOT | 350.1 | 329.0 | 6.21% | 320.2 | 0.9430 | -11.91% | MET |
| Sort | JIT | 254.8 | 255.7 | 0.35% | 253.1 | 0.9916 | -1.19% | MET |
| Sort | AOT | 279.4 | 275.7 | 1.33% | 275.0 | 0.9908 | -2.25% | MET |
| Channel | JIT | 84.8 | 83.4 | 1.66% | 81.8 | 0.9727 | -4.40% | MET |
| Channel | AOT | 105.1 | 102.6 | 2.41% | 107.8 | 1.0380 | 1.40% | MET |
| IfaceCall | JIT | 373.0 | 379.1 | 1.62% | 376.1 | 1.0001 | -1.61% | MET |
| IfaceCall | AOT | 347.4 | 346.6 | 0.23% | 336.5 | 0.9697 | -3.26% | MET |
| Iface | JIT | 372.4 | 379.5 | 1.89% | 372.6 | 0.9911 | -2.78% | MET |
| Iface | AOT | 507.6 | 512.5 | 0.96% | 503.2 | 0.9866 | -2.30% | MET |
| IfaceShell | JIT | 530.6 | 532.2 | 0.30% | 526.0 | 0.9898 | -1.32% | MET |
| IfaceShell | AOT | 826.9 | 823.2 | 0.45% | 809.7 | 0.9814 | -2.31% | MET |
| IfaceShellChurn | JIT | 987.9 | 1,000.4 | 1.26% | 989.9 | 0.9957 | -1.68% | MET |
| IfaceShellChurn | AOT | 1,391.8 | 1,378.8 | 0.94% | 1,403.5 | 1.0131 | 0.38% | MET |
| DeferPanic | JIT | 798.7 | 795.7 | 0.38% | 774.9 | 0.9720 | -3.17% | MET |
| DeferPanic | AOT | 539.1 | 555.8 | 3.05% | 540.7 | 0.9877 | -4.28% | MET |
| FieldView | JIT | 1,898.2 | 1,921.9 | 1.24% | 1,877.2 | 0.9828 | -2.96% | MET |
| FieldView | AOT | 2,492.9 | 2,500.7 | 0.31% | 2,456.7 | 0.9839 | -1.92% | MET |
| RefLower | JIT | 507.0 | 513.8 | 1.33% | 499.3 | 0.9783 | -3.51% | MET |
| RefLower | AOT | 637.5 | 653.5 | 2.48% | 630.5 | 0.9768 | -4.80% | MET |
| TlsHandshake | JIT | 1,215.9 | 1,204.1 | 0.98% | 1,202.1 | 0.9935 | -1.63% | MET |
| TlsHandshake | AOT | 1,684.6 | 1,695.8 | 0.66% | 1,675.6 | 0.9914 | -1.53% | MET |

AOT executable bytes (T3: twins at most +1% over the plain mean). The plain A/A pair is byte-identical in every row.

| Benchmark | plain | twins | twins / plain |
|---|---:|---:|---:|
| Channel | 129,352,704 | 137,325,568 | 1.0616 |
| DeferPanic | 129,424,384 | 137,396,736 | 1.0616 |
| Fib | 129,350,656 | 137,324,032 | 1.0616 |
| FieldView | 129,718,784 | 137,699,840 | 1.0615 |
| Iface | 129,644,544 | 137,625,088 | 1.0616 |
| IfaceCall | 129,631,232 | 137,612,288 | 1.0616 |
| IfaceShell | 129,499,136 | 137,480,704 | 1.0616 |
| IfaceShellChurn | 129,497,600 | 137,479,168 | 1.0616 |
| Map | 129,351,168 | 137,324,032 | 1.0616 |
| MatMul | 129,353,216 | 137,326,592 | 1.0616 |
| RefLower | 129,372,160 | 137,344,512 | 1.0616 |
| Sieve | 129,351,680 | 137,324,544 | 1.0616 |
| Sort | 130,000,896 | 138,147,328 | 1.0627 |
| Startup | 129,350,656 | 137,323,520 | 1.0616 |
| String | 129,351,680 | 137,325,568 | 1.0616 |
| StringMatch | 130,883,584 | 138,966,528 | 1.0618 |
| StringView | 129,351,680 | 137,325,056 | 1.0616 |
| TlsHandshake | 214,287,872 | 233,823,744 | 1.0912 |

Every row misses the size bar. The delta is a near-constant +7.97 MB, and +19.5 MB for TlsHandshake, which imports
more of the standard library.

Noise and record notes:
- Sieve's A/A band is 19.9% (JIT) and 30.8% (AOT), from a plainA outlier, so its MET carries no information. Map's
  band is about 6%. Every other band is at most 3.3%.
- The runner reconverts the suite in every arm. At that tip, the committed Perf goldens were 7 files behind the
  converter, and the runner rewrote docs/Performance.md from its template. All four arms measured the same
  reconversion. The files were restored after the battery.

### Why T3 AOT misses (measured, 2026-11-29)

**Size.** PerfStartup at ab72932491, one ILC publish per arm with the mstat and scan-graph dumps. Plain -> twins:
partial trim (the default publish, which T3 measured) 144.73 -> 152.99 MB (+8.26 MB, +5.7%); full trim 112.09 ->
118.20 MB (+6.12 MB, +5.5%).
- What the bytes are: +24.1k methods (+4.17 MB code), +5.7k types (+0.84 MB), +1.8 MB blobs. Twin async state
  machines are 15.0k methods (3.51 MB) and 4.2k types (0.67 MB). By package: go.runtime 2.02 MB, golib 1.17 MB,
  os 0.40 MB. A program that only uses fmt pays for runtime's, os's and poll's twins: the cost comes from the
  standard library's closure, not from the program.
- Why ILC keeps them, under partial trim: ILC runs `--defaultrooting`, and no `go.*` assembly is IsTrimmable, so every
  member is compiled, state machines included. That is the whole partial delta.
- Why ILC keeps them, under full trim: `[assembly: GoExtensionHost(typeof(<pkg>_package))]` carries
  DynamicallyAccessedMembers(Public|NonPublicMethods) on the package class, and twins are static methods of that
  class.
  2,451 of the 2,862 reflectable twin methods are kept through that attribute.
- A feature switch cannot reach either root. It removes branches inside method bodies; it does not unroot an
  assembly's members or an attribute's reflection reach.

**StringView: placement noise.** Reproduced over 21 alternating runs: plain 19.31 ms, twins 23.63 ms. `main.run`
holds the whole 20M-iteration loop. Its code is identical in both images: same length, same code hash in ILC's map,
and its callee is identical too. The twins' +8 MB moved it: the loop head lands at offset 45 of its 64-byte line in
plain and at 13 with twins. A 118-byte hot loop on Zen 3+ is sensitive to that, so any change in image size can
move this row either way. Not done: a third arm that shifts only the alignment, to prove the direction.

**Startup** is process wall time. The image is 8 MB larger, so page-in is the likely cost. That has not been probed.
It moves with the size fix.

### sqlite-cs (R, JIT, -Runs 21)

JIT medians: plainA 4.504 s, plainB 4.420 s, twins 4.519 s. A/A band 1.90%; twins over the plain mean 1.0127, which
is -0.63% beyond A/A. **T3 MET.** stdout identical across all three arms; GO2CS0017/18/21 = 0. 11,882 twin names
across 120 assemblies in the twins arm. AOT and AOT size: NOT MEASURED (P1's NewCallback AOT finding at the time,
then the owner's 2026-11-28 ruling).

### TypeScript-go-cs (R, JIT)

R's first 16c TypeScript leg read an 11% A/A band, too wide to score. R's one-window control resolved it: quiet box,
alternating arms, 1 warm-up plus 5 rounds, workstation GC, units-101, every stdout equal to native. .5 twins
97.275 s against .5 plain 96.999 s = +0.28%, spread about 2.5% per arm; twin names 11,616 against 15.
**T3 JIT MET.** AOT NOT MEASURED, by the owner's ruling.

## 16d: T4, T5, and the wake tail

**T4** (G's box, 4a56f17a3a, MnHttpClosure, GOMAXPROCS=12, `GO2CS_MN=1`, 5 runs per arm, peak OS threads):

| arm | runs | median | cut vs P | worst run |
|---|---|---:|---:|---:|
| P (stdlib plain) | 55 55 55 55 55 | 55 | | |
| S (the closure's list twinned) | 39 41 40 39 39 | 39 | 29.1% | 25.5% |
| T (`GoStdlibTwins=true`, row 17's flip) | 39 39 39 39 40 | 39 | 29.1% | 27.3% |

All 15 runs EQUAL to Go. **MET** on both twinned arms, worst run included. On the same tree the closure's
go.*.dll bytes read +11.5% twinned (88,102,912 against 78,984,192). That is consistent with T1, and is not a T1
reading.

**T5** (the 16c battery's opted arm: `GoStdlibTwins=true`, every program listed in `GoTwinsFor`, the twins targets
imported, `GO2CS_MN` unset). Same box, tree and plain arms as T3.

| Benchmark | leg | plain mean | A/A band | opted | opted / plain mean | beyond A/A | T5 (+5%) |
|---|---|---:|---:|---:|---:|---:|---|
| Startup | JIT | 511.9 | 1.23% | 517.5 | 1.0110 | -0.13% | MET |
| Startup | AOT | 160.8 | 0.93% | 171.0 | 1.0638 | 5.44% | MISSED |
| Fib | JIT | 98.3 | 1.32% | 96.3 | 0.9792 | -3.41% | MET |
| Fib | AOT | 175.6 | 0.51% | 174.6 | 0.9940 | -1.11% | MET |
| Sieve | JIT | 176.9 | 19.85% | 132.5 | 0.7492 | -44.93% | MET |
| Sieve | AOT | 181.6 | 30.77% | 129.5 | 0.7129 | -59.48% | MET |
| MatMul | JIT | 210.9 | 0.43% | 213.3 | 1.0111 | 0.69% | MET |
| MatMul | AOT | 210.9 | 0.57% | 209.3 | 0.9924 | -1.33% | MET |
| String | JIT | 312.1 | 2.98% | 312.8 | 1.0021 | -2.77% | MET |
| String | AOT | 1,260.0 | 0.71% | 1,255.5 | 0.9964 | -1.07% | MET |
| StringView | JIT | 22.4 | 0.45% | 22.4 | 0.9978 | -0.67% | MET |
| StringView | AOT | 19.1 | 1.57% | 23.9 | 1.2480 | 23.24% | MISSED |
| StringMatch | JIT | 723.0 | 3.32% | 677.8 | 0.9375 | -9.57% | MET |
| StringMatch | AOT | 1,187.5 | 1.35% | 1,244.3 | 1.0478 | 3.44% | MET |
| Map | JIT | 252.2 | 5.67% | 239.0 | 0.9478 | -10.89% | MET |
| Map | AOT | 339.6 | 6.21% | 287.6 | 0.8470 | -21.51% | MET |
| Sort | JIT | 255.2 | 0.35% | 252.8 | 0.9904 | -1.31% | MET |
| Sort | AOT | 277.5 | 1.33% | 268.8 | 0.9685 | -4.49% | MET |
| Channel | JIT | 84.1 | 1.66% | 83.1 | 0.9881 | -2.85% | MET |
| Channel | AOT | 103.8 | 2.41% | 96.0 | 0.9244 | -9.97% | MET |
| IfaceCall | JIT | 376.1 | 1.62% | 351.6 | 0.9350 | -8.12% | MET |
| IfaceCall | AOT | 347.0 | 0.23% | 335.0 | 0.9654 | -3.69% | MET |
| Iface | JIT | 375.9 | 1.89% | 367.7 | 0.9781 | -4.08% | MET |
| Iface | AOT | 510.1 | 0.96% | 501.8 | 0.9838 | -2.58% | MET |
| IfaceShell | JIT | 531.4 | 0.30% | 524.9 | 0.9878 | -1.52% | MET |
| IfaceShell | AOT | 825.0 | 0.45% | 810.6 | 0.9825 | -2.20% | MET |
| IfaceShellChurn | JIT | 994.1 | 1.26% | 991.1 | 0.9969 | -1.56% | MET |
| IfaceShellChurn | AOT | 1,385.3 | 0.94% | 1,365.5 | 0.9857 | -2.37% | MET |
| DeferPanic | JIT | 797.2 | 0.38% | 765.6 | 0.9604 | -4.34% | MET |
| DeferPanic | AOT | 547.5 | 3.05% | 536.5 | 0.9800 | -5.05% | MET |
| FieldView | JIT | 1,910.1 | 1.24% | 1,902.5 | 0.9960 | -1.64% | MET |
| FieldView | AOT | 2,496.8 | 0.31% | 2,456.9 | 0.9840 | -1.91% | MET |
| RefLower | JIT | 510.4 | 1.33% | 498.2 | 0.9761 | -3.72% | MET |
| RefLower | AOT | 645.5 | 2.48% | 635.1 | 0.9839 | -4.09% | MET |
| TlsHandshake | JIT | 1,210.0 | 0.98% | 1,198.4 | 0.9904 | -1.93% | MET |
| TlsHandshake | AOT | 1,690.2 | 0.66% | 1,675.0 | 0.9910 | -1.56% | MET |

Of the 18 programs, 6 had a twinned entry under the opted arm (Channel, Iface, IfaceCall, IfaceShell,
IfaceShellChurn, TlsHandshake: 2 twins each). The other 12 had no function that could park, so for them the opted
arm differs from T3's twins arm only by the opt-in build path. T5's two misses are the same rows as T3's, by about
the same amounts, so they have the same causes.

**The wake tail (REPORTED, not gated).** MnInvisible V4, Windows, 5 runs per arm, p99 medians: floor 20-23 ms;
program twinned 74-82 ms; standard library twinned as well 55-74 ms. p50 also rises, from 8 to 12-39 ms. This
matches the hosted win-x64 reads (45.7-81.2 ms). Linux is the bar of record, so this is a reading, not a miss.

## Row 14, read beside 16d (same tree)

PB-1 MET on d1 (total median 128 against 105-128, thread-blocks 0, peak OS threads 38-39 in every run). PB-4 MISSED
as written (+3.73 MB against +0.05-0.35 MB). The population moved, not the per-function cost: section 12 priced 63
refusals, this tree's plain arm refuses 2,677, and per twin the cost is about 1.2 KB, inside the band's implied cost.
SB-3 not tripped (+11.55% against +15%). PB-6 MET (15/15 EQUAL to Go). C1's row-14 kit read the bytes as 0 (a path
under the old build layout) and scored PB-1 relative to the wrong base. Both were fixed in the kit at bc514c2120.

## Lessons this row paid for

- **A threshold's baseline must be measured on the gate's own tree.** T4's "38-40" was a twinned reading from
  another tree (16a). Scored as written, the bar would have measured against the wrong number.
- **A kit that builds right before it times needs a second warm-up.** The first run after a fresh build was slow:
  158 s against 139 s on TypeScript-go-cs, and about 13.5 s against 2.2 s on the closure. One warm-up did not
  absorb it.
- **A 19 ms AOT micro-row can move 20% on code placement alone.** Before a timing miss on such a row is charged to a
  change, read the loop's offset in its cache line in both images.
- **"ILC drops unreachable twins" (section 4's T3 reasoning) was wrong for this pack.** Partial trim compiles every
  member of a non-trimmable assembly, and the extension-host attribute reflects over every method of the package
  class. Under both, no twin is unreachable.

<!-- Sources (G's box scratch, kept until the owner's size work closes): suite readings
C:\go2cs\scratch\mn2\r16d\suite\row16c-readings.md (runner output, arms' logs and status beside it); T4
r16d\t4-log.txt; wake r16d\wake-log.txt; row 14 r16d\row14\row14-scored-G.md; size scratch\mn2\size (mstat
reader, classifier, dgml); posts scratch\mn2\order\{post-16a,post-16d-t4,post-row14,t3t5-result,size-rootcause,
stringview-result}.txt. 16b readings on COORD's i7; sqlite-cs and TypeScript-go-cs readings on R's laptop. -->
