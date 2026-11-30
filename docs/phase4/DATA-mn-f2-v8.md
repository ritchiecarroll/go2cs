# DATA — M:N F2: compute steps past the thread ceiling (the V8 row), as measured

**R, 2026-11-30.** P3's F2 on row 13 (COORD, inbox/R/20261127T024027Z-COORD.md) asked whether re-armed injection,
which also answers long **compute** steps, can drive the scheduler to the fatal thread ceiling. The ask was to measure
first: "a V8 row with N goroutines x 50 ms, N above MAXTHREADS, expected to complete". COORD ordered the measurement
at the row 17 seat (inbox/R/20261130T082314Z-COORD.md, section 3). The ruling on the result is
inbox/R/20261130T191321Z-COORD.md: row 17 seats with a disclosure, and G sizes the fixes. This is a point-in-time
record, amended with dated blocks and never rewritten. Every prediction was written before its run. The appendix holds
them as written, each followed by its score. Raw readings are in [data/mn-f2-v8](data/mn-f2-v8/).

## 1. Setup

| item | value |
|---|---|
| tree | claude/g-row17-stdlib-twins-flip 0f5284ac67 (row 17, master 4e3850f0b8 merged), detached, plus the V8 row below, uncommitted |
| box | R-LAPTOP, Windows 11, 16 logical processors (P = GOMAXPROCS = 16), go1.26.11, .NET 10 |
| build | `GoTwinsFor=MnInvisible dotnet build -c Release`, the twinned build the behavioral runner's M:N mode makes |
| positive control | V1 under `GO2CS_MN=1` prints true on that build (the scheduler is on and the fixture's goroutines are multiplexed) |
| reading | `MN_INV_READING=1` (the row's own line) and `GO2CS_MN_READING=1` (the scheduler's READING line at exit) |

**The V8 row** ([v8-row.diff](data/mn-f2-v8/v8-row.diff), MnInvisible/main.go, `MN_INV_ONLY=V8` only and never in the
compared run):
1. `debug.SetMaxThreads(MAX)`. MAX comes from `MN_INV_V8_MAX`, default 2P = 32; 0 leaves the ceiling at 10000.
2. N goroutines (`MN_INV_V8_N`, default 2 x MAX) wait at a gate, which is their park point, so each has a twin.
3. Each computes for 50 ms once (`busy`, a wall-clock spin) and reports.
4. It prints "V8 compute goroutines past the thread ceiling completed: true". Go completes it, because compute needs Ps,
   not threads.

## 2. Result

**M:N off, the default, cannot reach the death.** Under `GO2CS_MN=1` the program dies as Go does past its ceiling:
"runtime: program exceeds N-thread limit", "fatal error: thread exhaustion", exit 2. It needs **both** opt-ins: M:N on,
and a ceiling the program set below the scheduler's carrier peak. Go completes every case.

| arm | MAX | N | runs | outcome | peak carriers | injections |
|---|---|---|---|---|---|---|
| Go | 32 | 64 | 3 | completes 3/3 | — | — |
| Go | 32, 20 | 256, 4096 | 4 | completes 4/4 | — | — |
| M:N off | 32 | 64 | 3 | completes 3/3 | — | 0 |
| M:N off | 32, 20 | 256, 4096 | 4 | completes 4/4 | — | 0 |
| M:N off | none (10000) | 12000 | 1 | completes | — | 0 |
| M:N on (re-arm) | 32 | 64 | 3 | completes 3/3 | 21, 22, 26 | 16, 16, 34 |
| M:N on (re-arm) | 32 | 256, 1024, 4096 | 7 | **dies 7/7** | 33 (= MAX+1) | 136-230 |
| M:N on (re-arm) | 20 | 256, 1024, 4096 | 6 | **dies 6/6** | 21 (= MAX+1) | 5-15 |
| M:N on (re-arm) | 64 | 4096 | 1 | **dies** | 65 | — |
| M:N on (re-arm) | 128 | 4096 | 1 | completes | 76 | 3797 |
| M:N on (re-arm) | none (10000) | 4096 | 1 | completes | 76 | 3954 |
| M:N on (re-arm) | none (10000) | 12000 | 1 | completes | 112 | 11645 |
| M:N on, `GO2CS_MN_REARM=0` | 32 | 64 | 3 | completes 3/3 | 22, 24, 27 | 18, 32, 33 |
| M:N on, `GO2CS_MN_REARM=0` | 32 | 256, 4096 | 2 | completes 2/2 | 32 | 179, 3662 |
| M:N on, `GO2CS_MN_REARM=0` | 20 | 256, 4096 | 2 | **dies 2/2** | 21 | 13, 6 |

Reading:
- Every death at MAX 20, 32 or 64 with N ≥ 256 ran to **MAX + 1 carriers**. With no ceiling set, the peak grows with
  N, slowly: 76 at N = 4096 and 112 at N = 12000, far under the default 10000. These sizes do not reach the default
  ceiling, and larger sizes were not run.
- `GO2CS_MN_REARM=0`, the rule before N5, caps the injected Ps at P, so the carriers cap at 2P = 32. It survives a
  ceiling of 32 and still dies at 20. Re-arm is what carries the peak past 2P as N grows; a ceiling under 2P is fatal
  under either rule.
- At N = 64 the first table row in the re-arm group reads 16-34 injections for a 4-round run. The peak stays under 32,
  which is why the prediction written for N = 64 missed (appendix).

The death, in full ([C-death-full.txt](data/mn-f2-v8/C-death-full.txt), MAX 32, N 256): the old ceiling line, Go's
two lines, then the goroutine report with exit 2.

**Amended 2026-11-30T21:11Z (R, on P3's read, inbox/COORD/20261130T210924Z-P3.md).** Two corrections, read against
the raw files:
- **13 of the 14 deaths carry a reading, not 14.** The table's seventh MAX-32 run is C-death-full.txt. That file
  ends with the goroutine report: it has no READING line and no exit line, as captured. Its "33" and "exit 2" are
  not in the raw files. The other 13 are: 12 in sweep-on.txt (6 at MAX 32, 6 at MAX 20, each peak = MAX + 1,
  each exit=2) and the MAX-64 run in E-sweep.txt. "Captured whole" above and in the README means the death text
  only.
- **The `GO2CS_MN_REARM=0` row at N = 64 is in run order** in BCD.txt: peaks and injections pair 27/32, 24/33,
  22/18. The table lists each column sorted on its own. The re-arm row above it is in run order.

## 3. Two vacuous passes, caught and discarded

Both are kept as raw files, because each reads exactly like a measurement.
1. **The fixture built without twins** ([BCD-plainbuild-VACUOUS.txt](data/mn-f2-v8/BCD-plainbuild-VACUOUS.txt)). M:N on
   and off both completed with 0 injections, and V1 under `GO2CS_MN=1` read **false**: the scheduler had nothing
   multiplexed. The fix was the twinned build in section 1.
2. **A go statement with a computed argument** ([BCD-lambda-VACUOUS.txt](data/mn-f2-v8/BCD-lambda-VACUOUS.txt)).
   - The first V8 row read `go computer(gate, 50*time.Millisecond, done)`.
   - The converter emits that as `goǃ((ᴛ1, ᴛ2) => computer(ᴛ1, 50 * time.Millisecond, ᴛ2), gate, done.AsSendOnly())`,
     a lambda with no twin.
   - So all 64 goroutines ran on their own OS threads: peak OS threads 97, steps 4-29, one step over 10 ms, 0
     injections, every run "completed".
   - The row now passes the duration as a variable, which emits `goǃ(computer, gate, step, done.AsSendOnly())`; the
     valid runs show 65 steps over 10 ms.

   **Observation, not measured further:** under M:N, a go statement whose arguments are not all plain values runs its
   goroutine unmultiplexed. FREEZE-mn-surface.md (the go-statement diagnostic bullet) promises a diagnostic naming such
   a site. Whether this build emitted one was not checked.

   **Amended 2026-11-30T21:11Z (R, on P3's read, inbox/COORD/20261130T210924Z-P3.md).** The observation above is too
   wide, and its open question had already been answered. G measured both at this tree before this record was
   committed (inbox/COORD/20261130T192226Z-G.md, section 2, cc R; I missed it):
   - GO2CS0015 **is** emitted at such a statement: "launches its goroutine plain (literal-shape)".
   - Only a **constant** argument that is neither a bare name nor a bare literal launches plain, e.g.
     `2*time.Millisecond`. G read `time.Second`, `-1` and `pkg.Const` as literal-shape too, by the rule, not built.
   - A variable, `d*2`, a field, an index, a call, a func literal, a bare literal and a named constant all launch
     the twin. So `go f(x.y)` is multiplexed.
   - The first V8 row's `50*time.Millisecond` is that literal-shape case, which is why it ran plain.
   G's count of literal-shape wrappers is 0 of 41 in the converted tree and 0 of 9 in Behavioral.

## 4. Options (G sizes them; not measured)

- (a) Do not re-arm injection for a step in pure compute (no park, no native call). Go preempts such a step and makes
  no thread for it; golib cannot preempt yet.
- (b) Keep re-arm, but cap the injected Ps a compute step earns, as `GO2CS_MN_REARM=0` caps them at P.

G ruled the fix post-.5 (COORD, inbox/R/20261130T194131Z-COORD.md). The V8 row is therefore not committed to the
fixture. Its source is [v8-row.diff](data/mn-f2-v8/v8-row.diff), the red row for that fix, with this table as its base.

## Appendix: the predictions as written, with their scores

[PREDICTIONS.md](data/mn-f2-v8/PREDICTIONS.md), written 2026-11-30T18:58Z before any run. The arm letters are the
file's; arm E ran with MAX = 0.

- A, Go completes 3/3: **MET** (3/3 at N = 64, and 4/4 at the sweep sizes).
- B, M:N off completes 3/3 and cannot reach the death: **MET**. All 11 M:N-off runs completed: 8 on the twinned build,
  and the 3 on the plain build in the first file of section 3, which stays valid for M:N off because that mode does
  not use twins.
- C, M:N on dies 3/3 at N = 64, MAX = 32: **MISSED.** It completed 3/3, peak 21-26. Four rounds of 50 ms give injection
  too little time. The mechanism it named holds from N = 256: 14 of 14 runs at MAX ≤ 64 died at MAX + 1 carriers. The
  falsifier I wrote ("C completing 3/3 means re-arm does not answer compute steps as feared") **fired at N = 64**. It is
  scored as fired against the prediction it was written for. Read at the size alone, it would have said the opposite
  of what the larger N showed.
- D, `GO2CS_MN_REARM=0` completes at MAX = 32: **MET** (3/3 at N = 64, and 2/2 at N = 256 and 4096, peak 32). The
  MAX = 20 runs were not predicted; they died 2/2.
- E, no ceiling set, N = 12000, completes on and off: **MET** (peak 112 on). Its stated low confidence stands: larger N
  was not run.
