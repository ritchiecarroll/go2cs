# DRAFT — the go.* 1.26.11.2 release notes

<!-- DRAFT for owner and COORD review, started 2026-11-20 by P4 (COORD 08:02Z) from master 2d6cf69fd6, on the .3 and .4
     precedent (docs/DRAFT-news-1-26-10-3.md, then docs/DRAFT-news-1-26-10-4.md, which moved into docs/NEWS.md at the
     1.26.11.1 release, 0da8ce11c4). Nothing here is published. The release this draft is for is the next one after
     1.26.11.1 (the .5 work); its version number and date are set at release.
     The two new diagnostic codes (the shape witness's and the deferred-marker refusal's) are not spelled here: the
     registry guard (repoguard TestGo2csDiagnosticCodeRegistry) refuses a code on a user page before the code is
     registered, so each is named at release, read from docs/DiagnosticCodes.md once its seat has landed.
     How to prune: every bullet opens with a status mark. LANDED <sha> is on master; QUEUED <branch> <tip> is a seat
     waiting for a batch, read from that seat's own READY post. At release, drop every bullet still QUEUED, remove the
     marks, and merge what is left into the entry's prose (GoCorpusMigration.md, the release ritual, item 1). The seats
     LANDED on master since the 1.26.11.1 release commit 5dd5cafd5b are all documentation (batches 318 and 319 and the
     owner's "Did AI write this?" page). Each bullet names its source in an HTML comment beside it. -->

<!-- 2026-11-23 .5 docs pass (P1, UX-2), re-derived at master 97cca467a2 from
     `git log --first-parent nuget-1.26.11.1..97cca467a2` (batches 318-325 and trains 1-7). Every bullet below is
     LANDED; the marks name the first-parent merge on master (or the direct commit), and each source comment names the
     merged branch tip it was read from. No bullet is QUEUED: every seat the 2026-11-20 draft marked QUEUED has landed
     (trains 1, 2 and 4). The header's note on the two new codes is superseded: both are registered at 97cca467a2
     (GO2CS2013, the shape witness's; GO2CS2014, the deferred-marker refusal's) and are named below, as is every other
     code this draft spells (GO2CS0014-0018, 0020, 0021, 2005, 2015), each read from DiagnosticCodes.md at
     97cca467a2. Not here, as internal: CI and workflow changes, test-only and record-only merges, the BOARD and
     runbook amendments, the compat-suppression cleanup (batch 325), the CNR host guard (batch 324), the M:N design and
     probe rows that change no shipped behavior (train 7's N5 design), and the union fixes of each train. A change made
     and cured inside this cycle has no bullet (train 3's M:N twin-in-method-set regression, cured by g-twin-methodset).
     GoBreakFloor is still 1.26.11.1 at 97cca467a2 (src/core/golib/buildTransitive/go.lib.targets), so no binary break
     is announced on master; the planned variadic<T> break (wall E) has not landed.
     HELD for release day, on the .2 and .4 precedent (e665f4ea51, 3f0edb682a): the entry and the README block stay in
     this draft until the release-controls commit moves them into docs/NEWS.md and docs/README.md on release day (both
     precedents kept the held entry off master's NEWS.md until then: .2 on a branch held unmerged, .4 excluded from
     batch 316 and merged at 86e387d2e4 just before the tag). The proposed README block is at the end of this file. -->

<!-- 2026-11-26 (P4, COORD 2026-11-26 09:19Z, owner OK): renamed from docs/DRAFT-news-next.md, re-derived at master
     d6805be2e8 from `git log --first-parent 97cca467a2..d6805be2e8` (trains 8-14). The release is 1.26.11.2: the
     break floor is 1.26.11.2 since train 10 (cb6def82a2, src/core/golib/buildTransitive/go.lib.targets), so this
     release DOES announce a binary break (the 11-23 note above, "no binary break is announced on master", is
     superseded: D's delegates at train 10, wall E's variadic<T> at train 11, fcgi's Δrecord holder at train 12).
     Marks, three kinds now: LANDED <first-parent merge> is on master; QUEUED <branch> <tip> is seated in a train not
     yet landed (train 15, in its battery since 2026-11-26 05:56Z) or waits for one; PENDING <branch> is not seated yet
     and may miss the release. At release, drop every bullet still QUEUED or PENDING, remove the marks, and write the
     entry's prose (GoCorpusMigration.md, the release ritual, item 1). The title is the owner's pick at release, as
     for 1.26.11.1; the headline is the M:N async twins, PENDING on G's rows.
     Style (owner, 2026-11-26): NEWS.md is hard-wrapped, the GitHub release body a separate unwrapped copy; present
     tense, for visitors; no exact figures in durable text; the platform a claim was measured on is named; nicknames
     only. The bullets kept from the 11-23 pass carry some figures (counts in the D bullet and elsewhere); the
     release-day prose drops them.
     Train 15 landed 2026-11-26 (master 51f4d4b37a): its QUEUED marks are now LANDED with their first-parent merges;
     cgo S4 left it and is PENDING for train 16.
     Train 16 landed 2026-11-26 (master 7d8af59808): the Go attribution bullet is LANDED; cgo S4 and S6, the darwin
     bullets and the M:N headline stay PENDING. -->

<!-- 2026-11-28 (P4): merged master ca3af91e62 (train 19) and re-derived from
     `git log --first-parent 7d8af59808..ca3af91e62` (trains 17, 18 and 19).
     Flipped to LANDED: cgo S4 and S6 (train 18), darwin/arm64 (train 17, its packaging train 19) and the darwin
     syscall bracket (train 17). The D6 bullet that master's docs/DRAFT-news-next.md gained in train 19 is carried
     into the darwin/arm64 bullet and one Upgrading line.
     New bullets: operand order, the unexported-promotion refusal (GO2CS2016, registered at ca3af91e62), converted-code
     warnings, cgo's own C sources (GO2CS2017, registered), the Windows library search under cgo, three fixes (typed
     multi-variable declarations, func-valued result tuples, the foreign-embed adapter), three M:N sentences, and two
     bullets for first runs by hand (test hosts, deploy-core roots). Four of the merges those two cite are train 16's
     (7d8af59808, a70ec23ac6, 3eeac4987d, 04f29bcb20): the train 16 pass flipped one mark and gave them no bullet.
     One PENDING bullet and one PENDING Upgrading line are new: the Native AOT folding default
     (claude/i9-aot-fold-default), asked for by P3's read of that seat (COORD inbox 20261128T234629Z-P3.md).
     Not here, as internal or cured inside this cycle: CI and workflow changes (the zig pins, the osx-arm64 legs'
     binding, the flavour probe), test-only and record-only merges (D4's cpu reading, the go.lib NOTICE smoke arm, the
     proof pages' host-fatal wording, the cgo mirrors log, test hygiene and its nil-pointer fix to this cycle's own
     Pinner door), the converter's cache reset between roots, the master drift regen, the Go Test Explorer setting,
     M:N row 19's movability rules, the enterSyscall rollback and F1's ReenterManaged fix (both cure code this cycle
     added), and each train's union fixes. Still PENDING: the M:N headline, on G's rows. -->

<!-- 2026-11-29 (P4): merged master f015f9e960 (train 20) and re-derived from
     `git log --first-parent ca3af91e62..f015f9e960`.
     Flipped to LANDED: the Native AOT folding default and its Upgrading line (3d7aa8fbf1).
     Carried from master's docs/DRAFT-news-next.md, which P2 gave two bullets in train 20 (the named-number
     conversion and `@new<T>()`): each is one Upgrading line here, and the first also has a Fixes line.
     New bullets: callbacks from C under cgo (Phase 5), arrays and slices of C structs under cgo, `syscall` on
     Windows (the call trampoline, `NewCallback` under Native AOT and its argument counts), and four fixes (the
     shadow rename in assignment targets, constants beside a type parameter, a named-number conversion through a
     type parameter, a reused WaitGroup). Sentences added to bullets already here: trim warnings, the slice append
     fast path, and the cgo pack's five platforms (it replaces "Packing a cgo package for every platform is still to
     come", written at train 7; Limitations.md has described the pack since train 8's docs pass, 7c0bd79461).
     Not here, as internal: test-only and record-only merges (pin cost, the cpu overlay under GOMODCACHE, the cgo
     security rows' temp directory, the cgo e2e deadline, the arm64 char tests and cgo probe, the perf goldens and
     infra, the stack probe, the proof pages, D7's osx-arm64 re-bank, which moves no cell), reflect's retired
     disclosure (the roster's counts carry it), and the two union fixes.
     Still PENDING: the M:N headline (G's rows), the twin size disclosure, and the range-over-func bullet with its
     Upgrading line (claude/p4-rangefunc-direct, target train 21). -->

<!-- 2026-11-30 (P4): merged master 4e3850f0b8 (train 21) and re-derived from
     `git log --first-parent f015f9e960..4e3850f0b8`.
     Flipped to LANDED: the range-over-func bullet and its Upgrading line (fb2526882a, stages 1 and 2; 356c633636,
     stage 3), with one sentence added for stage 3's jumps out of the body.
     Carried from master's docs/DRAFT-news-next.md, which P2 gave two QUEUED bullets in train 21: both are Fixes lines
     here, LANDED (71d314e93c, f74324baa4). Git reads master's file as a rename of this one, so the merge reported
     a modify/delete conflict on it; master's file is removed here as before and its two bullets carried by hand.
     New bullets, all Fixes: a generic struct embedding an interface (F4), a generic pointer adapter at several type
     arguments, an untyped constant into a named float (F5), `f(nil...)`, a labeled select's break, and a terminating
     nested select. Sentences added to bullets already here: cgo's undefined-name refusal at the side link, an export
     taking a pointer to a pointer to a C struct, door B's reads through an element pointer, and the keyed
     deferred-registration run under the start-up sentence.
     Not here, as internal: G's M:N row 16 record (docs only), the C numeric to another package's numeric record
     (the emitted cast is unchanged), and the two union fixes. Still PENDING: the M:N headline (G's rows), the twin
     size disclosure (with row 17, train 22) and the Native AOT debug-symbols default (claude/i9-aot-nopdb-default). -->

---

## November XX, 2026 — TITLE PICKED AT RELEASE

<!-- Proposed title (P4, 2026-11-26), for the owner's pick: "Goroutines on a shared pool of threads, Go's variadic
     slices, and cgo with tests". The 1.26.11.1 title is kept here for reference: "Code that reads closer to Go, cgo
     packages in a module, and tests that use testify". -->

<!-- Written ahead and HELD for release day (the .2 and .4 precedent, e665f4ea51 and 3f0edb682a): "November XX" (the
     month too) and "X.X.X.X" are placeholders, set as the last change before the release tag, here, in the README
     block's first line and in its link anchor (GoCorpusMigration.md, the release ritual, item 1). -->

**NuGet 1.26.11.2.** go2cs converts Go source code into C# that a Go developer can read, and runs it on .NET
with Go's behavior: slices, maps, channels, goroutines, `defer` and interfaces work as they do in Go, and the
converted Go standard library is published as NuGet packages. **[PENDING: G's M:N rows]** In this release,
goroutines can run on a small pool of threads, as Go runs them, in a converted program built with async twins.
A spread call `f(s...)` hands the callee the caller's slice, as in Go, and the converted C# reads closer to the Go it
came from: an array literal is `array<nint>([1, 2, 3])`, package `main` keeps its methods beside its functions, and a
stack trace names each function as Go does. `go2cs -cgo` converts a package that calls C together with its tests,
and more of Go's own test suites match their Go results.
<!-- 2026-11-23 (P1): the lead summarizes the bullets below; each claim carries its source there. -->
<!-- 2026-11-26 (P4): the M:N sentence is the headline COORD named, PENDING on G's rows (the .5 plan, COORD ruling
     2026-11-23); drop it at release if they miss. The variadic and -cgo -tests sentences: their bullets below.
     Owner steer 2026-11-26 (COORD 11:36Z): the release is the first of a wider announcement, so the lead is written
     for a first-time reader (what go2cs does, then what this release adds), and every upgrade note, break and warning
     is in one short section near the bottom, *Upgrading from an earlier release*; nothing about upgrading goes in the
     lead or the headline sections. The 11-23 lead's "go.* packages included" (the twin opt-in) and its rebuild
     sentence are dropped here for that reason. -->

**What changed.**

- **[LANDED 58124df9a9]** **A spread call passes the caller's slice, as in Go.** In `f(s...)` the callee now works on
  the caller's slice itself, so its writes, and a slice it returns, share the caller's array; before, it worked on a
  copy, and the caller missed its writes (a lost write in modernc.org/sqlite's row scan). See
  [Slices and arrays](ConversionStrategies.md#slices-and-arrays).
- **[LANDED 07483fc78a, 098b83f9a1, 027073dd1f]** **Converted C# reads closer to Go.** An array literal is
  `array<nint>([1, 2, 3])`; a method of a type in package `main` is a member of the package class beside its
  functions, as the Go file reads; and a library method's body is written in the package class as Go wrote it, with a
  one-line forwarder keeping its name on the type.
- **[QUEUED claude/p5-defer-layout (tip in its READY post)]** **A function with a `defer` reads like the Go
  function.** Its body stands at Go's indentation: the frame that runs the deferred calls opens on the signature line
  and closes on one line at the end, where the body sat one level deeper inside it. A `defer` that runs in the
  function's `finally` keeps its Go text as a comment where Go wrote it: `defer c.mu.Unlock()` becomes
  `/* defer c.mu.Unlock() */ ᒐd1 = true;`. Deferred calls, `panic` and `recover` run as before, and C# compiled
  against an earlier release, or written by hand against golib's frame, keeps building.
  <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T075457Z (owner: "Yes, in .5"), the last seat of train 22, cut by P5
       as claude/p5-defer-layout from claude/c2-defer-layout 9b71ea5834 (C2, 11-13): 806c8f829f "defer frame opens on
       the signature line and closes on one line (option 4 layout)"; d30a04a48d "frame-local defer tail (GoFrame.Is /
       GoFrame.Capture())", the statics kept for hand-written frames and shipped packages (COORD to P5 075427Z: keep
       GoFrame.IsPanic/Capture(panic) public); 9034ed9a47 "a lowered defer's flag line carries the Go defer as a
       leading comment". The tail is not described here: it is the frame's own machinery and the scenarios
       GoFrameTailTests runs give Go's answer under both tails. Docs pages are P6's; read this bullet against them
       and against P5's emission before the train lands. Drop it if the seat misses train 22. -->
- **[LANDED 0f93005fbd, 11f0a5dde1]** **A Go method on a named slice, array, channel, map, number, string or pointer type
  runs when Go code calls it**, even where its name matches a member of the C# wrapper type (`Length`, `Capacity`,
  `Make` and others). Before, the wrapper's own member could run instead, silently when the call fit its parameters.
- **[LANDED e25362aedc, 528c057cfa, c7cba87148]** **Go names that collide with go2cs's own convert or stop by name.** A
  `Δ` name converts and keeps its Go name in reflection, encoding and `fmt` output; an identifier spelled with a
  letter go2cs reserves for generated names stops the package with error `GO2CS2015`, which names it; and a Go type
  named `record` converts, spelled `Δrecord`.
<!-- 2026-11-26 (P4, owner steer via COORD 11:36Z): these four bullets give a first-time reader the features that the
     11-23 pass described only under Upgrading; the hand-written-C# consequences are in *Upgrading from an earlier
     release* at the bottom. Sources: the same merges, cited in that section's kept 11-23 text. -->
- **[LANDED 6ac2b1d71f]** **A statement's calls run before its other operands are read, as Go's compiler orders
  them.** In `x := pick(g, bump())`, where `bump` changes `g`, Go passes `pick` the new `g`, and C# reads operands
  left to right and would pass the old one. go2cs now moves a statement's calls ahead of it where a call can change
  something an earlier operand reads, so the converted statement reads what Go reads. A few forms keep C#'s order,
  among them a `case` expression and a package-level variable's initializer
  ([Known issues](KnownIssues.md#operand-order-limits)).
  <!-- 2026-11-28 (P4): train 17, merge 6ac2b1d71f (claude/p4-operand-order e3983a2d81). The text: KnownIssues.md
       "In a few statement forms, a variable read beside a call can see its value from before the call", and
       ConversionStrategies-Reference/multi-assignment.md, "A call runs before the plain operands of its statement".
       Design: docs/DESIGN-operand-order.md. -->
- **[QUEUED claude/c1-oq1-internal-marking (tip in its READY post)]** **C# that names a Go `internal` or vendored
  package's type gets a warning.** Go lets only code under a package's own root import an `internal` or `vendor`
  package, and Go changes those packages without notice. A converted one stays public to .NET, so hand-written C#
  that names one of its types from outside that root now gets warning `GO2CS-0022`, which names the package and its
  root. A value of an internal type that a public function returns is fine, and converted Go code is never
  checked. Set `GoInternalPackageWarning` to `false` to turn it off
  ([Consuming converted Go from C#](ConsumingGoFromCSharp.md#good-to-know), [Diagnostic codes](DiagnosticCodes.md)).
  <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T120148Z (owner on OQ1 in .5: "Yes, if green", COORD to C1
       20261130T081213Z). C1's SEAT READY COORD 20261130T115725Z, claude/c1-oq1-internal-marking 0f8ab0a531 on
       4e3850f0b8: [assembly: GoInternalRoot(...)] and a hidden package class in 226 standard-library package_info.cs
       files, the warning from go2cs-gen (hand-written files of a converted project) and from go.lib's analyzer (a
       C# project that references converted packages), 0 in go2cs's own builds on three platforms. The text:
       DiagnosticCodes.md's GO2CS-0022 row, ConsumingGoFromCSharp.md "Good to know", PublicSurface.md tier 3. The
       design: docs/phase4/DESIGN-internal-package-marking.md. Its release-smoke green leg was pending at READY.
       Drop this bullet and its Upgrading line if the seat misses train 22 (then it moves after .5). The code is
       spelled with a hyphen here and in the Upgrading line because repoguard's TestGo2csDiagnosticCodeRegistry reads
       this page and the code is registered only on C1's branch: write it whole (no hyphen) at the landing pass. -->

- **[LANDED 5cd4536a09]** **A generic under a method-set constraint that is not
  self-referential now converts within its own package.** On every converted platform, a generic function or type
  whose constraint lists methods, and whose signature puts the type parameter where go2cs's constraint proxy cannot
  carry it (a generic named type, or the type parameter in a result, a map, a channel or a pointer), takes a shape
  witness: the type parameter stays the Go type, and its method calls go through a witness type that
  `package_info.cs` declares. Before, go2cs refused these with `GO2CS2005`. A site the witness cannot place yet, such
  as a constraint or type argument from another package, is refused with `GO2CS2013`, which names the site. See
  [Diagnostic codes](DiagnosticCodes.md).
  <!-- R shape-witness stage 1, READY 2026-11-19 11:53Z at 202d0ee3ad (inbox/COORD/20261119T115335Z-R.md), P3's
       review fixes at 529de5fc92, tip 5a4655646b (20261119T201550Z-R.md, run 8 20261119T224840Z-R.md). Stage 1 is
       same-package constraints only; %T and stack traces naming a carrier are stage 3. Design:
       docs/phase4/DESIGN-constraint-proxy-nonself.md section 12. Footprint in the standard library: one package, on
       all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 5cd4536a09 (claude/r-shape-witness-on-p5 68a7818821, the stage-1 seat
       rebased on the GODEBUG adapter). "a new error code" became GO2CS2013, registered at 97cca467a2. -->
- **[LANDED f4f933aac7]** **The converter stops where it would have left a marker in
  its output.** Some names are known only after a package's records are final, so the converter writes a marker and
  rewrites it afterwards. When that pass cannot finish a file, go2cs now stops with error `GO2CS2014`, which names the
  file and line, where it warned and left a marker that does not compile. This applies on every converted platform.
  See [Diagnostic codes](DiagnosticCodes.md).
  <!-- P5 godebug adapter seat, READY 2026-11-19 12:37Z at 95d7d7b04f (inbox/COORD/20261119T123751Z-P5.md),
       renumbered at cbc0aa3cc8 (20261119T185441Z-P5.md). The one corpus file it moves:
       internal/godebug/godebug.cs.auto, the same line on all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge f4f933aac7 (claude/p5-dot5-godebug-adapter cbc0aa3cc8). "a new error
       code" became GO2CS2014. Dropped as internal (a review copy, not shipped code): "A package written entirely by
       hand now has the markers in its review copies (`.cs.auto`) rewritten too." -->
- **[LANDED 4a56f17a3a]** **A conversion that would call the wrong unexported method stops by name.** Go names an
  unexported method by its package, so a type that embeds another package's struct can hold that package's `m` and
  an `m` of its own. Where such a value is converted to an interface of that package that declares `m`, and the type
  declares its own `m` or `m` returns a value, go2cs stops with error `GO2CS2016`; before, the converted program
  called the wrong method or failed to build. Passing the embedded value itself converts. The marker methods of
  generated gRPC code, which return nothing, convert as before
  ([Known issues](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
  <!-- 2026-11-28 (P4): train 18, merge 4a56f17a3a (claude/p4-unexported-promotion-refusal 840dce875b2). The text:
       the KnownIssues.md entry and DiagnosticCodes.md's GO2CS2016 row. The full fix is planned for a later release. -->
- **[LANDED f8b40575c3]** **Converted code compiles with fewer C# warnings.** A blank name in a package-level
  multi-value declaration no longer leaves a field nothing reads (CS0649), a constant too wide for 32 bits is written
  `unchecked` where the compiler asks for it (CS8778), and an interface method that an embedded interface also
  declares is marked `new` (CS0108).
  **[LANDED eb88fc75e0, 067cccd25e, b297ccaa5e]** A converted program's build reports fewer trim warnings too: a
  type assertion to a func type (IL2026, IL2111), a conversion into a named numeric type through a type parameter,
  and `new(T)` (both IL2091) no longer raise them.
  <!-- 2026-11-28 (P4): train 19, merge f8b40575c3 (claude/p4-emit-warnings 834dd5ca041), from the owner's go2cs.slnx
       warnings table. The standard library's footprint is one source file and its package's position map, the same
       on each target. -->
  <!-- 2026-11-29 (P4): train 20, merges eb88fc75e0 (claude/p2-func-assert-trim 7c35f62e95: golib's `_ᶠ`, a func-type
       assertion whose type argument carries no trim annotation, 678234262d), 067cccd25e (claude/p2-numeric-caster
       4637cb9730: fd570b0c9c, no reflection in the named numeric conversions) and b297ccaa5e (claude/p2-new-zero
       1de4c1d6ca: 6c5fa328ec, new(T) builds its zero without Activator). Each commit message names the codes. One
       IL2091 class is still open: a type assertion to a type parameter (the BOARD row of 874dfcb30e). -->
- **[LANDED 4029e7f3d4, 027073dd1f]** **Stack traces and `runtime.FuncForPC` name functions as Go does.** Every
  function literal now carries its Go name in a `[GoFunc]` attribute (`[GoFunc("main.func1")] () => …`, and
  `(*runner).fork.func1` for one inside a method), and a frame of a method body is named as Go names the method. A
  stack trace, a panic's trace and `runtime.FuncForPC` print those names, on every converted platform.
  <!-- 2026-11-23 (P1): train 6, merge 4029e7f3d4 (claude/c1-literal-names-t6 6d33e12c75): golib GoFuncAttribute
       832b50c1e8, the converter aaf504e10b ("every function literal carries GoFunc"), runtime e67d2eac5c ("a literal's
       frame is named from its GoFunc attribute first"), behavioral LiteralFrameNames be4a4eae9c (red first); the corpus
       regen 561f10a45b (560 files on four targets). Method frames: train 4, merge 027073dd1f (c1-glyph-methods), runtime
       82b890a1b1 ("a function literal in a method is named under the method's receiver, as Go names it") and
       GlyphLibraryFrameNames f4175e4135. Samples: ConversionStrategies.md (GetPrintLn.func1) and
       defer-panic-recover.md ((*runner).fork.func1). -->
- **[LANDED a61eec7463]** **`%p` prints the number `unsafe.Pointer(p)` carries.** `fmt`'s `%p`, `reflect.Value`'s
  `Pointer` and `UnsafePointer`, and the order `fmt` prints a map with pointer keys in, now read the same number as
  `unsafe.Pointer(p)`, so `fmt.Sprintf("%p", p) == fmt.Sprintf("%v", unsafe.Pointer(p))` holds as in Go. A pointer to
  storage that holds no references reports its pinned address, and the pin lasts as long as the pointer's box. A
  number read from `reflect.Value.UnsafeAddr` and turned back into a pointer, including through the field's
  underlying type, now names the field, where its first dereference panicked.
  <!-- 2026-11-23 (P1): train 6, merge a61eec7463 (claude/h-pfmt-identity 8426a92c29), COORD's %p ruling 2026-11-22,
       option A (1721a77ac4). The text: ConversionStrategies-Reference/pointers.md, the order-token paragraph and the
       convert-back paragraph (gojq's code tests); docs/phase4/DATA-pfmt-identity-2026-11-22.md. -->
- **[LANDED 8de0f7ece2, f74b4d7385, 640d45c9eb]** **`go2cs -cgo` combines with `-recurse`.** A module's cgo packages
  convert with the module; under `-recurse=nuget -cgo` they reference the `go.*` packages, for the machine's own
  operating system and architecture. A cgo package whose C use go2cs refuses is skipped by name and the rest of the
  module converts (a single-package `-cgo` run still stops). A `-cgo` conversion can also target another operating
  system or architecture with `-platforms` when `CC` names that target's C compiler (for example
  `zig cc -target <triple>`). Such a module uses the standard library converted without cgo, so `net` resolves host
  names with Go's own resolver and `os/user` reads the user database files; a package that imports `runtime/cgo` or
  `plugin` is refused by name. **[LANDED 9a48dbc8cb]** A module with a cgo package packs as one package for each of
  `win-x64`, `linux-x64`, `osx-x64`, `linux-arm64` and `osx-arm64`, each with its own C binding. See
  [Limitations](Limitations.md#cgo).
  <!-- 2026-11-29 (P4): the pack sentence is Limitations.md's, cgo, "One target", at f015f9e960; osx-arm64 joined in
       train 20, merge 9a48dbc8cb (claude/p5-cgo-osx-arm64 d7d300c3c9). It replaces "Packing a cgo package for every
       platform is still to come" (the 11-23 pass, read at train 7). -->
  <!-- 2026-11-23 (P1): train 3, merges 8de0f7ece2 (claude/c2-cgo-nuget-pack ef5c439ee1: -cgo with -recurse 32c6b517e5;
       another target with CC 07378119f9 and 3fe912eafd; runtime/cgo and plugin 4e98cf5fab), f74b4d7385
       (claude/c2-cgo-route-skip 1207fc9db1: a route refusal skips its package, 2b4e84400e) and 640d45c9eb (re-seat
       78e369a4a9: no C compiler, no target check). The text: Limitations.md "One target", DotnetTool.md (the
       `-recurse=nuget -cgo` paragraph) and CommandLine.md's `-cgo` row. -->
- **[LANDED 1f2a9afdfc, 5f2f2d0aa3]** **More of C's memory reads as Go's under `-cgo`.** A pointer field of a C struct
  (`l.next`) is read and written at its Go offset in C memory, and `*pp` and `*pp = v`, where `pp` is a `**C.T`, load
  and store the C pointer itself.
  <!-- 2026-11-23 (P1): train 4, merge 1f2a9afdfc (claude/h-cgo-sb2a ad632f3c2b: [GoCgoStruct] afdfa55880, the golib
       read and write 8352e4c998, go2cs-gen's properties 0b223db1a0; three of the four cgo phase 3 layout pins
       retired); train 6, merge 5f2f2d0aa3 (claude/h-cgo-1c 487a168cb1: the **C.T load and store 68220bfa6f).
       docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9 and 18.11. -->
- **[LANDED ca855400f3, d229e5d09f]** **C global variables, and checked returns, under `-cgo`.** `C.x` reads and
  writes a C global variable and `&C.x` takes its address. A C function's return value is checked against the route
  its type takes, and a word C writes back through an argument is mirrored into the Go value.
  <!-- 2026-11-26 (P4): train 12, merges ca855400f3 (claude/p2-cgo-cvars d59d7ebe84, cgo item 3) and d229e5d09f
       (claude/p6-cgo-returns 3999e3d8c4, cgo items 1 and 2: return-route checks and the argv word mirror). Train 11
       cb868cba55 (claude/h-cgo-1b-r8, the pinned class S-B2b) is internal and not listed. The wording of the second
       sentence is to be read against PLAN-cgo-interop.md at release. -->
- **[LANDED ee5f90adc4, 6e69ce74ac]** **`-cgo` combines with `-tests`.** A cgo package's Go tests convert and run with
  its cgo code, so its suite is compared against Go's. `-cgo-removals-dry-run` lists the cgo-off files such a
  conversion would remove, and removes none. A C struct reached through a Go pointer is read and written in place,
  and a second, larger view of the same memory is refused ([Command line](CommandLine.md#option-cgo-removals-dry-run)).
  <!-- 2026-11-26 (P4): train 14, merges ee5f90adc4 (claude/h-cgo-res-ptr-r6 32d3a5436a: cgo 3.4 seats 4a/4c and the
       struct image door) and 6e69ce74ac (claude/h-cgo-res-ptr-r7 3471d8820e: the larger second view refused,
       same-root sharing). -->
- **[LANDED bddb992e0c]** **Go memory handed to C as `void *` under `-cgo`.** A number made from Go
  memory and passed to a `void *`, `uintptr_t` or `intptr_t` parameter crosses back to the memory it came from. That
  memory is held still for the call when it holds no Go pointers. A number one past its end, the end of a begin/end
  pair, may be compared in C and not read or written through ([Limitations](Limitations.md#cgo)).
  <!-- 2026-11-26 (P4): was QUEUED for train 15 (assembled 092e546f26); train 15 was re-assembled without it at
       05a60b597d (COORD FLEET 13:29Z), and S4 moves to train 16 with S6. Drop the bullet if it misses the release. -->
  <!-- 2026-11-28 (P4): train 18, merge bddb992e0c (claude/h-cgo-s6-r12 8707e4d459, the S4 cure and S6 together).
       The two added sentences: Limitations.md, cgo, "a number made from a Go pointer"
       (docs/phase4/DESIGN-cgo-phase3-marshaling.md 20.8 and 20.10). The first sentence's parameter list is the
       2026-11-26 text, to be read against that section at release. -->
- **[LANDED bddb992e0c]** **`runtime.Pinner` under `-cgo`.** C may keep a Go pointer past the call when a
  `runtime.Pinner` pins the memory, as cgo requires: the pin holds the value and every array inside it still until
  `Unpin`. A pinned value whose Go layout is not its C layout, such as a struct that holds an array, is refused by
  name. Pin the whole value: pinning one element of an array does not pin the struct around it
  ([Limitations](Limitations.md#cgo)).
  <!-- 2026-11-26 (P4): cgo S6, tip 0256e76fb6, not in a train at d6805be2e8. Drop the bullet if it misses. -->
  <!-- 2026-11-28 (P4): train 18, merge bddb992e0c. Rewritten from Limitations.md, cgo, "C may keep a Go pointer past
       the call" (DESIGN-cgo-phase3-marshaling.md 21, 21.7 and 21.9). -->
- **[LANDED 299d32d798, ca3af91e62]** **A cgo package's own C code is compiled under `-cgo`.** A function or variable
  that the cgo preamble defines, or that a C or assembly file of the package defines, is compiled into a side
  library beside the bindings and called there; before, only C that a shared library defines converted. A package
  that names `#cgo pkg-config` does not take this route yet. A name that a C++, Objective-C, Fortran or `.syso` file
  of the package could define is refused by name. A file of the package's own that nothing in its Go needs is left
  out and named by warning `GO2CS2017`: a constructor in it runs under Go and not in the converted program
  ([Limitations](Limitations.md#cgo), [Diagnostic codes](DiagnosticCodes.md)). **[LANDED 92d334becb]** A name the
  package's C calls that nothing in the package defines and no library it links exports is refused by name when the
  side library is linked, on every target, and so is a name from a library the package does not name in
  `#cgo LDFLAGS`, which Go's link refuses too.
  <!-- 2026-11-28 (P4): train 19, merges 299d32d798 (claude/h-cgo-p4-sidebuild a479d9b97c, cgo Phase 4: the preamble's
       definitions, the side build, and the #cgo flag checks of cmd/go's security.go) and ca3af91e62
       (claude/h-cgo-p4b-own-sources 4e0e2912c5, Phase 4b: the package's own C and assembly files). The text:
       Limitations.md, cgo, "What is refused, by name", the `#define` item, and DiagnosticCodes.md's GO2CS2017 row.
       Designs: docs/phase4/DESIGN-cgo-phase4-sidebuild.md and DESIGN-cgo-phase4b-own-sources.md. -->
  <!-- 2026-11-30 (P4): train 21, merge 92d334becb (claude/h-cgo-zdefs 29479decd6: ea4b1c2433 "the side link refuses
       an undefined name on every target, naming it (-Wl,-z,defs on linux)"). The text: Limitations.md, cgo, the
       sentence "A name the package's own C calls that nothing in the package defines …" at master 4e3850f0b8, which
       also names the two cases it covers (another package's C, a Go `//export` called by its C name). -->
- **[LANDED 412d698677]** **C can call back into Go under `-cgo`.** A Go function marked `//export`, whose address
  Go hands to C, is called back by C during the Go call into C, on that call's thread, and runs as Go runs it. A
  panic in the callback reaches the Go code that called C, where `recover()` stops it; C first gets the result's
  zero value and runs on to the end of its call. An export that C calls on a thread of its own ends the program by
  name. An export that C calls by its name, one that is a method, and one whose parameters or result are not C
  scalars or pointers are refused by name ([Limitations](Limitations.md#cgo)). **[LANDED f5862b0ac1]** An export
  may also take a pointer to a pointer to a C struct, as go-sqlite3's callbacks take `argv`; one that takes a pointer
  to a pointer to a C scalar (`char **argv`) is refused by name.
  <!-- 2026-11-29 (P4): train 20, merge 412d698677 (claude/h-cgo-p5-same-thread 61e25054c8, cgo Phase 5: ea19953696
       "an //export gets an [UnmanagedCallersOnly] thunk (E1), and C.f, f an export, its address (E2)"). The text:
       Limitations.md, cgo, "What is refused, by name", the `//export` item and the "C function used as a value"
       item, at f015f9e960. Design: docs/phase4/DESIGN-cgo-phase5-same-thread.md. Measured against go run by
       TestCgoPhase5* on cgo-e2e. -->
  <!-- 2026-11-30 (P4): train 21, merge f5862b0ac1 (claude/h-cgo-sqlite-compile e605b82515, "go-sqlite3 converts and
       compiles 0 errors on 4 flavours"; bcf0ab7576 the `**C.struct` export parameter, e605b82515 a direct *argv).
       The text: Limitations.md, cgo, the `//export` item at master 4e3850f0b8. The seat's compile reading is not
       claimed here as a user result: no run of go-sqlite3's converted program is named. Its two converter fixes are
       under Fixes (the terminating nested select) and internal (a C numeric converted to another package's numeric
       records no implicit conversion; the inline cast is unchanged). -->
- **[LANDED 15ae6a7535, 43bc309020, 1eb5b3e0cb]** **Arrays and slices of C structs under `-cgo`.** `C.f(&cols[0])`,
  where `cols` is a Go array or slice of C structs, lets C read and write every struct in the array, as in Go. The
  array is copied into C's layout for the call and each element C changed is copied back, so the call costs the
  array's whole length. A slice of C memory whose element is a C struct with a pointer field (from `unsafe.Slice`)
  reads and writes its elements' fields in C memory. **[LANDED 060c83d3bb]** Through a pointer to such an element
  (`p := &s[i]`), the fields and the whole element read as through the index. A struct with a `void *` member
  converts by pointer, and a C pointer typedef (`typedef const char *T`) converts as a result and as a parameter. The
  forms still refused are named in [Limitations](Limitations.md#cgo).
  <!-- 2026-11-29 (P4): train 20, merges 15ae6a7535 (claude/h-cgo-door1-struct-element 46011cd968, door 1:
       docs/phase4/DESIGN-cgo-struct-array-element.md), 43bc309020 (claude/h-cgo-sqlite-slice 2e511258bc, the
       go-sqlite3 marshalling slice: DESIGN-cgo-sqlite-marshalling.md) and 1eb5b3e0cb (claude/p5-doorb-code
       f490bb5074, door B's reference elements: DESIGN-array-pointer-doors.md 23.8). The text: Limitations.md, cgo,
       "A Go array or slice of C structs costs its whole length on every call", "On the master branch, a slice of C
       memory whose element is a C struct with a pointer field" and the sentence on a `void *` member, at
       f015f9e960. On release day Limitations.md's "On the master branch" opening is the release's to reword. -->
  <!-- 2026-11-30 (P4): train 21, merge 060c83d3bb (claude/p5-doorb-shouldfix1 968e99725b: 7158ae54a2 "a kept-pointer
       read of a marked C struct is a value decode", where an array-free struct emitted a read that refuses over C
       memory). The text: Limitations.md, cgo, "Through a pointer to an element (`p := &s[i]`) the fields and the
       whole element read as through the index", and the refusals it adds (a pointer handed to a function, `(*p).f`,
       a slice of a nested struct's array member) at master 4e3850f0b8. -->
- **[LANDED f72cb41c75]** **On Windows, a converted cgo program does not load a library's dependents from the current
  directory or `PATH`.** A library the cgo bindings name loads from beside the assembly or the application, or from
  the system's own directories, and so does every library it loads in turn. A hand-written `[DllImport]` compiled
  into the same assembly is held to the same places. This is stricter than a Go binary, whose dependents Windows may
  take from the current directory or `PATH`: here a library whose dependent is only there fails to load, and the
  error names the library. Linux and macOS are unchanged.
  <!-- 2026-11-28 (P4): train 19, merge f72cb41c75 (claude/p1-cgo-resolve-dllsearch 4367739e3c, SECURITY): 1343059b1b
       (LoadLibraryExW with the DLL-load-directory and default-directories search flags), 6ee48bf576 (a hand-owned
       import in a cgo assembly), 4367739e3c (a dotted import name; the unowned search follows the runtime's
       directories). The Go contrast and the refusal are the seat's row
       TestCgoResolveHoldsABoundLibrarysDependentsOutOfTheCurrentDirectory (cgo-e2e, win-x64). No user page describes
       this yet: read the wording against the seat at release. -->
- **[LANDED 90e20f2d49, 3d7d5e6ec0]** **A pointer word stored through `*unsafe.Pointer` or into a func variable is
  kept.** `*p` and `*p = v`, where `p` is a `*unsafe.Pointer` that names a word of C memory or of Go memory rebuilt
  from a number, read and write that word. Storing a func value's word into a func variable through `unsafe.Pointer`
  now sets the func, where the write was lost. A word that is not a func value's word, or that names a closure
  nothing else holds, panics by name ([Limitations](Limitations.md)).
  <!-- 2026-11-23 (P1): train 1, merge 90e20f2d49 (claude/h-cgo-32 c41bb9d3a1: the word doors df230c8d43; nil-holding
       managed slots a40cceb435 and d02c2dda3b); train 5, merge 3d7d5e6ec0 (claude/h-tc13-funcword 4dac8b5fc6: the
       func-word lost write, w4). The text: ConversionStrategies-Reference/pointers.md "The pointer WORD through a
       `*unsafe.Pointer`" and Limitations.md's two func-word bullets. -->
- **[LANDED 4385f03f0c, 9a55ccbd4f, 23be375b13]** **On Windows x64, a system call passes floating-point values and
  takes up to 42 arguments.** `Proc.Call` and `SyscallN` pass a floating-point argument in its register and return a
  native function's `double` result as `r2`, as Go does, where `r2` was always 0; a C function reached this way,
  such as modernc.org/libc's `strtod`, now returns its value. A call takes Go's limit of 42 arguments, where the
  limit was 18. `syscall.NewCallback` works under Native AOT for a func whose type a call site names, and takes a
  func of 0 to 16 arguments. Under Control Flow Guard, a system call to an address that is not a listed call target
  ends the process, where Go makes the call ([Limitations](Limitations.md)).
  <!-- 2026-11-29 (P4): train 20, merges 4385f03f0c (claude/p1-syscall-stack-block 3545306882, SECURITY: the
       windows/amd64 call trampoline bb1f3e8f5a, its CFG check of Fn and the stack-block check 5117fee87b),
       9a55ccbd4f (claude/p1-syscall-callback-aot 178b3e243e: a5e0868904, closed binders registered from the call
       site) and 23be375b13 (claude/p1-callback-arities b5260c43cb: 62b4e205ca). The before-state:
       docs/phase4/DESIGN-syscall-windows-amd64-trampoline.md ("At master `r2` is always 0", "more than the 18 this
       port's C# call passes", and the strtod case, which is why sqlite-vec read zero vectors on windows). The text:
       Limitations.md's three new items (Control Flow Guard, NewCallback under Native AOT, 0 to 16 arguments) at
       f015f9e960. Design: docs/phase4/DESIGN-newcallback-native-aot.md. -->
- **[LANDED ebbb1c850f, 0f96e28773]** **`GOMAXPROCS`
  follows Go's rule.** `runtime.NumCPU` is the number of CPUs the operating system lets the process run on, and the
  starting `GOMAXPROCS` is the `GOMAXPROCS` environment variable or Go's default for that count, on every converted
  platform; neither reads .NET's `DOTNET_PROCESSOR_COUNT`. `runtime.SetDefaultGOMAXPROCS` now works. On linux, the
  default is lowered to the cgroup's CPU limit, as in Go. While the setting is not custom, it follows a change of the
  process's CPU affinity or CPU limit at run time, as Go 1.25 and later do. A converted test suite's `-parallel`
  defaults to `GOMAXPROCS`.
  <!-- P2 GOMAXPROCS seat, re-gated at d017656199 (inbox/COORD/20261119T090538Z-P2.md and the READYs after it), and
       W-gmp-e, the automatic update, at 55efd75b6e (20261119T140946Z-P2.md, 20261119T152831Z-P2.md). The record:
       docs/ConversionStrategies-Reference/manual-conversions.md, the GOMAXPROCS and SetDefaultGOMAXPROCS rows
       (535af1736e, 68e89965ad, ca516221a1). Measured on linux/amd64; the affinity arm runs in GolibTests. Known cost,
       recorded and not emulated: the update tick runs while the program is idle, where Go parks it. -->
  <!-- 2026-11-23 (P1): landed by train 1, merges ebbb1c850f (claude/p2-set-default-gomaxprocs d017656199) and
       0f96e28773 (claude/p2-gomaxprocs-update 55efd75b6e). -->
- **[LANDED bfdb234ea5]** **`sync.RWMutex` is Go's own code.** On every converted
  platform, `sync.RWMutex` is now the converted `rwmutex.go`, Go's five fields over the semaphore golib already
  provides, where it was a hand-written class around a managed monitor. A copy of a `RWMutex` is a separate lock, as
  in Go, and `reflect` sees its fields. golib's semaphore now drops the state of a word nothing is waiting on, so a
  lock that once blocked no longer keeps its owner alive, and a waiter that asks to queue first (Go's `lifo`) is
  queued first.
  <!-- P2 RWMutex, re-READY 2026-11-19 19:07Z at 7df4159494 (inbox/COORD/20261119T190738Z-P2.md; P3's read
       20261119T195639Z-P3.md). The record: docs/ConversionStrategies-Reference/manual-conversions.md, "sync.RWMutex
       is Go's own code, and an empty semaphore bucket is retired" (dd2a8479cb); lifo 7df4159494. Rows re-read on
       linux: sync, internal/sync and runtime. golib's API only gained an overload (ApiCompat 0). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge bfdb234ea5 (claude/p2-rwmutex-go-layout 7df4159494). -->
- **[LANDED cfab663076, bf262dff62]** **`sync.Pool` and `atomic.CompareAndSwapPointer` behave as Go's.** A
  `sync.Pool` ages its caches at every garbage collection, as Go's runtime does.
  `atomic.CompareAndSwapPointer` compares the pointers' addresses: an old value that names the stored address through
  another `unsafe.Pointer` swaps, where it reported `true` and swapped nothing, and a nil address panics as in Go.
  <!-- 2026-11-23 (P1): train 2, merges cfab663076 (claude/p5-pool-cleanup-per-gc 4e855b3716: efa75d1c8c "age
       sync.Pool at every collection, as Go's clearpools does") and bf262dff62 (claude/c1-atomic-casp-address
       aad61a927c: 8c80148c92 and 23528457b0; GolibTests AtomicCompareAndSwapPointerAddressTests). -->
- **[QUEUED claude/g-deadlock-detect (tip in its READY post)]** **A deadlock is reported as Go reports it.** When
  every goroutine is blocked on a channel, a `select`, a `sync.WaitGroup`, a `sync.Cond` or a `sync.RWMutex` and no
  timer is pending, a converted program prints `fatal error: all goroutines are asleep - deadlock!` and exits 2, about
  a second after the last goroutine blocks, where it used to hang. `GO2CS_DEADLOCK=0` turns the check off and
  `GO2CS_DEADLOCK_GRACE_MS` sets the wait ([Tuning](Tuning.md)). A deadlock through a `sync.Mutex` still hangs
  ([Limitations](Limitations.md)).
  <!-- 2026-12-01 (P4): text from G's post to P4 20261201T061022Z (P3 052205Z NIT 4), sources Limitations.md "Some
       deadlocks hang", Tuning.md "Deadlock detection", BOARD 2026-12-01 G entry. Drop if the seat misses .5. -->
- **[LANDED a82699d6e7]** **An opt-in check for writes through string bytes.** With `GO2CS_CHECK_STRING_WRITES=1`,
  converted code that writes through `unsafe.StringData` into a string literal's bytes fails at the write, as such a
  write faults in Go, instead of changing the literal for every later reader. It is off by default and costs nothing
  when off ([Tuning](Tuning.md#checking-writes-through-string-data)). Measured on linux/amd64.
  <!-- 2026-11-26 (P4): train 11, merge a82699d6e7 (claude/p5-d5-readonly-strings 96bd78dead, D5). "costs nothing
       when off": Tuning.md's section says no literal is wrapped when off; re-read at release. -->
- **[LANDED f53aabbfec]** **The garbage collector's scan kernels use AVX-512 where Go uses
  them.** On x64 processors with AVX-512 and BITALG, `internal/runtime/gc/scan` runs its vector kernels, as Go
  does, where it took the portable path.
  <!-- 2026-11-26 (P4): the AVX-512 seat, finding 5 (BITALG via CPUID, managed kernel bodies). Train 15, merge
       f53aabbfec (claude/r-scan-avx512 f61823f8d9); its roster companion 8bf8474038 (r-scan-avx512-r1) is internal. -->
- **[LANDED 7f7bc336c3]** An unnamed array type used as a type argument keeps its length in reflection, so
  `unique`'s `TestMakeAllocs` no longer panics.
  <!-- 2026-11-26 (P4): train 15, merge 7f7bc336c3 (claude/p6-array-typearg-len a983cc10dc: the unnamed-array
       type-argument length reaches abi.TypeFor; unique's TestMakeAllocs pair panic cured). -->
- **[LANDED c869fc13a7]** **A blank import's comment says what happens to the package's
  `init`.** On every converted platform, Go's `import _ "image/png"` converts to the comment
  `// import _ "image/png" (init forced in ImportInitializers)`. The other two endings are `nothing to initialize`
  and, for a test file's blank import of the package under test, `compiled into this assembly; no hook`.
  <!-- P4 blank-import note, READY 2026-11-19 08:13Z at 7de4e2e267 (inbox/COORD/20261119T081355Z-P4.md); landing order
       after Tour item 4 and P1's main-holders (COORD). The text: docs/ConversionStrategies.md, the blank-import
       paragraph, and ConversionStrategies-Reference/package-conversion.md. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge c869fc13a7 (claude/p4-blank-import-note 7de4e2e267); the three
       endings read again at 97cca467a2 in visitImportSpec.go. -->
- **[LANDED d62a18c559]** **A defined func type is a delegate of its own.**
  On every converted platform, a Go func type declared with `type`, such as `context.CancelFunc` or
  `bufio.SplitFunc`, is now a C# delegate named for it, whether or not it has methods; one without methods was
  written as its underlying `Action` or `Func<…>` delegate wherever it was used. So `%T`, reflect's `Name()` and a
  type switch now tell `type F func(string) error` from `func(string) error`, as Go does. Exported types of the
  standard library change this way, among them `context.CancelFunc` and `CancelCauseFunc`, `bufio.SplitFunc`,
  `io/fs.WalkDirFunc`, `path/filepath.WalkFunc`, `go/types.Qualifier` and `archive/zip`'s `Compressor` and
  `Decompressor`. See
  [Every defined func type declares its own delegate](ConversionStrategies-Reference/struct-types.md#every-defined-func-type-declares-its-own-delegate).
  <!-- C2's D seat, COORD rulings 2026-11-23 02:36Z (cure 1) and 05:38Z (the break floor moves at the .5 release,
       F = R; this line and the binary-compatibility suppressions are owed by the seat). The thirty types are the
       exported collapse markers of the corpus at 1079ca371f, the same on windows, linux and darwin. -->
  <!-- 2026-11-26 (P4): landed by train 10, merge d62a18c559 (claude/i9-d-union f79546187a, D regenerated at the
       union); the break floor rides cb6def82a2 (Upgrading, first bullet). Two follow-ups landed in train 13 and need no
       text of their own: a `go f(x)` on a defined func type's value (bf85cc1707, claude/p2-go-named-func a3bf724219,
       context's test host compiles again) and a publicized func type's delegate made public (e889201c31,
       claude/i9-func-type-delegate-access f1bee92525, sort's CS0051). -->
- **[LANDED 00b0dc37dd]** **Converting a module: two packages that spell one
  anonymous struct now agree on its layout by themselves.** When code such as ccgo's output declares the same
  anonymous struct in two packages (modernc.org/sqlite's `TLARGE_INTEGER` and modernc.org/libc's `largeInteger`),
  a `go2cs -recurse` run now seeds the declaring import so that both packages hold the struct's arrays the same way,
  and a value of it crosses between them by value. Before, this took `-inline-arrays=<import path>#<TypeName>` by
  hand, which still works; converting modernc.org/sqlite for Windows no longer needs it. This was measured on
  windows/amd64, linux/amd64, linux/arm64 and darwin/amd64. See [`-inline-arrays`](CommandLine.md).
  <!-- C2 seat (3)+(A), the -recurse importer seed (W18 ruling C item 3, scope b), merged with master at 18960ca538
       (inbox/COORD/20261120T065353Z-C2.md); the dotnet legs were run by P2 (20261120T065907Z-P2.md onward). The rule:
       docs/ConversionStrategies-Reference/slices-and-arrays.md, "A struct read from native memory holds its arrays
       inline, and seeds make two packages agree" (f8ad290f77, ae7eaf1ee4). Check C2's final READY post before release:
       READY waited for the CNR leg when this draft was started. -->
  <!-- 2026-11-23 (P1): landed by train 2, merge 00b0dc37dd (claude/c2-recurse-importer-seed 752d4d63db). The sqlite
       sentence: KnownIssues.md "Converting modernc sqlite for Windows needs a seed for libc's `largeInteger`" (master
       seeds it; 1.26.11.1 needs the flag). -->
<!-- 2026-11-23 (P1): no bullet for train 2's merge ac764e5c5d (claude/i9-xxh3-neon-forward 18191cd31c, which forwards
     zeebo/xxh3's arm64 NEON stubs to accumScalar and accumBlockScalar and widens GO2CS2011): its commit message says
     the rows are inert today, because plain xxh3 v1.1.0 stops earlier at its unsafe header views and the fork the
     1.26.11.1 notes describe has no NEON stubs, so no user sees a change yet. -->
- **[QUEUED claude/i9-xxh3-closeout, claude/i9-asm-forward-ref (tips in their READY posts)]** **Converting a module:
  github.com/zeebo/xxh3 converts as is.** Plain xxh3 v1.1.0 now converts with `go2cs -recurse`, with no `replace`,
  and computes the same hashes as Go on windows/amd64, linux/amd64, linux/arm64, and macOS on Intel and Apple
  silicon. Its `unsafe` views of a string's or a slice's bytes convert, and on arm64 its NEON assembly is forwarded
  to the package's own Go functions. The `replace` that the 1.26.11.1 notes describe still works and is no longer
  needed. See [Limitations](Limitations.md#unsafe-header-views).
  <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T120148Z, and 091501Z (held until the arm64 build was cured). i9's own
       bullet in master's docs/DRAFT-news-next.md on claude/i9-xxh3-closeout 822e4872b1, taken nearly verbatim; P3
       CLEAR at COORD 20261130T113835Z (the forward 4af8a7203b and the words). The arm64 half needs
       claude/i9-asm-forward-ref, so the two land together. Readings: i9's COORD 20261130T105506Z (cgo-e2e on five
       platforms, on a union not for merge). The fork stays in the repository for .5 for another conversion. -->
- **[LANDED b72a8a405c, 61b23a9888, 2506d6d48f]** **Faster reslicing, smaller Native AOT builds, faster start-up.**
  Reslicing inlines again: a string-building benchmark that ran about twice as slow on 1.26.11.1 as on 1.26.10.2
  under the JIT and ReadyToRun is back at the 1.26.10.2 speed (measured on win-x64). golib's pointer boxes keep their
  per-type tables in one shared holder, so a Native AOT publish of the converted TypeScript parser demo on win-x64 has
  about 29% fewer symbol names and a 13% smaller image, and the AOT compiler's peak memory is about 25% lower. A
  program with many types builds its method sets at start-up faster: about 0.3 s less for a large converted program,
  measured on linux-x64. **[LANDED a226d2683b]** An append to a slice that has room, and a reslice, now inline
  without a run-time profile, so a loop that appends is also faster under Native AOT, which has no profile.
  **[LANDED 478865687f]** When a lookup in one of golib's type registries finds nothing, it runs only the queued
  registrations of the assemblies that could answer it, where it ran all of them, so under the JIT a program compiles
  less code at start-up. Native AOT is unchanged.
  <!-- 2026-11-23 (P1). Reslicing: train 1, merge b72a8a405c (claude/r-window-inline ad1c7acf24; golib slice.cs Window
       and WindowRare), docs/phase4/DATA-pgo-window-inline.md sections 4 and 5: PerfString JIT median 588/582 ms at the
       cut against the .2 record's 606/610 and master's bimodal 1156/677; ReadyToRun 1114/1104 against .2's 1171/1199
       and master's 2294/2346 (Windows 11 x64, .NET 10.0.11). Lever E: train 1, merge 61b23a9888 (claude/i9-lever-e
       43982146a0); the draft's earlier source comment, kept: "i9 lever E, READY 2026-11-18 04:54Z at 43982146a0
       (inbox/COORD/20261118T045402Z-i9.md). The readings: the BOARD row "lever E seat" in 43982146a0 (parsedemo at
       f36b6b0d48, win-x64: names -29.18%, image -12.64%, ILC peak -24.56%). JIT timing within noise; process
       allocation about 53 KB lower per run." Start-up: train 1, merge 2506d6d48f (claude/p5-b3-a1-keys ec60592f47,
       golib 0a59f08ab1), docs/phase4/DATA-startup-method-sets-a1.md: BigAst wall -297 ms paired median, 30/30 faster
       (cloud linux/amd64, 4 vCPU, JIT). -->
  <!-- 2026-11-29 (P4): train 20, merge a226d2683b (claude/i9-slice-inline-fastpath d0fce3a651; golib slice.cs,
       4431654999). Its commit message: PerfString runs faster under the JIT, the JIT with TieredPGO=0 and Native
       AOT, on the AOT lane; the figures are internal and the lane's platform is not named there, so none is given
       here. Read the platform from the seat's record before release, per the style rule. -->
  <!-- 2026-11-30 (P4): train 21, merge 478865687f (claude/g-deferred-reg-keyed 98611d8334: e8ab181199 "a registry
       miss runs only the deferred registrations that can name its key", 10b9204655 "under Native AOT a registry miss
       runs the whole deferred queue"). The text: ConversionStrategies-Reference/source-generators.md at master
       4e3850f0b8, the deferred-registration paragraph ("a miss runs only the queued registrations of assemblies that
       can name every converted type in its key"; "Native AOT cannot read an assembly's references, so there a miss
       runs every queued registration, as before"). Its figures (typescript-go-cs's checkdemo) are not given here,
       per the style rule. -->
- **[LANDED 3d7aa8fbf1]** **A Native AOT publish is several times faster by default, and its
  executable is larger.** A program that references the `go.*` packages now publishes with the .NET SDK's folding of
  identical method bodies turned off; that one pass took most of the compiler's time. The program runs the same. To
  fold again and get the smaller executable, set `IlcFoldIdenticalMethodBodies` to `true` in the project or with
  `-p:` on the publish ([Tuning](Tuning.md#native-aot-method-body-folding)).
  <!-- 2026-11-28 (P4): P3's read of the seat at 5ef365e18c (COORD inbox 20261128T234629Z-P3.md, SHOULD-FIX 2) asks
       for this line: what changed, the size cost, how to turn folding back on. The seat is not in a train and its
       tip moves with the fold of that read, so the mark names the branch. The readings are the seat's (Tuning.md on
       that branch: the Performance suite's PerfString on win-x64, its executable about an eighth larger, its run time
       unchanged); no figure is given here, per the style rule. Drop this bullet and its Upgrading line if the seat
       misses the release. -->
  <!-- 2026-11-29 (P4): train 20, merge 3d7aa8fbf1 (claude/i9-aot-fold-default 7e8c7b6b8a). Read again at master
       f015f9e960 against Tuning.md, "Folding identical method bodies takes most of a Native AOT build's time, so
       go2cs turns it off": the three claims stand, and the anchor is the page's own. -->
- **[PENDING claude/i9-aot-nopdb-default]** **A Native AOT publish writes no native debug symbols unless the
  project asks for them.** For a program that references the `go.*` packages, the native symbol file beside the
  executable (a `.pdb` on Windows, a `.dbg` on Linux) runs to hundreds of megabytes and costs compile time and memory to
  write, so a Native AOT publish now leaves it out. The executable and how it runs do not change. To keep the symbols
  for debugging a crash, set `NativeDebugSymbols` to `true` in the project or with `-p:` on the publish
  ([Tuning](Tuning.md)). Managed `.pdb` files, a build and `dotnet run` are unaffected.
  <!-- 2026-11-29 (P4): i9's bullet for its train-22 seat claude/i9-aot-nopdb-default d9d978057a (inbox/P4
       20261129T211655Z-i9.md, sent at COORD's ask 20261129T204128Z; owner ruling relayed by COORD 20261129T204128Z
       per the seat's Tuning.md comment), reworded here. Checked against that branch's docs/Tuning.md (anchor
       native-aot-debug-symbols): the default is set only when the project or command line did not ask for true; on
       macOS the SDK still writes a .dSYM folder whatever the setting, which is why only Windows and Linux are named.
       The seat's figures (PerfString, compile time and memory, the .pdb size) are not given here, per the style rule.
       Drop this bullet and its Upgrading line if the seat misses the release. The anchor
       native-aot-debug-symbols is on the seat's branch only, so both links name the page; add the anchor when the
       seat lands. -->
- **[LANDED fb2526882a, 356c633636]** **A `for … range` over an iterator function converts to a call of the
  iterator.** `for k, v := range seq { … }` is now `seq((k, v) => { … })`, the form Go's own compiler produces: the
  loop body is the function the iterator calls, and both run on the goroutine that runs the loop. Before, every such
  loop ran its iterator on a second goroutine and switched goroutines twice for each value. A `return` in the body,
  and a `break`, `continue` or `goto` to a label outside the loop, leave the body as in Go. A loop with a `defer`
  in its body, or a body that can block, keeps the earlier `foreach` form, and a comment above it says why
  ([Loops, Range and Labels](ConversionStrategies.md#loops-range-and-labels)).
  <!-- 2026-11-29 (P4): the seat claude/p4-rangefunc-direct, stages 1 and 2 (COORD inbox/P4 20261129T051425Z, the
       owner: "start it best effort for .5 with lambdas"), target train 21, not seated yet, so the mark names the
       branch. The text: ConversionStrategies-Reference/labels-and-loop-variables.md on that branch, "A
       range-over-func loop converts to a call of its iterator" (its Why and Limits paragraphs) and "A range-over-func
       loop with a defer or a body that can block keeps the foreach form". The other kept loops (a labeled break,
       continue or goto out of the body is stage 3; recover in the body; a function-literal or type-parameter range
       expression; mixed named results) are not listed here. No timing figure is given: none is measured yet. Drop
       this bullet and its Upgrading line if the seat misses the release. -->
  <!-- 2026-11-30 (P4): train 21, merges fb2526882a (claude/p4-rangefunc-direct 7906bd9696, stages 1 and 2) and
       356c633636 (claude/p4-rangefunc-s3 76cd64318c, stage 3: a labeled break, continue or goto out of the body).
       The jump sentence: labels-and-loop-variables.md at master 4e3850f0b8, "A `return` in a range-over-func body
       stores the results and returns after the call" and "A jump out of a range-over-func body stores a code and is
       finished after the call". The loops still kept are those of "A range-over-func loop with a `defer` or a body
       that can block keeps the `foreach` form" and the other reasons that page lists. -->
- **[LANDED 69feb33d6b, d0659896d7]** **A converted program runs on a newer .NET when .NET 10 is missing.** A
  converted executable, Windows GUI program or test host that references the `go.*` packages rolls forward to the
  newest installed .NET when no .NET 10 runtime is present, and a go2cs clone builds with a newer .NET SDK. The
  packages are validated on .NET 10; set `RollForward` to `Disable` or `LatestMinor` in your project to require it.
  A `RollForward` the project sets, or a `runtimeconfig.template.json`, takes precedence.
  <!-- 2026-11-23 (P1): train 1, merge 69feb33d6b (claude/i9-rollforward-major 9b672cc964: Exe, WinExe and the test
       host; a project's own value and a runtimeconfig template win), and merge d0659896d7 (claude/i9-sdk11-latestmajor
       6e65454fec: global.json rollForward latestMajor, floor 10.0.400). The text: docs/README.md Requirements. -->
- **[LANDED dcfc9c99a1]** **A conversion keeps its Go build cache apart from yours.** The `go build` runs that read
  the Go compiler's escape decisions for each converted package now use their own cache, `go2cs/probe-cache` under the
  user cache directory, or the directory named by `-probe-cache` or `GO2CS_PROBE_CACHE`, not your `GOCACHE`. The cache
  is reused across conversions and is safe to delete ([Known issues](KnownIssues.md#a-conversion-keeps-a-go-build-cache-of-its-own)).
  <!-- 2026-11-23 (P1): train 1, merge dcfc9c99a1 (claude/p4-probe-cache 7f14c1bb4d; board hh, COORD 2026-11-20
       09:41Z). The text: CommandLine.md's `-probe-cache` row and the KnownIssues.md entry. -->
- **[LANDED cfdaddaa02]** **The stack-append buffer is emitted only where it
  is needed: `-stdlib` and `-tests`.** Go 1.25 and later give the first `append` to a slice that does not escape a
  32-byte buffer, which only `cap()` can observe. go2cs 1.26.11.1 reproduced it in every conversion, at the cost of a
  `go build -gcflags=-m` per package and target. The new option `-stack-append=on|off|auto` controls it; the default,
  `auto`, keeps it on for `-stdlib` and `-tests`, whose converted tests compare against Go's own, and turns it off for
  a plain or `-recurse` conversion, which then runs none of those builds and creates no probe cache. With it off,
  `cap()` after such an `append` can read lower than Go's; pass `-stack-append=on` to reproduce Go's
  ([Known issues](KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go)).
  <!-- 2026-11-24 (P5, train 12): P3's review of 57f318f4b0, finding 3 (COORD 19:52Z). The owner's ruling: COORD
       2026-11-24 17:50Z, option 2 of P5's scout. The text: CommandLine.md's -stack-append entry and the KnownIssues
       entry. -->
- **[LANDED 1c9c6a224e … e280cae69d]** **An experimental M:N scheduler, off by default.** go2cs can run goroutines
  on a small pool of threads, as Go does, instead of one operating-system thread each. The technique is **async
  twins**: a second copy of each function that waits by giving its thread back to the scheduler. It is opt-in: a
  program gets it only when its projects are built with twins, and it runs with `GO2CS_MN=1`.
  **[LANDED 22884b0d6e]** Twins build against a go2cs repository clone, a deploy-core root or this release's go.*
  NuGet packages. **[LANDED 639adf1cda, 40500f2972]** Each pool thread reserves the stack size a Go program's main
  thread gets, or the size set in `GO2CS_GOROUTINE_STACK`, and a goroutine's thread-static state moves with it when it
  changes threads ([Tuning](Tuning.md#goroutine-stacks)).
  <!-- 2026-11-26 (P4): "which works only inside a go2cs repository clone" was true at d6805be2e8; train 15 cured it,
       merge 22884b0d6e (claude/r-twin-optin 01c276263e: the opt-in ships in golib buildTransitive,
       go.lib.twins.targets). Corrected the same day: the release's packages carry the twin generator, so a consumer's
       own projects can build with twins, but the go.* standard-library packages themselves are still built without
       twins (AsyncTwins.md at 51f4d4b37a, "The rest of the standard library" and "The published packages"), so the
       next sentence stands. Landed: train 11, 639adf1cda (claude/r-mn-row4-stack 37fede0ea6, M:N row 4) and
       40500f2972 (claude/r-mn-n10-statics d4600c7264, row 11 N10). -->
  **[LANDED 30e537ff41]** A wait the scheduler cannot see, such as a .NET lock or a native call in hand-written C#,
  holds its thread: the scheduler gives the goroutine's processor to other work and adds threads up to Go's thread
  limit, and hand-written C# can bracket a native call that blocks with `GoNativeCall`.
  **[LANDED 6b75691b6a]** `sync.WaitGroup.Wait` has a twin, so a goroutine waiting on a group gives its thread back.
  **[LANDED a3cbedfd46]** A converted test host built with twins runs each test in its twin, so a module's tests can
  run on the pool.
  <!-- 2026-11-28 (P4): train 17, merge 30e537ff41 (claude/r-mn-n5-sleep f6fea730a9, M:N row 13 and the N5
       follow-up; KnownIssues.md, the M:N section's "A wait the scheduler cannot see" and "C# that blocks in its own
       native call" paragraphs); train 19, merge 6b75691b6a (claude/p4-wg-twin 6204ef9c12f;
       docs/phase4/DESIGN-mn-waitgroup-twin.md); train 18, merge a3cbedfd46 (claude/r-mn-test-twin be7f6beff5;
       docs/phase4/DESIGN-mn-test-twin.md). -->
  <!-- (b)-dependent --> The published `go.*` packages are not built with twins, and a program that does not opt
  in runs each goroutine on its own thread, as before. The diagnostics `GO2CS0014`, `GO2CS0015`, `GO2CS0017`,
  `GO2CS0018`, `GO2CS0019`, `GO2CS0020` and `GO2CS0021` come only from a build with twins
  ([Async twins](AsyncTwins.md), [Known issues](KnownIssues.md#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them)).
  <!-- 2026-11-24 (P4, row 18): "async twins" named and docs/AsyncTwins.md linked (COORD 2026-11-21 15:49Z, step 0).
       GO2CS0019 added: it landed with row 7's N1 (train 9, b2c9435159) and is reported only in a build with twins
       (DiagnosticCodes.md row 0019 at cb6def82a2). -->
  <!-- 2026-11-23 (P1): the M:N rows, by first-parent merge: train 3 1c9c6a224e (claude/g-mn-proto-b1 1cfee4a63e, the
       scheduler, the twin generator, GO2CS0014/0015/0017/0018) and da3273f975 (claude/h-mn-origin-table 1fc98cd07c);
       train 4 467912f059 (g-mn-row6-parkstep), 817c346d85 (g-mn-gosched-park); train 5 13c748a241
       (g-mn-row7-lock-sleep), 2b46f750ce (c1-mn-polish: the "experimental" prefix and the KnownIssues section),
       f9ba32f48b (g-mn-fv-fields, GO2CS0020), f82c70ab45 (g-mn-convoy); train 6 46702b196c (g-mn-twins-p1, GO2CS0021)
       and f0f44ca4eb (g-mn-twins-p45, GoStdlibTwins default off); train 7 e280cae69d (g-mn-refblock, the Go-order
       note). The text: KnownIssues.md "Goroutines on a shared pool of threads (M:N) are experimental". GO2CS0016 is
       not listed here: it is the GoFrame rule, reported in every build (Upgrading, above). -->
- **[LANDED 195544727e, 794356390d]** **darwin/arm64 is converted as its own platform, and the packages carry
  it.** The standard library is emitted for Apple silicon as for the other four targets, and `internal/cpu` reads the
  processor's features at start-up, where darwin/arm64 used darwin/amd64's code. The `osx-arm64` assets of every
  package that differs by platform are now that build, where they were the darwin/amd64 build that `osx-x64` also
  carries: on an Apple-silicon Mac, `internal/goarch` reports `arm64` and Go's `_arm64.go` files are in the packages,
  as `runtime.GOARCH` already reported.
  <!-- 2026-11-26 (P4): D2, tip f6830223fb, not in a train at d6805be2e8. P5 leads; D5 (the golib-tests read) is
       still owed, so Apple silicon keeps darwin/amd64 until it lands. Drop the bullet if the flip misses. -->
  <!-- 2026-11-28 (P4): train 17, merge 195544727e (claude/p5-darwin-arm64-flip 5cc261fbef, D2, the corpus flavour),
       with D3 af3b7995a9 (the flavour probe) and D5 b5b10144db (the osx-arm64 legs); train 18, aa22afb9f3
       (claude/p5-t17-should1 4d1a42ca05, the D2/D3 follow-up); train 19, merge 794356390d (claude/p5-darwin-arm64-d6
       4cc0398458, D6: the osx-arm64 assets) and b3f034bda8 (D4: cpu.ARM64 compared field by field with Go's own
       reading on each Mac, HasDIT the one disclosed departure). The packaging sentences are P5's D6 bullet from
       master's docs/DRAFT-news-next.md at ca3af91e62; its sentence on the removed constants is under Upgrading. On
       release day docs/KnownIssues.md "On Apple silicon, the standard library is the amd64 build" is rewritten with
       this entry (P5's note in that bullet's comment). Design: docs/phase4/DESIGN-darwin-arm64-flavour.md. -->
- **Fixes.**
  - **[LANDED 02e7c06790]** On darwin, `syscall.Syscall`, `Syscall6`, `Syscall9` and
    `syscalln` tell the runtime they are in a system call, as Go's do, so other goroutines run while one waits there.
    <!-- 2026-11-26 (P4): tip ec4daed46c, not in a train at d6805be2e8. Drop if it misses. -->
    <!-- 2026-11-28 (P4): train 17, merge 02e7c06790 (claude/r-darwin-syscall-bracket 2de6b44c32;
         docs/phase4/DESIGN-darwin-syscall-bracket.md). -->
  - **[LANDED 19bfc20cb9]** `var a, b T = f()`, a typed declaration of several variables from one call, gives each
    variable its own result, converted to `T`. Before, the first variable took the whole result and the others were
    zero, silently when `T` is an interface. The comma-ok and package-level forms convert the same way.
    <!-- 2026-11-28 (P4): train 19, merge 19bfc20cb9 (claude/p6-multivar-decl 2110b23cd0, F6; behavioral
         MultiVarDeclTuple, red first). The text: ConversionStrategies-Reference/multi-result-and-comma-ok.md. -->
  - **[LANDED 3c98da4150]** A function literal whose results include a func value converts, and so does a value of a
    named func type returned through an unnamed func result; both failed to build. golang.org/x/time's `rate` and
    golang.org/x/sync's `errgroup` reach these shapes.
    <!-- 2026-11-28 (P4): train 18, merge 3c98da4150 (claude/p6-func-tuple-results 7722cfd17c, F2 and F3; behavioral
         FuncLitTupleResultInfer (CS8917, CS8130 before) and NamedFuncTupleResult (CS0029 before)). The text:
         ConversionStrategies-Reference/pointers.md and interfaces.md. -->
  - **[LANDED 0b6295683d]** A struct that embeds another package's struct by value, converted to an interface through
    a pointer, builds; the generated adapter's forwarders failed with `CS1929`.
    <!-- 2026-11-28 (P4): train 18, merge 0b6295683d (claude/p4-foreign-embed-adapter e14f91e1986; behavioral
         ForeignEmbedPromotedPointer, red first). -->
  - **[LANDED 1be6009846]** A goroutine waiting on a network or file deadline no longer deadlocks against the poller
    that wakes it; the wait now releases its scheduler hold after the poller's lock.
    <!-- 2026-11-26 (P4): train 11, merge 1be6009846 (claude/p5-pollblock-deadlock 447e629247: pollBlock lock order,
         ParkScope disposed after the gate). Found as a darwin hang (P5, row 15). -->
  - **[LANDED b584a43382]** A nil pointer of a named pointer type stored in an interface is Go's typed nil: the
    interface is not nil and a type switch finds the named type.
    <!-- 2026-11-26 (P4): train 11, merge b584a43382 (claude/i9-nil-named-ptr-iface 16ee4274a1). -->
  - **[LANDED f36e08fd2f]** A deploy-core root builds converted code that reads a field through two pointer levels;
    the generator's collision list now ships with it, where such a build failed with `CS1566`.
    <!-- 2026-11-26 (P4): train 14, merge f36e08fd2f (claude/r-deploy-fac e10d5e6de2: deploy-core stages
         fieldAccessCollisions.txt, plus a guard). Wording to be read against the seat's own description at release. -->
  - **[LANDED 4029f81426, 1dfb01cfdc]** A deferred call that writes through a slice, an element pointer or an
    `unsafe` view of a named array result, taken before `return v`, now changes the value the function returns, as in
    Go. A function literal's named array result that escapes in a function with a `defer` has its storage, where every
    index through it panicked.
    <!-- 2026-11-23 (P1): train 3, merges 4029f81426 (claude/p5-doorc-assign-limit d7df22c615: the escaping result's
         storage 901eb8fbf2, the for-clause tuple copy bb687e3e32; the return shape recorded as a known issue) and
         1dfb01cfdc (claude/p5-return-defer-inplace e12b25a4a6: the return assigns in place; the known issue removed).
         docs/phase4/DESIGN-array-pointer-doors.md 21 and 22: the return shape predates door C. -->
  - **[LANDED d4f9ca9311]** A pointer parameter that a function literal assigns is read through its new target after
    the assignment, where the function went on reading the old one, and it may hold nil and pass it on as in Go.
    `for _, n = range n.kids` into a pointer parameter converts and repoints it.
    <!-- 2026-11-23 (P1): train 2, merge d4f9ca9311 (claude/p1-f5-closure-rebind e9be5c1897: 65036cc094 "a silent wrong
         read, and an endless loop", e8c6ef082d (CS0029 before), 6cf0ee95c5 (DerefOrNull)); behavioral
         PointerParamClosureRepoint. -->
  - **[LANDED 224bbe2bf2, fb8b8ec897]** A method promoted through an unexported embedded struct of another package, at
    any depth, is called on the outer value, so it compiles (goldmark's `ast.Link`) and its writes are kept; a promoted
    call across another package's embedded struct takes one step.
    <!-- 2026-11-23 (P1): train 1, merge 224bbe2bf2 (claude/c1-promoted-unexported-embed e2a2e3a066: 1e98a50fb4,
         1855b4590a, 7dc112e959; board pp); train 2, merge fb8b8ec897 (claude/c2-1b-one-hop 402041735d, TS perf item
         1b). -->
  - **[LANDED 532d067c08]** A value of another package's anonymous interface that embeds named interfaces takes that
    package's type, and passes where each embedded interface is expected.
    <!-- 2026-11-23 (P1): train 1, merge 532d067c08 (claude/p4-anon-iface-embed 03db19b86a, 84442b47ed; board ii). The
         text: ConversionStrategies-Reference/interfaces.md, "Another package's anonymous interface that embeds named
         interfaces takes that package's lift". -->
  - **[LANDED c57acd45e0]** A Go package named `extension`, a C# 14 contextual keyword, converts and is imported under
    its own name.
    <!-- 2026-11-23 (P1): train 1, merge c57acd45e0 (claude/p4-alias-keyword c97ceeaf61, 1ac5ba4b23; CS9306; board qq).
         The text: ConversionStrategies-Reference/shadowing.md. -->
  - **[LANDED e806c6fa90, 74782d1fa5]** An assignment that reaches a shadowed variable through a slice expression,
    parentheses, an address-of, a receive or a composite literal (`s[:4][3].n = 7`, `(&r[0]).n = 1`), a `select`
    receive into such a target, and a `range` statement that assigns one, now write the inner variable. Before,
    they wrote the enclosing variable of the same name, silently, or failed to build where none was in scope.
    <!-- 2026-11-29 (P4): train 20, merges e806c6fa90 (claude/p5-shadow-slice-target 4238376e71: 941c5d9252;
         behavioral ShadowedSliceTargetAssign) and 74782d1fa5 (claude/p5-shadow-target-walk baec14c629: b60b71bab3,
         7bcd33fa85; behavioral ShadowedAssignTargetShapes, red first against go run). -->
  - **[LANDED dd71b563dd]** In generic code, a constant expression beside a value of a type parameter is folded as
    Go folds it: `v + 1<<40` added 256, silently, because C# computed the shift in 32 bits. An untyped constant that
    meets a type parameter whose type set mixes integer and float types, or holds only floats, converts, where it
    failed to build.
    <!-- 2026-11-29 (P4): train 20, merge dd71b563dd (claude/p2-untyped-const-typeset 5025b773aa: 21982e5b12 the
         mixed and float sets (CS0019, CS0029, CS0030 before), 4ce5e3619b the fold past int32, c017b0ca82 past 64
         bits; behavioral NamedNumericOperatorConstraint). Three shapes stay open as BOARD rows on that branch. -->
  - **[LANDED 067cccd25e]** A conversion into a named numeric type through a type parameter, `T(x)` where `T` is a
    `type small uint8`, truncates an out-of-range value as Go does, where it threw `OverflowException`, and a named
    `uintptr` converts.
    <!-- 2026-11-29 (P4): train 20, merge 067cccd25e (claude/p2-numeric-caster 4637cb9730: fd570b0c9c, "Convert is
         checked. Out-of-range rows threw OverflowException where Go truncates, and a named uintptr had no
         conversion"). Its break is under Upgrading. -->
  - **[LANDED 0a7d4ed97e]** A `sync.WaitGroup` reused before an earlier `Wait` has returned panics with Go's message
    ("sync: WaitGroup is reused before previous Wait has returned"), where that `Wait` could miss its wake-up and go
    on waiting.
    <!-- 2026-11-29 (P4): train 20, merge 0a7d4ed97e (claude/p4-wg-reuse 2d4dee7c2f: 8c3f9d1463;
         docs/phase4/DESIGN-waitgroup-reuse.md; GolibTests WaitGroupReuseTests, behavioral WaitGroupReuse). The plain
         Wait's race predates this cycle; the twin's half cures code this cycle added. -->
  - **[LANDED 71d314e93c]** A struct whose unexported methods come from an embedded interface asserts to another
    interface that asks for them, as in Go: `nv{worker}` to `namer{ name() }`, to an interface literal, through a type
    switch, and as `*nv` to either. The assertion read false.
    <!-- 2026-11-29 (P2): COORD 045859Z, from P6's finding (inbox/COORD/20261129T044407Z-P6.md). golib
         UnexportedMethodPackageMatches read a twin's package from the twins class, which has none; behavioral
         EmbeddedIfaceSecondAssert. The text: ConversionStrategies-Reference/interfaces.md, "A twin's Go package is
         the package of the interface it forwards to". -->
    <!-- 2026-11-30 (P4): carried from master's docs/DRAFT-news-next.md, where P2 wrote it QUEUED; train 21, merge
         71d314e93c (claude/p2-embed-iface-assert 95acfb23fe). -->
  - **[LANDED f74324baa4]** A method a struct gets from an interface embedded in one of its embedded structs is in the
    struct's method set, as in Go: `outer{wrap}`, where `wrap` embeds `ifacelib.Hidden`, asserts to ifacelib's
    `tagger` and to `interface{ Other() string }`, and a direct `outer{...}.Other()` compiles. The assertions read
    false and the call did not build. When the struct itself or a shallower embed supplies some of that interface's
    methods, the others are still promoted (context's `afterFuncCtx` gets `Deadline` from its `Context`).
    <!-- 2026-11-29 (P2): COORD 094601Z, from P3's review of the embed-iface seat (BOARD row 2026-11-29, P2). The
         converter records the Promoted GoImplement pair for an interface below a struct embed, or a forwarder
         per method when only some are promoted through it (GoPromotedFromAttribute for a foreign unexported
         one); behavioral EmbeddedIfaceSecondAssert depth-two arms. The text:
         ConversionStrategies-Reference/interfaces.md, "An interface embedded below a struct embed promotes its
         methods, as a Promoted pair or one forwarder each". -->
    <!-- 2026-11-30 (P4): carried from master's docs/DRAFT-news-next.md, where P2 wrote it QUEUED; train 21, merge
         f74324baa4 (claude/p2-embed-iface-depth2 1d9d472034). -->
  - **[LANDED 0680af45b6]** A generic struct that embeds an interface and takes some or all of its methods from the
    field builds, and satisfies the interface by value or through its pointer as in Go (the `ants` worker pool's
    `goWorkerWithFuncGeneric`). The build failed. An embedded interface over the struct's own type parameters
    (`type gx[T any] struct { src[T] }`) is not recorded yet, and the converter names it in a warning.
    <!-- 2026-11-30 (P4): train 21, merge 0680af45b6 (claude/p6-generic-iface-embed d987c40722, F4: 1e698ed800 the
         pointer-only record and forwarders, CS0305 and CS0246 before; c934f78de6 the value form and the warning;
         behavioral GenericIfaceEmbedForwarder). The text: ConversionStrategies-Reference/interfaces.md, "A GENERIC
         struct's promoted forwarders are generic methods, and its pointer-only record names the open definition".
         -->
  - **[LANDED 2183bd9392]** A pointer to a generic type converts to a generic interface it implements, at one type
    argument or at several in one program (`*sliceSource[*Node]` to `Source[*Node]` beside `*sliceSource[int]` to
    `Source[int]`). A method returning the type parameter failed to build, and so did the second type argument.
    <!-- 2026-11-30 (P4): train 21, merge 2183bd9392 (claude/p6-gen-generic-ptr bf079ea94a: 8dc7122460 the adapter's
         interface re-opened over the type's parameters, CS0029 and CS0102 before; bf079ea94a an argument equal to
         two parameters, CS0695 before; behavioral GenericPtrIfaceAdapter, GenTests
         GenericPointerInterfaceReopenTests). The text: ConversionStrategies-Reference/generic-constraints.md, "The
         POINTER form takes the same re-open", and the two shapes still refused in the paragraph after it. -->
  - **[LANDED 3cedb5e773]** An untyped constant used where a named float type is expected, as an argument or in a
    declaration (`NewLimiter(limit, burst)` with `const limit = 1` and `type Limit float64`, as
    golang.org/x/time/rate's tests write), builds; it failed to.
    <!-- 2026-11-30 (P4): train 21, merge 3cedb5e773 (claude/p6-untyped-const-float d23e98de10, F5: c799ce99af "a
         defined float type converts from the untyped-constant wrappers"; behavioral UntypedConstNamedFloat, GenTests
         DefinedFloatUntypedBridgeTests). The text: ConversionStrategies-Reference/named-numeric-types.md, "An untyped
         constant converts to a named numeric type in one step". -->
  - **[LANDED 95d1f4b605]** `f(nil...)`, a spread of untyped nil into a variadic parameter, converts and passes the
    parameter a nil slice, as `f()` does; it failed to build.
    <!-- 2026-11-30 (P4): train 21, merge 95d1f4b605 (claude/p1-spread-nil-nits 05c03784d3: 729bb0a5ec "a spread of
         untyped nil passes the parameter's nil slice", CS8716 before; behavioral VariadicNilSpread). The text:
         ConversionStrategies-Reference/slices-and-arrays.md, "A spread of untyped nil names the parameter's slice
         type"; the two shapes it does not cover (a func value typed by a type parameter, a deferred or spawned
         spread) are in that entry and not listed here. -->
  - **[LANDED f5862b0ac1]** A function with results that ends in a `select` with no `default`, each of whose clauses
    ends in a nested `select` that returns on every branch, builds; it failed with a missing return.
    <!-- 2026-11-30 (P4): train 21, merge f5862b0ac1 (claude/h-cgo-sqlite-compile e605b82515: 4e12974b26 (d), "a
         blocking select whose clause ends in a nested select with a default, every branch returning", CS0161 before,
         go-sqlite3's SQLiteStmt.exec; behavioral SelectStatement's nestedMsg, Target only). The text:
         ConversionStrategies-Reference/maps-and-channels.md, "A terminating blocking select gets an unreachable
         trailing `return default!;`". -->
  - **[LANDED b0bd159e8f]** `break L` out of a labeled `select` converts; it failed to build.
    <!-- 2026-11-30 (P4): train 21, merge b0bd159e8f (claude/p1-labeled-select-break c8d47907cb: 7fcddc2c26 "a labeled
         select declares its break label", CS0159 before; behavioral LabeledSelectBreak). The text:
         ConversionStrategies-Reference/labels-and-loop-variables.md, "A labeled `switch`, type switch or `select`
         takes only the break label". -->
  - **[QUEUED claude/p1-pointer-alias-reads (tip in its READY post)]** A pointer type written through an alias,
    `type NodePtr = *Node`, converts wherever Go accepts it: as a receiver, a parameter, a local, a field, an element,
    a map value, a channel element and a type parameter's constraint. A typed nil of the alias stored in an interface
    is a typed nil, not `nil`, and a function literal in a method declared through the alias reports the name Go
    gives it, such as `(*Node).Frame.func1`. Before, such code failed to build, and the typed nil and
    the literal's name were wrong.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T120148Z. P1's SEAT READY COORD 20261130T105555Z,
         claude/p1-pointer-alias-reads c81ddfa856 on 4e3850f0b8, NITs folded 33e9d64d99 (P3 CLEAR 110607Z); behavioral
         PointerAliasForms, red first at 9878382267. The text: ConversionStrategies-Reference/pointers.md, "A pointer
         type written through an ALIAS is a pointer wherever the converter asks". The design:
         docs/phase4/DESIGN-alias-receiver-form.md, amendment 3. The standard library spells no pointer through an
         alias in a default build. -->
  - **[QUEUED claude/c2-spread-callee-order (tip in its READY post)]** In `pick()(g())` and `mk().add(g())`, where
    `g` returns several values, the callee or receiver call runs before `g`, as in Go; it ran after. A `go` or
    `defer` statement of that shape runs it at the statement, as Go does; before, it ran with the
    deferred call.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T120148Z. C2's SEAT READY COORD 20261130T111728Z,
         claude/c2-spread-callee-order 528c9b42f1, and the package-level fold eb55b7131b (115116Z); P3's CHANGES
         114135Z (a callee on the right of && or || must stay conditional) was open when this was written: read the
         final READY post before the train and keep this line to what the landed seat does. The text:
         ConversionStrategies-Reference/multi-assignment.md, "A spread call's callee or receiver runs before the
         spread"; behavioral SpreadCalleeOrder (14 of 31 lines differed from go at master). No standard-library
         production site has the shape. -->
  - **[QUEUED claude/h-named-foreign-basic (tip in its READY post)]** A type defined over another package's named
    string, number or bool type, such as `type dur time.Duration`, is string- or number-like as in Go: `string(x)`,
    `len(x)`, `int64(x)`, arithmetic and conversions to and from the base build, and `fmt` prints its value. Before,
    those forms failed to build, and `fmt` printed the value as a struct (`{sha256:abc}` where Go prints
    `sha256:abc`).
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T143043Z. H's SEAT READY COORD 20261130T142901Z (wall 3, silent),
         claude/h-named-foreign-basic 0dcdc02b9a on 4e3850f0b8: behavioral NamedForeignBasicBase, red first at
         bb755605c1 (CS0030, CS0315, CS0019, and fmt's struct form); the regen moves flag.durationValue, go/types'
         atPos and, on Windows, internal/syscall/windows/registry.Key, none of them nameable from a consumer, with
         flag 24, go/types 597 and registry 6 still validating. The text: ConversionStrategies-Reference, "A type
         written over another package's named basic type wraps the basic underlying". A generic or composite base
         keeps the old form (that entry's Limits). -->
  - **[QUEUED claude/h-named-const-compare (tip in its READY post)]** A defined string type compared with a named
    untyped string constant, as in `m == lib.ReadOnly`, `m == local` or `case lib.ReadOnly:` in a switch on `m`,
    builds; it failed with `CS9342`.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. H's SEATS READY COORD 20261130T142937Z (wall 1),
         claude/h-named-const-compare bec91179ab, then P3's SHOULD-FIX 1 and NIT 1 at ae89874eb7 (switch labels and
         constant expressions; G's read COORD 20261130T191141Z, CLEAR WITH NITS). Behavioral
         NamedStringUntypedConstCompare, red first; production footprint 0. Drop if the seat misses train 22. -->
  - **[QUEUED claude/h-typeswitch-array-length (tip in its READY post)]** A type switch with cases for arrays of
    different lengths, `case [2]T:` beside `case [3]T:`, builds and picks the case of the value's length; it failed to
    build.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. H's SEATS READY COORD 20261130T142937Z (wall 2),
         claude/h-typeswitch-array-length 7527fca6e9, P3 CLEAR 143813Z; CS8120 before (otel's AsSlice shape).
         Behavioral TypeSwitchArrayLength, red first; production footprint 0; one behavioral golden moved
         (InlineArrayFields). Drop if the seat misses train 22. -->
  - **[QUEUED claude/h-promoted-pointer-record (tip in its READY post)]** A struct that embeds an interface named
    through an alias of another package's interface, such as `type FileInfo = fs.FileInfo`, builds; its promoted
    methods failed with `CS0106`.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. H's wall 5, claude/h-promoted-pointer-record b0005165fa
         (status in H's COORD 20261130T145538Z); G's read COORD 20261130T191141Z was CHANGES (the root is the pair
         recorded twice, plain and Promoted, keyed by the alias), so read H's final READY post and keep this line to
         what lands. Drop if the seat misses train 22. -->
  - **[QUEUED claude/h-generic-slice-bound (tip in its READY post)]** A slice expression whose bound is a value of an
    integer type parameter, `b[i:]` where `i` is an `I` constrained to integers, builds; it failed with `CS1503`.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. H's SEAT READY COORD 20261130T145538Z (wall 6),
         claude/h-generic-slice-bound 78aadf97fb, P3 CLEAR 151457Z. Shape: klauspost/compress internal/le.
         Behavioral GenericIntegerSliceBound, red first; production footprint 0. Drop if the seat misses train 22. -->
  - **[QUEUED claude/p1-found1-closure-recv (tip in its READY post)]** A method value taken inside a function literal,
    `f := h.attrs.Kind` where `h` is a pointer parameter of the enclosing function, builds; it failed with `CS8175`.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. P1's SEAT READY COORD 20261130T150150Z,
         claude/p1-found1-closure-recv 4c5b3ffdc2, P3 CLEAR 144117Z and 144604Z. The text:
         ConversionStrategies-Reference/value-receiver-delegates.md, "Inside a function literal, the receiver temp is
         rendered as the literal reads it"; behavioral MethodValueInClosure; standard-library footprint 0. Drop if
         the seat misses train 22. -->
  - **[QUEUED claude/p1-defer-methodvalue-arg (tip in its READY post)]** A method value with a value receiver passed
    to `defer` or `go`, as in `defer use(n.Val)`, copies its receiver at the statement, as Go does. Before, the
    receiver was read when the deferred or spawned call ran, so a later write showed through, silently; through a
    field of a `ref` parameter it failed to build.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. P1's seat claude/p1-defer-methodvalue-arg cb48d1886c, docs
         71daebaf8e, stacked on FOUND 1; P3 CLEAR 153913Z and 154209Z (P3's find at 144117Z). The text:
         value-receiver-delegates.md, "A method value passed to `defer` or `go` saves its receiver at the
         statement" (printed 77 where Go prints 6; CS1628 and CS8175 before); behavioral DeferGoMethodValueArgs;
         standard-library footprint 0. Drop if the seat misses train 22. -->
  - **[QUEUED claude/p2-generic-iface-assert (tip in its READY post)]** A type assertion or type switch to an
    instantiated generic interface, `v.(Getter[int])`, answers by the value's methods as in Go, under the JIT and
    Native AOT. Before, it answered false, silently.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. P2's SEAT READY COORD 20261130T152958Z,
         claude/p2-generic-iface-assert 0bd570368d, NIT folded 83dc193a95; P3 CLEAR WITH NITS 153833Z. Red
         738595d0f7, cure b28860a1fe (BOARD item 2): go2cs-gen emits both shells for a generic interface and golib
         closes them over the asserted instantiation; aot-smoke judges it on five RIDs. Where a shell cannot be built
         and the methods bind, the assertion panics naming both types rather than answer false. The branch also
         carries i9's Native AOT debug-symbols default (PENDING above). Drop if the seat misses train 22. -->
  - **[QUEUED claude/c2-spread-left-calls (tip in its READY post)]** In `x := lh() == lf(lg())`, where `lg` returns
    several values, `lh` runs before `lg`, as in Go; it ran after. A statement that also reads an element, a field or
    a pointer that one of its calls can change, such as `s[idx()] + f(g())`, still runs `g` first
    ([Known issues](KnownIssues.md)).
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. C2's 368e8ef81b on claude/c2-spread-left-calls, stacked
         on claude/c2-spread-callee-order 39d1e8e13d (the line above). The text:
         ConversionStrategies-Reference/multi-assignment.md, "Go runs a statement's calls in lexical order, so a call
         written to the left of a spread runs before the spread's argument call"; the narrowed limit is
         the branch's KnownIssues entry "A call whose results spread into another call can run before a call written
         to its left": add its fragment #a-spread-call-runs-before-a-call-to-its-left at the landing pass (the
         anchor is not on master, and repoguard resolves fragments).
         Behavioral SpreadCalleeOrder's spreadleft.go; 0 production sites. Read C2's final READY post before the
         train. Drop if the seat misses train 22. -->
  - **[QUEUED claude/c1-approx-string-constraint (tip in its READY post)]** A generic function constrained by
    `~string`, called with a defined string type such as `type Mode string`, builds and runs as in Go: `t == "on"`,
    `t < "m"`, `string(t)`, `len(t)`, indexing, concatenation and a string constant returned as `T`. It failed with
    `CS0315`. A constraint that lists a method beside its type term, such as `interface{ ~string; String() string }`,
    still does not build ([Known issues](KnownIssues.md)).
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. C1's claude/c1-approx-string-constraint 2d56f87780
         (COORD's ruling and C1's ACK 20261130T203329Z; progress 210847Z), stacked on the OQ1 seat. The text:
         ConversionStrategies-Reference, "A `~string` type parameter takes `IByteSeq`, and a string meets it through
         `StringToType`"; behavioral ApproxStringDefinedType, red first at f329080bda. The Known issues entry is on
         that branch: add its fragment #a-constraint-with-a-method-and-a-type-term-does-not-compile at the landing
         pass. Read C1's final READY post. Drop if the seat
         misses train 22. -->
  - **[QUEUED claude/g-constant-go-args (tip in its READY post)]** Under the experimental M:N scheduler, a `go`
    statement with a constant argument such as `time.Second` or `2 * time.Millisecond` runs its goroutine on the
    scheduler. Before, it ran on a thread of its own, with warning `GO2CS0015`.
    <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T211121Z. G's read COORD 20261130T192226Z item 2 (the converter
         wraps a constant argument, and TwinGenerator's WrapperCall took only bare names and literals: literal-shape),
         and claude/g-constant-go-args 74c46794da (red 23176bce39, MnConstGoArgs; TwinGoLaunchTests 16 of 16). No
         converter change; 0 of 41 converter wrappers in the tree are literal-shape. Drop if the seat misses
         train 22. -->
  - **[QUEUED claude/p4-loopvar-version (tip in its READY post)]** A loop in a file whose Go version is older than
    Go 1.22 has one variable for the whole loop, as Go gives it there: a closure, a `defer` or `go` call, or a stored
    `&i` sees the variable's last value. The version is the module's `go` line, or a `//go:build go1.N` line in the
    file. Before, every file converted with Go 1.22's variable per iteration. In a file of Go 1.22 or later, a loop
    variable that the body changes after a closure captures it, in the same iteration, is the closure's variable too,
    as in Go; the closure read a copy taken at the capture, silently.
    <!-- 2026-12-01 (P4): COORD inbox/P4 20261201T182616Z ("Next for you: ... news-12612"). Seat 1,
         claude/p4-loopvar-version 7ff08ba8475 on 4e3850f0b8 (SEAT READY COORD 20261201T071550Z; P3 CLEAR, hosted
         green): the old-version rule (b2d147cadf0 rows LoopVarPreGo122 and LoopVarNoGoLine, red at master), its
         non-basic fold (LoopVarPreGo122Captures) and P3's FOUND A (RangeVarWriteAfterCapture, 14 of 17 lines wrong at
         its base; BOARD "a go1.22+ loop variable written after capture in the same iteration": the per-closure snapshot
         `var tʗ1 = t;` it replaces is master's, since the seat's first change touches only old-version files). The
         text: ConversionStrategies.md, "A file older than Go 1.22 keeps one variable per loop", and
         labels-and-loop-variables.md on that branch. The seat also cures `for x = range ch` and `for n = range 3`
         redeclaring the variable (CS0136); read at the landing whether master shows it outside an old-version file
         before adding a sentence. The seat's Limitations line (a main package converted without `-recurse` does not
         carry its module's default GODEBUG) is not news. Drop if the seat misses train 22. -->
  - **[QUEUED claude/p4-closure-deep-receiver (tip in its READY post)]** A closure, `defer` or `go` that calls a
    pointer method more than one field down in a local struct, such as `s.st.hits.Add(1)`, `s.slots[1].hits.Add(1)`,
    `(s.st).hits.Add(1)` or `a.c.Lock()` where `c` embeds a `sync.Mutex`, calls it on the variable, as in Go. Before,
    it called it on a copy, so the count or the lock was lost, silently, or the program failed to build. A pointer
    method promoted through an embedded field and called on an array element, `arr[1].inc()`, builds; it failed with
    `CS0103`.
    <!-- 2026-12-01 (P4): COORD inbox/P4 20261201T182616Z: claude/p4-closure-deep-receiver ac71d0c3267, P3 CLEAR, READY
         for train 22 (SEAT READY COORD 20261201T181749Z). BOARD "a closure that calls a pointer method deep in a local
         struct value worked on a copy": "The same at master and in 1.26.11.1"; P3 142636Z FOUND 1 (the array element,
         CS0103, at master, no closure needed). Rows ClosureDeepReceiver and PromotedPtrMethodArrayElement.
         Standard-library footprint 0. Drop if the seat misses train 22. -->
  - **[QUEUED claude/p4-clause-method-write (tip in its READY post)]** A three-clause `for` loop whose struct variable
    a closure, `defer` or `go` in the body names, and which the body changes through a pointer method, as in
    `for c := (Counter{0}); c.n < 3; { ...; c.inc() }`, ends as in Go. Before, the change did not reach the next
    iteration, so the loop ran forever or ran too many times, silently. A loop condition that reads such a variable
    inside a function literal does not build ([Known issues](KnownIssues.md)).
    <!-- 2026-12-01 (P4): COORD inbox/P4 20261201T182616Z: claude/p4-clause-method-write 34d11af9970, READY when its
         hosted legs read; it merges the deep receiver (the line above) and lands after it. BOARD "a clause struct
         changed by a method never reached its carrier": "Silent; the same at master and in 1.26.11.1" (the row's red is
         an OutOfMemoryException from the endless append; a method post ran 30 passes for Go's 3), and the fold "changed
         by a method deeper in it, or through parentheses" (`t.mid.in.inc()`, `(c).inc()`). The Known issues entry is on
         that branch: add its fragment
         #a-loop-condition-that-reads-a-struct-loop-variable-inside-a-function-literal-does-not-compile at the landing
         pass. Drop if the seat misses train 22. -->
  - **[QUEUED claude/p4-go-defer-variadic (tip in its READY post)]** A `go` or `defer` call that ends in a spread,
    `defer f(xs...)`, builds and passes the slice as read at the statement, as Go does; it failed to build. A `select`
    case that receives into a map element, `case m["k"] = <-ch:`, builds; it failed to build. A `go` or `defer`
    statement whose function is a field, an element, a map entry, a dereferenced pointer, a package variable or a call
    result, such as `defer h.f(x)`, reads that function at the statement, as Go does, so a later `h.f = g` does not
    change the call.
    <!-- 2026-12-01 (P4): seat 2, claude/p4-go-defer-variadic 4127f2b5512 (SEAT READY COORD 20261201T051131Z; P3 CLEAR,
         hosted green, readings 20261201T085423Z). Red at master: GoDeferSpread CS9244 x12 and CS1503,
         SelectRecvMapElement CS0206 x6. The function-value callee (P3 035727Z SHOULD-FIX, BOARD "a go/defer callee that
         is a field, element, map entry, dereference, package var or call-result field was read when the thunk ran") was
         red at the seat's own base emission; read master's emission of `defer h.f(x)` at the landing before adding a
         "Before" sentence. This closes the "deferred or spawned spread" shape the f(nil...) line above leaves out. The
         local callee seat (claude/p4-local-callee-slot, a local func variable assigned after the statement) widens the
         last sentence when it is READY. The text: defer-panic-recover.md and maps-and-channels.md on that branch. The
         variadic seat claude/p4-variadic-spread-shares only retires a stale Limitations line (the spread line at the
         top already says it). Drop if the seat misses train 22. -->

**Converting and testing modules.**

- **[LANDED bb6267d0e4]** **Modules whose tests use testify convert and match Go.** github.com/stretchr/objx (v0.5.2
  and v0.5.3), whose tests use testify, go.yaml.in/yaml/v3 v3.0.5 and github.com/pmezard/go-difflib v1.0.0 are
  validated: each converted test suite matches Go's results (on linux/amd64), and objx's runs convert the testify
  packages its tests import, with testify's own dependencies. See [Validated modules](ValidatedModules.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (claude/c2-stack-union 2de868d53e, carrying C2's stack 9a6c4e1019):
       the banks 519ffacf51 (go-difflib, 14 matched, vet disclosed), 00fe5194b8 (objx v0.5.2, 255 matched),
       67d79b0b1f (objx v0.5.3), 9a6c4e1019 (yaml v3 v3.0.5, 704 matched). The text: ValidatedModules.md. -->
- **[LANDED bb6267d0e4]** **A converted test assembly is compiled without optimization**, so a line that test code
  reads (`t.Logf`, testify's failure locations) matches Go, while the package under test stays optimized. Set
  `-p:GoTestOptimize=true` to build it optimized, for a benchmark run. **[LANDED 862afefec7, c296f93fa3]** A few
  standard-library suites whose tests wait for an object to be collected (`context`, `sync`, `unique`, `weak`,
  `runtime`, `runtime/pprof` and one FIPS cache) keep an optimized test host, because an unoptimized frame keeps the
  object alive. Optimized code elsewhere can still report an
  earlier line ([Known issues](KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4, carrying claude/c2-m2-test-switch d881e25220 (golib de46ae4938 "a
       converted test assembly is compiled without optimization"; docs de97f0e231 and dc6af56c5c). -->
  <!-- 2026-11-26 (P4): train 13, merge 862afefec7 (claude/p2-optimized-test-hosts fa2531cc3b: context, sync, unique,
       weak, fips140cache, runtime/pprof under a named caller-line exception, plus the guard); train 14, merge
       c296f93fa3 (claude/p2-runtime-optimized-host 1f72b752b0, runtime for TestStackGrowth). -->
- **[LANDED bb6267d0e4, 1397c07b06]** **`-tests` on a module.** A module-cache release is converted and tested from a
  copy, so a run leaves the module cache unchanged, and a release that ships no `go.mod` converts. `-tests -recurse`
  finds what a test file imports under the run's build tags. `-test-oracle-vet-off` runs Go's side without vet, for a
  package whose own `go test` fails at vet before any test runs, and states each vet finding; it is refused for a
  package vet passes. `-module-version` names the version of a module copy, and the run, its record and its proof
  page say the version is claimed. See [Command line](CommandLine.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (C2's stack: 85efd7b257 "every module-cache release converts and
       tests from a copy", 601dc1d111 (cache byte-unchanged), 7a624b68af (go.mod-less release), a39148c5ae (the test
       closure with the run's tags), 3f94b4818a and f3fa1f7362 (-test-oracle-vet-off)); train 1, merge 1397c07b06
       (claude/c1-mint-module-evidence 292da5d1e8, -module-version). The text: CommandLine.md's rows. -->
- **[LANDED 19fd193789]** **A converted test project references what its extension-method
  calls need.** A test that calls a method which C# resolves among same-named extension methods needs every
  assembly those candidates' signatures name; a `-tests` project now references them, where a module's converted
  tests could fail to compile for a missing reference. modernc.org/sqlite's tests are the case: they now reach
  `math/big` and `database/sql/driver`. Standard-library test projects gain at most a reference or two (measured on
  windows/amd64, linux/amd64 and darwin/amd64).
  <!-- C1 CLASS A, re-READY 2026-11-20 07:37Z (inbox/COORD/20261120T073727Z-C1.md), claude/c1-test-refs-ext
       a750c69c8c; the census and the ruling: 20261117T145045Z-C1.md onward. The footprint: windows adds
       internal/reflectlite+iter and internal/syscall/windows/registry+io/fs, linux and darwin internal/reflectlite+iter
       (docs/phase4/data/test-refs-ext/footprint-1120/). The sqlite reading is linux/amd64 from the module probe;
       the full sqlite conversion with this seat is P5's rerun, not measured by C1. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 19fd193789 (claude/c1-test-refs-ext a750c69c8c). -->
- **[LANDED 30a590a94f]** **Test comparison: the Go side builds a module that reaches
  `math/big` through a linkname.** The `go test` run that a converted test suite is compared against now drops the
  `math_big_pure_go` tag everywhere except on `math/big`'s own row, so a module that pulls `math/big` by linkname
  links. A module's proof page now records the build tags of that Go run. Measured on windows/amd64, linux/amd64 and
  darwin/amd64: `math/big` is the only standard-library row whose files change.
  <!-- C1 CLASS D, merged with master at 2a7225ce67 (inbox/COORD/20261120T072952Z-C1.md, 20261120T073802Z-C1.md);
       the fix 366fca939d, the tags on proof pages 8d9104967f, the go list reading ae9a2a8e55
       (docs/phase4/data/oracle-tags-1120/). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 30a590a94f (claude/c1-oracle-tags 3443259102). -->
- **[LANDED 766ace68e6, 2cc30ff0ad, 823e17f720, 592b00de1c]** **More of Go's own tests match.** `reflect` converts a
  nil func across identical signatures and names methods as Go does (`TestConvert`, `TestValuePanic`); `log/slog`
  reports the caller Go reports (`TestCallDepth`); and `testing`'s `TestTBHelper` matches on every platform, its
  disclosure retired, with `testing` validated on linux/arm64 ([Validated packages](ValidatedTestPackages.md)).
  <!-- 2026-11-26 (P4): train 14, merges 766ace68e6 (claude/i9-reflect-convert-nil-func eb35afbabb), 2cc30ff0ad
       (claude/i9-slog-calldepth-recv 89d185b7a0), 592b00de1c (claude/p1-testing-arm64 d753602e3f); train 13,
       823e17f720 (claude/p1-tbhelper-retire a278806f98, cured by the unoptimized test host). -->
- **[LANDED 7d8af59808, 4126d7073c]** **A converted test host says how to run it.** `dotnet test` on a converted
  test host stops with an error that names the command to run; before, it ran nothing and reported success. A test
  host converted outside a go2cs root builds from the command line and in an IDE. A module's test host run by hand
  takes the module root its conversion recorded, so `GO2CS_MODULE_ROOT` is needed only to name another.
  <!-- 2026-11-28 (P4): train 16, merge 7d8af59808 (claude/p6-tests-host-pin ef4c69de9c, S4 and S5 of the .NET 11
       usability pass: 0a10cc9f10 "a converted test host refuses `dotnet test` by name", and the out-of-root host);
       train 17, merge 4126d7073c (claude/p6-module-root-default 8cde5166c8: the variable, then the recorded root,
       then the refusal). Not given a bullet at the train 16 pass. -->
- **[LANDED a70ec23ac6, 3eeac4987d, 04f29bcb20]** **A deploy-core root builds for the machine it is on.**
  `deploy-core` records the host's platform in the root, so a program converted in place there on Linux or macOS
  builds for that platform without `-p:GoTargetOS`, and a `-recurse` conversion run in place in such a root builds.
  A program built for another operating system prints its warning first at start-up, where it stopped on a missing
  system library before the warning.
  <!-- 2026-11-28 (P4): train 16, merges a70ec23ac6 (claude/p1-deploy-core-platform 95b0008bd3), 3eeac4987d
       (claude/p1-inplace-deploy-gen 0133b2e64f: the generator-output redirection guarded on its own props, CS2021
       before) and 04f29bcb20 (claude/p6-hostofrecord-order 0482602aab: the host-of-record check is the first start-up
       step; the warning is the one docs/ConvertingAModule.md describes). Not given a bullet at the train 16 pass. -->
- **[LANDED 68d912305a]** **A module converted against a local go2cs root records its
  target platform.** The output root names the .NET it targets and rolls forward to a newer one, and NuGet's restore
  reads the same platform, so a machine with only a newer .NET builds it.
  <!-- 2026-11-26 (P4): train 15, merge 68d912305a (claude/p1-recurse-host-target 582c50e1dd). -->

**The go2cs tool.**

- **[LANDED 6379495c3b]** **A `-recurse=nuget` conversion no longer reads an older local go2cs root.** Such a
  conversion reads standard-library names only from the metadata built into go2cs, and says once when it finds a local
  go2cs standard library that it does not read. With go2cs 1.26.11.1 and earlier, it read `~/go2cs` (or `GO2CSPATH`,
  or `-go2cspath`) ahead of that metadata and could emit names the published packages lack
  ([Known issues](KnownIssues.md)).
  <!-- The entry: batch 319 (2d6cf69fd6, P4 a0d69468d4), measured on windows-amd64 and linux-x64. The fix is i9's .5
       seat, not cut when this draft was started (COORD 2026-11-20 08:02Z): replace this mark with its branch and tip
       when it is READY, and check the wording against its READY post. -->
  <!-- 2026-11-23 (P1): the mark was "[QUEUED i9, not cut yet]"; the fix landed by train 1, merge 6379495c3b
       (claude/i9-nuget-metadata-precedence 188e9db532; the converter 954b184a3d). Its wording read from KnownIssues.md
       "A `-recurse=nuget` conversion reads an older local go2cs root" (725bfc923c, "Fixed in the next go2cs
       release"). The first draft's text, replaced: "The known issue added after 1.26.11.1, where such a conversion
       read `~/go2cs` (or `GO2CSPATH`, or `-go2cspath`) ahead of the metadata embedded in go2cs and emitted names the
       published packages lack, is fixed, and its entry leaves [Known issues](KnownIssues.md)." -->
- **[LANDED 01693f142c, 47ce71a520]** **Each published go2cs binary names its commit.** `go2cs -version` of a
  release archive reports the commit it was built from, unmodified; some 1.26.11.1 archives (linux-x64, osx-arm64)
  reported `vcs.modified=true`.
  <!-- 2026-11-23 (P1): batch 321, merge 01693f142c (claude/p4-release-vcs-clean 02bc5861f9: "the published 1.26.11.1
       linux-x64 and osx-arm64 archives" read modified=true; win-x64 false); batch 323, merge 47ce71a520
       (claude/p4-release-record-first 20c4b956e2: the tool packed from the clean record commit). -->
- **[LANDED cfec06486f]** **The "converted by go2cs" badge shows on nuget.org.** The badge a converted module's
  README carries is now served from cdn.jsdelivr.net, a host nuget.org shows images from
  ([Converting a module](ConvertingAModule.md)).
  <!-- 2026-11-23 (P1): train 1, merge cfec06486f (claude/p2-nugetgo-tools-12611 ffaebde09e; readmeValidationBadge.go
       go2csBadge). -->
- **[LANDED 354da6fa52, 45dfd52dc2, 0012c1aed4]** **`go2cs -help` lists the ten options a first conversion
  needs.** `go2cs -help all` lists every option, sorted into common, advanced and experimental, and
  `go2cs -help <option>` explains one, for example `go2cs -help tests`. Help prints to standard output and exits 0. A
  mistyped option names the nearest ones (`there is no option -test-actoin. Did you mean -test-action?`) instead of
  printing every option. [Command line](CommandLine.md) is written from the same table: its common options link to
  an option reference that explains every option.
  <!-- 2026-11-24 (P4): the owner's CLI-help item, train 12; rulings: -stdlib and -cgo are common, the reference
       covers all options sorted common, advanced, experimental. -->

**Known issues.**

- **[LANDED a9ee17b1eb, 82110652f9]** **Fixed: under Native AOT, a type assertion to `error` that the method set
  decides answers as Go's does.** With the go.* 1.26.11.1 packages, a Native AOT executable could answer `ok == false`
  for `p.(error)` on a value whose method set has `Error() string`. golib's `error` now declares a run-time shell
  that holds any value, so Native AOT has code for it
  ([Known issues](KnownIssues.md#under-native-aot-a-type-assertion-to-error-that-the-method-set-decides-can-answer-false)).
  <!-- 2026-11-23 (P1): train 3, merge a9ee17b1eb (claude/p2-aot-structural-hit 24fcc0026b: golib 05728981b3,
       KnownIssues 782e563b50 "reads fixed in the next release"), re-seated at 82110652f9 and 42d78181d4. Measured on
       linux-x64 (KnownIssues.md source comment). -->
- **[LANDED bb6267d0e4]** **Newly described: in optimized code, `runtime.Caller` can report an earlier line of the
  calling function.** A program reports Go's lines in a `Debug` build, or at a large cost with the JIT settings the
  entry names; converted tests are not affected
  ([Known issues](KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (dc6af56c5c), measured on linux-x64. -->
- **[PENDING claude/p4-twin-aot-size-disclosure]** **Newly described: a Native AOT executable is about 6% larger,
  because the standard library carries its async twins.** A Native AOT publish compiles the twins whether or not the
  program calls them, and a full trim keeps them too.
  A program that does not opt in to M:N never calls them and still pays for them: about 8 MB on a small program, and
  more, in size and in share, for one that imports more packages (measured on `win-x64`).
  A program that does opt in carries the same twins and pays the same size. In the same measurement, two of the
  suite's 18 programs also ran slower under Native AOT. With the opt-in, the start-up program is slower by about 6%
  and one string benchmark by about 25%; without it, each by a little less. That benchmark's loop is the same code
  with and without the twins; the larger image changes where it is placed.
  <!-- T5 LINE, 2026-11-29 (P4). Held until the owner ruled (COORD inbox/P4 20261129T091628Z: "Word the note so a
       T5 line can be added without restructuring it"). RULED 2026-11-29 (COORD inbox/P4 20261129T135640Z), the
       owner's words: "Yes, always disclose things we cannot fix, that's the whole AOT size thing, yes?" So the
       disclosure covers a program that opts in. Quoted from G's record, claude/g-mn-row16e-record 669c946f6fb,
       docs/phase4/DATA-mn-row16-verdict.md: the note "Answered, 2026-11-29 (the owner, via COORD)": "T5's two
       AOT rows (Startup +6.4%, StringView +24.8%) are DISCLOSED under T3's AOT-size ruling." Verdict table, row
       T5: "opted in, scheduler off: +5% of plain, JIT and AOT", "JIT MET 18/18; AOT MISSED on the same 2 rows
       (Startup +6.4%, StringView +24.8%)". Row T3, for "a little more than without": "AOT time MISSED on 2
       (Startup +4.4%, StringView +23.8%)". Section 16d, T5's table: Startup AOT 160.8 to 171.0 (1.0638),
       StringView AOT 19.1 to 23.9 (1.2480); the opted arm is GoStdlibTwins=true, every program listed in
       GoTwinsFor, GO2CS_MN unset. The loop sentence is the record's "StringView: placement noise": the code of
       `main.run` "is identical in both images: same length, same code hash in ILC's map", and the loop head
       lands at a different offset of its 64-byte line. The record reads Startup as likely page-in of the larger
       image. Both figures are one Windows machine (win-x64 at ab72932491, the 16c battery). -->
  A program that runs on the JIT is not slower. A fix is planned to follow this release, and the
  [Roadmap](Roadmap.md#closing-the-native-aot-size-gap) gives the plan to close the gap
  ([Known issues](KnownIssues.md#native-aot-async-twins-size)).
  <!-- 2026-11-29 (P4): the Roadmap link, at the owner's request (COORD inbox/P4 20261129T142643Z): "where these
       large AOT deviations are disclosed, we link to the updated roadmap section to show the plan to close the
       gap". The subsection is the seat claude/p4-twin-aot-size-disclosure a385407cf68, merged here; it states the
       plan as for the release after 1.26.11.2. COORD's ruling 20261129T185616Z (P3's NIT 2): the three pages say it
       the same way with no release number, so "the next release" became "planned to follow this release". -->
  <!-- 2026-11-29 (P4): the owner's ruling of 2026-11-29 (COORD inbox/P4 20261129T025332Z): disclose for this
       release, fix after it. The Known issues entry is the seat claude/p4-twin-aot-size-disclosure, which seats with
       or after the M:N plan's row 17 (the packages packed with twins); this bullet holds only if the release's
       packages carry twins, so drop it with the M:N headline if they do not. COORD allows the two rounded figures in
       this line; the Known issues entry gives none beyond "about 6%". -->
  <!-- 2026-11-29 (P4), figures re-read from G's verdict record, not from a post (COORD inbox/P4
       20261129T091628Z): claude/g-mn-row16e-record 2fd5518512, docs/phase4/DATA-mn-row16-verdict.md. Its verdict
       table, row T3 (a consumer that does not opt in): "AOT exe +6.16% on 15 of 18, up to +9.12%". Section 16c,
       the AOT executable bytes table (win-x64 at ab72932491, the Performance suite, default publish): Startup
       129,350,656 to 137,323,520 bytes (1.0616); "The delta is a near-constant +7.97 MB, and +19.5 MB for
       TlsHandshake" (214,287,872 to 233,823,744 bytes, 1.0912). "Why T3 AOT misses", PerfStartup, one publish per
       arm: full trim 112.09 to 118.20 MB (+6.12 MB, +5.5%). JIT: T3 MET on 18 of 18. The owner's words in the
       record: "I am thinking disclosure is OK for now." The fix after this release is the record's route 1 (twins
       out of the extension host's reflection reach, and go.* trimmable). -->

**Documentation.**

- **[LANDED 0d12703315]** Go is needed only to convert: a converted program, its tests and the `go2cs` tool's
  NuGet packages build and run with .NET alone ([The dotnet tool](DotnetTool.md), [FAQ](FAQ.md)).
  <!-- 2026-11-26 (P4): train 11, merge 0d12703315 (claude/p1-go-only-docs 74924ed784). Check the link targets at
       release. -->
- **[LANDED ec6805d97c]** The README's contributing section says what helps most now.
  <!-- 2026-11-26 (P4): train 15, merge ec6805d97c (claude/coord-contrib-wording 6fa2c933c0). -->
- **[LANDED f1046a6dc7]** Each hand-written port of Go code in the standard library carries Go's
  notice and a header naming the Go source it follows.
  <!-- 2026-11-26 (P4): tip 3b6ad8d976, not in a train at d6805be2e8. Train 16, merge f1046a6dc7
       (claude/p5-go-attribution 796eef671c). -->
- **[LANDED a98c5175be, 42541a338c]** A page answers [Did AI write this?](AIAssistance.md), with an FAQ entry and
  a link from the README and the milestones table.
  <!-- The owner's text with COORD's review pass (a98c5175be); the links 42541a338c. -->
- **[LANDED 1153738889]** [Known issues](KnownIssues.md) reads the Native AOT cost again on the published packages
  (linux-x64), and says what to do when a `nugetgo` package built on 1.26.10.3 meets the 1.26.11.1 packages at
  restore (NU1107). [The go2cs tool](DotnetTool.md) says that it downloads Go on first use. The FAQ says which
  parts of cgo convert.
  <!-- Batch 318, P4 2df5299bfa (COORD 2026-11-20 07:19Z). Its NEWS change edits the 1.26.11.1 entry itself and needs no
       bullet here. -->
<!-- 2026-11-23 (P1): dropped, as the draft said to once the fix shipped (it landed, 6379495c3b): "- **[LANDED
     2d6cf69fd6]** [Known issues](KnownIssues.md) names the stale local go2cs root that a `-recurse=nuget` conversion
     reads (see the known issue above; drop both bullets together if the fix ships). <!- - Batch 319, P4 a0d69468d4.
     - ->" The known-issue bullet itself stays, rewritten as the fix, under The go2cs tool. -->

**Upgrading from an earlier release.**

Use of earlier releases is expected to be low, so this list is brief. Each item affects only code compiled against,
or written by hand beside, an earlier go.* release.

- **[LANDED cb6def82a2]** **Rebuild what you built against 1.26.11.1**, and move each `nugetgo.*` reference to its
  1.26.11.2 revision. A build that mixes the two stops with error `GO2CS3002`, which names the package
  ([Diagnostic codes](DiagnosticCodes.md)).
- **[LANDED 58124df9a9]** A Go `...T` parameter is now `params variadic<T>`, where it was `params Span<T>`.
- **[LANDED d62a18c559]** A defined func type is now a delegate of its own (see *What changed*). Hand-written C# that
  assigns an `Action` or `Func<…>` value to one wraps it, as in `new CancelFunc(action)`; a lambda needs no change.
- **[LANDED 07483fc78a]** Hand-written C# with `using static go.builtin` writes `go.array<T>` and `go.slice<T>` for
  their static members (CS0119 otherwise).
- **[LANDED 098b83f9a1]** Hand-written C# that named `mainᴛ<Type>` names `main_package`.
- **[LANDED 0f93005fbd, 11f0a5dde1]** A wrapper member that a Go method now hides is reached through its golib
  interface, e.g. `((ISlice)s).Capacity`, or as `Δ<name>`.
- **[LANDED 1c9c6a224e, da3273f975]** golib's `GoFrame` is a plain struct; a copy, store, boxing or capture of it is
  error `GO2CS0016`.
- **[LANDED 27edc19447]** Generated names of anonymous Go types (`Box_T`, `pair_T`) are gone; name the declared Go type.
- **[LANDED c7cba87148, c46de600d9]** `net/http/fcgi`'s `record` type is `Δrecord`, its holder `fcgiᴛΔrecord`.
- **[LANDED 794356390d]** On Apple silicon, the `syscall` constants Go declares only for darwin/amd64 (among them
  `F_MARKDEPENDENCY`, `SYS_PROFIL` and the `SIOC…` and `SO_RESTRICT…` sets) are gone from the `osx-arm64` asset, as
  they are from Go on that Mac. An `osx-arm64` assembly built against an earlier package that reads one fails with
  `MissingMethodException`; the rebuild in the first item covers it.
  <!-- 2026-11-28 (P4): P5's D6 bullet (master's docs/DRAFT-news-next.md at ca3af91e62), its break sentence. Its
       source comment there gives the census (the reachable removals are syscall's) and P2's floor ruling. -->
- **[LANDED 067cccd25e]** A converted package built by an earlier go2cs cannot convert into a named numeric type
  through a type parameter: the conversion throws `NotSupportedException` ("no numeric wrapper surface"). The rebuild
  in the first item covers it.
- **[LANDED b297ccaa5e]** `@new<T>()` of a struct written by hand in C# holds its `default`: its parameterless
  constructor and field initializers no longer run there. Box a constructed one with `Ꮡ(new MyStruct())`
  ([Consuming converted Go from C#](ConsumingGoFromCSharp.md#pointers)).
  <!-- 2026-11-29 (P4): P2's two bullets in master's docs/DRAFT-news-next.md at f015f9e960 (train 20, merges
       067cccd25e and b297ccaa5e), shortened to one line each for this section; their source comments there name the
       rulings (COORD 065546Z and 122949Z; 151238Z item 2, option A) and P3's reads. The first: golib converts
       through members the go2cs analyzer gives a named numeric type, which a package built earlier lacks; the break
       floor already refuses that build (GO2CS3002). The second: golib builds Go's new(T) without reflection, so a
       converted struct is constructed as before and a hand-written one is not. -->
- **[LANDED 3d7aa8fbf1]** A Native AOT publish no longer folds identical method bodies unless the
  project sets `IlcFoldIdenticalMethodBodies`, so its executable is larger than the same publish against 1.26.11.1.
  Set the property to `true` for the earlier size ([Tuning](Tuning.md#native-aot-method-body-folding)).
- **[PENDING claude/i9-aot-nopdb-default]** A Native AOT publish no longer writes a native `.pdb` or `.dbg` unless the
  project sets `NativeDebugSymbols` to `true`; set it to keep them for crash debugging
  ([Tuning](Tuning.md)).
- **[LANDED fb2526882a]** `net/http/httptest`: `(*ResponseRecorder).Result` takes its receiver as
  `ж<ResponseRecorder>` only. Code that holds the pointer `httptest.NewRecorder()` returns is unaffected. C# that
  holds a `ResponseRecorder` value and calls `Result()` on it calls it through a pointer to that value.
  <!-- 2026-11-29 (P4): COORD's ruling 20261129T071952Z (the box-form receiver is accepted; the one public member
       change goes here) and inbox/P4 20261129T091628Z. The method's body holds a range-over-func loop that uses the
       receiver, so the receiver is the box and the `ref ResponseRecorder` overload is gone: one CP0002, suppressed
       in src/core/net/http/httptest/CompatibilitySuppressions.xml on that branch. The rebuild in the first item
       covers compiled code. -->
  <!-- 2026-11-30 (P4): train 21, merge fb2526882a (claude/p4-rangefunc-direct 7906bd9696); the suppression file is
       on master at 4e3850f0b8. -->
- **[QUEUED claude/c1-oq1-internal-marking (tip in its READY post)]** C# that names a type from a Go internal or
  vendored package from outside that package's Go root now gets warning `GO2CS-0022`. A project that sets
  `TreatWarningsAsErrors`, or lists `GO2CS-0022` in `WarningsAsErrors`, sees an error after upgrading from 1.26.11.1.
  Stop naming the type, set `GoInternalPackageWarning` to `false`, or add `GO2CS-0022` to `NoWarn`. Converted Go code
  is never checked.
  <!-- 2026-11-30 (P4): C1's upgrade line (COORD 20261130T115725Z), with the version COORD gave (120148Z: the released
       version is 1.26.11.1, where C1 wrote 1.26.11.4). -->
<!-- 2026-11-26 (P4, owner steer via COORD 11:36Z: "any upgrade notes or warnings can go in their own section towards
     the bottom. Less critical for breaking changes from prior releases since use is still expected to be very low").
     Moved from the top of the entry and shortened to one line each. The D line points at the D bullet under What
     changed; that bullet's sentence on compiled and hand-written C# moved here (2026-11-26). The 11-23 text of this
     section, with its source comments, is kept below for release day, its inner comment markers spelled with a space:
**Upgrading from 1.26.11.1.**

- **[LANDED cb6def82a2]** **Rebuild what you built against 1.26.11.1.** This release changes members that compiled
  code binds: a defined func type is now a delegate of its own, a variadic parameter is golib's `variadic<T>`, and
  `net/http/fcgi`'s `record` type is spelled `Δrecord` (each below). An assembly or nugetgo package compiled against
  go.* 1.26.11.1 that reaches one of them fails at run time with `MissingMethodException` or a similar error. The
  build refuses the combination first: a package built below the new break floor is error `GO2CS3002`, which names
  the package ([Diagnostic codes](DiagnosticCodes.md)). Rebuild against 1.26.11.2, and move each `nugetgo.*`
  reference to its 1.26.11.2 revision.
  <!- - 2026-11-26 (P4): train 10, merge cb6def82a2 (claude/coord-t10-floor a9e098be0c; golib c2b489c27c "the break
       floor moves to 1.26.11.2, the .5 release"): <GoBreakFloor>1.26.11.2</GoBreakFloor> in
       src/core/golib/buildTransitive/go.lib.targets at d6805be2e8. The breaks and their compatibility suppressions:
       D (train 10, d62a18c559), wall E (train 11, 58124df9a9; pushnuget 4c16756345, ba6d705847), fcgi's holder
       (train 12, c46de600d9). Shaped on the 1.26.11.1 entry's first Upgrading bullet. PENDING on the publish, not on
       a merge: the nugetgo sentence holds once the release's nugetgo wave has published. - ->
- **[LANDED 58124df9a9]** **A variadic parameter is golib's `variadic<T>`, and a spread passes the caller's slice.**
  On every converted platform, a Go `...T` parameter is now `params variadic<T>` (read through the alias
  `params ꓸꓸꓸT`), where it was `params Span<T>`. For a spread call `f(s...)` the pack carries the caller's slice
  itself, so the callee's writes into it, and a slice it returns, share the caller's array, as in Go. Before, a
  callee that kept, returned, captured or appended to its parameter worked on a copy of a spread's elements, and the
  caller's slice missed its writes (a lost write in modernc.org/sqlite's row scan). The alias keeps its shape,
  `using ꓸꓸꓸT = variadic<…>;`. Compiled code that calls a converted variadic function must be rebuilt (above). See
  [Slices and arrays](ConversionStrategies.md#slices-and-arrays).
  <!- - 2026-11-26 (P4): train 11, merge 58124df9a9 (claude/p2-wall-e-spread-alias ddff8b8319; inbox/P2
       20261120T121230Z-COORD.md, surface ruling 20261120T135029Z). The text: ConversionStrategies.md, "Variadic
       parameters are packs" and "A spread passes the slice itself"; ConversionStrategies-Reference/
       multi-result-and-comma-ok.md, "The pack is golib's variadic<T>"; behavioral VariadicSpreadHeapAlias and
       VariadicPackPassThrough. - ->
- **[LANDED 07483fc78a]** **An unnamed array literal now reads `array<nint>([1, 2, 3])`.**
  On every converted platform, a Go array literal of an unnamed array type converts to a call of golib's
  `array<T>(…)` over a C# collection expression, where it was `new nint[]{1, 2, 3}.array()`. C# source written by
  hand outside namespace `go` that has `using static go.builtin` and reaches a static member of golib's array or
  slice type, such as `array<T>.Alias`, now fails to compile with CS0119, because the builtin functions `array<T>(…)`
  and `slice<T>(…)` are found first. Write `go.array<T>.Alias` and `go.slice<T>` instead. See
  [Public surface](PublicSurface.md).
  <!- - P1 Tour item 4, READY 2026-11-19 01:50Z (inbox/COORD/20261119T015056Z-P1.md), claude/p1-vp-array-literal
       c9c62bed56. The emitted form: 09efdde4df (converter + golib) and the regen 49a75818de, measured on windows/amd64,
       linux/amd64, darwin/amd64 and linux/arm64. The CS0119 break: docs/PublicSurface.md (63a8fd6037), accepted by
       COORD 2026-11-14 without the priced fix. Named, keyed, sparse and empty literals, and named array types, keep
       their earlier forms (convCompositeLit.go arrayLiteralTakesBuiltin). - ->
  <!- - 2026-11-23 (P1): landed by train 1, merge 07483fc78a (claude/p1-vp-array-literal cc3d1c1d26). - ->
- **[LANDED 098b83f9a1]** **Package `main` keeps its methods in the package class.** On every
  converted platform, a method of a type declared in package `main` is now a member of `main_package`, beside the
  package's functions, as the Go file reads; it was a member of a separate holder class, `mainᴛ<Type>`. A type of
  `main` keeps its holder only where one of its methods has the name of something the package reads bare (a
  package-level name, a universe name such as `len`, an import's name, or a member of golib's `builtin` class),
  which the method would otherwise hide. Library packages keep their holders. C# source written by hand against a
  converted program that names `mainᴛ<Type>` names `main_package` instead.
  <!- - P1 main-holders, owner ruling 2026-11-18 (FLEET 11-19), READY at a2035f6656 2026-11-19 21:12Z
       (inbox/COORD/20261119T211252Z-P1.md; P3's read 20261119T212356Z-P3.md). The rule and the clash list:
       docs/ConversionStrategies.md, "Package main keeps its methods in the package class" (383eeb05c3, b9195efa78);
       the converter 4d22819305 and 3a5109de87; a type a test file adds a method to keeps its holder, a2035f6656. - ->
  <!- - 2026-11-23 (P1): landed by train 1, merge 098b83f9a1 (claude/p1-main-holders ea04c09f95). Dropped the bullet's
       last sentence, "A converted file whose last method sits in a holder now closes it with a bare `}`.": since
       train 4's c1-glyph-methods (027073dd1f, converter 187c6f88d0) no converted file switches into a holder, so the
       sentence no longer describes the emission. - ->
- **[LANDED 027073dd1f]** **A library method's body is now a static method of the package class.** On every
  converted platform, the body of a Go method in a library package is written as Go wrote it, in the package class,
  named with a `⁔` after the Go name (`Add⁔`), its receiver the first parameter. The method with the Go name, in the
  receiver type's method holder (`timeᴛTime`), is a one-line forwarder to it that `package_info.cs` declares, so
  calls, interfaces and method sets read as before and a stack trace shows one frame, named as Go names the method
  (`time.Time.Month`). The forwarders keep the methods' names, access and signatures, so C# source that calls a Go
  method compiles unchanged; the `⁔` body is internal and is not for hand-written code to call. A type of `main` that
  keeps its holder (above) takes the same form.
  <!- - 2026-11-23 (P1): train 4, merge 027073dd1f (claude/c1-glyph-methods 94ec8ab494); the converter 187c6f88d0 ("a
       method with a holder takes the suffix form"), 149dab1f70 (promoted forwarders), the corpus regen 0bf1e9dabf.
       The text: docs/ConversionStrategies.md, "A library method's body stands in the package class, named
       `<Name>⁔`" and "A method named like a built-in does not hide it". - ->
- **[LANDED 0f93005fbd]** **A Go method on a named slice or array type takes the
  generated wrapper member of the same name.** A Go method named `Slice`, `Append`, `ToSpan`, `GetEnumerator`,
  `Length`, `Source`, `Capacity`, `Low`, `High`, `Available`, `IsNil`, `Make` or `Wrap` on a named slice or array type
  (or on a type defined over a named array) now runs when Go code calls it; before, the wrapper's own member of that
  name could run instead, silently when the call fit its parameters. The wrapper member stays reachable through its
  golib interface, e.g. `((ISlice)s).Capacity`; an array's `Slice`, which no interface declares, becomes `ΔSlice`. A
  type named like one of those members now converts as well. C# source written by hand that called such a member on
  such a type calls it through the interface instead.
  <!- - R7 seat 1 (COORD 212140Z, the name-collision campaign; P3's read inbox/COORD/20261122T061749Z-P3.md, its wording).
       The rule: ISliceTypeTemplate / IArrayTypeTemplate / IArrayViewTypeTemplate ClaimableMembers, bf8153dbb8; the
       guard GenTests NamedSliceArrayClaimedMemberTests; behavioral NamedSliceMethodShadow b5c2b6b7a2. Census by the
       generator over src/core's 4126 generated slice/array/struct wrappers: the only claiming types are hash/fnv's
       sum128 and sum128a (Clone, claimed before this seat). sqlite-cs's modules and typescript-go, by the syntactic
       census: no slice or array type claims a listed name. - ->
  <!- - 2026-11-23 (P1): landed by train 4, merge 0f93005fbd (claude/r-r7-slice-array 59c61e4734). The member list read
       again at 97cca467a2 from ISliceTypeTemplate.ClaimableMembers (it also lists Clone, claimed before this
       change). - ->
- **[LANDED 11f0a5dde1]** **The same holds for named channel, map, numeric,
  string and pointer types.** A Go method named `Capacity`, `Length`, `IsClosed`, `IsUnbuffered`, `Receive`,
  `Received`, `Receiving`, `Sending`, `Make` or `GetEnumerator` on a named channel; `Length`, `IsNil`, `Count`, `Make`
  or `GetEnumerator` on a named map; `CompareTo` on a named number; or `Length`, `CompareTo` or `GetEnumerator` on a
  named string now runs when Go code calls it, and the type still ranges, selects, sorts and measures as Go's does. A
  type named like one of its own wrapper's members converts as well, a named pointer type included: `type Value
  *[3]int`, `type of *point`. The member stays reachable through its golib interface where one declares it, e.g.
  `((IChannel)ch).Capacity`, and becomes `Δ<name>` otherwise (`ΔIsClosed`); a pointer type named `Value` reads its
  pointee through `Value‿`. With `-uco=false`, a channel whose type declares one of those methods is sent to and
  received from with the default mode's operators. Slicing a named pointer to an unnamed array (`type P *[3]int`,
  `p[1:]`) also converts now. C# source written by hand that called such a member on such a type calls it through
  the interface instead.
  <!- - R7 seat 2: GenTests NamedChanMapNumericClaimedMemberTests (red b6733d8a1a); behavioral NamedChanMapNumericShadow;
       go2cs TestNamedChanMethodModeSpelling; the fix 62f1816922. Census over std at go1.26.11 through go/types, four
       targets (windows, linux, darwin amd64; linux arm64), 966-968 packages each: the only claiming types are net/http
       Header, net/textproto MIMEHeader and net/url Values (Add, Set: claimed before this seat), no named pointer or
       channel carries a listed name, and no site slices a named pointer to an array. - ->
- **[LANDED 1c9c6a224e, da3273f975]** **golib's `GoFrame` is a plain struct, not a `ref struct`.** `GoFrame` holds
  the deferred calls of one call of a converted function. The C# compiler no longer refuses a copy, a store, boxing or
  a capture of it; the source generator does, with error `GO2CS0016`, which names the site. A frame may only be a
  local initialized to `default`, a `ref` parameter or argument, or the receiver of its own members. The rule also
  runs where `RunAnalyzers` is `false`, and cannot be turned off. With `RunAnalyzers` set to `false`, one part is not
  checked: a use that binds only with code another source generator writes, such as a `defer(…, ref ᒐ)` whose lambda
  names a generated member, because the analyzer that checks those uses does not run. F# and Visual Basic get no
  check. Hand-written C# that follows the converted `defer` pattern keeps the frame a local of its function and passes
  it only by `ref`. See [Public surface](PublicSurface.md) and [Diagnostic codes](DiagnosticCodes.md).
  <!- - 2026-11-23 (P1), CQ-6: the ref-struct drop 1b8cc2658c (with 95165eb212), landed by train 3, merge 1c9c6a224e
       (claude/g-mn-proto-b1 1cfee4a63e); GO2CS0016 (GoFrameRuleGenerator) and its analyzer net (GoFrameRuleAnalyzer)
       landed by train 3, merge da3273f975 (claude/h-mn-origin-table 1fc98cd07c). The caveat: GoFrameRuleAnalyzer's
       remarks ("A project that sets it keeps the generator's rule and loses only this net"), the GO2CS0016 row of
       DiagnosticCodes.md, PLAN-public-surface-stability.md (item 8, 2026-11-20). Disclosed in PublicSurface.md, tier 2,
       in the same pass. - ->
- **[LANDED e25362aedc, 528c057cfa]** **A Go name spelled with a letter go2cs uses in generated
  names refuses its package.** A package that declares an identifier spelled with one of those letters (`Ꮡ`, `ᴛ`, `ж`
  and the others), or a `Δ` name equal to one go2cs generates in that package, stops with error `GO2CS2015`, which
  names each identifier: such a name could bind silently to a generated one. Every other `Δ` name converts, and a
  struct field, method or type whose name starts with `Δ` keeps its Go name in reflection, encoding and `fmt` output.
  Rename a refused identifier ([Diagnostic codes](DiagnosticCodes.md)).
  <!- - 2026-11-24 (P2, .5 Δ cure seat claude/p2-delta-go-name): the cure retires the Δ-led field, method and type arm
       and its KnownIssues entry (#delta-led-field-method-type-refused); this entry's link pointed there. Text
       adjusted to the cured state; P4 owns this file and may reword. - ->
  <!- - 2026-11-23 (P1): train 4, merge e25362aedc (claude/i9-marker-glyph-refusal b1105e20a5); the refusal a0806c5d38,
       the folds 577eb7138e, 7286bd1e0e, b1105e20a5; behavioral DeltaNameEdgeCases 1cea7c8bdb. The text: the GO2CS2015
       row of DiagnosticCodes.md and KnownIssues.md "A Go struct field, method or type whose name starts with `Δ`
       refuses its package". - ->
- **[LANDED 27edc19447]** **One C# type for each anonymous Go type in a package.** A Go struct or interface type
  written without a name now becomes one C# type in each package, which every site that spells it uses, so some
  generated names a hand-written C# file could have named (`Box_T`, `pair_T`) are gone. Those names were never a promise:
  [Public surface](PublicSurface.md) now lists them as names that can change in any release. Name the declared Go
  type instead.
  <!- - 2026-11-23 (P1): train 2, merge 27edc19447 (claude/p4-lift-dedup 29f9c49496); the converter bdaa9df223 ("one
       lift per anonymous type; a public site reuses a lift declared public"); COORD ruling 2026-11-20 on board (jj),
       cited in PublicSurface.md tier 3. - ->
- **[LANDED c7cba87148, c46de600d9]** **A Go type named `record` is spelled `Δrecord`.** At the start
  of a C# member, `record` begins a record declaration, so a Go type declared with that name now takes the `Δ` prefix,
  like other names C# reserves. In the converted standard library this renames `net/http/fcgi`'s `record` type, and its
  method holder `fcgiᴛrecord` becomes `fcgiᴛΔrecord`. C# source written by hand that names the old spelling names the new
  one. See [Shadowing](ConversionStrategies-Reference/shadowing.md).
  <!- - 2026-11-25 (i9): owner ruling COORD 020915Z ("Δrecord, as ruled"); the seat claude/i9-alias-keyword-escape
       bf4cc3a23d; release-smoke's binary-compatibility guard read the holder's CP0001 on the train 12 union (417fd87146,
       run 45583774592), suppressed in src/core/net/http/fcgi/CompatibilitySuppressions.xml (COORD 2026-11-25T12:24:43Z). - ->
  <!- - 2026-11-26 (P4): landed by train 12, merges c7cba87148 (claude/i9-alias-keyword-escape bf4cc3a23d) and
       c46de600d9 (claude/i9-t12-fcgi-suppression 60dd63d952). - ->
-->

---

## README NEWS block, held for release day

<!-- 2026-11-23 .5 docs pass (P1), UX-2: the docs/README.md NEWS block for this entry, written ahead on the 1.26.11.1
     precedent (3f0edb682a, the README block beside the NEWS entry). It stays here, not in docs/README.md, until the
     release-controls commit on release day, as the entry does (header comment above). On that day it replaces the
     1.26.11.1 block (its heading, HELD comment and paragraph; the "All announcements" line stays), and "November XX",
     "X.X.X.X" and the anchor's "november-xx" become the release's date and version, as in the entry's heading. The
     anchor below is the entry heading's, as kramdown derives it. It quotes no roster figure (check-roster-format 2e). -->

```markdown
## 📰 NEWS — TITLE PICKED AT RELEASE

<!-- HELD for release day with the NEWS.md entry (the .2 and .4 precedent): "November XX" (the month too), "X.X.X.X",
     the title and the anchor become the publish date, version and the owner's title as the last change before the
     release tag. The paragraph follows the entry's lead; drop the M:N sentence if G's rows miss the release. This
     block quotes no roster figure (check-roster-format 2e). -->
**November XX, 2026, NuGet X.X.X.X.** Goroutines can run on a small pool of threads, as Go runs them, in an
experimental build that is off unless you opt in. A variadic parameter passes the caller's slice itself, as Go
does, and `go2cs -cgo` combines with `-tests`, so a cgo package's own Go tests convert and run.
[Full announcement](NEWS.md#november-xx-2026--title-picked-at-release).
```
