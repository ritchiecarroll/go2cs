# CIMatrix — the on-demand OS matrix

> `.github/workflows/os-matrix.yml` runs go2cs's own instruments on GitHub-hosted runners, on
> demand, and as the stages [CI on master](#ci-on-master) calls. It reaches platforms the project's own test machines do not cover — **both macOS
> legs above all** — and gives Linux a second, independent host. It is **never a merge gate**: the
> project's own machines and their measured budgets stay authoritative, and nothing this workflow
> produces lands in the repository. Its timeouts are scaled from the budgets measured on the project's
> own machines ([Budgets](#budgets)).
<!-- Pre-2026-10-26 wording: "It reaches platforms the fleet does not own ... and gives the Linux lane a second,
     independent host ... the fleet's machines and their measured budgets stay authoritative". The census-first
     pattern is the F-series of [`PLAN-linux-operation.md`](PLAN-linux-operation.md) (an internal record; its
     visible link was removed under the 2026-10-26 owner ruling OQ-1 on fleet language in visitor pages). -->
<!-- 2026-11-09 (audit F147, F148): the visible links to `.claude/rules/corpus.md` (corpus mechanics, GoTargetOS
     flavors) and `.claude/rules/harness-gates.md` (the budget table the timeouts are scaled from) were removed under
     OQ-1, with the sentence on the census-first pattern. -->

## The three fits

**1. The darwin census — the one thing nothing else can do.** Layout L3 emits a `darwin/` folder
for every platform-varying package, and `-p:GoTargetOS=darwin` selects it, so the flavor *exists*
in the corpus. Nothing else builds it **on Apple hardware** — and there are two of those, arm64 and
x64, which are different compilations of the same flavor. A darwin dispatch fans out to both, and
both compile clean. **Compile is the milestone, operational is later**, so the census is the
deliverable whether or not it is green.
<!-- Pre-2026-10-26 wording: "This is the Phase-3 doctrine applied to a platform". -->

**2. The native-Linux control.** A Linux reading taken under WSL shares its machine with a Windows
host. A hosted `ubuntu-latest` is a second Linux with a different kernel, a different
filesystem and no Windows host underneath it. A finding that reproduces on both is a property of
the platform; a finding that reproduces on only one is a property of the topology. That
distinction is worth a dispatch before Linux work is planned around it.

**3. Sweep-shard overflow.** The validated sweep is the project's longest-running check, and moving
the corpus to a new Go release multiplies it. When every machine is committed, a shard can run here
instead of waiting — filtered, one dispatch per shard, results read from the artifacts.
<!-- Pre-2026-10-26 wording: "**3. Hop-shard overflow.** The validated sweep is the fleet's long pole, and a corpus
     hop multiplies it." -->

## The one schedule — the darwin regression guard

**`goos=darwin stage=census` runs daily at 04:41 UTC, and nothing else does.** It is still not a
merge gate: no push trigger, no pull_request trigger, and no other flavor or stage on a timer. It is
a regression guard whose conclusion is read each morning.
<!-- Pre-2026-10-26 wording: "whose conclusion is read on the morning board". -->

**Why darwin and only darwin.** windows and linux are each compiled by standing gates on the project's
own machines, so a mechanical break in either surfaces the day it lands. **Nothing else compiles the
darwin flavor.** Without a schedule, a darwin-only break goes unnoticed until the next dispatch, however
long that is. A darwin census dispatch took about 10 to 17 minutes on the hosted `macos-15` and
`macos-15-intel` runners in September 2026.
<!-- The runner minutes: docs/phase4/DESIGN-darwin-run-layer.md section 6.1 (2026-09-02), "~10-17 minutes per round
     trip"; the runners: .github/workflows/os-matrix.yml, the darwin targets. -->
<!-- The dated instance (pre-2026-10-26 visible text): "On 2026-09-02 a one-line CS0266 — `var` inferring
     `StandardBox<T>` where the base `ж<T>` was needed, left in `os/darwin/dir_darwin_impl.cs` by the box-kind
     split's 754-site emitter flip (`36b7e9d96`) — was found **seven days** after it landed, by the first darwin
     dispatch since, on both mac legs byte-identically." -->

**A scheduled event carries no inputs**, so the `plan` job resolves the effective
goos/stage/filter/dotnet once — `schedule` takes the fixed darwin/census pair, a dispatch takes its
own inputs unchanged — and every consumer downstream reads `needs.plan.outputs.*` rather than
`inputs.*`. The resolution is positive-controlled in all four arms, negative control included (with
the schedule branch neutered, a schedule event falls to `linux`, not `darwin` — so the `darwin` in
the live arm is the branch firing and not a default agreeing by luck).

**Reading a red scheduled census:** it is a regression attributable to that day's merges, not a
newly discovered wall. darwin compiles clean on both architectures. Root it against the day's merges.
<!-- darwin has compiled clean since 2026-08-23 (census run 32649840220, zero errors on both architectures). -->
<!-- Pre-2026-10-26 wording: "attributable to that day's trains ... exactly as the CS0266 above was rooted". -->

## CI on master

`.github/workflows/ci-master.yml` is the automatic check on `master`, the branch every change lands on. Every job
calls a stage of this workflow (`workflow_call`), so it runs with exactly the same toolchain pins and steps.

| Event | Jobs (each on `linux` and `windows`) | Runner minutes |
|:--|:--|:--|
| `push` to `master`, `pull_request` into `master` | `go-test`, `golib-tests` (Release, with `GOROOT` exported), `gen-tests` | about 78: `golib-tests` 12 and 17, `gen-tests` 1 and 2 (measured), `go-test` about 15 and 25 (provisional), and the plan jobs |
| nightly, 03:17 UTC | `behavioral-full`, default mode; and `behavioral-smoke` over 81 projects (`Mn`, `Select`, `Channel`, `GoCall`, `Defer`) in M:N mode | about 330: `behavioral-full` in four shards a leg, about 110 linux and 200 windows (about 36 and 54 minutes of wall); the M:N subset about 6 per leg (measured) <!-- G, 2026-12-13: the serial leg's median job over the green legs of 12-11..12-13 was 90 min (linux, 44 legs) and 177 (windows, 42 legs); sharding adds three cold starts a leg (setup plus the cold slice's premium, about 6 min each). The 135 this row said before was measured 2026-11-22, on a smaller corpus. -->

A newer push to the same ref cancels an older run; the nightly is never cancelled by a push. Other branches are not
triggered: they use this workflow on demand. A run called this way reports `workflow_call` as its event in the plan
job, so a nightly call is never mistaken for this workflow's own darwin schedule. `golib-tests` exports `GOROOT`, spelled
as `go env GOROOT` prints it, on every leg, so the tests that read a Go tree run instead of reading Inconclusive.

## How to trigger

Actions → **OS matrix (on demand)** → *Run workflow*. Or from the CLI:

```
gh workflow run os-matrix.yml -f goos=darwin -f stage=census
gh workflow run os-matrix.yml -f goos=linux  -f stage=sweep-shard -f filter=compress/flate
```

| Input | Values | Meaning |
|:--|:--|:--|
| `goos` | `windows` · `linux` · `darwin` | The corpus flavor to bind. Each maps to a runner + RID pair; **`darwin` fans out to BOTH mac runners** (arm64 and x64) in one dispatch. |
| `stage` | `census` · `behavioral-smoke` · `behavioral-full` · `behavioral-stderr` · `sweep-shard` · `release-smoke` · `aot-smoke` · `nugetgo-behavior` · `nugetgo-repack` · `golib-tests` · `gen-tests` · `csharp-consumer` · `solution-build` · `stack-probe` · `converter-cgo` · `cgo-e2e` · `cgo-nuget-e2e` · `go-test` · `reconvert-footprint` · `tests-cnr` · `mn-platform` · `behavioral-trim` · `go-test-programs` | What to run. One stage per dispatch. `behavioral-full` runs the whole behavioral enumeration in slices, one shard job per slice, read back by one `behavioral-full verdict` job; `behavioral-stderr` runs named projects directly and keeps their whole stderr; `golib-tests` builds and runs `src/tests/GolibTests` for the GOOS on each of its runners, with `filter` as an MSTest `--filter` expression (blank runs the whole suite), and annotates each test's outcome by name. It exports `GOROOT` as `go env GOROOT` prints it, so the tests that read a Go tree run. On a whole-suite run, the tests it reports skipped (`NotExecuted`, an `Assert.Inconclusive`) must be exactly those `src/tests/GolibTests/ExpectedSkips/<rid>.txt` lists by name: a newly skipped test, a listed test that ran, or a runner with no manifest fails the leg by name. A manifest line that starts with `?` is a MAY-SKIP entry, for a test that decides its own skip from a measurement near its floor on that runner: either outcome passes, but a manifest with more than one, an entry whose reason does not start `MAY SKIP:`, or an entry for a test that did not run fails the leg by name. A whole-suite run also builds and runs `src/tests/ChannelTests`, golib's channel suite, in its own step. `solution-build` runs `dotnet build src/go2cs.slnx`, every member of the converter-dev workspace, for the GOOS on each of its runners, with `filter` as the configuration (`Release`, the blank default, or `Debug`); it names the distinct errors by code and by project, and refuses to run where `$(USERPROFILE)/go2cs` exists, since a member that fell back to that deployed tree would pass against it. Off windows it leaves out each behavioral project whose `[GoPlatformExclusive(...)]` does not name the leg's GOOS (the windows-native projects compile Win32 syscall surface no other GOOS has), builds a copy of the solution without them, and names each one; the windows leg builds the whole solution. `stack-probe` is an opt-in diagnostic that never banks: it sweeps ONE row with `run-validated-sweep.ps1 -TestFilter` while `.github/stack-probe.ps1` takes `dotnet-stack` reports of that row's converted test host at fixed offsets (`filter` options below). It first proves the instrument on a deliberately hung program, and fails as blind if the planted frame is missing. `converter-cgo` is opt-in: it runs the converter's `go test` in `src/go2cs` on each runner, where a C compiler lets `go list` run cmd/cgo, with `filter` as a `go test -run` regular expression (blank selects the cgo tests), and opens its summary with the compiler `go env CC` names. It is the only hosted stage that gives the converter's compiler-gated cgo tests a compiler, including cgo Phase 1's exit gate. `go-test` runs the converter's whole suite, `go test ./...` in `src/go2cs`, with the pinned Go (`GOTOOLCHAIN=local`) and the leg's .NET SDK, and lists each package's verdict and every failing test in its summary. `filter` may end `;cc=zig` or `;cc=llvm-mingw` (windows only), with an optional `;sha=HEX`: the leg then downloads that pinned toolchain, refuses it unless its sha256 is the pin's (or `sha=`'s, which exists to show the refusal), and only then hands it to go as `CC`. `reconvert-footprint` measures a converter change's corpus footprint on the GOOS, one leg per GOOS (darwin runs on osx-arm64 alone, since the emission is the same bytes on either mac): two `-stdlib -comments -platforms <goos>/amd64` reconverts, by the converter built at `base=` and by the one built at `changed=`, each into its own root seeded from `base`'s `src/core`, `src/version.props` and `docs/validation`, run one after the other and diffed against each other. Its artifact holds the whole diff, a numstat, a per-directory table, the `GoPositionMap` line count and both conversion logs. A non-empty footprint is the reading, not a failure: the step fails only when a conversion exits non-zero, either arm holds an unresolved lift marker, either arm rewrote a `[module: GoManualConversion]` file, or the diff has a line the script cannot attribute (`.github/reconvert-footprint.ps1`). `tests-cnr` is the `-tests` twin of `check-no-regression.ps1`, on goos `windows` only (one leg): `src/tests/Behavioral/check-tests-no-regression.ps1` re-converts every validated row's Go tests (`-tests -test-action convert -platforms windows/amd64`) with this tree's converter into a scratch root seeded by `git archive`, one row at a time, and fails on any difference from the committed `-tests` emission: a content diff, a file emitted but not tracked, a tracked file no longer emitted, or a convert that did not fully regenerate its row. Each failure line names the row, the file and the first differing line, and the list is the artifact's `tests-cnr-report.txt`. A production file the convert rewrites is reported on its own line and does not fail it (that is CNR's verdict). `filter` is a comma-separated row list, a diagnostic that is not the gate. Every row's committed emission is windows/amd64, and a convert takes `-platforms`, so another GOOS would read the same bytes, and the plan refuses one by name. `mn-platform` is the M:N platform read, one leg per GOOS (darwin on osx-arm64): `src/tools/mnspike2/run-q1-kit.sh` builds the Q1 kit's programs with twins, plain and with the old interface switch pair and compares each twin run with its plain run, then `run-mn-closure.sh` converts `MnHttpClosure`, builds it with twins and compares its runs under `GO2CS_MN=1` with `go run` on the runner. `filter` is extra MSBuild properties for the closure build (`-p:Name=value`, separated by spaces): the standard library under the program is twinned by default, and a dispatch that wants it plain sets `GoStdlibTwins` false there, since no tracked file may turn it off (repoguard `TestStdlibTwinsDefaultOn`). Each script prints `READING` lines (the closure's carry the scheduler's peak OS threads); the step fails when either script reads FAILURE. Every run has a deadline of the scripts' own (`run-deadline.sh`, `Q1_TIMEOUT`, 300 s, on every OS): a run still alive there has its managed stacks taken with a pinned `dotnet-stack` into the artifact, is killed, and reads `HUNG`, which fails the script. |
| `filter` | free text, optional | The shard. Comma-separated **exact** roster package names for `sweep-shard` (each swept with `-Exact`, and a name not on the roster refuses the run), a project-name substring for `behavioral-smoke`, comma-separated project names for `behavioral-stderr`, and the trim for `behavioral-trim`: `full` (blank), `go-only` or `all`, with `;part=N,N` for some of its parts. `behavioral-full` ignores it. Blank takes the stage's documented default. |
| `dotnet` | `10.0.x` · `10.0.402` | The SDK channel for `setup-dotnet`. Blank takes `10.0.x`. |
| `run_timeout` | 1-1800, optional | The behavioral stages' per-program run budget in seconds (`GO2CS_RUN_TIMEOUT`). Blank takes 120. |
| `published_version` | a four-part go.* version, optional | `release-smoke` only. Blank packs this tree and consumes that pack (the pre-publish gate). Set, the pack is skipped and every leg restores that version from nuget.org (the post-publish smoke). |
| `consumer_ref` | a tag or branch name, optional | `release-smoke` only. The ref whose `src/tests/CSharpConsumer` arm H builds unchanged. Blank takes the newest `nuget-<version>` release tag below the version under test. Set, it is the exception path and needs `consumer_override`. |
| `consumer_override` | `floor=<a.b.c.d>;news=<path>`, optional | `release-smoke` only, with `consumer_ref`: the break the override is for. Arm H checks it against the tree and its verdict reads `OVERRIDE`. |
| `nugetgo_module` | `MODULE@VERSION` | `nugetgo-behavior` and `nugetgo-repack` only, and required there. Its sample program and mappings row must exist at `src/tests/ModuleBehavior/MODULE@VERSION/` on the dispatched ref. |
| `nugetgo_package` | a NuGet package version | `nugetgo-behavior` only, and required there: the rehearsal package every row runs (e.g. `1.1.0-int.1`). |
| `nugetgo_feed` | a NuGet v3 feed URL, or `git:REF:FOLDER`, optional | `nugetgo-behavior` only. Blank takes int.nugettest.org, where module releases are rehearsed. `git:REF:FOLDER` is a folder of nupkgs in this repository at a branch or commit, for a package no gallery serves: the plan resolves REF to one commit, and each leg extracts the folder and passes it to the row as a local folder feed. The go.* closure still restores from nuget.org. |
| `nugetgo_feed_sha256` | 64 hex digits | `nugetgo-behavior` with a `git:` feed only, and required there: the SHA-256 of the package's nupkg in that folder. Each leg refuses a nupkg that hashes otherwise. Refused with a gallery feed. |
| `aot_bound_minutes` | 1-340, optional | `aot-smoke` only: the AOT step's own limit. Blank takes 330 (5 h 30 m). An expired bound reads NOT MEASURED (timeout) on osx-x64 and fails the leg on linux-x64 and win-x64. A small value makes the bound fire on purpose. |
| `arch` | `x64` · `arm64` · `both` | `goos` `linux` and `windows`. **On `windows`**, `x64`, the default, is the `windows-latest` leg (`win-x64`), `arm64` runs the `windows-11-arm` leg (`win-arm64`) instead, and `both` runs the two. The packages ship no windows/arm64 build: a program there runs the Windows one, converted for windows/amd64, in an arm64 .NET process. So the leg binds no `GoTargetArch`, builds that same corpus, and compares it with Go for windows/arm64 on the same machine; `sweep-shard` passes `-TestOracleGoarch arm64` for it, and puts the pinned arm64 `llvm-mingw` first on `PATH`, since the image's own `gcc` builds for x64 alone. The stages are `golib-tests`, `behavioral-smoke`, `behavioral-full`, `behavioral-stderr`, `sweep-shard` and `release-smoke`; another is refused by name. `release-smoke` with `arm64` packs the tree and reads `win-arm64` alone, and with `both` adds it to the five shipped RIDs. **On `linux`**, `x64`, the default, is the `ubuntu-latest` leg (`linux-x64`) every linux dispatch runs; a dispatch that omits the input, and the schedule, derive the same matrix as before the input existed. `arm64` runs the `ubuntu-24.04-arm` leg (`linux-arm64`) instead, and `both` runs the two. The plan gives the arm leg `arch: arm64`, which the leg binds as `GoTargetArch` beside `GoTargetOS`, so it builds the linux/arm64 flavour. Every stage that builds the corpus runs there, the behavioral stages included. `reconvert-footprint` takes the input as the TARGET arch: `arm64` measures the linux/arm64 emission on the arm leg and `both` measures linux/amd64 and linux/arm64, one leg each.<!-- Until 2026-12-22 (P5): the behavioral stages and stack-probe were refused on the arm leg by name; the linux hand-owned runtime files they waited for have been arm64's since batch 285, 2026-11-11. --> `release-smoke`, `aot-smoke` and `nugetgo-behavior` refuse the input: they already run every shipped RID, linux-arm64 included. (A tree with no `linux-arm64/` folder under `src/core` runs the arm leg as a **calibration**: it builds the linux/amd64 flavour, runs `census` and `golib-tests` only, says `calibration: YES` in its environment report, and banks nothing.) Every leg that builds the corpus opens with a **flavour probe** (`.github/flavour-probe.ps1`). It reads which `zgoarch_<GOARCH>.cs` `internal/goarch` compiles, and fails the leg when that is not the arch the plan gave it (amd64 when it gave none): an unbound arm leg compiles amd64 and stops there. Before it builds, the `pack` job runs `.github/pack-flavour-guard.ps1`: it reads push-nuget's GOOS/GOARCH pair map, refuses the pack unless linux-arm64 packs at linux/arm64 and every other RID at amd64, and runs the same probe for each pair with the `-p:GoTargetOS` and `-p:GoTargetArch` the pack passes.<!-- 2026-11-23 .5 docs pass (P1), UX-7: process term moved out of visible text: "(seat S6)", DESIGN-linux-arm64-flavour.md seat S6. --> **darwin needs no input:** once `src/core` holds a `darwin-arm64/` folder, the plan gives the `osx-arm64` leg `arch: arm64` on every stage the flavour probe reads, so it builds the darwin/arm64 flavour that `src/_paths.ps1` gives its instruments on Apple silicon; `osx-x64` stays darwin/amd64. The probe's skip list (`release-smoke`, `aot-smoke`, `nugetgo-behavior` and `cgo-nuget-e2e`, which consume packed bytes, and `reconvert-footprint`, whose darwin target stays darwin/amd64) is the list the plan leaves unbound, and repoguard's `TestProbedStagesBindTheArchPathsGives` holds the two equal. `sweep-shard` and `stack-probe` rows still convert at darwin/amd64 until the bank re-reads them (`-Platforms`, `Resolve-SweepPlatforms` in `src/_roster.ps1`). Its budgets take the mac legs' 1.5x until its own runs replace them. |
| `filter` options | `;key=value` pairs after the stage's own filter, no `;` inside a value | The dispatch form's input count is guarded (`Test-NugetgoBehaviorProof.ps1`), so the two diagnostic stages take their options here, parsed and checked by the plan job. `golib-tests`: `;jit=PATTERN`, a `DOTNET_JitDisasm` pattern; with tiering off, the JIT's listing of each matching method is printed to the job log (e.g. `FullyQualifiedName~P256FieldDifferential;jit=p256Mul p384Mul`). `behavioral-smoke`: `;mn=1` runs the filtered programs in M:N mode (`BehavioralRunner --mn`: every program on the scheduler, and every selected project and its sub-libraries built with generated twins); blank or `;mn=0` is default mode. `stack-probe`: `ROW;test=REGEX[;at=S,S]` -- `test` is required and passed as `-TestFilter`, which filters both sides of the compare; `at` is when to dump the test host, in seconds from when it starts (default `120,870`; the per-test deadline is 900 s). `sweep-shard`, on goos `darwin` only: `ROWS;dns=IP[,IP]` sets the job's DNS servers on every enabled network service before the sweep (an opt-in for `net`'s `TestLookupNoSuchHost` NXDOMAIN keys, which the hosted mac resolver answers late), flushes the caches, logs the effective resolver, and times NXDOMAIN for `invalid.invalid` through Go's resolvers before and after as `DNSPROBE` lines. `sweep-shard`, any goos: `ROWS;timeout=Nm` is the sweep's `-TestTimeout` in whole minutes, 1-180 (blank takes `45m`); the script's per-row `$longTimeouts` floors still win over a smaller value. It exists for a row whose own test sizes a wait from its deadline: `internal/poll`'s `TestSplicePipePool` waits 0.9 x the deadline, so at `45m` it outlasts the row's 30m per-test floor and is cut before its disclosed failure prints.<!-- 2026-11-23 .5 docs pass (P1), UX-7: process term moved out of visible text: "(COORD R4, 2026-11-12)". --> `reconvert-footprint`: `;base=SHA;changed=SHA`, both required and both full 40-digit SHAs, with nothing before the first `;`; a short SHA is refused, because the reading names the commits it measured. `base` equal to `changed` is the determinism control and must read 0 files. An unknown or repeated key, an empty value, or an option on any other stage fails the plan by name. |

There is no `all` value: one dispatch per flavor keeps each leg's artifacts, budget and verdict
separate, which is what makes a wall readable. Dispatching all three is three cheap clicks.

<!-- Pre-2026-10-26 wording said "lane" for "host" throughout this paragraph (a restricted-egress cloud session). -->
<!-- 2026-11-09 (audit F155): the paragraph the comment above refers to, on dispatching from a restricted-egress host,
     was removed. -->

The Go toolchain is **derived, never written here** — the workflow reads `<GoStdLibVersion>` out of
`src/version.props` and hands that exact release to `setup-go`. Both the converter and the sweep
refuse a toolchain whose release differs from that pin (such a run is NOT MEASURED, never a
verdict), so a hardcoded version in CI could only duplicate the pin or silently contradict it.

## The stages

### `census` — compile the corpus flavor and bucket the wall

Builds `src/go2cs-stdlib.slnx` at `-c Debug -m --no-incremental -p:GoTargetOS=<goos>
-p:UseSharedCompilation=false -clp:ErrorsOnly`. `--no-incremental` is not optional for a
target-changing pass: what differs between flavors is the `<Compile>` **item set**, not any source
timestamp, so an incremental build validates the other target's assemblies.

It then reports the census the way the repository measures one — **packages-compiling first**:
projects under `src/core`, assemblies actually produced (each project's own
`bin/Debug/<TargetFramework>/<AssemblyName>.dll` — the probe **derives** that folder rather than
spelling it, so a target-framework change cannot make it report zero on a green build), diagnostics bucketed
by code (raw and distinct), the same buckets by project, and the first distinct errors inline.
Everything lands in the job summary and in the artifact. Raw error count is deliberately *not* the
headline: fixing a file-inclusion defect raises it by surfacing what was hiding behind the failure.

### `behavioral-smoke` — prove the harness runs on the runner

Builds the converter explicitly (`go build` in `src/go2cs`) and then runs a filtered
`run-behavioral.ps1` pass over a small pure-compute family — the `Defer` projects by default:
defer/panic/recover ordering printed through `fmt`, with no clock, filesystem or socket in them, so
a failure indicts the harness or the corpus flavor rather than platform semantics.

`filter` is a project-name substring or `a|b|c` alternatives; a filter that selects no project fails by name.
The run is in default mode unless `filter` ends `;mn=1`, which passes `BehavioralRunner --mn`. The runner then
sets `GO2CS_MN=1` and the exact `GoTwinsFor` list itself, and prints its mode; a default run clears any inherited
`GO2CS_MN` or `GoTwinsFor` and says so. `MnMixedStorm;mn=1` also runs the storm directly at three sizes beside Go's
build: each run has a deadline (`MN_DIRECT_DEADLINE_S`, 180 s), and a run past it (named `HANG`), a non-zero exit,
or an output differing from Go's fails the step by name, after every arm has printed its reading.

The explicit converter build is there on purpose. A hosted runner has no `go2cs` binary at all, and
every harness rebuild predicate keys on a converter `*.go` being newer than the binary — which a
toolchain change never touches. Building it as its own step also separates a Go-toolchain failure
from a harness failure in the log.

### `sweep-shard` — a filtered validated sweep against `go test`

Runs `run-validated-sweep.ps1 -Filter <name> -Exact` under `pwsh` once for each roster package
named in the filter, with `setup-go` supplying the
`go test -json` baseline toolchain the comparison needs. `container/heap` is the default filter, a small,
quick row, and the right answer to "does a sweep run here at all".
Per-row evidence (each swept package's comparison record and results files) is collected into the
artifact under `rows/`, alongside the full log and a post-sweep `git status` of `src/core`.

Keep shards small. The sweep's own per-package deadline floors reach into the hours, and the job
budget is a ceiling, not an allowance.

### `release-smoke` — consume a rehearsal feed the way a user does

The release's own pack, rehearsed, then consumed on the chosen flavor's legs. A `pack` job on
`windows-latest` runs `push-nuget.ps1 -VersionSuffix ci.<run id>` under Windows PowerShell — pack-only by
the script's own contract (no bump, no tag, nothing under `docs/validation`, no push) — and packs every package
as a prerelease of the release the tree would publish next, `<GoStdLibVersion>.<GoBuildNumber + 1>-ci.<run id>`
(`GoBuildNumber` is the last-published build; `go.lib.targets` reads a prerelease as its release, so a pack
labelled with the published build fails every consumer's `GO2CS3002` once `<GoBreakFloor>` names the release in
development, and the pack's own "Pack floor" check refuses it). It uploads the
merged packages as the `release-smoke-feed` artifact. It is the only Release-configuration build of the
darwin flavor anywhere. The stage fans out to ALL FIVE shipped RIDs (win-x64, linux-x64, linux-arm64, osx-arm64, osx-x64) from that
one pack, whatever `goos` says (`goos` `windows` with `arch` adds or selects `win-arm64`, which runs the Windows build). Each leg then runs `src/tests/PackageTests/release-smoke.ps1` against the feed,
every arm restoring into a fresh cache with `go.*` mapped to the feed alone:

- **A** the RID-selected compile asset gate (`RidCompileAsset`): rid-less, `-r`, publish, and its control;
- **B** a small generated stdlib program converted with `-recurse=nuget`, its stdout compared with `go run`
  (it prints `runtime.GOOS`, so a wrong-flavor load is a visible mismatch, and it calls every `sort` form, so a
  self-recursive converted body fails the release as a named stack overflow; its `BuildTag =`
  line fails it when the converter's default tags and the baseline's `go run -tags safe,purego,noasm` disagree);
- **C** `Behavioral/StatLayoutTruth`, converted and compared the same way;
- **D** the README walkthrough (`fatih/color`), compared the same way — it **gates on every leg**, darwin
  included, since `x/sys/unix` reaches libc on a Mac.
  <!-- Pre-2026-10-26 wording: "darwin joined windows and linux once darwin-xsys-libc (TRAIN O) made `x/sys/unix`
       reach libc on a Mac." -->
- **E** `PublishSymbols`: the dependency symbol files survive a second single-file publish (the guard) and the target
  leaves a Native AOT publish untouched (the AOT control), against the same feed. **Measured, never gating** until it
  has read green on two separate merges to master; every `go.lib` before the symbols target fails the guard.
  <!-- Pre-2026-10-26 wording: "until it has read green on two trains" (a train is one batch of branches landed on
       master together). -->
- **F** `PackageSymbols`: the packages' OWN symbol files reach a consumer -- a std frame prints its Go file:line on
  `dotnet run`, on a first and a second unchanged single-file publish and on a framework-dependent publish, the off
  switch prints `none`. It gates on every leg since 2026-12-27 for a folder feed and for a published version above
  1.26.12.1. A published version at or below that is measured: its platform-split packages have no symbol file beside the
  assembly that runs, and every release before the one that ships symbols fails RUN, PUBLISH and FDD. Its Native AOT
  run is the `aot-smoke` stage below, not an arm here.
- **G** a consumer of `runtime/coverage` and `runtime/debug`, converted and compared the same way, then the assembly
  NuGet hands this RID for `go.internal.coverage.decodemeta` and `go.runtime.debug` (`runtimes/<rid>/` when the
  package carries one, else `lib/`) read for the OS's syscall buffer type. It must not name the other OS's type
  (`WSABuf` off Windows, `Iovec` on it), and a `runtimes/<rid>/` twin must name this OS's type; an assembly that
  names neither is platform-neutral and passes. The consumer loads decodemeta at init, so a build for the wrong OS
  fails the run at startup (`TypeLoadException`), and the assembly check names the cause. It gates.
- **H** source compatibility ([What go2cs promises](PublicSurface.md)): the previous release's
  `src/tests/CSharpConsumer`, read from git and built **unchanged** against the feed. The ref is the newest
  `nuget-<version>` release tag below the version under test (for `1.26.11.1-ci.N`, the newest tag below
  `1.26.11.1`), or `consumer_ref` when set. The modules it calls are converted with this tree's converter against
  the feed, at the versions that ref's `run-csharp-consumer.ps1` pins, and the program must print that runner's own
  `checks: <N> ok, 0 failed`. A name that program uses, removed or renamed without the deprecation path, fails the
  build here, by the compiler's error line. The leg prints the ref it used. It gates. The ref is fetched without
  changing the checkout's depth (`SourceCompat/ConsumerRef.ps1`; its self-test is `test-consumer-ref.ps1`).
  **The exception path**: a release that breaks by design turns this red on purpose. `consumer_ref` then names an
  updated consumer and `consumer_override` must cite the break, `floor=<a.b.c.d>;news=<path>`: the tree's
  `GoBreakFloor`, above the previous release, and release notes holding its "Upgrading from <previous release>" entry.
  Either untrue fails the arm by name; with both true the verdict line reads `OVERRIDE`.
- **X** on the two Linux legs, `XSysCpuStart` and `XSysNoErrorCalls`: the start of `golang.org/x/sys/cpu`, and the
  functions of `golang.org/x/sys/unix` that return no error, converted and compared the same way;
- **L** `go.lib` carries golib's `NOTICE`: the `go.lib` arm B restored holds `NOTICE` at its root, identical (line endings
  normalized) to `src/core/golib/NOTICE`, which reproduces Go's notice, conditions and disclaimer for the parts of
  golib derived from Go, as BSD-3 clause 2 asks of a binary package. `golib.csproj` packs the file only when it exists,
  so a pack that loses it is otherwise silent. It gates for a folder feed and for a `published_version` above
  1.26.11.1; at or below 1.26.11.1 it is measured only (those releases shipped without the file).
- **T** the twin opt-in reaches a program converted OUTSIDE the repository ([Async twins](AsyncTwins.md)):
  `PackageTests/TwinOptIn`, a goroutine program that imports nothing, converted three ways — `-recurse=nuget`
  against the feed, `-recurse` against this tree's `src`, and `-recurse` against a `deploy-core.ps1` root staged in
  the arm's work directory — each built without and with `GoTwinsFor` naming it. The build without carries no twin,
  the build with carries twins (names ending `ꞏtwin` in the program assembly), and the twinned program run with
  `GO2CS_MN=1` writes what `go run` writes. It gates, except the NuGet mode against a published `published_version`
  feed (measured there: a release before .5 has no twins). The deployed mode is also the standing deploy-and-build
  check (`deploy-core.ps1` had no CI step before it).
  <!-- 2026-11-25 (R, COORD 20261125T182108Z and 191726Z): GoTwinsFor lived only in src/Directory.Build.targets, so a
       program converted outside the repository built without twins in all three modes; and deploy-core.ps1 did not
       stage go2cs/fieldAccessCollisions.txt, so a deployed go2cs-gen failed CS1566 from 810b9bb208 (2026-10-17). -->

A leg is green when arms A-D, G, H and L pass. Dispatch it at the tree that ships, before every release:
it is what proves the packages carry what that tree's converter emits on every OS (a converter that emits
a runtime API the packages lack fails here). The pack job's budget is its own
(240 min; measured 38-53 min).

**The cgo job, `release-smoke cgo`**, one per shipped RID, runs beside `pack` and the legs on every `release-smoke`;
no input turns it on or off. A `-cgo` conversion is one package and builds against a go2cs clone, never the `go.*`
packages, so the job reads the tree the release is cut from, not the feed. Go builds cgo Phase 3's end-to-end program
with the runner's C compiler (gcc, clang on macOS) and the probe library (`.github/cgo-probe.ps1`, cgo-e2e's own
build), go2cs converts, builds and runs it, and every arm is read both ways: `TestCgoPhase3ProgramRunsAsGoDoes`,
cgo-e2e's own test, through `.github/release-smoke-cgo.ps1`. It is green only when the test passed and every arm that
started passed, so a skip or a renamed test reads red. It gates: a release-smoke dispatch is green when its legs and
its five cgo jobs are.
<!-- COORD's ruling O3, 2026-11-14 (cgo 3.1's release-path seat): the cgo path proved on every release. -->
<!-- Pre-2026-10-26 wording: "(C2's 2026-10-03 finding: N's converter emits `unsafe.ArrayPointer`, which the
     published 1.24.13.3 lacks)". C2 and N were fleet lane names. -->

**After the publish**, the same stage with `published_version` set to the version just pushed
(`-f published_version=<version>`) skips the pack and runs the same arms on the same five RIDs against
nuget.org itself, `go.*` and everything else restored from there: the release as a user receives it. It is
dispatchable once every id in the walkthrough's restore closure is listed (a partial index fails restore loudly,
NU1102). The input is refused on any other stage and must be four numeric parts.

### `aot-smoke` — a Native AOT publish of a package consumer

The same `pack` job, then ONE Native AOT publish and run of `PackageSymbols` (a hand-written consumer that sets no trim
mode of its own) on all FIVE shipped RIDs (win-x64, linux-x64, linux-arm64, osx-arm64, osx-x64): `test-package-symbols.ps1 -AotOnly`. The executable must exit 0 and print
its `PACKAGE-SYMBOLS` line (the value printed, not judged); the publish wall time is a `READ` line, and so are two ILC
readings, measured and not judged: `READ (ILC cycle-cutoff methods)` (distinct "will always throw" lines ILC logs when it cuts a
self-nesting generic instantiation) and `READ (IlcCompile ms)` (from MSBuild's performance summary). The cut-off count is
deterministic; IlcCompile is not (measured 2026-10-14: one tree read 7,001 s and 5,444 s on hosted linux, a 22% spread,
and 6,340 s and 9,897 s on hosted windows, a 56% spread; runs 38555847362 and 38576996407), so a single-run IlcCompile
comparison is read against its RID's band. A consumer takes
go.lib's `TrimMode=partial` default, under which the publish compiled every referenced go.* assembly whole until the
packages carried the IsTrimmable mark (from 1.26.12.3; not timed on the hosted RIDs yet). For this
fixture's 31 assemblies that takes about 3 min on hosted linux and windows, 6 on osx-arm64 and 11 on osx-x64, with 0
cycle cut-offs on every RID, since golib's generic-cycle fix (2026-10-14) broke ILC's generic cycle in golib (runs
38575258530 and 38587876788).
<!-- Pre-2026-10-26 wording named the fix by its branch: "since e2move broke ILC's generic cycle in golib on
     2026-10-14". -->
It is read before every release like the census, and a red holds the release. It reads this tree's pack only:
`published_version` is refused for it.
<!-- Pre-2026-10-26 wording: "**Non-gating on its first train (Q)**; from the release after, read before every
     release like the census, and a red holds the release." -->
**osx-arm64 is read, and gates like linux-x64 and win-x64.** On the hosted `macos-15` (3-core arm64) runner it
publishes in about 6 min (run 38587876788).
<!-- Pre-2026-10-26 wording: "**osx-arm64 is read, and gates like linux-x64 and win-x64** (2026-10-14). From
     2026-10-07 it was NOT MEASURED ... (array/ж/slice, 35,336 cut-off methods on linux at master). With the cycle
     broken (e2move, merge b1ba1380b4) run 38587876788 published osx-arm64 in 354 s (0 cut-offs, exit 0), and the
     plan's filter and every leg's NOT MEASURED line were retired." -->
**osx-x64 is BOUNDED, not open-ended.** The AOT step stops at `aot_bound_minutes` (330 by default), inside the 6
hours a hosted job may run. On
osx-x64 the step is continue-on-error and the next step turns an expired bound into "NOT MEASURED (timeout)" with exit 0,
while a publish that ENDED with a non-zero exit stays red. linux-x64 and win-x64 keep their gate: an expired bound fails them.
<!-- Pre-2026-10-26 wording: "**osx-x64 is BOUNDED, not open-ended** (2026-10-14): T4's osx-x64 publish ran past 6 h
     ..." (T4 was a fleet run label). -->

### `nugetgo-behavior` — one sample row per shipped RID

A third-party module with no Go tests cannot be validated by `go2cs -recurse -tests`, so its nugetgo package ships a
behavioral proof: one row per shipped RID, each written ON a host of that RID. A module WITH Go tests may carry the
same rows beside its test proof, never in its place: its page gains a "Sample behavior" section and its README a
Sample behavior badge, and the rows replace a local-feed sample run in the module publishing procedure. No row is
inferred from another, so the stage runs the same five legs as `release-smoke`, whatever `goos` says, with no pack.
<!-- Both rules were COORD rulings of 2026-10-12. Pre-2026-10-26 wording: "the rows replace the owner's local-feed
     sample run in the runbook's section 3" (the runbook is docs/NugetgoPublish.md, an internal record). -->
Each leg builds the converter and runs `src/tools/nugetgo/Invoke-NugetgoBehaviorRow.ps1`: the sample program under
`src/tests/ModuleBehavior/MODULE@VERSION/` is run with `go run`, converted against `nugetgo_package` on
`nugetgo_feed`, built with `-r <rid>` and run with dotnet. The row records both outputs' hashes, the module assembly
that loaded, the RID the host's dotnet reports, the GOOS go reports, and the host as the runner label, `ImageOS` and
`ImageVersion`. The leg exits non-zero when the outputs differ; the row is still written, as the evidence.

The row is annotated in its OWN step as one base64 notice titled `nugetgo-row <rid>`, and kept in the artifact.
`src/tools/nugetgo/Get-NugetgoBehaviorRows.ps1 -RunId <id> -OutDir <dir>` reads the rows back through the
annotations API, and `nugetgo-pack.ps1 -BehaviorProofDir <dir>` binds each to the bytes the release packs for its RID.
The plan refuses the three `nugetgo_*` inputs on any other stage (`nugetgo-repack` takes the module alone), a malformed value, and a module with no sample at the
dispatched ref.

```
gh workflow run os-matrix.yml -f stage=nugetgo-behavior \
  -f nugetgo_module=github.com/inconshreveable/mousetrap@v1.1.0 -f nugetgo_package=1.1.0-int.1
```

### `nugetgo-repack` — one nugetgo module beside the database server its tests need

A driver's own Go tests need its server, and none is installed on the machines that pack the other modules. This stage
starts the server on the hosted ubuntu runner and then runs `src/tools/nugetgo/Invoke-NugetgoRepack.ps1` for one row of
`nugetgo-modules.psd1`: the module's tests with Go and as C#, and both packs at the next revision of that version. It runs on linux x64 only.
`.github/nugetgo-servers.sh` sets each server up as the module's own CI does:
- `github.com/lib/pq`: PostgreSQL 18 from the module's `compose.yaml`, with its roles, `pg_hba.conf` and TLS files;
- `github.com/go-sql-driver/mysql`: the runner image's own MySQL, with that module's settings, user and database.

The artifact holds the kit, the converted trees, the validation pages, the logs and `servers.txt`, which names the
server's version. A count that is not the row's `Expect` fails the leg, and the artifact is kept: a row with an empty
`Expect` is a first reading. A file `package.md` beside the module's sample program is the package's README page.

```
gh workflow run os-matrix.yml -f stage=nugetgo-repack -f goos=linux -f nugetgo_module=github.com/lib/pq@v1.12.3
```

### `cgo-nuget-e2e` — a third-party cgo module, packed and consumed on every shipped RID (opt-in)

The hosted proof that a cgo package can ship as a nugetgo package against the go.* packages: it packs
`github.com/mattn/go-pointer` v0.0.1, a real third-party cgo module, and runs it on all five shipped RIDs. It is
OPT-IN: no schedule starts it, and it never runs as part of another stage. `goos` and `filter` are ignored.
- **J1** is `release-smoke`'s own `pack` job, unchanged: every go.* package of this tree, packed on windows with the
  run's rehearsal suffix `ci.<run id>`.
- **J2** (`cgo-nuget-pack`, linux, the pinned zig) runs `.github/cgo-nuget-pack.ps1`.
  - **R-c**, a reading of `master`: its converter, without `-cgo`, converts go-pointer the way Go builds it with
    `CGO_ENABLED=0` (`pointer.go` left out, `doc.cs` alone). Any other outcome fails.
    <!-- 2026-11-28 (COORD's ruling after run 46105005290): until INC 4 increment 1 (dfe8bdf189, the go.mod-less copy)
         reached master, R-c was "the before reading: master's converter refuses go-pointer by name". That refusal was
         the go.mod-less release's preflight, and the increment took it away. -->
  - It converts the module with `-recurse=nuget -cgo`.
  - It packs it with `nugetgo-pack.ps1 -Cgo -LocalClosure <J1's feed>`. The package records `local-closure:`, so
    `src/_nugetpush.ps1` refuses it.
  - It writes R-a's input: the same package with `runtimes/win-x64/` holding the linux flavor.
- **J3** is one leg per shipped RID, running `.github/cgo-nuget-consume.ps1`. The sample under
  `src/tests/CgoNugetE2E/` is run with `go run`, converted against J2's package, and built and run against J1's go.*
  closure through `Invoke-NugetgoBehaviorRow.ps1 -Cgo -ClosureFeed -ClosureVersion`.
  - The restore is private, and a stale `go.lib` planted in the global packages folder must not reach it.
  - **R-b**: on osx-arm64, beside its J3 row, a copy of the package without `runtimes/osx-arm64/` must restore and
    be refused `NUGETGOCGO001`, naming osx-arm64. The leg's J3 row, the same package with it, is the negative control.
    J2 writes the copy (`feed-doctored-r-b/`) and refuses a signed package, whose signature the removal would break.
    <!-- 2026-11-28 (P5, the cgo arm): before it osx-arm64 was left out of the package by name and R-b was the package
         itself refused. H's conditions for the doctored form: assert the refusal text, the restore must not fail first,
         and the undoctored copy builds on the same leg. -->
  - **R-d**: on every RID the same sample converted without `-cgo` must be refused with `GO2CS2001`, which names the module and
    says to convert with `-cgo`, and no program is written. The J3 row is the control.
  - **R-a**: on win-x64 the doctored package must build and be refused at load by A6, naming `linux/amd64` and
    `windows/amd64`.

The legs provision the OS's default pinned C toolchain (`.github/cgo-toolchain.ps1`: zig, llvm-mingw on windows),
because `go run` and the sample's conversion both load go-pointer with cgo on. The built program needs none.
Every artifact is named with the run's suffix, and no feed outside the run's artifacts is written.

`-f filter=';feedrun=<run id>'` reuses that run's J1 feed instead of packing again, which saves the hour and more
that J1 takes. The plan allows it only when what J1 packs is the same at both commits: the git tree of every entry
under `src/` except `src/go2cs`, `src/tests` and `src/archived`, plus `global.json`,
`.github/pack-flavour-guard.ps1` and the `pack` job's own text. On any difference it names the paths in a warning
and runs J1. J2's and J3's summaries state the reuse. A reused feed is never a release reading, and INC 4's final
reading runs J1 fresh.

```
gh workflow run os-matrix.yml -f stage=cgo-nuget-e2e -f goos=linux
```

## Results flow

Nothing is automatic and nothing is written back. Every leg uploads an `artifacts/` bundle
(**7-day retention**, uploaded on failure too) and writes its headline table into the run's job
summary, so a verdict is readable without downloading anything.

Every leg ALSO echoes its summary as **annotations** (`.github/annotate-summary.ps1`). That is
not decoration: a job summary and an uploaded artifact are both served from GitHub's Azure blob
storage, reached by a redirect from the GitHub API, so a host
whose egress policy allows the API and denies that storage domain — which is the position a
restricted-egress cloud host is in — can dispatch a run, read every job and step *conclusion*, and
not one line of what the run measured. Annotations come back from
`GET /repos/{owner}/{repo}/check-runs/{id}/annotations` as JSON from the API itself, so the
headline survives that block, and it lands on the run page where a reader sees it without opening
the summary tab. The summary and the artifact are still written in full; this is a second,
cheaper-to-read copy. GitHub caps annotations at ten per level per step, so the helper packs the
text into a few chunks, stays clear of the length cap, and — when a summary is longer than the
budget — **says how much it dropped** rather than truncating silently.

A `sweep-shard` summary carries, above its tail, each FAILING row's comparison record as lines: its
status, how many verdicts matched, how many are disclosed, the undisclosed divergence count, and the
first 40 undisclosed divergences with both verdicts, each followed by the C# side's first 8 failing lines from the
row's `go2cs_test_results.json` (`Get-ComparisonDivergenceLines`, `src/_roster.ps1`,
guarded by `src/tests/sweep-row-divergence-selftest.ps1`). The C# FAIL listing in the log shows one
shape only; a Go pass / C# skip divergence, a Go skip / C# pass one or a one-sided row is readable from
these lines alone on a host that cannot fetch the artifact.

**Report a result in the repository's terms.** If you trigger a run, read the summary, download the
artifact if the detail matters, and report the finding the way the repository measures it — a census
as a census (assemblies produced, buckets by code), a sweep row as its arithmetic.
<!-- Pre-2026-10-26 wording: "**The triggerer owns the relay.** ... and carry the finding to the status board or the
     fleet mailbox in the same words the fleet uses". -->

Read a sweep row from its **comparison record**, never from its pass line: the disclosed count is
not on the pass line, so a row summarized from it under-reports by exactly the disclosures — and a
disclosure count is half of what makes a row honest.

## Reading a run

- **The checkmark answers the instrument, not the exercise.** Each stage exits with its own tool's
  verdict, so a darwin census that walls shows red — and that red *is* the deliverable. Read the
  summary.
- **A non-Windows sweep exits non-zero even when it validates.** Rows with no per-OS annotation in
  the roster report as **comparison-validated-at-count**: the comparison matched verdict for
  verdict, but nothing is recorded for that OS to compare against. That is a reading, not a
  regression, and it retires row by row as annotations land.
- **A timeout is NOT MEASURED, never a failure of the corpus.** If a leg dies on its budget, raise
  the named budget and re-run; do not read it as a wall.
- **The disk preflight is bypassed here.** Hosted images sit near or under the harness's free-space
  floor, so the harness stages pass `-IgnoreDiskPreflight`. The free-space number is recorded in
  each leg's environment report *before* anything runs, so a genuine mid-run exhaustion — which
  surfaces as corpus failures, not as a disk message — can still be recognized rather than guessed.
- **The environment report is calibration data.** Cores, RAM-class, toolchain versions and free
  space per runner: the dispatches are what anchor these runners the way measured budgets anchor
  the project's own machines. The census, `pack` and `aot-smoke` budgets are measured; the others
  are estimates.

## What this is NOT

- **Not a merge gate, ever.** No `push` trigger, no `pull_request` trigger, and only the one
  daily darwin census on a schedule ([above](#the-one-schedule--the-darwin-regression-guard)). A
  merge that adds a validated row still takes its proof from the project's instruments on the
  project's own machines.
- **Not a substitute for the validated sweep or the behavioral suite and its regression check.** It runs the same scripts, but a
  hosted runner is an unanchored machine; a number measured here is provisional until one of the
  project's own machines agrees or the runner is itself calibrated.
- **Not a place that writes to the repository.** It has read-only permissions, records nothing,
  updates no roster row and pushes no branch. A validated count seen here is a *candidate* for the
  roster through the normal validation policy, on a pinned machine.
- **Not a budget baseline.** The timeouts below are scaled estimates, except for the census, the
  `pack` job and `aot-smoke`, which are measured on hosted runners; those readings are in the stage
  sections above and in the `aot-smoke` row.
<!-- Pre-2026-10-26 wording: "A banking merge's proof still comes from the fleet's instruments on the fleet's
     machines" / "provisional until a fleet machine agrees" / "banks nothing ... a *candidate* for banking through
     the normal policy". -->

## Budgets

| Stage | Base | macOS legs | Scaled from |
|:--|--:|--:|:--|
| `census` | 150 min | 225 min | The full stdlib solution build `--no-incremental` on the project's slowest anchored machine, plus a **cold** NuGet restore of every project. |
| `behavioral-smoke` | 90 min | 135 min | Converter `go build` plus a filtered four-phase run whose shared core closure is built from nothing. |
| `behavioral-full` | 90 min | 135 min; osx-x64 180 | PER SHARD: each of four shard jobs runs one slice of the enumeration on its own runner, from cold, and the `behavioral-full verdict` job reads them back as one (it is the job to read). A slice takes about 23 to 57 minutes on windows, depending on the host, and about 10 to 37 on linux; 90 keeps about half again over the slowest slice seen. Predicted run wall: about 54 minutes on windows and 36 on linux, against about 177 and 90 serial; darwin's first sharded run is its measurement of record. **osx-x64 takes 2x, not 1.5x**: in that first sharded darwin run its slowest shard took about 101 minutes, three quarters of 135, so its budget is set to keep the worst seen at or under about 60%: 101 / 0.6 = 169 minutes needs at least 1.87x, and 2x gives 180, putting that shard at 56%. osx-arm64's slowest took about 40 minutes, 30% of its 135, and keeps 1.5x. The mac queue's wait (about 30 minutes for three x64 shards in that run) does not count against the budget: a job's timeout runs from its start, and that shard finished 137 minutes after the run began without being cancelled at 135. **A known Go-side host fatal**: on some windows hosts every program in a fixed set (23 of them) fails because the GO side does. That is upstream [golang/go#81238](https://github.com/golang/go/issues/81238): windows/amd64 exception recovery writing below a goroutine stack, which go1.26.12 turned from silent heap corruption into a throw (rooted by P6). 22 of the programs exit 4 on the Go side with `fatal error: exception dispatched below goroutine stack bottom`; the 23rd, `PanicWhilePrintingPanic`, shows only a stdout mismatch, because its child's stderr reaches its stdout. It is the host, not the programs or the converter: a host that has it fails the whole set, and the same image passes on other hosts; the environment report logs each host's CPU model to tie a hit to its host. The verdict names it ("Go-side host fatal (known signature, golang/go#81238, N programs): rerun this shard") and keeps the shard red; rerun that shard. It matches the stdout variant by name, and only beside a program that shows the text. A row that hits it is first compared with a second build of its Go program, whose runtime reserves 32768 bytes for Windows below each goroutine stack instead of 4096 (`go build -overlay`, `src/tests/GoHostFatal.cs`); the runner's summary names every such row and its PASS line counts them, and the verdict repeats the count, so a green run on such a host does not read as a clean one. Running the same program again does not help: a bad host fails it every time. So the shard reads red with this naming only when the second build fails or dies the same way. It hit about 4% of serial windows legs since the go1.26.12 pin; with four hosts a run, expect about 15% of sharded windows runs to show it once. That estimate rests on a handful of events, so its error bar is wide. The Go 1.26.13 pin (the backport, golang/go#82977) retires it.<!-- G, 2026-12-13 (COORD's bf-shard seat). Slices, green legs 12-11..12-13: windows 1,409-3,421 s (median 2,528 warm, 2,764 cold), linux 567-2,235 s. Setup and summary 86-223 s (windows), 45-70 s (linux). Darwin record run 49144184230, job minutes per shard: osx-arm64 31.6/35.9/39.8/38.0, osx-x64 73.2/79.1/101.1/87.5; x64 shard 3 started 18:38Z in a run created 18:02Z and finished 20:19Z. Run wall simulated as the slowest of four shards drawn from those slices: windows p10/p50/p90 49/54/58 min, linux 29/36/38. The flake: G read 3 of 56 windows bf jobs (48896703803, 48954044125, 49045953570), all on image 20261207.335.1, which 43 clean windows legs also ran; the programs are the identical set in all three, spread 6/2/10/4 over the four slices. P6's wider census, since the go1.26.12 pin: 4 of 97 windows bf jobs, the same 23 programs, and a Linux strace census showing all 23 take a hardware fault on a goroutine; suspected AMX hosts with large XSAVE contexts. P(a sharded run shows it) = 1-(1-4/97)^4. --> SERIAL, until 2026-12-13, at 210 for all four slices in one job: the whole behavioral enumeration in slices, with a purge between. Measured on windows: slices 1 to 3 took about 2 hours after a minute of setup, and the fourth is estimated at about 45 minutes more, about 170 minutes in all; linux takes about 79 minutes (47591271162). Every windows leg was cancelled at the old 150 with slice 4 unfinished (47570557756, 47581361311, 47591268792).<!-- Raised from 150 min (macOS 225) on 2026-12-05 by COORD's ruling on the i9's report. Slices 1-3 per run: 2,610/2,111/2,405 s (47591268792), 2,691/2,174/2,458 s (47581361311), 2,680/2,166/2,490 s (47570557756). --> |
| `behavioral-stderr` | 60 min | 90 min | Converter `go build`, a transpile and compile of a handful of named projects, and one direct run of each. Provisional. |
| `sweep-shard` | 210 min | 315 min | One convert/build/run/compare cycle per matched row; the sweep's own per-package floors are the reason this is the largest. |
| `golib-tests` | 90 min | 135 min | One Release build of `GolibTests` and its core closure for the GOOS, from cold, then `dotnet test` (the whole suite, or a `--filter`). Provisional. |
| `gen-tests` | 30 min | 45 min | One Release build of `GenTests` (go2cs-gen and golib), from cold, then `dotnet test` (the whole suite, or a `--filter`)<!-- 526 tests in about 2 min on a laptop (machine not recorded) -->. Provisional. |
| `csharp-consumer` | 75 min | 112 min | `src/tests/PackageTests/LocalRefsPlatform` and `src/tests/CSharpConsumer`: a converted program, and a C# project of a user's over two locally converted modules, each built with no platform named; the C# project once more in a solution that lists every project it references, where no project may be built twice; and the program over a runtime root of an older go2cs. A project of the library that `deploy-core.ps1` stages must evaluate to what it does in the clone. Runs on every GOOS, takes no `filter`. Provisional. |
| `solution-build` | 60 min | 90 min | One cold build of `src/go2cs.slnx`: golib, go2cs-gen, the test projects, every behavioral and performance member and their core closure<!-- 622 s on a laptop (machine not recorded) -->. Provisional. |
| `stack-probe` | 90 min | 135 min | One row's `-tests` convert and build, the filtered compare, and up to the 900 s per-test deadline while the probe waits. Provisional. |
| `go-test` | 170 min | 255 min | `go test ./...` in `src/go2cs`, the go2cs package as three shards (`^Test[A-D]`, `^Test[E-N]`, then `^Test[O-Z]`), each with its own 50-minute `go test` deadline. The job outlasts all three deadlines, so a hung shard still leaves the later shards and the summary their time. Provisional. |
| `reconvert-footprint` | 60 min | 90 min | Two converter `go build`s and two full `-stdlib` conversions, one after the other, two seeded roots extracted from git, and one diff. Measured whole jobs: linux 8 and 9 min (runs 45107298207, 45109219711), windows 15 min (45109222613), darwin on osx-arm64 18 min (45109225319); the two conversions are 160-400 s each. |
| `tests-cnr` | 90 min | n/a (windows only) | One converter `go build`, a `git archive` seed of `src/core`, and one `-tests` convert per validated row (243), one after another. About 30 min on a lane box (about 7 s a row); the hosted time is an estimate until its first run. Provisional. With `GO2CS_PROBE_CACHE` unset the script converts on a fresh probe cache under its seed root, removed with it (a cold probe per run): a bad entry in the per-user probe cache silently drops every stack-append hint and reads as a wholesale red (the script's help, PROBE-CACHE HAZARD). |
| `behavioral-trim` | 300 min | 300 min | One of twelve shards (twenty on `darwin`, whose runners have 3 cores; 48 with `filter` `all`), six at a time. A run reads one leg: `windows`, `linux` with `arch` `x64` or `arm64`, or `darwin`, which is osx-arm64. `src/tests/Behavioral/check-full-trim.ps1` publishes each of its about 27 behavioral programs (15 on `darwin`) with the trim `filter` names, under the JIT and with Native AOT, and compares each with Go. `full`, the blank default, trims everything; `go-only` is the trim every converted program gets by default: the .NET framework, golib and the go.* packages; it also takes every program made for the platform of the run (19 on `windows`, 14 on `linux`, 2 on `darwin`) and every one that starts a process through `os/exec` (17). `all` is that trim over every program the suite compares, 1,795 on `windows` and on `linux` (2026-12-28), with Native AOT alone, about 38 a job: a day of machines, for once before a large release. It is refused on `darwin`. `;part=7,12` after any of the three runs only those parts, and the verdict reads only those. A program that differs is published once more with golib and the go.* packages kept whole (`GoTrimPackages=false`), which says whether trimming them is the cause. A program on the script's short must-pass list (`CrashDeferringFrames`) is published under every filter, and a red there fails the run whichever the cause. The first job of a run also publishes one program without golib's keep marks, which must go red. One line per result is written as it comes, and no program starts after 265 minutes. The last shard of a `go-only` run also runs `src/tests/TrimLibraries/run-trim-libraries.ps1`: .NET libraries that work by reflection, over C# classes and over types of go.* packages, trimmed and native, line by line against the untrimmed build. `behavioral-trim verdict` reads the shards as one and counts a program no shard reached by name, never as green. On a lane box held to 4 cores a JIT publish took 34 to 45 s and a Native AOT one 177 to 195 s; the windows shards took 104 to 199 minutes (run 52024785469). Provisional off windows. |
| `go-test-programs` | 90 min | 135 min | One of three shards on `linux`, of four elsewhere. `src/tests/GoTestPrograms/run.py` takes the programs of Go's own test folder that Go runs as they stand, builds and runs each with Go and converted, and fails when one is not in its state in `states.tsv`, for better or worse. `filter` names programs or folders, separated by commas, and runs them in one job. A Go program that dies of golang/go#81238, a fault of Go on some Windows machines, is compared with a build that has a larger stack reserve, and the summary names it. |
| `mn-platform` | 150 min | 225 min | The Q1 kit (22 Release builds of small programs, one at a time: about 20 min on a 4-core cloud box), then the closure: one converter `go build`, a `-recurse` conversion and a twinned build of its standard library closure (about 15 min on that box). Provisional. |
| `converter-cgo` | 15 min | 23 min | The converter's `go test` filtered to its cgo tests: one cold module download and build, plus one converter `go build` for the driver-level arms. Provisional. |
| `cgo-e2e` | 75 min | 113 min | cgo's end-to-end gate: a cgo program is built by Go and converted by go2cs with the leg's C compiler, the converted project is built with the .NET SDK, and each check is run both ways and compared. Its `go test` deadline is 60 minutes on every GOOS (40 until 2026-11-28, when darwin crossed it as a pattern: the gate program's build alone takes 12 to 14 minutes on osx-x64). Provisional. |
| `release-smoke` | 90 min | 135 min | The leg only: converter `go build` plus eight small restore/build/run arms. The `pack` job (windows, 240 min) is separate. Provisional. |
| `release-smoke` cgo job | 80 min | 80 min | One per shipped RID, beside the legs: one cold module download and converter test build, the probe library, and cgo-e2e's Phase 3 test alone, which builds golib and the converted closure cold, under cgo-e2e's 60-minute `go test` deadline. cgo-e2e's darwin jobs, which run more tests, cross 40 minutes since 2026-11-28 (osx-x64). Provisional. |
| `cgo-nuget-e2e` | 90 min | 135 min | J3's leg: the `nugetgo-behavior` row's shape plus the pinned C toolchain's download, and on win-x64 a second row for R-a. `pack` (J1, windows, 240 min) and J2 (linux, 90 min) are separate jobs. PROVISIONAL until the first run. |
| `nugetgo-behavior` | 90 min | 135 min | The leg: converter `go build`, one `go run`, one conversion against the feed, and one cold restore, build and run of the sample. `release-smoke`'s leg is the closest shape. Provisional. |
| `nugetgo-repack` | 120 min | not run | The server's start, the converter's `go build`, the module's validation with its go.* closure restored cold, and two packs of five RIDs. Provisional. |
| `aot-smoke` | 240 min | 360 min | The leg only, five RIDs: one Native AOT publish of a 31-package consumer under `TrimMode=partial` -- linux 56, windows 71, osx-x64 293 min before golib's generic-cycle fix (37523439849, where osx-arm64 did not finish in 360); after it, linux 212 s, windows 167 s, osx-arm64 354 s (38587876788), osx-x64 654 s (38575258530). |

<!-- Pre-2026-10-26 wording: the census row said "on the fleet's slowest anchored box", and the aot-smoke row named the
     generic-cycle fix by its branch, "before e2move". -->

The macOS multiplier is 1.5x because `macos-15` (arm64) is a 3-core runner and every phase here is
parallel-MSBuild bound. GitHub's hard ceiling for a hosted job is 360 minutes and every value stays
under it. A timeout is a safety net against a hung child, never a performance assumption — these
sit well above the top of each scaled range on purpose.

`BehavioralRunner` carries **its own** budgets that no caller-side timeout can influence, so the
smoke stage sets them explicitly through their documented environment variables
(`GO2CS_BUILD_TIMEOUT` and friends), sized for a cold four-core runner where the Transpile phase
rewrites every `.cs` immediately before Compile and warm state can never make the run a no-op.

## Notes on the darwin legs

What a darwin leg establishes, and what it cannot, so a failure is recognized rather than re-diagnosed:

- **The darwin corpus compiles on macOS.** It builds with zero errors on `osx-arm64` and `osx-x64`
  (census run 32649840220). The two compile the same sources, so a divergence between them is a
  finding about the corpus, not about macOS.
  <!-- Settled 2026-08-23. -->
  <!-- Settled 2026-08-23. -->
- **Converted programs run on both legs.** A darwin `behavioral-full` runs on both legs (run
  33898025427), and the [roster](ValidatedTestPackages.md) shows each package's macOS count, with both
  chips' counts where they differ.
  <!-- Settled 2026-08-25; the behavioral-full run 33898025427 was by 2026-09-04. Evidence and remedy shapes:
       [`phase4/FINDING-darwin-run-layer.md`](phase4/FINDING-darwin-run-layer.md) (an internal record). -->
- **The `darwin` binding reaches MSBuild.** `GoTargetOS` in this workflow's `env:` block reaches
  MSBuild, and a macOS leg builds and runs the darwin flavor. The same env-only mechanism selects the
  flavor on Linux, and `fmt`'s closure carries platform-varying packages including `os`, `runtime`
  and `syscall`, so a windows flavor would fault on `kernel32.dll` in every program. Do not
  re-diagnose a darwin failure as a flavor-binding failure.
  <!-- Settled 2026-08-25. -->
- **The behavioral transpile targets the host.** The converter defaults `-platforms` to the
  *host*, so a mac leg re-transpiles the behavioral corpus for `darwin/arm64` (or `darwin/amd64`)
  and compares the result against goldens captured on Windows. A golden mismatch on a mac leg can
  therefore come from the darwin conversion itself.
- **Case sensitivity.** Default APFS is case-**insensitive** like Windows, so the mac legs prove
  nothing about path casing. Linux remains the only filesystem that does.
- **The `macos-15-intel` image works.** Its `osx-x64` legs run the census, `behavioral-full` and
  `aot-smoke` (run 38575258530).
- **`pwsh` version drift.** The project's Linux readings come from one specific pwsh; hosted images
  ship whatever they ship. A PowerShell-level failure on a runner is a portability finding about the
  instrument, not about the corpus.
  <!-- Pre-2026-10-26 wording: "The Linux campaign's readings". -->
