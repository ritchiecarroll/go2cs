# DATA — the visitor docs audit before the next release (2026-11-29)

**G, 2026-11-29**, on COORD's order relaying the owner's "Let's make sure everything is ready for visitors, can be
closer to .5 publish, eveything works (examples / tour), docs up to date, old branches cleared, etc." This record is
the findings table, posted first so COORD can route the items that need code. The docs-only fixes land on this
branch (claude/g-visitor-docs-audit, train 22). The Tour and quickstart walkthroughs on a clean machine are R's
(Windows) and P5's (linux) and are not repeated here.

## Scope and method

- **Tree.** master f015f9e960 plus train 21's docs: claude/p4-rangefunc-s3 f15a0e2119 (the range-over-func
  lowering) and, as first ordered, claude/p4-twin-aot-size-disclosure a385407cf6. A local merge at 849ebd1d0f,
  never pushed. The disclosure branch turned out to be HOLD-R17, not train 21 (finding R1 below).
- **Pages.** The landing page docs/README.md, which GitHub also shows at the repository root because there is
  no root README.md. Every page it links to: ConvertingAModule, ValidatedTestPackages, NEWS, ConversionStrategies,
  Features, GoFeatureSupport, ConsumingGoFromCSharp, PublicSurface, ValidatedModules, KnownIssues, Limitations,
  Roadmap, BuildingGo2cs, DotnetTool, CommandLine, DiagnosticCodes, FAQ and Architecture. Also CONTRIBUTING.md,
  docs/SECURITY.md, CODE_OF_CONDUCT.md, LICENSING.md and src/tour/README.md, plus AsyncTwins, Performance and Tuning
  for the M:N and performance framing.
- **Links.** A script read every inline link, reference definition, raw href/src and autolink, with comments and
  code removed. Each repository target must exist, and each #fragment on a .md target must name a heading id by
  kramdown's GFM rule. It found 2,307 internal links, all resolving. Its control: a planted bad fragment and a
  planted missing file were both named. All 57 unique external URLs were fetched: every one answers 200 after
  redirects.
- **Content.** Five read-only reviewers, one per page group, worked from one brief: stale claims against the tree
  and the release draft, visitor voice, figures, paths, lane names, examples and samples. On ConversionStrategies.md
  a script compared each sample with the golden its source comment cites: 556 of 589 match, and the other 33 cite
  GOROOT files. On labels-and-loop-variables.md all 22 match.
- **Mechanical.** In visible text there are no machine paths, no src/archived/Examples reference and no lane
  names. The only hits are a sample's "P2:"/"P4:" output and a CPU model name.

## Item 5: what go2cs.net publishes

docs/_config.yml excludes phase3/, phase4/, doctrine/, every PLAN-, DESIGN- and DRAFT- page at the docs root, and
five process pages (GoCorpusMigration, DotNetMigration, NugetgoPublish, CleanupBacklog,
TestingInfrastructureRequirements). .github/site-outside-links.py fails the build if any of them is published.
On the live site, PLAN-nugetgo, DESIGN-goexit-main, DRAFT-news-next, doctrine/ProcessGlossary,
phase4/BOARD-next-validation-candidates, phase3/, GoCorpusMigration and CleanupBacklog all answer 404.

Navigation reaches none of them from the visitor pages: no visitor page links into a record. Over the whole
published site, 1,260 pages are reachable from the landing page. The only links into records are 23 in the archived
roster snapshots docs/validation/1.23.12.3, 1.24.13.4, 1.24.13.5 and 1.24.13.7 (their ValidatedTestPackages.md);
the site build rewrites them to GitHub. Three published pages are reached by no link: ConversionStrategies-Reference.md,
SECURITY.md (GitHub's Security tab reaches it) and coding-style.md. Exclusion stays the owner's call: _config.yml is
unchanged.

## Routing summary

- **R1, train 21 and row 17 (POSTED EARLY).** The AOT twin-size disclosure says the standard library IS built with
  twins, but GoStdlibTwins is off (src/core/Directory.Build.props:73, TestStdlibTwinsDefaultOff). COORD queued it as
  HOLD-R17, and row 17, the flip, is now G's for train 22. The rows below that depend on the flip (AsyncTwins,
  KnownIssues M:N, the FAQ/Limitations/GoFeatureSupport AOT rows, the Roadmap) move with it.
- **Needs code or a run (for COORD to route).**
  - (a) ConsumingGoFromCSharp.md:470-477: the collection-expression snippet is not in src/tests/CSharpConsumer,
    though the page says every snippet is checked there. It needs a consumer row.
  - (b) CommandLine.md:268, "four targets" for -probe-cache: the text lives in src/go2cs/internal/clihelp/options.go:302
    and needs go generate (TestCommandLinePageInSync).
  - (c) Proof pages: 226 of 253 docs/validation/current pages read Go 1.26.10. That needs a re-validation run, or the
    wording settles it.
  - (d) The cgo void* shapes still refused after the pinned class (cb868cba55). Limitations.md:461-465, 499 and
    541-547 need the cgo owner to confirm against cgoPhase3_test.go.
  - (e) The full list of arm64 members that throw on darwin/arm64 (KnownIssues.md:188-195).
  - (f) go.lib.twins.targets:40 passes the consumer property GoTwinsForIface into GoTwinsIface, an arm switch that
    go2cs-gen refuses with GO2CS0018 unless GoTwinsArm is set (TwinGenerator.cs:133). Documented on no visitor page.
  - (g) DRAFT-news-next.md, for the release-notes owner. It marks as QUEUED bullets that have landed: D6
    794356390d; the named func, chan/map/num, Δrecord, -stack-append and CLI help bullets; the numeric caster
    067cccd25e; new<T> b297ccaa5e. It has no bullet for range-over-func, cgo phases 4/4b/5, the WaitGroup.Wait twin
    (6b75691b6a), the AOT folding default (3d7aa8fbf1) or GO2CS2016.
- **Release day.** Rows marked "release-day" change wording that names the release: "master branch" framing,
  "1.26.11.1 or earlier", and Apple silicon now carrying the arm64 build. They belong in the release-controls pass
  beside NEWS.md and the README block, which today covers neither Roadmap, AsyncTwins, GoFeatureSupport nor
  Limitations.
- **Docs-only.** Everything else lands on this branch. ConversionStrategies.md and labels-and-loop-variables.md wait
  for train 21: range-over-func s3 edits both, so this branch merges master after train 21 first.

## The findings, by reviewer

### Reviewer A: README landing, FAQ, Features, GoFeatureSupport, Limitations

Clean: Requirements; quick-start/usage flags (clihelp/options.go); README sample = StructPromotion golden; platform list; M:N opt-in wording; stack-size text; no archived Examples; lane names only in comments.

| page:line | kind | finding | fix | class |
|---|---|---|---|---|
| GoFeatureSupport.md:170,172 | stale | cgo "callbacks, C globals, unions, inline C: Not supported yet, refused by name" — Phase 5 callbacks 412d698677, C globals ca855400f3, own C 299d32d798/ca3af91e62, Go memory pinned cb868cba55 | split row: supported-with-limits vs refused (unions, FAM, C++/ObjC/Fortran, foreign-thread callbacks, unpinned kept pointer) | docs |
| FAQ.md:66-71 | stale | "Go memory handed to C, inline C, callbacks refused ... with the phase that covers them" — convert now; no refusal names a phase (DiagnosticCodes.md:97) | rewrite cgo answer | docs |
| Limitations.md:461-465,499,541-547 (+Roadmap.md:226, comment 417-418) | stale/contradiction | "Go memory as void* refused"; "never hands C a pointer into Go's memory"; unsafe.Add refused — seat 1b pinned class landed train 11 (cb868cba55; GoCgoArgs.PinVoidPointer) | narrow to the still-refused shapes; re-derive against cgoPhase3_test.go | docs (re-verify shapes) |
| Limitations.md:366-373,56 | stale | cgo = calls of shared-library C functions only | add own C, C globals, export callbacks | docs |
| GoFeatureSupport.md:159 | stale (.5) | Apple silicon stdlib is amd64 build — D6/D7 merged | release-day rewrite; add to release-day list beside KnownIssues:38 | docs (release-day) |
| FAQ.md:155-164; Limitations.md:658-663; GoFeatureSupport.md:150 | contradiction | AOT cost pages vs train-21 KnownIssues twins entry | depends on row-17 flip (same as early item) | train-21 routing |
| Limitations.md:15-16 (+198,375,379,381,394,400,434-436,692-694) | voice | "master branch and 1.26.11.1" framing | release framing | docs (release-day) |
| Features.md:38-43 | stale | "full language except a few generic forms" — GO2CS2013/2015/2016 refusals | name them | docs |
| FAQ.md:64-84; Limitations.md:54-80 | stale | refusal lists miss GO2CS2013/2015/2016 | add bullets | docs |
| GoFeatureSupport.md:100 | stale | generics not-yet row lacks GO2CS2013 | add | docs |
| GoFeatureSupport.md:83,87 | contradiction | embedding "Supported" vs GO2CS2016 refusal | "Supported with limits" + link | docs |
| Limitations.md:630 | contradiction | build output needs .NET 10 runtime — RollForward=Major (go.lib.rollforward.targets:47) | add roll-forward | docs |
| Limitations.md:776 | contradiction | "One Go release, one .NET release" — roll-forward | reword as FAQ did | docs |
| Limitations.md:266-333 | other | quiet differences miss cap() after append (-stack-append auto, KnownIssues:764) and operand order (KnownIssues:842); GoFeatureSupport:47,61 overclaim | add two bullets | docs |
| GoFeatureSupport.md:70 | other | range-over-func row has no "how" | add lowering sentence + link | docs |
| Limitations.md:346-358 | other | NewCallback bullets nested under CFG bullet | un-nest | docs |
| Limitations.md:468,476 | voice | "(cgo Phase 4 and 4b)", "(cgo Phase 5)" | drop | docs |
| Features.md:62-63 | other | async twins "(experimental)" — say opt-in | "(experimental, opt-in)" | docs |
| Limitations.md:643 | figure | "(three: runtime, internal.abi, reflect)" | "today ..." | docs |
| Limitations.md:790-791 | figure | "two Windows-only packages" | "the Windows-only packages" | docs |
| README.md:197-199 | other | GOTOOLCHAIN/go build step assumes Go installed; tool-only visitor | point at DotnetTool toolchain section | docs |
| README.md:186 | other | -tags replaces safe,purego,noasm defaults under -recurse | append | docs |
| README.md:178-191 | other | Usage never mentions go2cs -help | add | docs |

Unverified: row-17 in .5 scope; which void* shapes still refused (C.GoBytes etc.); linux/arm64 cgo run recorded; SDK floor 10.0.400 and README's -tests command.

### Reviewer B: KnownIssues, PublicSurface, ConsumingGoFromCSharp, Architecture

| page:line | kind | finding | fix | class |
|---|---|---|---|---|
| KnownIssues.md:621-629, Roadmap.md:370-373 | stale/contradiction | train-21 AOT twin entry says stdlib IS built with twins; GoStdlibTwins false (Directory.Build.props:73, TestStdlibTwinsDefaultOff); AsyncTwins.md:46 says packages built without twins; Roadmap says plan is "for the release after 1.26.11.2" (names the .5 version) | hold entry + Roadmap para until row-17 flip rides with it (POSTED EARLY to COORD) | train-21 routing |
| KnownIssues.md:38-65 | stale | "On Apple silicon, the stdlib is the amd64 build" — D6 landed train 19 (794356390d; push-nuget.ps1:1768 osx-arm64=darwin/arm64) | move under older versions, keep id | docs |
| ConsumingGoFromCSharp.md:89-90 | stale | "The floor is go.* 1.26.11.1" — go.lib.targets:345 GoBreakFloor 1.26.11.2 | reword floor sentence, version at release | docs (release-day) |
| KnownIssues.md:352-394 | stale | -recurse=nuget older local root issue "Fixed on the master branch" — landed 6379495c3b | move to older versions | docs |
| KnownIssues.md:439-473 | stale | AOT type assertion to error "Fixed on master" — landed a9ee17b1eb | move to older versions | docs |
| KnownIssues.md:6-8 + 109,126,234,252,361,446,628,752,754,782,818,897,916 | voice | "on the master branch" / "master and 1.26.11.1" framing | present tense for the release; versions at release day | docs (release-day ritual) |
| KnownIssues.md:234-236; AsyncTwins.md:39,47 | stale | WaitGroup wait not covered by twins — WaitGroup.Wait has a parking twin (sync/waitgroup.cs:338-355; train 19 6b75691b6a) | name sync.Cond/Locker/cgo instead | docs |
| KnownIssues.md:188-195 | stale | linux-arm64-only throwing members — shared arm64 runtime stubs compile for osx-arm64 too since D6 | "On arm64 (linux-arm64 and osx-arm64)"; member list for darwin/arm64 unverified | docs + verify |
| KnownIssues.md:726 | stale | "-gcflags=-m for four targets" — five (platformLattice.go:48) | "each target" | docs |
| KnownIssues.md:306 vs 277-278 | contradiction | offers GO2CS_MN_MAXTHREADS while 277 says GO2CS_MN_* are unsupported switches | drop it or exempt it | docs |
| KnownIssues.md:520-527 | figure | 18 min 9 s / 154.5 MB / 0.21 s for 1.26.11.1 packages; fold default now off (go.lib.aot.targets:37) | approximate, dated, say .5 default differs | docs |
| KnownIssues.md:517-518 | stale | full-trim reading on 1.24.13.5 packages | drop release/machine or say not re-measured | docs |
| PublicSurface.md:134-135 | stale | GoTargetOS alone picks platform build — GoTargetArch needed (Directory.Build.props:55-61) | add GoTargetArch | docs |
| ConsumingGoFromCSharp.md:142,175 | contradiction | suggests `using static` on method holder `timeᴛDuration`; holders EditorBrowsable Never, PublicSurface says tier-2, main holders renamed this release | drop suggestion or tier holders explicitly | docs (owner/surface call) |
| PublicSurface.md:85-86 | other | contract members ΔClone/Make/Wrap/Source can yield to a same-named Go method (R7 seats) | add the yield sentence | docs |
| Architecture.md:85-86 | stale | shadowing via save/restore `i__prev1` — renamed with Δ suffix | reword | docs |
| Architecture.md:96-123 | stale | generator table misses TwinGenerator, GoFrameRuleGenerator, NewCallbackShapeGenerator; "Four analyzers" lists five, six exist (GoFrameRuleAnalyzer) | update | docs |
| Architecture.md:52 | stale | method = `this ref` extension — body is static `<Name>⁔` in package class + forwarder | reword | docs |
| Architecture.md:61 | other | unclosed parenthesis | close | docs |
| ConsumingGoFromCSharp.md:8-13 vs 470-477 | sample | claims every snippet is checked by the consumer app; collection-expression snippet not in src/tests/CSharpConsumer/Program.cs | add to Program.cs (code) or "most snippets" | needs-code (test) |
| ConsumingGoFromCSharp.md:115-138,712-755 | other | no CS0119 warning for array<T>.X / slice<T>.X under using static go.builtin (this release's break) | add a Good-to-know item | docs |
| ConsumingGoFromCSharp.md:740-741 | figure | "ReadyToRun cut median startup by about a third" undated | soften, link Tuning | docs |

Internal (for the release-notes step, not visitor docs): DRAFT-news-next.md marks as QUEUED bullets that landed (D6 794356390d; named-func, chan/map/num, Δrecord, -stack-append, CLI help in trains 10/12/13); no bullet for WaitGroup.Wait twin (6b75691b6a) or GO2CS2016 (4a56f17a3a).

### Reviewer C: ConversionStrategies.md, CS-Reference/labels-and-loop-variables.md

Samples checked by script: labels 22/22 match; CS.md 556/589 match (33 cite GOROOT, unchecked). Range-over-func text matches rangeFuncLowering.go; guards named exist; M:N wording right; no lanes/paths in visible text. Scripts: C:\go2cs\scratch\vda\cs-rev\.

| page:line | kind | finding | fix | class |
|---|---|---|---|---|
| CS.md:143-144 | stale/contradiction | "`default!` is the zero value" — converter emits `default` since fd11e64475 (NEWS.md:1680); sample above shows `default` | `default` | docs |
| CS.md:2882-2894 | stale | Nil and Zero Values section explains `default!` | replace, drop `!` explanation | docs |
| CS.md:3058,3529,4170,8499 | stale | `x == default!` nil comparisons — emits golib `nil` (convBinaryExpr.go nilComparandRendersNil) | `== nil` | docs |
| CS.md:269,458 | stale | at-a-glance and glyph rows `default!` | `default`; add nil comparison | docs |
| CS.md:3801,9435-9437 | stale | "converter writes the `!` everywhere" | delete | docs |
| CS.md: 47 more prose lines (420,1800,3004-3010,...,13270-13272) | stale | prose `default!` contradicting adjacent samples | mechanical replace + drop "! silences" clauses | docs |
| CS.md:4471-4473 | stale | array literal `new nint[]{...}.array()` — now `array<nint>([...])` (07483fc78a; SliceAliasing golden :29) | update | docs |
| CS.md:1052-1055 | stale | platforms omit darwin/arm64 (c8f5a09ef9; darwin-arm64 folders) | add | docs |
| CS.md:7508 | sample | typo glyph `Ꮟseen` (U+13CF) vs `Ꮡseen` (U+13E1) | fix | docs |
| CS.md:7567-7573 | other | range-over-func kept-foreach summary names only defer/blocking; also recover(), func-literal/type-param range expr, partly-named results (rangeFuncLowering.go:691-799) | append "a few rarer loops" + link | docs |
| labels:936-955 | sample | Go `keptOuter` sample missing closing `}` (main.go:256-273) | cite :273, add brace | docs |
| labels:26 | stale | `when ᴛ == default!` — emits `default` | fix | docs |
| labels:404 | stale | blank var `_ᴛ1` rule for yield funcs only in foreach form; lowered uses discard param | qualify | docs |
| labels:612-614 | figure | "the one exported method of the standard library that this changed" | "an example" | docs |
| labels:287,489 | voice | "corpus site" jargon | "in the converted standard library" | docs |

### Reviewer D: Roadmap, AsyncTwins, Performance, Tuning, ValidatedModules, ValidatedTestPackages prose, NEWS top

| page:line | kind | finding | fix | class |
|---|---|---|---|---|
| Roadmap.md:364-365,370-372 | contradiction | stdlib "carries async twins" (train-21 disclosure) vs GoStdlibTwins off; AsyncTwins.md:46-48,139-141 | flip (row 17) or hold | train-21 routing / row 17 |
| AsyncTwins.md:24-26,39-43,46-48 | stale | "Two operations always park: Mutex.Lock, time.Sleep"; WaitGroup.Wait "plain call" — WaitGroup.Wait twin (waitgroup.cs:355, 6b75691b6a) | three operations; example sync.Cond | docs |
| Roadmap.md:480-484,541-542,733 | stale | inline C and callbacks "follow"/"later"/Unscheduled — Phase 4/4b/5 landed (299d32d798, ca3af91e62, 412d698677) | move to main line; keep exports-by-name and foreign-thread callbacks as later | docs |
| Roadmap.md:493-497 | stale | cgo = shared-library calls only | restate from Limitations cgo | docs |
| Roadmap.md:416-420 | stale | macOS stdlib one darwin/amd64 build for both chips — D7 00e05ac55a, push-nuget.ps1:1768 | each chip its own build; release-day list | docs (release-day) |
| Roadmap.md:313-317,619-624 vs ValidatedTestPackages.md:1251-1254 | contradiction | TestBogoSuite cause: start-up vs throughput | roster to start-up reading | docs |
| Roadmap.md:207-219 | other | main-line list misses range-over-func direct call (f9bf09ed63), AOT folding off (3d7aa8fbf1), darwin/arm64, cgo 4/4b/5, WaitGroup twin | add bullets | docs |
| Roadmap.md:327-348,361-363 | other | AOT cost text misses folding-off default | add bullet | docs |
| Performance.md:3,8,166,176 | path | a machine name in visible text (copied from src/tests/Performance/README.md) | "the timing machine" / CPU only; fix at source README | docs (source README is under src/tests) |
| AsyncTwins.md:66-67 | voice/stale | "next release (.5)" internal shorthand; claims | reword (depends on row 17) | docs / row 17 |
| Performance.md:119-122,346-349 | other | folding-off sentence reads as non sequitur | explain table predates default | docs |
| Tuning.md:6 | over-claim | "re-measured as the converter changes" vs table on 1.26.10.2 | "names the release and machine" | docs |
| Tuning.md:98-102,131-143,164-167,248-262,327-334,376-391,501-506,594-600 | figure | exact tables with no visible date/release | one dating sentence or captions | docs |
| Tuning.md:567-568 | figure | "(17 to 32 for 1,000 goroutines at 16)" | qualify or drop | docs |
| Tuning.md:613-621 | other | options table misses -stack-append (+ -inline-arrays, -probe-cache, -trimpath, -warn) | add | docs |
| ValidatedTestPackages.md:1321-1322 | figure | "other sixteen entries" vs 29 at :1047 | "its other entries" | docs |
| ValidatedTestPackages.md:1745,1752 | stale | "Go 1.26.10 test files"/"figures are Go 1.26.10's" | 1.26.11 or say re-read | docs |
| ValidatedTestPackages.md:834 | stale | "retires when M:N lands" — landed opt-in | "when goroutines no longer each take an OS thread by default" | docs |
| ValidatedModules.md:69,73 | voice | "orphaned", "ruled alternative reading" | plain words | docs |
| ValidatedTestPackages.md:1196,1254 | voice | "F15b:", "sweep host" | drop / "validation host" | docs |
| Roadmap.md:172,198-200,207,262-263,730 | release-day | "published release is 1.26.11.1", "for 1.26.11.2 no date yet" | add Roadmap + AsyncTwins to release-day pass | docs (release-day) |
| Tuning.md:8 | other | "keep the .NET defaults" — folding default overridden | reword | docs |
| Performance.md:285-288 | other | never says M:N is off in every column | add sentence | docs |

Unverified: Roadmap:535 `&db` pointer-to-pointer still unlanded; version number (GoBreakFloor already 1.26.11.2).
Release-notes step: DRAFT-news-next.md lacks range-over-func, cgo 4/4b/5, WaitGroup twin, folding default; marks landed items QUEUED (D6, -stack-append, numeric caster 067cccd25e, new<T> b297ccaa5e).

### Reviewer E: ConvertingAModule, BuildingGo2cs, DotnetTool, CommandLine, DiagnosticCodes, CONTRIBUTING, SECURITY, CoC, LICENSING, tour README

Clean: DotnetTool, SECURITY, CODE_OF_CONDUCT, LICENSING. Registry = table (0001-0021, 1000-1003, 2001-2017, 3001-3004); flags exist; toolchain pins go1.26.11; tour README matches start scripts and options.

| page:line | kind | finding | fix | class |
|---|---|---|---|---|
| BuildingGo2cs.md:25-28; CONTRIBUTING.md:75 | other | `go test ./...` likely exceeds default 10 min (CI -timeout 50m) and needs `dotnet tool restore` (apicompat in nugetgo suites) | add restore; `go test -timeout 60m ./...` | docs (inferred, not run) |
| BuildingGo2cs.md:32-33 vs CONTRIBUTING.md:72-77 | contradiction | "CONTRIBUTING says how to run behavioral tests" — no commands there; scripts need pwsh 7 | add both commands | docs |
| CommandLine.md:22-26 | example | `go2cs -stdlib` example without seeded -go2cspath clobbers hand-owned files | dev-only framing with seeded root | docs |
| CommandLine.md:268 | stale | -probe-cache "four targets" — five | edit clihelp/options.go:302 + go generate (TestCommandLinePageInSync) | needs-code (converter help text) |
| DiagnosticCodes.md:64 | other | GO2CS2017 row has 4 cells of 5 | add cell | docs |
| DiagnosticCodes.md:39,41,43 | voice | (E1), (N1), docs/phase4 record paths, GenTests sentence in visible text | remove | docs |
| DiagnosticCodes.md:12 | other | 2xxx = refusals only; 2007/2009/2012/2017 are warnings | "refuses or warns about" | docs |
| src/tour/README.md:51 | stale | global.json "pins" .NET 10 — minimum 10.0.400 latestMajor | reword | docs |
| BuildingGo2cs.md:76-77 | other | proof page link says "current figures"; 226/253 proof pages read Go 1.26.10 | wording now; re-validation is a run | docs / needs-run |
| ConvertingAModule.md:185-189,333-338,354-356 | voice | "1.26.11.1 or earlier" notes mid-walkthrough | current behavior in place, older notes at end | docs |
| CONTRIBUTING.md:71 | other | links CLAUDE.md (agent instructions with fleet process) for contributors | drop or point at coding-style.md | docs (owner call?) |
| DiagnosticCodes.md:51 | none | retired 2004 row required by registry guard | no change | - |

Outside pages: go.lib.twins.targets:40 copies GoTwinsForIface into GoTwinsIface, which go2cs-gen refuses with GO2CS0018 unless GoTwinsArm (TwinGenerator.cs:133) — documented consumer option may refuse. CHECK for row 17 / AsyncTwins.

## Links found dead or moved

- docs/NEWS.md:2491: `docs.microsoft.com/.../deploying/#publish-self-contained`. The page moved to Microsoft Learn and
  its anchor is now `#publish-as-self-contained` (fixed on this branch).
- Redirects that still answer 200: dotnet.microsoft.com/download, github.com/mozilla/diversity (now
  mozilla/inclusion, inside the Contributor Covenant text, kept verbatim), learn.microsoft.com without a locale.

— G (2026-11-29)
