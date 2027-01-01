# Validated Test Packages
<!-- {% raw %} — Jekyll/Liquid guard: this doc contains {{ sequences (Go template/composite syntax) that Liquid would otherwise parse or silently eat. Keep the matching endraw as the final line. -->

**What a row means.** Each package in the table below has had its own Go 1.26.12 test suite
converted to C#, built against the converted standard library, run, and compared with `go test`,
verdict for verdict. A package appears only when every `Test` function's result either matches Go's
or is disclosed, by its exact failure, as something the converted code does not do; a package that
almost passes never appears. [What "validated" means, and what it doesn't](Limitations.md#what-validated-means-and-what-it-doesnt)
says what that proves and what it does not.

## Where validation stands

> ### Phase 4 progress: **239 / 243 testable packages validated — 98.4%**
>
> **80,174 matching test verdicts · 365 disclosed** *(updated 2026-12-28 — grows as packages validate)*<!-- Until 2026-12-28 (sync 48 + 9 -> 49 + 8: TestMapClearOneAllocation passes on the map with Go's fields, issue 65; hosted run 52343381027): "80,173 matching test verdicts · 366 disclosed", updated 2026-12-22. --><!-- Until 2026-12-22 (reflect's TestValuePointerAndUnsafePointer/channel and /map disclosures retired): "80,170 matching test verdicts · 368 disclosed", updated 2026-12-17. --><!-- Until 2026-12-17 (reflect's TestPtrToGC disclosure retired: a defined pointer type is a struct over its box, so Convert(**uintptr -> *T) aliases): "80,169 matching test verdicts · 369 disclosed", updated 2026-12-09. --><!-- Until 2026-12-09 (reflect's TestStructOf and TestStructOfAnonymous disclosures retired): "80,167 matching test verdicts · 371 disclosed". --><!-- Until 2026-12-09, the go1.26.12 hop's hosted re-reads at 3c47b1b885 (net 506 -> 509, and the cryptotest importers crypto/hmac 202 -> 230, crypto/md5 14 -> 15, crypto/sha256 29 -> 31, crypto/sha3 54 -> 59, crypto/sha512 44 -> 48): "80,124 matching test verdicts · 371 disclosed". --><!-- Until 2026-12-09 (the go1.26.12 patch hop's H10 re-bank, and internal/mediatype banked at 6 + 1: mime 17 -> 14, crypto/sha1 13 -> 15, crypto/subtle 10 -> 11, crypto/tls 4920 -> 5030, net/http 1538 -> 1539, crypto/cipher 27289 -> 29896): "77,400 matching test verdicts · 370 disclosed", updated 2026-11-28. --><!-- Until 2026-11-28 (reflect's TestValuePointerAndUnsafePointer/pointer disclosure retired): "77,399 matching test verdicts · 371 disclosed", updated 2026-11-25. --><!-- Until 2026-11-25 (testing's TestTBHelper disclosure retired): "77,398 matching test verdicts · 372 disclosed", updated 2026-11-19. -->
>
> **Against the implementable set (243 − 4 excluded = 239): 239 / 239 — 100.0%.** Both ratios are always
> reported. The headline measures against every package that defines a `Test` function; this line
> measures against only those a faithful managed conversion can honestly validate at all.
>
> **Every implementable package is validated**; the four packages outside the 239 are listed, each with its
> reason, under [Excluded packages](#excluded-packages). Every row's columns are its own Windows measurement, read
> at Go 1.26.10, or at Go 1.26.11 or Go 1.26.12 for each package whose converted code or tests changed in that patch release.<!-- Until 2026-12-09 (the go1.26.12 hop): "or at Go 1.26.11 for each package whose converted code changed in that patch release." --> Every row was
> re-read at Go 1.26.11 (the 1.26.11.1 bank) at its banked count on every platform, except `runtime` on `osx-x64`
> (see the macOS line).
>
> **Windows on Arm64: 238 of 239 rows read, 231 at their win-x64 counts.** An Arm64 PC runs the Windows build that the
> packages ship, in an Arm64 process, and the readings compare it with Go's own Arm64 tests. `runtime` has no reading
> yet: one of its tests, a call back from C on a thread with almost no stack left, ends the run.
>
> **Linux: 237 of 237 applicable rows validated at their linux-x64 counts**<!-- 2026-12-09, until internal/mediatype's linux-x64 read (hosted, 3c47b1b885): "236 of 237". --><!-- Until 2026-12-09 (internal/mediatype, new at Go 1.26.12, banked on Windows; its Linux read is owed): "236 of 236". --> — 80,322 matching verdicts · 373 disclosed<!-- Until 2026-12-28 (sync 48 + 9 -> 49 + 8: TestMapClearOneAllocation passes on the map with Go's fields, issue 65; runtime 11094 + 67 -> 11095 + 66: TestMemmoveOverflow passes since a slice over mapped memory is as long as in Go; hosted run 52343376042): "80,320 matching verdicts · 375 disclosed". --><!-- Until 2026-12-27 (23 disclosures of syscall 42 + 17 -> 55 + 4, os/exec 88 + 1 -> 89 and crypto/x509 523 + 9 -> 532 retired: a Linux child takes every SysProcAttr field; hosted run 52061803601): "80,297 matching verdicts · 398 disclosed". --><!-- Until 2026-12-22 (the same two of reflect, 449 + 17 -> 451 + 15): "80,294 matching verdicts · 400 disclosed". --><!-- Until 2026-12-17 (reflect's TestPtrToGC disclosure retired on linux and darwin, 448 + 18 -> 449 + 17): "80,293 matching verdicts · 401 disclosed". --><!-- Until 2026-12-09 (reflect's TestStructOf and TestStructOfAnonymous disclosures retired): "80,291 matching verdicts · 403 disclosed". --><!-- Until 2026-12-09 (the go1.26.12 hop's hosted linux-x64 re-reads at 3c47b1b885: crypto/tls 4921 -> 5031, crypto/cipher 27289 -> 29896, net/http 1538 -> 1539, crypto/sha1 14 -> 15, mime 18 -> 15, net 597 -> 600, crypto/hmac 202 -> 230, crypto/md5 14 -> 15, crypto/sha256 29 -> 31, crypto/sha3 54 -> 59, crypto/sha512 44 -> 48, and internal/mediatype 6 + 1): "77,526 matching verdicts · 402 disclosed". --><!-- Until 2026-11-28 (reflect's TestValuePointerAndUnsafePointer/pointer disclosure retired): "77,525 matching verdicts · 403 disclosed". --><!-- Until 2026-11-25 (testing's TestTBHelper disclosure retired): "77,524 matching verdicts · 404 disclosed". --> · linux-arm64: 237 of 237 banked, 0 pending<!-- 2026-12-09, until the arch-both linux re-read of the twelve at 40e1022b87 (run 48297473413, every row validated on both RIDs): "225 of 237 banked, 12 pending". --><!-- Until 2026-12-09 (the twelve rows the go1.26.12 hop re-read on linux-x64 only wait for their linux-arm64 re-read): "236 of 236 banked, 0 pending". --><!-- 2026-11-25: 235 of 236, 1 pending, while testing waited for its linux-arm64 re-read after the TestTBHelper retirement. --> · 2 rows platform-exclusive (`linux: n/a`). (They are `internal/syscall/windows` and its child `internal/syscall/windows/registry`; the parent is Windows-exclusive by its own name, every source file is `*_windows.go`, and its layout-L3 csproj compiles nothing under `GoTargetOS=linux`.)
>
> **macOS: 237 of 237 applicable rows validated on Intel (`osx-x64`) and on Apple silicon (`osx-arm64`)**<!-- Until 2026-12-09 (internal/mediatype's darwin read, hosted, 3c47b1b885): "236 of 237". --> — at their osx-x64 counts, 76,544 matching verdicts · 364 disclosed<!-- Until 2026-12-28 (sync 48 + 9 -> 49 + 8: TestMapClearOneAllocation passes on the map with Go's fields, issue 65; hosted run 52343386706): "76,543 matching verdicts · 365 disclosed". --><!-- Until 2026-12-27 (os/exec's TestCredentialNoSetGroups and syscall's TestExecPtrace disclosures retired: a macOS child takes a user and a tracer; hosted run 52046962039, both RIDs): "76,541 matching verdicts · 367 disclosed". --><!-- Until 2026-12-22 (the same two of reflect, 449 + 17 -> 451 + 15): "76,538 matching verdicts · 369 disclosed". --><!-- Until 2026-12-17 (reflect's TestPtrToGC disclosure retired on linux and darwin, 448 + 18 -> 449 + 17): "76,537 matching verdicts · 370 disclosed". --><!-- Until 2026-12-09 (reflect's TestStructOf and TestStructOfAnonymous disclosures retired): "76,535 matching verdicts · 372 disclosed". --><!-- 2026-12-09, until the hosted darwin read of net and the cryptotest importers at 4418a5b0c5 (run 48278108140: net 553 -> 557, crypto/hmac 202 -> 230, crypto/md5 14 -> 15, crypto/sha256 29 -> 31, crypto/sha3 54 -> 59, crypto/sha512 44 -> 48): "76,491 matching verdicts · 372 disclosed". --><!-- Until 2026-12-09 (the go1.26.12 hop's hosted darwin re-reads at 3c47b1b885: crypto/tls 1394 -> 1504, crypto/cipher 27289 -> 29896, net/http 1538 -> 1539, crypto/sha1 13 -> 15, crypto/subtle osx-x64 10 -> 11 and osx-arm64 7 -> 8, mime 18 -> 15, and internal/mediatype 6 + 1): "73,767 matching verdicts · 371 disclosed". --><!-- Until 2026-11-28 (reflect's TestValuePointerAndUnsafePointer/pointer disclosure retired): "73,766 matching verdicts · 372 disclosed". --><!-- Until 2026-11-25: "73,765 matching verdicts · 373 disclosed"; testing reads darwin 81 + 4 after its TestTBHelper disclosure retired. --> · 2 rows Windows-only, the same two as Linux's `linux: n/a` rows, with no `darwin:` annotation. Each chip is compared with Go built for that chip; a row whose chips differ names both readings (see [Reading the table](#reading-the-table)). One cell is not re-validated at 1.26.11.1: `runtime`'s `osx-x64` reading is the 1.26.10.3 bank's. At 1.26.11.1 it read below its count twice, for two different causes (both recorded on the project's findings board on 2026-11-19)<!-- docs/phase4/BOARD-next-validation-candidates.md, the block "2026-11-19 — P5 (.4 final hosted re-bank at 280a01952c)"; the board is excluded from the site, so the link stays here -->, while its `osx-arm64` reading re-read at its count. Eighteen rows' `osx-x64` readings at 1.26.11.1 come from their sweep's PASS lines, which carry the count but no comparison record, because the hosted runner cancelled that job (DW-7).
>
> **Every package that applies to a platform is validated on it.** Windows, 239 of 239; Linux, 237 of 237 on x64 and 237 of 237 on Arm64; macOS, 237 of 237 on Intel and on Apple silicon.<!-- 2026-12-09, until the arch-both linux re-read at 40e1022b87 (run 48297473413): "Linux, 237 of 237 on x64 and 225 of 237 on Arm64;" and "The twelve rows still pending on Arm64 Linux are the ones whose tests changed at Go 1.26.12, including the new `internal/mediatype`. An Arm64-only read put each of them at its linux-x64 count, but a row banks on Arm64 only from one dispatch that reads both RIDs." --><!-- 2026-12-09, until the linux-arm64-only read at 4418a5b0c5 (run 48278078083, twelve PASS): "The twelve rows not yet re-read on Arm64 Linux are the ones whose tests changed at Go 1.26.12, including the new `internal/mediatype`." --><!-- 2026-12-09, until the hosted darwin read at 4418a5b0c5 (run 48278108140) set their segments: "The macOS readings of `net`, `crypto/hmac`, `crypto/md5`, `crypto/sha256`, `crypto/sha3` and `crypto/sha512` are their Go 1.26.11 counts; their tests grew at Go 1.26.12, and their macOS re-read is owed." --> The two packages missing from Linux and macOS are Windows-only.<!-- Until 2026-12-09 (the go1.26.12 hop's hosted re-reads at 3c47b1b885): "**Every package that applies to a platform is validated on it, except one new package that waits for its Linux and macOS reads.** Windows, 239 of 239; Linux, 236 of 237 on x64 and 236 of 236 on Arm64; macOS, 236 of 237 on Intel and on Apple silicon. The one not yet read off Windows is `internal/mediatype`, new at Go 1.26.12. The two packages missing from Linux and macOS are Windows-only." --><!-- Until 2026-12-09: "**Every package that applies to a platform is validated on it.** Windows, 238 of 238; Linux, 236 of 236 on x64 and 236 of 236 on Arm64; macOS, 236 of 236 on Intel and on Apple silicon. The two packages missing from Linux and macOS are Windows-only." --><!-- 2026-11-25, while testing's Arm64 Linux re-read was owed: "... or waits for a re-read there." with Arm64 at 235 of 236. --><!-- Until 2026-11-25: "**Every package that applies to a platform is validated on it.** Windows, 238 of 238; Linux, 236 of 236 on x64 and 236 of 236 on Arm64; macOS, 236 of 236 on Intel and on Apple silicon." -->

<!-- Updated 2026-11-19 (the 1.26.11.1 bank, all platforms; P5 assembly, COORD rulings 09:11Z on P5's b17b5b8aa8):
     every banked (row, RID) cell was re-read at master 280a01952c and reads its banked count, except runtime osx-x64,
     which is not banked at this bank and keeps its 1.26.10.3 reading (the darwin block below), so NO segment value
     moves on any platform and every figure above is unchanged. The cells are matched to their readings of record by
     docs/phase4/data/rebank-1.26.11.1/bank_check.py (1182 cells read: windows 238, linux-x64 236, linux-arm64 236,
     osx-x64 236, osx-arm64 236; 1181 banked and 1 ruled not banked, runtime osx-x64). It checks each count, not only
     each label, and was made to fail first on eight planted defects: six in the roster, a hosted matched count one
     below its roster count with its verdict left AT (archive/tar linux-arm64 98 to 97), and a linux disclosed count
     one below the banked + N plus the row's host-fatal entries (runtime/debug 2 to 1). The annotators cannot derive this bank's
     segments: annotate_linux.py refuses its single-RID mode on every row once the row carries a linux-arm64 note, and
     its --rids mode needs both linux RIDs from one dispatch, which this deal did not read (PLAN-rebank-1-26-11-1.md).
     The guard's evidence declarations are unchanged. The columns sentence read "... in that patch release." alone
     until this bank. -->
<!-- Updated 2026-11-19 (the 1.26.11.1 bank, windows): i9-S 182 rows (claude/i9-rebank-12611-win @ 33a4053bc0), G-S
     53 (claude/g-rebank-dot4-final-gs @ a85c800ad3), H-S-F runtime 11083 (claude/h-rebank-12611-final-win @
     5af1d78ab8), R-S crypto/tls 4920 (claude/r-rebank-12611-final @ 61c83c1c59), net 506 + 3 on a GitHub-hosted
     runner (GH-S, run 44449778232): all PASS at their banked counts. Evidence docs/phase4/rebank-1.26.11.1/sweep and,
     for GH-S, docs/phase4/data/rebank-1.26.11.1/hosted-280a01952c. i9-S internal/syscall/windows reads real_drift 1:
     the known exec_windows_test.cs.auto review sibling (+1/-1), restored by the sweep, not corpus drift. -->
<!-- Updated 2026-11-19 (the 1.26.11.1 bank, linux): linux-x64 on the lanes, P1-1 109 rows (claude/p1-rebank-final-p1-1
     @ 55bcb1a5b6), P2-1 52 (claude/p2-rebank-12611-final-p2-1 @ a35410543f), P4-1 59 (claude/p4-rebank-12611-final-p4-1
     @ a2e83a280c), RWSL-1 14 (claude/r-rebank-12611-final @ 61c83c1c59), all PASS (docs/phase4/rebank-1.26.11.1/linux).
     net reads 597 + 3 from the hosted linux-x64 read HX-NET (run 44459492597), COORD's read of record after R-WSL's
     read was ruled host network (043546Z); os reads 3840 + 2 on the hosted HX-1 (run 44449785789). linux-arm64: all
     236 rows hosted (AR-1 to AR-17, docs/phase4/data/rebank-1.26.11.1/hosted-280a01952c, claude/p5-rebank-12611-final
     @ c0afd5d29b), each at its note's reading. -->
<!-- Updated 2026-11-19 (the 1.26.11.1 bank, darwin): all 236 rows on both RIDs, hosted (DW-1 to DW-14 and the declared
     re-reads DW-1R, DW-5R and DW-7R; evidence docs/phase4/data/rebank-1.26.11.1/hosted-280a01952c, claude/p5-rebank-12611-final
     @ c0afd5d29b). annotate_darwin.py over those lines: 216 of 236 rows 0 change; the other 20 differ by the evidence's
     shape, never its count: 18 rows whose osx-x64 reading of record is the cancelled DW-7 job's PASS lines (COORD
     060123Z; ev/XDW-7.tsv), internal/trace (the annotator has no host-conditional rule; the row banks its floor, 187,
     and was read twice: DW-7 read osx-arm64 186 + 1 (TestTraceCPUProfile/AsyncPreemptOff fired) and has no osx-x64
     record, the job being cancelled; DW-7R, the reading of record on both RIDs, read osx-x64 186 + 1
     (TestTraceCPUProfile/Default fired), absorbed by Test-HostConditionalDisclosureDelta, and osx-arm64 187) and runtime (below). net reads
     553 + 3 on both RIDs from DW-5R, read with the sweep's dns option as the banked segment was. runtime: osx-arm64
     re-read 11063 + 57 (DW-1R, run 44464066634); osx-x64 is NOT re-validated at 1.26.11.1 (DW-1 44449541821: the Go
     oracle failed TestPingPongHog; DW-1R: TestChanSendBarrier and TestChanSendSelectBarrier hit the 60 m per-test
     deadline, 3600 s each), COORD 085746Z and 09:11Z, BOARD 2026-11-19. Its segment keeps the 1.26.10.3 reading, and
     the macOS line says so. The macOS line's sums are each segment's osx-x64 reading (Get-DarwinHeaderPopulation in
     src/check-roster-format.ps1, asserted by its fixture), so crypto/subtle, whose segment headlines osx-arm64
     7 + 3 with osx-x64 10, counts 10 + 0: 73,765 and 373, where summing each segment's headline reading gives 73,762
     and 376. Unchanged by this bank (P3 review, 2026-11-19). -->

<!-- Added 2026-11-16 (user-facing docs audit, section 3 (a) and (b); COORD 2026-11-16 00:18Z): the macOS line and the
     parity sentence. src/check-roster-format.ps1 (Get-DarwinHeaderPopulation) derives every number in both: the macOS
     validated count is the applicable rows carrying a darwin: segment, its denominator the table minus the Windows-only
     rows (the linux: n/a rows), its verdict sums each segment's osx-x64 reading (the note's where osx-arm64 headlines),
     and the parity sentence's Windows, Linux and macOS figures are the counts the guard already derives for the lines
     above. The audit draft spelled the Windows-only rows as `darwin: n/a`; the roster carries no darwin: n/a annotation
     (those two rows simply have no darwin: segment), so the line says what the table holds. The columns sentence was
     "Every row's columns are its own Go 1.26.10 Windows measurement."; at this tree the guard reads 11 rows banked
     against their go1.26.11 proof page (the packages the 1.26.10 -> 1.26.11 hop changed, merge ffaafa144f) and 227
     at go1.26.10. -->

<!-- Updated 2026-11-11 (S7-a, the linux two-RID grammar; COORD 2026-11-11, DATA-la64-s7-bank-plan.md 2.4): the Linux
     line states one population per RID. Its counts are the linux-x64 bank's, named so ("at their linux-x64 counts"
     replaces "at their Linux counts"), and linux-arm64 has its own clause, derived by the roster guard from the
     segments' per-RID notes: no row carries a linux-arm64 reading yet, so 0 of 236 banked, 236 pending. -->

<!-- Updated 2026-11-12 (S7 wave 1, the first linux-arm64 bank; P2, COORD rulings R1-R3 of 2026-11-12): 114 rows carry a
     linux-arm64 reading, derived by annotate_linux.py --rids from the seven wave 1 dispatches at master 06610aaa65
     (runs 43151871852, 43151877722, 43151882036, 43151886546, 43151891055, 43151896336, 43151902079; evidence in
     docs/phase4/rebank-1.26.10.4/linux-arm64/evidence). 110 EQUAL; internal/cpu ARCH-COUNT (9 -> 2); runtime ARCH-NAMES
     (R1: 11093 + 64, the per-arch names TestHasAVX, TestMemmoveOverflow, TestStartLineAsm and the TestVDSOHash symbol
     subtests); internal/runtime/gc/scan RULED ARCH-COUNT (R2: 3092); syscall HOST-EQUAL (R3: 50 + 9 on both hosted
     legs). Two rows read and pending: internal/poll (the 45m sweep budget against the 30m per-test deadline; A-7R
     re-reads it) and internal/zstd (TestAlloc runs where the host has zstd; the deferred pin moves to linux under the
     ten-read rule). The linux-x64 readings are unchanged. Record: DATA-la64-s7-bank-plan.md section 12. -->
<!-- Updated 2026-11-12 (P2, COORD rulings of 06:04Z on the re-reads): 116. internal/poll banks EQUAL at 12 + 1 from the
     A-7R re-read (run 43161387949, sweep-shard timeout=30m, evidence W1-A7R.tsv, which supersedes W1-A7 for the row):
     both legs read the disclosed TestSplicePipePool signature, so wave 1's red was the 45m budget, not a hang.
     internal/zstd banks HOST-EQUAL, class host-tool ($LinuxRidHostEqual): its ten reads with the pin scoped to linux
     (runs 43161391741 to 43161429556) read 535 + 1 on all 20 legs, TestAlloc at 274,495 allocations per run; the
     roster's linux-x64 536 stays, read on a host with no zstd binary. Evidence W1-A9R.tsv is Z01, superseding W1-A9;
     all ten are in docs/phase4/la64-s7/w1-reads/zstd-ten-reads.tsv. The re-reads ran at claude/p2-s7-sweep-timeout a31cb64783,
     whose converted tree is master 06610aaa65's: the seat changes only the workflow and the zstd pin. -->
<!-- Updated 2026-11-13 (C1, S7 wave 2): 196. Wave 2 (six sweep-shard dispatches, A-3 43187241199, A-10 43187245505,
     A-5 43187250866, A-11 43187255453, A-14 43187259744, A-15 43187264663, every head 4efe149858; DUMPPROOF control,
     prove and recheck PASS on all 12 legs) banks all 80 of its rows at linux-arm64: 77 EQUAL; crypto/sha1 and
     go/internal/gcimporter ARCH-COUNT (absent exactly TestOutOfBoundsRead, and the two amd64-only std packages of
     TestImportStdLib); debug/buildinfo ARCH-NAMES (R1: its TestReadFile subtests are named by GOARCH, 212 at arm64
     against 211, same_names yes on both legs). No hosted linux-x64 line differs from the roster, so nothing is held.
     The three job reds (A-3, A-5) are the sweep's COUNT word against the banked linux-x64 count on those three rows:
     instrument, not product. Evidence W2-A3/A5/A10/A11/A14/A15.tsv, written by collect.py; segments written by
     annotate_linux.py --rids --write. Read and scored in DATA-la64-s7-bank-plan.md section 13. -->
<!-- Updated 2026-11-13 (C1, S7 wave 3): 236, linux-arm64 complete. Wave 3 is two sweep-shard dispatches: A-4 43353297697
     and A-1 43353301832. Both heads read 7c7dc687f8, and DUMPPROOF control, prove and recheck PASS on all 4 legs.
     Its 40 rows all bank EQUAL at linux-arm64, and the hosted linux-x64 leg reads the roster's count on every one, so
     nothing is held. Both runs ended green. Evidence: W3-A4.tsv and W3-A1.tsv, written by collect.py. The segments
     were written by annotate_linux.py --rids --write, and its second dry run changes 0 rows. Read alone: i9 had no
     live session (COORD, 2026-11-13). Scored in DATA-la64-s7-bank-plan.md section 14. -->

<!-- Updated 2026-11-08 (the 1.26.10.3 bank, windows): crypto/tls moves 1393 + 2 -> 4920 + 1, its full-count read
     on R-LAPTOP at 30ad20e17e (claude/r-rebank-1263-tlswin @ 473cc4d8e9: TestBogoSuite pass|pass with its 3,527-name
     block, TestWeakCertCache the one disclosed; the host-limit entry stays and reads orphaned), landed with
     claude/g-bogo-blocksize (the 3527 block and its ceiling guard) and the full-matrix page. Every other windows row
     read at its banked count at 72043c1a66: i9-S 182, H-S 55, and net 505 on a GitHub-hosted runner (GH-S, run
     42476581291). Until then the line read "**73,854 matching test verdicts · 373 disclosed**". -->

<!-- Updated 2026-11-08 (the 1.26.10.3 bank, darwin): annotate_darwin.py over docs/phase4/rebank-1.26.10.3/darwin
     (C1, claude/c1-rebank-1263-darwin @ a8d7036ab0, at 72043c1a66; the reread/ wave at 30ad20e17e), with the six relay
     cells read from the run artifacts: runtime/pprof gains darwin: 146 + 9 (TestVMInfo's darwin host-identity entry
     fires, the ninth beside windows' eight) and testing gains darwin: 80 + 5. go/internal/gcimporter, debug/buildinfo
     and net/http/pprof lose their segments, class (s) (see each row). internal/synctest (c, the thread cap),
     internal/trace (route 1 not met) and syscall (the reinterpret seam) stay darwin-unbanked.
     The two slots, settled by COORD (2026-11-08 19:34Z): runtime gains darwin: 11062 + 58 from C1's declared
     re-read SIG-1R (run 42504958622 at 30ad20e17e, both RIDs validate; the oracle passes TestPingPongHog;
     claude/c1-rebank-1263-darwin @ 85695fcb8c). net does NOT bank darwin at .3: the public-resolver read (run
     42513405068) validates osx-x64 552 + 3, and osx-arm64 fails on TestUDPZeroByteBuffer (u); pass on both RIDs is
     required (see the row). -->

<!-- Updated 2026-11-10 (the arch-count form, darwin; COORD ruling): go/internal/gcimporter gains darwin: 636 (osx-x64;
     osx-arm64: 634) from the 279 re-read (reread/GOARCH-279.tsv), whose osx-arm64 line now NAMES its two missing verdicts
     in a new `absent` column. The roster guard and annotate_darwin.py gain the form together: unequal verdicts on the two
     RIDs, equal disclosed share, every missing verdict named once, else refused by name. RID-generic, for S7. -->

<!-- Updated 2026-11-10 (os linux re-bank, COORD ruling: HOST): os moves linux: 3831 + 2 -> 3840 + 2 by annotate_linux.py
     over docs/phase4/rebank-1.26.10.3/linux, whose reread line C1-R.tsv is os-matrix run 42764020381 at 9b8af3bd30 on
     the hosted linux-x64 runner. The +9 is the host, not a landing: the control at 2e3c8dd78b (run 42764017334) reads the
     identical verdicts there. G-WSL's 3831 + 2 and P1's pre-fix 3833 are named on the row as the other hosts. Until
     then the Linux line read "77,498 matching verdicts · 404 disclosed". -->
<!-- Updated 2026-11-10 (batch 279 bank re-read, darwin; COORD): one os-matrix sweep-shard, run 42740799606 at master
     9b8af3bd30, both RIDs, evidence docs/phase4/rebank-1.26.10.3/darwin/reread/SIG-1R2.tsv, SIG-2R2.tsv and GOARCH-279.tsv:
     - runtime: darwin 11062 + 58 (osx-x64; osx-arm64: 11063 + 57). G's (F) matches TestFunctionAlignmentTraceback on
       osx-arm64; its disclosure stays for osx-x64.
     - debug/buildinfo 211 and net/http/pprof 15 bank darwin again on both RIDs (G's GOARCH seat), retiring class (s).
     - syscall: darwin 32 + 1 on both RIDs, re-read at master (SIG-2R2, extending SIG-2R), as the 2026-11-09
       amendment below banked it from the seam's head.
     - go/internal/gcimporter reads 636 of 636 (osx-x64) and 634 of 634 (osx-arm64), 0 divergent on both. osx-arm64
       lacks exactly TestImportStdLib/internal/runtime/startlinetest and TestImportStdLib/runtime/race/internal/amd64v1,
       the two amd64-only std packages. It carries NO segment yet: the guard has no form for RIDs whose verdict COUNTS
       differ with nothing divergent (arch-strict requires equal verdicts), which is held for a ruling. -->

<!-- Updated 2026-11-09 (post-.3 bank amendment, darwin; COORD ruling BANK): syscall gains darwin: 32 + 1 on both
     RIDs. The reading is os-matrix sweep-shard run 42664200286 at claude/c1-reinterpret-seam d86dfc19ba, evidence
     docs/phase4/rebank-1.26.10.3/darwin/reread/SIG-2R.tsv, whose stem supersedes SIG-2 for this row in the reread wave.
     The .3 blocker above, the TestGetdirentries residue, is closed by the reinterpret seam (ACCEPTED for batch 279):
     copy through a Go-layout view of a reference-bearing struct now decodes the record instead of panicking. The
     segment is only true of a tree that carries the seam, so this record lands with or after it. -->

<!-- Updated 2026-11-09 (post-.3 bank amendment, darwin; COORD ruling "bank as read"): net gains
     darwin: 551 + 4 (osx-x64; osx-arm64: 552 + 3). The reading is run 42617546338 at e45fd4feb5, both RIDs, with the
     sweep-shard dns option (Cloudflare's and Google's public resolvers in place of the hosted image's), evidence
     docs/phase4/rebank-1.26.10.3/darwin/reread/NET-DNS.tsv. Both blockers above are closed:
     - osx-arm64's TestUDPZeroByteBuffer: the recvfrom source decode, batch 271.
     - the NXDOMAIN keys: the image's resolver answers invalid.invalid with SERVFAIL after about 30 s (capture run
       42601126242; BOARD 2026-11-09, C1).
     osx-x64 carries TestDialerFallbackDelay's darwin timing entry, which fired on osx-arm64 at .3 and on osx-x64
     here. It is a disclosed timing class on either RID, so the arch-strict form banks osx-x64 with osx-arm64 as its
     note (see the row). -->

<!-- Updated 2026-11-08 (the 1.26.10.3 bank, linux): annotate_linux.py over docs/phase4/rebank-1.26.10.3/linux at
     72043c1a66 (RWSL-1 and RWSL-2 on R-WSL, P1-1, P1-2, P2-1, P2-2): crypto/tls moves 1394 + 1 -> 4921 (TestBogoSuite
     completes on R-WSL, so its host-limit disclosure reads orphaned; COORD ruling) and net moves 593 + 3 -> 596 + 3
     (the IPv6-host form, R-WSL; COORD ruling). Held by the annotator, segments kept: os and os/signal (P1-1's
     pre-fix DIVERGED readings, superseded by G-WSL's DEFAULT-shape re-read at 30ad20e17e, which reads both at
     their segments) and internal/runtime/gc/scan (P1-2's AVX-512 host reading, recorded and not banked; G-WSL reads
     3095). syscall stays 42 + 17 (P1-2), G-WSL's 40 + 19 being a host-privilege property (COORD ruling). Until then
     the Linux line read "73,968 matching verdicts · 405 disclosed". -->

<!-- Updated 2026-11-03 (the 1.26.10.2 bank of record, windows): testing moves 83 + 2 -> 82 + 3, TestTBHelper
     disclosed under its structural Release-only entry (3b9a3d7209; BOARD 82b7347b11), read at the freeze tip
     d9dd8f5499 by the re-pass (H-S, claude/h-sweep-1262c @ 6b3fec77e5). Every other windows row read at its
     banked count. Until then the line read "**73,855 matching test verdicts · 372 disclosed**". -->

<!-- Updated 2026-11-03 (the 1.26.10.2 bank of record, linux, first fold): annotate_linux.py over
     docs/phase4/rebank-1.26.10.2/linux, P2-1 (claude/p2-linux-1262c @ 0ca7c37d80) and GWSL-1
     (claude/g-linux-1262c @ f32d197647), both at d9dd8f5499: log 24 and internal/coverage/cfile 16 restore their
     segments, and runtime moves 11091 + 70 -> 11094 + 67 (73 listed less 6 host-fatal in scope). net is HELD at
     596 + 3 (DIVERGED in GWSL-1, pending COORD's ruling). Until then the Linux line read "**Linux: 233 of 236
     applicable rows validated at their Linux counts** — 73,680 matching verdicts · 405 disclosed". -->

<!-- Updated 2026-11-03 (the 1.26.10.2 bank of record, linux fold 3): P2-2 (claude/p2-linux-1262c @ 068c6f4e7d) at
     d9dd8f5499: math/big restores linux: 249 + 2, and testing moves linux: 83 + 2 -> 82 + 3 (the TestTBHelper class
     the bank moves on every OS). runtime/pprof holds at 148 + 8. net stays HELD at 596 + 3, pending COORD's ruling.
     Until then the Linux line read "**Linux: 235 of 236 applicable rows validated at their Linux counts** — 73,723
     matching verdicts · 402 disclosed". -->

<!-- Updated 2026-11-03 (the 1.26.10.2 bank of record, linux, net): net moves linux: 596 + 3 -> 593 + 3 at P2's
     clean re-read (claude/p2-net-1262c @ 3e25685de7), COORD's ruling; see the row. Until then the Linux line read
     "**Linux: 236 of 236 applicable rows validated at their Linux counts** — 73,971 matching verdicts · 405
     disclosed". -->

<!-- Updated again 2026-11-03 (the 1.26.10.2 bank seat 2): math/big's TestMulUnbalanced disclosure retired as
     passing. math/big moves 248 + 3 -> 249 + 2. Its linux and darwin segments are removed (see the row), and the re-pass
     restores them. Until then the line read "**73,854 matching test verdicts · 373 disclosed**", and the Linux line
     read "**Linux: 234 of 236 applicable rows validated at their Linux counts** — 73,928 matching verdicts · 408
     disclosed". -->

<!-- Updated 2026-11-03 (the 1.26.10.2 pre-refreeze bank seat): seven disclosures retired as passing:
     log TestDiscard; runtime TestUserArenaLiveness/Free and /Finalizer, with their parent riding them;
     Test64BitReturnStdCall and TestRegisterClass; internal/coverage/cfile TestIssue59563TruncatedCoverPkgAll;
     and reflect TestAlignment. Two windows rows move: log 23 + 1 -> 24, runtime 11080 + 66 -> 11083 + 63.
     reflect (445 + 21) and cfile (16) do not, because those pins were already idle on windows. Until then the line
     read "**73,850 matching test verdicts · 377 disclosed** *(updated 2026-10-25 — grows as packages
     validate)*". The Linux line moves with it: log and internal/coverage/cfile lose their linux segments, which the
     re-pass restores, so it read "**Linux: 236 of 236 applicable rows validated at their Linux counts** — 73,966
     matching verdicts · 410 disclosed". -->

<!-- Reworded 2026-10-26 (owner ruling OQ-1: user-facing docs carry no fleet language). Until then the
     paragraph above the Linux line read "**Every implementable package is banked**, the 13 rows new at
     go1.26.10 and `internal/unsafeheader`'s rejoin among them; ... Every row's columns are its own go1.26.10
     windows reading." The campaign history behind every visible sentence on this page is kept in comments
     beside it. -->

<!-- Corrected 2026-10-26 (COORD, R's finding; claude/g-disclosed-divergent). Before it the Linux line counted 423
     disclosed: the linux loops' TSVs record len(comparison.disclosed), the disclosure LIST, which the converter
     builds as the disclosed-divergent set PLUS every host-fatal name in scope (testConversion.go, hostFatalNames:
     tests run on neither side, with no verdict). The roster banks the summary's "K disclosed-divergent". Exactly
     three manifests carry host-fatal entries, and all three rows read linux by such a TSV: runtime 11,091 + 76 ->
     + 70 (6 host-fatal), runtime/pprof 148 + 14 -> + 8 (6), runtime/debug 8 + 2 -> + 1 (1): -13 disclosed, matching
     unchanged. Darwin's runtime/debug read the same way (8 + 2 -> 8 + 1); the darwin TSVs carry `divergent` and
     `new`, and their difference is the divergent count. annotate_linux.py and annotate_darwin.py now compute it. -->

<!-- Superseded 2026-10-26 (the final re-read's RWSL-R, claude/r-reread-final-rwsl 7f66ed9ab6). Before it the Linux line
     counted 73,685 matching verdicts and 420 disclosed, with runtime still to read. RWSL-R read runtime 11,091 + 76
     (was 10,810 + 73, its go1.24.13 annotation): +281 matching, +3 disclosed, by annotate_linux.py. net/http and
     crypto/tls read their annotations unchanged. Every linux annotation is now a go1.26.10 reading. -->

<!-- Superseded 2026-10-26 (the final re-read's P1-R, claude/p1-reread-final 1928bd9f94, L3 settled). Before it the
     Linux line counted 73,626 matching verdicts and 429 disclosed, and named log/slog, testing and runtime as still
     to read. P1-R read log/slog 228 + 21 (was 199 + 17) and testing 83 + 2 (was 53 + 15): +59 matching, -9 disclosed,
     by annotate_linux.py. -->

<!-- Superseded 2026-10-26 (the go1.26.10 re-bank's linux annotation leg for the L1 and L2 rows, G,
     claude/g-darwin-annotation-dw2, PLAN-rebank-go126.md 13.3 step 2). Before it the Linux line counted 235 of 236
     applicable rows, 70,210 matching verdicts and 420 disclosed, and said the linux re-read waves still re-read 39
     rows. The L1 and L2 legs' evidence (P2-L1, P1-L2, P2-L2, RWSL-L2, P1-L2-poll under
     docs/phase4/h10-evidence/go1.26.10/linux/) re-annotated 25 rows and gave internal/syscall/unix its first
     annotation, by annotate_linux.py (each row's latest declared wave, its last line, PASS only): +3,416 matching
     verdicts, os alone +2,919 (912 -> 3,831), and +9 disclosed. Three rows read non-PASS in their latest wave and
     are held for the final re-read: log/slog and testing (L3) and runtime. -->

<!-- Superseded 2026-10-25 (the go1.26.10 re-bank's second windows wave, W2, G's roster commit on
     claude/g-w2-roster, over the linux annotation leg). After W1 the header counted 67,573 matching verdicts and
     386 disclosed, with 37 rows still carrying go1.24.13 columns. W2 banked those 37 from their own go1.26.10
     readings under the relabelled manifests (i9 3ca41123c8, G 0fc668938e, H f40dba2528, net on G-LAPTOP
     e1512f4611): +6,277 verdicts, most of them os's new TestRootMulti* families (1,106 -> 6,826), and -9
     disclosed, the relabel's retirements and re-signs among them. strconv fell 55 -> 39 as 16 of its tests moved
     to internal/strconv, which now reads its own 47 (plan §6). The row count, both ratios and the linux line (the
     linux leg's, below) are unchanged by W2. -->

<!-- Superseded 2026-10-25 (the go1.26.10 re-bank's linux annotation leg for the rows that bank from pass 1,
     COORD, claude/coord-linux-annot). Before it the Linux line counted 222 of 236 applicable rows, 69,617 matching
     verdicts and 392 disclosed, every annotation at its go1.24.13 count. The leg re-annotated 196 rows from their
     PASS-1 linux readings at the freeze f8fe15c97e (shard TSVs under docs/phase4/h10-evidence/go1.26.10/linux/,
     crypto/x509 from its SSL_CERT_FILE-unset re-read), 13 of them annotated for the first time. The plan's list
     (pass2/linux-annotate-from-pass1.txt at ca5be3f154) names 200 rows; the other 4 are exclusion-ledger rows
     with no table row to annotate. -->

<!-- Superseded 2026-10-25 (the go1.26.10 re-bank's first windows wave, W1, G's roster commit on
     claude/g-w1-roster). Before W1 the header counted 224 / 242 = 92.6% as of 2026-10-25, 69,777 matching verdicts
     and 373 disclosed, 224 / 237 = 94.5% as of 2026-10-25 against 5 exclusions, 13 candidates, and linux 222 of 222. W1 banked 205 rows
     from their own go1.26.10 readings (i9 0c309d1ea9, G 501cdd1215, R 22a600f78b, H 6df56418e5): the 13 new
     rows joined, internal/unsafeheader rejoined from E3, and crypto/hpke and internal/trace/internal/tracev1
     replaced their inheritance anchors with their own readings. The verdict sum FELL by 2,204 although the
     rows grew: crypto/tls alone moved 4,759 -> 1,393 (its BoGo fan-out withdrawn on the banking host; the row
     says why). The linux line's numerator and sums are unchanged; its denominator grows by the 14 joining rows,
     whose linux annotations bank in the linux leg. -->

<!-- Superseded 2026-10-25 (the go1.26.10 H10 roster seat, G, claude/g-roster-seat-go126). Before the seat
     the header counted 225 rows validated against a go1.24.13 denominator of 230 testable packages, all 225
     of the implementable set (5 excluded), with no candidate remaining, and 223 linux-applicable rows, all
     validated at their linux counts. The seat retired
     four relocation sources, banked three successors by inheritance and had go/ast absorb the fourth anchor,
     so the verdict and disclosure sums are unchanged. The denominator is the go1.26.10 population (242). -->

<!-- Superseded 2026-09-24 (H12 C5; the 1.24.13.1 announcement's Piece 5(a), owner-accepted r3 at
     claude/coord-handover 77f85249fe). From 2026-09-22 until the H10 close re-banked every row at its
     own go1.24.13 counts, the header paragraph above read as follows (blockquote markers dropped):

     **The package count moved 204 → 203 on 2026-09-22, by the H10 relocation and nothing else.** Ten
     banked rows have no package at their banked path at go1.24.13 and retired; nine of their successors
     banked by inheritance, carrying those rows' own 1.23.12 anchors. The verdict and disclosure sums
     above are unchanged, which is what an inheritance bank means, and the Linux line below moved with
     the retired rows' own annotations. The per-row arithmetic is in
     [The H10 relocation map](#the-h10-relocation-map); every figure in this block is recomputed from
     the table by [`src/check-roster-format.ps1`](../src/check-roster-format.ps1), which fails when the
     two disagree — and the one figure the table cannot know, the denominator, is checked against the
     enumerated population file instead, along with every banked and excluded row's membership in it.
-->

<!-- Provenance, 2026-09-30: until this date the Linux line's parenthetical read "(`internal/syscall/windows`
     joins its own child `internal/syscall/windows/registry` in that second class on this bank: Windows-exclusive
     by its own name, every source file `*_windows.go`, and its layout-L3 csproj compiles nothing at all under
     `GoTargetOS=linux`. It is permanently inapplicable rather than not-yet-measured, so neither the numerator
     nor the applicable denominator moves.)" The permanently-inapplicable clause is stated once, in the
     `linux: n/a` note under Reading the table. -->

<!-- Provenance, TRAIN K 2026-10-01: `runtime` banks at 10819 + 71 and `runtime/pprof` at 145 + 7, and
     `os` re-banks 1105 -> 1106 + 2 (TestRemoveAllWithExecutedProcess), measured at the TRAIN K head
     8b5396a1a6 on windows (Release, tiering off). Linux annotations as read for TRAIN K (P2, linux,
     Microsoft .NET 10.0.12): runtime 10810 + 73 at the union 4016a2269c -- at the final head the row read one
     red, TestTracebackSystem/panic, on a loaded box, ruled golib's pre-existing 200 ms deadlock-grace race
     (the child's 'go child(); select {}'), which the head's diff does not touch and TRAIN L's checkdead seat
     removes; runtime/pprof 147 + 7 at the final head. os's is unchanged (the test is exec_windows_test.go). The header
     is recomputed from the table: 223 -> 225 rows; 58,812 + 10,819 + 145 + 1 = 69,777 matching;
     295 + 71 + 7 = 373 disclosed; linux 221 -> 223 of 223 applicable, 58,660 + 10,810 + 147 = 69,617
     matching, 312 + 73 + 7 = 392 disclosed. Until this date the line after the implementable set read:
     "**The two left to validate:** `runtime` and `runtime/pprof` (see
     [The 230 at the H10 close](#the-230-at-the-h10-close-go12413-2026-09-23))." -->

<!-- Provenance, TRAIN L 2026-10-02: the Linux `runtime` annotation, 10810 + 73, now stands at TRAIN K's final
     head as well as at the union the block above names. P2's second full linux row at 8b5396a1a6 (Release,
     tiering off, Microsoft .NET 10.0.12, go1.24.13) validates 10810 + 73 (17 skipped identically on both
     sides, 297 disclosed-unsupported declarations excluded; 10,883 verdicts on each side), with no C# verdict
     moving against the union row; TestTracebackSystem/panic failed inside its disclosure on that run. TRAIN L
     carries the checkdead seat the block above names. No count in the table or the header changes. -->

<!-- Provenance, darwin pilot 2026-10-03 (C1; COORD rulings 09:17 and 09:50): ten rows carry their first `darwin:`
     annotation, each equal to the row's banked count. Measured on the hosted mac legs, macos-15 (osx-arm64) and
     macos-15-intel (osx-x64), by os-matrix sweep-shard at master 8f46a9adae (Release, tiering off, go1.24.13), in
     three runs: 37111418980 ("container/"), 37111465271 ("unicode"), 37112360853 ("hash/"). THE AGREEMENT RULE: one
     `darwin:` key covers both architectures, so a row banks only when arm64 and x64 agree verdict for verdict; a
     disagreement is a finding, never a bank. Per row, arm64 / x64 (the artifacts expire after 7 days, so the counts
     are recorded here): container/heap 7 / 7, container/list 10 / 10, container/ring 8 / 8, unicode 28 / 28,
     unicode/utf16 8 + 1 / 8 + 1, unicode/utf8 14 + 1 / 14 + 1 (as first read at 172d437e66, run 36953172666),
     hash/adler32 2 / 2, hash/crc64 5 / 5, hash/fnv 19 / 19, hash/maphash 59 / 59 -- every row PASS on both legs.
     hash/crc32 is NOT banked: x64 PASS 10, but arm64 cannot build its test host, because -tests defaults -platforms
     to the converter binary's own GOARCH and so re-emits the package for darwin/arm64, which the committed corpus does
     not carry (CS0111 x6, reproduced; the remedy is its own seat, claude/c1-tests-corpus-arch). Each run's tracked
     diff reproduces, file for file, on a GOOS=windows re-emit at 8f46a9adae: M13's standing -tests staleness, not darwin
     divergence. No count in the table or the header changes; a derived header Darwin line is the bank step's own later
     guard change. -->

<!-- Provenance, arch-strict darwin banking 2026-11-07 (C1; COORD ruling (1), 2026-11-06). THE AGREEMENT RULE above
     gains one arm: since batch 208 the oracle runs at each RID's own arch, so a row's two RIDs can differ in exactly
     the tests disclosed on one of them. Such a row banks that RID's reading with the other RID's as a derived per-RID
     note, and only when the whole difference is disclosed: check-roster-format.ps1 section 2h
     (Get-DarwinArchStrictReading) and annotate_darwin.py apply one rule, and the sweep reads the note on the RID it
     names. First row: crypto/subtle, darwin: 7 + 3 (osx-arm64; osx-x64: 10), from the native-oracle evidence wave
     (C1-NO1.tsv, run 42261290086 at 8fba1e6e7). On osx-arm64 Go has DIT, so its three DIT tests run and pass while
     the converted side skips them (HasDIT is held false because .NET exposes no PSTATE.DIT control), disclosed as
     platform-skip. On osx-x64 Go has no DIT either, so the three tests skip on both sides and read 10 matched; the
     disclosure entries are unused there. -->

<!-- Provenance, darwin wave 2 2026-10-03 (C1; COORD rulings 11:20 and 11:59): twelve more rows carry their first `darwin:` annotation,
     each equal to the row's banked WINDOWS count -- bytes included: darwin reads 83 + 6, as windows, not linux's 87 + 6, because the four
     linux-extra verdicts do not exist on darwin. Measured on both hosted mac legs (osx-arm64, osx-x64) by os-matrix sweep-shard in ONE
     run, 37119463439, on claude/c1-sweep-shard-list 091d4968c4 (master 8f46a9adae + the CI commit), exact names. Per row, arm64 / x64:
     strings 69 / 69, bytes 83 / 83, strconv 55 / 55, sort 63 / 63, path 9 / 9, text/tabwriter 3 / 3, encoding/hex 12 / 12, math/bits
     26 / 26, encoding/base32 26 / 26, encoding/base64 17 / 17, html 3 / 3, index/suffixarray 12 / 12 -- every row PASS on both legs, so
     the agreement rule holds. Those counts are MATCHED counts only: a row with no darwin key was scored against the windows columns,
     where the sweep does not check the disclosed count. The disclosed halves (strings + 4, bytes + 6, strconv + 11, + 0 elsewhere) are
     verified by the sweep run ON THIS REF, where Source=darwin enforces them. The tracked diff reproduces, file for file, on a GOOS=windows
     re-emit at 8f46a9adae: M13's standing -tests staleness, not darwin divergence. No count in the table or the header changes. -->

<!-- Provenance, darwin wave 3 2026-10-09 (C1; the owner's rule relayed by COORD 2026-10-09: idle-lane darwin waves, 10-20 rows per hosted run,
     banking only when arm64 and x64 agree): twenty more rows carry their first `darwin:` annotation, each equal to the row's banked count,
     which windows and linux share and which discloses nothing. Measured on both hosted mac legs (osx-arm64 macos-15, osx-x64 macos-15-intel)
     by os-matrix sweep-shard in ONE run, 37986599010, on master 1a274df2d9, exact names, -TestTimeout 45m. Per row, arm64 / x64: cmp 4 / 4,
     compress/bzip2 4 / 4, compress/flate 64 / 64, compress/gzip 15 / 15, compress/lzw 17 / 17, compress/zlib 6 / 6, encoding/ascii85 9 / 9,
     encoding/csv 71 / 71, encoding/pem 18 / 18, errors 61 / 61, hash 18 / 18, image/color 10 / 10, internal/itoa 3 / 3, iter 28 / 28,
     maps 14 / 14, math/cmplx 24 / 24, mime/quotedprintable 5 / 5, regexp/syntax 12 / 12, text/scanner 18 / 18, net/http/internal/ascii
     13 / 13 -- every row PASS on both legs (read from the full job logs, 20 PASS lines and 0 FAIL per leg), so the agreement rule holds.
     None of the twenty has a non-test *_amd64 / *_arm64 source under GOROOT/src at go1.24.13; hash's tests import hash/crc32 and
     crypto/sha1, which do, and read equal on arm64 under the -tests corpus-arch pin. Those counts are MATCHED counts only (no darwin key,
     so the sweep scored them against the columns and did not compare the disclosed count); the + 0 halves are verified by the sweep run
     ON THIS REF, where Source=darwin enforces them. Each leg's tracked-rewrite diff was 0 bytes. No count in the table or the header
     changes. -->

<!-- Provenance, darwin wave 4 2026-10-09 (C1; the owner's rule as for wave 3): twenty more rows carry their first `darwin:` annotation,
     each equal to the row's banked count, which windows and linux share and which discloses nothing. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 37992634932, on master 9ac3455612, exact names,
     -TestTimeout 45m. Per row, arm64 / x64: go/token 31 / 31, go/version 3 / 3, go/scanner 11 / 11, go/constant 9 / 9, go/format 4 / 4,
     go/build/constraint 89 / 89, internal/diff 13 / 13, internal/dag 6 / 6, internal/gover 5 / 5, internal/singleflight 5 / 5,
     internal/fmtsort 3 / 3, text/template/parse 52 / 52, testing/quick 8 / 8, testing/iotest 18 / 18, crypto/rc4 75 / 75, crypto/des 55 / 55,
     crypto/hkdf 3 / 3, crypto/pbkdf2 5 / 5, net/url 49 / 49, net/mail 11 / 11 -- every row PASS on both legs (read from the full job logs,
     20 PASS lines and 0 FAIL per leg), so the agreement rule holds. None of the twenty has a non-test *_amd64 / *_arm64 source under
     GOROOT/src at go1.24.13; go/constant's tests reach math/big, and crypto/hkdf's and crypto/pbkdf2's reach crypto/sha1, which do, and
     read equal on arm64 under the -tests corpus-arch pin. Those counts are MATCHED counts only; the + 0 halves are verified by the sweep
     run ON THIS REF, where Source=darwin enforces them. Each leg's tracked-rewrite diff was 0 bytes. No count in the table or the header
     changes. -->

<!-- Provenance, darwin wave 5 2026-10-09 (C1; the owner's rule as for waves 3-4): nineteen more rows carry their first `darwin:` annotation,
     each equal to the row's banked count, which windows and linux share and which discloses nothing. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 37998033393, on master 47cf1e5726, exact names,
     -TestTimeout 45m. Per row, arm64 / x64: image 8 / 8, image/draw 9 / 9, image/gif 28 / 28, image/jpeg 14 / 14, image/png 28 / 28,
     encoding/asn1 40 / 40, math/rand/v2 36 / 36, crypto/dsa 4 / 4, crypto/hmac 172 / 172, go/printer 45 / 45, go/parser 176 / 176,
     internal/saferio 17 / 17, internal/reflectlite 30 / 30, io/fs 18 / 18, io/ioutil 28 / 28, testing/fstest 7 / 7, text/template 52 / 52,
     mime/multipart 52 / 52, net/textproto 26 / 26 -- every row PASS on both legs (read from the full job logs), so the agreement rule holds.
     math/rand, the twentieth row of that run, is NOT banked: it FAILS on both legs because TestDefaultRace re-executes the test binary and
     os.Executable() reports "cannot find executable path" on darwin -- os.executablePath is set in Go by a runtime linkname push that the
     converted corpus emits as two unrelated fields, neither populated (reported to COORD 2026-10-09). io/ioutil's tracked file
     tempfile_test.cs drifts by two lines on darwin: the committed flat test file folds os.PathSeparator to the windows "\\", a unix
     re-emission to "/"; the darwin count was measured on the darwin emission, as linux's was on its own. Those counts are MATCHED counts
     only; the + 0 halves are verified by the sweep run ON THIS REF, where Source=darwin enforces them. No count in the table or the header
     changes. -->

<!-- Provenance, darwin wave 6 2026-10-10 (C1; the owner's rule as for waves 3-5): twenty more rows carry their first `darwin:` annotation,
     each equal to the row's banked count, which windows and linux share and which discloses nothing. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38010989611, on master 9dba51e03e, exact names,
     -TestTimeout 45m. Per row, arm64 / x64: crypto/internal/boring/bcache 1 / 1, crypto/internal/fips140/ecdh 1 / 1, database/sql/driver 1
     / 1, internal/coverage/pods 1 / 1, internal/coverage/slicereader 1 / 1, internal/coverage/slicewriter 1 / 1, internal/godebugs 1 / 1,
     internal/platform 1 / 1, internal/profile 1 / 1, internal/sysinfo 1 / 1, debug/plan9obj 2 / 2, internal/coverage/cformat 2 / 2,
     internal/coverage/cmerge 2 / 2, internal/pkgbits 2 / 2, net/http/httptrace 2 / 2, crypto/internal/boring 3 / 3, go/ast/internal/tests 3
     / 3, internal/xcoff 3 / 3, crypto 6 / 6, debug/macho 7 / 7 -- every row PASS on both legs (read from the full job logs), so the
     agreement rule holds. Each leg's tracked diff is two named classes, neither a darwin verdict input:
     crypto/internal/boring/bcache/cache.cs.auto (4/4, the review sibling of a whole-file hand-own, re-emitted by the row's -tests pass) and
     internal/sysinfo's tests .csproj and package_test_info.cs (1/0 each: the flat test-side files hold one emission, and darwin's sysinfo
     selects cpuinfo_bsd.go). Those counts are MATCHED counts only; the + 0 halves are verified by the sweep run ON THIS REF, where
     Source=darwin enforces them. No count in the table or the header changes. -->

<!-- Provenance, darwin wave 7 2026-10-10 (C1; the owner's rule as for waves 3-6): twenty more rows carry their first `darwin:` annotation,
     each equal to the row's banked count, which windows and linux share and which discloses nothing. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38014363385, on master 9dba51e03e, exact names,
     -TestTimeout 45m. The wave was screened to rows whose tests neither re-execute the test binary nor run the go tool, because
     os.Executable could not succeed on darwin at that master. Per row, arm64 / x64: internal/trace/internal/oldtrace 3 / 3,
     log/slog/internal/benchmarks 3 / 3, weak 6 / 6, internal/coverage/test 6 / 6, embed/internal/embedtest 7 / 7, crypto/mlkem 8 / 8,
     go/ast 9 / 9, net/rpc/jsonrpc 9 / 9, crypto/internal/fips140/ecdsa 10 / 10, crypto/internal/fips140/mlkem 10 / 10, expvar 11 / 11,
     net/http/fcgi 12 / 12, net/http/cookiejar 17 / 17, testing/slogtest 17 / 17, runtime/metrics 2 / 2, runtime/trace 2 / 2,
     os/exec/internal/fdtest 1 / 1, regexp 45 / 45, debug/elf 31 / 31, debug/dwarf 40 / 40 -- every row PASS on both legs (read from the
     full job logs), so the agreement rule holds. Each leg's tracked diff is named classes, none a darwin verdict input:
     weak/pointer.cs.auto and runtime/metrics/sample.cs.auto (1/1 each, review siblings re-emitted by those rows' -tests pass), and
     os/exec/internal/fdtest's tests .csproj and package_test_info.cs (1/0 each) and README.md (2/0), re-emitted by that row's -tests pass.
     Those counts are MATCHED counts only; the + 0 halves are verified by the sweep run ON THIS REF, where Source=darwin enforces them. No
     count in the table or the header changes. -->

<!-- Provenance, darwin wave 8 2026-10-10 (C1; the owner's rule as for waves 3-7): fifteen more rows carry their first `darwin:` annotation.
     These are the rows that carry DISCLOSURES: windows and linux share both halves, and each row's go2cs_test_disclosures.json scopes every
     pin to all platforms, darwin included. Each annotation is the row's banked `N + D`. Measured on both hosted mac legs (osx-arm64 macos-15,
     osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38020195545, on master 4d3e557ffb, exact names, -TestTimeout 45m, with the
     wave-7 screen (no test re-executes the test binary or runs the go tool). Per row, matched arm64 / x64: bufio 80 / 80, context 57 / 57,
     crypto/ed25519 9 / 9, crypto/rsa 568 / 568, crypto/sha256 22 / 22, crypto/sha3 18 / 18, crypto/sha512 35 / 35, database/sql 140 / 140,
     fmt 62 / 62, internal/runtime/maps 3 / 3, io 60 / 60, log 8 / 8, log/slog 199 / 199, log/slog/internal/buffer 1 / 1,
     net/http/internal 14 / 14, unique 21 / 21 -- every row PASS on both legs (read from the full job logs), so the agreement rule holds for
     the matched half. Each leg's tracked diff (540 bytes) is one named class, not a darwin verdict input: unique/clone.cs.auto 1/1, the
     review sibling of a whole-file hand-own, re-emitted by that row's -tests pass. That run compared MATCHED counts only (no darwin key yet,
     so Source=columns); the disclosed halves (+1 each, except crypto/sha3 +5, database/sql +2, internal/runtime/maps +108, log/slog +17) are
     verified by the sweep run ON THIS REF, where Source=darwin enforces N + D. No count in the table or the header changes.
     context was read with the other sixteen and is NOT banked: the acceptance run on this seat, 38022494087, PASSED the fifteen rows above at
     N + D on both legs, but on osx-arm64 context read DISC "58, disclosed 0 vs the darwin expectation 1" -- its one disclosure, TestAllocs
     (exact AllocsPerRun counts; WithTimeout(bg, 5ms) reads 9 against a want of 8 at most), passed there, while the read run had it disclosed
     on the same leg and osx-x64 kept it disclosed in both runs. A disclosed test that passes on some runs is not a stable darwin count, so the
     row keeps no darwin annotation until that is understood. -->

<!-- Provenance, darwin wave 9 2026-10-10 (C1; the owner's rule as for waves 3-8): twenty more rows carry their first `darwin:` annotation,
     each equal to the row's banked count, which windows and linux share and which discloses nothing. Screened as in waves 7-8 (no test
     re-executes the test binary or runs the go tool), with no _darwin/_unix/_arm64/_amd64/_linux/_windows/_bsd file in the GOROOT package
     and no per-GOOS corpus folder. Measured on both hosted mac legs (osx-arm64 macos-15-arm64, osx-x64 macos-15) by os-matrix sweep-shard in
     ONE run, 38032761539, on master 2f2d330fb0, exact names, -TestTimeout 45m. Per row, arm64 / x64: crypto/aes 57 / 57, crypto/ecdsa 77 / 77,
     crypto/elliptic 82 / 82, crypto/internal/fips140/aes 5 / 5, crypto/internal/fips140/bigmod 79 / 79,
     crypto/internal/fips140/edwards25519 54 / 54, crypto/internal/fips140/nistec 44 / 44, crypto/internal/fips140/rsa 123 / 123,
     crypto/internal/hpke 19 / 19, encoding/gob 106 / 106, go/doc 86 / 86, internal/chacha8rand 4 / 4, internal/runtime/math 1 / 1,
     internal/sync 106 / 106, internal/synctest 28 / 28, net/http/httptest 55 / 55, net/http/httputil 53 / 53, net/rpc 15 / 15,
     net/smtp 20 / 20, plugin 1 / 1 -- every row PASS on both legs (read from the full job logs), so the agreement rule holds. Each leg's
     tracked diff (6005 bytes) is named classes, none a darwin verdict input: internal/sync/hashtriemap.cs.auto 7/7, the review sibling of a
     whole-file hand-own, re-emitted by that row's -tests pass; and the run's own "known -tests-closure emission class (documented, not
     drift)": package_init.cs 7/0 in crypto/internal/fips140/edwards25519, crypto/internal/fips140/rsa and encoding/gob. Those counts are
     MATCHED counts only; the + 0 halves are verified by the sweep run ON THIS REF, where Source=darwin enforces them. No count in the table
     or the header changes. -->

<!-- Provenance, darwin wave 10 2026-10-10 (C1; the owner's rule as for waves 3-9): ten more rows carry their first `darwin:` annotation, each
     equal to the row's banked `N` or `N + D`, which windows and linux share (crypto/md5 and reflect scope every disclosure pin to all
     platforms). Screened as in wave 9, except that six rows were admitted with an arch- or unix-named Go file: archive/tar (stat_unix.go;
     the row has per-GOOS corpus folders), crypto/internal/fips140/edwards25519/field, internal/runtime/atomic, internal/runtime/sys and math
     (amd64/arm64 files on the Go side only; their C# has no per-GOOS folder). Measured on both hosted mac legs (osx-arm64 macos-15,
     osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38036662620, on master 2f2d330fb0, exact names, -TestTimeout 45m. Per row,
     matched arm64 / x64: encoding/json 532 / 532, encoding/xml 387 / 387, html/template 243 / 243, crypto/md5 11 / 11, reflect 396 / 396,
     archive/tar 98 / 98, crypto/internal/fips140/edwards25519/field 16 / 16, internal/runtime/atomic 16 / 16, internal/runtime/sys 4 / 4,
     math 76 / 76 -- every row PASS on both legs (read from the full job logs). The same run read hash/crc32 PASS 10 on osx-x64 and FAIL on
     osx-arm64 (TestArchCastagnoli and TestArchIEEE: Go pass, C# skip -- the hand-owned crc32_amd64.cs probes x86 intrinsics only, while Go
     on arm64 runs its ARMv8 CRC32 path), so hash/crc32 is NOT banked: the legs disagree, and an arm64 arm for that hand-own is a seat of
     its own. Each leg's tracked diff (5648 bytes) is named classes, none a darwin verdict input: archive/tar's tests .csproj and
     package_test_info.cs (2/0 each, the per-GOOS flat test-side files), hash/crc32/crc32_amd64.cs.auto 5/5 (a review sibling), and the
     run's "known -tests-closure emission class (documented, not drift)": package_init.cs 7/0 in encoding/xml, html/template and hash/crc32.
     That run compared MATCHED counts only; the disclosed halves (crypto/md5 + 1, reflect + 22) and the + 0 halves are verified by the sweep
     run ON THIS REF, where Source=darwin enforces N + D. No count in the table or the header changes. -->

<!-- Provenance, darwin long rows 2026-10-10 (C1; the owner's rule as for waves 3-10): the three long rows carry their first `darwin:`
     annotation, each equal to the row's banked count, which windows and linux share and which discloses nothing on either. They ran in a
     run of their own (COORD's ruling) because of their size: archive/zip and sync/atomic run under their $longTimeouts floors (60m, 90m),
     and crypto/cipher compares 27,272 verdicts. Measured on both hosted mac legs (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix
     sweep-shard in ONE run, 38040305728, on master c7e01c27d0, exact names. Per row, arm64 / x64: archive/zip 100 / 100, sync/atomic
     108 / 108, crypto/cipher 27272 / 27272 -- every row PASS on both legs (read from the full job logs). crypto/cipher's manifest holds one
     pin scoped to darwin alone, TestGCMAsm [platform-skip] (f378bd2251 left it "in scope on darwin until a darwin read can retire it"):
     27,272 matched means that test AGREED on both mac legs -- a C# skip with the pinned signature would have read 27,271 + 1 -- so the pin
     covers nothing on darwin either; its retirement is a manifest edit of its own, not part of this bank. Each leg's tracked diff
     (4575 bytes) is one named class, not a darwin verdict input: sync/atomic/type.cs.auto 11/11 and value.cs.auto 2/2, review siblings of
     whole-file hand-owns re-emitted by that row's -tests pass. Those counts are MATCHED counts only; the + 0 halves are verified by the
     sweep run ON THIS REF, where Source=darwin enforces them. No count in the table or the header changes. -->

<!-- Provenance, darwin encoding/binary + slices 2026-10-10 (C1; COORD's ruling of 2026-10-10): these two rows carry a `darwin:` annotation
     equal to the WINDOWS columns, not to their linux annotation: encoding/binary 142 + 4 (linux 140 + 6), slices 121 + 2 (linux 120 + 3). Every
     pin in both manifests is an alloc assert scoped to all platforms, so before banking, both rows were read TEN times on both hosted mac legs
     at one SHA (claude/c1-alloc-repeat = master c7e01c27d0; os-matrix sweep-shard runs 38038330966, 38038749067, 38039285449, 38039641558,
     38040313952, 38041036309, 38041515238, 38042006182, 38042485336, 38042972352): every sample on both legs read the windows matched count
     (142, 121), none read linux's, nothing flipped (the BOARD row of 2026-10-10 in docs/phase4/BOARD-next-validation-candidates.md). Those
     reads compared MATCHED counts only, against the windows columns; the disclosed halves (+ 4, + 2) are compared on darwin for the first time
     by the sweep run ON THIS REF, where Source=darwin enforces N + D. No count in the table or the header changes. -->

<!-- Provenance, darwin wave 11 2026-10-13 (C1; COORD's direction of 2026-10-13, the owner's rule as for waves 3-10): seven more rows carry
     their first `darwin:` annotation, each equal to the row's banked count, which windows and linux share. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38340386426, on master 226afb810a, exact names,
     -TestTimeout 45m, the prediction posted before dispatch. This wave lifted the waves-7-10 screen: master now carries the os.Executable
     fix (0fe6afa6d1) and the crc32 arm64 path (2c1e9cf670), so rows that re-execute the test binary or run the go tool were read. Per row,
     matched arm64 / x64: math/rand 47 / 47, hash/crc32 10 / 10, flag 24 / 24, sync 46 / 46, go/internal/gccgoimporter 4 / 4,
     crypto/ecdh 47 / 47, internal/types/errors 155 / 155 -- every row PASS on both legs (read from the full job logs), so the agreement rule
     holds for the matched half. Both legs' tracked diffs list the same files, each a named class and none a darwin verdict input: six sync
     .cs.auto review siblings and hash/crc32/crc32_amd64.cs.auto (re-emitted by those rows' -tests passes), the known -tests-closure
     package_init.cs pair (flag, hash/crc32), and runtime/debug's tests .csproj, package_test_info.cs and go2cs_test_host.cs (re-emitted by
     that row's -tests pass). That run compared MATCHED counts only (no darwin key yet, so Source=columns); sync's disclosed half (+ 6) is
     verified by the sweep run ON THIS REF, where Source=darwin enforces N + D. No count in the table or the header changes.
     Two rows were read with these and are NOT banked, each failing the same test on both legs, Go passing it and C# failing:
     net/http/cgi TestDir (the parent's working directory against the re-executed CGI child's; not disclosed on any platform), and
     runtime/debug TestFreeOSMemory, whose codegen-liveness pin (signature "less than 16777216 released:", all platforms) did not absorb the
     darwin failure. The failure text sits in the legs' artifacts, which this lane's host cannot read; neither row carries a darwin
     annotation until it is read and understood. -->

<!-- Provenance, darwin wave 12 2026-10-13 (C1; COORD's direction of 2026-10-13, the owner's rule as for waves 3-11): fifteen more rows carry
     their first `darwin:` annotation, each equal to the row's banked count, which windows and linux share. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38345974217, on master 226afb810a, exact names,
     -TestTimeout 45m, the prediction posted before dispatch. Per row, matched arm64 / x64: crypto/internal/sysrand 6 / 6, crypto/rand
     314 / 314, debug/buildinfo 211 / 211, debug/pe 10 / 10, go/build 57 / 57, go/importer 3 / 3, go/internal/srcimporter 7 / 7,
     internal/abi 1 / 1, internal/buildcfg 4 / 4, internal/coverage/cfile 15 / 15, internal/cpu 8 / 8, internal/godebug 5 / 5,
     internal/testenv 7 / 7, math/big 231 / 231, internal/fuzz 52 / 52 -- every row PASS on both legs (read from the full job logs), so
     the agreement rule holds for the matched half; internal/cpu, whose tests are keyed by GOARCH, read 8 on arm64 as on x64. Both legs'
     tracked diffs are identical (7,954 bytes). That run compared MATCHED counts only (Source=columns); the disclosed halves (crypto/rand,
     go/build, internal/abi and internal/coverage/cfile, + 1 each, every pin scoped to all platforms) are verified by the sweep run ON
     THIS REF, where Source=darwin enforces N + D. No count in the table or the header changes.
     net/http/pprof was read with these and is NOT banked: the C# host crashed on both legs in TestHandlers' CPU-profile request
     (/debug/pprof/profile?seconds=1), the stack ending in runtime/pprof's newProfileBuilder. It keeps no darwin annotation until the
     crash is read and understood. -->

<!-- Provenance, darwin wave 13 2026-10-13 (C1; COORD's direction of 2026-10-13, the owner's rule as for waves 3-12): two more rows carry
     their first `darwin:` annotation, each equal to the row's banked count, which windows and linux share. Measured on both hosted mac legs
     (osx-arm64 macos-15, osx-x64 macos-15-intel) by os-matrix sweep-shard in ONE run, 38391906648, on master 0d836972a4, exact names,
     -TestTimeout 45m, the prediction posted before dispatch. Per row, matched arm64 / x64: go/types 574 / 574, go/doc/comment
     10059 / 10059 -- PASS on both legs. Neither row discloses anything, so the matched count is the whole of it.
     Read with these and NOT banked: internal/zstd failed on both legs in TestAlloc, the zero-allocation assert that passes on linux
     (the crypto/rand shape, which takes the ten-read rule); testing failed on both legs in TestChdir/current_(relative)_with_extra_os.Chdir,
     the /var -> /private/var class in the host's own Chdir (PWD from getcwd where Go takes os.Getwd), with its 15 disclosures holding.
     Neither carries a darwin annotation until that is settled. -->

<!-- Provenance, net/netip darwin 2026-10-13 (C1; COORD's direction of 2026-10-13, the ten-read rule for alloc pins as for crypto/rand): `net/netip`
     carries its first `darwin:` annotation, 211 + 57, the row's banked count, which windows and linux share. Its manifest's 54 entries are
     all class `deferred` (alloc asserts) for all platforms; the ten reads check that every one of them fires on every darwin run,
     which a pin that only sometimes fires would not. Ten reads on the pinned ref claude/c1-alloc-repeat-netip (master 0d836972a4, no commits of its own), runs
     38403545661, 38405040282, 38407416359, 38409556147, 38410869041, 38413044815, 38414965876, 38416312312, 38417801750, 38419599434: all 20 leg-reads PASS 211 on osx-arm64 and osx-x64 under Source=columns, every pin holding.
     The run on this ref after this commit enforces N + D (Source=darwin). -->

<!-- Provenance, internal/zstd darwin 2026-10-13 (C1; COORD's rulings of 2026-10-13 on class, scope and the ten reads): `internal/zstd` carries its
     first `darwin:` annotation, 535 + 1. Its count differs from the shared 536 because darwin is the first host where TestAlloc RUNS: the test
     needs a `zstd` binary on PATH, the hosted macOS runners have one, and the windows and linux hosts that banked 536 do not, so it read
     skip/skip there. Run on darwin, TestAlloc fails Go's want-zero AllocsPerRun at 274,495 allocations per run, identical on both legs (probe
     run 38399498322). That is the managed model's decode temporaries, which Go keeps off the heap. It is pinned in this seat's manifest as a
     `deferred` entry for ALL platforms, the class of fips140test's NISTEC and Edwards25519 allocation pins, and it stays inert where zstd is
     absent. TestLarge, the other zstd-gated test, runs and passes on darwin and is one of the 535. Ten reads on this seat ref at 046e44edd2,
     runs 38404180073, 38405709832, 38406971039, 38408814395, 38410541614, 38412857717, 38414640587, 38416128261, 38417772179, 38419135861: every one of the 20 leg-reads read 535 validated with TestAlloc absorbed by the pin
     (CVAC against the windows column, since no darwin expectation existed yet). The run on this ref after this commit enforces N + D
     (Source=darwin). The windows and linux counts do not change. -->

<!-- Provenance, runtime/debug darwin 2026-10-13 (C1; COORD's rulings of 2026-10-13): `runtime/debug` carries its first `darwin:` annotation,
     8 + 1, the row's banked count, which windows and linux share. The + 1 is TestFreeOSMemory, but on darwin it fails for a different reason:
     the FIRST assert ("no memory released"), because the macOS CLR GC never decommits across forced collections (probe run 38424879323,
     both mac legs: committed rose once and stayed flat, 0 released over 7 forced collections). This seat's manifest therefore splits the
     pin into two disjointly scoped halves: codegen-liveness [windows, linux] and runtime-capability [darwin]. On linux the first assert
     passes only on about 1.2 MB of unrelated decommit (the same probe's linux control), so nobody should rely on that pass as evidence
     that FreeOSMemory releases the 32 MB. Swept on this seat ref at c720d52389: darwin 38435574326 (8 on osx-arm64 and osx-x64), linux
     38435578087 (8, linux), windows 38435582011 (8): the scoped halves hold everywhere. The run on this ref after this commit enforces
     N + D (Source=darwin). -->

## Reading the table

- **Tests** counts a row's matching verdicts, **Disclosed** its disclosed ones; both columns are
  the Windows record for the Go 1.26.12 era. [Disclosures](#disclosures), below the table, defines a
  disclosure and its classes.
- A verdict count is a fact about a package *and* an operating system: Go runs a different test set
  per `GOOS` (build-tagged tests, `GOOS`-keyed skips, capability gates), so `path/filepath` offers
  fewer eligible verdicts on Linux than on Windows; its row gives both counts.
- A row validated on another OS records that OS's arithmetic as a `linux: N + D` annotation at the
  end of its *What it exercises* cell (matching count, then disclosed count if any). Counts are
  never averaged, blended or footnoted away: under that OS the sweep validates the row against its
  annotation, or reports *comparison-validated-at-count* when it has none.
- A package that cannot exist on an OS at all carries `linux: n/a` instead: permanently
  inapplicable, in neither the numerator nor the applicable denominator, never pending, and skipped
  by name when the sweep runs under that OS. The Linux line above sums the annotations exactly as
  the verdict line sums the columns.
- A row validated on macOS carries a `darwin: N + D` annotation in the same place, read on both
  Apple silicon (`osx-arm64`) and Intel (`osx-x64`), each chip compared with Go built for that chip.
  When the two chips' counts differ, the annotation names the chip it banks and gives the other's
  reading beside it, as in `darwin: 636 (osx-x64; osx-arm64: 634)`. Every row carries one except the
  two Windows-only packages.
  <!-- 2026-11-15 (user-facing docs audit, seat 1): was "One annotation covers both chips: a row gains it only when Apple
       silicon (arm64) and Intel (x64) agree with each other verdict for verdict. macOS validation is in progress, so a
       row with no `darwin:` annotation has not been validated there yet." The per-RID form (check-roster-format.ps1,
       Get-ArchCountReading and the arch-strict form) banks rows whose chips differ, e.g. go/internal/gcimporter; read
       at this tree, every row but internal/syscall/windows and its registry child carries a darwin: segment. -->
- Every count on every platform is measured with `CGO_ENABLED=0`, the state the corpus is emitted
  in, which the sweep pins for the whole run, so cgo-gated tests (`testenv.HasCGO()` variants,
  cgo-only subtests) are absent on Linux exactly as on Windows.
  <!-- The sweep has pinned CGO_ENABLED=0 for the whole run since 2026-09-03. Linux annotations banked
       before that pin under the Linux host's default cgo-ON read high by exactly those tests until the
       2026-09-03 leveling re-sweep re-annotated the rows it moved. -->
- `Example`/`Benchmark` execution is deferred and never factors into a row.
- [`src/run-validated-sweep.ps1`](../src/run-validated-sweep.ps1) re-validates every listed package
  on demand, reading its roster from the table below;
  [Try it yourself](README.md#try-it-yourself--validate-a-converted-test-suite) reproduces any row
  from a clone with one command.

<!-- Row format is machine-parsed by src/_roster.ps1, which src/run-validated-sweep.ps1 reads the
     roster with and src/check-roster-format.ps1 guards (regex:
     ^\|\s*\[`pkg`\]\(...\)\s*\|\s*tests\s*\|\s*disclosed\s*\|). Keep one row per line in this exact
     column order — reflowing, reordering, or adding columns breaks the sweep's roster parser.
     Host-conditional verdicts: a package whose verdict COUNT depends on a host capability keeps
     the FLOOR every host produces in its Tests column and appends, inside its What-it-exercises
     cell, the annotation host-conditional (<why, colon-free>): `Name`, `Name`, … naming the
     verdict rows that exist only on the more-capable host. The sweep then accepts floor+k only
     when the k extra rows are exactly k of the named tests, agreeing on both runtimes, with no
     banked verdict missing — proven against the package's committed proof page at HEAD. Anything
     outside the named set still fails. The phrase "host-conditional" is reserved for this
     annotation; an older sweep that predates it simply keeps enforcing the floor.
     A FAMILY in that list (R1, 2026-11-25; COORD 20261125T172300Z and 172751Z) names a parent and
     all of its subtests, for a capability that spawns too many rows to name one by one: `Parent/…`
     followed by its exact size, as in `TestExpandAVX512/…` (+3076). The size is derived from the
     evidence and checked by the sweep. A family is all or nothing, since Go runs none of it or all
     of it: the sweep accepts the floor plus exactly the sizes of the families that ran, every extra
     row agreeing on both runtimes, and a parent that ran its family must pass on both sides (its
     only allowed change from the floor, where it skips). On an OS-annotated row there is no
     committed proof page for that OS, so the floor's name set is the live record outside the
     families, and it must number exactly the annotation's floor plus its disclosed count.
     src/_roster.ps1 Test-HostConditionalDelta is the rule; check-roster-format.ps1 section 1b2c
     proves it with fixtures.
     Per-OS expectations: a row that has validated on a non-Windows OS records that OS's arithmetic
     as its own middle-dot segment, placed LAST in the What-it-exercises cell, immediately before
     the · [proof](…) link: "· linux: 302" alone, or "· linux: 18 + 1" when that OS discloses. The
     key is a GOOS name (linux, darwin); windows is refused, because the Tests and Disclosed COLUMNS
     are the Windows expectation and a row cannot hold two. The + D half is omitted when the
     disclosed count is zero, mirroring the blank Disclosed column. Both anchors are load-bearing —
     the segment separator before the key, and a separator, the row's pipe, or end-of-line after
     the number — so prose that happens to read "on linux: 5 subtests skip" is not an annotation.
     Under GoTargetOS=<goos> the sweep validates a row against its <goos> annotation where one
     exists and reports comparison-validated-at-count where none does; the Windows path is
     unchanged, since on Windows the columns always answer.
     Per-row execution config: a row whose tests require an execution configuration other than the
     default carries "· execution: <config>" as its own middle-dot segment, placed before the per-OS
     annotation and the · [proof](…) link. One config exists: release-tc0 (the converted host
     published Release and run with DOTNET_TieredCompilation=0). It is an EXECUTION property, never
     a platform one -- the row's Tests, Disclosed and per-OS numbers mean exactly what they always
     meant, and only HOW the host is published and run changes. An unknown config is refused by
     name rather than ignored, and an unannotated row's pipeline leg is character-for-character the
     one it always produced. Same both-ends anchoring as the per-OS forms, so prose reading
     "execution: release-tc0 is what it needs" is not an annotation.
     Amended 2026-09-30: "One config exists" above is stale. Two exist, per the RosterExecutionValues
     list in src/_roster.ps1: release-tiered joined 2026-09-02, when the default flipped to a Release
     publish with DOTNET_TieredCompilation=0, and opts a row back out of tiering-off; release-tc0 is
     retained though that default makes it redundant.
     Amended 2026-09-30: "reserved for this annotation" above predates a second form that shares
     the phrase, the host-conditional-disclosure annotation (Q31, 2026-09-04; the
     RosterConditionalDisclosurePattern in src/_roster.ps1), which names a manifest entry whose
     firing depends on the host; its -disclosure suffix keeps either pattern from matching the other. -->

| Package | Tests | Disclosed | What it exercises |
|:--|:--:|:--:|:--|
| [`archive/tar`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/archive/tar) | 98 | | TAR archives end to end — V7, USTAR, PAX, GNU and STAR formats read and written against real archives; PAX record parse/format, including the sorted-header and non-ASCII/xattr paths; GNU and PAX sparse-file maps; octal and base-256 numeric fields at their width boundaries; the USTAR 100-byte name split; `fs.FS` traversal via `AddFS`; and the insecure-path and truncation regression sets. Its table-driven suite uses function-local `any` types, which put all 97 verdicts (its 1.23.12 count) behind one alias emission. · win-arm64: 98 · linux: 98 (linux-x64; linux-arm64: 98) · darwin: 98 · [proof](validation/current/archive.tar.md) |
| [`archive/zip`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/archive/zip) | 101 | | ZIP archives end to end — central-directory and data-descriptor parsing over real archives from 7-Zip, InfoZip, WinRAR, WinZip and OS X; `fs.FS` traversal; UTF-8 vs CP-437 name/comment detection; the CVE regression set; and the zip64 boundaries at `uint16max`/`uint32max`, including a **4 GiB central directory** whose rune walk over 65,535-byte names proved `@string` slicing had to become a window. `TestZip64` streams another **4 GiB** through the writer and back: most of the row's ~775 s sweep time. · win-arm64: 101 · linux: 101 (linux-x64; linux-arm64: 101) · darwin: 101 · [proof](validation/current/archive.zip.md) |
| [`bufio`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/bufio) | 80 | 1 | Buffered reader/writer/scanner — fill, rewind, split functions, `io` error propagation. · win-arm64: 80 + 1 · linux: 81 + 1 (linux-x64; linux-arm64: 81 + 1) · darwin: 81 + 1 · [proof](validation/current/bufio.md) |
| [`bytes`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/bytes) | 84 | 6 | Byte-slice algorithms; deferred alloc-count disclosures. · win-arm64: 84 + 6 · linux: 88 + 6 (linux-x64; linux-arm64: 88 + 6) · darwin: 84 + 6 · [proof](validation/current/bytes.md) |
| [`cmp`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/cmp) | 4 | | Generics with an ordered-type constraint. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/cmp.md) |
| [`compress/bzip2`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/compress/bzip2) | 4 | | Bzip2 decompression — bit readers, Huffman trees, the move-to-front decoder. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/compress.bzip2.md) |
| [`compress/flate`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/compress/flate) | 64 | | DEFLATE itself — all ten compression levels, the Huffman bit-writer's stored/fixed/dynamic block selection against golden bit streams, the LZ77 match chains and dictionaries, and a whole-`Writer` `reflect.DeepEqual` after `Reset`. · win-arm64: 64 · linux: 64 (linux-x64; linux-arm64: 64) · darwin: 64 · [proof](validation/current/compress.flate.md) |
| [`compress/gzip`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/compress/gzip) | 15 | | Gzip round-trips over the real DEFLATE coder — flate's Huffman encoder/decoder tables, multistream framing, CRC/ISIZE trailers. · win-arm64: 15 · linux: 15 (linux-x64; linux-arm64: 15) · darwin: 15 · [proof](validation/current/compress.gzip.md) |
| [`compress/lzw`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/compress/lzw) | 17 | | LZW coder in both bit orders (GIF's LSB, TIFF/PDF's MSB) — code-width growth, dictionary reset, and the reader/writer `Reset` matrix over the shared `../testdata` corpus. · win-arm64: 17 · linux: 17 (linux-x64; linux-arm64: 17) · darwin: 17 · [proof](validation/current/compress.lzw.md) |
| [`compress/zlib`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/compress/zlib) | 6 | | zlib framing over the real DEFLATE coder — Adler-32 trailer, preset dictionaries, and every compression level across the shared `../testdata` corpus. · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/compress.zlib.md) |
| [`container/heap`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/container/heap) | 7 | | Heap interface over a slice. · win-arm64: 7 · linux: 7 (linux-x64; linux-arm64: 7) · darwin: 7 · [proof](validation/current/container.heap.md) |
| [`container/list`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/container/list) | 10 | | Doubly-linked list — pointers and receiver methods. · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/container.list.md) |
| [`container/ring`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/container/ring) | 8 | | Circular linked list — a pointer graph. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · [proof](validation/current/container.ring.md) |
| [`context`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/context) | 62 | | Cancellation trees over real channel rendezvous — parent/child propagation, `Done` broadcast, `AfterFunc` registration races, `t.Deadline`-driven tree cancellation, value chains named through the reflectlite bridge; deferred alloc-count disclosure. · win-arm64: 62 · linux: 62 (linux-x64; linux-arm64: 62) · darwin: 62 · [proof](validation/current/context.md) |
| [`crypto`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto) | 8 | | The root `crypto` package's cross-cipher invariants — every stream mode's out-of-bounds-write guard (CFB/CTR/OFB/RC4) and the `purego` build-tag assertion the converted corpus is built under. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · · [proof](validation/current/crypto.md) |
| [`crypto/aes`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/aes) | 58 | | AES over the `purego` generic implementation — key expansion, the S-box and Te/Td round tables, GF(2⁸) `mul`/`powx`, known-answer encrypt/decrypt vectors, and the CBC/CTR/GCM interface-upgrade probes. · win-arm64: 58 · linux: 58 (linux-x64; linux-arm64: 58) · darwin: 58 · [proof](validation/current/crypto.aes.md) |
| [`crypto/cipher`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/cipher) | 29896 | | Go's block-cipher MODES over the converted AES — CBC/CFB/CTR/OFB encrypt and decrypt against the NIST SP 800-38A vectors; GCM authenticated encryption, including the counter-wrap edge, invalid tag sizes, empty plaintext, and the tag-failure path that must overwrite its output buffer. `TestGCMAsm`, once the founding `platform-skip` row, now agrees on every platform: `newGCM` returns `*gcm.GCM` for an `*aes.Block` but a fallback for the test's wrapped block, so gcm_test.go's skip for a corpus with no assembly codepaths cannot fire, and `crypto/cipher` discloses nothing on any platform. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: `TestGCMAsm` is the founding `platform-skip` row: Go passes on a build with a distinct assembly GCM; the converted corpus, having no assembly codepaths at all, takes gcm_test.go's own skip. ⚠ **SCOPED OFF WINDOWS AT go1.24.13 (2026-09-22, H10 manifest re-sign):** the windows record now reads `TestGCMAsm` pass on BOTH sides, so its pin absorbs nothing there and is scoped to linux and darwin; the 1.23.12-era `linux: 13 + 1` annotation still claims it until the linux axis re-runs at 1.24.13. ⚠ **RE-READ ON LINUX AT go1.24.13 (2026-09-23, `971d919113`):** the linux axis now reads the annotation below, with nothing disclosed, which retires the `13 + 1` reading. ⚠ **SCOPED OFF LINUX AT go1.24.13 (2026-10-05):** a linux run at `dec8cee4b4` named the pin ORPHANED (`TestGCMAsm` passes on both sides), and at go1.24.13 `newGCM` returns `*gcm.GCM` for an `*aes.Block` but a fallback for the test's wrapped block on every platform, so gcm_test.go's skip cannot fire; the pin is scoped to darwin alone until a darwin read can retire it. ⚠ **RETIRED 2026-10-10:** darwin read the row at 27,272 matched on both mac legs (os-matrix run 38040305728), which says `TestGCMAsm` AGREED there -- a C# skip with the pinned signature would have read 27,271 + 1; the reading is count-based, as the console prints no orphan line. Darwin was the pin's last scope, so the entry is removed, and the manifest file with it: `crypto/cipher` discloses nothing on any platform. --> · win-arm64: 29896 · linux: 29896 (linux-x64; linux-arm64: 29896) · darwin: 29896 · [proof](validation/current/crypto.cipher.md) |
| [`crypto/des`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/des) | 55 | | DES and Triple-DES — the initial/final permutation bit shuffles, the substitution tables, semi-weak key pairs, and the full known-answer vector matrix. · win-arm64: 55 · linux: 55 (linux-x64; linux-arm64: 55) · darwin: 55 · [proof](validation/current/crypto.des.md) |
| [`crypto/dsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/dsa) | 4 | | DSA over the converted `math/big` — FIPS 186-3 parameter generation at all four key sizes (a probabilistic prime search run to completion), sign/verify round-trips, the bad-public-key rejection, and the degenerate-key signing contract. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/crypto.dsa.md) |
| [`crypto/ecdh`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/ecdh) | 47 | | ECDH key agreement over P-256/P-384/P-521 and X25519 — key generation, the `Bytes`/`NewPublicKey`/`NewPrivateKey` encoding round-trips, shared-secret agreement across curves, the low-order and non-canonical X25519 rejections, and the `crypto.PublicKey`/`crypto.PrivateKey` interface witnesses. · win-arm64: 47 · linux: 47 (linux-x64; linux-arm64: 47) · darwin: 47 · [proof](validation/current/crypto.ecdh.md) |
| [`crypto/ecdsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/ecdsa) | 125 | | ECDSA sign/verify over the four NIST curves AND the generic `big.Int` `CurveParams` path — the NIST CAVP vector matrix, nonce safety, negative and zero-hash inputs, r±n signature rejection, `ASN1` encoding via `crypto/x509`, and `randomPoint`. · win-arm64: 125 · linux: 125 (linux-x64; linux-arm64: 125) · darwin: 125 · [proof](validation/current/crypto.ecdsa.md) |
| [`crypto/ed25519`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/ed25519) | 9 | 1 | Ed25519 over the converted `crypto/internal/fips140/ed25519` (on `crypto/internal/fips140/edwards25519`) — sign/verify round-trips in the plain, pre-hashed (Ed25519ph) and context (Ed25519ctx) modes with wrong-message/wrong-key rejection; `crypto.Signer` through the interface surface; the RFC 8032 golden vectors (`sign.input.gz`); the project's extended edge-case vectors (non-canonical A/R encodings, small-order components, mixed-order points); key equality; and signature-malleability rejection. Its `crypto.Signer(private)` cast named the local-value→foreign-interface record gap. Deferred alloc-count disclosure. · win-arm64: 9 + 1 · linux: 9 + 1 (linux-x64; linux-arm64: 9 + 1) · darwin: 9 + 1 · · [proof](validation/current/crypto.ed25519.md) |
| [`crypto/elliptic`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/elliptic) | 81 | | The NIST curves over both the generic `CurveParams` `big.Int` path and the optimized field implementations — point addition/doubling/scalar-multiplication agreement between the two, on-curve and off-curve predicates, the point-at-infinity contract, `Marshal`/`Unmarshal` compressed and uncompressed round-trips, and the base-point multiplication vectors. · win-arm64: 81 · linux: 81 (linux-x64; linux-arm64: 81) · darwin: 81 · [proof](validation/current/crypto.elliptic.md) |
| [`crypto/fips140`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/fips140) | 2 |  | The public FIPS 140-3 mode switch: `TestImmutableGODEBUG` holds that the `fips140` GODEBUG cannot be changed once the program runs; `TestWithoutEnforcement` needs a FIPS 140-capable build, so it skips on both sides. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/crypto.fips140.md) |
| [`crypto/hkdf`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/hkdf) | 3 |  | RFC 5869 extract-and-expand over the real hash — the derivation matrix, the output-length ceiling `HKDF` refuses past, and the FIPS service indicator. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/crypto.hkdf.md) |
| [`crypto/hmac`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/hmac) | 230 | | HMAC over the real MD5/SHA-1/SHA-224/256/384/512 digests — block-size key folding, constant-time `Equal`, and `cryptotest.TestHash`'s stateful-write matrix per hash. · win-arm64: 230 · linux: 230 (linux-x64; linux-arm64: 230) · darwin: 230 · [proof](validation/current/crypto.hmac.md) |
| [`crypto/hpke`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/hpke) | 231 | | Hybrid Public Key Encryption (RFC 9180) as a public package — `TestRoundTrip` sealing and opening across every KEM (the post-quantum hybrids among them) with each KDF and AEAD, `TestVectors` over the RFC 9180 vectors (`rfc9180.json`) and the post-quantum `hpke-pq` set, and `TestSingletons`. Go 1.26 replaced `crypto/internal/hpke` with this public package; that package's one test, `TestRFC9180Vectors`, continues here as `TestVectors/rfc9180` over the same RFC 9180 vector set, and its record stays at [its Go 1.24.13 page](validation/1.24.13.7/crypto.internal.hpke.md). <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from "and `TestSingletons`.": Banked from its own reading at go1.26.10 (pass 2, 2026-10-25), replacing the inheritance anchor the H10 roster seat gave it from the retired `crypto/internal/hpke` (19 verdicts); that row's record stays at [its page](validation/1.24.13.7/crypto.internal.hpke.md). The `linux:` and `darwin:` segments are still the inherited anchor's until their own legs re-read the row. (Not carried into the visible text: both segments read 231, not the anchor's 19.) --> · win-arm64: 231 · linux: 231 (linux-x64; linux-arm64: 231) · darwin: 231 · [proof](validation/current/crypto.hpke.md) |
| [`crypto/internal/boring`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/boring) | 3 |  | The not-BoringCrypto build's own contract — `Enabled` is false, and the `Unreachable`/`UnreachableExceptTests` guards (a BoringCrypto-only path must never execute) stay quiet under it. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/crypto.internal.boring.md) |
| [`crypto/internal/boring/bcache`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/boring/bcache) | 1 |  | The GC-cleared BoringCrypto shadow cache. Its single test is four suites in one: a 10,000-entry `Put`/`Get` sweep with a random 20% overwritten in place; the `Clear` contract; the REGISTERED cache emptying across a `runtime.GC()`; and a 100-goroutine barrier that fills `cacheSize` entries per goroutine, then reads each one back. The row is the measured consumer of the package's one hand-own, which cannot be a literal conversion. Go's `Register` hands the runtime the ADDRESS of the cache's `ptable` word, which `clearpools` nils with `atomicstorep`; but that word is an `atomic.Pointer[cacheTable[K,V]]` whose managed slot holds a `ж<T>` REFERENCE. Storage containing references is not pinnable, so the `uintptr` would name nothing recoverable, and pinning it anyway would defeat the package's one purpose: letting the collector reclaim what it caches. So a registration is a clear DELEGATE (the currency `clearpools`' other two arms already use), and the delegate is the package's own `Clear`, which Go's doc comment names as precisely what the collector performs here. `golib.BoringCaches` drives it from a resurrecting finalizable sentinel filtered to gen2 (the Go-cycle-is-a-gen2-collection identity), and `runtime.GC()` clears the registry directly before returning, exactly as it already invokes `poolcleanup` directly. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/crypto.internal.boring.bcache.md) |
| [`crypto/internal/fips140/aes`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/aes) | 5 |  | The FIPS AES core — the S-box and inverse S-box tables, the `Te`/`Td` round tables, and the `powx` / `mul` GF(2⁸) helpers they are generated from, each recomputed and compared entry by entry. · win-arm64: 5 · linux: 5 (linux-x64; linux-arm64: 5) · darwin: 5 · [proof](validation/current/crypto.internal.fips140.aes.md) |
| [`crypto/internal/fips140/bigmod`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/bigmod) | 79 |  | The FIPS 140 module's big-number modular arithmetic — Montgomery round trips, modular add, subtract, multiply, exponentiate and invert, shifts, and the `Nat`/`Modulus` size and encoding rules. Its tests moved here from `crypto/internal/bigmod` at Go 1.24 (one, `TestNewModFromBigZero`, was removed upstream). The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read: ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `crypto/internal/bigmod`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 79 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 79 · linux: 79 (linux-x64; linux-arm64: 79) · darwin: 79 · [proof](validation/current/crypto.internal.fips140.bigmod.md) · [proof](validation/current/crypto.internal.bigmod.md) |
| [`crypto/internal/fips140/ecdh`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/ecdh) | 1 |  | The P-224/P-256/P-384/P-521 group orders checked against `crypto/elliptic`'s own curve parameters; the row's whole content is that the FIPS module and the general implementation agree on `N`. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/crypto.internal.fips140.ecdh.md) |
| [`crypto/internal/fips140/ecdsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/ecdsa) | 10 |  | The FIPS ECDSA scalar plumbing — `randomPoint`'s rejection loop across the supported curves and `hashToNat`'s truncation of a digest to the curve order, at the boundary widths where a digest is longer, shorter and exactly the order's length. · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/crypto.internal.fips140.ecdsa.md) |
| [`crypto/internal/fips140/edwards25519`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/edwards25519) | 54 |  | The edwards25519 group law behind Ed25519 and X25519 — generator/identity arithmetic against Dalek-derived vectors; `ScalarBaseMult`/`ScalarMult`/`VarTimeDoubleScalarBaseMult` cross-checked against each other and against `crypto/elliptic`-independent references; scalar field arithmetic with `SetUniformBytes`' 64-byte wide reduction; aliasing-safety sweeps over every receiver/argument overlap; and the lookup-table selectors. Its tests moved here from `crypto/internal/edwards25519` at Go 1.24, all but one: the allocation assert `TestAllocations` moved to `crypto/internal/fips140test` as `TestEdwards25519Allocations` and is disclosed there, so this row discloses nothing. The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: The 1.23.12 anchor's one disclosure, the nistec shape at small scale, leaves with `TestAllocations`: it wants zero over a point addition plus encode round-trips, where Go stack-allocates every temporary and the managed model made 98 golib boxes per run (read then as structural; **deferred** since the 2026-09-23 relabel). ⚠ **RELOCATED AT go1.24.13 (2026-09-20, H10 pre-stage — see *The H10 relocation map* below):** the package is `crypto/internal/fips140/edwards25519` at 1.24.13. Of its 33 declarations, **32 re-validate there** and **1** — `TestAllocations` — moves to `crypto/internal/fips140test` **renamed `TestEdwards25519Allocations`**. Nothing retires. ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `crypto/internal/edwards25519`, which retires with the hop. PRINCIPAL by verdict majority: 54 of 55 verdicts (only `TestAllocations` leaves, renamed into `crypto/internal/fips140test`). The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 54 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 54 · linux: 54 (linux-x64; linux-arm64: 54) · darwin: 54 · [proof](validation/current/crypto.internal.fips140.edwards25519.md) · [proof](validation/current/crypto.internal.edwards25519.md) |
| [`crypto/internal/fips140/edwards25519/field`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/edwards25519/field) | 15 |  | The Ed25519 base field mod 2²⁵⁵−19 — the 51-bit limb representation's carry propagation and 64×64→128 multiply; `Multiply`/`Square`/`Invert`/`SqrtRatio`; constant-time `Select`/`Swap`; canonical `SetBytes`/`Bytes` round-trips at the edge cases; `TestBytesBigEquivalence`, cross-checking the whole encoding against `math/big` over randomized inputs; and `TestAliasing`, driving every method with its receiver aliasing an argument. Its tests moved here, all of them, from `crypto/internal/edwards25519/field` at Go 1.24. The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: The `array<T>` unshaped-instance class held this row. ⚠ **RELOCATED AT go1.24.13 (2026-09-20, H10 pre-stage):** the package is `crypto/internal/fips140/edwards25519/field` at 1.24.13; **all 21 declarations re-validate there**, nothing retires. ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `crypto/internal/edwards25519/field`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 16 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 15 · linux: 15 (linux-x64; linux-arm64: 15) · darwin: 15 · [proof](validation/current/crypto.internal.fips140.edwards25519.field.md) · [proof](validation/current/crypto.internal.edwards25519.field.md) |
| [`crypto/internal/fips140/mldsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/mldsa) | 46 |  | The FIPS 204 ML-DSA module internals — Montgomery-domain field arithmetic (add, subtract, multiply, reduce, centered modulus, infinity norm), `Power2Round` and `Decompose`, the NTT zetas and constants, the ACVP rejection-sampling KATs across ML-DSA-44, -65 and -87, and the CAST rejection paths. · win-arm64: 46 · linux: 46 (linux-x64; linux-arm64: 46) · darwin: 46 · [proof](validation/current/crypto.internal.fips140.mldsa.md) |
| [`crypto/internal/fips140/mlkem`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/mlkem) | 11 | | ML-KEM-768 (Kyber) internals — the mod-3329 field arithmetic checked EXHAUSTIVELY (`TestFieldReduce` walks all 2q² inputs; add/sub/mul walk every ordered pair below q), compress/decompress at every bit width against a `math/big` rational reference, and the ζ and γ constant tables re-derived by modular exponentiation. Go 1.24 split `crypto/internal/mlkem768` in two: its field and compression tests moved here, its round-trip and length-validation tests moved to `crypto/mlkem`, and `TestPQCrystalsAccumulated` (10,000 reference-implementation vectors through the full KEM) was removed upstream. The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: At the 1.23.12 anchor the row also ran the key-generation/encapsulate/decapsulate round trips, the encapsulation-key/ciphertext length-validation matrix, and `TestPQCrystalsAccumulated`: 10,000 reference-implementation vectors through the full KEM, checked by their accumulated SHAKE-128 digest. That test took 417 s of the row's runtime and was the row's reason to exist: the operational guard for the hand-owned `sha3` array-reinterpret fix, which the vendored package's own sources cannot provide. ⚠ **RELOCATED AND SPLIT AT go1.24.13 (2026-09-20, H10 pre-stage):** the package name is gone; its 16 declarations split **9 → `crypto/internal/fips140/mlkem`** (the field and compression internals) and **6 → `crypto/mlkem`** (the four benchmarks, `TestBadLengths`, `TestRoundTrip`), with **`TestPQCrystalsAccumulated` RETIRING** — declared nowhere at 1.24.13. ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `crypto/internal/mlkem768`, which retires with the hop. PRINCIPAL by verdict majority: 9 of 12 verdicts (`TestBadLengths` and `TestRoundTrip` go to `crypto/mlkem`; `TestPQCrystalsAccumulated` retires, declared by neither). The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 10 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 11 · linux: 11 (linux-x64; linux-arm64: 11) · darwin: 11 · [proof](validation/current/crypto.internal.fips140.mlkem.md) · [proof](validation/current/crypto.internal.mlkem768.md) |
| [`crypto/internal/fips140/nistec`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/nistec) | 44 |  | The P-256 precomputed generator table, recomputed entry by entry and compared against the baked one — 43 subtests plus their parent. These 44 are this package's own tests: the tests of the former `crypto/internal/nistec` moved to `crypto/internal/fips140test` at Go 1.24, and the two declarations this package received are benchmarks, which produce no test verdicts. <!-- Until 2026-10-26 (owner ruling OQ-1) the sentence read: ⚠ These 44 are this package's OWN surface at 1.24.13 and NOT an inheritance: the H10 relocation routes `crypto/internal/nistec`'s 2,200 verdicts to `crypto/internal/fips140test` as principal and this package 0 of them, and the two declarations it does receive are BENCHMARKS, which produce no test verdicts — so the row carries no anchor. --> `p256_asm_test.go`'s two page-boundary tests are a named flavour exclusion: their <code>(amd64 &#124;&#124; arm64 &#124;&#124; ppc64le &#124;&#124; s390x) &amp;&amp; !purego &amp;&amp; linux</code> guard does not select under the corpus's own `purego` tag, which is the same shape the `crypto/internal/fips140test` row already states for this family. · win-arm64: 44 · linux: 44 (linux-x64; linux-arm64: 44) · darwin: 44 · [proof](validation/current/crypto.internal.fips140.nistec.md) |
| [`crypto/internal/fips140/rsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/rsa) | 123 |  | The FIPS RSA primitives — Miller-Rabin primality over the witness matrix, the totient, the PKCS#1 v1.5 hash prefixes, and EMSA-PSS encode/verify at every salt length. · win-arm64: 123 · linux: 123 (linux-x64; linux-arm64: 123) · darwin: 123 · [proof](validation/current/crypto.internal.fips140.rsa.md) |
| [`crypto/internal/fips140/subtle`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140/subtle) | 1 |  | Constant-time byte-slice comparison inside the FIPS 140 module (`ConstantTimeLessOrEqBytes`). · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/crypto.internal.fips140.subtle.md) |
| [`crypto/internal/fips140cache`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140cache) | 1 |  | The weak map that ties a precomputed value's lifetime to its key's, as the FIPS 140 module uses it for expensive key precomputation: `TestCache` over hits, misses, the validity check and the constructor. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/crypto.internal.fips140cache.md) |
| [`crypto/internal/fips140only`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140only) | 1 |  | The `GODEBUG=fips140=only` enforcement switch. Its one test, `TestFIPS140Only`, needs a FIPS 140-capable build, so it skips on both runtimes here and both record the same skip. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/crypto.internal.fips140only.md) |
| [`crypto/internal/fips140test`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/fips140test) | 2274 | 8 | The NIST P-curve group law at purego fidelity — the `ScalarMult` ladder across P224/P256/P384/P521 at every boundary scalar (0 and ±k around the group order, powers of two, every small scalar); `TestEquivalents`' addition-chain identities; and the compressed/uncompressed point round-trips. The asm-flavor-only tests (`p256_asm_table`, `ordinv`) are named flavor exclusions: the corpus reproduces `-tags purego`, and the manifest declares what only the native flavor runs. Its eight disclosed verdicts are one shape, the want-zero `AllocsPerRun` family, in seven `deferred` entries: `TestEdwards25519Allocations` and `TestNISTECAllocations/P{224,256,384,521}` (each a `TestAllocations` that moved here at Go 1.24 from `crypto/internal/edwards25519` or `crypto/internal/nistec`, renamed, its pin unchanged), `TestXAESAllocations` and `TestMLDSAAllocations`, with the parent `TestNISTECAllocations` counted through the disclosed-parent aggregation. Go's escape analysis keeps every point, field element and buffer off the heap where the managed model must box it. The row's other tests also came from `crypto/internal/nistec` (`TestScalarMult`, `TestEquivalents`) and from `crypto/internal/alias` at Go 1.24. `TestP256PrecomputedTable` is not lost: its file was renamed `p256_asm_table_test.go` → `p256_table_test.go` and its build guard inverted to <code>(!amd64 &amp;&amp; …) &#124;&#124; purego</code>, which the corpus's own `purego` tag satisfies, so it is selected and converted; what the corpus excludes is the assembly variant, which it is defined never to have. The first proof link is this package's own record; the other two are the earlier packages' records, whose figures are those runs', not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here (the entry list above is the committed manifest's at that date: seven deferred entries, eight disclosed verdicts with the aggregate parent, per the go1.26.10 proof page): Its six pins (seven disclosed verdicts, the inherited want-zero `AllocsPerRun` family the inheritance note below lists) are all **deferred**, with no floor, since the 2026-09-23 relabel. At the 1.23.12 anchor, `crypto/internal/nistec` disclosed five of them (`TestAllocations`' four curve subtests plus their aggregate parent) at 8,484–17,090 golib boxes per run over whole scalar multiplications, measured at the B2 kind-split emission. ⚠ **RELOCATED AND SPLIT AT go1.24.13 (2026-09-20, H10 pre-stage):** its 5 declarations split **2 → `crypto/internal/fips140/nistec`** (`BenchmarkScalarBaseMult`, `BenchmarkScalarMult`) and **3 → `crypto/internal/fips140test`** (`TestEquivalents`, `TestScalarMult`, and `TestAllocations` **renamed `TestNISTECAllocations`**). Nothing retires. ⚠ `TestP256PrecomputedTable` is **NOT lost**: its file was renamed `p256_asm_table_test.go` → `p256_table_test.go` and its build guard inverted to <code>(!amd64 &amp;&amp; …) &#124;&#124; purego</code>, which the corpus's own `purego` tag SATISFIES — it is selected at 1.24.13 and the converter emits it. What the corpus excludes is the assembly variant, which it is defined never to have. ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `crypto/internal/alias` · `crypto/internal/nistec`, which retires with the hop. PRINCIPAL by verdict majority: `crypto/internal/alias` whole (its sole successor), and `crypto/internal/nistec` at **2,200 of 2,200** verdicts — `fips140/nistec` declares NONE of `nistec`'s three families at 1.24.13 and this package declares all three. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. The seven disclosed verdicts are ONE shape, the want-zero `AllocsPerRun` family this package inherits at 1.24.13: `TestEdwards25519Allocations` and `TestNISTECAllocations/P{224,256,384,521}` re-pinned from the retired `crypto/internal/edwards25519` and `crypto/internal/nistec` rows with `class` and `signature` verbatim, plus `TestXAESAllocations` newly authored — six pins, with the parent `TestNISTECAllocations` counted through the disclosed-parent aggregation. All **structural**: Go's escape analysis keeps every point, field element and buffer off the heap where the managed model must box it. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 batch 7, converter `d5414aa15`), 2260 matched and 7 disclosed. The second and third are the anchors above, kept as provenance: their figures are the 1.23.x runs', not this row's. --> <!-- Re-banked 2026-11-14 (the 1.26.11 patch hop, H10, at 5bdf0a90bf, go1.26.11): windows 2274 + 8 (local sweep, validated, 0 undisclosed), the +4 from go1.26.11's changed fips_test.go. Until then the column read 2270. linux 2274 + 8 on both RIDs (arch-both shard 43588190175, evidence rebank-1.26.10.4/linux-arm64/evidence/h10-go1.26.11) and darwin 2274 + 8 on both RIDs (shard 43588192951, the same 8 disclosed). Until then linux and darwin read 2270 + 8. --> · win-arm64: 2274 + 8 · linux: 2274 + 8 (linux-x64; linux-arm64: 2274 + 8) · [proof](validation/current/crypto.internal.fips140test.md) · [proof](validation/current/crypto.internal.alias.md) · darwin: 2274 + 8 · [proof](validation/current/crypto.internal.nistec.md) |
| [`crypto/internal/sysrand`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/internal/sysrand) | 6 |  | The OS entropy source — `Read` at every buffer shape including empty, the byte-value distribution, concurrent readers, and the no-`getrandom` and no-`urandom`-fallback paths. `TestReadError` is cgo-gated and does not select at CGO 0. · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/crypto.internal.sysrand.md) |
| [`crypto/md5`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/md5) | 15 | 1 | MD5 — the golden digest matrix, binary marshal/unmarshal of a half-written state, large-input block handling, and `cryptotest.TestHash`'s stateful-write matrix; deferred alloc-count disclosure. · win-arm64: 15 + 1 · linux: 15 + 1 (linux-x64; linux-arm64: 15 + 1) · darwin: 15 + 1 · [proof](validation/current/crypto.md5.md) |
| [`crypto/mlkem`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/mlkem) | 8 |  | ML-KEM (FIPS 203) encapsulate/decapsulate end to end — the round trip at both parameter sets, the bad-length rejections, the accumulated known-answer digest, and the constant size contracts. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · [proof](validation/current/crypto.mlkem.md) |
| [`crypto/pbkdf2`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/pbkdf2) | 5 |  | PBKDF2 over real HMAC-SHA-1 and HMAC-SHA-256 — the RFC 6070 vectors, the maximum and zero key-length boundaries, and the FIPS service indicator. · win-arm64: 5 · linux: 5 (linux-x64; linux-arm64: 5) · darwin: 5 · [proof](validation/current/crypto.pbkdf2.md) |
| [`crypto/rand`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/rand) | 314 | 1 | Cryptographically secure random integers over the real `math/big` arithmetic — `Int`'s rejection-sampled bit-mask loop across the whole modulus matrix, `Prime` generation and its degenerate bit-length errors, the `Read`/`Reader` surface, and the empty-max panic contract. Its one disclosure is `TestAllocations`' want-zero `AllocsPerRun` over a 32-byte `make` plus `rand.Read`: two golib-site objects per run where Go's escape analysis keeps the buffer on the stack. **Deferred**, not structural: the run's own unit note reports a COUNT in Go's own units, and nothing in the CLR's object model requires an allocation on that path. · win-arm64: 314 + 1 · linux: 314 + 1 (linux-x64; linux-arm64: 314 + 1) · darwin: 314 + 1 · [proof](validation/current/crypto.rand.md) |
| [`crypto/rc4`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/rc4) | 75 | | RC4 keystream golden vectors across every key length, and the in-place `XORKeyStream` block matrix. · win-arm64: 75 · linux: 75 (linux-x64; linux-arm64: 75) · darwin: 75 · [proof](validation/current/crypto.rc4.md) |
| [`crypto/rsa`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/rsa) | 590 | 1 | RSA end to end over the converted `math/big`, `crypto/internal/fips140/rsa` and `crypto/internal/fips140/bigmod` — key generation at every size, including multi-prime; PKCS#1 v1.5 and OAEP encrypt/decrypt with and without a blinding source; PSS sign/verify across every salt-length mode against the OpenSSL and RSA-Labs golden vectors; key validation and the small-key/overlong/unpadded rejection paths; and the several-hundred-case `TestEverything` matrix over the key-size × hash × scheme cross-product. Deferred alloc-count disclosure. · win-arm64: 590 + 1 · linux: 590 + 1 (linux-x64; linux-arm64: 590 + 1) · darwin: 590 + 1 · [proof](validation/current/crypto.rsa.md) |
| [`crypto/sha1`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/sha1) | 15 | 1 | SHA-1 — the struct-carrying-arrays value copy `Sum` depends on; binary marshal round-trips. · win-arm64: 15 + 1 · linux: 15 + 1 (linux-x64; linux-arm64: 15 + 1) · darwin: 15 + 1 · [proof](validation/current/crypto.sha1.md) |
| [`crypto/sha256`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/sha256) | 31 | 2 | SHA-224/256 golden vectors and `cryptotest.TestHash`'s stateful-write matrix. · win-arm64: 31 + 2 · linux: 31 + 2 (linux-x64; linux-arm64: 31 + 2) · darwin: 31 + 2 · [proof](validation/current/crypto.sha256.md) |
| [`crypto/sha3`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/sha3) | 59 | 5 | SHA-3 and SHAKE end to end — the hash and XOF matrices, unaligned and one-byte-at-a-time writes, `cSHAKE` accumulation, binary marshal/unmarshal of a partial state, and the FIPS service indicator. The five disclosed verdicts are the `TestAllocations` family — `/New`, `/NewSHAKE`, `/Sum`, `/SumSHAKE` pinned **deferred** at 18/16/16/13 golib objects per run against a want of zero, plus their parent by aggregation. A mechanism can be named (the sponge state object and the closures' non-escaping byte slices), so the excess is reducible bridge work, not a structural floor. · win-arm64: 59 + 5 · linux: 59 + 5 (linux-x64; linux-arm64: 59 + 5) · darwin: 59 + 5 · [proof](validation/current/crypto.sha3.md) |
| [`crypto/sha512`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/sha512) | 48 | 1 | SHA-384/512/512-224/512-256 — the four-variant digest state machine. · win-arm64: 48 + 1 · linux: 48 + 1 (linux-x64; linux-arm64: 48 + 1) · darwin: 48 + 1 · [proof](validation/current/crypto.sha512.md) |
| [`crypto/subtle`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/subtle) | 11 | | Constant-time primitives; word-at-a-time `XORBytes` over the full alignment matrix. · win-arm64: 11 · linux: 11 (linux-x64; linux-arm64: 11) · darwin: 8 + 3 (osx-arm64; osx-x64: 11) · [proof](validation/current/crypto.subtle.md) |
| [`crypto/tls`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/tls) | 5030 | 1 | The flagship networking suite: one row over everything the Windows syscall arcs built — TLS 1.2 and 1.3 handshakes in both roles over real loopback sockets (the managed netpoller and the WSA submit family end to end); session tickets and resumption; QUIC transport events; ECH; the ALPN/SNI/client-auth matrices; certificate chain verification through the Windows system verifier (`CertGetCertificateChain` and the SSL policy check, the opaque-pointer mint round trip); name resolution (`GetAddrInfoW` + `adapterAddresses`); sha3-backed key schedules; and the zero-value regression sets. ⚠ **BoGo interop is host-bound.** `TestBogoSuite` runs BoringSSL's interop runner, which launches the converted shim once per case (3,527 launches measured at Go 1.26.10) inside a fixed 600 s wall. Each converted shim launch costs about 10 s against Go's 85 ms — process start and package init about 3 to 3.7 s with tiering off, then about 6.5 s of cold JIT over the handshake path — so the full suite projects to about 77 minutes on a desktop host (3,527 launches x 10.4 s over about 7.9 concurrent). That is the converted deployment's per-process cost, not a Go 1.26.10 regression and not host speed; what reclaims the fan-out is lowering that cost (ReadyToRun-compiled test hosts, or tiered JIT in spawned child test processes), planned after publication. So the row validates in the third host state below: Go fans out BoringSSL's cases, now 3,526 of them, the converted side gets through only a small part of the suite inside the wall, the root reads Go pass / go2cs fail under its `host-limit` entry, and every one of those rows is withdrawn with the disclosed root, as the proof page lists. No converted verdict outside the suite is lost: the non-BoGo set grew from 1,342 to 1,395 names (17 renamed or removed upstream, 70 new), hence 1,393 matched + 2 disclosed, the second disclosure being `TestWeakCertCache` (Go 1.26's name for `TestCertCache`). `run-validated-sweep.ps1` accepts THREE host states, each only when PROVEN from the run's own comparison record. (1) A host with the BoGo/BoringSSL shim runner **and** the throughput to finish inside its fixed 600 s wall validates the full count. (2) A host **missing** the runner never spawns the case matrix: `TestBogoSuite` collapses to one agreeing verdict on **both** runtimes with **no** Go-side fan-out, and the row validates at 1,340 matched; that absent fan-out is precisely the capability-absent check's discriminator. (3) A host that **has** the runner but cannot clear the wall reads nothing like the second: Go fans out all 3,418 cases while the converted side dies on the deadline with the pinned signature, so the row validates at 1,340 matched / **2** disclosed, the second being `TestBogoSuite`'s own committed `host-limit` entry. The host-limit check admits it only when the withdrawn Go-side rows are **exactly** the 3,418 sub-verdicts validated in the first state, name for name, and the committed manifest pins the root under that class. The two shortfall checks partition on the fan-out, not the root's verdict pair (the third state can report Go fail / C# fail, the second's pair; only the withdrawals tell them apart). Any other shortfall fails the row. The counts in those three states are Go 1.24.13's, validated in the first state with BoringSSL's runner wall raised to 40 minutes on both sides: there `TestBogoSuite`'s 3,419 BoringSSL-interop sub-verdicts were ordinary MATCHED verdicts, case-for-case agreement with Go, not a filtered sample or a disclosed capability, and the one disclosure was codegen-liveness (`TestCertCache`, the `TestOnceXGC`/`TestPoolGC` mechanism), which Linux read as a pass on both sides. On Linux under WSL, a generated /etc/hosts that names localhost IPv4-only breaks Go's own BoGo run, because BoringSSL's runner listens on [::1] while Go's shim dials "localhost"; with that fixed on the host, Go's own `TestBogoSuite` passes natively. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read: ⚠ **RE-BANKED AT go1.26.10 (2026-10-25) IN THE THIRD HOST STATE BELOW:** the runner is present but the converted side gets through only a small part of the suite inside its 600 s wall (its counter stood at about 331 of 6,473 at the wall on H's box), so Go fans out BoringSSL's cases, now 3,526 of them, the root reads Go pass / go2cs fail under its `host-limit` entry, and every one of those rows is WITHDRAWN with the disclosed root, as the proof page lists. No converted verdict outside the suite was lost: the non-BoGo set grew from 1,342 to 1,395 names (17 renamed or removed upstream, 70 new), hence 1,393 matched + 2 disclosed, the second disclosure being `TestWeakCertCache`, re-signed from `TestCertCache`. WHY, measured by H on 2026-10-25: each converted shim launch costs about 10 s against Go's 85 ms -- process start and package init about 3 to 3.7 s at tiering off, then about 6.5 s of cold JIT over the handshake path, repeated in each of the runner's ~3,500 shim launches (3,527 measured at go1.26.10, about one per test it runs) -- so the full suite projects to about 77 minutes on a desktop host (3,527 launches x 10.4 s over about 7.9 concurrent). A same-box A/B against the 1.24.13.7 tree read the same: this is the converted deployment's per-process cost, not a go1.26.10 regression and not host speed. COORD ruled the row banks as read for the publish; the lever that reclaims the fan-out is that per-process cost (ReadyToRun-compiled test hosts, or tiered JIT in spawned child test processes), queued post-publish. The counts in the prose that follows are go1.24.13's, banked in the first state with the runner wall raised to 40m. The flagship networking suite: one row over everything the Windows syscall arcs built — TLS 1.2 and 1.3 handshakes in both roles over real loopback sockets (the managed netpoller and the WSA submit family end to end); session tickets and resumption; QUIC transport events; ECH; the ALPN/SNI/client-auth matrices; certificate chain verification through the Windows system verifier (`CertGetCertificateChain` and the SSL policy check, the opaque-pointer mint round trip); name resolution (`GetAddrInfoW` + `adapterAddresses`); sha3-backed key schedules; and the zero-value regression sets. `TestBogoSuite`'s 3,419 BoringSSL-interop sub-verdicts are ordinary MATCHED verdicts: case-for-case agreement with Go (the window-twelve host-ordering fold's real effect), not a filtered sample or a disclosed capability. The one banked disclosure is codegen-liveness (`TestCertCache`, the `TestOnceXGC`/`TestPoolGC` mechanism). ⚠ **SCOPED TO WINDOWS AND DARWIN AT go1.24.13 (2026-10-05):** linux reads `TestCertCache` pass on both sides (the `linux: 4760` annotation discloses nothing, and a linux run at `dec8cee4b4` named the pin ORPHANED); darwin is unread, so the pin stays in scope there. `run-validated-sweep.ps1` accepts THREE host states, each only when PROVEN from the run's own comparison record. (1) A host with the BoGo/BoringSSL shim runner **and** the throughput to finish inside its fixed 600 s wall banks the full count. (2) A host **missing** the runner never spawns the case matrix: `TestBogoSuite` collapses to one agreeing verdict on **both** runtimes with **no** Go-side fan-out, and the row validates at 1,340 matched; that absent fan-out is precisely the capability-absent check's discriminator. (3) A host that **has** the runner but cannot clear the wall reads nothing like the second: Go fans out all 3,418 cases while the converted side dies on the deadline with the pinned signature, so the row validates at 1,340 matched / **2** disclosed, the second being `TestBogoSuite`'s own committed `host-limit` entry. The host-limit check admits it only when the withdrawn Go-side rows are **exactly** this block's 3,418 banked sub-verdicts, name for name, and the committed manifest pins the root under that class. The two shortfall checks partition on the fan-out, not the root's verdict pair (measured 2026-09-01: the third state can report Go fail / C# fail, the second's pair; only the withdrawals tell them apart). Any other shortfall fails the row. Banked 2026-09-23 with BoringSSL's runner wall raised to 40m on both sides (GOFLAGS) on an 8-core host; the C# side ran in 213 s, inside the standard 600 s wall, on a 48-vCPU host (AZ1 evidence `fad839a224`). On linux (the WSL arm, unprivileged) the fourth, oracle-broken state recorded at b57703b1cd is RETIRED (G, 2026-09-24): the cause was the host, not the corpus. WSL's generated /etc/hosts named localhost IPv4-only, while BoringSSL's runner listens on [::1] and Go's shim dials "localhost" (claude/g-posthop-wsl-loopback 020365abcd). With the owner's hosts fix, Go's own TestBogoSuite passes natively and the row reads the full fan-out: 4760 matched on both sides, with TestCertCache passing on linux (under the raised wall, as the Windows bank ran it). --> <!-- win-arm64: without the BoGo runner on that host, as on darwin; TestBogoSuite is one verdict there. --> · win-arm64: 1504 + 1 · linux: 5031 (linux-x64; linux-arm64: 5031) · darwin: 1504 + 1 · · [proof](validation/current/crypto.tls.md) |
| [`crypto/x509`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/crypto/x509) | 540 | | X.509 end to end — certificates, CSRs and CRLs parsed, created, marshalled and re-parsed across RSA, RSA-PSS, ECDSA, Ed25519, X25519 and DSA; every key encoding (PKCS#1, PKCS#8, SEC1, PKIX) with its mismatched-format and broken-signer rejections; chain building and verification (EKU enforcement, path building, the pathological and long-chain limits, the Windows system verifier); name constraints with the RFC 2821 mailbox grammar and the bad-name sets; hostname and IP matching; the `OID` value type's marshal/unmarshal/equality round-trips; PEM encryption; certificate policies under GODEBUG; the system and hybrid certificate pools; and the duplicate-extension, negative-serial and critical-extension regression sets. The multi-value-`return` arc closed this row: `ParseOID` returned an EMPTY OID beside a nil error until the return-operand spill landed, and `parsePublicKey`/`parsePKCS8PrivateKey` forwarded a VALUE into `any` where Go holds `*ecdh.PublicKey`. 17 of the 540 skip identically on both sides.<!-- Read 2026-10-26 from validation/current/crypto.x509.md (540 matched, 17 skip/skip rows); the row said "17 of the 518" until then. --> · win-arm64: 540 · linux: 532 (linux-x64; linux-arm64: 532) · darwin: 516 · [proof](validation/current/crypto.x509.md) |
| [`database/sql`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/database/sql) | 141 | 2 | The connection pool and the driver contract end to end — `DB`/`Conn`/`Tx`/`Stmt`/`Rows` lifetimes against the `fakedb` driver; idle/open limits and connection reuse under concurrency; context cancellation and the `ErrBadConn` retry loop; prepared-statement dependency tracking and close ordering; and the `convertAssign` scan matrix through the reflection bridge (`driver.Valuer`, `sql.Scanner`, `RawBytes`, user-defined types). `TestConnRaw` measured the frame re-raise: a callee's `finally` re-raising a panic it never caught truncated `Conn.Raw`'s deferred release, so the connection stayed open and the test spent the package's entire deadline on a poll that could not come true. Two alloc-count disclosures: one deferred, one alloc-count-semantics. · win-arm64: 141 + 2 · linux: 141 + 2 (linux-x64; linux-arm64: 141 + 2) · darwin: 141 + 2 · [proof](validation/current/database.sql.md) |
| [`database/sql/driver`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/database/sql/driver) | 1 |  | The driver `Value` contract — `IsValue`/`IsScanValue` over every convertible Go kind and the default converter's integer-range and pointer-indirection rules. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/database.sql.driver.md) |
| [`debug/buildinfo`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/buildinfo) | 211 |  | Build-info extraction from real linked binaries — the ELF/Mach-O/PE/XCOFF reader matrix over the package's own `testdata` executables, and the blob scan repeated at every start offset.<!-- Segment removed 2026-11-08 (the 1.26.10.3 bank, COORD rulings 07:45, 08:21, 09:26): 1.26.10.3 re-bank C1-3: osx-arm64 FAIL, TestReadFile tests platform{runtime.GOOS, runtime.GOARCH} and the converted darwin flavour reports amd64. class (s), the GOARCH flavour: every converted flavour compiles GOARCH = amd64 (src/core/runtime/linux-amd64/extern.cs:375#9dd585, and windows' and darwin's at the same line until the run-time GOARCH seat of 2026-11-09), so on Apple silicon the converted package reports runtime.GOARCH=amd64 against the arch-strict native arm64 oracle (batch 208); structural, not a .3 code fix, and no disclosure admits it. It does not bank darwin at .3 (KnownIssues: on Apple silicon runtime.GOARCH reports amd64). Until then it read `darwin: 211`. --> <!-- Segment re-banked 2026-11-10 (batch 279 bank re-read, COORD): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/GOARCH-279.tsv, os-matrix sweep-shard run 42740799606 at master 9b8af3bd30 (batch 279), both RIDs. G's GOARCH seat reads runtime.GOARCH from the process architecture, so on osx-arm64 the test selects darwin_arm64 and reads 211 of 211 (PASS) on both RIDs; the subtest names differ by RID (TestReadFile/darwin_amd64/... against .../darwin_arm64/...), the count does not. Retires its class (s). --> <!-- win-arm64: TestReadFile adds the host's own platform to its list, windows/arm64 here. --> · win-arm64: 212 · linux: 211 (linux-x64; linux-arm64: 212) · darwin: 211 · [proof](validation/current/debug.buildinfo.md) |
| [`debug/dwarf`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/dwarf) | 41 |  | DWARF debug info — the whole type graph (basic, struct, array, pointer, typedef including a cycle, qualified, unsupported), bit fields and DWARF 4/5 bit offsets, line tables across GCC/Clang and zstd-compressed sections, ranges/rnglists, split and type units. Its reader satisfies an **anonymous** interface via a pointer-receiver method promoted from an exported value embed — the shape whose absent promotion made the run-time method set incomplete. · win-arm64: 41 · linux: 41 (linux-x64; linux-arm64: 41) · darwin: 41 · [proof](validation/current/debug.dwarf.md) |
| [`debug/elf`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/elf) | 32 |  | ELF objects, executables and core files — the header/section/program-header walk over 32- and 64-bit fixtures; symbol tables; `DynValue`; `NOBITS` sections; zlib-compressed debug sections in both the GCC `.zdebug` and gABI `SHF_COMPRESSED` spellings; the `>65280`-section overflow path that moves the counts into section 0; and DWARF relocation application across **twenty** compiler/architecture testdata objects (GCC 4.2 through 9.3 and Clang, over x86, ARM, AArch64, MIPS/MIPS64, PPC/PPC64LE, RISC-V, s390x and SPARC64). The wall was one line, `_ = net.ResolveIPAddr`, which Go writes to force dynamic linkage: a discard whose right-hand side is a method group, the one C# expression form a discard cannot take its type from. · win-arm64: 32 · linux: 32 (linux-x64; linux-arm64: 32) · darwin: 32 · [proof](validation/current/debug.elf.md) |
| [`debug/gosym`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/gosym) | 10 | | Go symbol tables and the `pclntab` line machinery — `LineTable`'s PC↔line mapping and `Table` symbol lookup over a binary the test **compiles from its own `testdata` with the real Go toolchain and then reads back**; the Go 1.15 `pclntab` format read from a gzipped fixture; and package-path splitting for standard-library, remote and generic-instantiation symbol names. The toolchain build runs in `testdata` relative to the package, so this row waited on the converted host reproducing a package's directory *ancestry*, not only its shape. · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/debug.gosym.md) |
| [`debug/macho`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/macho) | 7 |  | Mach-O object files — the load-command walk over the thin and fat testdata corpus, dynamic-symbol parsing including a malformed `LC_DYSYMTAB`, and the relocation/CPU stringer tables. Reached through `saferio.SliceCap` over a slice of the `Load` **interface**, whose Go size `unsafe.Sizeof` answers from Go's own layout rule. · win-arm64: 7 · linux: 7 (linux-x64; linux-arm64: 7) · darwin: 7 · [proof](validation/current/debug.macho.md) |
| [`debug/pe`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/pe) | 10 |  | PE executables and objects — header, section and symbol parsing over the mingw testdata corpus (32- and 64-bit executables and objects, a no-symbols binary, a truncated kernel image); import tables from a real system `ws2_32.dll` found via the search path; the fuzz-derived malformed-input set (invalid optional-header magic, missing optional header, out-of-bounds symbol slices); and two binaries the test **builds with the real Go toolchain and reads back**: a DWARF walk that must find `main.main` at the exact offset the freshly-built program reports about itself at runtime, and a `-H=windowsgui` build's subsystem check. The one divergence was the COFF aux-symbol re-view: Go re-types one 18-byte record as two struct shapes through `unsafe.Pointer`, a free cast over identical Go layouts, but the managed layout pun handed the aux shape's blank `_ [3]uint8` the source's 8-element `Name` array reference. Hand-owning the symbol reader pair (`symbol_impl.cs`) to transcribe the Go layout explicitly closed it, and leaves `File.COFFSymbols` holding exactly the field values Go's memory holds. `TestBSSHasZeros` skips identically on both sides (no gcc on the host). · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/debug.pe.md) |
| [`debug/plan9obj`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/debug/plan9obj) | 2 |  | Plan 9 a.out objects — section table and symbol parsing over the testdata corpus, plus the malformed-file error path. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/debug.plan9obj.md) |
| [`embed/internal/embedtest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/embed/internal/embedtest) | 7 |  | `go:embed` end to end over the real embedded file system — a string, a byte slice and an `embed.FS`, `ReadDir`/`Open`/`ReadFile` across the embedded tree, and the aliasing rule that an embedded byte slice handed to a caller may not be mutated through. · win-arm64: 7 · linux: 7 (linux-x64; linux-arm64: 7) · darwin: 7 · [proof](validation/current/embed.internal.embedtest.md) |
| [`encoding/ascii85`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/ascii85) | 9 | | Ascii85 encode/decode and streaming wrappers. · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/encoding.ascii85.md) |
| [`encoding/asn1`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/asn1) | 55 | | DER marshal/unmarshal end to end — tag and class handling including SET vs SEQUENCE, `asn1:"…"` struct-tag parameters read through the reflection bridge, unexported-field guards probing settability, `big.Int`/bit-string/OID/UTC-time round-trips, and a full certificate walk. Closed by three complementary fixes across two machines (defined-type `Name()`, `StructField.PkgPath`, array dims). · win-arm64: 55 · linux: 55 (linux-x64; linux-arm64: 55) · darwin: 55 · [proof](validation/current/encoding.asn1.md) |
| [`encoding/base32`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/base32) | 26 | | Base32 round-trips; `io.Pipe` rendezvous over the real channel core. · win-arm64: 26 · linux: 26 (linux-x64; linux-arm64: 26) · darwin: 26 · [proof](validation/current/encoding.base32.md) |
| [`encoding/base64`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/base64) | 17 | | Base64 round-trips; goroutine + `time.After` timer path. · win-arm64: 17 · linux: 17 (linux-x64; linux-arm64: 17) · darwin: 17 · [proof](validation/current/encoding.base64.md) |
| [`encoding/binary`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/binary) | 143 | 3 | Reflection-driven Read/Write — the bridge's construction/write-back surface. · win-arm64: 143 + 3 · linux: 143 + 3 (linux-x64; linux-arm64: 143 + 3) · darwin: 143 + 3 · [proof](validation/current/encoding.binary.md) |
| [`encoding/csv`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/csv) | 71 | | CSV parsing; wrapped-error `errors.Is` through the reflection bridge. · win-arm64: 71 · linux: 71 (linux-x64; linux-arm64: 71) · darwin: 71 · [proof](validation/current/encoding.csv.md) |
| [`encoding/gob`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/gob) | 106 | | Go's self-describing binary serialization end to end — the encoder and decoder engines over every kind gob transmits, wire type-graph construction and the `Register`/`GobEncoder`/`GobDecoder`/`BinaryMarshaler` interface paths, indirection and recursive types, cross-type compatibility and the malformed-input regression set. Its last divergence, `TestIgnoreDepthLimit`, was the arc that put `reflect.ArrayOf` and `reflect.StructOf` in the bridge: the test builds a 101-deep nested array and a 101-deep nested struct at RUN TIME, so the row could not close until a Go type nothing declared could be constructed. 5 of the 106 skip identically on both runtimes. · win-arm64: 106 · linux: 106 (linux-x64; linux-arm64: 106) · darwin: 106 · [proof](validation/current/encoding.gob.md) |
| [`encoding/hex`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/hex) | 12 | | Hex encode/decode and error paths. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/encoding.hex.md) |
| [`encoding/json`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/json) | 550 | | JSON end to end — the `Marshal`/`Unmarshal` tables over the 40-field `All` fixture, struct-tag naming and options including `,string` and `omitempty`, embedding with Go's full dominance rules, `Marshaler`/`Unmarshaler`/`TextMarshaler` dispatch at every depth, `RawMessage`, `Number`, the streaming `Encoder`/`Decoder` with `Token`/`More`, `Compact`/`Indent`/`HTMLEscape`, and the cycle, depth and malformed-input error sets. Nearly every case is a reflection walk checked against Go's own answer, making this suite the reflection bridge's broadest proof: ten of its roots were found here, and the last was a map entry read without its element type. · win-arm64: 550 · linux: 550 (linux-x64; linux-arm64: 550) · darwin: 550 · [proof](validation/current/encoding.json.md) |
| [`encoding/xml`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/xml) | 393 | | XML end to end — the `Decoder`'s tokenizer over the whole grammar (nested elements, CDATA, directives, comments, processing instructions, character and HTML entities, `CharsetReader`, `RawToken`/`Skip`/`InputOffset`, and the syntax-error line/column set), namespace resolution and prefix scoping in both directions, `Marshal`/`Unmarshal` over the struct-tag grammar (`XMLName`, `attr`, `chardata`, `cdata`, `innerxml`, `comment`, `omitempty`, `a>b>c` nesting, `any`), `Marshaler`/`Unmarshaler` and their Attr/Text variants at every depth, `EncodeToken` streaming with its well-formedness rules, and the CVE and disallowed-character regression sets. The row is one long reflection walk checked against Go's own answer, which is why its last root was a `reflect.DeepEqual` that could not see a NAMED byte slice's backing array — `CopyToken` really did clone its buffer, and the comparison said otherwise. · win-arm64: 393 · linux: 393 (linux-x64; linux-arm64: 393) · darwin: 393 · [proof](validation/current/encoding.xml.md) |
| [`encoding/pem`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/encoding/pem) | 18 | | PEM block parsing and round-trips. · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/encoding.pem.md) |
| [`errors`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/errors) | 80 | | `errors.Is`/`As`/`Join` — reflection-bridge write-back (`Value.Set`, addressability). · win-arm64: 80 · linux: 80 (linux-x64; linux-arm64: 80) · darwin: 80 · [proof](validation/current/errors.md) |
| [`expvar`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/expvar) | 11 |  | The exported-variable registry — `Int`/`Float`/`String`/`Map`/`Func` publication and atomic update, `Map` key ordering with delete/init, JSON quoting across every rune class, and the `/debug/vars` handler. · win-arm64: 11 · linux: 11 (linux-x64; linux-arm64: 11) · darwin: 11 · [proof](validation/current/expvar.md) |
| [`flag`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/flag) | 24 |  | Command-line flag parsing end to end — definition, `Set` and `Parse` across every builtin flag type at its range and overflow boundaries, `FlagSet` isolation, `ContinueOnError`/`ExitOnError` handling, the `Value`/`Getter`/`Func`/`BoolFunc`/`TextVar` interfaces, redefinition and invalid-name panics, `-h`/`-help` behaviour, and `PrintDefaults`/`Usage` output byte for byte. `TestDefineAfterSet` matches `.*/flag_test.go:.*` against the file `runtime.Caller` reports, an assertion the position map put in reach: the frame names Go's own source, not the converted `.cs`. · win-arm64: 24 · linux: 24 (linux-x64; linux-arm64: 24) · darwin: 24 · [proof](validation/current/flag.md) |
| [`fmt`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/fmt) | 62 | 1 | Formatted I/O end to end — the whole `Printf` verb matrix over every kind with its width/precision/flag combinations, `Formatter`/`Stringer`/`GoStringer`/`error` dispatch and its recursion guards, `%v`/`%+v`/`%#v` of nested structs, maps (ordered by `internal/fmtsort`), slices, funcs, pointers and typed nils, the `Append*`/`Fprint*` and `Sscan*` surfaces, and the panic-in-`String` and bad-verb error texts byte for byte. The reflection bridge's deepest test: `%v` and `%T` ARE `reflect` walks, so every row is a descriptor read checked against Go's own answer. The behavioral suite's ~520 stdout comparisons all run through this package, so validating it strengthens each of them. · win-arm64: 62 + 1 · linux: 62 + 1 (linux-x64; linux-arm64: 62 + 1) · darwin: 62 + 1 · [proof](validation/current/fmt.md) |
| [`go/ast`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/ast) | 36 |  | The Go syntax tree — comment maps and doc association, `FilterFile`/`FilterPackage` deduplication, `Walk`/`Preorder` traversal with early break, and `ast.Fprint`'s reflective dump of a parsed tree (map iteration and unnamed struct types through the reflection bridge). Go 1.26 folded `go/ast/internal/tests` into this package: its one top-level test, `TestSortImportsUpdatesFileImportsField`, is declared here now, and the second proof link is that package's earlier record. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: ⚠ **ABSORBS AN ANCHOR AT go1.26.10 (2026-10-25, H10 roster seat):** this row also carries the **go1.24.13 anchor** of `go/ast/internal/tests`, which retires with the hop. PRINCIPAL by verdict majority, 3 of 3: its one top-level test, `TestSortImportsUpdatesFileImportsField`, is declared here at go1.26.10. The Tests cell is this row's own 9 plus the absorbed 3 until pass 2 re-banks the row at the tip; the second proof link is the absorbed source's record. --> · win-arm64: 36 · linux: 36 (linux-x64; linux-arm64: 36) · darwin: 36 · [proof](validation/current/go.ast.md) · [proof](validation/current/go.ast.internal.tests.md) |
| [`go/build`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/build) | 57 | 1 | The build-context resolver — `Import`/`ImportDir` over the real GOROOT tree, the `+build` and `//go:build` readers across the whole `TestShouldBuild` matrix, `MatchFile` with the GOOS/GOARCH filename rules, the cgo and binary-only paths, `TestDependencies` walking the standard library's own dependency policy, and `TestVendorPackages`. The disclosed row, `TestLocalDirectory`, calls `os.Getwd()` and asserts that `ImportDir` names the result `"go/build"`, which requires cwd to sit under the GOROOT the process REPORTS. The host runs every suite in a sandbox so a test may write without touching the real tree; `ImportDir` then finds no known root and honestly answers `"."`. The ancestry view deliberately does not repoint GOROOT: a directory walk does not descend into a junction, so repointing would regress `compress/gzip` and `path/filepath` (measured: 0 `*.gz` under a mirrored root against the real 4). Same root as `internal/coverage/cfile`'s disclosed row, manifesting differently. · win-arm64: 57 + 1 · linux: 57 + 1 (linux-x64; linux-arm64: 57 + 1) · darwin: 57 + 1 · [proof](validation/current/go.build.md) |
| [`go/build/constraint`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/build/constraint) | 89 | | Build-constraint expression parsing. · win-arm64: 89 · linux: 89 (linux-x64; linux-arm64: 89) · darwin: 89 · [proof](validation/current/go.build.constraint.md) |
| [`go/constant`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/constant) | 9 | | Exact-precision Go constant arithmetic — the int/rational/float representation ladder, `Make`/`Bytes` round trips, `BitLen`, and the full binary/unary operator and comparison matrix. · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/go.constant.md) |
| [`go/doc`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/doc) | 90 | | The godoc extractor — `New`/`NewFromFiles` building a `Package` from a parsed AST over the whole `testdata` package corpus, in all three modes (`default`, `AllDecls`, `AllMethods`), against golden renderings: each of the 19 fixture packages contributes three verdicts. Also exercises type/method/field association including embedded and promoted methods, the exported-filter and blank-identifier paths, error-type recognition, generics with type parameters and constraints, `Synopsis` extraction, import-group detection, and `TestClassifyExamples`/`TestExamples`, which map `Example*` functions onto the identifiers they document. Its one runnable example, `ExampleNewFromFiles`, is deferred with every other `Example` and never factors into the row. · win-arm64: 90 · linux: 90 (linux-x64; linux-arm64: 90) · darwin: 90 · [proof](validation/current/go.doc.md) |
| [`go/doc/comment`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/doc/comment) | 10059 | | Doc-comment parsing and re-printing to text/markdown/HTML over the whole `testdata` corpus, plus a sweep over **every doc comment in the converted standard library's Go sources** — 10,000+ subtests. · win-arm64: 10059 · linux: 10059 (linux-x64; linux-arm64: 10059) · darwin: 10059 · [proof](validation/current/go.doc.comment.md) |
| [`go/format`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/format) | 4 | | gofmt's public entry points — `format.Source` on whole files and partial fragments, and `format.Node`'s no-modify guarantee over a parsed AST. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/go.format.md) |
| [`go/importer`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/importer) | 3 |  | The compiler-keyed importer front end — `ForCompiler`'s dispatch for source, gc and gccgo, including the custom-lookup path. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/go.importer.md) |
| [`go/internal/gccgoimporter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/internal/gccgoimporter) | 4 |  | The gccgo export-data importer — the `.gox` type-parser matrix (aliases, complex constants, escape info, `notinheap`, pointer and interface shapes) and the ELF archive reader that finds export data inside a `.a` member. The two gccgo-installation tests skip on both sides exactly where Go's do. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/go.internal.gccgoimporter.md) |
| [`go/internal/gcimporter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/internal/gcimporter) | 639 |  | The gc export-data importer end to end. `TestImportStdLib` compiles and re-imports all 304 standard-library packages. `TestImportTypeparamTests` compiles each of GOROOT's `test/typeparam` programs, imports the result, and requires the imported package to describe every exported object EXACTLY as a from-source `go/types` type-check of the same file does — a differential test of the converted CHECKER against the converted IMPORTER. This package priced the type-parameter identity wall: 399 of 583 at first census, 475 once an interface map key compared by Go equality, and all 583 once an embedded struct stopped being a shared box.<!-- Segment removed 2026-11-08 (the 1.26.10.3 bank, COORD rulings 07:45, 08:21, 09:26): 1.26.10.3 re-bank C1-5 (run 42481111673): osx-arm64 FAIL 634 of 636, TestImportStdLib/runtime/race/internal/amd64v1 and /internal/runtime/startlinetest Go-absent (the subtest set follows GOARCH through go list, gcimporter_test.go:370), osx-x64 validated 636 at segment. class (s), the GOARCH flavour: every converted flavour compiles GOARCH = amd64 (src/core/runtime/linux-amd64/extern.cs:375#9dd585, and windows' and darwin's at the same line until the run-time GOARCH seat of 2026-11-09), so on Apple silicon the converted package reports runtime.GOARCH=amd64 against the arch-strict native arm64 oracle (batch 208); structural, not a .3 code fix, and no disclosure admits it. It does not bank darwin at .3 (KnownIssues: on Apple silicon runtime.GOARCH reports amd64). Until then it read `darwin: 636`. --> <!-- Segment banked 2026-11-10 (COORD ruling: the arch-count form): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/GOARCH-279.tsv, os-matrix sweep-shard run 42740799606 at master 9b8af3bd30, both RIDs. osx-x64 reads 636 of 636 and osx-arm64 634 of 634, nothing divergent on either. osx-arm64 lacks exactly TestImportStdLib/internal/runtime/startlinetest and TestImportStdLib/runtime/race/internal/amd64v1, the two amd64-only std packages, named in the evidence's `absent` column. The arch-count form (check-roster-format.ps1 Get-ArchCountReading, annotate_darwin.py arch_count) banks the longer RID with the shorter as its note, and refuses a count difference the evidence does not wholly name. Until then the row carried no darwin: segment (the 279 re-read held it for this ruling). --><!-- Updated 2026-12-23 (COORD): one more on every system, TestImportStdLib/internal/mediatype, the package Go 1.26.12 added. Hosted sweep-shard runs, 0 divergent on each: windows 639 of 639 (51274344680), linux-x64 637 and linux-arm64 635 (51278067900), osx-x64 637 and osx-arm64 635 (51274351006), all at e94166983b. The two that arm64 lacks are the amd64-only packages named below. Evidence: H10-D3.tsv and H10-L2.tsv. --> <!-- win-arm64: go list std names two packages fewer on arm64. --> · win-arm64: 637 · linux: 637 (linux-x64; linux-arm64: 635) · darwin: 637 (osx-x64; osx-arm64: 635) · [proof](validation/current/go.internal.gcimporter.md) |
| [`go/internal/srcimporter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/internal/srcimporter) | 7 |  | Type-checking GOROOT FROM SOURCE — `TestImportStdLib` runs the converted `go/types` over every standard-library package's real sources, so a single checker defect anywhere in the language surfaces here as a failed import. `TestImportedTypes` pins the resulting objects; the issue tests cover import cycles, `unsafe` and re-import identity. On Linux, Go's own suite passes under both `CGO_ENABLED=0` and `=1`, and the Linux count equals the Windows one; an earlier Linux oracle failure of `TestImportStdLib` was a host state since cleared. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: On linux the row carries no annotation at go1.24.13 (2026-09-23): Go's own `TestImportStdLib` fails on the linux host, twice, while C# passes (the linux leg's oracle read, `claude/g-linux-leg-evidence` `6836e605ac`, rows.tsv), and a row never carries two Go versions (ledger 2026-09-23 12:10), so its 1.23.12 linux annotation (7) is demoted by name; that oracle read ran with cgo OFF (`CGO_ENABLED=0`, the leg's pin and the sweep's whole-run pin, ledger 06:18), where the 1.23.12 annotation was derived with cgo ON, so the failing read differs from the banked one in cgo state as well as in release, and neither cause is attributed. ⚠ **RE-READ ON LINUX (2026-09-26, `3ffd1d8a8d`):** Go's own suite now passes on the linux host under `CGO_ENABLED=0` AND `=1` (`go test` twice, `-json` with 0 failures, and the pipeline's own oracle), so the 2026-09-23 oracle failure was a host state since cleared, not the cgo-off pin; the annotation below is that reading, equal to windows. --> · win-arm64: 7 · linux: 7 (linux-x64; linux-arm64: 7) · darwin: 7 · [proof](validation/current/go.internal.srcimporter.md) |
| [`go/parser`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/parser) | 183 | | The Go parser end to end — the valid and error corpora, the `ParseFile`/`ParseDir`/`ParseExpr` entry points, identifier resolution into scopes, and `TestParseDepthLimit`/`TestScopeDepthLimit`, which deliberately drive nesting to Go's own `maxNestLev` of 100,001 levels. That is about 400,000 converted frames, which sized the host's per-test stack reservation to Go's 1 GB ceiling. Its package initializer reads the sibling `go/printer`'s sources, so it also proved the ancestry view. · win-arm64: 183 · linux: 183 (linux-x64; linux-arm64: 183) · darwin: 183 · [proof](validation/current/go.parser.md) |
| [`go/printer`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/printer) | 45 | | The Go pretty-printer — the golden-file corpus (declarations, expressions, generics, comments, `//go:build` lines), comment placement and bad-node recovery, `CommentedNode`, and base-indentation modes. · win-arm64: 45 · linux: 45 (linux-x64; linux-arm64: 45) · darwin: 45 · [proof](validation/current/go.printer.md) |
| [`go/scanner`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/scanner) | 12 | | Go's lexical scanner — the whole token and literal matrix, automatic semicolon insertion, `//line` directive handling (valid and invalid), `ErrorList` collection with its sort and one-per-line dedup, and CR stripping in raw strings. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/go.scanner.md) |
| [`go/token`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/token) | 36 | | FileSet/Position machinery; a full `encoding/gob` serialization round-trip — the reflect type-relation mirrors driving real Encoder/Decoder engines. · win-arm64: 36 · linux: 36 (linux-x64; linux-arm64: 36) · darwin: 36 · [proof](validation/current/go.token.md) |
| [`go/types`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/types) | 597 | | The Go type-checker end to end. `TestCheck`, `TestSpec` and `TestFixedbugs` run the language's own conformance corpora file by file; the converted checker must report exactly the errors Go reports, at exactly the positions. `TestStdlib` type-checks all of GOROOT from source. `TestSizeof` asks `reflect` for the amd64 size of every type and object node, making the reflection bridge's Go layout walk a first-class assertion, not an implementation detail. It priced the walk's one process-killing defect: a managed reference classified as a struct, which sent the walk into the BCL's cyclic object graph. · win-arm64: 597 · linux: 597 (linux-x64; linux-arm64: 597) · darwin: 597 · [proof](validation/current/go.types.md) |
| [`go/version`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/go/version) | 3 | | Go version-string comparison. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/go.version.md) |
| [`hash`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash) | 18 | | The `hash.Hash` contract — `encoding.BinaryMarshaler`/`BinaryUnmarshaler` state round-trips across **every** standard-library digest (adler32, crc32/64, the six FNV widths, md5, sha1, and the six SHA-2 variants). · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/hash.md) |
| [`hash/adler32`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash/adler32) | 9 | | Adler-32 checksum. · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/hash.adler32.md) |
| [`hash/crc32`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash/crc32) | 17 | | CRC-32 including **real SSE4.2/PCLMULQDQ hardware paths** via managed intrinsics. <!-- win-arm64: Go skips TestArchCastagnoli and TestArchIEEE on arm64; the windows/amd64 build runs and passes them, so they compare with nothing. --> · win-arm64: 15 · linux: 17 (linux-x64; linux-arm64: 17) · darwin: 17 · [proof](validation/current/hash.crc32.md) |
| [`hash/crc64`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash/crc64) | 12 | | CRC-64 checksum tables. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/hash.crc64.md) |
| [`hash/fnv`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash/fnv) | 62 | | FNV-1/FNV-1a across widths. · win-arm64: 62 · linux: 62 (linux-x64; linux-arm64: 62) · darwin: 62 · [proof](validation/current/hash.fnv.md) |
| [`hash/maphash`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/hash/maphash) | 66 | | Seeded and unseeded hash streams, plus SMHasher avalanche/BIC quality checks whose 100,000-sample bounds exercise a float constant computed from a named untyped integer constant. · win-arm64: 66 · linux: 66 (linux-x64; linux-arm64: 66) · darwin: 66 · [proof](validation/current/hash.maphash.md) |
| [`html`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/html) | 3 | | HTML entity escaping and unescaping — the 2,138 single-rune and 91 two-rune named-entity tables walked longest-match-first, with and without the trailing semicolon; numeric references in decimal and hex, with the Windows-1252 replacement table and the early-termination edges; and an `Unescape(Escape(s)) == s` round trip. Its hot path is what the array-zero-length fix bought: `entity2[name]` is a map whose VALUE is a `[2]rune`, so a miss returns the zero array and the very next expression indexes it. That index panicked while the map-miss zero carried no Go array shape. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/html.md) |
| [`html/template`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/html/template) | 265 | | Contextual auto-escaping, the security property `html/template` exists for: the escaper's state machine across HTML text, attributes, comments, `<script>`, `<style>`, URLs and JS string/regexp contexts, each with its own escaper and filter; the `Content` typed-string exemptions; template cloning, redefinition and `{{block}}` composition through the escaper; and the error matrix. Its verdicts ride the whole `text/template` engine, making it the roster's largest single consumer of the reflection bridge's value plumbing. · win-arm64: 265 · linux: 265 (linux-x64; linux-arm64: 265) · darwin: 265 · [proof](validation/current/html.template.md) |
| [`image`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image) | 8 | | The image model — `Rectangle` algebra, the `At`/`Set`/`SubImage`/`Opaque` contract over every concrete image type, `RGBA64Image` 16-bit access, YCbCr plane geometry and non-overlap, and `image.Decode` through the registered-format table. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · [proof](validation/current/image.md) |
| [`image/color`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image/color) | 10 | | The color models — RGBA/CMYK/YCbCr conversion round-trips and cross-model consistency, alpha-premultiplied NYCbCrA, and the palette's nearest-color search. · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/image.color.md) |
| [`image/draw`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image/draw) | 9 | | Porter-Duff compositing over every image model — clip narrowing through address-taken value parameters, Floyd-Steinberg dithering, and paletted quantization. · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/image.draw.md) |
| [`image/gif`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image/gif) | 28 | | GIF encode/decode over the real LZW coder — interlacing, transparency and palette edge cases, animation loop counts and per-frame disposal, and `image.Decode` reading a PNG through a **blank import**'s registration. · win-arm64: 28 · linux: 28 (linux-x64; linux-arm64: 28) · darwin: 28 · [proof](validation/current/image.gif.md) |
| [`image/jpeg`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image/jpeg) | 19 | | Baseline and progressive JPEG decode/encode — forward and inverse DCT against a reference implementation, zig-zag tables, restart markers, truncated and extraneous scan data, grayscale and CMYK, and a full encode/decode round trip over the shared `image/testdata` fixtures. · win-arm64: 19 · linux: 19 (linux-x64; linux-arm64: 19) · darwin: 19 · [proof](validation/current/image.jpeg.md) |
| [`image/png`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/image/png) | 28 | | The PNG codec end to end — the full PNGSuite decode corpus (every bit depth, palette, interlacing and transparency form) against its `.sng` goldens, Paeth filtering, malformed-stream error paths, and an encode/decode round trip whose RGBA→NRGBA row conversion writes through a **slice-to-array pointer**. · win-arm64: 28 · linux: 28 (linux-x64; linux-arm64: 28) · darwin: 28 · [proof](validation/current/image.png.md) |
| [`index/suffixarray`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/index/suffixarray) | 12 | | SAIS suffix-array construction in both 32- and 64-bit index widths, verified exhaustively over every string up to length 8 on 2- and 3-letter alphabets, plus lookup, regexp `FindAllIndex`, and gob save/restore round trips. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/index.suffixarray.md) |
| [`internal/abi`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/abi) | 1 | 1 | Runtime ABI helpers (`FuncPC`). · win-arm64: 1 + 1 · linux: 1 + 1 (linux-x64; linux-arm64: 1 + 1) · darwin: 1 + 1 · [proof](validation/current/internal.abi.md) |
| [`internal/buildcfg`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/buildcfg) | 4 | | Toolchain build configuration — `GOARM64`/`GOAMD64` feature-level parsing and the `gogoarch` build-tag set. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/internal.buildcfg.md) |
| [`internal/chacha8rand`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/chacha8rand) | 4 | | The ChaCha8 generator behind `math/rand/v2` and the runtime's per-`m` source. `TestOutput` walks the package's own vector through `Next`/`Refill`; `TestMarshal` marshals and unmarshals the state before every single draw; `TestReseed` proves reseeding moves it; `TestBlockGeneric` compares the two block implementations word for word. That last row is the array-SHAPE reinterpret: Go's `block_generic` computes IN PLACE through `(*[16][4]uint32)(unsafe.Pointer(buf))`, a rank change no managed nested-array view can reconstruct. So it and `setup` are hand-owned over a `MemoryMarshal.Cast` alias of the same storage, kept independent of the assembly-replacing `block` (down to reusing the package's own auto-converted `qr`) so the test still compares two implementations, not one against itself. · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/internal.chacha8rand.md) |
| [`internal/coverage/cfile`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/cfile) | 16 | | The coverage runtime's file side — `ProcessCoverTestDir` reading meta and counter files, the emit APIs driven through a real subprocess harness (`TestCoverageApis` builds and runs a covered binary per sub-case, including the emit-to-directory, emit-to-writer and failing-writer paths), `TestApisOnNocoverBinary`, and `GOCOVERDIR` handling. `TestIssue59563TruncatedCoverPkgAll` shells out to the real toolchain twice — `go test -coverpkg=all`, then `go tool cover -func` — and looks for a row prefixed `internal/coverage/cfile/testdata/issue59563/repro.go`, with the coverage of issue 59563 (`large` at 100.0%). <!-- Reworded 2026-11-03 (the 1.26.10.2 pre-refreeze bank seat): the row's one disclosure, scoped to linux, retired as passing there, so the sentence no longer describes a failure. Until then it read "The disclosed row, `TestIssue59563TruncatedCoverPkgAll`, shells out ... and looks for a row prefixed `internal/coverage/cfile/testdata/issue59563/repro.go`. Both subprocesses SUCCEED and the coverage is CORRECT (`large` at 100.0%, the subject of issue 59563). Measured A/B, the control and the sandbox emit an identical 10280 rows differing by one prefix: outside the reported GOROOT, the toolchain reads the staged `src/go.mod` as an ordinary module named `std` and qualifies every path. Same root as `go/build`'s disclosed row, manifesting differently." --> <!-- Segment removed 2026-11-03 (the 1.26.10.2 pre-refreeze bank seat, COORD ruling): this seat deletes the row's disclosure manifest, so the linux segment's 15 + 1 no longer has a disclosure behind it. Under the roster guard's 2h rule a row without a bank reading at the pin carries no segment. The discovery reading at f6666d98a2 is discovery-grade, not a bank reading. The 1.26.10.2 three-OS re-pass at the new freeze tip restores the segment. Until then the segment read `linux: 15 + 1`. --> · win-arm64: 16 · linux: 16 (linux-x64; linux-arm64: 16) · darwin: 16 · [proof](validation/current/internal.coverage.cfile.md) |
| [`internal/coverage/cformat`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/cformat) | 2 | | Coverage report formatting — per-function and per-package percentage rollups, and the empty-package edge. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/internal.coverage.cformat.md) |
| [`internal/coverage/cmerge`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/cmerge) | 2 | | Coverage counter merging — the saturating-add merge policy and the conflicting-metadata clash path. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/internal.coverage.cmerge.md) |
| [`internal/coverage/pods`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/pods) | 1 | | Coverage "pod" collection — grouping meta/counter data files on disk by package, over real temp-directory I/O. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.coverage.pods.md) |
| [`internal/coverage/slicereader`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/slicereader) | 1 | | Coverage slice reader. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.coverage.slicereader.md) |
| [`internal/coverage/slicewriter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/slicewriter) | 1 | | Coverage slice writer. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.coverage.slicewriter.md) |
| [`internal/coverage/test`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/coverage/test) | 6 |  | The coverage meta-data and counter-data formats round-tripped — writer against reader for both, the empty-package meta case, the appended counter segment, and the decode-literal-flag regression from issue 57942. · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/internal.coverage.test.md) |
| [`internal/cpu`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/cpu) | 9 | | The x86 feature-detection tables — the CPUID-derived AVX/AVX2/AVX-512 implication invariants, and the GODEBUG cpu-option machinery reached through `getGOAMD64level`, whose GOAMD64 build level go2cs answers at the amd64 baseline exactly as Go's own assembly does for a build with no `GOAMD64_vN` define. On Linux the two GODEBUG cpu-disable tests (`TestDisableSSE3`, `TestDisableAllCapabilities`) run as Go runs them: the converted runtime sets `DebugOptions` where Go's `cpuinit` does (the GOOS list that applies GODEBUG) and processes the options. Feature detection itself stays all-false, because `cpuid` is an unimplemented asm intrinsic. That default is load-bearing: it routes every feature-gated path to its portable implementation, and enabling real detection would crash on the unimplemented SIMD asm. On Windows both runtimes skip the two tests identically, through the same `MustHaveDebugOptionsSupport` guard. <!-- Segment removed 2026-11-03 (the 1.26.10.2 bank of record, COORD ruling): the re-pass at d9dd8f5499 reads 2 on both RIDs (C1-7, run 41686970694), the count BOARD amendment d780a56fbc predicted. Seat #8 (a) (4f245d9f4b, batch 50) records a test a shipped darwin architecture does not build as targetArchExcluded on both sides, and C1 rooted the 7 withdrawn here at discovery (mailbox 0915beab8f, relay run 41519574001): 2 + 7 is windows' 9. the kit's status reads COUNT only against the 1.26.10.1 segment, and neither the guard's 2h nor annotate_darwin.py banks a COUNT reading, so the segment is removed for this pass, read and not banked. It banks in-hop in a follow-up seat after this one, from the same tip evidence, once the ruled-count table lands (owner G; BOARD, 2026-11-03, lane H). Until then the segment read `darwin: 9`. RE-BANKED 2026-11-03 (the darwin ruled-count seat, batch 145): `$DarwinRuledCounts` in src/check-roster-format.ps1 rules this row at 2/0, citing 4f245d9f4b, d780a56fbc and 0915beab8f, and C1's per-name probe at the tip (relay 41705475766, mailbox 910b0994ed) read the 7 exclusions exactly on both RIDs. The guard's 2h and annotate_darwin.py both bank `darwin: 2` from the same tip evidence. --> <!-- win-arm64: the seven tests of cpu_x86_test.go run in the windows/amd64 build alone; Go does not build that file on arm64. --> · win-arm64: 2 · linux: 9 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/internal.cpu.md) |
| [`internal/dag`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/dag) | 6 | | The dependency-graph language the standard library's own layering rules are written in — rule parsing, topological order, transpose, and transitive reduction. · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/internal.dag.md) |
| [`internal/diff`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/diff) | 13 | | The unified-diff engine over its testdata corpus — every edit shape from empty-to-full through EOF-newline edge cases. · win-arm64: 13 · linux: 13 (linux-x64; linux-arm64: 13) · darwin: 13 · [proof](validation/current/internal.diff.md) |
| [`internal/fmtsort`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/fmtsort) | 3 | | `fmt`'s map-key ordering — `Value.Convert`, arithmetically-ordered pointer/channel tokens, `-tests` init-order relocation. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/internal.fmtsort.md) |
| [`internal/fuzz`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/fuzz) | 52 | | Go's fuzzing engine, the layer below `testing`'s fuzz targets — corpus-file marshal/unmarshal round-trips over every basic type (float edge cases, rune validity, integer overflow, malformed records, Windows line endings), the byte-slice mutator table, input minimization, and the worker queue. The first package validated through the host's `TestMain` **flag bridge**: its `TestMain` calls `flag.Parse()`, which finds the host's own command line declared on `flag.CommandLine` exactly as `testing.Init()` declares `-test.*`. · win-arm64: 52 · linux: 52 (linux-x64; linux-arm64: 52) · darwin: 52 · [proof](validation/current/internal.fuzz.md) |
| [`internal/godebug`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/godebug) | 6 | | The $GODEBUG settings machinery, hand-owned end to end and validated against its own contract. The 12-case parse/override table runs through `t.Setenv` (later entries override earlier, `#` names undocumented settings, `value#pattern` splits). Go layers TWO protocol arms on top: `TestCmdBisect` runs x/tools' **cmd/bisect against the converted test host binary itself**: dozens of spawn-and-classify runs whose `value#pattern` matchers decide per CALL STACK through the converted `internal/bisect` over the runtime's managed traceback surface, hash-stable across processes, converging on exactly the three `BISECT BUG` lines the test's own source marks. `TestMetrics` reads `IncNonDefault`'s per-name counters back as `/godebug/non-default-behavior/<name>:events` through the runtime's metric table (the godebugRegisterMetric shim, the registerPoolCleanup pattern). `TestPanicNilRace` skips identically on both sides (race-build-only). `TestCmdBisect` is a line-attribution assertion: the CLR alone would resolve a caller frame to the last JIT mapping before its return address, and full-opt code keeps none per statement, so a frame would land on the previous call's line; the runtime instead resolves a caller frame at the call it is suspended in, as Go's pc-1 does (the first call at or after a statement boundary, strictly after any other mapping), and the row runs at the Release + tiering-off default. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from "`TestPanicNilRace` ... (race-build-only).": It carried `execution: release-tiered` from the Release+TC0 default flip (2026-09-02) until 2026-10-02: `TestCmdBisect` is a line-attribution assertion, and under the full-opt JIT every bisect frame read the line ABOVE its call (have 145-147, want 146-148), because the CLR resolves a caller frame to the last JIT mapping before its return address and full-opt code keeps none per statement, so the frame landed on the previous call's record. The runtime now resolves a caller frame at the call it is suspended in, as Go's pc-1 does (the first call at or after a statement boundary, strictly after any other mapping), and the row runs at the Release+TC0 default; a layout A/B over 17 line-attribution rows read no other mover. --> · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/internal.godebug.md) |
| [`internal/godebugs`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/godebugs) | 2 | | The GODEBUG registry, cross-checked against the world outside the package: every entry must be documented in GOROOT's `doc/godebug.md` and have a matching `IncNonDefault()` call site, found by running `go list std cmd` through the real toolchain and reading every `.go` file it names. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · · [proof](validation/current/internal.godebugs.md) |
| [`internal/gover`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/gover) | 5 | | Toolchain version ordering. · win-arm64: 5 · linux: 5 (linux-x64; linux-arm64: 5) · darwin: 5 · [proof](validation/current/internal.gover.md) |
| [`internal/mediatype`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/mediatype) | 6 | 1 | Media-type and disposition parsing, new in Go 1.26.12, where `mime` and `net/http` now share it: `Parse`'s lowercased, trimmed type and its `/` checks, `ParseParams` filling a caller's parameter set (RFC 2231 `name*=` extended values, duplicate refusal), `NextParam`, quoted-string unescaping and percent-hex decoding, plus the token and value consumers that moved here from `mime`. Its one disclosed verdict is the want-zero `AllocsPerRun` assert, each counted object attributed. · win-arm64: 6 + 1 · linux: 6 + 1 (linux-x64; linux-arm64: 6 + 1) · darwin: 6 + 1 · [proof](validation/current/internal.mediatype.md) |
| [`internal/pkgbits`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/pkgbits) | 2 |  | The unified IR bitstream — an encoder/decoder round trip and the version gating that rejects a stream the reader does not implement. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/internal.pkgbits.md) |
| [`internal/platform`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/platform) | 1 | | One test, a whole toolchain round trip: `TestGenerated` shells out to `go run cmd/dist list -json -broken`, unmarshals the port list, renders `zosarch.go` through a `text/template`, pipes that through a `gofmt` subprocess on stdin, and byte-compares the result against the `zosarch.go` it reads from the **working directory**. That cwd-relative read is why the row was flagged as a risk and is exactly what it proves: the test host runs beside the package's staged Go sources, so the file resolves and the generated bytes match Go's own. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · · [proof](validation/current/internal.platform.md) |
| [`internal/poll`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/poll) | 13 | | The `fdMutex` reference-count protocol under real contention — its lock/unlock state machine, the reference-overflow panics, `TestMutexStress`'s parallel read/write/close ladder and `TestMutexCloseUnblock`'s blocked-reader wakeup — plus the `eofError` policy and the fd-initialisation checks over real file, console and COM-port handles. The row is priced honestly: this suite is the protocol-and-policy layer; the `os` and `net` rows exercise the FD and netpoll engine beneath it, not this one. · win-arm64: 13 · linux: 12 + 1 (linux-x64; linux-arm64: 12 + 1) · darwin: 12 · [proof](validation/current/internal.poll.md) |
| [`internal/profile`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/profile) | 1 |  | The pprof protobuf codec's packed varint encoding, round-tripped through the white-box test's own `message` implementation. That proved a Go package split across two assemblies still binds its unexported interface methods. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.profile.md) |
| [`internal/reflectlite`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/reflectlite) | 30 | | The reflection mini-bridge end to end — field walks in Go declaration order, the canonical nil func, Go's unexported-method and assignability rules one layer down, and channel DIRECTION at every position it is read: through `new(<-chan int)`, off a struct field's zero, and out of the zero value `Zero(typ)` fabricates. Its three former `chan-direction` disclosures pass, which retired that class. <!-- Until 2026-10-26 (owner ruling OQ-1): "Its three `chan-direction` disclosures retired 2026-08-20 with the class." --> · win-arm64: 30 · linux: 30 (linux-x64; linux-arm64: 30) · darwin: 30 · [proof](validation/current/internal.reflectlite.md) |
| [`internal/runtime/atomic`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/atomic) | 16 | | The runtime's own atomic substrate — contended And/Or ladders across widths (eight goroutines clearing one word bit-by-bit at 8/32/64 bits), Xadduintptr's four-million-op parallel totals, CAS-release ordering, and `TestStorepNoWB`, the store-through-a-bare-`unsafe.Pointer` probe: the pointer mint retains its source box (`FromBox`), so the store lands<!-- Until 2026-10-26 (owner ruling OQ-1): "...probe whose lost write the I5 ruling recorded at 14/15. The mint now RETAINS its source box (`FromBox`), so the store lands..." --> in the very slot the pointer names. `TestUnaligned64` skips identically on both sides (64-bit host). · win-arm64: 16 · linux: 16 (linux-x64; linux-arm64: 16) · darwin: 16 · [proof](validation/current/internal.runtime.atomic.md) |
| [`internal/runtime/cgroup`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/cgroup) | 114 |  | The Linux cgroup v1 and v2 parsing the runtime sizes `GOMAXPROCS` from — CPU limit numbers, `/proc/self/cgroup` and mountinfo lines (well-formed and malformed), path escaping, and the line reader. Pure parsing over fixtures, so it runs on every OS. · win-arm64: 114 · linux: 114 (linux-x64; linux-arm64: 114) · darwin: 114 · [proof](validation/current/internal.runtime.cgroup.md) |
| [`internal/runtime/gc/scan`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/gc/scan) | 19 |  | The garbage collector's span-scanning kernels in their portable Go form — `TestScanSpanPackedGo` and the `TestFilterNil` cases over every nil-elimination shape. The AVX-512 variants run on a host with AVX-512 (with BITALG, GFNI and VBMI) and skip on both sides elsewhere, as in Go. The banked counts are from hosts without it, and what such a host adds is named here · host-conditional (AVX-512 with BITALG, GFNI and VBMI): `TestExpandAVX512/…` (+3076), `TestScanSpanPackedAVX512/…` (+3076), `TestFilterNilAVX512/…` (+14). Where .NET reports AVX-512F unsupported on such a host (`DOTNET_EnableAVX512F=0`, or a runtime policy), Go runs the three families and the converted side skips them, so the row reads red there by design: the families ran on one side only<!-- 2026-11-26 (R, finding 5 nit 2; P3 20261126T064531Z, COORD 064719Z): the sentence saves the next reader the diagnosis. internal/cpu (cpu_x86_impl.cs) takes HasAVX512F from .NET's Avx512F.IsSupported, so a runtime that disables AVX-512 hides the families from the C# side only, and src/_roster.ps1 Test-HostConditionalDelta refuses a family that ran on one side: a red, not a false green. --><!-- 2026-11-23 .5 docs pass (P1), UX-7: process term moved out of visible text: "(BOARD, 2026-11-12)", the findings ledger row of that date. --> <!-- 2026-11-25 (R, finding 5; COORD 20261125T165433Z, R1 ruled 172300Z, same train 172751Z): the open finding (P2's BOARD row of 2026-10-16) is cured. internal/cpu reads HasAVX512BITALG from CPUID as doinit does, and scan/amd64/scan_amd64_impl.cs gives the three kernels managed bodies, so the converted side runs them where Go does. The three family sizes are DERIVED from the Go side of two hosted AVX-512 reads at 7d8e14c094, run 45632015338 and run 45621021627: 3076, 3076 and 14 subtests, identical in both; a non-AVX-512 read (run 45632007896) has none. On windows, TestScanSpanPackedAVX512 still skips at makeMem (no mmap) on both sides, so an AVX-512 windows host adds the other two families only. The sweep accepts the floor or the floor plus exactly whole families (src/_roster.ps1 Test-HostConditionalDelta). --> <!-- Segment removed 2026-11-03 (the 1.26.10.2 bank of record, COORD ruling): the re-pass at d9dd8f5499 reads 3092 on both RIDs (C1-8, run 41688965804), the count BOARD amendment d780a56fbc predicted. Seat #8 (a) (4f245d9f4b, batch 50) records a test a shipped darwin architecture does not build as targetArchExcluded on both sides, and C1 rooted the 3 withdrawn here at discovery (mailbox 0915beab8f, relay run 41519574001): 3092 + 3 is the 3095 linux reads. the kit's status reads COUNT only against the 1.26.10.1 segment, and neither the guard's 2h nor annotate_darwin.py banks a COUNT reading, so the segment is removed for this pass, read and not banked. It banks in-hop in a follow-up seat after this one, from the same tip evidence, once the ruled-count table lands (owner G; BOARD, 2026-11-03, lane H). Until then the segment read `darwin: 3095`. RE-BANKED 2026-11-03 (the darwin ruled-count seat, batch 145): `$DarwinRuledCounts` in src/check-roster-format.ps1 rules this row at 3092/0, citing 4f245d9f4b, d780a56fbc and 0915beab8f, and C1's per-name probe at the tip (relay 41705475766, mailbox 910b0994ed) read the 3 exclusions exactly on both RIDs. The guard's 2h and annotate_darwin.py both bank `darwin: 3092` from the same tip evidence. --> <!-- win-arm64: TestExpandAVX512, TestFilterNilAVX512 and TestScanSpanPackedAVX512 run (and skip) in the windows/amd64 build alone; Go does not build them on arm64. --> · win-arm64: 16 · linux: 3095 (linux-x64; linux-arm64: 3092) · darwin: 3092 · [proof](validation/current/internal.runtime.gc.scan.md) |
| [`internal/runtime/maps`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/maps) | 19 | 108 | The Swiss-table map implementation — group and slot layout, `makemap` across every capacity hint including the negative and overflowing ones, table growth and its duplicate-key paths, iteration over a growing table, and the probe sequence. The 108 disclosed verdicts are ONE class, **runtime-capability**: 58 exact-pinned leaves on the Swiss-map internals plus the 50 ancestors they imply, which the pipeline's parent aggregation discloses without an entry of its own. The pins reach four levels deep (`TestTableGroupCount/makemap/n=-1/escape`), so the implied set is far larger than the top-level parents alone. · win-arm64: 19 + 108 · linux: 19 + 108 (linux-x64; linux-arm64: 19 + 108) · darwin: 19 + 108 · [proof](validation/current/internal.runtime.maps.md) |
| [`internal/runtime/math`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/math) | 1 |  | The allocator's overflow-checked `MulUintptr` across its boundary table — the `uintptr`-typed constant shift whose width decides whether the fast path guards at 2³² or at 1. Its tests moved here, both of them, from `runtime/internal/math` at Go 1.24. (`math` shares the base name and is NOT the successor — it takes none of them.) The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: ⚠ **RELOCATED AT go1.24.13 (2026-09-20, H10 pre-stage):** the package is **`internal/runtime/math`** at 1.24.13; **both declarations re-validate there**, nothing retires. (`math` shares the base name and is NOT the successor — it takes 0 of this row's declarations.) ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `runtime/internal/math`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 1 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.runtime.math.md) · [proof](validation/current/runtime.internal.math.md) |
| [`internal/runtime/sys`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/runtime/sys) | 4 |  | The runtime's own bit intrinsics — `Bswap32`/`Bswap64` and `TrailingZeros32`/`TrailingZeros64` across their full input matrices. Its tests moved here, all 4, from `runtime/internal/sys` at Go 1.24. (`cmd/internal/sys` shares the base name and is NOT the successor — it takes none of them.) The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: ⚠ **RELOCATED AT go1.24.13 (2026-09-20, H10 pre-stage):** the package is **`internal/runtime/sys`** at 1.24.13; **all 4 declarations re-validate there**, nothing retires. (`cmd/internal/sys` shares the base name and is NOT the successor — it takes 0 of this row's declarations.) ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `runtime/internal/sys`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 4 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 4 · linux: 4 (linux-x64; linux-arm64: 4) · darwin: 4 · [proof](validation/current/internal.runtime.sys.md) · [proof](validation/current/runtime.internal.sys.md) |
| [`internal/saferio`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/saferio) | 17 | | Allocation-capped I/O helpers. · win-arm64: 17 · linux: 17 (linux-x64; linux-arm64: 17) · darwin: 17 · [proof](validation/current/internal.saferio.md) |
| [`internal/singleflight`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/singleflight) | 5 | | Duplicate-call suppression — and, in `TestDoAndForgetUnsharedRace`, **1000 goroutines that must all park inside one `Do` before it returns**. That row was the cooperative scheduler's whole bill: under the old ThreadPool executor a parked goroutine held shared capacity, so the test climbed a doubling ladder for 28.7 minutes; on a dedicated thread per goroutine it converges at iteration 8 in **1.2 s**. · win-arm64: 5 · linux: 5 (linux-x64; linux-arm64: 5) · darwin: 5 · [proof](validation/current/internal.singleflight.md) |
| [`internal/strconv`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/strconv) | 47 | | The conversion core `strconv` now delegates to, moved here at go1.26.10: bool, integer, float and complex parsing and formatting (bit sizes, bases, round trips, the testdata corpora), and the decimal, fixed-point and power-of-ten helpers under them. It is validated together with `strconv`, whose count is lower by the 16 tests that moved here. It also succeeds the former `internal/itoa`, whose own tests Go 1.26 removed (the `TestItoa` and `TestUitoa` declared here are `strconv`'s `FormatInt` tests, namesakes only); that package's record stays at [its Go 1.24.13 page](validation/1.24.13.7/internal.itoa.md). <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from "...helpers under them.": Banked from its own reading at go1.26.10 (pass 2, wave 2, 2026-10-25) in one change with `strconv`, as plan §6 rules: `strconv` falls by 16 verdicts, the tests that moved here, and this row reads its own suite. It replaces the inheritance anchor the H10 roster seat gave it from the retired `internal/itoa` (3 verdicts), whose record stays at [its page](validation/1.24.13.7/internal.itoa.md). The `linux:` and `darwin:` segments are still the inherited anchor's until their own legs re-read the row. (Not carried into the visible text: both segments read 47, not the anchor's 3.) --> · win-arm64: 47 · linux: 47 (linux-x64; linux-arm64: 47) · darwin: 47 · [proof](validation/current/internal.strconv.md) |
| [`internal/sync`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/sync) | 106 | | The concurrent hash-trie map (`HashTrieMap`) — its operations, bad and truncated hash functions, and concurrent use as a cache. Its tests moved here from `internal/concurrent` at Go 1.24. The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read: ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `internal/concurrent`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 106 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 106 · linux: 106 (linux-x64; linux-arm64: 106) · darwin: 106 · [proof](validation/current/internal.sync.md) · [proof](validation/current/internal.concurrent.md) |
| [`internal/synctest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/synctest) | 59 | | The bubble runtime behind `testing/synctest`, new at Go 1.24: `Run` isolates a goroutine group on its own fake clock, and `Wait` returns only once every goroutine in the bubble is durably blocked. Timers, `time.After` and `time.Now` inside the bubble (reset, stop, reads before and after the deadline), channels and timers that cross the bubble boundary, `sync.Cond` and `sync.WaitGroup` waits, iterator pull and push, root and child deadlock detection, and `reflect.FuncOf` inside a bubble. On darwin `TestWaitGroupManyBubbles` is withdrawn from both sides by name as `host-fatal`: it keeps 10,100 goroutines alive at once, go2cs runs each on its own OS thread, and macOS caps a process's threads, so the test host dies; Go runs it. The entry retires when goroutines no longer each take an OS thread by default.<!-- Segment banked 2026-11-14 (COORD ruling 11:03Z, P4 seat claude/p4-darwin-synctest @ c3818674b6): os-matrix sweep-shard run 43589630577 on that branch, both RIDs: "status validated; matched 58 of 58 Go / 58 C# verdicts; disclosed 1; undisclosed divergences 0" (osx-arm64 236 s, osx-x64 454 s), equal on both RIDs, so darwin: 58 + 1 with no note. The one disclosure is the darwin-scoped host-fatal entry in src/core/internal/synctest/go2cs_test_disclosures.json. Before it (run 43586434174 at master 314e1d8b60, both RIDs): "matched 56 of 59 Go / 58 C#", the host dying in TestWaitGroupManyBubbles on an OutOfMemoryException at thread start and taking TestHappensBefore and TestWeak with it (the 1.26.10.3 class (c)). The proof page stays the windows record until per-OS proof pages land. CORRECTED 2026-11-14: the +1 was wrong. A segment's + D is the converter's disclosed-divergent count, which a host-fatal entry is not part of (it is withdrawn from both sides and listed in the comparison record's disclosed column only), as runtime/debug's 8 + 1 counts TestFreeOSMemory and not its host-fatal entry. The go1.26.11 re-read (sweep-shard run 43620172118, both RIDs, "matched 58 of 58 Go / 58 C# verdicts; disclosed 1") read DISC 58, disclosed 0 against 58 + 1; the segment is darwin: 58 and the evidence's divergent column is 0. --> · win-arm64: 59 · linux: 59 (linux-x64; linux-arm64: 59) · darwin: 58 · [proof](validation/current/internal.synctest.md) |
| [`internal/syscall/unix`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/syscall/unix) | 7 |  | The one test of the Unix syscall helpers that selects on windows/amd64: `TestKernelVersionGE` and its six version comparisons. Its other tests are Linux-, FreeBSD- or Solaris-only by build tag; until go1.26.10 the package had no test on windows/amd64 at all. · win-arm64: 7 · darwin: 8 · linux: 9 (linux-x64; linux-arm64: 9) · [proof](validation/current/internal.syscall.unix.md) |
| [`internal/syscall/windows`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/syscall/windows) | 7 |  | The Windows syscall shims the rest of the corpus is built on, proven at the two points their own suite reaches. `TestRunAtLowIntegrity` builds a **low-integrity primary token** (`OpenProcessToken`, `DuplicateTokenEx`, then `SetTokenInformation` writing a `TOKEN_MANDATORY_LABEL` whose SID is `S-1-16-4096`), launches a helper subprocess under it through `os/exec`'s `SysProcAttr.Token`, and requires the CHILD to report its own integrity SID back. The pass is non-vacuous: the re-exec'd process reads its ACTUAL token, so a token that never dropped fails the compare. This row also named the non-blittable-struct-by-address class through a POINTER field rather than an array field: `SID_AND_ATTRIBUTES.Sid` converts to a managed `ж<syscall.SID>` where Windows wants a raw native SID address, so the test file is hand-owned against a blittable `NativeTokenMandatoryLabel` mirror carrying `StringToSid`'s opaque native handle as a plain `nuint`. `TestSupportUnixSocket` cross-checks `SupportUnixSocket()` against a real `WSASocket(AF_UNIX, SOCK_STREAM, …)` attempt under `WSA_FLAG_NO_HANDLE_INHERIT`, matching on `WSAEAFNOSUPPORT`/`WSAEINVAL`. · win-arm64: 7 · linux: n/a · [proof](validation/current/internal.syscall.windows.md) |
| [`internal/syscall/windows/registry`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/syscall/windows/registry) | 6 |  | Registry key/value CRUD against the real Windows registry — create/open/delete keys, round-tripping all value types (SZ/EXPAND_SZ/BINARY/DWORD/QWORD/MULTI_SZ), environment-variable expansion, and the localized MUI string path through `RegLoadMUIStringW` against the live time-zone key. Two non-blittable-struct-by-address wrappers reached first here: `GetDynamicTimeZoneInformation`'s DYNAMIC_TIME_ZONE_INFORMATION mirror and `SetDWordValue`/`SetQWordValue`'s explicit byte-buffer construction, both hand-owned against the established remedies. · win-arm64: 6 · linux: n/a · [proof](validation/current/internal.syscall.windows.registry.md) |
| [`internal/sysinfo`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/sysinfo) | 1 |  | The CPU brand string the runtime reports, read through the converted `internal/cpu` name tables. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.sysinfo.md) |
| [`internal/testenv`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/testenv) | 7 | | The capability probes the rest of the standard library's suites gate on — `HasGoBuild`/`MustHaveExec`/`MustHaveGoRun` consistency, and `TestGoToolLocation`, which resolves `../../../bin/go` from the package's own directory and requires `os.SameFile` agreement with `exec.LookPath("go")`. That test pins both halves of the host's execution environment: its working directory and its PATH. · win-arm64: 7 · linux: 7 (linux-x64; linux-arm64: 7) · darwin: 7 · [proof](validation/current/internal.testenv.md) |
| [`internal/trace`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/trace) | 187 |  | The execution-trace reader end to end — real trace corpora parsed through the v2 reader (`TestReaderGolden`'s 21 golden streams open by relative path, the fixture family the single-file bundler fix was proven on); the old-trace (1.11–1.21) format converter over its stress corpora, the suite whose swap corruption rooted the parallel-deref-assignment converter fix; summary/MUD statistics; and `TestTraceCPUProfile`'s live `go run` of a profiled testprog, the first consumer of link-staged fixtures (the sandbox compiles real GOROOT sources through a symlink, closing the internal-import class). Three converter/harness arcs met their measure in this one row: sibling-testdata staging, link-staging, and the parallel-assignment family's third arm. On darwin `TestTraceCPUProfile/Default` and `/AsyncPreemptOff` are disclosed as a native-subprocess skip: both sides run the same native Go testprog, which on the hosted macs sometimes records no profile sample while tracing and skips, on either side; the disagreement is admitted only with Go's own skip message.<!-- Segment banked 2026-11-14 (COORD ruling 11:42Z, P4 seat claude/p4-trace-skip-both @ 4c946e5cad): os-matrix sweep-shard run 43598839509 on that branch, both RIDs. osx-arm64: "status validated; matched 185 of 187 Go / 187 C# verdicts; disclosed 2; undisclosed divergences 0" (534 s), Default Go=skip / C#=pass and AsyncPreemptOff Go=pass / C#=skip. osx-x64: "matched 186 of 187 Go / 187 C# verdicts; disclosed 1; undisclosed divergences 0" (1305 s), AsyncPreemptOff Go=pass / C#=skip, Default skipped on both sides. The arch-strict form banks the RID with more disclosures, osx-arm64, with osx-x64 as its note. (That read's evidence file is superseded by the re-read below: the evidence holds one line per RID.) The split moves from read to read: over 4 stack-probe and 2 sweep-shard reads at master the sides disagreed in 7 of 12 runs of each subtest per RID, in both directions. Before it the row carried no darwin: segment (route 1 not met). RE-READ 2026-11-14 at go1.26.11 (sweep-shard run 43620172118 on the seat merged with master ffaafa144f, both RIDs): "matched 187 of 187 Go / 187 C# verdicts; disclosed 0", neither entry firing; the sweep called it disclosed-moved against 185 + 2. So the segment banks the FLOOR, darwin: 187 (evidence reread/P4-R11.tsv), and the row names both subtests as host-conditional disclosures: a read where k of them fire, in either skip direction, reads 187 - k + k and is absorbed by name (Test-HostConditionalDisclosureDelta). --> · host-conditional-disclosure (native-subprocess skip on the hosted macs): `TestTraceCPUProfile/Default`, `TestTraceCPUProfile/AsyncPreemptOff` · win-arm64: 187 · linux: 191 (linux-x64; linux-arm64: 191) · darwin: 187 · [proof](validation/current/internal.trace.md) |
| [`internal/trace/internal/tracev1`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/trace/internal/tracev1) | 3 | | <!-- Until 2026-10-26 (owner ruling OQ-1) the cell opened: Banked from its own reading at go1.26.10 (pass 2, 2026-10-25), replacing the inheritance anchor the H10 roster seat gave it from the retired `internal/trace/internal/oldtrace`, whose three tests (`TestBuckets`, `TestCorruptedInputs`, `TestParseCanned`) are this package's; that row's record stays at [its page](validation/1.24.13.7/internal.trace.internal.oldtrace.md). The `linux:` and `darwin:` segments are still the inherited anchor's until their own legs re-read the row. --> The pre-1.22 execution-trace parser on its own suite — all 12 canned corpora (1.11–1.21 stress, http, fmt and user-task-region streams) parsed and classified good vs deliberately time-unordered, with STW reason strings checked; eight historically parser-crashing corrupted inputs that must error rather than crash; and the bucketed `Events` container's whole lifecycle (append across bucket boundaries, iterate, pop until every bucket drops). This parser holds the star-deref-of-call parallel swap (`*l.Ptr(i), *l.Ptr(j) = *l.Ptr(j), *l.Ptr(i)`) that the parallel-deref-assignment fix closed after the parent `internal/trace` suite rooted it; this row is the package's own suite validating clean behind the fix. Go 1.26 renamed the package from `internal/trace/internal/oldtrace`, whose three tests (`TestBuckets`, `TestCorruptedInputs`, `TestParseCanned`) are this package's; that package's record stays at [its Go 1.24.13 page](validation/1.24.13.7/internal.trace.internal.oldtrace.md). · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/internal.trace.internal.tracev1.md) |
| [`internal/trace/testtrace`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/trace/testtrace) | 1 |  | The execution-trace test helpers. Its one test, `TestConvertDump`, is a conversion tool that skips unless `-convert` names a trace text file, so both runtimes record the same skip. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.trace.testtrace.md) |
| [`internal/trace/tracev2`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/trace/tracev2) | 1 |  | The v2 execution-trace wire-format definitions: `TestSpecs` checks every event's spec — names, the `dt` first argument of timed events, data and stack events, and the timed-argument limit. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/internal.trace.tracev2.md) |
| [`internal/types/errors`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/types/errors) | 155 |  | Every `go/types` error code, checked two ways against the real type checker: each code's documented Example snippet must produce that code, and the codes must stay dense, uniquely named and correctly styled. Its `walkCodes` type-checks `codes.go` through `go/types.Check` on the way in, so this is also the first package to exercise the converted checker over real source. · win-arm64: 155 · linux: 155 (linux-x64; linux-arm64: 155) · darwin: 155 · [proof](validation/current/internal.types.errors.md) |
| [`internal/unsafeheader`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/unsafeheader) | 6 |  | The runtime's `Slice` and `String` header layouts — `TestTypeMatchesReflectType` holds them to `reflect`'s, and `TestWriteThroughHeader` writes a header field by field and requires the result to alias the original storage. ⚠ **Rejoined at Go 1.26.10:** excluded as E3 at earlier releases on the premise that all 6 verdicts fail structurally, it now matches all 6 on Windows and on Linux, because a header written through its generated setter commits to the variable it views, so a pass is no longer fabrication. Its rejoin moved the numerator and the implementable denominator by one each, as `os/user`'s did. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from here: ⚠ **REJOINED AT go1.26.10 (2026-10-25):** carried as E3 until this bank, on the premise that all 6 verdicts fail structurally. C1's linux reading at `2b51b02d50` matched all 6 (`docs/phase4/DATA-rebank-prep-c1-2026-10-22.md`, item 2): the write-through seat gives a header written through its generated setter a real commit to the variable it views, so a pass is no longer fabrication. COORD ruled shape (a) on 2026-10-22, rejoin and bank in ONE change, and this is the change: pass 2's windows reading is 6 of 6. Numerator and implementable denominator both move by one, as `os/user`'s rejoin did. --> · win-arm64: 6 · linux: 6 (linux-x64; linux-arm64: 6) · darwin: 6 · [proof](validation/current/internal.unsafeheader.md) |
| [`internal/xcoff`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/xcoff) | 3 |  | AIX XCOFF objects — the 32- and 64-bit section and symbol-table readers over the PowerPC testdata executables, `big`-format archive member enumeration, and the malformed-file error path. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/internal.xcoff.md) |
| [`internal/zstd`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/internal/zstd) | 536 | | The Zstandard decompressor — FSE/Huffman table construction, the sliding window, xxhash checksums, and 500+ fuzz-corpus round-trips. Two of the 536, `TestLarge` and `TestAlloc`, need a `zstd` binary on `PATH` and skip identically on both sides without one. A host that has one runs them; `TestAlloc` asserts exactly zero allocations, so expect it to need an allocation disclosure there. <!-- win-arm64: TestAlloc, disclosed as on linux-arm64 and osx-arm64. --> · win-arm64: 535 + 1 · linux: 536 (linux-x64; linux-arm64: 535 + 1) · darwin: 535 + 1 · [proof](validation/current/internal.zstd.md) |
| [`io`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/io) | 60 | 1 | The core reader/writer contracts — pipes over real goroutine rendezvous, `MultiReader`/`MultiWriter` flattening via `runtime.Callers`, `OffsetWriter` on real temp files (`os.runtime_rand`), and `WriteString` interface dispatch under `-tests` renaming. One `deferred` allocation-count disclosure. · win-arm64: 60 + 1 · linux: 60 + 1 (linux-x64; linux-arm64: 60 + 1) · darwin: 60 + 1 · [proof](validation/current/io.md) |
| [`io/fs`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/io/fs) | 21 | | The `fs.FS` interface family — named-interface runtime shells, `fs.Glob` deep recursion, `dirFS` walks. · win-arm64: 21 · linux: 21 (linux-x64; linux-arm64: 21) · darwin: 21 · [proof](validation/current/io.fs.md) |
| [`io/ioutil`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/io/ioutil) | 28 | | The deprecated pre-`os`/`io` shims — `ReadAll`/`ReadFile`/`WriteFile`, `TempFile`/`TempDir` with their bad-pattern and bad-directory matrices, and `TestReadDir`, which lists the PARENT directory and expects the sibling `io` package's own `io_test.go` there. · win-arm64: 28 · linux: 28 (linux-x64; linux-arm64: 28) · darwin: 28 · [proof](validation/current/io.ioutil.md) |
| [`iter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/iter) | 28 | | Pull-style iterators over `Seq`/`Seq2` — `Pull`/`Pull2` run to exhaustion and stopped early at every index, the `next`-after-`stop` and double-`yield` panics with their exact Go texts, and panic and `runtime.Goexit` propagation from *both* sides of the handshake (inside `next` and inside `stop`). The suite is the corpus's only direct test of a coroutine control TRANSFER: Go's `newcoro`/`coroswitch` runtime primitives have no managed counterpart, so they are hand-owned onto a real rendezvous (`golib`'s `Coro`, bound through a `ConditionalWeakTable` keyed on the `ж<coro>` token's identity); the rest of the package is the faithful conversion. Go's own asserts pin the *goroutine accounting*, making this a proof, not a smoke test: `TestPull`/`TestPull2` bracket each phase with exact `runtime.NumGoroutine()` deltas, so the rendezvous must create, park, resume and retire its goroutine on Go's exact schedule, and `TestPullImmediateStop`/`TestPull2ImmediateStop` require a `Pull` whose `next` is never called to leave nothing behind. `TestPullDoubleNext`/`TestPullDoubleNext2` add a `GOMAXPROCS(1)` scheduling case over `runtime.Gosched`. · win-arm64: 28 · linux: 28 (linux-x64; linux-arm64: 28) · darwin: 28 · [proof](validation/current/iter.md) |
| [`log`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/log) | 24 |  | The standard logger — the whole flag matrix (`Ldate`/`Ltime`/`Lmicroseconds`/`Llongfile`/`Lshortfile`/`LUTC`/`Lmsgprefix`) rendered against regexps, prefix placement, `SetOutput`/`SetFlags`/`SetPrefix` on the package logger and a fresh one, concurrent `Output` under `-race`, and the empty-`Print` newline rule. `TestAll` pins **`log_test.go`'s own line numbers** (`63`\|`65`) behind the `Llongfile`/`Lshortfile` prefixes, the assertion the position map exists to answer; it moved this row, since the file half alone gave `log/log_test.go:69`, a position in neither tree. <!-- Segment removed 2026-11-03 (the 1.26.10.2 pre-refreeze bank seat, COORD ruling): this seat deletes the row's disclosure manifest, so the linux segment's 23 + 1 no longer has a disclosure behind it. Under the roster guard's 2h rule a row without a bank reading at the pin carries no segment. The discovery reading at f6666d98a2 is discovery-grade, not a bank reading. The 1.26.10.2 three-OS re-pass at the new freeze tip restores the segment. Until then the segment read `linux: 23 + 1`. --> <!-- Segment removed 2026-11-03 (the 1.26.10.2 pre-refreeze bank seat, COORD ruling): this seat deletes the row's disclosure manifest, so the darwin segment's 23 + 1 no longer has a disclosure behind it. Under the roster guard's 2h rule a row without a bank reading at the pin carries no segment. The discovery reading at f6666d98a2 is discovery-grade, not a bank reading. The 1.26.10.2 three-OS re-pass at the new freeze tip restores the segment. Until then the segment read `darwin: 23 + 1`. --> · win-arm64: 24 · linux: 24 (linux-x64; linux-arm64: 24) · darwin: 24 · [proof](validation/current/log.md) |
| [`log/slog`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/log/slog) | 228 | 21 | Structured logging end to end — the `Record`/`Attr`/`Value` model with the packed-payload `Value` across every `Kind`, `LogValuer` resolution and its cycle guard, `Logger`/`Handler` composition through `WithAttrs`/`WithGroup`, the built-in JSON and text handlers compared output-for-output over a ~50-case table (escapes, empty groups, `ReplaceAttr` rewriting, `json.RawMessage`, `TextMarshaler` errors), level parsing/marshalling and `LevelVar`, the `log` package bridge, and `testing/slogtest`'s conformance suite against both handlers. Its caller-info tests rooted the `-tests` pipeline's internal-test-variant naming defect: an in-package test file compiles INTO its package, so `TestCallDepth` asserts `log/slog.TestCallDepth`, where the derivation leaked the converter's `_internal_test` class token — a systemic frame-naming bug, fixed rather than disclosed, worth four rows. `deferred` disclosures cover the `...any`/`Value` boxing the two-word Go interface avoids. `TestRecordSource`, the founding `host-identity` row, passes whole: the test host's runner is modelled as Go's `testing.tRunner` in `testing.go`, so its depth-2 case reads the frame Go reads. Runs at the Release, tiering-off default: `runtime.Callers` captures a call site and resolves its source position on first read, so the one-second deadline in `TestSetDefault` does not wait on a symbol file. · win-arm64: 228 + 21 · linux: 228 + 21 (linux-x64; linux-arm64: 228 + 21) · darwin: 228 + 21 · [proof](validation/current/log.slog.md) |
| [`log/slog/internal/benchmarks`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/log/slog/internal/benchmarks) | 3 |  | The two hand-written `slog.Handler` implementations `log/slog`'s benchmarks measure against, checked for correctness, not speed — a minimal text handler's rendered output byte-for-byte, and an async handler's ring-buffered `Record` compared attribute by attribute through `slices.EqualFunc` over `slog.Attr.Equal`. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/log.slog.internal.benchmarks.md) |
| [`log/slog/internal/buffer`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/log/slog/internal/buffer) | 1 | 1 | The pool-allocated byte buffer slog's built-in handlers render into — the pooled New/Free round-trip with its oversize-discard rule, and the Write/WriteString/WriteByte append path. One `alloc-count-semantics` disclosure on the zero-alloc pool assert: the deferred Free closure heap-allocates where Go's escape analysis plus pool reuse stays allocation-free. · win-arm64: 1 + 1 · linux: 1 + 1 (linux-x64; linux-arm64: 1 + 1) · darwin: 1 + 1 · [proof](validation/current/log.slog.internal.buffer.md) |
| [`maps`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/maps) | 14 | | Generic map helpers and iterators. · win-arm64: 14 · linux: 14 (linux-x64; linux-arm64: 14) · darwin: 14 · [proof](validation/current/maps.md) |
| [`math`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math) | 76 | | The core numeric package — IEEE edge cases, rounding, `Inf`/`NaN`. · win-arm64: 76 · linux: 76 (linux-x64; linux-arm64: 76) · darwin: 76 · [proof](validation/current/math.md) |
| [`math/big`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/big) | 249 | 2 | Arbitrary-precision `Int`/`Float`/`Rat` arithmetic — the karatsuba/toom multiplication thresholds, GCD and modular machinery, and string/scan round-trips across bases and formats. `TestMulUnbalanced`'s `MemStats` byte budget holds because `len`/`cap` of the named slice `nat` no longer box it on every call. <!-- Segment removed 2026-11-03 (the 1.26.10.2 bank seat 2, COORD ruling): this seat retires TestMulUnbalanced's disclosure, so the linux segment's 248 + 3 claims more disclosures than the manifest's two pins in scope can account for. The discovery reading at f6666d98a2 is discovery-grade, not a bank reading, so nothing replaces it here. The 1.26.10.2 three-OS re-pass at the new freeze tip restores the segment, expected 249 + 2. Until then the segment read `linux: 248 + 3`. --> <!-- Segment removed 2026-11-03 (the 1.26.10.2 bank seat 2, COORD ruling): the darwin segment's 248 + 3 is the hop's reading (h10 evidence, reread r4). After this seat retires TestMulUnbalanced's disclosure, the manifest can account for only 2 in scope on darwin, so the roster guard's 2h rule reads that reading as superseded, and the row carries no segment. The 1.26.10.2 three-OS re-pass at the new freeze tip restores the segment, expected 249 + 2. Until then the segment read `darwin: 248 + 3`. --> · win-arm64: 249 + 2 · darwin: 249 + 2 · linux: 249 + 2 (linux-x64; linux-arm64: 249 + 2) · [proof](validation/current/math.big.md) |
| [`math/big/internal/asmgen`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/big/internal/asmgen) | 11 |  | `math/big`'s assembly generator: `Test` regenerates the arithmetic kernels for each of the ten architectures and requires the output to be byte-identical to the committed `.s` files. · win-arm64: 11 · linux: 11 (linux-x64; linux-arm64: 11) · darwin: 11 · [proof](validation/current/math.big.internal.asmgen.md) |
| [`math/bits`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/bits) | 26 | | Bit-manipulation intrinsics. · win-arm64: 26 · linux: 26 (linux-x64; linux-arm64: 26) · darwin: 26 · [proof](validation/current/math.bits.md) |
| [`math/cmplx`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/cmplx) | 24 | | `complex128` transcendental math. · win-arm64: 24 · linux: 24 (linux-x64; linux-arm64: 24) · darwin: 24 · [proof](validation/current/math.cmplx.md) |
| [`math/rand`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/rand) | 47 | | PRNG streams, including a child-process race test. · win-arm64: 47 · linux: 47 (linux-x64; linux-arm64: 47) · darwin: 47 · [proof](validation/current/math.rand.md) |
| [`math/rand/v2`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/math/rand/v2) | 36 | | The v2 PRNG API (PCG, ChaCha8). · win-arm64: 36 · linux: 36 (linux-x64; linux-arm64: 36) · darwin: 36 · [proof](validation/current/math.rand.v2.md) |
| [`mime`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/mime) | 14 | 1 | MIME type tables and media-type parsing — the first package through the runtime process-control facade (`LockOSThread`, registry reads). · win-arm64: 14 + 1 · linux: 15 + 1 (linux-x64; linux-arm64: 15 + 1) · darwin: 15 + 1 · [proof](validation/current/mime.md) |
| [`mime/multipart`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/mime/multipart) | 53 | | MIME multipart reading and writing — the part reader's boundary scanner over slow, truncated and nested streams, `ReadForm`'s memory/disk spill under the `multipartmaxparts`/`multipartmaxheaders` godebug limits, quoted-printable part decoding, and the writer's boundary generation under concurrent use. A cross-package `//go:linkname` pull reaches `net/textproto`'s size-limited header reader; that forwarder closed all 45 of this package's differential rows at once (L12). · win-arm64: 53 · linux: 53 (linux-x64; linux-arm64: 53) · darwin: 53 · [proof](validation/current/mime.multipart.md) |
| [`mime/quotedprintable`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/mime/quotedprintable) | 5 | | Quoted-printable encoding — the reader's soft-line-break and hex-escape state machine, the writer's line wrapping, and an exhaustive encode/decode round-trip. · win-arm64: 5 · linux: 5 (linux-x64; linux-arm64: 5) · darwin: 5 · [proof](validation/current/mime.quotedprintable.md) |
| [`net`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net) | 509 | 3 | The network stack, over real sockets throughout<!-- Until 2026-10-26 (owner ruling OQ-1): "The network stack: 479 verdicts either side at 1.24.13, ZERO orphans, real sockets throughout" --> — TCP/UDP/Unix dial-listen-accept over IPv4, IPv6 and dual-stack, `Conn` deadline semantics under concurrent readers, `splice`/`sendfile` fast paths, the Windows `WSA` socket surface through the hand-owned blittable mirrors, interface enumeration over the transcribed `IP_ADAPTER_ADDRESSES` chain, and the DNS resolver end to end (`dnsReadConfig`, the message packer, `LookupHost`/`CNAME`/`MX`/`NS`/`TXT`/`SRV`/`Addr` on both the Go and cgo resolver paths, NXDOMAIN classification against a live resolver). The host must be qualified for this row: Go's own reference run fails 26 DNS rows while the `fec0:0:0:ffff::*` IPv6 placeholder resolvers are configured, so every net-family run checks for them first. Three `deferred` disclosures, all zero-alloc asserts Go meets through escape analysis (`TestAllocs` over `WriteMsgUDPAddrPort`/`ReadMsgUDPAddrPort`, `TestTCPReadWriteAllocs` over TCP `Read`/`Write`, Go 1.24's new `TestIPAppendTextNoAllocs`), each read on a DNS-conforming host and pinned against its plan record. ⚠ **HOST QUALIFICATION:** `TestLookupNoSuchHost/LookupHost_NXDOMAIN/default_resolver` needs a resolver that answers NXDOMAIN for `invalid.invalid`. On a network whose resolver answers SERVFAIL the whole family fails on both sides, and Go's own pass there is intermittent, so a Go=pass / C#=fail reading on such a network is an oracle flake, not a conversion fact. On a conforming resolver both sides pass, on Windows and on Linux. It is the same host-qualification class as the IPv6 placeholder resolvers above, so the row carries NO disclosure for it, and the validation host is qualified instead. The macOS count is validated under the agreement rule: the two mac runners' resolvers differ,<!-- Until 2026-10-26 (owner ruling OQ-1) this passage read: "...each read on a DNS-conforming host and pinned against its plan record. Every DNS test passes on both sides at 1.24.13 (2026-09-23). ⚠ **HOST QUALIFICATION AT go1.26.10 (2026-10-25, H10 re-sign):** `TestLookupNoSuchHost/LookupHost_NXDOMAIN/default_resolver` needs a resolver that answers NXDOMAIN for `invalid.invalid`. The i9's answers SERVFAIL, so the whole family fails there on both sides, and Go passed that leaf in only 2 of 13 i9 readings: Go=pass / C#=fail is an oracle flake on that network, not a conversion fact. On a conforming resolver both sides pass, 3 of 3 each (G, windows, at the freeze), and on linux both pass (R, RWSL-1). It is the same host-qualification class as the IPv6 placeholder resolvers above, so the row carries NO disclosure for it, and the bank host is qualified instead (the re-bank plan's pass-2 checklist). The darwin count banks under COORD's agreement ruling (2026-10-26, C1-R r3b, run 40279373649): the two mac runners' resolvers differ," The sentence "Three `deferred` disclosures" read "Three `deferred` disclosures since the H10 relabel", and the host sentence before it read "The HOST, not the conversion, held its bank for a day: Go's own reference run failed 26 DNS rows until the `fec0:0:0:ffff::*` IPv6 placeholder resolvers were replaced, a host-qualification class every net-family run preflights in two lines." --> so 10 keys read Go pass / C# pass on osx-arm64 and Go fail / C# fail on osx-x64 -- `TestLookupNoSuchHost/LookupHost_NXDOMAIN`, `TestLookupNoSuchHost/LookupHost_NXDOMAIN/forced_go_resolver`, `TestLookupNoSuchHost/LookupNS_NXDOMAIN`, `TestLookupNoSuchHost/LookupNS_NXDOMAIN/default_resolver`, `TestLookupNoSuchHost/LookupNS_NXDOMAIN/forced_cgo_resolver`, `TestLookupNoSuchHost/LookupNS_NXDOMAIN/forced_go_resolver`, `TestLookupNoSuchHost/LookupTXT_NXDOMAIN`, `TestLookupNoSuchHost/LookupTXT_NXDOMAIN/default_resolver`, `TestLookupNoSuchHost/LookupTXT_NXDOMAIN/forced_cgo_resolver`, `TestLookupNoSuchHost/LookupTXT_NXDOMAIN/forced_go_resolver` -- and on each RID Go == C# on every one, with 552 matched and 3 disclosed on both; the converted code mirrors the oracle on each architecture, which is what the agreement rule asks. <!-- Segment re-banked 2026-11-03 (the 1.26.10.2 bank of record, COORD ruling): linux 596 + 3 -> 593 + 3, P2's clean re-read at d9dd8f5499 (claude/p2-net-1262c @ 3e25685de7; kept at docs/phase4/rebank-1.26.10.2/linux/rereads/: P2-net.tsv PASS 593, 3 disclosed, 0 diverged; its full key list P2-net-keys.txt). P2's host has no IPv6 stack. Against G-WSL's kept record at the tip (599 keys) P2 lacks EXACTLY TestDialAddrError/tcp4/::1, TestDialAddrError/tcp4/[::1]:0 and TestDialAddrError/tcp6/?0123456789abcdef:0, which the parent skips on an IPv4-only host before generating them (error_test.go:222-224); P2 has no key G-WSL lacks. On an IPv6 host the row reads 596 + 3 (G-WSL at the tip, R-WSL at f6666d98a2). GWSL-1's DIVERGED (TestDialCancel, Go pass, C# skip) is that host's explained flake: Go's own TestDialCancel skips 2 of 40 there. Applied by hand: annotate_linux.py cannot read P2-net.tsv (its stem matches no declared wave), so the re-read sits in rereads/, outside the annotator's directory (BOARD, 2026-11-03, lane H). Until then the segment read `linux: 596 + 3`. --><!-- Segment re-banked 2026-11-08 (the 1.26.10.3 bank, COORD ruling): linux 593 + 3 -> 596 + 3, the IPv6-host form, R-WSL's clean PASS at the bank tip 72043c1a66 (RWSL-1, claude/r-rebank-1263-rwsl1 @ 72b2d7faf3; docs/phase4/rebank-1.26.10.3/linux/RWSL-1.tsv PASS 596, 3 disclosed, 0 diverged). 593 + 3 is the IPv4-ONLY host reading (P2's at the 1.26.10.2 freeze, above): the three TestDialAddrError IPv6 table subtests (error_test.go:222-224) that an IPv4-only host never generates. The 1.26.10.2 bank took 593 + 3 only because that week's IPv6-host reads were not clean (GWSL-1's TestDialCancel flake); at 1.26.10.3 the IPv6-host read is clean, so it banks. Until then the segment read `linux: 593 + 3`. --> <!-- Segment removed 2026-11-03 (the 1.26.10.2 bank of record, COORD ruling): the re-pass at d9dd8f5499 read net and it did not bank on darwin. C1-15 (run 41665739974): osx-arm64 FAIL 541 matched, osx-x64 validated 552 + 3, agree no. Its declared re-run C1-15R (run 41701297335), the reading of record: osx-arm64 FAIL 550 matched with 2 new divergences, osx-x64 validated 552 + 3, agree no. The RIDs part on an environment class, TestLookupNoSuchHost's MX/NS/TXT _NXDOMAIN subtests timing out on the runner VM's resolver (10 parted in C1-15, 1 in C1-15R), and on the arm64-only timing assert TestDialerFallbackDelay. $DarwinAgreementRulings' net entry covers the agree column only where both RIDs read validated. No third run (COORD); a post-hop BOARD row (2026-11-03, lane H) owns it. 2h removed the segment in this seat's first fold (03ef7a598d). Until then it read `darwin: 552 + 3`. 1.26.10.3: osx-x64 validates 552 + 3 with public resolvers; osx-arm64 TestUDPZeroByteBuffer open (u). --><!-- Segment banked 2026-11-09 (post-.3 bank amendment, COORD ruling: bank as read): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/NET-DNS.tsv, run 42617546338 at e45fd4feb5, both RIDs with the sweep-shard dns option. That option replaces the hosted image's resolver on every enabled network service with Cloudflare's and Google's public resolvers and flushes the caches, because the image's resolver can answer invalid.invalid A/AAAA/MX/NS/TXT with SERVFAIL after about 30 s (capture run 42601126242; BOARD 2026-11-09, C1). osx-x64 reads 551 matched + 4 disclosed (TestDialerFallbackDelay's darwin timing entry fires there), 0 undisclosed. osx-arm64 reads 552 + 3, 0 undisclosed; TestDialerFallbackDelay passed on osx-arm64 in this read. The entry is a disclosed timing class that fires on either mac RID: it fired on osx-arm64 in the .3 dns read (run 42513405068: osx-arm64 4 disclosed, osx-x64 552 + 3) and on osx-x64 here. So the arch-strict form banks the RID carrying the extra disclosure, osx-x64, with osx-arm64 as its note (check-roster-format.ps1 2h). No TestLookupNoSuchHost line on either RID. DNSPROBE after the switch, osx-arm64: all 12 kind x resolver lookups of invalid.invalid "notfound=true timeout=false ... no such host" in 4-19 ms (e.g. "phase=after resolver=go kind=MX ms=11 notfound=true timeout=false"). DNSPROBE after the switch, osx-x64: the same in 9-30 ms (e.g. "phase=after resolver=cgo kind=TXT ms=14 notfound=true timeout=false"). Before the switch, on the image's resolver, this read's probe saw NXDOMAIN in 4-32 ms (osx-arm64) and 13-225 ms (osx-x64). The 30 s SERVFAIL is intermittent. Until then the row carried no darwin: segment. --> <!-- Re-banked 2026-11-14 (the 1.26.11 patch hop, H10, at 5bdf0a90bf, go1.26.11): windows 506 + 3 (hosted shard 43586556956 at 049e497c88, validated, 0 undisclosed; its proof page and test files applied from that shard's artifact), the +1 go1.26.11's new TestDialNetipInvalidRaddr. Until then the column read 505. linux 597 + 3 on both RIDs (arch-both shard 43588190175). darwin 553 + 3 on BOTH RIDs (shard 43588192951, with the dns option): TestDialerFallbackDelay's darwin timing entry fired on neither RID in this read, so the arch-strict form's extra disclosure is gone and both RIDs bank as read. Until then linux read 596 + 3 and darwin 551 + 4 (osx-x64; osx-arm64: 552 + 3). --> · win-arm64: 509 + 3 · linux: 600 + 3 (linux-x64; linux-arm64: 600 + 3) · darwin: 557 + 3 · [proof](validation/current/net.md) |
| [`net/http`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http) | 1539 | | HTTP client and server, dual-tested in h1 and h2 (real ALPN-negotiated TLS) mode across nearly every case. Server: `Serve`/`Handler` dispatch, the pattern-based `ServeMux` router (method/host/wildcard segments; `routing_index`/`routing_tree`'s own suites), graceful `Shutdown` and its in-flight-connection drain, chunked and identity transfer-encoding, and the `WriteTimeout`/`ReadTimeout` deadline machinery. Client/Transport: `Do`'s redirects and cookie jar, `persistConn` pooling with idle-connection reuse/eviction, proxy dialing, and the request/response read/write paths, all over real loopback sockets. The bundled HTTP/2 stack (`h2_bundle.cs`, ported near-verbatim from `x/net/http2`) carries its own frame, flow-control and stream-lifecycle suite within this row. At Go 1.24 part of the suite runs inside `testing/synctest` bubbles (fake time, durable blocking); those verdicts agree because `internal/synctest` is hand-owned over golib's bubble and park seam.<!-- Until 2026-10-26 (owner ruling OQ-1) the cell continued: "For exactly that class the row left the banked set at the go1.24.13 hop close (1,370 of 1,387; all 17 divergences were `synctest.Run` leaves and their parents) and re-entered when the synctest work landed (2026-09-25): 1,387 of 1,387, 22 skipped identically on both sides." --> `TestTransportGCRequest`'s 7 rows stay gated (`codegen-liveness`: the finalized object is stored into a wrapper's field and read back through it, as `persistConn.readLoop` does) and are claimed by neither side. Two behaviours of the optimizing JIT (tiering off) are handled for this row. `TestRegisterErr` asserts a registration site captured by `runtime.Caller(3)`, a fixed frame-depth walk, which inlining the walked chain (`ServeMux.Handle` → `register` → `registerErr`) would shift by one frame, so the converter keeps every in-package frame inside a constant `Caller`/`Callers` skip window out of inlining. And `TestMain`'s goroutine-leak check must not count `unique`'s map-cleanup goroutine even when the runtime frame executing its `go` is elided, so golib classifies a goroutine by its start function, as Go does (`gp.startpc`). The row runs at the Release + tiering-off default on both platforms. <!-- Until 2026-10-26 (owner ruling OQ-1) the passage read: "It carried `execution: release-tiered` from Go 1.23.12 until 2026-10-01, for two TC0 defects, one hiding the other. `TestRegisterErr` asserts a registration site captured by `runtime.Caller(3)`, a fixed frame-depth walk, and TC0 inlined the walked chain (`ServeMux.Handle` → `register` → `registerErr`), so that test and its `/a` subtest shifted by one frame; the converter now keeps every in-package frame inside a constant `Caller`/`Callers` skip window out of inlining. With that green, `TestMain`'s goroutine-leak check ran at TC0 for the first time and counted `unique`'s map-cleanup goroutine, because the runtime frame executing its `go` was elided and golib classified the goroutine from that walked creator frame; golib now classifies by the start function, as Go does (`gp.startpc`). It runs at the Release+TC0 default since, on both platforms." --> The Go 1.23.12 record is the write-once [`1.23.12.3/net.http.md`](validation/1.23.12.3/net.http.md). <!-- Re-banked 2026-11-14 (the 1.26.11 patch hop, H10, at 5bdf0a90bf, go1.26.11): windows 1538 (local sweep, validated, 0 disclosed, 0 undisclosed), from go1.26.11's serve_test.go (TestServerMaxBytesHeaderRace, TestServerConnectionReuse and TestServerRequestBodyCloseAfterPartialRead added; TestServerCONNECTSuccess and TestServerCONNECTFailure removed) and the new http1_server_test.go. Until then the column read 1526. linux 1538 on both RIDs (arch-both shard 43588190175) and darwin 1538 on both RIDs (shard 43588192951). Until then linux and darwin read 1526. --> · win-arm64: 1539 · linux: 1539 (linux-x64; linux-arm64: 1539) · darwin: 1539 · [proof](validation/current/net.http.md) |
| [`net/http/cgi`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/cgi) | 39 | 1 | RFC 3875 CGI on both sides of the process boundary, and every host-side verdict is a REAL process spawn: Go's suite makes the test binary its own CGI child (`Path: os.Args[0]`, dispatched by `cgi_main.go` on the `SCRIPT_NAME`/`PATH_INFO` it receives). `TestHostingOurselves` states the shape: one binary, two roles, a live `httptest` server in front. So each row exercises `Handler.ServeHTTP` marshalling a request into the CGI environment, a real child process reading it back and replying, and the parent parsing the reply. Host side (`host.go`): environment construction and its `TestCGIEnvIPv6`, working-directory (`TestDir`) and explicit-`Env` (`TestEnvOverride`) variants; `removeLeadingDuplicates`; the httpoxy mitigation (`TestDropProxyHeader`: a request's `Proxy:` header must never reach the child as `HTTP_PROXY`); `PATH_INFO`/`SCRIPT_NAME` splitting across three root shapes; identity and chunked POST bodies; external (`TestRedirect`) and internal (`TestInternalRedirect`) `Location`; child stderr routing; duplicate response headers; a nil request body; and the malformed-child error matrix (`Test500With*`: no headers, empty headers, missing `Content-Type`). Child side (`child.go`): `Request()` rebuilding an `http.Request` from the CGI environment, including TLS detection and the degraded cases where `HTTP_HOST`, `REMOTE_PORT` or `REQUEST_URI` is absent, plus `Serve`'s content-type sniffing across four body shapes. One disclosure, `TestCopyError` (`runtime-capability`): its `handlerRunning()` probe greps a whole-process goroutine dump for another goroutine's `ServeHTTP` frame, and `runtime.Stack`'s `all` parameter degrades to the calling thread by documented design (the CLR has no supported cross-thread stack walk), so the probe is structurally false. The passing sibling `TestKillChildAfterCopyError` proves the guarded copy-error-kills-the-child behavior on the same run. · win-arm64: 39 + 1 · linux: 39 + 1 (linux-x64; linux-arm64: 39 + 1) · darwin: 39 + 1 · [proof](validation/current/net.http.cgi.md) |
| [`net/http/cookiejar`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/cookiejar) | 17 | | The in-memory RFC 6265 cookie jar, driven by Go's scripted jarTest engine: each scenario is a sequence of set-and-query steps asserting the jar's full sorted content and per-URL cookie selection. Covers creation, update, deletion and expiration semantics (`TestBasics`, `TestUpdateAndDelete`, `TestExpiration`); host-only vs domain cookies, with the public-suffix guard from an injected test `PublicSuffixList` (a local table, no network); the Chromium-compatibility matrices across secure/path/domain selection and cross-domain deletion; host canonicalization through the package's own punycode encoder (`TestPunycode`, `TestCanonicalHost`); jar-key derivation with and without a suffix list; default-path computation; and the issue-19384 empty-host regression. · win-arm64: 17 · linux: 17 (linux-x64; linux-arm64: 17) · darwin: 17 · [proof](validation/current/net.http.cookiejar.md) |
| [`net/http/fcgi`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/fcgi) | 12 |  | The FastCGI record protocol end to end — the child's record dispatch and `FCGI_GET_VALUES` reply, multiplexed request streams over a shared connection, the `ResponseWriter`'s content-type sniffing, and a served request torn down mid-flight. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/net.http.fcgi.md) |
| [`net/http/httptest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/httptest) | 62 | | The HTTP test-server and response-recorder harness. A harness is only as real as the server under it, so this is also a running proof of the converted `net/http`: `TestServer` alone stands up four server flavors (`NewServer`, `NewTLSServer`, and each one's hand-assembled `Unstarted` equivalent) on real loopback listeners and drives 19 verdicts through them — client transport selection, `Close` blocking with a request in flight, `CloseClientConnections`, and requests issued after close. `TestTLSServerWithHTTP2`'s `http2` subtest asserts the server observes `HTTP/2.0`: the bundled HTTP/2 stack negotiates over ALPN on a real TLS socket and both ends agree. The rest is `ResponseRecorder`'s recording semantics (implicit 200, first-code-only, sniffed vs explicit `Content-Type`, `Content-Length`, trailers, flush, nil `Body`, the `HeaderMap`-vs-`Result` split, the panic matrix for non-3-digit codes) and `NewRequest`'s URL, method and body-length inference. · win-arm64: 62 · linux: 62 (linux-x64; linux-arm64: 62) · darwin: 62 · [proof](validation/current/net.http.httptest.md) |
| [`net/http/httptrace`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/httptrace) | 2 | | HTTP client instrumentation hooks — the first row whose verdicts run THROUGH `reflect.MakeFunc`: `compose` walks `ClientTrace`'s func-typed fields with reflect and, where both traces set a hook, replaces the field with a MakeFunc-made func value that `Call`s both. `TestWithClientTrace` layers two traces through the context (`WithClientTrace`/`ContextClientTrace`) and asserts the composed `ConnectStart` fires newest-then-oldest; `TestCompose` drives the composition matrix directly across per-field overrides. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/net.http.httptrace.md) |
| [`net/http/httputil`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/httputil) | 62 | | `ReverseProxy` and the request/response dumpers. A proxy is two HTTP implementations facing each other; nearly every row runs a real `httptest` backend behind a real `httptest` frontend over loopback sockets. Covers hop-by-hop header stripping and `Connection`-listed variants, `X-Forwarded-For` append vs omit, the `Director` and `Rewrite` configurations with the four query-parameter-smuggling regressions that separate raw query preservation from form parsing, `ModifyResponse` and `ErrorHandler` across their four-way matrix, flush-interval selection over seven server-sent-event and `Content-Length: -1` cases, buffer pooling, unannounced trailers, 1xx informational responses via `httptrace`, and panic propagation with the incoming body closed. `TestReverseProxyWebSocket` and its cancellation sibling carry a full protocol upgrade through the proxy, hijacking connections in both directions: the row's strongest statement about the converted socket layer. The dumpers round-trip `DumpRequest`/`DumpRequestOut`/`DumpResponse` over the same servers, including the issue-38352 canceled-request deadlock regression. · win-arm64: 62 · linux: 62 (linux-x64; linux-arm64: 62) · darwin: 62 · [proof](validation/current/net.http.httputil.md) |
| [`net/http/internal`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/internal) | 14 | 1 | HTTP chunked transfer-encoding end to end — the chunked reader/writer round-trip across partial, multiple and byte-at-a-time reads, hex chunk-size parsing with its overflow and empty-value error matrix, the incomplete-chunk and end-read error paths, the malicious-sender overhead detector, and the bare-LF rejection matrix (`TestChunkInvalidInputs`, four subtests) that hardens the reader against request smuggling. One `deferred` disclosure on the interface-shell allocation. · win-arm64: 14 + 1 · linux: 14 + 1 (linux-x64; linux-arm64: 14 + 1) · darwin: 14 + 1 · [proof](validation/current/net.http.internal.md) |
| [`net/http/internal/ascii`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/internal/ascii) | 13 | | ASCII case-insensitive helpers. · win-arm64: 13 · linux: 13 (linux-x64; linux-arm64: 13) · darwin: 13 · [proof](validation/current/net.http.internal.ascii.md) |
| [`net/http/pprof`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/http/pprof) | 15 | | The HTTP handlers behind `/debug/pprof` — the index page and its descriptions, `cmdline`, `symbol`, a one-second CPU `profile`, the execution `trace`, the heap, goroutine, block and mutex profiles, and `TestDeltaProfile`'s `?seconds=` delta over a live mutex hog, which reads the mutex events the hand-owned `sync.Mutex` records.<!-- Segment removed 2026-11-08 (the 1.26.10.3 bank, COORD rulings 07:45, 08:21, 09:26): 1.26.10.3 re-bank C1-10: osx-arm64 TestDeltaProfile Go=skip, C#=pass (pprof_test.go:158, SkipFlaky on arm). class (s), the GOARCH flavour: every converted flavour compiles GOARCH = amd64 (src/core/runtime/linux-amd64/extern.cs:375#9dd585, and windows' and darwin's at the same line until the run-time GOARCH seat of 2026-11-09), so on Apple silicon the converted package reports runtime.GOARCH=amd64 against the arch-strict native arm64 oracle (batch 208); structural, not a .3 code fix, and no disclosure admits it. It does not bank darwin at .3 (KnownIssues: on Apple silicon runtime.GOARCH reports amd64). Until then it read `darwin: 15`. --> <!-- Segment re-banked 2026-11-10 (batch 279 bank re-read, COORD): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/GOARCH-279.tsv, os-matrix sweep-shard run 42740799606 at master 9b8af3bd30 (batch 279), both RIDs. 15 of 15 (PASS) on both RIDs with G's GOARCH seat. Retires its class (s). --> · win-arm64: 15 · linux: 15 (linux-x64; linux-arm64: 15) · darwin: 15 · [proof](validation/current/net.http.pprof.md) |
| [`net/mail`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/mail) | 11 | | RFC 5322 mail message parsing end to end — the address-list grammar across quoted strings, comments and folding white space, RFC 2047 encoded-words in `B` and `Q` form with a custom `WordDecoder`, group syntax, obsolete and malformed input through a shared error matrix, the `Address.String()` round trip back through the parser, and `Date` header parsing including the CFWS-bearing forms. Its verdicts ride on `net/textproto`'s reader and `mime`'s word decoder. · win-arm64: 11 · linux: 11 (linux-x64; linux-arm64: 11) · darwin: 11 · [proof](validation/current/net.mail.md) |
| [`net/netip`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/netip) | 211 | 57 | The IP-address value types end to end — `Addr`/`Prefix`/`AddrPort` across the full parse/format matrix (IPv4, IPv6, zones, 4-in-6, and the `ParseAddr`/`ParsePrefix`/`ParseAddrPort` error tables), the `uint128` arithmetic underneath, `As4`/`As16`/`AsSlice` conversions, `Compare`/`Less` ordering with sorted round-trips, prefix masking/containment/overlap, and binary/text/JSON marshal round-trips. `TestInlining` passes for real: it drives the actual Go toolchain (`go build --gcflags=-m`) through the converted `os/exec`/`testenv` plumbing and reads back the compiler's own inlining report. The 57 disclosed rows are three `AllocsPerRun` families (`TestNoAllocs`, `TestAddrStringAllocs`, `TestParsePrefixAllocs`): want-0/want-1 asserts Go meets by stack allocation and inlining where the converted path measurably heap-allocates, each leaf pinned on its own counter line. They are the zh-box reduction arc's named netip harvest and retire as that arc lands. · win-arm64: 211 + 57 · linux: 211 + 57 (linux-x64; linux-arm64: 211 + 57) · darwin: 211 + 57 · [proof](validation/current/net.netip.md) |
| [`net/rpc`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/rpc) | 15 | | The RPC server and client. Where `net/rpc/jsonrpc` below uses an in-memory `net.Pipe`, every row here runs against a real `net.Listen("tcp", "127.0.0.1:0")` server, and the HTTP half dials an `httptest.NewServer`, so the gob codec, the reflection-driven method dispatch and the converted socket stack are live at once. Covers service registration's signature validation (unexported argument types, non-pointer replies, methods that are not RPC-shaped), the `Arith` round trip over the direct and `DialHTTP` transports on two independently registered servers, the builtin `map`/`slice`/array reply types, `Go`'s asynchronous calls, and the teardown matrix (`Accept` returning after its listener closes, client close racing an in-flight call, codec close, write errors, gob encode failures, the send-deadlock guard). `TestCountMallocs` and `TestCountMallocsOverHTTP` are matched verdicts both runtimes SKIP identically, on Go's own `GOMAXPROCS>1` gate rather than a converted-runtime limitation, so neither is a disclosure. · win-arm64: 15 · linux: 15 (linux-x64; linux-arm64: 15) · darwin: 15 · [proof](validation/current/net.rpc.md) |
| [`net/rpc/jsonrpc`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/rpc/jsonrpc) | 9 |  | JSON-RPC 1.0 client and server codecs driven through the real `net/rpc` server over an in-memory `net.Pipe` — hand-coded request framing, out-of-order concurrent calls, the `map`/`slice`/`[1]int` builtin reply types the server allocates from the method type alone (`reflect.New(mtype.ReplyType.Elem())` — the row that made a fixed-size array's LENGTH reach reflect through a method's pointer parameter), malformed input and output, and the null-result error path. · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/net.rpc.jsonrpc.md) |
| [`net/smtp`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/smtp) | 20 | | The SMTP client end to end, and the first roster row over **real loopback TCP sockets** rather than an in-memory pipe: `TestSendMail`, `TestSendMailWithAuth`, `TestTLSClient` and `TestTLSConnState` each stand up a `net.Listen("tcp", "127.0.0.1:0")` (or `tls.Listen`) server and speak the real dialogue, putting the converted socket stack under test with the protocol. Covers the AUTH mechanisms and their RFC-required TLS/localhost guards (CRAM-MD5, PLAIN, the trailing-space trim, the failure path), HELO-vs-EHLO negotiation with the 8BITMIME and SMTPUTF8 extension advertisements across five subtests, per-command hello-first ordering, and a STARTTLS upgrade whose `ConnectionState` is read back through the converted `crypto/tls` handshake against a self-signed certificate. · win-arm64: 20 · linux: 20 (linux-x64; linux-arm64: 20) · darwin: 20 · [proof](validation/current/net.smtp.md) |
| [`net/textproto`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/textproto) | 27 | | Text-protocol primitives under HTTP/SMTP — MIME header reading with canonicalization (including the want-ZERO `AllocsPerRun` asserts over the common-header fast path, satisfied by the `m[string(b)]` transient-key lookup, hoisted big-const masks and `Once.Do`'s zero-alloc fast path — L11), dot-encoding reader/writer, continued lines, and pipelined request sequencing. · win-arm64: 27 · linux: 27 (linux-x64; linux-arm64: 27) · darwin: 27 · [proof](validation/current/net.textproto.md) |
| [`net/url`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/net/url) | 53 | | URL parsing, escaping and reference resolution — the query encode/decode matrix including semicolon rejection, userinfo, opaque and relative references, `JoinPath`, and `gob`/`JSON`/`TextMarshaler` round-trips of a parsed `URL`. · win-arm64: 53 · linux: 53 (linux-x64; linux-arm64: 53) · darwin: 53 · [proof](validation/current/net.url.md) |
| [`os`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/os) | 6826 | 2 | The operating-system surface — file creation/open/close over the full `O_*` matrix, `Read`/`Write`/`ReadAt`/`WriteAt`/`Seek` with the closed-file and double-close error paths, `Stat`/`Lstat`/`Chmod`/`Chtimes` (with the omit and Unix-zero cases), `Truncate`, `Rename`, `Remove` and `RemoveAll`'s deep and read-only trees, `MkdirTemp`/`CreateTemp` and their pattern rules, directory reading through `ReadDir`/`Readdirnames` and the `DirFS`/`CopyFS` walks, `Getwd`/`Chdir`, the environment block end to end (`Setenv`/`Clearenv`/`Environ` consistency), pipes and their close-race paths, `Executable()`, and the Windows-specific surface: extended-prefix paths past `MAX_PATH`, app-exec-link stats, and the `ErrNotExist`/`ErrExist` mappings behind `os.IsNotExist`. Two disclosures, both `deferred`: `TestUTF16Alloc` (Go's escape analysis stack-allocates the array literal the converted path heap-allocates today; planned against the string-byte-window record's mirror arm) and `TestWriteStringAlloc` (want 0 allocations per run for `File.WriteString`, reading 4; its named retirement plan is the ж-box capability set). ⚠ **HOST CONDITION:** `TestReadlink` with its six `symlink_*` subtests and `TestOpenFileCreateExclDanglingSymlink` with its `InRoot` and `NoRoot` subtests need symbolic-link creation, which Windows grants under Developer Mode or to a holder of `SeCreateSymbolicLinkPrivilege`. On the validating host they run and pass on both runtimes, as the proof page shows. On a host without it they fail on both runtimes, agreeing name for name, so they still count as matched although neither side ran the thing under test: an agreeing failure on an ABSENT CAPABILITY masks a question where one on shared semantics answers it, and the matched count alone cannot tell the two hosts apart. `TestRemoveAllWithExecutedProcess`, which copies the test executable and runs the copy, runs and passes on both sides, because the test host is a relocatable single-file executable. Three declarations are capability-gated and absent from both maps: `TestCmdArgs` (native output block with caller-side `LocalFree`), and `TestDirectoryJunction` and `TestDirectorySymbolicLink` (raw-metal struct overlay on managed bytes). <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read, from "Two disclosures, both `deferred`" (which then ended "since the H10 relabel:"): ⚠ **HOST CONDITION, and the count means nothing without it: eight tests fail AGREEING on both runtimes** — `TestReadlink` with its six `symlink_*` subtests and `TestOpenFileCreateExclDanglingSymlink` — because the bank host does not hold `SeCreateSymbolicLinkPrivilege`, so neither runtime can create the links they read back. They agree name for name and therefore count as matched (685 = 645 pass + 32 skip + 8 agreeing-fail), but **neither side ran the thing under test**: an agreeing failure on an ABSENT CAPABILITY masks a question where one on shared semantics answers it. **683 of 685 is what a host without that privilege can score**, and this row's next bank states its own privilege context rather than inheriting this one. Measured on **G-LAPTOP**, and **no second host has read this row**: the validated sweep enumerates the roster, so a package banking for the first time is outside it by construction and could not cross-check the reading - the next sweep includes it. Three declarations are capability-gated and absent from both maps: `TestCmdArgs` (native output block with caller-side `LocalFree`), and `TestDirectoryJunction` and `TestDirectorySymbolicLink` (raw-metal struct overlay on managed bytes). ⚠ **A SECOND HOST HAS NOW READ THIS ROW AND IT HOLDS THE PRIVILEGE (2026-09-08):** the i7 read it solo at Release with tiering off and got Go **665 pass + 20 skip, ZERO failures**, the converted side 685 with only the two disclosed failing, **683 matched — unchanged**. The eight EXECUTED and passed on both runtimes, so the converted side's behaviour WITH the privilege is measured rather than unmeasured. The matched count is INVARIANT across that axis — all twenty moved rows moved on both sides — so 683 could never have discriminated the two hosts, which is how the clause just above can say no second host has read the row while the proof page already records one. The G-LAPTOP reading stands as the record of that host; the arithmetic, and a contradiction with the proof page's own 2026-09-07 provenance clause, are stated there rather than resolved. **RE-BANKED 2026-09-23 (batch 8d, the H10 relabel re-bank) at 1105 matched and 2 disclosed, read on a host that holds the symlink privilege: the 185 verdict pairs that differ from the prior page are the symlink and `Root` families (162 fail/fail to pass/pass, 20 skip/skip to pass/pass, the two new `TestOpenFileCreateExclDanglingSymlink` subtests `InRoot` and `NoRoot`, and `TestStatLxSymLink` pass to skip), and every pair agrees on both runtimes.** **RE-BANKED 2026-10-01 (TRAIN K) at 1106 matched and 2 disclosed: `TestRemoveAllWithExecutedProcess`, which copies the test executable and runs the copy, runs and passes on both sides, because the test host is a relocatable single-file executable.** --> <!-- Linux re-banked 2026-11-10 (COORD ruling: the +9 is HOST): evidence docs/phase4/rebank-1.26.10.3/linux/C1-R.tsv, os-matrix sweep-shard run 42764020381 at master 9b8af3bd30 on GitHub's hosted linux-x64 runner, the linux row of record: 3840 of 3842 matched, TestRemoveAllNoFcntl and TestWriteStringAlloc disclosed, 0 undisclosed. The control, run 42764017334 at 2e3c8dd78b (the previous reading's own corpus), reads the identical 3842 names and verdicts on the same host type, so no landing grew the count. OTHER HOSTS: G-WSL reads 3831 + 2 at 2e3c8dd78b (rereads/GWSL-RR-dfl.tsv, the segment until then); P1's host read 3833 verdicts at 72043c1a66, pre-fix (P1-1.tsv). The 9 verdicts the hosted runner has and G-WSL lacks are UNNAMED: naming them needs a WSL read that keeps go2cs_test_comparison.json on G's host, which is not queued. --> · win-arm64: 6826 + 2 · linux: 3840 + 2 (linux-x64; linux-arm64: 3840 + 2) · darwin: 3736 + 1 · [proof](validation/current/os.md) |
| [`os/exec`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/os/exec) | 117 | | Running external processes end to end through Go's own helper protocol, which re-executes the test binary as the child, so every `Cmd` path runs against a real process tree: pipes and `StdinPipe`/`StdoutPipe` teardown, `Output`/`CombinedOutput`/`Wait`, `ExtraFiles` handle inheritance, environment de-duplication and NUL rejection, `LookPath` with Windows `PATHEXT` and `ErrDot`, exit-status plumbing, and `context` cancellation with `Cancel`/`WaitDelay` including the interrupt-and-hang matrix. The 27 verdicts once disclosed as the roster's first `host-limit` entry (`TestCommand` and `TestLookPathWindows` COPY the test executable and run the copy, which a framework-dependent apphost could not survive) **pass on their own measurement**<!-- since 2026-08-27 -->: the `-tests` host publishes as a self-contained single-file executable, whose lone relocated copy runs exactly as Go's statically linked binary does, and the entry retired with them per its own self-retiring text. · host-conditional-disclosure (published-host descriptor count): `TestExtraFiles` · win-arm64: 117 · linux: 89 (linux-x64; linux-arm64: 89) · darwin: 87 + 1 · [proof](validation/current/os.exec.md) |
| [`os/exec/internal/fdtest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/os/exec/internal/fdtest) | 1 |  | The file-descriptor existence probe; its one test is Windows-gated and the converted run reaches Go's own `runtime.GOOS` guard and skips exactly where Go does. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/os.exec.internal.fdtest.md) |
| [`os/signal`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/os/signal) | 1 | | Console-signal delivery (Ctrl+Break) through real channels and `select`. On Linux the whole POSIX surface validates through the PosixSignalRegistration bridge carrying Go's sighandler decision: Notify/Stop/Reset/Ignore, the nohup families over inherited SIG_IGN (seeded from real dispositions at start, exactly Go's initsig), NotifyContext, the stress and timing suites, and `TestAllThreadsSyscallSignals` matching Go's own cgo skip via the ENOTSUP hand-own. That skip is the one disclosed row (`cgo-configuration`). The execution tracer's `TestSignalTrace` passes through go2cs's managed execution tracer. · win-arm64: 1 · linux: 30 + 1 (linux-x64; linux-arm64: 30 + 1) · darwin: 30 · [proof](validation/current/os.signal.md) |
| [`os/user`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/os/user) | 23 | | Windows account lookup end to end — `Current()`, `Lookup`/`LookupId` by name and by SID string, `LookupGroup`/`LookupGroupId`, and the local-group membership walk behind `GroupIds()`. This is the consumer the native pointer-out arc was built for: `NetUserGetInfo` and `NetUserGetLocalGroups` return buffers the kernel itself allocates, and `LookupAccountSid` appends the SID bytes *inside* the buffer it fills. That buffer is self-referential, so the transcription anchors it rather than trusting a managed copy; a type-only fix would have passed here and failed intermittently under GC pressure. `lookupUserPrimaryGroup`, `lookupFullNameServer` and `listGroupsForUsernameAndDomain` are hand-converted against those native shapes. · win-arm64: 23 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 6 · [proof](validation/current/os.user.md) |
| [`path`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/path) | 9 | | Pure path manipulation (`Clean`/`Split`/`Join`/`Match`…). · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/path.md) |
| [`path/filepath`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/path/filepath) | 67 | | Path algebra plus the Windows symlink machinery — `EvalSymlinks` through the hand-owned `FindFirstFile` blittable mirror, `Glob`/`Walk`, junction-aware `TempDir` cleanup, `testenv.GOROOT` via the pipeline's exported root, and 20 privilege-gated skips agreeing with Go's · host-conditional (symlink-creation privilege — the parent test skips before spawning them without it): `TestWalkSymlinkRoot/no_slash`, `TestWalkSymlinkRoot/slash`, `TestWalkSymlinkRoot/abs_no_slash`, `TestWalkSymlinkRoot/abs_with_slash`, `TestWalkSymlinkRoot/double_link_no_slash`, `TestWalkSymlinkRoot/double_link_with_slash` · win-arm64: 67 · linux: 54 (linux-x64; linux-arm64: 54) · darwin: 54 · [proof](validation/current/path.filepath.md) |
| [`plugin`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/plugin) | 1 |  | That a program importing `plugin` links and starts at all — Go's own regression test for issue 28789 is an empty body asserting precisely that, and the converted binary runs it. · win-arm64: 1 · linux: 1 (linux-x64; linux-arm64: 1) · darwin: 1 · [proof](validation/current/plugin.md) |
| [`reflect`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/reflect) | 451 | 15 | Go's run-time reflection, the reflection bridge's own suite: `TypeOf`/`ValueOf` over every kind, `Kind` and `String` for named, generic and function-local types, struct fields with tags, embedding and `VisibleFields`, method sets and `Method`/`MethodByName` calls, `Call` and `MakeFunc`, `Set`/`Addr`/`CanSet` and the settability rules, `Convert`/`CanConvert`, `DeepEqual`, `IsZero` and `Comparable`, maps with `MapIndex`, `SetMapIndex` and `MapIter`, channels with `Select`, `Copy` and `Swapper`, the `Seq`/`Seq2` iterators, and the types built at run time by `PointerTo`, `SliceOf`, `ArrayOf`, `MapOf`, `ChanOf`, `FuncOf` and `StructOf`. The 15 disclosures are runtime capabilities the managed runtime lacks (a pointer compared as a number, GC bitmaps, address arithmetic, write-protected memory, an assembly trampoline), stack-allocation counts (three `alloc-count-semantics`, and one `structural`: `TestMapIterSet`, whose `MapIter` Go keeps off the heap), and one frame-liveness assert.<!-- Until 2026-12-22: "The 17 disclosures are", and 449 + 17 on every flavour. TestValuePointerAndUnsafePointer/channel and /map pass since the word of a channel or a map variable is the one reflect answers (claude/g-nil-map-word), so their runtime-capability entries retired; windows, both linux RIDs and both mac RIDs read 451 + 15 at d347995a5c. --><!-- Until 2026-12-17: "The 18 disclosures are", and linux and darwin 448 + 18. TestPtrToGC passes since a defined pointer type is a struct over its box (ba5e205d4a retired its entry on windows); linux-x64 and osx-arm64 read 449 + 17 at 5d3f9c0b92. --><!-- Until 2026-12-09: 446 + 20 on every flavour. TestStructOf and TestStructOfAnonymous pass since StructOf returns the program's own struct type (claude/p4-structof-eq), so their runtime-capability entries retired; windows, both linux RIDs and both mac RIDs read 448 + 18 at 96f6506eca5. --><!-- Until 2026-11-28: "The 22 disclosures are", a figure older than the row's banked 445 + 21. TestValuePointerAndUnsafePointer/pointer passes since 3e89160e55 (reflectPointerToken's pointer arm takes the box's own uintptr number), so its runtime-capability entry retired and windows, both linux RIDs and both mac RIDs read 446 + 20; every one read 445 + 21 until then. --> · win-arm64: 451 + 15 · linux: 451 + 15 (linux-x64; linux-arm64: 451 + 15) · darwin: 451 + 15 · [proof](validation/current/reflect.md) |
| [`regexp`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/regexp) | 45 | | The full RE2 engine — NFA/backtracker/one-pass executors, the RE2 exhaustive corpus, `TextMarshaler` round-trips. · win-arm64: 45 · linux: 45 (linux-x64; linux-arm64: 45) · darwin: 45 · [proof](validation/current/regexp.md) |
| [`regexp/syntax`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/regexp/syntax) | 12 | | Regexp parsing, simplification and program compilation; named-type constant tables. · win-arm64: 12 · linux: 12 (linux-x64; linux-arm64: 12) · darwin: 12 · [proof](validation/current/regexp.syntax.md) |
| [`runtime`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/runtime) | 11083 | 63 | The Go runtime's own suite, run against the managed runtime that replaces it. The scheduler: `GOMAXPROCS`, synchronous and asynchronous preemption, `LockOSThread` nesting and exit, goroutine parallelism, timer and semaphore fairness, and deadlock detection. Channels and `select`: fairness, stress, duplicate channels and the non-blocking races. The collector's observable surface: finalizers, `AddCleanup` cleanups and their `Stop`, `Pinner`, `ReadMemStats`, the GC pacer and the memory limit. `defer`, `panic`, `recover` and `Goexit` in every ordering, with Go-spelled tracebacks and crash reports read back from child processes; `Caller` and `Callers` frames; stack growth through deep recursion, overflow and callbacks. Maps across growth, iteration, NaN keys and tombstones (`TestMapIterDeleteReplace` and its 10,000 subtests are 10,001 of the matched verdicts), the hash functions' smhasher suite, strings, slices and `append`'s growth. Windows callbacks in `stdcall` and `cdecl`, console control handlers and the crash handler. The page allocator, scavenger, address-range set, `ProfBuf`, time histograms and debug log, through the runtime's exported test hooks. 33 tests skip identically on both sides. Hosted Windows (2026-12-07, `235de739d3`; 2026-12-29, `316970526d`): an image carrying gcc and gdb reads 11188 + 63. Eleven tests that skip on both sides without a C toolchain or gdb run there and pass on both: `TestStdcallAndCDeclCallbacks`, `TestSyscallN`, `TestBigStackCallbackSyscall`, `TestDLLPreloadMitigation`, `TestFloatArgs`, `TestFloatReturn`, `TestReturnAfterStackGrowInCallback` and the four `TestGdb*` tests. The first two add 105 subtest verdicts (62 + 43). `TestTraceGCSTW` skips on both sides below 8 CPUs. The 71 disclosures are 33 `runtime-capability` verdicts (Go's SEH unwinder, its inline tree, frame-pointer and system-stack walks, GC bitmaps and pointer classes, tiny-allocator and arena layout, the netpoller's break), 24 `deferred` (allocation counts, and one live-heap metric the managed host has no Go mark phase to produce), six `structural`, two `codegen-liveness`, one `host-identity` and five aggregate parents of disclosed subtests. <!-- Segment re-read 2026-11-10 (batch 279 bank re-read, COORD): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/SIG-1R2.tsv, os-matrix sweep-shard run 42740799606 at master 9b8af3bd30 (batch 279), both RIDs. G's (F), one *Func per Go function, makes TestFunctionAlignmentTraceback MATCH on osx-arm64, so its darwin disclosure fires there no longer: osx-arm64 reads matched 11063 of 11120 with 57 disclosed divergences, 0 undisclosed (the sweep's DISC against 11062 + 58); osx-x64 reads 11062 + 58 as before (PASS). The disclosure entry stays: it still fires on osx-x64, so its osx-arm64 non-firing is the expected, named orphan. Equal verdicts and 11063 + 57 = 11062 + 58, so the arch-strict form banks osx-x64 with osx-arm64 as its note (check-roster-format.ps1 2h). Until then the segment read `darwin: 11062 + 58` on both RIDs (SIG-1R, run 42504958622). --> <!-- Segment held 2026-11-19 (the 1.26.11.1 bank; COORD 085746Z and 09:11Z): osx-arm64 re-read 11063 + 57 at 280a01952c (DW-1R, run 44464066634). The osx-x64 reading 11062 + 58 is the 1.26.10.3 bank's and is NOT re-validated at 1.26.11.1: DW-1 (run 44449541821) matched 11061 with the Go oracle failing TestPingPongHog, and DW-1R matched 11060 with TestChanSendBarrier and TestChanSendSelectBarrier at the 60 m per-test deadline (3600 s each), a standing osx-x64 class named as an M:N-scheduler target (BOARD 2026-11-19, P5; DESIGN-mn-scheduler-sizing.md). No third read. --> · host-conditional (gcc on the path): `TestStdcallAndCDeclCallbacks/…` (+62), `TestSyscallN/…` (+43) <!-- win-arm64: the run ends in TestBigStackCallbackSyscall with a stack overflow (run 52392446013, and run 53123094793 at d85b4f2108, which has J556). The second run: 11,047 of Go's 11,206 verdicts matched, 49 disclosed, 116 not. 115 of the 116 are that one overflow, which ends the process: 40 tests in flight and 75 that never reported. The last is TestStartLineAsm, of start_line_amd64_test.go: Go for Arm64 has no such test, the windows build carries it, and it refuses by name as on win-x64. --> · win-arm64: pending · linux: 11095 + 66 (linux-x64; linux-arm64: 11093 + 64) · darwin: 11062 + 58 (osx-x64; osx-arm64: 11063 + 57) · [proof](validation/current/runtime.md) |
| [`runtime/debug`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/runtime/debug) | 8 | 1 | The runtime's own debugging surface. `ReadGCStats`' packed pause history (`n` pauses, `n` end times, `lastGC`, `numGC`, `totalPause`, most-recent-first) cross-checks against `ReadMemStats` in nine assertions that hold because both read one shared recorder. `SetMaxThreads` takes a count past `int32` without overflowing the thread limit. `Stack()` reads back frame by frame (`debug.Stack`, a pointer method, a value method and the test function, each with its GOROOT source path) down to the test host's root frame, which prints as `testing.tRunner` in `testing/testing.go`. `WriteHeapDump`, with two finalizers queued and generic instantiations live, writes a well-formed, truthful Go heap dump that is empty: the header, the parameters record and the end-of-dump tag, no objects, because the CLR owns the heap. `SetCrashOutput` re-executes the test binary, panics inside `TestMain`, and reads Go's crash report back from BOTH the child's stderr and the crash file; that test made every converted program print `panic: <value>`, a blank line, `goroutine N [running]:` and a Go-spelled traceback instead of a .NET exception dump. `TestSetGCPercent` skips on both sides at Go's own flaky-test gate. The one disclosure is `TestFreeOSMemory` (`codegen-liveness`): the 32 MB it expects released is still rooted in the test's own running frame. On linux `TestPanicOnFault` is withdrawn from both sides by name as `host-fatal`, because the CLR cannot recover a hardware fault as a panic. · win-arm64: 8 + 1 · linux: 8 + 1 (linux-x64; linux-arm64: 8 + 1) · darwin: 8 + 1 · [proof](validation/current/runtime.debug.md) |
| [`runtime/metrics`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/runtime/metrics) | 2 |  | The runtime metrics table end to end — `All()`'s sorted-name/regexp contract against `doc.go`, and a full `metrics.Read` round trip computing a kind for every published metric through the first linkname push into a `_test` package, the managed `metricsLock`, and every stat-aggregate compute closure. · win-arm64: 2 · linux: 2 (linux-x64; linux-arm64: 2) · darwin: 2 · [proof](validation/current/runtime.metrics.md) |
| [`runtime/pprof`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/runtime/pprof) | 146 | 8 | The profiler, working in the managed runtime. CPU profiles single- and multi-threaded, across a fork, with labels and over `math/big` division; heap and memory profiles with their runtime frames; the goroutine profile's counts, labels and concurrency, including the snapshot gate that keeps one profile consistent while goroutines start and exit; block-profile bias and the block and mutex full-aggregation rule; `Do`, `SetGoroutineLabels` and context label propagation, raced across goroutines; and the profile builder's proto encoding: `/proc/self/maps` parsing, fake mappings, empty call stacks and the legacy CPU and memory profile conversions. Two tests skip identically on both sides. The seven disclosures are two `compiler-property` skips at Go's own inlining self-check (`TestCPUProfileInlining`, `TestTryAdd`); four `runtime-capability` rows whose frames exist only in the Go compiler's inline tree and GC-shape names, or on the Go runtime's system stack and stack-growth path (`TestCPUProfileRecursion`, `TestGenericsInlineLocations`, `TestLabelSystemstack`, `TestMorestack`); and `TestGenericsHashKeyInPprofBuilder`, split between a shape-name half and a `codegen-liveness` half. Six tests that wait for another goroutine's interior frames in `runtime.Stack(all)` are withdrawn from both sides by name as `host-fatal`, because the CLR cannot walk a foreign thread's stack. · win-arm64: 146 + 8 · linux: 148 + 8 (linux-x64; linux-arm64: 148 + 8) · darwin: 146 + 9 · [proof](validation/current/runtime.pprof.md) |
| [`runtime/trace`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/runtime/trace) | 19 | | The execution tracer, working in the managed runtime: go2cs's managed execution tracer writes Go's v2 trace of the goroutine facts, and Go's own trace parser accepts it — `TestTraceStartStop` and `TestTraceDoubleStart` pass on windows and linux. · win-arm64: 19 · linux: 19 (linux-x64; linux-arm64: 19) · darwin: 19 · [proof](validation/current/runtime.trace.md) |
| [`slices`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/slices) | 122 | 2 | The generic slice algorithms over `S ~[]E` end to end — sort/stable-sort with cmp variants, binary search, Insert/Delete/Replace/Compact/Reverse/Rotate at every boundary, the iterator surface (`All`/`Values`/`Backward`/`Collect`/`Sorted*`), and `TestConcat_too_large`'s overflow matrix, whose `make([]struct{}, math.MaxInt)` fakes flow through Concat's Grow chain allocation-free. That matrix is the slice-shaped-spread arc's own target, the row the arc was priced to unlock (`append(s, t...)` travels as the slice it is; the Span int32 ceiling left the call boundary). The disclosures are in established classes: `TestConcat` asserts allocation counts the managed regime cannot denominate in Go mallocs (`alloc-count-semantics`; byte-derived reading 112, 168 before `len`/`cap` of a named slice type stopped boxing, verdict unchanged), and `TestInsert`'s rotation budget meets the model's structural heap boxes (`deferred`, 58 golib objects per run against a want-below-25). `TestGrow` passes: `slices.Grow`<!-- Until 2026-10-26 (owner ruling OQ-1): "The three disclosures are pre-ruled classes: ... (`deferred`, 58 golib objects per run against a want-below-25, read 2026-09-23). `TestGrow` PASSES since 2026-09-26: `slices.Grow`..." --> is `append(s[:cap(s)], make([]E, n)...)`, which the converter lowers to grow in place without materializing the `make`, so the allocation its assert counts is gone. Its manifest entry stays, unfiring, until the Linux reading is re-taken. · win-arm64: 122 + 2 · linux: 122 + 2 (linux-x64; linux-arm64: 122 + 2) · darwin: 122 + 2 · [proof](validation/current/slices.md) |
| [`sort`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/sort) | 63 | | Interface-driven sort, `sort.Slice` reflection swaps, NaN-aware ordering, stability. · win-arm64: 63 · linux: 63 (linux-x64; linux-arm64: 63) · darwin: 63 · [proof](validation/current/sort.md) |
| [`strconv`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/strconv) | 39 | 11 | Number↔string conversion at full precision — Ryū/Grisu float formatting, arbitrary-precision decimal shifts, complex parsing; `deferred` allocation disclosures. · win-arm64: 39 + 11 · linux: 39 + 11 (linux-x64; linux-arm64: 39 + 11) · darwin: 39 + 11 · [proof](validation/current/strconv.md) |
| [`strings`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/strings) | 68 | 5 | String algorithms; `deferred` allocation disclosures. · win-arm64: 68 + 5 · linux: 68 + 5 (linux-x64; linux-arm64: 68 + 5) · darwin: 68 + 5 · [proof](validation/current/strings.md) |
| [`sync`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/sync) | 49 | 8 | The concurrency crown — `Mutex`/`RWMutex`/`WaitGroup`/`Once`/`Cond`/`Map`/`Pool` over real parked-thread semaphores, a hand-owned lock-free pool ring, and GC-integrated cleanup; `Cond`'s copy detector on root-allocation identity. `codegen-liveness` disclosures cover the `TestOnceXGC` family. One more joined at 1.24.13, `alloc-count-semantics`: `TestMapRangeNoAllocations`. go2cs's allocation counter charged nothing on its path, so the shim reported BYTES per run, and no object count exists to compare with an object want.<!-- Until 2026-12-28 it named TestMapClearOneAllocation beside it: the test passes on the map with Go's fields (issue 65), and its entry retired; windows, linux and darwin read 48 + 9. --> <!-- win-arm64: 48 + 9 until 2027-01-01, a reading from before the map had Go's fields (issue 65); hosted run 53123094793 at d85b4f2108. --> · win-arm64: 49 + 8 · linux: 49 + 8 (linux-x64; linux-arm64: 49 + 8) · darwin: 49 + 8 · [proof](validation/current/sync.md) |
| [`sync/atomic`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/sync/atomic) | 108 | | The atomic-operations matrix end to end — Load/Store/Swap/CompareAndSwap/Add/And/Or across every width in both function and method forms, the racing hammer suites (4–8 goroutines × 10⁶ iterations per op over one shared word), `atomic.Value`'s store/swap/CAS semantics with the inconsistent-type and nil panics, Go's align64 GUARANTEE asserted through reflect (`StructField.Offset` and `Pointer()&7` answering from ONE layout walk, the alignment-truthful token), and `TestHammerStoreLoad`'s reinterpret of a single uint64 as `*int32`/`*uintptr`/`*unsafe.Pointer`/`*atomic.Pointer[byte]` in turn. That test made a native-backed pointer slot hold the pointer's VALUE rather than a managed reference, closing a GC-invisible dangling-reference hazard with it. · win-arm64: 108 · linux: 108 (linux-x64; linux-arm64: 108) · darwin: 108 · [proof](validation/current/sync.atomic.md) |
| [`syscall`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/syscall) | 66 | | The Windows system-call surface — WTF-8/UTF-16 round-trips across the whole surrogate matrix (lone highs, lone lows, paired, and the astral characters between them), `EscapeArg`'s command-line quoting rules, the environment block, `StartupInfo`/handle inheritance and permuted-fd process launch, `TOKEN_ALL_ACCESS`'s version-dependent value, and `Getwd` over a path far past `MAX_PATH` (the row that needed a converted process to be long-path aware, as every Go binary is). HOST CONDITION on the Linux count: it is measured on a host lacking two capabilities.<!-- Until 2026-10-26 (owner ruling OQ-1): "HOST CONDITION on the Linux count, measured 2026-09-03 and open as Q15: it was banked on a host lacking two capabilities, ..." --> Without cgroup2 permission both runtimes skip `TestUseCgroupFD`; on a host with it the converted side now asks for the cgroup too, which no run has shown yet. Without a controlling terminal both skip `TestForeground` and `TestForegroundSignal`; with one, both pass them.<!-- 2026-12-26 (P1, claude/p1-jan-child-attrs): "each absence masks a real divergence" is gone. The child makes Go's own system calls (exec_child_linux_impl.cs), UseCgroupFD through clone3's CLONE_INTO_CGROUP included. The two foreground tests: the published host under script(1), linux/amd64, pass in C# and in Go. Until then: "on a cgroup2-capable host Go passes it and the converted side skips (our posix_spawn seam does not implement SysProcAttr.UseCgroupFD: a feature gap, never a disclosure)" and "with one, both run them and the converted side does not survive. So the count reproduces on a host lacking both and reads lower on a host with either." --> <!-- The sentence continued: "and the row's next bank states its cgroup2 and terminal context." --><!-- Segment banked 2026-11-09 (post-.3 bank amendment, COORD ruling: BANK): evidence docs/phase4/rebank-1.26.10.3/darwin/reread/SIG-2R.tsv, os-matrix sweep-shard run 42664200286 at claude/c1-reinterpret-seam d86dfc19ba, both RIDs. The reading needs the reinterpret seam (golib GoImage<S> and the converter's copy-through-view recognizer, docs/phase4/DESIGN-reinterpret-seam.md), which emits getdirentries_test.go:67 as copy(@unsafe.GoImage(Ꮡdirent).slice(), data); before it, that copy panicked on arm 2a and TestGetdirentries and its n=10 and n=1000 subtests were the three undisclosed lines of the .3 read (C1-12 and SIG-2: 29 matched + 1 disclosed + 3 undisclosed on both RIDs). Both RIDs now read "matched 32 of 33 Go / 33 C# verdicts; disclosed 1; undisclosed divergences 0" (osx-arm64 278 s, osx-x64 500 s), so the arch-strict rule banks darwin: 32 + 1 with no note. The manifest's one darwin-scoped entry is TestExecPtrace (host-limit). Until then the row carried no darwin: segment. --> <!-- Re-read 2026-11-10 (batch 279 bank re-read, COORD): at master 9b8af3bd30, run 42740799606, both RIDs read the same "matched 32 of 33 Go / 33 C# verdicts; disclosed 1; undisclosed divergences 0" (evidence docs/phase4/rebank-1.26.10.3/darwin/reread/SIG-2R2.tsv, which extends SIG-2R and is now the row's reading of record). --> · win-arm64: 66 · linux: 55 + 4 (linux-x64; linux-arm64: 55 + 4) · darwin: 33 · [proof](validation/current/syscall.md) |
| [`testing`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing) | 83 | 2 | Go's own `testing` suite, run against the HAND-OWNED Phase-4 test host it exercises: the first row admitted on a defined SUBSET of its own suite.<!-- Until 2026-10-26 (owner ruling OQ-1): "the first row admitted on a ruled SUBSET of its own suite (owner ruling 2026-08-30, option 1; per-bucket arithmetic in [`CENSUS-testing-osuser-rows.md`](phase4/CENSUS-testing-osuser-rows.md))." --> Most of the oracle's verdicts are structurally excluded, and the proof page lists every one<!-- Until 2026-10-26 this read "The oracle emits **156** verdicts across 59 top-level names: **52** compared, **104** structurally excluded — 84 because ... ; 8 because ...; 10 race tests ...; and 2 whose ...": counts from an earlier Go release than the row's Go 1.26.10 reading. --> — because the whitebox `package testing` variant asserts against Go's own unexported state machine (`common`, `matcher`, `chattyPrinter`), which the host REPLACES rather than implements; because benchmark execution is Phase-4D; race tests counting Go output literals this host never writes (a pass no host defect could move); and two whose parent loops forever waiting for Go's `-test.timeout` dump. At Go 1.26.11 the compared set is **85** (83 matched + 2 disclosed)<!-- Read 2026-11-25 from the windows/amd64 hosted sweep of master 1c556c35a5 (os-matrix run 45643733976), TestTBHelper's disclosure retired. Until then: "At Go 1.26.10 the compared set is **85** (82 matched + 3 disclosed)". Read 2026-11-03 from validation/current/testing.md at the 1.26.10.2 freeze tip d9dd8f5499. Until then: "(83 matched + 2 disclosed)". -->, and 9 gated declarations withdraw 55 more verdict rows.<!-- Read 2026-10-26 from validation/current/testing.md. Until then: "At 1.24.13 the compared set is **68** (53 matched + 15 disclosed)." --> Two more join the benchmark bucket by the same Phase-4D rule: `TestBenchmarkBLoopIterationCorrect` and `TestBenchmarkBNIterationCorrect`, new with `b.Loop`, re-exec the binary with `-test.bench` and count the benchmark's printed iterations, which a host that defers benchmark execution never prints. What the compared set buys is real: `TempDir` naming/isolation/cleanup across nine hostile subtest names, `Setenv`'s restore contract and panic-if-parallel rule through the whole ancestor chain, concurrent and nested `t.Run`, `Cleanup` ordering, `AllocsPerRun`, `testing.Testing`, and the flag surface end to end. **Go's suite found three real host defects, all three FIXED, not disclosed**: `t.Run` refused from a non-owning goroutine (Go permits it: go.dev/issue/64402), which DEADLOCKED the row at 2 verdicts of 52 until the parent's parallel-children bookkeeping moved under the lock that makes concurrent `Run` safe; `TempDir` mapping the test name through Go's NAME rewriter instead of its stricter PATH mapper, which broke four leaves on Windows-illegal characters and one on a glob character class; and a declaration in a file the compile set excludes reaching the generated host by name (CS0117). Go 1.24's suite found a fourth, also FIXED: `TempDir` re-registers its removal when the parent is already gone (Go's own `nonExistent` check), which `TestTempDirInCleanup` reaches from a user `Cleanup`. The 2 disclosed are 1 `host-identity` (`TestMorePanic`, which re-execs the binary and regexes the child's terminal text against Go's `--- FAIL:` layout: the one-testing-package rule seen through its own output channel) and 1 `structural` (`TestAllocsPerRun`).<!-- Until 2026-11-25: "The 3 disclosed are 1 `host-identity` (...) and 2 `structural` (`TestAllocsPerRun`, and `TestTBHelper` in the default Release configuration only)." TestTBHelper's disclosure said a Debug build passes; since bb6267d0e4 (train 6) every *.tests host builds with Optimize=false, so the optimized-build frame loss it disclosed no longer occurs and the test passes (3 of 3 linux reads, the windows hosted read). --><!-- Until 2026-11-03: "The 2 disclosed are 1 `host-identity` (...) and 1 `structural` (`TestAllocsPerRun`)." --><!-- Until 2026-10-26, from the go1.24.13 reading: "The 15 disclosed are 14 `host-identity` (tests that re-exec ...) and 1 `structural`." --> The `-test.v` tri-state, once the sixteenth and seventeenth, is **RETIRED, not carried**<!-- (Q29, 2026-09-04); until 2026-10-26 the clause before read "the ONE-testing-package ruling" -->: Go's `chattyFlag` is a real `flag.Value`, a Go-shaped host type whose implementation of the converted interface golib's `AdapterBinder` builds at RUN time from the shells go2cs-gen emits beside it, the tier every cross-assembly structural assertion in the corpus resolves through. So the host still carries no compile-time `flag` reference (a guard arm asserts exactly that), and both `-test.v` verdicts are ordinary matched ones. **TWO DENOMINATORS over DIFFERENT universes, neither derivable from the other**: the verdict counts range over the **six** test files we carry (`allocs`, `flag`, `helper`, `helperfuncs`, `panic`, `testing_test`, all `package testing_test`, the EXTERNAL suite); the file ratio is those six **of the eleven** in Go's suite. The five absent files' verdicts belong to NEITHER count (the oracle emits only over files present), so adding the two, or reading the verdict ratio as coverage of Go's suite, overstates this row. Dispositions, from reading each file with none converted<!-- measured 2026-09-06 -->: `sub_test.go` (15 tests) and `match_test.go` (4) are `package testing` and reach Go's own unexported state machine (constructing `&T{}`/`&B{}` with `common`/`chatty`/`parent`/`tRunner`, or naming `newMatcher`/`matcher`), so both are structurally unreachable against a host that REPLACES that machine; `export_test.go` (11 lines aliasing three unexported helpers) and `testing_windows_test.go` (2 benchmarks) carry ZERO tests, so their absence costs no verdict; and `benchmark_test.go` (7 tests, external, public API) is the ONE convertible gap: six of its seven need no shim, the seventh needs `export_test.go`'s alias, and it touches exactly one absent member of the public surface (`B.Elapsed`).<!-- 2026-11-25: linux-x64 read 83 + 2 three times at 1c556c35a5. Until then: "linux: 82 + 3 (linux-x64; linux-arm64: 82 + 3) · darwin: 80 + 5". linux-arm64: both linux legs of os-matrix sweep-shard run 45715124443 at master 473c18062e read 83 + 2 (evidence rebank-1.26.10.4/linux-arm64/evidence/h10-go1.26.11/P1-TBH-L1.tsv). darwin: both chips read 81 + 4 in os-matrix sweep-shard run 45643741101 at 1c556c35a5 (TestTBHelper passing); until then 80 + 5. --> · linux: 83 + 2 (linux-x64; linux-arm64: 83 + 2) · win-arm64: 83 + 2 · darwin: 81 + 4 · [proof](validation/current/testing.md) |
| [`testing/cryptotest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/cryptotest) | 10 |  | Deterministic randomness for cryptographic tests — `SetGlobalRandom` seeding `rand.Read` and `rand.Reader`, determinism per seed, `mlkem.GenerateKey768` and `ecdsa.GenerateKey` under it, and the `cryptocustomrand` GODEBUG. · win-arm64: 10 · linux: 10 (linux-x64; linux-arm64: 10) · darwin: 10 · [proof](validation/current/testing.cryptotest.md) |
| [`testing/fstest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/fstest) | 8 | | The `fs.FS` conformance checker and the in-memory `MapFS` it validates — `TestFS` walking a tree to cross-check `Open`/`ReadDir`/`ReadFile`/`Stat`/`Glob`/`Sub` and every `fs` sub-interface for mutual agreement, `MapFS`'s synthesized directories and `FileInfo`, symlink resolution through `fs.ReadLink`/`Lstat`, the shuffled-order harness that proves `ReadDir` results are sorted independently of map iteration order, and `TestFSWrappedErrors`' `errors.Is`/`As` unwrapping contract. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · [proof](validation/current/testing.fstest.md) |
| [`testing/iotest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/iotest) | 18 | | The `io` testing helpers — the half/one-byte/timeout/error reader wrappers, `DataErrReader`'s final-read fusion, and the read/write loggers' `log` output. · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/testing.iotest.md) |
| [`testing/quick`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/quick) | 8 | | Property testing — `reflect` value generation and `Value.Call` dynamic invocation. · win-arm64: 8 · linux: 8 (linux-x64; linux-arm64: 8) · darwin: 8 · [proof](validation/current/testing.quick.md) |
| [`testing/slogtest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/slogtest) | 18 | | The `slog.Handler` conformance harness Go ships for third-party handlers, run against the real `TextHandler`/`JSONHandler` — the whole 17-case matrix of groups, inline and empty groups, `WithAttrs`/`WithGroup` composition, and `LogValuer` resolution. · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/testing.slogtest.md) |
| [`testing/synctest`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/testing/synctest) | 18 |  | The bubble API over `internal/synctest` — `Test` and `Wait` driving fake time, timers, context deadlines and `AfterFunc`, the HTTP transport's 100-continue wait, and a bubble test's `Error`, `Fatal`, `Skip`, `Cleanup`, `Context`, `Deadline`, `Parallel`, `Run` and `Helper` behaving as in an ordinary test. · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/testing.synctest.md) |
| [`text/scanner`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/text/scanner) | 18 | | Rune-level source scanning. · win-arm64: 18 · linux: 18 (linux-x64; linux-arm64: 18) · darwin: 18 · [proof](validation/current/text.scanner.md) |
| [`text/tabwriter`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/text/tabwriter) | 3 | | Elastic-tab column formatting; panic-during-write recovery. · win-arm64: 3 · linux: 3 (linux-x64; linux-arm64: 3) · darwin: 3 · [proof](validation/current/text.tabwriter.md) |
| [`text/template`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/text/template) | 53 | | Go's template engine end to end — the exec matrix over structs, maps, methods, pipelines and variables; `text/template`'s own reflection-heavy value plumbing (`Value.Call` with variadic and method values, `Index`/`Slice`/`Slice3` over strings and containers, typed-nil rendering); template composition, `{{block}}` redefinition, `html`/`js`/`urlquery` builtins, and the error and recovery matrix. The last two verdicts were channels: `TestExecute` ranges a bidirectional `chan string` through `reflect.Value.Recv` and needs the recv bridge; `TestIssue43065` ranges a `make(chan<- int)` and needs Go's `range over send-only channel`, the direction that had to land with it. · win-arm64: 53 · linux: 53 (linux-x64; linux-arm64: 53) · darwin: 53 · · [proof](validation/current/text.template.md) |
| [`text/template/parse`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/text/template/parse) | 52 | | Template lexing and parse-tree construction — the item stream, custom and alphanumeric delimiters, actions/pipelines/variables, `{{block}}` and tree copying, and the full parse-error matrix. · win-arm64: 52 · linux: 52 (linux-x64; linux-arm64: 52) · darwin: 52 · [proof](validation/current/text.template.parse.md) |
| [`time`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/time) | 178 | | Monotonic and wall clocks, timer/ticker delivery including Go 1.23's synchronous timer channel, RFC 3339 and layout parse/format, zone loading. · win-arm64: 178 · linux: 176 (linux-x64; linux-arm64: 176) · darwin: 176 · [proof](validation/current/time.md) |
| [`unicode`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/unicode) | 28 | | Category tables, case mapping (`SpecialCase`), script ranges. · win-arm64: 28 · linux: 28 (linux-x64; linux-arm64: 28) · darwin: 28 · [proof](validation/current/unicode.md) |
| [`unicode/utf16`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/unicode/utf16) | 8 | 1 | Encode/decode round-trips via `reflect.DeepEqual`. · win-arm64: 8 + 1 · linux: 8 + 1 (linux-x64; linux-arm64: 8 + 1) · darwin: 8 + 1 · [proof](validation/current/unicode.utf16.md) |
| [`unicode/utf8`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/unicode/utf8) | 14 | 1 | UTF-8 encode/decode — the first suite to pass (2026-07-17). · win-arm64: 14 + 1 · linux: 14 + 1 (linux-x64; linux-arm64: 14 + 1) · darwin: 14 + 1 · [proof](validation/current/unicode.utf8.md) |
| [`unique`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/unique) | 27 | 12 | The interning table — `Make`/`Handle` identity and equality across clones, the string-cloning path that must not alias its argument, and the unsafe-string handle. The one disclosure, `TestMakeClonesStrings`, is `codegen-liveness`: the CLR reports the test's own by-value slice live for the whole frame, so the clone's backing array cannot become collectible while the test is looking. · win-arm64: 27 + 12 · linux: 27 + 12 (linux-x64; linux-arm64: 27 + 12) · darwin: 27 + 12 · [proof](validation/current/unique.md) |
| [`weak`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/weak) | 9 | | Weak pointers — `weak.Make` and `Value`, pointer equality, finalizers and cleanups on the referent, tiny and immortal objects, and two upstream issue regressions. Its tests moved here from `internal/weak` when Go 1.24 made the package public. The first proof link is this package's own record; the second is the earlier package's, whose figures are that run's, not this row's. <!-- Until 2026-10-26 (owner ruling OQ-1) the cell read: ⚠ **BANKED BY INHERITANCE AT go1.24.13 (2026-09-20, H10 roster seat):** this row carries the **1.23.12 anchor** of `internal/weak`, which retires with the hop. PRINCIPAL by verdict majority: its source's sole successor, so the arc is 1:1. The anchor is not a run of this package under its own name — the driver re-banks it at the tip. The proof link is the SOURCE's record, unmoved and unrenamed. ⚠ **OWN 1.24.13 PAGE LINKED (2026-09-22):** the FIRST proof link is this package's own run at go1.24.13 (H10 pass 1, converter `c6fdbe73c`), 6 matched and 0 disclosed, the figures in this row's cells. The second is the anchor above, kept as provenance: its figures are the 1.23.x run's, not this row's. --> · win-arm64: 9 · linux: 9 (linux-x64; linux-arm64: 9) · darwin: 9 · [proof](validation/current/weak.md) · [proof](validation/current/internal.weak.md) |

<!-- Provenance, TRAIN K 2026-10-01 (the `os` row): Tests moved 1105 -> 1106, Disclosed unchanged at 2.
     P1's withdrawal-gate seat (claude/p1-os-withdrawal-gate 1d09813887, merged into TRAIN K as 18e7f60027)
     retired the capability gate that withdrew os_test.TestRemoveAllWithExecutedProcess from both sides on
     "relocatable single-file test executable": the -tests host has published a relocatable single-file
     executable since 2026-08-27, so a test that copies os.Executable() and runs the copy is not
     host-bound. The test now runs and passes on both sides; the amended proof page records the evidence
     (the i9's full-record verdict diff at the TRAIN K union, master control to union, changes exactly
     +TestRemoveAllWithExecutedProcess pass/pass), and its body is still the 2026-09-23 run. The test is
     declared in exec_windows_test.go, so `linux: 912 + 2` does not move. Until this date the cell read
     "Four declarations are capability-gated and absent from both maps: `TestCmdArgs` (native output block
     with caller-side `LocalFree`), `TestDirectoryJunction` and `TestDirectorySymbolicLink` (raw-metal
     struct overlay on managed bytes), `TestRemoveAllWithExecutedProcess` (relocatable single-file test
     executable)." and ended at the 2026-09-23 RE-BANKED sentence. -->

## How the header's figures are derived

**Denominator:** the packages `go list std` reports at the pinned Go release whose test files surviving
the corpus axis (windows/amd64, `-tags purego,math_big_pure_go`) declare a `Test` function, listed one
import path per line in the repository's population file for that release. The file is generated by
`src/go2cs/internal/genpopulation`, and its header carries the derivation.
<!-- 2026-11-15 (user-facing docs audit, seat 3b): the file is docs/phase4/data/population-go<GoStdLibVersion>.txt, chosen by
     src/check-roster-format.ps1 from src/version.props (1.26.11 at this tree: population-go1.26.11.txt, the same set of import
     paths as population-go1.26.10.txt). The visible text named the go1.26.10 file and a path into the internal records. -->
<!-- Until 2026-10-26 (owner ruling OQ-1) the file name above was a link:
     [`docs/phase4/data/population-go1.26.10.txt`](phase4/data/population-go1.26.10.txt) -->

<!-- The go1.24.13 denominator, 230 of 346, is derived in The 230, derived below, from
     docs/phase4/hopA-inputs/recon-lists/population-go1.24.13.txt; migrated to the go1.26.10 population at the
     H12.4 prose scan (C2, 2026-10-26), the file src/check-roster-format.ps1 reads for the pinned release. -->

**Exclusions:** four, the whole excluded list, each with its class, mechanism and evidence in
[Excluded packages](#excluded-packages). An exclusion is subtractable only from a set that
contains it, so a package that Go's own windows/amd64 constraints leave with no test at all is
**not a member of the population** and is never excluded from it.
<!-- Until 2026-10-26 (owner ruling OQ-1) the paragraph read "four, the whole ledger, ... and never enters the
     ledger. [The 230, derived](#the-230-derived-go12413-2026-09-22) records the four rows struck on that rule
     at go1.24.13." That section is now a comment below, in Excluded packages. -->
<!-- Four since 2026-10-25, when internal/unsafeheader rejoined (five before). The strike was 2026-09-22, on the
     internal/runtime/syscall precedent. -->

[`src/check-roster-format.ps1`](../src/check-roster-format.ps1) recomputes every figure in the header
from the table and fails on any disagreement. It checks the one figure the table cannot know, the
denominator, against the population file instead, along with every validated and excluded row's
membership in it.

**Rows follow Go's import paths.** When a release moves a package, its row validates under the
package that now holds its tests, and its row notes say where the tests came from. Go 1.24 moved
ten packages: the `crypto/internal` family under `crypto/internal/fips140/…`,
`runtime/internal/{sys,math}` to `internal/runtime/…`, `internal/weak` to the public `weak`, and
`internal/concurrent`'s map to `internal/sync`.
[The go1.26.10 relocation map](#the-go12610-relocation-map) covers the four packages Go 1.26 moved.
The denominators of earlier releases are in their frozen snapshots:
[Go 1.23.12](validation/1.23.12.3/ValidatedTestPackages.md) and
[Go 1.24.13](validation/1.24.13.7/ValidatedTestPackages.md).
<!-- Until 2026-10-26 (owner ruling OQ-1) the paragraph read: "...its row validates under the package that now
     holds its tests. [The H10 relocation map](#the-h10-relocation-map) has the arithmetic for the ten rows Go
     1.24 moved, and [The go1.26.10 relocation map](#the-go12610-relocation-map) for the four banked rows that
     retire at Go 1.26. The Go 1.23.12 anchor's own denominators, 215 and the 209/210 its implementable line
     carried, are recorded in [The 215, derived](#the-215-derived--and-the-thirteen-rows-that-are-not-yet-banked)."
     The H10 relocation map and The 215, derived are now comments further down this page. -->


## Disclosures

A disclosure is a specific Go assertion the converted suite provably cannot satisfy: never a
tolerance, and never a test skipped to make a row pass. Each one is pinned by exact failure
signature in a hand-owned, committed
[`go2cs_test_disclosures.json`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/bytes/go2cs_test_disclosures.json).
Any other failure is a hard mismatch, and a package without a manifest compares strictly. The
committed manifests, never this prose, are the authority on which classes are in use.

<!-- Provenance, roster restructure 2026-09-30: this section moved from the top of the page to below
     the package table, the manifest note joined the policy paragraph, and the class set was
     re-derived from the committed manifests (a census of the class keys in the 48
     src/core/*/go2cs_test_disclosures.json files at master f819887fa3): deferred,
     runtime-capability, platform-skip, host-identity, host-fatal, codegen-liveness, structural,
     alloc-count-semantics, host-limit, cgo-configuration and compiler-property carry entries, and
     alloc-profile and performance-margin carry none (entry counts, halves included: deferred 153,
     runtime-capability 124, platform-skip 17, host-identity 16, host-fatal 12, codegen-liveness 11,
     structural 9, alloc-count-semantics 8, host-limit 5, cgo-configuration 4, compiler-property 2).
     The hand-kept class count is dropped. The verbs the count sentence grouped classes by stay on
     the bullets of alloc-count-semantics (measure), runtime-capability (describe), host-identity
     (claim) and host-limit (be); codegen-liveness, the third "measure" class with alloc-profile, no
     longer carries its verb. Until this date the policy paragraph read:
     "A disclosure is a specific Go assertion the converted suite provably cannot satisfy — never a
     tolerance, and never a test skipped to make a row pass. Eight classes exist: three name something the
     managed runtime cannot *measure*, two something the test host cannot *be* or must not *claim*, one
     something the managed
     runtime cannot truthfully *describe*, one — `platform-skip`, minted 2026-08-25 — that is not a
     *cannot* at all, but a skip **Go's own test source defines** for a platform the converted corpus
     genuinely is, and one — `performance-margin`, minted 2026-08-29 — that names a measured wall-clock
     gap rather than a structural impossibility. (The count has moved in both directions, and the committed manifests — never
     this prose — have always been the authority: it read "four" while five were in use, because
     `alloc-count-semantics` predates the newer classes and had lost its spot, restored 2026-08-20; then
     "five" for the rest of that day, until `chan-direction` retired that same evening; then "four"
     again, until `runtime-capability` joined on 2026-08-22.)"
-->

<!-- Provenance, TRAIN J 2026-09-30: until this date the parenthetical above ended "until
     `runtime-capability` joined with `runtime/debug`'s bank." The class was minted 2026-08-22
     (3afd0e7c3a) with runtime/debug's three WriteHeapDump pins as its founding entries. Ruling Q4 (a)
     (ledger 2026-09-28 02:10) implemented runtime/debug.WriteHeapDump as a well-formed, truthful,
     EMPTY Go heap dump (writeMinimalHeapDump in src/core/runtime/managed_impl.cs), the three tests
     pass on it on windows and linux, and their pins retired as orphans at TRAIN J (coordinator
     ruling 2026-09-30). The class keeps its other entries, so the count of classes does not move. -->

At a glance. **Entries** counts each class's entries in the committed manifests (an entry split
between two classes counts in each); the roster guard re-derives the column from the manifests. Entries are not verdicts, so the column does
not sum to a Disclosed figure.

| Class | Entries | What it means (one line) |
|:--|:--:|:--|
| `deferred` | 158 | An allocation-count assert the CLR can meet in principle; it carries Go's want, a measured reading and a retirement plan. |
| `structural` | 6 |<!-- Until 2026-12-27: 7, before runtime's TestMemmoveOverflow entry retired. --><!-- Until 2026-11-25: 8, before testing's TestTBHelper entry retired. --> Its reason proves that no managed implementation can meet the assert, so it carries no plan. |
| `alloc-count-semantics` | 7 |<!-- Until 2026-12-28: 8, before sync's TestMapClearOneAllocation entry retired. --> An allocation-count assert whose allocations golib's counter never sees, so the host reports only bytes; nothing to retire. |
| `codegen-liveness` | 16 | A test asserts from its own frame that an object it just stopped using is collectible; the CLR can still report that slot live. |
| `runtime-capability` | 118 |<!-- Until 2026-12-22: 120, before reflect's TestValuePointerAndUnsafePointer/channel and /map entries retired. --><!-- Until 2026-12-17: 121, before reflect's TestPtrToGC entry retired. --><!-- Until 2026-12-09: 123, before reflect's TestStructOf and TestStructOfAnonymous entries retired. --><!-- Until 2026-11-28: 124, before reflect's TestValuePointerAndUnsafePointer/pointer entry retired. --> A facility defined over the replaced runtime's own internals, which the managed runtime cannot truthfully describe. |
| `host-identity` | 6 | Only the test host impersonating an identity Go's own `go test` supplies could satisfy it, and the host must not claim one. |
| `host-limit` | 3 |<!-- Until 2026-12-27: 5, before os/exec's TestCredentialNoSetGroups and syscall's TestExecPtrace entries retired. --> The test's premise needs a property of the test binary that the host's deployment shape structurally lacks. |
| `host-fatal` | 14 | The test crashes the host or hangs it to the deadline, so it is withdrawn from both sides by name and counted in Disclosed. |
| `platform-skip` | 5 |<!-- Until 2026-12-27: 29, before 24 entries of syscall and crypto/x509 retired on Linux, whose child now takes every SysProcAttr field. --> The converted side takes a skip Go's own test source writes, for a property the corpus permanently holds. |
| `cgo-configuration` | 4 | A Go pass / C# skip pair left by the two sides' different cgo configurations at one seam. |
| `compiler-property` | 2 | A Go pass / C# skip pair at Go's own self-check for a Go compiler property (inlining) that a converted program lacks. |
| `performance-margin` | 1 | A fixed deadline excludes the managed runtime's measured completion time on its host class: not a *cannot*, a *not yet fast enough*. |

Not tabulated: `alloc-profile`, which has no entries, and the retired
`chan-direction`. Each is described below.

<!-- Provenance, 2026-09-30 (coordinator ruling): the Entries column is a census of the "class" keys in
     the 48 src/core/*/go2cs_test_disclosures.json files at master f819887fa3 (both spacing variants,
     each half of the two split entries counted: runtime's TestReadMetricsConsistency and
     runtime/pprof's TestGenericsHashKeyInPprofBuilder), the same census the comment above records;
     361 class values over 359 named entries. Re-count it when a manifest changes. -->

<!-- Re-counted, TRAIN K 2026-10-01: the same census over the 48 committed manifests at the TRAIN K head
     8b5396a1a6 (src/core/**/go2cs_test_disclosures.json, read from HEAD) reads every class unchanged
     -- deferred 153, runtime-capability 124, platform-skip 17, host-identity 16, host-fatal 12,
     codegen-liveness 11, structural 9, alloc-count-semantics 8, host-limit 5, cgo-configuration 4,
     compiler-property 2; 361 class values over 359 named entries. The one manifest TRAIN K changed,
     runtime/pprof's, moved a signature (TestGenericsHashKeyInPprofBuilder's shape-name half), not a
     class. Only the "as of" date above moved, 2026-09-30 -> 2026-10-01. -->

<!-- Re-counted and derived, 2026-11-16 (user-facing docs audit seat 5; COORD 2026-11-16 00:48Z): over the 50 committed
     manifests (git ls-files src/core/**/go2cs_test_disclosures.json at seat 4's tip ec3b6a332a) the classes read deferred
     158, runtime-capability 124, platform-skip 29, codegen-liveness 16, host-fatal 14, alloc-count-semantics 8, structural 8,
     host-identity 6, host-limit 5, cgo-configuration 4, compiler-property 2, performance-margin 1; 375 class values. The
     "as of" date is gone because src/check-roster-format.ps1 (Get-ClassTableRows / Get-ClassTableMismatches) now derives
     the column from the same manifest walk on every run, and reds on a wrong count, a class with entries and no row, or a
     row with no entries. performance-margin gained its row: net's TestDialerFallbackDelay (darwin). -->

<!-- Re-counted 2026-10-10 (C1, the TestGCMAsm retirement): the same census over src/core/**/go2cs_test_disclosures.json reads 47
     manifests -- crypto/cipher's is removed with its only entry, TestGCMAsm [platform-skip] -- and every class unchanged except
     platform-skip 17 -> 16: deferred 153, runtime-capability 124, platform-skip 16, host-identity 16, host-fatal 12, codegen-liveness 11,
     structural 9, alloc-count-semantics 8, host-limit 5, cgo-configuration 4, compiler-property 2; 360 class values over 358 named
     entries (halves counted, as above). -->

The classes in full:

- **`deferred`** — an `AllocsPerRun`-style allocation-count assert the CLR can meet in principle: it
  measures Go's escape analysis, not behavior, so failing today never makes it structural. The entry
  carries the assert's `want`, a measured `reading` and a `plan` citing the design record that
  retires it (one plan may cover a mechanism family); a plan whose record is retired without a
  replacement fails the row at its next sweep.
  <!-- Source (a definition new to this page, roster restructure 2026-09-30): coordinator ruling
       2026-09-05, owner-ratified the same day (mailbox bd08f67c6 / 7c2d7ee44 / 6087c58c7), recorded
       at deferredClass in src/go2cs/testConversion.go and in
       ConversionStrategies-Reference/manual-conversions.md, "deferred and structural"; the H10
       relabel (ledger 2026-09-23 03:37) moved every bare alloc-profile entry into deferred,
       structural or alloc-count-semantics. The census behind this section found every deferred entry
       carrying want, reading and plan, and every one an allocation-count assert. -->
- **`structural`** — the entry's reason proves that no managed implementation can meet the
  assertion (for an allocation count, it names the object Go keeps off the heap), so it carries no
  plan. Expected to be rare; each one is a claim the next reader may falsify.
  <!-- Source (new to this page, 2026-09-30): the same 2026-09-05 ruling (structuralClass in
       src/go2cs/testConversion.go; manual-conversions.md's label table: no plan, since naming one
       contradicts the claim). The manifests also use it beyond allocation counts, each with its proof
       in the reason: runtime's TestLFStack, TestLFStackStress,
       TestCallersDeferNilFuncPanicWithLoop and TestLineNumber (owner ruling 2026-09-28: disclose, no
       emission change), and one half of runtime's TestReadMetricsConsistency. -->
- **`alloc-count-semantics`** — an allocation-count assert whose unit the managed runtime cannot
  *measure*: every allocation on the path falls outside golib's counter (compiler-emitted closures,
  BCL internals), so the host reports only bytes, with no object count to compare with Go's want.
  No allocation behavior can satisfy it, so the entry has no plan and nothing to retire.
  <!-- Provenance, roster restructure 2026-09-30: the definition follows the live entries' own
       reasons (the incomparable-unit arm, ledger 2026-09-23 03:37 O4; for example sync's
       TestMapRangeNoAllocations, reflect's TestSmallZero and log/slog/internal/buffer's TestAlloc).
       The 2026-09-23 reading run found 7 of the then-10 entries reading a COUNT, against the class's
       premise (ledger 02:17), and all seven moved to deferred and structural (six by O4, strings'
       TestBuilderAllocs by C1's relabel from the same reading run); io, strings and bytes
       carry deferred entries, not this class, since that relabel, and alloc-profile, the sibling the
       old text contrasted it with, has no entries. Until this date the bullet read:
       "**`alloc-count-semantics`** — a test asserts an allocation *budget* whose unit the managed runtime
       cannot honor: `testing.AllocsPerRun`'s numbers under the CLR come back in a different regime
       entirely (measured: `want 0` reading 128, `want 3` reading 754), so no allocation behavior can
       satisfy the count assert. Sibling of `alloc-profile` — that class is *where* an allocation lives,
       this one is *how counting itself denominates*. Established by the `io`/`strings`/`bytes` banks."
       -->
- **`codegen-liveness`** — a test asserts, from inside its own frame, that an object it just stopped
  using is collectible. Go's GC drops a local at its last use (per-safepoint liveness maps); the CLR
  reports some frame slots live for the whole frame.[^codegen-liveness] Tier-0 code keeps every
  local live, and a tier-0 A/B showed that part disappears under a Release publish with
  `DOTNET_TieredCompilation=0`. That configuration is the default, so the class holds only what
  remains under it, and every row runs at the default.
  <!-- Until 2026-10-26 (owner ruling OQ-1) the passage read: "...and the tier-0 A/B (2026-08-30) showed that
       part disappears under a Release publish with `DOTNET_TieredCompilation=0`. That configuration has been the
       default since 2026-09-02, so the class holds what remains under it and no row carries `execution:
       release-tc0` (`internal/weak` was the first to need it, at 4/4). No row opts back out: every row runs at
       the default." -->
  <!-- Provenance, TRAIN N 2026-10-02: until this date the bullet ended "One row opts back out, `log/slog`:
       with tiering off, the one-second deadline in its `TestSetDefault` is exposed to a timing dependence
       in how the runtime resolves caller frames, so it carries `execution: release-tiered`." log/slog
       dropped the annotation once runtime.Callers captured a call site and resolved its source position
       on first read (TRAIN M row 25): the symbol-file read left the deadline's path. Measured at the
       TRAIN M union 8f46a9adae with tiering off, three fresh-publish cycles per host: windows 199 + 17
       three times, TestSetDefault 0.055 to 0.058 s; linux 199 + 17 three times, TestSetDefault 0.059 to
       0.276 s on a busy box, against a 1 s deadline. The cold first-launch reading under disk load, and
       its control at master, is docs/phase4/briefs/slog-firstlaunch-union-2026-10-02.md. -->
  <!-- Provenance, TRAIN M 2026-10-02: until this date the sentence read "Three rows opt back out: their
       PC or line-attribution asserts need tiering, so they carry `execution: release-tiered`." net/http
       and internal/godebug dropped the annotation in TRAIN M (the constant skip window, goroutine
       classification by start function, and the caller frame resolved at its own call). log/slog's
       dependence was measured on the coordinator box as symbol-file reads at the first source-line
       resolution on a busy disk (runtime.Callers symbolizes at capture), not first-call JIT latency. -->
  <!-- Provenance, roster restructure 2026-09-30: the flip and the per-row annotations are recorded
       in src/_roster.ps1 (the per-row EXECUTION annotation comment: release-tiered joined 2026-09-02
       with the Release + tiering-off default, for internal/godebug TestCmdBisect, log/slog
       TestCallDepth and net/http TestRegisterErr) and in docs/phase4/CENSUS-release-tc0-delta.md;
       internal/weak became the public weak at the Go 1.24 hop, and that row carries no annotation.
       Until this date the bullet read, after "the CLR reports a frame's slots live for the frame's
       whole lifetime." (footnote marker omitted here):
       "**That
       second clause is true of the DEFAULT execution configuration, not of the CLR as such** — measured
       2026-08-30 by the tier-0 A/B, which found the property is a tier-0 artifact and disappears under a
       Release publish with `DOTNET_TieredCompilation=0`. The class therefore stands where it stands, and
       a row whose tests need that configuration says so on its own line instead (`execution:
       release-tc0`, ruled the same day); `internal/weak` is the first, at 4/4. The flip is **not** global:
       two failures are TC0-only in the other direction, so a blanket config would trade one class for
       another rather than retire this one."
       -->
- **`runtime-capability`** — a test exercises a facility *defined over the replaced runtime's own
  internals* (type descriptors, heap layout, GC bookkeeping), which the managed runtime cannot
  truthfully *describe*: any rendering would be fabrication. The admission test: *does a truthful
  managed implementation of the asserted behavior exist at any cost?* A yes makes the row an arc
  with a price, never a disclosure. Example: `reflect`'s `TestGCBits` wants a GC bitmap repeated by
  size class, and the managed heap has no Go size class. It is the one class that admits both
  shapes: Go pass / C# fail, and Go pass / C# skip at Go's own check for the missing capability.
  <!-- The both-shapes sentence ended "(owner ruling, 2026-09-28)." until 2026-10-26 (owner ruling OQ-1). -->
  It carries a binding **anti-laundering clause**: an entry pins its
  rows AS FAILING, or as skipping at that check, and is never satisfied by output written to pass
  it. A single byte would pass `runtime/debug`'s three `WriteHeapDump` tests, which check only that
  a dump is non-empty, and the clause forbids writing it. They are validated verdicts instead, not
  entries: the managed runtime writes a well-formed, truthful, empty Go heap dump (no objects,
  because the CLR owns the heap), and all three pass.
  <!-- Provenance: ruling Q4 (a) (ledger 2026-09-28 02:10) implemented runtime/debug.WriteHeapDump as
       that minimal dump (writeMinimalHeapDump in src/core/runtime/managed_impl.cs), which answers
       this class's admission test YES for the three tests; their pins retired as orphans at TRAIN J
       (coordinator ruling 2026-09-30), and reflect's TestGCBits (src/core/reflect's manifest) became
       the example named above. Until TRAIN J the bullet's second half read: "...never a disclosure,
       which is why this class admits `runtime/debug`'s three `WriteHeapDump` tests and refuses the
       rest of what that package measures. It carries a binding anti-laundering clause: an entry pins
       its rows AS FAILING. The three it names assert only that a heap dump is non-empty and never
       parse it, so writing a single byte would pass them while proving nothing -- and this class's
       own text forbids writing it." -->
  <!-- Source for the both-shapes sentence and the clause's skip arm (roster restructure 2026-09-30): owner ruling 2026-09-28 03:17
       (ledger 435557647c) admitted runtime/pprof's TestCPUProfileRecursion, TestLabelSystemstack and
       TestMorestack as disclosed Go-PASS / C#-SKIP divergences in this class; the tooling arm was
       ruled at 09:47 the same day (item 3a) and is recorded at runtimeCapabilityClass in
       src/go2cs/testConversion.go. Those entries pin Go's own skip text as their signature. -->
- **`host-identity`** — the assert can be satisfied only by the hand-owned test host impersonating
  an identity Go's own `go test` supplies, which the host must not *claim*. The host is a structural
  replacement (one testing package), and its position-map rule (the host never claims
  `testing/testing.go`) forbids that fabrication, so the divergence is the truth. The identity must
  be the HOST's own; a missing or misnamed frame of converted user or stdlib code is a defect (an
  internal-test-variant caller-info fix repaired four look-alike rows rather than disclosing them).
  A `[GoStackRoot]` host frame is a modelled Go frame, not a claim: the host's runner stands for
  `testing.tRunner` in `runtime.Callers` and tracebacks, so `log/slog`'s `TestRecordSource`, the
  test the class was created for, passes. Its entries are of two kinds:
  <!-- Until 2026-10-26 (owner ruling OQ-1) the passage read: "...and the standing position-map ruling (the host
       never claims `testing/testing.go`) forbids that fabrication ... (the internal-test-variant caller-info fix
       of 2026-08-26 repaired four look-alike rows rather than disclosing them). ... the host's runner stands for
       `testing.tRunner` in `runtime.Callers` and tracebacks (ruling, 2026-09-28), so the row the class was minted
       with on 2026-08-26, `log/slog`'s `TestRecordSource`, passes." -->
  - Go's testing-package terminal output (`--- FAIL:` layout, source positions, panic report):
    permanent by design, retiring only if converted Go `testing` replaced the host.
  - A working directory under the GOROOT the process reports (the host runs each suite in a sandbox
    run directory): these retire if the host can run a test in place under that GOROOT without
    repointing GOROOT at a junction view or linking the package directory into it.
    <!-- Provenance, roster restructure 2026-09-30: re-derived from the class's committed entries.
         The terminal-output kind is testing's (TestPanic's subtests, TestTBHelper,
         TestTBHelperParallel, TestMorePanic), each citing the 2026-08-26 ruling; the working-directory
         kind is go/build's TestLocalDirectory, internal/coverage/cfile's
         TestIssue59563TruncatedCoverPkgAll and runtime's TestLockRankGenerated, whose reasons state
         the retirement conditions merged here (go/build and cfile: without repointing GOROOT at a
         junction view, cfile adding a toolchain-side route; runtime: without making the package
         directory a link into it). The modelled frame is ruling (a) of ledger 2026-09-28
         09:33 (f772251384), on P2's M3 stack roots (b9d7f64248, accepted 2026-09-27 13:18), with its
         dated amendment to DESIGN-position-map.md; log/slog's two orphaned disclosures, TestRecordSource
         among them, retired at its re-bank (15da8805b2). Until this date the bullet read:
         "**`host-identity`** — a test's assert can be satisfied only by the test-hosting machinery claiming
         Go's testing-package identity (`testing.tRunner`, `testing.go`) for a frame that is actually the
         hand-owned test host. The host is a structural replacement (F15b: one testing package), and the
         standing position-map ruling — the host never claims `testing/testing.go` — forbids the
         fabrication passing would require: truth here is the divergence. The bar is deliberately narrow:
         the frame must belong to the HOST ITSELF; a missing or misnamed frame of converted user code or
         converted stdlib is a defect, never this class. The worked proof of that boundary is the
         internal-test-variant caller-info fix (2026-08-26), where four rows that looked like this one were
         defects in the converted side's own frame naming and were fixed rather than disclosed. Like
         `codegen-liveness` it is permanent by design, retiring only if the hand-owned host were ever
         replaced by converted Go `testing`. Minted 2026-08-26 with `log/slog`'s `TestRecordSource`, which
         asserts that two frames above itself sits `testing.tRunner` in `testing.go`."
         -->
    <!-- Re-cited 2026-11-03 (the 1.26.10.2 bank of record): of the working-directory kind's three entries named
         above, internal/coverage/cfile's TestIssue59563TruncatedCoverPkgAll was retired in the pre-refreeze
         bank seat (a0750abd9e) and runtime's TestLockRankGenerated in this seat, each passing on both sides on
         every platform it was scoped to (docs/phase4/DATA-hop126-deferred-allocs.md, the 2026-11-03
         amendments). The kind's committed entry is now go/build's TestLocalDirectory, and the terminal-output
         kind's is testing's TestMorePanic. -->
- **`host-limit`** — a test's premise rests on a property of the test *binary* that the host's
  deployment shape structurally lacks: what the test host cannot *be*. An entry must name a
  structural property of the shape, never an unimplemented-but-fixable defect. Disclosed tests keep
  running, so once the shape gains that property the entry passes, breaks the disclosure arithmetic
  and must be removed; the founding entry (a relocatable single-file executable) retired that way,
  and its 27 `os/exec` verdicts pass.<!-- retired 2026-08-27 --> **Not every entry retires this way.** A shape
  change retires only the entries whose property it supplies, and an entry that stays keeps the
  class alive:
  - `crypto/tls`'s `TestBogoSuite`: BoringSSL's runner spawns the host once per case inside Go's
    10-minute test-binary wall. The interop passes, but each converted launch costs many times Go's, most of
    it loading packages<!-- 2.2x over the wall on the ReadyToRun rung on a 6-core host, 2026-08-28; the start-up
    reading is DATA-bogo-startup.md, which Roadmap.md's Phase 4 section cites -->; it retires when start-up work
    brings the run inside the runner's deadline on the validation host.
    <!-- Provenance, roster restructure 2026-09-30: the TestBogoSuite measurements moved into this
         comment, the key figure kept visible above; src/core/crypto/tls/go2cs_test_disclosures.json
         carries the full per-shape record. The bullet's closing clause ("the class empties and is
         removed with it ... as its founding entry ... already demonstrated") and its naming of
         TestBogoSuite as the founding entry were corrected: the relocatable single-file executable
         was the founding entry (commit 88e82d3d87, 2026-08-15, banked os/exec with 27 disclosed
         verdicts as host-limit joined the vocabulary; 4d7e9618b7, 2026-08-27, re-banked it with zero
         disclosures as "the host-limit founding capability RETIRES"; the TestBogoSuite reason
         records the shape that retired it), and the four entries listed below keep the class from
         emptying. The levers, platform scopes and figures are drawn from each entry's own reason
         and platforms in src/core/{os,os/exec,syscall}/go2cs_test_disclosures.json (the fcntl count
         reads 309-312 calls from about 153 assembly files, measured on the WSL arm 2026-09-26/27);
         the paragraph is the one DotNetMigration.md section 9.3 item 6 expects. Until this date the
         bullet read:
         "**`host-limit`** — a test's premise rests on a property of the test *binary* that the converted
         host's deployment shape structurally lacks. The bar: an entry must name a structural property of
         the deployment shape, never an unimplemented-but-fixable defect — and every entry is written to
         retire itself when the shape gains its named property. **Its founding entry**:
         `crypto/tls`'s `TestBogoSuite` — BoringSSL's runner spawns the host once per case inside Go's
         own 10-minute test-binary wall. The ReadyToRun rung was measured 2026-08-28: with 0.74 s shim
         startup the runner completes the WHOLE configuration — 3,242 cases, zero failures, `ok` end to
         end — in 1,316 s against that 600 s wall, 2.2x over on a 6-core host (down from ~20x), and the
         arithmetic shows the wall is now THROUGHPUT-bound, not startup-bound: the zero-startup (AOT)
         floor computes to ~980 s there, so no startup work alone retires it (the manifest carries the
         full per-shape record). **Confirmed on a second box 2026-08-29, and that run is the first whose
         numbers come from Go's contract rather than partly from a harness defect**: 861 PASS / 2,381
         SKIP / 0 FAIL, exit 0 — identical on all three buckets — wall 1,046.3 s, ~20% faster and still
         not crossing. Getting there forced two ordering defects out of the converted test host (it ruled
         on an unrecognized flag, and parsed, both before a package's `TestMain` could install the
         `flag.Usage` that exits 89 — which BoGo reads as unimplemented-and-skip), so 1,902 cases had been
         failing on flag parsing rather than on anything about TLS. Same verdict, entirely different
         evidence. The 861/2,381 partition is now known to be contract-determined and load-INVARIANT
         across four runs on two machines, so a later split that differs is a real change rather than
         noise. The interop itself is no longer in question at any width; the entry
         retires when managed steady-state TLS throughput on the sweep host crosses the runner's own
         deadline — and the class empties and is removed with it, the `chan-direction` precedent, exactly
         as its founding entry (the relocatable single-file executable, whose 27 `os/exec` verdicts now
         simply pass) already demonstrated."
         -->
  - `os`'s `TestRemoveAllNoFcntl` (linux): its budget of 100 `fcntl` calls counts the whole child
    process. The removal itself makes none, but a CLR-hosted child makes over 300 at startup,
    opening its managed assembly files (measured 2026-09-26/27). It needs a host that loads no
    assembly files at startup, such as Native AOT (unmeasured).
  - `syscall`'s `TestPrlimitFileLimit` (linux): the managed runtime holds more open descriptors
    (163, measured 2026-09-23) than the 43 the test allows, and its manifest names no change that
    lowers that floor.
- **`host-fatal`** — the host cannot run the test at all: it crashes the process or hangs until the
  package deadline, losing every later test in its phase. It is the one class that changes what
  runs: it withdraws the test from both sides by name (`go test -skip` and the host's `--skip`) and
  counts it in **Disclosed**, never hidden. A hang the conversion's own cost causes is a feature
  gap: an entry that only masks one is a measurement aid and does not let its row validate.<!--
  "does not make its row bankable" until 2026-10-26 -->
  <!-- Source (new to this page, roster restructure 2026-09-30): runtime/debug's TestPanicOnFault,
       "the first member of the host-fatal class (coordinator ruling, 2026-09-02)"; the class widened
       to admit a deadline-consuming hang (coordinator ruling 2026-09-05); both recorded at
       hostFatalClass in src/go2cs/testConversion.go, with the withdrawal by name on both sides and
       the count in Disclosed. The measurement-aid rule: ledger 2026-09-26 04:54 and its 21:32
       correction (internal/synctest's TestReflectFuncOf; the owner's ruling #1). -->
- **`platform-skip`** — the converted side takes a skip **the upstream Go source itself writes**,
  for a property the corpus genuinely and permanently holds: the divergence is between two
  *platforms'* verdicts on one test, not between Go and the conversion. Its founding row is
  retired: `crypto/cipher`'s `TestGCMAsm` skipped when the assembly GCM is the same type as the
  generic one, true of a corpus with no `.s` codepaths, while real windows/amd64 has a distinct
  assembly GCM and passes. It now agrees on every platform, so its entry and `crypto/cipher`'s
  manifest are removed; the class keeps its other entries.
  <!-- Until 2026-10-26 (owner ruling OQ-1) the passage read: "Founding row (minted 2026-08-25): `crypto/cipher`'s
       `TestGCMAsm` skips when ... and passes. Its pin is scoped to darwin alone: since 2026-09-22 Windows reads
       pass on both sides, and since 2026-09-23 Linux discloses nothing (scoped off linux 2026-10-05). **The
       founding row is RETIRED (2026-10-10):** darwin reads it agreeing on both mac legs (count-based, os-matrix
       run 38040305728), so the entry and `crypto/cipher`'s manifest are removed; the class keeps its other
       sixteen entries." -->
  `runtime-capability`'s refusal does not reach it: a second GCM built only for a differential test
  would manufacture a platform property. The **admission test is binding**: the skip must be the
  upstream test's own, conditioned on a platform property the deployment holds by design; never a
  host-limit workaround, a harness-injected skip or a conversion-added skip, and never a capability
  self-check, however exactly its text matches.<!-- (owner ruling, 2026-09-07) --> The class follows the
  verdict shape, not the root: a refusal by the converted side is `platform-skip` where Go's test skips on
  it and `host-limit` where it fails. The **anti-laundering clause** is enforced in code: the class
  admits only the Go=pass/C#=skip pair, so a row whose converted side *fails* is a hard mismatch
  even when its text contains the pinned message. The signature pins Go's skip message, and each
  row records its verdict pair openly, in the roster and on the proof page.
  <!-- Provenance, roster restructure 2026-09-30: the Windows scoping is crypto/cipher's row note and
       manifest (platforms linux, darwin; the H10 manifest re-sign of 2026-09-22; platforms darwin from 2026-10-05, when
       the orphan check reported it on linux), and the Linux
       reading is the same row note's re-read of 2026-09-23 (971d919113, nothing disclosed); the
       mint date is the one the old count sentence carried; the self-check rule is the
       TestDeltaProfile precedent recorded in "The 215, derived" (ruled 2026-09-07, the owner's
       ruling per .claude/skills/validation-bank/SKILL.md rule 13); the verdict-shape rule is
       syscall's TestExecPtrace reason (coordinator approval 2026-09-02). The
       anti-laundering sentence was corrected because cgo-configuration, compiler-property and
       runtime-capability now also admit the skip shape. Until this date it read:
       "Its **anti-laundering clause** is enforced in code rather than on trust:
       this is the one class the compare oracle reads behaviorally, it is the sole key that admits a
       Go=pass/C#=skip pair, and it admits nothing else — a `platform-skip` row whose converted side
       *fails* is a hard mismatch even when the failure text contains the pinned message."
       -->
- **`cgo-configuration`** — a Go pass / C# skip pair left by the two sides' different cgo
  configurations at one seam: the oracle runs at the pinned cgo-off state described above the table,
  the converted corpus behaves as a cgo-linked build there (`runtime_doAllThreadsSyscall` answers
  `ENOTSUP`), and Go's own test skips on that with the message the entry pins. Like
  `platform-skip`, it admits only the skip shape; its name records the cgo axis.
  <!-- Source (new to this page, roster restructure 2026-09-30): syscall's TestAllThreadsSyscall,
       TestAllThreadsSyscallBlockedSyscall and TestAllThreadsSyscallError, and os/signal's
       TestAllThreadsSyscallSignals (coordinator ruling 2026-09-03, mailbox 82ec6654c: admit the class
       rather than re-label the entries, because the class name carries the cgo axis); recorded at
       cgoConfigurationClass in src/go2cs/testConversion.go. -->
- **`compiler-property`** — a Go pass / C# skip pair whose skip is Go's own self-check for a
  property of the Go *compiler*: `runtime/pprof`'s inlining checks look for a PC belonging to an
  inlined callee, and a converted program has no inlining decisions, so its synthetic PCs never
  resolve to one. A self-check is not a platform condition, so this is not `platform-skip`; the
  family is structural, in a class of its own. It admits only the skip shape, and its matched root
  also withdraws the Go-only subtests the skip leaves unrun.
  <!-- Until 2026-10-26 (owner ruling OQ-1) the clause read "the owner ruled the family structural, in a class
       of its own (2026-09-26)." -->
  <!-- Source (new to this page, roster restructure 2026-09-30): runtime/pprof's TestCPUProfileInlining
       and TestTryAdd; OWNER RULING ledger 2026-09-26 02:42 (4a122cd994, class I of
       docs/phase4/DESIGN-managed-profiling.md) and the class-I seat accepted at 03:54 (877b241d93);
       recorded at compilerPropertyClass in src/go2cs/testConversion.go. -->
- **`alloc-profile`** — the legacy label for an exact allocation-count assert Go meets by
  stack-allocating what .NET must heap-allocate. No entries: each was relabelled `deferred`,
  `structural` or `alloc-count-semantics`, and older records still use the name.
  <!-- Until 2026-10-26 (owner ruling OQ-1): "No entries: the H10 relabel (ruled 2026-09-23) moved each into
       `deferred`, `structural` or `alloc-count-semantics`, and dated records written before it still use the
       name." -->
  <!-- Provenance, roster restructure 2026-09-30: check-roster-format.ps1 section 2g refuses the
       label on a row banked at the Go pin (ruled 2026-09-23); the manifest census found no entry
       carrying it. The relabel was ruled at ledger 2026-09-23 03:37 and its last entries (reflect's)
       moved on 2026-09-27 (COORD's seat, ledger 9760611653), hence "ruled". Until this date the
       bullet read:
       "**`alloc-profile`** — a test asserts an exact allocation count; Go's compiler stack-allocates the
       value where .NET must heap-allocate it."
       -->
- **`performance-margin`** — a fixed deadline excludes the managed runtime's measured completion
  time on its host class: not a *cannot*, a *not yet fast enough*. Its entry is `net`'s
  `TestDialerFallbackDelay` on macOS, whose fixed margin over the fallback delay is shorter than the
  converted dial needs on Apple silicon. Its founding row, `net/http`'s
  `TestWriteDeadlineExtendedOnNewRequest/h2`, passes at the Release + tiering-off default.<!-- founding row minted 2026-08-29; the default since 2026-09-02. The net entry: src/core/net/go2cs_test_disclosures.json, platforms [darwin], read 2026-11-16 (docs audit seat 5). -->
  <!-- Provenance, roster restructure 2026-09-30: docs/phase4/CENSUS-release-tc0-delta.md section 1
       (the test and both subtests pass on both sides at Release+TC0, and net/http's disclosed list
       is empty); net/http's row carries a blank Disclosed column; the manifest census found no entry
       carrying the class; the mint date is the one the old count sentence carried. Until this date
       the bullet read:
       "**`performance-margin`** — a test's fixed deadline structurally excludes the managed runtime's
       measured completion time on any host of its class, bracketed by direct measurement rather than
       inferred: not a *cannot*, a *not yet fast enough*, the same distinction `host-limit`'s
       `TestBogoSuite` entry draws between throughput-bound and startup-bound. Founding row:
       `net/http`'s `TestWriteDeadlineExtendedOnNewRequest/h2`, whose fixed 250ms `WriteTimeout` (no
       retry) bounds a TLS handshake the managed runtime completes in (250ms, 500ms] on this host —
       bracketed directly by the sibling test `TestWriteDeadlineEnforcedPerStream/h2`'s own retry ladder
       (Go's own authoring: 125/250/500ms), which fails identically at 125ms and 250ms and passes at
       500ms. A ~2x margin, not an order-of-magnitude wall, and same family as `crypto/tls`'s
       `TestBogoSuite` 2.2x shim measurement under `host-limit`. Distinct from `codegen-liveness`: that
       class's object is never reachable at all; this class's assertion would pass given more time, on
       the SAME host, doing nothing structurally different."
       -->

**Retired:** `chan-direction` named what the managed *representation* could not *distinguish*, a
channel's direction (golib's `channel<T>` served every direction). It retired itself
when direction began riding on the channel value: the three `internal/reflectlite` rows it pinned
pass, and its entries were removed, because the roster's arithmetic moves when an entry goes.
<!-- It retired on 2026-08-20; until 2026-10-26 (owner ruling OQ-1) the sentence read "It retired itself on
     2026-08-20, when direction began riding on the channel value". -->

<!-- Provenance, roster restructure 2026-09-30: "the arithmetic below" became "the roster's
     arithmetic", because this note now sits below the table. Until this date the paragraph read:
     "A class that RETIRED itself, `chan-direction`, named the one thing the managed *representation*
     could not *distinguish*: a Go channel emitted as golib's `channel<T>` whatever its direction, so
     `<-chan int` was indistinguishable from `chan int` in assignability and `chan<- string` stringified as
     `chan string`. It was written to retire itself on its own recorded remedy — carrying direction as
     descriptor cargo the way array dims are — and **it did, on 2026-08-20**: the direction now rides on
     the channel VALUE, the three `internal/reflectlite` rows it pinned pass, and its manifest is gone.
     The entry is removed rather than kept, exactly as `host-limit`'s text says such an entry must be
     once its remedy lands, because the arithmetic below moves when it goes."
-->

<!-- FORMER SECTION, a campaign record moved out of the visible page on 2026-10-26 (owner ruling OQ-1: user-facing
     docs carry no fleet language). Its visitor-relevant facts (which packages Go 1.24 moved, and where each row's
     tests went) are stated in the row notes and under "How the header's figures are derived". The section is
     wrapped in several comments because it contains two comments of its own; it ends before
     "## The go1.26.10 relocation map".

## The H10 relocation map

> **Recorded 2026-09-20, before the H10 close.** Since the close (2026-09-23) the banked columns carry
> each row's go1.24.13 figures, and master carries the 1.23.12 anchor only until the version cutover.
>
> Amended 2026-10-26: the banked columns carry each row's go1.26.10 figures;
> [The go1.26.10 relocation map](#the-go12610-relocation-map) holds that hop's arithmetic.
-->

<!-- Drafted by C1 2026-09-20 from the H10 pre-staging census (mailbox 7a5d2af28), the successor map
     (49ddc38cd) and the conversion-only pre-stage of the twelve successors (506ab57d9). Ruled at
     9635f2c73. Instrument: one shared go/build predicate over both GOROOTs, controls beside it, the
     pre-staging census reproduced byte-for-byte after the predicate was factored out. -->

<!-- FORMER SECTION "The H10 relocation map", continued:

Ten banked rows have **no package at their banked path** at go1.24.13. None of them is a loss: the
`crypto/internal` family moved under `crypto/internal/fips140/…`, `runtime/internal/{sys,math}` became
`internal/runtime/…`, `internal/weak` became the public `weak`, and `internal/concurrent`'s map went to
`internal/sync`. Each row above carries its dated note; this section holds the arithmetic and the
targets. **Retirement is by an empty successor, never by an absent path** — two declarations retire in
the whole set.
-->

<!-- THE RETIRING PAIR, RE-MEASURED AGAINST THE CORPUS (C1, 2026-09-20, COORD 446401184). The census
     above took them against the pinned GOROOT under the corpus's own tags; i9's gates read the
     CONVERTED corpus, so the number H10's row act uses is re-taken where the gate looks. Two-sided,
     because "absent" alone cannot tell a RETIRED declaration from one that never existed:

       declaration                  master (pre-hop)   version tip d91c832543   verdict
       TestNewModFromBigZero              2 files              0 files          RETIRED
       TestPQCrystalsAccumulated          2 files              0 files          RETIRED
       TestRoundTrip (control)           14 files             12 files          survives
       NoSuchTestNameXYZ123 (control)     0 files              0 files          —

     The surviving control moves 14 -> 12 rather than holding, which is what proves the predicate can
     read both states at both trees. The object was asserted with `git cat-file -t` before either
     reading: an earlier run of this shape returned all-zero from a pathspec against an unfetched
     object whose fatal a redirect had eaten, and that is the night's recurring class.
     So the corpus agrees with the GOROOT and `2` stands. -->

<!-- FORMER SECTION "The H10 relocation map", continued to its end:

> **⚠ WHY H11 IS DECLARED AFTER H10, BY CONSTRUCTION** (COORD `446401184`, 2026-09-20). H11's release
> pre-flight censuses the roster: every row wants a green badge and a banked test project at the new
> base. **These ten rows have neither until the act below runs**, and re-pathing a row alone does not
> help — a row pointed at an unbanked successor has no badge either. So the two Windows-box gates
> H11's declaration waits on (`check-roster-format.ps1`, `release-nuget.ps1 -VerifyOnly`) cannot read
> green before H10, and **the ladder's existing order is not a convention here but a dependency**.
>
> Measured at the version tip `d91c832543`, where those gates read: `check-roster-format.ps1` exits 1
> on 2 of 638 — `crypto/internal/nistec` and `crypto/internal/edwards25519`, whose
> `go2cs_test_disclosures.json` the relocation orphaned — and the release pre-flight reads exactly
> these ten as *"no green badge, no test project"* (i9 `a9749f5e3`). Both are **hop debt of this
> rung**, pre-existing and attributed by identical problem sets across three trees; neither is caused
> by the H11 seat or the subtree seat, and neither blocks anything before H10.
>
> **Each row's H10 act is therefore one act, not two:** re-point the path, move the disclosure file
> with its package (the pins survive — zero re-signs measured, so a MOVE and never a re-sign), run the
> successor through the real pipeline on the banking platform, and re-bank. The gates are re-taken
> after those rows, never before.

### ⚠ The configuration every count below is measured under

**`GOOS=windows GOARCH=amd64`, build tags `purego,math_big_pure_go`, `CgoEnabled=false`.** This is not
a detail: the converted corpus is *defined* as Go built with those tags — a managed runtime can never
execute the hand-written `.s` the default amd64 build binds hot crypto and `math/big` paths to, so the
converter applies them to `-stdlib` and `-tests` alike (`defaultStdLibBuildTags`). **The same census
answers a different question without them**, and a bare number cannot say which it answered: C1's first
pre-staging census omitted them and mis-read two packages before the converter's own manifest named the
cause. Every H10 count states its configuration.

⚠ **These are DECLARATION counts, not verdicts.** The `Tests` column in the table above counts verdicts
(subtests included) — `crypto/internal/nistec` banks 2195 verdicts from 5 declarations. The two are not
comparable, and the banked columns are untouched by this section: they remain the **1.23.12 anchor**.

### Where each row's declarations go

| banked row | decls at 1.23.12 | successor(s) at 1.24.13, by declaration count | retires |
|:--|--:|:--|--:|
| `crypto/internal/edwards25519` | 33 | `crypto/internal/fips140/edwards25519` 32 · `crypto/internal/fips140test` 1 *(renamed)* | 0 |
| `crypto/internal/edwards25519/field` | 21 | `crypto/internal/fips140/edwards25519/field` 21 | 0 |
| `crypto/internal/bigmod` | 21 | `crypto/internal/fips140/bigmod` 20 | **1** |
| `crypto/internal/mlkem768` | 16 | `crypto/internal/fips140/mlkem` 9 · `crypto/mlkem` 6 | **1** |
| `crypto/internal/nistec` | 5 | `crypto/internal/fips140/nistec` 2 · `crypto/internal/fips140test` 3 | 0 |
| `crypto/internal/alias` | 1 | `crypto/internal/fips140test` 1 | 0 |
| `internal/concurrent` | 7 | `internal/sync` 7 | 0 |
| `internal/weak` | 4 | `weak` 4 | 0 |
| `runtime/internal/sys` | 4 | `internal/runtime/sys` 4 | 0 |
| `runtime/internal/math` | 2 | `internal/runtime/math` 2 | 0 |
| **TOTAL** | **114** | **112 placed** | **2** |

### ⚠ Which successor carries the row's banked anchor — the PRINCIPAL, derived by VERDICT majority

**Ruled 2026-09-20 (COORD `3f70a096e` §2):** each source's 1.23.12 anchor appears **exactly once** in
the table above, on its **principal** target, so a plain column sum stays correct and no consumer
needs a shared-anchor rule. The principal is the target receiving the **majority of the source's
banked VERDICTS** — derived by mapping the source's own proof record's test names through the
declaration map above and summing verdicts per target. **Verdicts, not declarations, and the
difference is not academic:** `crypto/internal/nistec` banks 2,195 verdicts from 5 declarations, so a
declaration-share rule routes them by a 3-of-5 majority to a package that carries none of them.

| source | verdicts | principal target | share | secondary → CANDIDATE |
|:--|--:|:--|:--|:--|
| `crypto/internal/alias` | 1 | `crypto/internal/fips140test` | 1 of 1 (sole successor) | — |
| `crypto/internal/bigmod` | 14 | `crypto/internal/fips140/bigmod` | sole successor | — |
| `crypto/internal/edwards25519` | 55 | `crypto/internal/fips140/edwards25519` | **54 of 55** | `crypto/internal/fips140test` (1) |
| `crypto/internal/edwards25519/field` | 16 | `crypto/internal/fips140/edwards25519/field` | sole successor | — |
| `crypto/internal/mlkem768` | 12 | `crypto/internal/fips140/mlkem` | **9 of 12** | `crypto/mlkem` (2) |
| `crypto/internal/nistec` | 2200 | `crypto/internal/fips140test` | **2,200 of 2,200** | `crypto/internal/fips140/nistec` (0) |
| `internal/concurrent` | 20 | `internal/sync` | sole successor | — |
| `internal/weak` | 4 | `weak` | sole successor | — |
| `runtime/internal/math` | 1 | `internal/runtime/math` | sole successor | — |
| `runtime/internal/sys` | 4 | `internal/runtime/sys` | sole successor | — |

⚠ **`crypto/internal/nistec` routes 100% of its verdicts AWAY from the package that inherited its
name**, and that is a measurement, not a judgement: at 1.24.13 `crypto/internal/fips140/nistec`
declares `TestP256PrecomputedTable`, `TestP256SelectAffinePageBoundary` and
`TestP256SelectPageBoundary` — **none of `nistec`'s three banked families** — while
`crypto/internal/fips140test` declares all three (`TestScalarMult` 2,190, `TestEquivalents` 5, and
`TestAllocations` 5 as `TestNISTECAllocations`). The name is the misleading part; the tests are where
they are.

⚠ **`crypto/internal/fips140test` is the principal for TWO sources** (`alias` and `nistec`), so its
row carries both anchors summed — 1 + 2,195 validated and 0 + 5 disclosed. That is the rule working
as intended: each SOURCE's anchor appears once, and a column sum over the table is unchanged.

⚠ **An independent control fell out of the derivation**: `TestPQCrystalsAccumulated` maps to
**neither** of `mlkem768`'s targets, which is the retirement the table above already records from a
separate grep of the whole 1.24.13 tree. Two derivations, one answer.

**The two secondary targets are CANDIDATES, not banked** — `crypto/internal/fips140/nistec` and
`crypto/mlkem`. A row with no run under its own name and no inherited anchor is not honestly banked;
both are costed on the recon basis and both bank on a terminal pass like any other candidate.

**Row-set arithmetic:** −10 banked sources, +9 banked principals (nine, not eleven, because
`fips140test` is principal twice and two targets are nobody's principal) → **204 → 203 banked**, and
the two non-principals stay in the candidate bucket → **32 → 23 candidates**. The corpus axis is
`203 + 23 = 226`, the figure ruled at `3f70a096e`, and it is 226 for every possible value of the
principal count — the axis does not depend on how this derivation came out.

### ⚠ The two disclosure files: retired with the row, re-pinned at the re-bank

**Ruled 2026-09-20 (COORD `3f70a096e` §1), after the move was measured to be impossible:** there is no
tree on which `git mv` is the act — at master the eleven target directories do not exist, and at the
version tip both source directories are already **deleted** by the reconvert (46 disclosure files at
master, 44 at the tip, and none re-placed under any target). A literal move would also have landed
five pins on declarations that do not exist at 1.24.13.

| source | pins | disposition |
|:--|--:|:--|
| `crypto/internal/edwards25519` | 1 | `TestAllocations` → re-pinned as **`TestEdwards25519Allocations`** |
| `crypto/internal/nistec` | 4 | `TestAllocations/P{224,256,384,521}` → re-pinned as **`TestNISTECAllocations/P*`** |

**Both files stay untouched on master** — master *is* the 1.23.12 anchor. The disclosures retire with
their rows and are **re-pinned at the `crypto/internal/fips140test` re-bank under the renamed
declarations, five pins expected**, in a merged `fips140test/go2cs_test_disclosures.json` written on
the version branch by the driver **from the measured reading**, never carried forward blind. `class`
and `signature` are expected to survive verbatim (`alloc-profile`, `expected zero allocations, got `),
which is the zero-re-signs measurement holding for the right reason: the signature never moved, only
the declaration's name did.

**No proof file is moved, renamed or created.** Every target row links its SOURCE's existing
`docs/validation/current` record, because that record *is* the anchor it inherits. ⚠ That leaves 204
proof files for 203 banked rows; if `check-roster-format.ps1` refuses a row on that basis, the
refusal is the gate being right and the driver retires it at the re-bank — this seat does not
fabricate a record to turn a gate green.

**Two renames the name-level map required, both verified by body:** `edwards25519.TestAllocations` →
`fips140test.TestEdwards25519Allocations` and `nistec.TestAllocations` →
`fips140test.TestNISTECAllocations`. Each keeps its subtest body (`AllocsPerRun`, the same curve
points) and differs only in the skip helper — `testenv.SkipIfOptimizationOff` became
`cryptotest.SkipTestAllocations` — so they are renames *with* a body change, which a byte-identity test
correctly refuses to pair. Neither `fips140/edwards25519` nor `fips140/nistec` declares any
`*Allocations` at 1.24.13, which is the independent confirmation.

**How an ambiguous name was resolved, stated because it is a judgement:** generic names
(`TestAliasing`, `TestExp`, `TestEqual`, `TestRoundTrip`, `TestAllocations`) are declared in many
unrelated packages, so a name alone does not attribute. The rule used: **among the packages declaring
the name, the row's own lineage successor wins**; where no candidate is the lineage successor, the name
is resolved by body and named as a rename above. Attribution by name frequency alone cannot resolve a
**one-declaration row**, which is why `crypto/internal/alias` is decided by lineage instead — its
successor package exists and carries no test file at all.

### The two retirements

| name | banked row | evidence |
|:--|:--|:--|
| `TestNewModFromBigZero` | `crypto/internal/bigmod` | declared nowhere in the 1.24.13 tree |
| `TestPQCrystalsAccumulated` | `crypto/internal/mlkem768` | declared nowhere in the 1.24.13 tree |

Both confirmed by an independent grep of the whole tree, not by the census predicate alone.

### The twelve new-row candidates, and H10's denominators

Every successor above is a package the roster does not bank. All twelve were run through a
**conversion-only pre-stage** at converter revision `0f97dcc8db`: `go2cs -tests` per package, sequential,
one never-reused output root each, no `-test-action`. **All twelve exit 0, emit zero unresolved deferred
markers, and their emitted test count equals their source declaration count exactly — 150 of 150.**
Nothing was compiled or run; this lane has no .NET.

| candidate row | decls (1.24.13) | emitted | executable now | Phase-4D deferred |
|:--|--:|--:|--:|--:|
| `crypto/internal/fips140/edwards25519` | 32 | 32 | 28 | 4 |
| `crypto/internal/fips140/bigmod` | 27 | 27 | 20 | 7 |
| `crypto/internal/fips140test` | 25 | 25 | 24 | 1 |
| `crypto/internal/fips140/edwards25519/field` | 21 | 21 | 16 | 5 |
| `crypto/internal/fips140/mlkem` | 10 | 10 | 10 | 0 |
| `crypto/mlkem` | 9 | 9 | 4 | 5 |
| `internal/sync` | 9 | 9 | 4 | 5 |
| `weak` | 6 | 6 | 6 | 0 |
| `internal/runtime/sys` | 4 | 4 | 4 | 0 |
| `crypto/internal/fips140/nistec` | 3 | 3 | 1 | 2 |
| `crypto/internal/fips140/nistec/fiat` | 2 | 2 | **0** | 2 |
| `internal/runtime/math` | 2 | 2 | 1 | 1 |
| **TOTAL** | **150** | **150** | **118** | **32** |

⚠ **`crypto/internal/fips140/nistec/fiat` enters H10 with an executable denominator of ZERO** — both its
declarations are benchmarks, deferred to Phase 4D — so it converts cleanly and would run nothing. It is
recorded as a row with a 0 denominator and **never as a green**.

The 32 deferred declarations are benchmarks and one example, and they need these capabilities, which is
Phase-4D sizing rather than an H10 blocker: `B.N` 25, `B.ResetTimer` 22, `B.ReportAllocs` 9, `B.Run` 6,
`B.RunParallel` 5, `PB.Next` 5, `B.Fatal` 4. Two test sources are excluded as the **assembly flavour**
the purego corpus is defined not to have (`nistec/p256_asm_test.go`, `fips140test/nistec_ordinv_test.go`);
neither is a converter defect.

**No verdict in this document moves on account of this section.** It records where each row's work goes
at H10 and what the campaign's new denominators are; the rows re-validate from scratch at H10 per the
runbook, and nothing here is banked.
END OF FORMER SECTION "The H10 relocation map". -->

## The go1.26.10 relocation map

Go 1.26 moved four packages that Go 1.24.13 validated, so their tests continue under the package
that now holds them; three continue as new rows and one, `go/ast/internal/tests`, folds into the
existing `go/ast` row. Each earlier row's figures count once, on the package that receives its tests.

| earlier package | its Go 1.24.13 verdicts | now validated under | how its tests map |
|:--|--:|:--|:--|
| `crypto/internal/hpke` | 19 | `crypto/hpke` | sole successor; a RENAME (below), so no verdict maps by name |
| `go/ast/internal/tests` | 3 | `go/ast` (an existing row) | **3 of 3** by name |
| `internal/itoa` | 3 | `internal/strconv` | sole successor, by LINEAGE; all three names retire (below) |
| `internal/trace/internal/oldtrace` | 3 | `internal/trace/internal/tracev1` | **3 of 3** by name |

**Names are mapped through the Go 1.26.10 declarations, and two of the four defeat a by-name rule from
opposite sides**, so each is resolved as Go 1.24's ambiguous names were: the lineage successor wins,
and a body decides a name.
<!-- Until 2026-10-26 (owner ruling OQ-1) the section opened: "**The H10 roster seat at go1.26.10 (2026-10-25, G,
     `claude/g-roster-seat-go126`; `PLAN-rebank-go126.md` §4 step 1).** Four banked rows have no package at their
     banked path at go1.26.10, and retire. Each source's go1.24.13 anchor appears **exactly once**, on its
     **principal** target, so the column sums are unchanged by the seat: 69,777 matched and 373 disclosed on
     windows, and 69,617 and 392 on linux, on both sides of the edit. Banked rows go 225 → 224: three successors
     bank by inheritance, and `go/ast` absorbs the fourth anchor into an existing row." The table's header read
     "source, verdicts, principal target, basis", its go/ast target cell "`go/ast` (an existing row: 9 + 3)" and
     its hpke basis "so no verdict routes by name"; the names sentence read "...so each is resolved the way the
     go1.24.13 seat resolved its ambiguous names: ..." -->

- `crypto/internal/hpke`'s one top-level test, `TestRFC9180Vectors` (reading `rfc9180-vectors.json`), is
  declared nowhere at go1.26.10. Its body is `crypto/hpke`'s `TestVectors/rfc9180` (reading `rfc9180.json`),
  the same RFC 9180 vector set restructured as a subtest: a **rename**, so the tests survive under a new name.
- `internal/itoa`'s `TestItoa` and `TestUitoa` ARE declared at go1.26.10, in `internal/strconv` and in
  `strconv`, but only as **namesakes**. The `internal/strconv` bodies are strconv's `FormatInt` tests, which
  moved there at go1.26.10, not itoa's `Itoa`/`Uitoa` tests. So the names survive on different tests. That is
  decided by lineage, as `crypto/internal/alias` was at go1.24.13.

**The retirements:** `TestItoa`, `TestUitoa` and `TestUitox` of `internal/itoa` (itoa's own tests are declared
nowhere at go1.26.10; the first two are namesakes only, above).

**The excluded E1 package is renamed:** `runtime/internal/wasitest` → `internal/runtime/wasitest`. Its
three test files and their build tags are unchanged, so the class holds.

**13 packages are new to the implementable set**, each validated from its own measurement:
`crypto/fips140`, `crypto/internal/fips140/mldsa`, `crypto/internal/fips140/subtle`,
`crypto/internal/fips140cache`, `crypto/internal/fips140only`, `internal/runtime/cgroup`,
`internal/runtime/gc/scan`, `internal/syscall/unix`, `internal/trace/testtrace`, `internal/trace/tracev2`,
`math/big/internal/asmgen`, `testing/cryptotest` and `testing/synctest`. Of the 242 packages in the
Go 1.26.10 population, 224 continue rows validated at Go 1.24.13 (after the four moves above), 13 are
new, `internal/unsafeheader` rejoined, and 4 are excluded.

**No row needs an execution configuration.** Every row runs at the default (Release, tiering off):
`internal/godebug` and `net/http` pass there on both operating systems, and `log/slog`'s earlier
tiering-off failures (`TestPanics`, `TestSetDefault`) do not reappear.
<!-- Until 2026-10-26 (owner ruling OQ-1) these paragraphs read:
     "**The exclusion ledger's E1 row is renamed:** ...
     **The candidates: 13 new implementable rows**, banked in pass 2 from their own readings: [the 13 names].
     224 banked + 13 candidates = the 237 implementable; with the 5 excluded, the population's 242.
     **The execution pins: none restored.** The roster's reader returns no pin at the freeze, and a pin is restored
     only when a pass-1 red reproduces untiered and clears tiered (plan §4).
     - `internal/godebug` read PASS untiered (windows H-3, 6 verdicts).
     - `net/http` read PASS untiered on both OSes (RLAP-1, 1,526; RWSL-1, 1,526).
     - `log/slog`'s TC0 signatures (`TestPanics`, `TestSetDefault`) did not reappear: windows read only its alloc
       entries. Its linux `TestCallDepthConnection` red is a frame-elision DEFECT (a cross-package tail call,
       measured), which a pin would hide; it goes to its own post-freeze seat instead (COORD, 2026-10-25).
     **The guard's reds this seat leaves, by design:** `crypto/hpke`, `internal/strconv` and
     `internal/trace/internal/tracev1` bank by inheritance with no tracked `tests.csproj` and no README Tests badge.
     Both land with each row's scaffold in pass 2, by explicit path (plan §4 step 4).
     *Amended 2026-10-25, at the first pass-2 windows wave (W1): all 13 candidates banked from their own readings,
     and `crypto/hpke` and `internal/trace/internal/tracev1` replaced their inheritance anchors with their own
     readings, so two of the three reds above closed. `internal/strconv` banks in the second wave, beside
     `strconv`.*"
     The 242 decomposition in the visible text adds internal/unsafeheader's rejoin of 2026-10-25 (238 + 4 = 242). -->


## Excluded packages

The naive denominator above counts every converted package whose Go test files declare a
`Test` function on the corpus axis (windows/amd64, `-tags purego,math_big_pure_go`). Four of them
cannot be validated *at all*: one (E1) because a property of the target blocks validation, whatever
the converter does, and three (E4) because their comparison runs cleanly and validates nothing. Both denominators are always reported, and nothing disappears quietly: each exclusion is
listed here with its class, its mechanism and the measurement that put it there, just as each
disclosure is pinned by exact failure signature.

> **Each release's record is its own.** The figures above are the current roster's, and each proof page names the
> Go release it was read on. Earlier releases' figures
> are frozen in their snapshots rather than carried as a running total: Go 1.23.12's (204 / 215 as of 2026-09-07)
> in [its snapshot](validation/1.23.12.3/ValidatedTestPackages.md), and Go 1.24.13's in
> [its snapshot](validation/1.24.13.7/ValidatedTestPackages.md). That changes what the percentage
> *means*, so it is worth stating: the metric is **package-based, not content-based**, and a row is
> all-or-nothing — a package matching most of its verdicts still scores **zero**, exactly as one
> matching none of them does. The five packages Go 1.23.12 left unvalidated (`unique`, `reflect`,
> `runtime`, `runtime/pprof` and `net/http/pprof`) all validated at Go 1.24.13.
<!-- Until 2026-10-26 (owner ruling OQ-1) this blockquote read:
     "**The Go 1.23.12 record is closed.** By owner ruling of 2026-09-07 the corpus moved to Go 1.24.13
     rather than driving 1.23.12 to 100%, so that release's figures — 204 / 215 as of 2026-09-07 — are the **Go 1.23.12
     anchor**, frozen in [its snapshot](validation/1.23.12.3/ValidatedTestPackages.md) rather than carried
     as a running total; the figures above are Go 1.24.13's own. The reasoning changes what the
     percentage *means*, so it is worth stating: [the package-based sentence, kept above]. Of the five packages that
     record left unbanked, `unique` has since banked at Go 1.24.13; `reflect`, `runtime`, `runtime/pprof` and
     `net/http/pprof` are among the six candidates in [The 230 at the H10 close](#the-230-at-the-h10-close-go12413-2026-09-23),
     each with where it stands.
     Amended 2026-09-30: `reflect` (2026-09-27) and `net/http/pprof` (2026-09-28) have since banked,
     as the running paragraph of The 230 at the H10 close records.
     Amended 2026-10-01: `runtime` and `runtime/pprof` banked at TRAIN K, so all five have banked at
     Go 1.24.13.
     Amended 2026-10-26: the corpus is on Go 1.26.10 and the figures above are its own; Go 1.24.13's are
     frozen in [its snapshot](validation/1.24.13.7/ValidatedTestPackages.md)." -->


**The admission bar is the disclosure bar's sibling, and it is strict.** A package is excluded only
when validation is **provably meaningless or impossible — never merely hard**, unimplemented or
expensive. Each exclusion is decided individually, on measurement. There are four classes; the fourth
is a separate limb of the bar, not a relaxation of it (see E4):

- **E1 — no eligible tests on the target platform.** Go's own build constraints leave the eligible
  test set empty on windows/amd64, so the comparison is vacuous by Go's own definition.
- **E2 — broken oracle.** Go's own suite fails on the reference side, so there is no clean
  differential baseline to compare the conversion against. ⚠ **An E2 exclusion is only as durable
  as the HOST that measured it**: a failing oracle can be a property of one machine, not of the
  target. So **the oracle is re-probed on other hosts before anything is built on the exclusion**
  (`os/user` validated from a host whose oracle probed clean; had no host been clean, the honest
  form was an oracle-side host-limit disclosure, not a standing exclusion).
  <!-- Until 2026-10-26 (owner ruling OQ-1): "So a **fleet-wide re-probe comes before any machinery is built on
       the exclusion** (`os/user`, 2026-09-01: the row banked from a host whose oracle probed clean; ...)" -->
- **E3 — the test's subject *is* the replaced representation.** The suite measures the raw memory
  model a safe managed runtime deliberately does not have, so any pass would be fabrication, not
  implementation.
- **E4 — the comparison is sound and validates nothing**.<!-- (owner ruling, 2026-09-07) --> The suite runs,
  the host is qualified, the oracle is clean, and **every** verdict reports the same absent
  capability: the differential produces information but no *validation*. ⚠ **E4 is a THIRD LIMB of
  the bar, not a relaxation of the first two:**
  - E1, E2 and E3 sit on the *provably meaningless* limb (no test to run, no trustworthy baseline,
    or a pass that would be fabrication): their comparison **cannot produce information**. E4's
    comparison works and tells the truth; what it cannot produce is a pass.
  - **What separates E4 from E3 is the reason a pass is unavailable, and it is a judgment, as E2's
    and E3's are**: an E3 pass would be *fabrication* (the subject is the replaced representation);
    an E4 pass would be *legitimate implementation nobody has written*.
  - **`matched == 0` is the guardrail: NECESSARY, not sufficient** (E3's `internal/unsafeheader` was
    matched-0 too, before it rejoined). It keeps E4 from becoming a parking lot for unfinished work: the moment effort
    yields one matching verdict, the row leaves E4 by arithmetic, not by anyone's judgment. So E4
    rows are the likeliest to exercise the rejoin clause below, and **each carries its revisit
    condition explicitly**.
  - E4 rows are the only exclusions admitted on a *measured* comparison rather than on an argument
    about why one cannot happen: the Verdicts column below is hypothetical for E1/E2/E3 and
    measured for E4.

The **rejoin clause** is binding and works like the disclosure classes' anti-laundering rule. An
exclusion **rejoins the denominator the day the evidence changes**: its mechanism is implemented,
its oracle is fixed upstream, or its platform gains the tests. The `chan-direction` disclosure class
retired itself the same way, from the other side. An exclusion is a measurement with a date on it,
never a permanent write-off.

**`os/user` was the first exclusion to rejoin under that clause.** It was excluded as E2 because
Go's own `go test` failed `TestGroupIds` on the validation host, leaving no clean baseline to
compare against. The re-probe that admitted it back is the whole of the evidence: bare
`go test -count=1 os/user` on the validating host reported `ok os/user 0.184s`, exit 0, with all
five tests passing under `-v` — `TestGroupIds` among them. A clean oracle is what the exclusion
was waiting for, so the row validated the ordinary way, against that same clean baseline. Note the
direction this moves the arithmetic: rejoining **grows** the implementable denominator at the same
time as it grows the numerator, so the row is worth no more to the percentage than any other row —
which is precisely the point of admitting it back rather than leaving a passing suite parked outside
the count. `internal/unsafeheader` rejoined the same way at Go 1.26.10 (below).
<!-- Until 2026-10-26 (owner ruling OQ-1) the paragraph read: "**`os/user` is the first ledger row to exercise
     that clause, on 2026-09-01.** It was carried as E2 ... The re-probe that admitted it back is the whole of the
     evidence and is stated rather than summarized: bare `go test -count=1 os/user` on the banking host now reports
     `ok os/user 0.184s`, ... so the row banked the ordinary way, from that host's own shard, against that same
     clean baseline. Note the direction this moves the arithmetic: rejoining **grows** the implementable
     denominator 209 → 210 at the same time as it grows the numerator 200 → 201, ... (Published that day as
     208 → 209; striking the phantom ledger row on 2026-09-02 lifts both ends by one. The rejoin itself is
     unchanged.)" -->

*Verdicts* below is the naive count the suite would contribute if it could be compared: `0` where
the platform yields no eligible test, `—` where no baseline exists. *Rooting* dates the project
decision that the headline is also reported against the implementable set, with every exclusion
listed here with its reason, under which each class is admitted; the per-package measurements behind
each row are kept in the project's validation records.
<!-- Until 2026-10-26 (owner ruling OQ-1): "*Rooting* links the owner ruling that admitted the class; the
     per-package measurements behind each row are on the same board." Each Rooting cell was the visible link
     [ruling][exclusion-ruling] to the BOARD ruling of 2026-08-25 (the reference definition is in a comment at the
     foot of this section); the link is kept in a comment in each cell. -->

| Package | Verdicts | Class | Mechanism | Rooting |
|:--|:--:|:--:|:--|:--:|
| `internal/runtime/wasitest` | 1 | E1 | A WASI test package (`runtime/internal/wasitest` before Go 1.26, which moved it under `internal/runtime/` with its three test files and their build tags unchanged, so the class and the mechanism hold as written).<!-- Until 2026-10-26 (owner ruling OQ-1) the cell opened: ⚠ **RENAMED AT go1.26.10 (2026-10-25, H10 roster seat):** was `runtime/internal/wasitest`; the package moved under `internal/runtime/` with its three test files and their build tags unchanged, so the class and the mechanism below hold as written. A WASI test package. --> `nonblock_test.go` is `//go:build !aix && !plan9 && !solaris && !wasm && !windows`, so it does not select on windows/amd64 at all, and `host_test.go` declares no test; the only test that does select, `TestTCPEcho` in the untagged `tcpecho_test.go`, opens `if target != "wasip1/wasm" { t.Skip() }` and the oracle target is windows/amd64. The executing surface on the platform of record is EMPTY and the single verdict is that skip. | 2026-08-25<!-- [ruling][exclusion-ruling] --> |
| `net/internal/cgotest` | 1 | E4 | Its only test is `func Test(t *testing.T) {}` — an empty body — under Go's own comment: "Nothing to test here. The test is that the package compiles at all. See resstate.go." The comparison is sound and a pass carries no information about the port; the compile it stands for is already gated by the build. | 2026-08-25<!-- [ruling][exclusion-ruling] --> |
| `internal/copyright` | 1 | E4 | `TestCopyright` walks `testenv.GOROOT(t)/src` and errors `"%s: missing copyright notice"` per Go file lacking one. Both sides walk the SAME GOROOT and reach the same answer by construction, independent of anything the conversion emits, so the comparison validates the Go distribution's source hygiene rather than the port. | 2026-08-25<!-- [ruling][exclusion-ruling] --> |
| `crypto/internal/fips140deps` | 1 | E4 | `TestImports` shells out to `go list` (`t.Fatalf("go list: %v\n%s", …)`) and asserts the fips140 tree's dependency policy — "unexpected import of internal package" and "package %s does not import crypto/internal/fips140/check". Same input and same answer on both sides, so it validates the Go tree's import policy rather than the port. | 2026-08-25<!-- [ruling][exclusion-ruling] --> |

*`internal/unsafeheader` left this table at Go 1.26.10 under the rejoin clause: its E3 mechanism (a
pass would be fabrication) no longer holds, it matches 6 of 6 on Windows and on Linux, and the
implementable denominator grew by one.*
<!-- Until 2026-10-26 (owner ruling OQ-1) the note read: "*`internal/unsafeheader` left this table on 2026-10-25,
     at the go1.26.10 re-bank's first windows train, under the rejoin clause: its E3 mechanism (a pass would be
     fabrication) stopped holding once the write-through seat landed, C1 read 6 of 6 on linux and pass 2 read 6
     of 6 on windows, so it banked in the same change and the implementable denominator grew by one. Its ledger
     row, as it stood, is kept in a comment beside this note.*" -->

<!-- The internal/unsafeheader ledger row until 2026-10-25: | `internal/unsafeheader` | 6 | E3 | The suite's entire subject is the raw `{Data, Len, Cap}` slice/string header: it fabricates a live slice or string by writing those fields and reinterpreting the struct, and Go's memory model lets the result alias the original storage. A managed slice is not that triple and cannot be aliased into existence — all 6 verdicts fail identically, structurally rather than by defect. | [ruling][exclusion-ruling] | -->

*`runtime/trace` left this table by arithmetic rather than by decision, the E4 exit described above:
go2cs's managed execution tracer made both of its verdicts match, so it validated at 2 of 2 under
the rejoin clause and the implementable denominator grew by one.*

*Packages that Go's own constraints leave with no test on windows/amd64, or with no package there at
all — `net/internal/socktest`, `log/syslog`, `runtime/race` and `internal/runtime/syscall` among
them — are not members of the population, so they are never excluded from it: nothing can be
subtracted from a set that does not contain it. Their Linux relevance is untouched — `log/syslog`
and `internal/runtime/syscall` are ordinary Linux packages — and they belong to Linux's own
denominator when per-OS denominators exist.*

<!-- Until 2026-10-26 (owner ruling OQ-1) the runtime/trace note read: "*`runtime/trace` left this table on
     2026-09-28, at TRAIN G's landing, by arithmetic rather than by ruling, the E4 exit described above: go2cs's
     managed execution tracer made both of its verdicts match, so it banked at 2 of 2 under the rejoin clause and
     the implementable denominator grew 224 → 225.*" The population note above replaces the three passages that
     follow in this comment, the dated record of the strikes (go1.24.13 and go1.23.12 era; at go1.26.10
     internal/syscall/unix is a population member and a validated row):

*Four E1 rows — `internal/syscall/unix`, `net/internal/socktest`, `log/syslog` and `runtime/race` —
were struck from this table on 2026-09-22, on the `internal/runtime/syscall` precedent recorded
below: they are **outside the population of record**. Go's own constraints leave each of them no
test file on windows/amd64, which is exactly what the population's predicate reads, so none of them
is a member of the 230 and none can be subtracted from it. Each row's mechanism was true and stays
true; what goes is a subtraction that was taking something the denominator never held. Their
Linux-axis relevance is untouched — `internal/syscall/unix` and `log/syslog` are ordinary Linux
packages — and they belong to Linux's own denominator when the per-OS denominators land.*

**`internal/runtime/syscall` was struck from this ledger on 2026-09-02, by owner ruling, because it
was never inside the denominator it was being subtracted from.** It is not a member of
`go list std` on windows/amd64 at all — Go's build constraints exclude every one of its files,
which is exactly what its own E1 mechanism said (*build constraints exclude all Go files*: the
converter refuses it, so on this target there is not even a package to convert) — and a phantom
cannot be subtracted from a set derived from that listing. `215 − 6` therefore took one too many;
the strict Windows-axis implementable set is `215 − 5 = 210` **as of 2026-09-02** (`215 − 6 = 209`
since `runtime/trace` was excluded under E4 on 2026-09-07; this paragraph records the 09-02 ruling and
is not the live figure). Nothing else moves: no banked row
changes, and the header's numbers are CHECKED by
[`src/check-roster-format.ps1`](../src/check-roster-format.ps1), which derives them from the table
above and fails when the two disagree. The header itself is hand-written; the guard is what makes
writing it safe, not what writes it.

**The measurement is not lost with the row.** `internal/runtime/syscall` is a genuine *Linux*-axis
testable package — converted, with an L3 `linux/` folder under `src/core/internal/runtime/syscall`,
and GOROOT carries `syscall_linux_test.go` — so what the strike removes is a Windows exclusion that
was excluding nothing, not a Linux row. The E1 reading above is the Windows half of its story, and
the row belongs to Linux's own denominator when the per-OS denominators land.
-->

Packages under consideration for exclusion but not yet decided are deliberately absent from the
table, and there are currently **none**. The last three such candidates all validated instead of
being excluded, which is what the naive denominator is for:

- `internal/concurrent`, 20/20 (its tests now run as `internal/sync`): its whitebox half proved
  sound and its dead-code half merely a compile wall.
- `internal/weak`, 4/4 (now the public `weak`), once it ran in the configuration its liveness
  assertions need.
- `crypto/internal/boring/bcache`, 1/1, once the hand-owned clear-delegate that replaced its
  `registerCache` address store was re-measured at the Release + tiering-off default.

<!-- Until 2026-10-26 (owner ruling OQ-1) the list read: "Candidates *not* yet ruled are deliberately absent, and
     the list is currently **empty**. Its last three names all left by validating, not by being ruled out:
     - `internal/concurrent`, 20/20 on 2026-08-30: the census meant to feed its ruling found the whitebox half
       honorable and the dead-code half merely a compile wall.
     - `internal/weak`, 4/4 the same day, once the per-row execution config gave it the configuration its liveness
       assertions need.
     - `crypto/internal/boring/bcache`, the last, 1/1 on 2026-09-02, ...
     None of the three needed an exclusion, which is what the naive denominator is for. As of 2026-09-02, every
     candidate that had reached a measurement came back implementable." (Not carried into the visible text: the
     last sentence's claim is dated, and runtime/trace was excluded under E4 on 2026-09-07 before it rejoined.) -->

<!-- FORMER SUBSECTIONS, dated campaign records moved out of the visible page on 2026-10-26 (owner ruling OQ-1:
     user-facing docs carry no fleet language): "The 215, derived" (the Go 1.23.12 denominator, as it stood on
     2026-09-02), "The 230 at the H10 close" and "The 230, derived" (the Go 1.24.13 denominator, 2026-09-22/23).
     The live derivation is "How the header's figures are derived" above; the earlier releases' figures are
     frozen in their snapshot pages under docs/validation/. The three subsections follow verbatim.

### The 215, derived — and the thirteen rows that are not yet banked

> **A dated record, not a live count.** Every figure in this section is the derivation as it
> stood on **2026-09-02**, kept at its own date because rewriting it would destroy the record
> rather than repair it. The live figures are the **Phase 4 progress** header above. That header
> is HAND-WRITTEN: the format guard derives its value from the table and FAILS when the two
> disagree, so it cannot go stale silently -- but banking a row means editing it, and the guard
> is what makes editing it safe rather than what does the editing. A figure here that disagrees
> with that header is this block being a record, working as intended.

The naive denominator was a number the ledger asserted and no reader could reproduce. It is derived
here instead, so the subtraction above has something to subtract *from*. Re-derived 2026-09-02 on
windows/amd64 against `go1.23.12` with `GOROOT` pinned explicitly (`go version` reports the binary's
own build stamp, not the root it resolves, so the pin is stated rather than assumed):

- **306** — `go list std`.
- **219** — of those, the packages carrying at least one `func Test` declaration in their GOROOT
  sources. Counted tag-*independently* over every `*_test.go` in the package directory, which is why
  all four E1 rows above — `internal/syscall/unix`, `net/internal/socktest`, `log/syslog`,
  `runtime/race` — are inside this figure and then subtracted: Go's constraints select none of their
  test files here, but their sources do define the tests. (A fifth E1 row,
  `internal/runtime/syscall`, was struck from the ledger on 2026-09-02 precisely because it is not
  inside it at all — see the note beside that table, and the block below.) The regex admits a bare
  `func Test(t *testing.T)` — `internal/diff` declares one and is a banked row, so the stricter
  `^func Test[A-Z]` form would contradict the table above.
- **215** — of those, the packages that exist in the corpus as a converted package (a production
  `.csproj` under `src/core`). The four that do not are GOROOT directories with **zero SELECTED**
  non-test `.go` files under the corpus's own tags, so no production package is converted and there
  is nothing for a host to reference. The qualifier is load-bearing and not pedantry: three of the
  four carry no non-test `.go` file at all, while `net/internal/cgotest` carries `resstate.go`
  under `//go:build !netgo && cgo && darwin`, which the corpus's configuration deselects — and it
  is the SELECTED set, not the directory listing, that the converter's own test-only predicate
  reads (`productionClassEmitted`, keyed on the loader's `GoFiles`):
  `embed/internal/embedtest`, `internal/coverage/test`, `net/internal/cgotest`,
  `runtime/internal/wasitest`. Only `embedtest` carries a ruling today (board, 2026-08-11).
- **202** banked · **13** remaining, as of 2026-09-02. The thirteen, by disposition:
  - **5 are the ledger rows above**, all of them inside the 215 — `internal/syscall/unix`,
    `net/internal/socktest`, `log/syslog`, `runtime/race`, `internal/unsafeheader`.
  - **3 are lane-owned** — `reflect`, `runtime`, `unique`.
  - **5 have no lane named in any dated record** — `os` (682/686), `testing` (Option 1 ruled,
    sequenced), `runtime/pprof` (capability frontier), `net/http/pprof` (5 of 15), and
    `runtime/trace` (0 of 2, re-measured 2026-09-02: both verdicts now have named roots and the
    `getg` stub is no longer the whole story — the execution-tracer family's disposition is with
    the owner). `crypto/internal/boring/bcache` left this list by banking on the same date.

  `202 + 5 + 3 + 5 = 215`, and the eight non-ledger rows are the implementable remainder — which is
  the header's arithmetic read from the other side: `210 − 202 = 8`.

**`net/http/pprof` is one of those eight and had appeared in no accounting at all** — no roster row,
no ledger row, and absent from the coordinator tracker's list of remaining rows, which named eight
until this ruling, nine after it, and eight again once `bcache` banked the same day.
It is converted (`src/core/net/http/pprof`), declares four `func Test`, and was measured **5 of 15**
on 2026-08-14 (board, *Scout batch 2*): `TestHandlers` fails with seven subtests
infrastructure-erroring, `TestDeltaProfile` skips where Go passes, and profile collection has no
managed body — the same capability frontier `runtime/pprof` and `runtime/trace` sit behind. Naming
it here is what made the implementable remainder nine on 2026-09-02 rather than the eight the
tracker carried; `bcache` banking the same day brought it back to eight, by the other route.

**⚠ That 2026-08-14 characterisation is superseded, and the row carries an owner ruling this file
did not record until 2026-09-07.** Re-measured twice on two hosts on 2026-09-06, the row reads
**15 go / 15 csharp / 11 agreeing / 4 differing** — the four collapsing to three independent roots,
of which `asmcgocall` is a genuine assembly frontier and the parent is derived rather than
independent. **`TestDeltaProfile` was ruled NOT ADMITTED as a disclosure on 2026-09-07**: it is
Go=pass / C#=skip on Go's *own* upstream skip text, but the skip is a **capability self-check**
(`t.Skipf("mutex profile is not working: %v", p)` behind a `seen(...)` guard), not a platform
condition — the `platform-skip` class at line 158 of the same file is
`strings.HasPrefix(runtime.GOARCH, "arm")`, which is what a platform condition looks like. **The
precedent, which generalises beyond this row: `platform-skip` requires a PLATFORM condition in Go's
own source; a capability self-check is not one, however exactly the skip text matches.** So the test
stays a real divergence, and the row stays *in* the denominator, unbanked, at four divergences.

**⚠ One ledger row sat OUTSIDE the naive denominator, and the owner ruling of 2026-09-02 struck
it.** `internal/runtime/syscall` is **not in `go list std` on windows/amd64 at all** — Go's build
constraints exclude every file, which is what its own E1 mechanism said — so it could not be a
member of a set derived from that listing, and `215 − 6` subtracted one non-member. Five exclusions
are inside the 215, the strict Windows-axis implementable set was **210 as of 2026-09-02** (**209**
since the E4 exclusion of 2026-09-07), and the header above
reported 202 / 210 — 96.2% as of 2026-09-02, from the corrected ledger. That ratio is this
derivation's own record of its day and is NOT the live figure: read the header itself, which the
guard checks against the table and fails on disagreement. The struck row's Linux-axis
measurement is kept in the note beside the ledger table.

Why the phantom survived weeks of arithmetic that "came out right": the 215 is reachable by two
live memberships that differ by exactly one swap, and both land on 215.

- The board's recorded derivation (2026-08-17) counted **`src/core` directories** whose GOROOT
  sources define a `Test` — which counts `internal/runtime/syscall` **in** (it is converted, with an
  L3 `linux/` folder, and GOROOT carries `syscall_linux_test.go`) and then subtracts hand-owned
  `testing`: *"216 … minus hand-owned `testing` that is the roster header's 215"*. The derivation
  above counts **`go list std` on this target** — which counts `testing` **in** (it is an ordinary
  member with 59 `func Test` and a `.csproj`) and `internal/runtime/syscall` **out**. Under the
  first membership `215 − 6 = 209` was exact; under the second it was one too many.
- The campaign's own accounting follows the second, and the owner ruling of 2026-08-30 is why: it
  puts `testing` on the road to a *validating* row (Option 1 — bucket D banks), and a row that can
  bank must be inside the denominator it banks against.
- Two corrections were available — strike the row from the **Windows** ledger and re-derive the
  header, or keep it and teach `src/check-roster-format.ps1` to subtract only the ledger rows inside
  the naive denominator (its `implementable = testable − ledger.Count` assumes all of them are). The
  owner took the first. It moves a published headline, which is why it was owed to a ruling rather
  than taken as a docs fix; the guard needed no change at all, because that subtraction is exact
  once the ledger holds only members.

### The 230 at the H10 close (go1.24.13, 2026-09-23)

> **The successor to the block below, and a dated record in its own right.** The 2026-09-22
> derivation stays verbatim beneath it at its own date and its own figures. This block is what the
> **Phase 4 progress** header above measures against at the H10 close.

The population is unchanged: the same 230 import paths in
[`population-go1.24.13.txt`](phase4/hopA-inputs/recon-lists/population-go1.24.13.txt), derived by
the ladder below. What moves at the close is how the 230 divide. `net/http` leaves the banked set
for the candidates by owner ruling (ledger 2026-09-22 17:33), and every other banked row's first
proof page reads Go 1.24.13.

The closing identities, on the enumeration:

- `218 banked + 6 candidates + 6 exclusion rows = 230`
- `212 dispatched + 18 unscheduled = 230` is the recon leg's record and stays as it was measured.
  The dispatch map's closing check on the committed basis reads `228 reached + 2 exclusion-ledger
  rows = 230`, with `net/http` costed from its close reading.
- `225 tracked tests.csproj = 218 rows + 4 exclusion rows keeping artifacts + 3 rowless candidates
  (reflect, runtime, net/http)`. This is a named identity and not an equality between the csproj
  count and the row count: exclusion rows and rowless candidates keep their test artifacts by
  design (ledger 2026-09-22 16:31).

Three of the 2026-09-22 block's eight candidates have since banked: `embed/internal/embedtest`,
`internal/runtime/maps` and `crypto/sha3`, all in batch 7. That block's table is not edited; its
rows for them read as they stood on its date.

`net/http` has since re-entered: it banked at 1,387 of 1,387 with TRAIN A on 2026-09-25, when the synctest work
landed, and `internal/synctest` banked at 28 of 28 with TRAIN F on 2026-09-27, and `reflect`
banked at 395 of 418 with 23 disclosed the same day, which leaves three candidates. On 2026-09-28,
at TRAIN G's landing, `runtime/debug` was unbanked: `TestStack`'s `host-identity` disclosure matched
by substring and absorbed five misaligned assert lines on both windows and linux (ledger 299250e147).
It re-banks when TRAIN H's class F (iii) and G's printer seat land, with `TestStack` then a plain pass
(ledger b8c96a0375). That leaves four candidates — `runtime`, `runtime/debug`, `net/http/pprof` and
`runtime/pprof` — none of them excluded and every one inside the implementable 225, which
`runtime/trace` grew the same day by leaving the exclusion ledger. Later on 2026-09-28 `net/http/pprof` banked at 15 of 15
with class F, the hand-owned `sync.Mutex`'s profile events, which leaves three candidates —
`runtime`, `runtime/debug` and `runtime/pprof`. On 2026-09-30, at TRAIN J's landing, `runtime/debug`
re-banked at 8 of 9 with 1 disclosed on windows, and 8 with 1 disclosed on linux: `TestStack` is a
plain pass on the printer's modelled `testing.tRunner` root, and the three `WriteHeapDump` tests
pass on a well-formed, truthful, empty heap dump (ruling Q4 (a), ledger 2026-09-28 02:10), which
retired their `runtime-capability` pins as orphans. That leaves two candidates — `runtime` and
`runtime/pprof`. On 2026-10-01, at TRAIN K's landing, both banked: `runtime` at 10,819 of 10,890
with 71 disclosed on windows and 10,810 with 73 disclosed on linux, and `runtime/pprof` at 145 of
152 with 7 disclosed on windows and 147 with 7 disclosed on linux. That leaves no candidates: every
member of the implementable 225 is a banked row. This block's identities and its candidates table
read as they stood at the close.

**The 6 candidates**, each a population member with no banked row:

| Candidate | Where it stands |
|:--|:--|
| `runtime` | Lane-owned, the largest surface on the axis. The converted host reaches most of the suite and the frontier is a named stub, not a wall. Keeps its test artifacts. |
| `reflect` | Lane-owned. The managed-map seat is the open work. Keeps its test artifacts. |
| `internal/synctest` | New at 1.24; costed and dispatched, unbanked, no ruling against it. |
| `net/http/pprof` | Measured, unbanked, **four real divergences**: see the re-measurement recorded above, and the 2026-09-07 ruling that `TestDeltaProfile` is not a `platform-skip`. Costed in the basis since 2026-09-22 (ledger 16:31). |
| `runtime/pprof` | Measured and not bankable as it stands: the capability frontier, with rows that are structurally undisclosable. Costed in the basis since 2026-09-22 (ledger 16:31). |
| `net/http` | Demoted at the H10 close by owner ruling (ledger 2026-09-22 17:33). **Its close reading is DIVERGED, 1,370 of 1,387 matching, and the 17 divergences are exactly the synctest class**: 11 `synctest.Run` infrastructure leaves and their 6 aggregation parents. The `TestRegisterErr` pair (`TestRegisterErr//a:&http.handler{i:0}` and its parent) agrees under the pin. Evidence: [`docs/phase4/h10-evidence/close-net-http/`](phase4/h10-evidence/close-net-http/) (windows/amd64, 2026-09-23, at the close head); linux reads the same 17 with `TestRegisterErr` pass/pass at the batch-8g STAMP (G, `ed694cd6f3`; ledger `c9e15c73a0`); R's post-hop S4 read is 1387/1387 with all 16 synctest verdicts agreeing (ledger 2026-09-23 11:33). It carries `execution: release-tiered` on re-entry. Its 1.23.12 record is the write-once [`1.23.12.3/net.http.md`](validation/1.23.12.3/net.http.md). Re-entry is the post-hop synctest train. Keeps its test artifacts. |

None of the six is excluded; every one of them is inside the implementable 224.

### The 230, derived (go1.24.13, 2026-09-22)

> **The successor to the block above, and a dated record in its own right.** It does not amend the
> 2026-09-02 derivation — that one is the Go 1.23.12 anchor's and stays at its own date and its own
> figures. This one is what the **Phase 4 progress** header above measures against today.

The denominator is an **enumeration**, not a formula, and it is a file rather than a sentence:
[`docs/phase4/hopA-inputs/recon-lists/population-go1.24.13.txt`](phase4/hopA-inputs/recon-lists/population-go1.24.13.txt)
carries all 230 import paths, one per line, under a header stating the ladder that produced them.
Two instruments read that file and fail when the arithmetic here disagrees with it:
[`src/check-roster-format.ps1`](../src/check-roster-format.ps1) (the header's `N`, and every banked
and excluded row's membership) and
[`docs/phase4/hopA-inputs/shardmap.py`](phase4/hopA-inputs/shardmap.py) (dispatched plus unscheduled
against the same file, the difference named).

Derived on windows/amd64 against `go1.24.13` with `GOROOT` pinned explicitly, `CGO_ENABLED=0`, under
the tags the corpus converts with — **three rules, in order**:

- **346** — `go list std`, vendored packages included, exactly as `go` prints them.
- **234** — of those, the packages with at least one test file surviving this axis and these tags:
  `go list -f '{{.ImportPath}} {{.TestGoFiles}} {{.XTestGoFiles}}' -tags purego,math_big_pure_go std`,
  kept when `TestGoFiles ∪ XTestGoFiles` is non-empty. 112 drop.
- **230** — of those, the packages whose **surviving** test files declare a `^func Test\w*\(`. Four
  drop: `crypto/internal/fips140/aes/gcm`, `crypto/internal/fips140/drbg`,
  `crypto/internal/fips140/nistec/fiat` and `embed`. The regex admits a bare
  `func Test(t *testing.T)` — `internal/diff` declares one and is a banked row — so a stricter
  `^func Test[A-Z]` would contradict the table above.

**The 1.23.12 ladder's third rule is falsified at 1.24.13 and is not carried forward.** That rule
was *"exists in the corpus as a converted package (a production `.csproj` under `src/core`)"*. Three
**banked** rows are test-only assemblies with no production `.csproj` at all —
`crypto/internal/fips140test`, `go/ast/internal/tests` and `internal/coverage/test` — so applying it
here would subtract rows that have already validated. Membership is a property of GOROOT under the
corpus's own axis and tags, and of nothing in `src/core`.

The population was derived **twice, independently**, and the two sets are equal at 230: once by the
`go list` ladder above, and once by a filesystem walk that re-implements Go's build constraints
(filename `_GOOS`/`_GOARCH` suffixes plus `//go:build` evaluation) over each package directory —
sharing only the list of directories, never the selection.

Both closing identities hold on the enumeration:

- `216 banked + 8 candidates + 6 exclusion rows = 230`
- `212 dispatched + 18 unscheduled = 230` — and the second is the one that found something. The H10
  dispatch map's own axis reads **226**, which is *banked-at-seat plus costed*: a package that is
  neither banked nor carries a measured cost is not missing from that number, it is **invisible to
  it**. Two live members sat in that blind spot — `net/http/pprof` and `runtime/pprof`, in the
  declared population, in no shard's plan, and so never run at 1.24.13 on that map. The generator
  now refuses rather than closing against itself.

**The 8 candidates**, each a population member with no banked row today:

| Candidate | Where it stands |
|:--|:--|
| `embed/internal/embedtest` | Read at pass 2; **lands in batch 7**. A test-only package — the 1.23.12 ladder's production-`.csproj` rule is what had kept it out, and that rule is retired above. |
| `internal/runtime/maps` | Read at pass 2 on the pointer-model and Swiss-map work; **lands in batch 7**. |
| `crypto/sha3` | Converted test sources compile at the version tip; **lands in batch 7**. |
| `runtime` | Lane-owned, the largest surface on the axis. The converted host reaches most of the suite and the frontier is a named stub, not a wall. |
| `internal/synctest` | New at 1.24; costed and dispatched, unbanked, no ruling against it. |
| `reflect` | Lane-owned. The managed-map seat is the open work. |
| `net/http/pprof` | Measured, unbanked, **four real divergences** — see the re-measurement recorded above, and the 2026-09-07 ruling that `TestDeltaProfile` is not a `platform-skip`. One of the two the dispatch map could not see. |
| `runtime/pprof` | Measured and not bankable as it stands: the capability frontier, with rows that are structurally undisclosable. The other of the two the dispatch map could not see. |

None of the eight is excluded; every one of them is inside the implementable 224, which is why the
two percentages above differ by the six ledger rows and nothing else.

Amended 2026-10-01: `runtime` and `runtime/pprof` banked at TRAIN K on 2026-10-01, the last two of
these eight to bank;
[The 230 at the H10 close](#the-230-at-the-h10-close-go12413-2026-09-23) records the other six.
END OF FORMER SUBSECTIONS. -->

<!-- The excluded-packages table's Rooting cells linked this BOARD ruling until 2026-10-26 (owner ruling OQ-1);
     the reference definition is kept here:
[exclusion-ruling]: phase4/BOARD-next-validation-candidates.md#ruling-owner-2026-08-25--the-campaigns-terminal-denominator-is-the-implementable-test-set-with-the-excluded-packages-fully-disclosed-each-with-its-why
-->

<!-- The ledger table above deliberately does NOT link its package names as [`pkg`](url): that shape
     is what src/_roster.ps1 parses a ROSTER row by, and an excluded package is not a roster row.
     Keep the first cell a plain code span so the two tables can never be confused by the parser
     (check-roster-format.ps1 also asserts a four-column shape on anything that does parse as one). -->

[^codegen-liveness]: A by-value struct argument wider than a machine word is passed by hidden
    reference, so the caller's temp is address-exposed and therefore untracked by liveness analysis.

<!-- {% endraw %} -->
