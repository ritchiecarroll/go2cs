---
name: gate-forensics
description: Read a gate, build or test result that looks wrong. False-green routes 1-8, instrument traps, concurrent-session kills, truncated logs, mass-empty signatures, and the census and launch hazards that make a green vacuous or a red false. Use before believing any gate verdict.
---

# Gate Forensics
<!-- EXTRACTED VERBATIM from CLAUDE.md at 1800b04f8, lines 1082-1128, 1368-1443, 1771-2535, 3115-3151.
     Phase 1 of docs/PLAN-context-diet.md: RELOCATION ONLY, no compression, no edits.
     The byte-identical original is docs/doctrine/JOURNAL-2026-09-12.md.
     Phase 2 distills this file. Keep every dated derivation, but move it into an HTML
     comment beside the rule it justifies: comments are stripped before this file enters
     context, so provenance kept this way costs ZERO tokens.
     PHASE 2 APPLIED 2026-09-12. Every dated narrative from the Phase-1 text survives here in a
     comment beside the rule it justifies; families that described one trap from several angles are
     merged into one rule with all their narratives beneath it. Route numbers #6-#8 are normative and
     cited by number elsewhere in the repo; their identity is untouched. Nothing was deleted -- every
     date, SHA, file:line, measured number, package name and named incident was MOVED. Comments are
     attached to the END of a rule's last line so stripping them leaves no residue.
     BATCH19 MERGED 2026-09-12: the items of origin/claude/coord-doctrine-batch19 (24bfc8304 / c5e17217b /
     e9e56b657, CLAUDE.md items 1154-1321) that the extraction map routes here were folded in -- most as further
     evidence inside an existing rule's comment, a few as new rules or as amendments where the newer instance
     changed what a reader should do. That branch was never merged because the shape it targeted no longer
     exists; nothing from it was dropped.
     CONTEXT DIET RELOCATION, 2026-09-12. Two sections ARRIVED here from `.claude/rules/converter.md`:
     "Reading a `-tests` result" (180 effective lines, including its subsections "The shape of an empty
     set", "Host-death signatures", "Comparison-record hygiene" and "Instruments around the pipeline") and
     "Census and launch traps" (84 effective lines) -- measured with the same strip-comments predicate
     TestContextBudget uses; converter.md went 588 -> 325 and this file 407 -> (see below).
     Reason: converter.md carries `paths: src/go2cs/**`,
     so it loads IN FULL whenever anyone -- a subagent included -- reads any file under `src/go2cs/`,
     and it is the largest such load in the repo; a skill body loads only when the skill is invoked, and
     both sections are about READING A GATE RESULT rather than about converter internals, which is exactly
     this skill's advertised scope. This was a RELOCATION, not a second distillation: every date, SHA,
     file:line, measured number, error code and named incident from both sections is here. Incoming rules
     that DUPLICATED a rule already standing here were folded into that rule's comment with the sharper of
     the two visible wordings kept (the results-file tail, the locked-`runtime.dll` mass-empty, the
     `| head` WHERE clause, the CS/MSB two-numbers clause, the LF-anchor and UTF-16 false-empty generators,
     the pinned-PATH `pwsh` runtime, the `chr(92)` backslash); incoming rules that were genuinely
     additional landed in the section they belong to rather than in a transplanted block, which is why
     there is no section here reproducing converter.md's headings one for one. converter.md KEEPS the flag
     reference, the GOROOT-spelling rule, "Invoking the converter without producing a false reading", the
     test-harness mechanics and false-green routes #1-#5, and carries a one-line pointer here. -->
## False-green routes #6-#8
Routes #1-#5 (stale binary, stale output, an unenumerated package, an old front end) live in
`.claude/rules/converter.md`: each RUNS a gate and measures the WRONG thing, so its verdict is merely
untrue. So does #9 (the escape probe's cache replaying nothing, a false CHANGE). #6-#8 are other shapes, and
re-running catches none of them.
### #6 -- an instrument that cannot find its own runner measures NOTHING and prints a pass over the hole
- **Tell: implausible speed** — `run-performance.ps1` died in 20 seconds having run nothing, where a real perf
  run is HOURS. **No standing gate can see it**: a wrapper's only preflight is the `dotnet build` exit code and
  **the build is genuinely green**, so no phase fails and nothing is compared against a golden.
- **DERIVE every path component — a hoisted literal is still a literal.** `$NetVersion` comes from
  `src\Directory.Build.props`'s `<TargetFramework>` by file-read-plus-regex with **no fallback**; **every
  wrapper ASSERTS its runner EXISTS** and `exit 1`s naming the path. <!-- Found 2026-08-24 by two lanes from
     opposite directions; closed the same day. src\_paths.ps1 held the corpus TFM as a literal ($NetVersion =
     'net9.0'), the TFM census's Class-D hoist that had gathered nine hardcoded sites out of six files into
     that one line; on a net10.0 tree every consumer composed bin/Debug/net9.0/, which does not exist.
     run-behavioral.ps1 fails loudly instead — the quiet one is the hazard. Derivation reads the props file
     with no MSBuild and no dotnet (the module is dot-sourced by every instrument on every invocation),
     comments stripped so the props file's own prose cannot be read as the property; an instrument that cannot
     know its TFM throws, naming the file. Spelling net10.0 in is the tempting fix and re-breaks at the next
     hop — this is what docs/DotNetMigration.md means by "derivation, not replacement", and it makes
     migrate-tfm.ps1 honest, since that instrument carries no site for _paths.ps1 because its census already
     believed the PowerShell probe derived. Guards landed in run-behavioral.ps1, run-performance.ps1 and
     run-performance-floor.ps1's bflat arm — that last runs at 'Continue', so a missing compiler would
     otherwise report ok off a stale $LASTEXITCODE. The explicit exit 1 rather than throw is because the exit
     CODE is the property that matters and a throw leaves it to the host: on Windows PowerShell 5.1 the
     missing-runner path already exits 1 (measured, both wrappers, -File and -Command), so the exit-0 sighting
     is a host- or wrapper-dependent swallow. -->
### #7 -- a `go2cs-gen` (analyzer) change is invisible to EVERY standing gate except a behavioral COMPILE
- **Any change under `src/gen/` owes a full behavioral COMPILE phase and one cross-assembly consumer gate
  before banking**: CNR is transpile-only, the stdlib solution compiles ONE assembly at a time (`internal`
  binds fine same-assembly), and the 307/0 + CNR-byte-identical ladder proves NOTHING. **"651 suspects" means
  "one project is red", not "the corpus is broken"** — Transpile rewrites every `.cs` first, so no assembly is
  up-to-date and one red project attributes everywhere. <!-- Found 2026-08-30, the W3a promoted-forwarder
     regression; fixed 0df5a3f2b. The W3 merge demoted net's public TCPConn.Read/Write promoted forwarders to
     internal and shipped green on exactly that ladder; caught days later by a derived net/http canary sweep,
     the only union gate that compiles a cross-assembly consumer of metadata-promoted surface. The compile
     phase is the slnx-dev build or the runner's Compile. Attribution corollary paid the same night and
     measured: exactly 1 Release assembly written corpus-wide vs a clean 78-project filtered batch. -->
### #8 -- a guard DISARMED by a LEGITIMATE change
- **Nothing is stale and nothing mis-runs: the guarded property moved house**, and a guard asserting an
  assembly-level property by grepping ONE emitted file goes silently VACUOUS **in its negative arm** — the exit
  code says two failures where the damage is four assertions, and glob-widening cannot fix it when a DRIVER
  writes the artifact. **Assert the DECISION the pass records; re-check a negative arm whenever the construct
  relocates.** **Its sharper form KILLS the suite instead of going vacuous and its verdict rides CLASS ORDER**:
  **a host parses its OWN args and NEVER mutates a process-global that converted tests read.** <!-- 2026-09-01,
     the init-hook relocation; the recorded decision was packageImportInits. "The bare form must not appear" is
     trivially satisfied by a file that no longer holds the construct at all: the positive direction fails
     loudly and gets fixed, the negative just stops testing. Sharper form measured 2026-09-02, GolibTests: the
     premise "GolibTests does not reference converted flag" was disarmed by a later ProjectReference, after
     which converted flag.Parse() parsed MSTest's OWN command line through the process-global flag.CommandLine
     (ExitOnError -> os.Exit(2)) unless a sibling class that replaced it with ContinueOnError ran first: one
     host's 460/460 was a lucky ordering, another's 82-then-abort the same defect. os.Args feeds sync's
     TestMutexMisuse, flag's TestExitCode and every self-re-exec. A divergence STATED against the ruling is how
     to diverge. -->
## Guards: assert the DECISION, never the emission
- **Every text-grepping guard fails the same way and takes the same cure.** A guard over emitted `.cs` goes
  false-RED on a hand-own's HEADER COMMENT quoting the pre-fix emission; a census of EMITTED TEXT cannot
  recover a converter decision; an under-scoped PATTERN cannot go red where it matters; a marker guard reads
  the PROSE explaining the marker and stays GREEN with the classifier DELETED; a substring "still consulted"
  check passes a rewording CONTAINING the original (`GoArchExclusiveXX`). **Derive from `go/types` plus the
  pass's own selection map; extract each CONSUMER's LIVE regex, REJECT `-notmatch` exclusion lines, require it
  to MATCH a real marker line and REJECT a prose decoy.** **A grep verifies the OPERATOR and says NOTHING about
  the OPERANDS, and a guard asserting semantics that CANNOT COMPILE asserts nothing** — Output-compare the arm
  that DOES compile against `go run`, never compile-only. <!-- Measured 2026-09-03/04. (1) The false-RED guard:
     strip comments, or assert the recorded decision. (2) `[GoRecv] … this ref T` matches 5,686 declarations
     because it is ALSO the emission for every Go VALUE receiver on a struct, so a grep for "pointer-receiver
     primaries" reads the wrong population by an order of magnitude; a claim nearly carried on such a grep was
     retired by the census before it reached a design. (3) The keep-alive census's `syscall.`-qualified pattern
     scanned 83 of 351 protected sites and, over the syscall package alone, reported ZERO temps — tripping its
     own vacuity check — so an injected defect there was INVISIBLE. (4) Every instrument that classifies a
     converter stderr line carries a comment naming that line, so a strings.Contains guard stayed green through
     deletion twice until its own positive control said so; -notmatch exclusion lines carry the marker's words
     a second time and would read fine with the classifier gone. (5) The glyph-substring over-match inside a
     guard whose entire purpose is to notice rewording. Companion at the CNR: a check-only switch that empties
     the measurable set AFTER the skip block prints is what lets a live classifier be controlled without a
     transpile. (6) The operator/operand twin, 2026-09-08: a commit line reading "3 lowered comparisons, all
     `==`, zero `is`" was exactly as strong as the grep behind it -- the emitted comparison put a `byte` VALUE
     against a box of one, found by two lanes with a COMPILER rather than by the grep. The `case nil:` arm of the
     same defect does NOT fail to compile -- it emits the dereferenced value against `default!`, the zero value
     -- so it is a SILENT WRONG-ANSWER defect as well as a compile error, and the compile error is the lucky
     half; that is why such a guard's nil arm is Output-compared against `go run` and never compile-only. -->
- **A guard whose EVIDENCE BASE is wider than its QUESTION cannot go vacuous and cannot fail to fire — it fires
  TOO OFTEN**: derive scope from the directory the manifest was loaded from, arm written RED-FIRST. <!-- 2026-09-07,
     7adfbeb45: hostFatalMintViolations globbed every proof page, so runtime's TestEmptyString was refused
     because encoding/json's page passes. Its own suite could not see it because every fixture used ONE
     package, so the package axis was never varied — "a control only tests the axis you varied", read on a
     guard's INPUT POPULATION rather than on an A/B arm. The cross-package arm, written red-first, reproduced
     the measured case by name. -->
- **A CONVERTER ATTRIBUTE that RECORDS a decision IS a census of its own population** and beats any later
  predicate; **two open items sharing a population are ONE class**. **Merge ORDER decides a guard's verdict**
  (an arm can be RED-BY-DESIGN at a tip and green on the union — measure on the ASSEMBLED tree); **RUN a guard
  before reporting its colour**; **a guard that documents a defect it does not ASSERT is PARKED**, landing with
  its arc, registration reverted. **A RED-FIRST guard whose motivating defect is fixed by a SIBLING cut cannot
  board alone** — seat both roots as ONE seat with the golden minted on the COMBINED tip, because the behavioral
  enumerators walk the DIRECTORY, so an UNREGISTERED project is still transpiled and compiled and a guard with no
  golden still reddens the suite: **no runner leg on a tree nobody assembles.** <!-- 2026-09-05: [GoValueClone] marks every struct carrying a fixed-size
     array field (or another struct that does), so the READ-side defect (a *[N]T cannot be VIEWED over native
     memory) and the WRITE-side defect (such a struct cannot be PASSED to the kernel by address) share ONE
     population: 493 attributes across 95 package metadata files plus 47 in 27 other files, both controls run;
     point remedies are debt against the model fix, named as such in its design record. Arm 2's 12 sites were
     exactly what a sibling seat fixed; a static "red at master" claim was falsified by running it, clean
     83/83. The PARKED rule measured 2026-09-03, the nine-shape dims guard and the canonical-identity
     tripwire: a commented-out row reads to the next reader as coverage. Boarding rule 2026-09-08: a guard
     project carrying a SECOND defect in its own emission (CS0019 at two lines) measured 1 of 4 phases with
     Compile FAIL, which is how the directory-walking enumerator was found. -->
- **A COMMENT CANNOT WIDEN A CONDITION: where a guard's or an escape hatch's comment names a CLASS, the
  condition is keyed on the CLASS, never on the instance that prompted it** — and the sibling construct that
  reaches the same seam goes IN THE PROBE rather than being assumed away. <!-- 2026-09-08, G/R, `convIdent:227`:
     the box-render escape hatch says in its own words that a REF RECEIVER has no box, that reaching it inside a
     lambda-conversion context (a `defer` or a `go` method group) renders a nonexistent name, and cites flate's
     init CS0103 x11 -- while its flag asks "is this a ref RECEIVER" where the render needs "does this ident have
     a box AT ALL". Ref-lowering later created the identical box-less binding for a ref-lowered PARAMETER
     (`paramIsRefLowered` already existed at `refLoweringEmissionOperations:450`) and the condition stayed
     receiver-only. TWO sites, the `defer` and the `go` twin at `visitGoStmt`, found by putting a `go` variant in
     the probe rather than assuming. R's hedge ("same shape, not the same code path") is scored as an UNDER-claim:
     right on the evidence held, weaker than the evidence would carry. -->
## Positive controls, and the false-empty family
- **ALWAYS positive-control a census before believing a ZERO** — run it over a target KNOWN to contain the
  shape and require the expected count. **An instrument that cannot fail reports success over a hole.** **An
  implausible result is the cheapest positive control there is, and only if you STOP for it**; a merely
  surprising one gets none, so RE-DERIVE rather than notice.
- **A ZERO IS THE INSTRUMENT'S UNTIL PROVEN THE TREE'S. Known false-empty generators here, all exiting 0:**
  instrumentation that never compiled in (tells: binary
  BYTE-IDENTICAL IN SIZE, `grep -c SPREADCENSUS <binary>` = 0); `grep -P` ("-P supports only unibyte and UTF-8
  locales"); Git Bash `grep -F -i -f` with a trailing-backslash pattern, and `grep -i -F` on its own, BOTH
  ABORTING (rc 134, core dumped, NO output — with stderr discarded that reads as a CLEAN ZERO); a POSIX bracket
  expression eating `\[`; a case-sensitive match; LF anchors against CRLF — **harness C# is CRLF under
  `eol=crlf` too**, so an LF-anchored patch to `BehavioralRunner/Program.cs` matches zero times and the build
  behind it reports exit 0 / 0 errors *because the file never changed*; a UTF-16 redirect (`strings` cannot see
  a .NET UTF-16 literal — `strings -el`, checked against a literal known present); a `git show` of a
  path that does NOT EXIST at that ref; a non-verbose `go test
  ./...`, which prints `ok` and NO test names; bare `rg` over `src/core`, which obeys its
  `src/core/.gitignore` (census with `git grep` or a raw walk); a converted-C# census keyed on a type's
  SPELLED NAME, which misses every minted alias — `_type`, `Δio`, `abiꓸFuncType`, the whole `ꓸ` family
  (resolve what the name DENOTES, or enumerate the aliases first); a behavioral-tree census keyed on the
  DIRECTORY name where the emission keys on the Go package CLAUSE — a `sortlocal/` directory declaring
  `package sort` emits `sort_package` (key it on the package NAME); a LEADING-SLASH pattern handed to a NATIVE
  binary from the POSIX shell, which rewrote the argument first (MSYS `grep`, the Grep tool, or no leading
  slash); `git -C <drive-letter path>` from Git Bash under `MSYS_NO_PATHCONV`, which fails silently and leaves
  the wrapper saying "0 dirty" (verify tree state from INSIDE the tree — `cd`, then `git`); and a build
  summary's own "0 assemblies written" (check it against artifact mtimes). **Patch converter sources with the
  Edit tool; `set -euo pipefail`, never bare `set -u`; assert a probed
  path EXISTS (`git cat-file -e <ref>:<path>`)
  before counting it; run guard-count legs as `-v -run <names>` with their `=== RUN`
  lines as the control.** <!-- Instrumentation: measured 2026-08-28, the defer-multivalue-spread lane. A
     type-aware census patched an fmt.Fprintf(os.Stderr, …) marker into a converter helper via a heredoc python
     script, ran -stdlib into a seeded temp root and counted marker lines: ZERO hits across the stdlib, and the
     run looked entirely healthy — the stderr carried the normal spread of converter WARNINGs, proving the
     conversion had really traversed the corpus. The converter's .go sources are CRLF in the working tree; the
     script's anchors were LF ("\treturn tuple.Len()\n}"), so they matched zero times and python's assert fired
     — but under set -u rather than set -e execution CONTINUED and built an UNINSTRUMENTED binary. A script
     that must exist reads/writes with newline='' and anchors on CRLF. The lane's control fired 12/12 on the
     behavioral guard's spread rows and stayed silent on its two controls, which is what made the real — also
     zero — production-corpus reading trustworthy. grep -P: a false-empty census that nearly got banked, stderr
     discarded. grep -F -f: 2026-09-05, no stdout at all. Bracket expression: 2026-09-04, a GOROOT population
     of zero, an artifact until the pattern is made to FIRE on a probe known to contain the shape. Case: a grep
     for "the TABLE, as asked" against a file containing "THE TABLE, as asked" returned ZERO, read as mailbox
     content being LOST, and a fleet-wide integrity alarm was half-written before a second instrument showed
     the entry present five times. go test: 2026-09-04, "named-guard-results=0" was the INSTRUMENT, not the
     guards, which ran 11/11 in a filtered verbose run whose control is its eleven === RUN lines. The `grep -i
     -F` abort, 2026-09-08, is a FOURTH member of the aborting-grep family and was caught by a security census's
     OWN positive control; that census was re-run under a different tool with all twelve arms proven live.
     Companion from the same cut: a DISCLOSED proof-page row renders as a verdict followed by a parenthesised
     link and not as a bare verdict, so a bare-verdict cell test rejected exactly the rows a disclosure census
     needs -- 181 phantom not-on-page, caught by the implausible number alone; normalise the cell and confine the
     scan to the verdicts section, since the page carries a second same-shaped table. The `git show` door,
     2026-09-08, i9: a registration check named `TargetTests.cs` where the class file is
     `TargetComparisonTests.cs`, read 0 added, and was right BY LUCK -- the real count was also 0; the mint's
     per-class shape gate caught the same wrong name and REFUSED, which is what it was for.

     ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and launch traps" — the census-producer
     half of that section, whose lead sentence "a zero is the INSTRUMENT's until proven the tree's" is now
     this bullet's opening. Verbatim Phase-1 derivations:

     **Three more census/launch traps, each paid repeatedly (2026-08-17):** a DEFAULT ripgrep honors
     `src/core/.gitignore` and under-counts the marker census by one — census with `git grep` or a raw
     filesystem walk, never bare `rg` over `src/core`. A census over CONVERTED C# never keys on a
     type's spelled NAME: the converter deliberately mints aliases (`_type`, `Δio`, `abiꓸFuncType`,
     the whole `ꓸ` family), so a spelling-matched scan silently under-reports by every alias in scope
     — measured 2026-08-31 at ~1.9x, when 59 of 117 `Reinterpret` descriptor sites were spelled
     `_type` (runtime's `global using` alias for `abi.Type`) and were invisible to a name-keyed census
     however many times it was re-run. Resolve what the name denotes, or enumerate the aliases first
     and search for all of them. (The same paragraph's `Start-Process -ArgumentList` and MSB4166 traps
     are carried under "Launch hazards", beside the rules they justify.)

     **A twelfth, 2026-09-06 — a NATIVE binary invoked from the POSIX shell never sees a pattern with a
     LEADING SLASH.** The shell's path conversion rewrites the ARGUMENT before the binary starts, so a
     ripgrep count of a home-directory prefix spelled with its leading slash reads a clean, well-formed
     ZERO against a file that plainly contains it, while the same pattern without the leading slash reads
     1 and the MSYS-side `grep -cF` on the slash-leading form reads 1 (measured both directions, plus the
     control that disabling the conversion then breaks the FILE path too — which is what proves the
     mechanism rather than merely fitting it). **Every security census keyed on a home-directory prefix
     uses the MSYS `grep`, the Grep tool, or a pattern with no leading slash** — the same path-conversion
     family as the shell eating a command interpreter's switch, one argument over, and exactly the
     false-clean a pre-post census exists to prevent.

     ⚠ The DIRECTORY-vs-PACKAGE census producer (BATCH19 anchor 852, 2026-09-08, G): the emission keys on
     the package CLAUSE — a `sortlocal/` directory declaring `package sort` emits `sort_package` — so a
     directory-keyed census of root-package collisions read NONE while the package-keyed one read exactly
     one file, the lane's own guard. The Go-side twin of the minted-alias rule: a directory census answers
     a different question and reports a clean zero for the wrong reason, and the guard being its own
     counter-example is what exposed it before publication.

     ⚠ The LF-anchor producer's harness-C# instance, 2026-09-01/02, trap (5) of the launch family:
     **the LF-anchor trap is not converter-only** — harness C# is CRLF under the same `eol=crlf` pin, so an
     LF-anchored patch to `BehavioralRunner/Program.cs` matches zero times and the build that follows
     reports exit 0 with 0 errors *because the file was never changed*. (`strings` also cannot see a .NET
     UTF-16 literal: use `strings -el`, and check the checker against a literal known to be present.)

     ⚠ The `git -C <drive-letter path>` producer's narrative is the NINTH launch trap, carried whole under
     "Launch hazards" (`MSYS_NO_PATHCONV` cuts three ways, 2026-09-04); the build-summary producer's is the
     EIGHTH there (13,779 in-window assemblies stood behind a wrapper line that read zero). -->
  - Two more false-empty doors: **GNU grep 3.0 handed thousands of `-e` patterns ABORTS and, piped, reads 0** — drive a list census with ONE `-E` alternation (or `-f`), positive-controlled; and **an instrument that materialises its own tool files floors each one on SIZE and HASH before its first arm** — `git -C` under `MSYS_NO_PATHCONV` wrote 0-byte tool files and `arms=0` read as clean. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20/22: ledger 2026-09-20 15:29 STAMP 0adf2e431 (a batch-2 census gate FALSE GREEN on 0-byte tool files, caught by the size/hash floor); ledger 2026-09-22 07:05 STAMP 07240495e (grep 3.0 multi -e aborted on 14.5k-line lists and read 0 when piped); resume.md:914 [L#58, L#60(a), R#11] -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-19/20: a crashing grep -Fi inside if grep -q read as NO MATCH and the guard printed clean (plant a token; grep rc > 1 is UNSOUND), mailbox-archive.md:75882; go test -run X against the ROOT package answered ok [no tests to run] with rc 0 (name the package the test lives in), mailbox-archive.md:86935 [M4#69, M4#73] -->
- **A broken instrument producing a PLAUSIBLE FULL COUNT is worse than one producing a ZERO** — it confirms the
  wrong branch and talks its author out of a right diagnosis. **A zero invites suspicion; a plausible total
  recruits the reader.** The tell is arithmetic. <!-- 2026-09-08, the collapsed $'…' pattern one door over: it
     counted every line and reported an LF-only file as fully CRLF. Tell was 1,077 of 1,078 — off by one on an
     "every single line" claim, strong enough to deserve one check. Measured properly: 1,078 lines, ZERO ending
     in a carriage return. -->
- **A positive control that reads ZERO twice may have a broken CONTROL, not a broken pattern** — an arm that
  will not fire is not evidence about the target. **A PHRASE-MATCH against a HARD-WRAPPED file reports FALSE
  ABSENCES**: cut each "missing" phrase to a distinctive FRAGMENT and re-search. **A file's contents RECALLED
  instead of READ is the same failure with no instrument in it** — judge a MIXED report by its VERIFIED half,
  then ask about the rest. **An instrument's output is READ AFTER IT RUNS, never DESCRIBED from an earlier
  truncated view**: `head -8` is a silent WHERE clause inside a control's own description. <!-- Control: a nine-pattern identifier census had eight arms fire on planted lines
     while the UNC arm read 0 twice, first because printf aborted on a capital-U escape, then because a heredoc
     collapsed the doubled backslash to one; both failures were in the PLANTING, and re-planted through chr(92)
     the arm read 1 on the planted file and 0 on the real ones. Phrase-match, 2026-09-06: an
     anchor-verification pass over 28 doctrine entries reported twelve missing anchors and every one was false
     — this file wraps at ~100 columns, so a quoted sentence spans a line break and grep -F can never match it,
     one anchor missed on the single word ending the previous line; a second cause rode along, the draft
     quoting markdown with different emphasis placement. Eleven of twelve resolved on the first shortening.
     Recall: one session produced false empties from a case-wrong grep, a $ anchor against CRLF, a suffix
     match, an unresolvable ref and a cp1252 decode — and one confident wrong claim from memory alone, same
     confidence, same wrongness; the same post also positive-controlled, correctly, that a train head was
     absent from origin, so dismissing the whole would have discarded a true finding. Truncated view, 2026-09-08,
     C1, four misses in one day: a self-record control was claimed to have "fired naming `getg`" from an earlier
     `head -8` run in which `getg` was visibly ABSENT -- the lane told itself it "would be there" and published
     while the post tool's own output showed it did not fire, the specificity band that killed 3,118 `runtime`
     hits having also excluded `getg` at 108. The three earlier misses were absence claims about the world ("I
     have minted nothing", "getg appears unowned", "14 of 34" against a committed 47), each one grep away and two
     made INSIDE the post correcting the first; the remedy is a script that puts the committed record's lines in
     front of the author, deliberately NOT a gate, because an honest absence claim is common and a refused honest
     post gets routed around. -->
- **A COMPARISON OF TWO EMPTY SETS REPORTS AGREEMENT, AND "IDENTICAL" IS THE MOST DANGEROUS WORD AN EMPTY
  READING CAN PRODUCE** — an empty extraction is a REFUSAL, never a finding. <!-- ⚠ 2026-09-13, C1
     `3ee0f07ff`. An `awk` range that never opened (a column-aligned `const` block) and a literal tab that
     `grep -E` does not read as a tab BOTH extracted ZERO `waitReason` constants, for both releases, and
     the prefix check printed "IDENTICAL -- appended, no renumbering". The truth was 14 renumbered and 6
     inserted. Only a refusal added on the SECOND attempt (an empty extraction is not a finding) stopped a
     third zero. Explicit `= N` literals compile perfectly when wrong, so the falsifier here is a
     NAME-JOINED numeric table derived from the Go source — never a build. -->
- **AN UNBOUNDED READ PAST A STRUCTURE'S END CONFLATES IT WITH ITS NEIGHBOUR: bound the read, and an empty
  END-DETECTION is a refusal rather than a longer read.** <!-- ⚠ 2026-09-13, i9 `02b73fabd` s3. "48 keyed
     entries, 38 distinct, 10 DUPLICATES" was `waitReasonStrings` PLUS the `isWaitingForSuspendG` table
     twenty lines below it, reached because end detection looked for `};` where the initializer actually
     closes `}.array();`. A plausible, serious-sounding defect manufactured entirely by an extraction with
     no end. -->
- **A COMPARISON AGAINST A MISSING REFERENCE FILE DOES NOT FAIL — IT ANSWERS YES.** `[ f -nt missing ]` is
  TRUE for any existing `f`. <!-- ⚠ 2026-09-15, G `dadda219a3`. A "written in this run" census keyed on
     absent sentinel files read EVERY seed file as written, and returned 0 at the parent where its known
     member must appear. The known-member assertion caught it. The sound form reads write evidence from
     the files themselves — a 1999 seed stamp against the run's own date — and refuses when the known
     member is absent. -->
- **A ZERO FROM A FAILED COMMAND IS INDISTINGUISHABLE FROM A ZERO FROM A CLEAN TREE: assert the parsed list
  is NON-EMPTY before any ratio.** <!-- ⚠ 2026-09-13, C2 `9aa74aaeb` s7. An "improved" `git grep -E`
     pattern used `(?:…)`, which POSIX ERE rejects; git errored, and the script reported 0 declarations
     AND 0 implementations for BOTH flavours — a perfectly symmetrical, perfectly empty answer. The
     companion in the same cut: a boundary class `[^A-Za-z_.]` admitted 26 `GoInit` import initializers
     into a keystone-caller count because the separator is non-ASCII, and it was caught by LOOKING at five
     matched lines, which also produced the better predicate (the real sites all pass
     `abi.FuncPCABI0(<x>_trampoline)`). -->
  - Where a clean reading is itself EMPTY, "assert non-empty" cannot apply: gate the arm on the command's OWN exit code, never on the shape of its output — `wc -l` or `grep -c` over a `git` that died prints the passing 0. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-16: three guards added to the per-flavour H7 script died under MSYS_NO_PATHCONV=1 (a POSIX path reached native git) and still printed PASS values; fixed with drive-letter spelling and every git arm gated on git's own rc. mailbox-archive.md:74104; 46307b4704, docs seat cbf8c63c15 [M3#24] -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-14: H5c printed its orphan block only when orphans existed, and its slnx post-condition compared 0 with 0 over an empty population ("a zero that can only be observed as silence is worth one printed line"). mailbox-archive.md:33716 [M2#22] -->
## Instruments that cannot fail: shell and patching traps
- **A file restored by MOVE (or `cp -p`, `git stash pop`, a backup copy) keeps its OLD mtime, so MSBuild's
  incremental build sees outputs newer than the inputs and recompiles NOTHING: the rebuild reads rc 0 over
  the very defect it was meant to show.** After any restore, touch the restored files or build with
  `--no-incremental`, then require the known red to reproduce before trusting a green.
  <!-- 2026-11-10, TS readiness session at master 38caf3558a: the C30-C42 diagnostic hand-patches were backed
       up, and shutil.move restored the backups with their pre-patch mtimes, older than the patched build's
       outputs. The first unpatched rebuild came back rc 0. After touching the 11 restored files, it reproduced
       the original 4 errors exactly. Recorded in the experiment's rerun-diag-38caf3558a-layers.txt (4505b95021). -->
- **`echo "$(cmd) rc=$?"` reports `cmd`'s status, not the previous command's**: bash expands the string left to
  right, so the `$(...)` runs first and `$?` then reads ITS exit. Capture `rc=$?` on its own, first.
  <!-- 2026-11-10, C1: a battery status line `...; echo "$(date -u +%H:%M:%S) go test rc=$?"` recorded rc=0 over a
       log showing FAIL go2cs. `false; echo "$(date) rc=$?"` prints rc=0. The safety floor's item 7, in its
       in-string form. -->
- **A `sed` that matches nothing and a `grep` that matches nothing BOTH EXIT 0 and both look like the work
  being done**; **deriving a script from the previous one by pattern substitution is a SILENT-NO-OP GENERATOR
  whose error COMPOUNDS across generations. ASSERT THE SUBSTITUTION CHANGED SOMETHING** — `sed`'s exit code
  cannot tell you. <!-- One case returned zero and read as content LOSS; the other returned success and WAS
     content loss — five distinct mailbox posts silently replaced by a copy of an older one, subject and body
     both, because a derived script's substitution pattern named a file the target did not contain. One bad
     derivation kept the OLD payload; five further generations were derived from THAT one, each with a pattern
     naming the payload it believed it was replacing, each matching nothing. Compare before/after, or grep the
     result for the new value. -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-15: a sed anchored on spaces missed TAB-indented source, changed nothing, and the arm measured the unmodified tree. board.md:25398 "AN EDIT IS NOT APPLIED UNTIL THE LINE THAT PROVES IT IS READ BACK." [B#51] -->
- **A patch fed through a Bash-tool heredoc whose anchor ENDS in a backslash arrives collapsed (`SyntaxError`)
  and the chain CONTINUES past the dead patch**: patch with Edit, **assert the substitution landed (`grep -c`
  of the NEW token, >= 1) BEFORE any launch**, gate each step on the previous exit. **`sed -i` on a CRLF file
  NORMALISES line endings even when the substitution FAILS** — a second axis from a failed edit — **and a LINE
  tool (`awk`, `sed`) drops CRs BEFORE a byte tool standing behind it in the pipe can see them, so `cat -A` /
  `od -c` show CLEAN output**: gate every edit of a CRLF file on `lines == CR bytes == N` counted immediately
  after, and confirm with a raw `dd` read that bypasses line tools. <!-- 2026-09-07:
     the chain continued into bash -n, cp and the launch, so a train ran a THIRD time against the unpatched
     script and read the identical vacuous leg. sed -i, 2026-09-08, caught only by a line-ending census across
     every probe arm; same run, a BLANK import emits no `using`, so an arm built on one silently tests nothing
     about the alias — detected by the MISSING line, never by an exit code. The awk twin, 2026-09-08: `awk`
     stripped 80 of 82 CRs while inserting two lines, and `cat -A` / `od -c` placed BEHIND `sed` showed clean
     output, because the LINE tool had already dropped the CR before the byte tool saw it; caught by counting CR
     BYTES against the LINE COUNT immediately after the edit (the gate is lines == CR == 84), re-inserted with a
     byte-preserving split, and confirmed by a raw `dd` read. Its sibling the same hour -- a grep scoped to a
     per-GOOS package's TOP LEVEL reading ZERO for a seam one directory down -- is recorded under the
     census-depth rule. -->
- **A `grep -c` whose pattern is a `$'…'` carriage-return literal inside a command substitution degenerates to
  `$` and returns the LINE COUNT**, so a CR == LF check written that way can never go red: **count CR as BYTES
  (`tr -cd` | `wc -c`), positive-controlled on an LF-only probe reading 0.** <!-- 2026-09-07, found
     independently by two sub-agents in one night: one reading 647 CR on a zero-CR file, one measuring an
     assemble script's own stamp. Every doctrine-landing structural stamp since the idiom was written was
     VACUOUS. The working-tree CLAUDE.md re-measured that way reads CR == LF, so the past stamps happened to be
     TRUE while unable to be false. -->
- **`grep -q` UNDER `set -o pipefail` SILENTLY DROPS TRUE MATCHES**: it exits at the first match and closes the
  pipe, the producer dies of SIGPIPE, pipefail reports the PIPELINE failed, and `&& echo hit` never fires — so
  the ANSWER INVERTS, because with `grep -q` the exit status IS the result (with `head -N` the value still
  arrives and only rc 141 is poisoned). **There is NO SIZE THRESHOLD and no certification by inspection** — the
  condition is WRITE GRANULARITY, whether the producer's whole output landed in a COMPLETED write before the
  consumer left — so the fix is STRUCTURAL: `grep -c` plus a test on the COUNT, which reads the whole input and
  cannot SIGPIPE its producer. **Grep your own instruments for `pipefail` in the same file as an early-exit
  consumer (`grep -q`, `head`, `grep -m1`), and audit first where such a consumer's STATUS is the answer.** <!-- 2026-09-08, R, rooted only by varying ONE option after two plausible wrong mechanisms (stdin consumed by
     `git show`; process substitution against a pipe), both drawn from real banked traps, WHICH IS WHAT MADE THEM
     ATTRACTIVE: measured on a 4,093-line hand-own whose marker sits at line 28 -- exit 255 with pipefail, 0
     without -- while 144 smaller files were unaffected, the one miss reading as a phantom ladder-only file. BOTH
     halves of the banked pipe rule are true: a pipe masks a status WITHOUT pipefail, and pipefail plus an
     EARLY-EXITING consumer is the other defect. No threshold, C2 the same day: 400 fast lines exit 0, 500 exit
     141, and TWENTY lines with a 20 ms sleep between them exit 141; 125 raw sites collapsed to FIVE copied
     patterns -- the count was never the unit -- and the two with streaming producers are both ABORT guards
     failing toward FALSE GREEN (a dirty tree reading clean, a failed build reading passed); "none of my sites is
     exposed because every producer fits the pipe buffer" was written and then measured false in REASONING even
     where true in outcome. Consumer asymmetry, i9 and R: a rare-pattern grep over a 6 MB file into `grep -q` is
     safe (one line emitted) while `cat` of the same file is not, so the audit targets pipelines where an
     early-exiting consumer's status IS the result and the producer emits many lines; "a large input with an
     early match" was a SUFFICIENT condition its author happened to hit, corrected by that author to the race it
     is -- a small slow producer looks perfectly safe on the page, the same site can read right today and drop a
     match under load tomorrow, and it presents as an unreproducible phantom. One lane's security gate is immune
     because it sets NO pipefail -- luck, recorded at the site as "the tidy-up that adds it is the commit that
     arms this" -- and "a correct rule applied to the wrong symptom is indistinguishable from insight until you
     vary one thing and measure", which a day of banked lessons makes MORE likely, not less. The condition, R:
     three lines in ONE `printf` write is the only safe shape (rc 0), while 400 `printf` lines, a 20-line bash
     loop and 300k `seq` lines all read 141 -- volume and slowness are two ROUTES to that state. One
     disagreement between boxes was reported as UNRECONCILED (two boxes, two producer shapes, neither having
     varied the other's variable) rather than resolved by argument, and four earlier arms were CONFOUNDED (a
     multi-stage pipeline where an EARLIER stage SIGPIPEs; a bash loop as the "fast" arm) and would have refuted
     both lanes, withheld with "a confounded arm that agrees with your prior is the easiest thing in the world to
     publish". Resolved on a THIRD box, i9, line count and byte count held fixed and PRODUCER SHAPE varied: 400
     lines from `printf` with 400 substitution arguments (it cycles its format and writes incrementally) reads rc
     141 and DROPS the match, 400 lines from `printf` of a pre-built string (one completed write of the same ~800
     bytes) reads rc 0, `seq | sed` at 400 is safe and bare `seq` at 300k is dropped -- "it fits the pipe buffer"
     is not the explanation, because the write has to have been ISSUED; both disputing lanes were right about
     different producers. "Three lanes, three withheld conclusions, one day." And the MARGINAL ARMS FLIP between
     reps, C2: with `strace` counting writes to stdout, the same 1,498 bytes and 400 lines read 401 writes /
     4-of-5 dropped (`printf` with arguments) against 3 writes / 0-of-5 (`cat` of a file) -- the one-axis pair
     with the mechanism OBSERVED -- and a TWO-write producer still dropped 1 of 5, because the second process
     forks after the consumer has already left; "few writes, therefore safe" would have certified an arm that
     drops matches, and a single-rep reading of a marginal arm lands either way, which is how two honest lanes
     measuring nearby shapes got opposite verdicts. The published sentence was refuted by its own author on its
     own box, and the instrument that caught it was the other lane REPORTING A DISAGREEMENT rather than a
     refutation. -->
  - When the producer an early-exit consumer kills is a **STATE-WRITING tool**, SIGPIPE can kill it before its side effect with no refusal printed: never pipe a state-writing tool into `head`; send its output to a file and read that. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: `| head -N` SIGPIPE-killed a mailbox post before its side effect, silently. mailbox-archive.md:90755 [M4#72] -->
- **QUOTE THE HEREDOC DELIMITER — `<<'EOF'`, never `<<EOF` — and a BACKTICK inside a DOUBLE-QUOTED bash
  argument is a COMMAND SUBSTITUTION**: write verbatim content with a quoted heredoc or the Write tool, pass
  code-carrying subjects through single quotes or a file, READ BACK any pushed subject whose command printed a
  shell error, and use `chr(92)` for a literal backslash by default. <!-- The delimiter rule cost one
     coordinator THREE failures in one night (a python escape collapsing to a syntax error twice, and a
     doctrine item mangled at the moment of banking a rule about that very trap) and cost a lane three lost
     citations in a pushed post; two independent participants in one session makes it a convention rather than
     folklore. The backtick twin, 2026-09-08: a post tool's subject had its backticked span EXECUTED and
     DROPPED (command-substitution syntax error, then a not-found), while the entry BODY — written through a
     QUOTED heredoc — stayed intact. -->
- **PowerShell built-in aliases OUTRANK functions**, so helpers named `LP`/`H` are NEVER CALLED (`lp` =
  Out-Printer, `h` = Get-History) — run `Get-Alias <name>` first; **`Write-Host` goes to the INFORMATION
  stream, so capture with `*>&1`**, a bare `2>&1` dropping every `==>` line so the log reads as hung. **And a
  fixed-size `tail -N` over output whose length GROWS with the run is not an instrument** — a PASSING row reads
  as never having run, and exit 0 cannot distinguish: **read verdicts from the proof page the sweep rewrites
  (`docs/validation/current/<row>.md`) against the roster, using its mtime to tell swept from stale. `| head`
  is a silent WHERE clause.** <!-- 2026-09-03, PS 5.1, same lanes: the "long-path-safe" comparer returned $null
     for every path and null-vs-null read as a clean True; only the positive control surfaced it. The sweep
     prints drift AFTER the verdict and the drift list outgrew the tail. -->
- **THE BASH TOOL TRUNCATES A COMMAND PAST ROUGHLY 6 KB MID-HEREDOC**: the shell reports `unexpected EOF` and
  NOT ONE statement executes — route long text through Write/Edit and keep the Bash call short. Companions in
  the same family: a grep pattern ENDING in a backslash is a malformed ERE and must be bracketed; a PowerShell
  `-replace` whose pattern is a lone backslash is an invalid regex that errors on EVERY run **without stopping
  the script** (use `.Replace` for a literal); and a python patch whose anchor is never satisfied raises
  `StopIteration` while the chain runs on past it when the `&&` after the heredoc is missing. <!-- ARRIVED
     2026-09-12 from .claude/rules/converter.md, "Census and launch traps"; the `chr(92)` half folded into the
     heredoc-delimiter rule above, which already carries it. Verbatim:
     **An eleventh, 2026-09-05 — the Bash tool TRUNCATES a long command, and nothing runs.** A command
     past roughly 6 KB is cut MID-HEREDOC, so the shell reports `unexpected EOF` *inside the heredoc* and
     not one statement executes — the silence-not-error family through the tool's own door. **Route long
     text through Write/Edit and keep the Bash call short.** Its backslash companion: a heredoc-fed python
     anchor containing a backslash must BUILD it from `chr(92)`, because the doubled form collapses on the
     way through — the same reason a census grep pattern that ENDS in a backslash is a malformed ERE and
     must be bracketed. (`.Replace` for a literal in PowerShell, too: a `-replace` whose pattern is a lone
     backslash is an invalid regex that errors on every run WITHOUT stopping the script.) The
     `StopIteration` half is from the seventh trap's fourth costume, carried under "Logs, stamps and
     watchers": a python patch whose anchor predicate was NEVER satisfied raised `StopIteration` and the
     chain CONTINUED past it because the `&&` after the heredoc was missing. -->
- **`local` EVERY LOOP VARIABLE IN A HELPER** — a non-`local` `$a` clobbered its caller's and pointed the
  script at a file named `cut`, reported as "zero anchors read"; the bash cousin of the PowerShell
  case-insensitive variable collision. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, where it was
     carried visibly under "Census and launch traps" and derived under "Reading a `-tests` result" as the
     fourth mechanic of the refusing-leg reading (BATCH19 anchor 487, 2026-09-08): a helper's non-`local`
     loop variable clobbered its caller's `$a` and pointed the script at a file named `cut`, reported as
     "zero anchors read" — the bash cousin of the PowerShell case-insensitive variable collision. The other
     three refusing-leg mechanics are under "Batteries: disk, legs, refusals and coverage". -->
- **PYTHON `print` TO A REDIRECTED FILE ON WINDOWS EMITS CRLF**, so a bash `while IFS=… read` loop's LAST FIELD
  carries a trailing CR and every path built from it fails — one assembler's `git merge` failed and **the
  script reported CONFLICT**. Tells: the same merge BY HAND succeeds, and the conflict lists NO unmerged paths.
  Strip fields (`${var%$'\r'}`) or emit LF, and `cat -A` the intermediate file. **A failure LABEL is part of
  the instrument and a wrong one costs more than no label** — print what was OBSERVED (`MERGE FAILED —
  unmerged paths follow; NONE means it was not a conflict`), and withdraw EXPLICITLY any estimate derived from
  a broken instrument. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and launch traps".
     Verbatim:
     ⚠ **TRAP (5)'s FAMILY IN A THIRD COSTUME, AND THE LABEL IT WORE (2026-09-06).** Python's
     `print` to a REDIRECTED file on Windows emits CRLF, so a bash `while IFS=… read` loop's **LAST
     FIELD carries a trailing carriage return** and any path built from it silently fails: a drop-train
     assembler read its seat list that way, every `-F <message-file>` path ended in a CR, `git merge`
     failed on the bad path — and the script reported **CONFLICT**. Two tells, both cheap: the same
     merge run BY HAND succeeds, and the reported conflict lists **NO unmerged paths**. Strip every
     field (`${var%$'\r'}`), or have the writer emit LF explicitly, and `cat -A` the intermediate file
     before believing any loop that reads it — the same family as the LF-anchored patch and the UTF-16
     log. And **a failure LABEL is part of the instrument; a wrong one costs more than no label**: that
     `CONFLICT at <seat>` named a CAUSE that would have been acted on (a conflict resolution nobody
     needed) and inflated a published cost estimate, so a failure branch prints what it OBSERVED
     (`MERGE FAILED — unmerged paths follow; NONE means it was not a conflict`), never what it assumes,
     and **an estimate derived from a broken instrument is withdrawn EXPLICITLY** — said to be
     unverified until a clean run replaces it — rather than quietly re-derived. -->
- **`git config --unset <name> <value>` TAKES THE VALUE AS A REGEX** — a value beginning with a metacharacter
  (a negative refspec's leading `^`) matches NOTHING, exits 0 with no output, and a following `--add` then
  **DUPLICATES** the entry. Use `--unset-all` plus explicit re-adds, and **print the refspec list beside any
  reading of it** rather than trusting a count. <!-- ⚠ 2026-09-13, G 713aa4c96 on claude/mailbox: the
     duplicate was introduced by the very step that was CHECKING its own work — an unset that no-opped, then
     an add. Nothing looked wrong; the arm's number read healthy in BOTH arms, because a refspec listed
     twice fetches exactly the refs it fetches once. The config LIST is the only reading that shows it, so a
     refspec claim carries the list. -->
- **`local a="$1" b="…$a…"` EXPANDS `$a` BEFORE THE ASSIGNMENT LANDS** — assign in two statements, and
  verify filename-against-content for every artifact. <!-- ⚠ 2026-09-13, i9 `69a23d8dd` s5b. The first
     call named its log under an EMPTY name; the check that found it was a filename-against-content audit
     over the whole artifact set (204 of 205 matched, the odd one explained). -->
- **THE NATURAL CHECK FOR "DOES THIS FILE CONTAIN AN ESCAPE" IS ITSELF AN ESCAPE-BEARING PATTERN** — count
  BYTES, with a must-read-zero arm and a must-read-non-zero arm. <!-- ⚠ 2026-09-13, C1 `cbc12e499` s7. The
     pattern reached `grep` as two ADJACENT backslashes and read `none` over six backslash bytes. A byte
     counter has no quoting layer to lose. -->
- **POWERSHELL VARIABLE NAMES ARE CASE-INSENSITIVE: `$Hop` and `$hop` ARE ONE VARIABLE**, and the file
  parses GREEN in both editions while REFUSING at run. <!-- ⚠ 2026-09-13, i9 on C2's `-Hop`, ruled
     `2b9d3a39b`. The ordinary gate broke with it, so the tell was not a parse error anywhere. -->
  - So are its JSON objects: **PS 5.1's `ConvertFrom-Json` builds a case-insensitive dictionary and THROWS on keys that differ only by case**, which Go subtest names do (`…/h1/GZIP` beside `…/h1/gzip`). Parse comparison records case-sensitively (a Python reader), and read a parse failure as NOVERDICT by name. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20/23: two recon rows read NOVERDICT from a case-insensitive dictionary and a Python re-classifier recovered both to PASS from the same bytes (mailbox-archive.md:105873); ConvertFrom-Json refused GZIP/gzip keys in the net/http record (ledger 2026-09-23 14:47 FINDING ed694cd6f3; 2026-09-22 07:05 STAMP 07240495e) [L#60(b), M4#56] -->
- **MATCH A ROW AT LINE START, NEVER A PHRASE AS A SUBSTRING** — a report that states its counts IN WORDS
  contains every string an assertion about those findings would look for. <!-- ⚠ 2026-09-13, G `8a90a913e`
     s3(b). `*"DUPLICATE patch-id"*` is TRUE on the clean verdict line `0 DUPLICATE patch-id(s)`. One
     `has_row` helper anchored at `^` replaced every such test. -->
- **PS 5.1's `Set-Content -Encoding UTF8` WRITES A BOM, AND A LINE-ANCHORED PREDICATE DOES NOT MATCH A
  FIRST LINE BEGINNING `EF BB BF`.** <!-- ⚠ 2026-09-13, G `24bb8cfcd` s4 then `eba766393` s1 and
     `2343462`. The fixture read zero marked files, caught by its own asserted precondition. Measured as
     TWO populations rather than asserted: 66 of 3,764 tracked `.cs` carry a BOM and 0 put the marker on
     line 1 (every hand-own opens with a licence header), so exposure is zero — and the instrument's own
     firing arm, a planted BOM plus a line-1 marker reading INVISIBLE 1, proves the predicate CAN miss.
     Ruled: tolerate the BOM in the predicate — make the instrument right rather than the corpus careful.
     A returned collection also UNROLLS: a one-row audit arrives as a single object and `.Count` throws
     under StrictMode, and one row is exactly the shape of the floor-13 control. -->
- **THE OBVIOUS FIX FOR A DEAD-PATTERN CLASS CAN ITSELF BE A DEAD PATTERN THAT READS ALIVE** — measure the
  fix against a planted instance before shipping it. <!-- ⚠ 2026-09-13, G `2343462`. The natural ERE
     spelling of BOM tolerance, `^(\xEF\xBB\xBF)?…`, is DEAD — POSIX ERE does not read `\xEF` — and
     matches exactly what the old predicate matched, while the code and the commit message both say the
     BOM is handled. PCRE `^(\x{FEFF})?` finds it; `^.{0,3}` finds it AND admits `// [module: …]` (78
     comment-only mentions in the corpus). Measured three ways against a planted BOM file. A git without
     PCRE falls back to the anchored ERE and SAYS SO on stderr, keyed on exit > 1 and never on an empty
     result. Before and after on ONE tree and ONE audit: BOM-blind = a FALSE GREEN (census 1, audit 2,
     COMPLETE, exit 0); tolerant = VIOLATION, the missing hand-own surfaced, exit 1. -->
- **GIT BASH READS FILES IN TEXT MODE, SO `grep -q $'\r$'` NEVER MATCHES A CRLF FILE** — test line endings
  by BYTE COUNT (perl/python in binary mode) against an UNTOUCHED SIBLING in the same tree. <!-- ⚠
     2026-09-15, G, RED 1 apply. A CR test written that way silently passes LF output, and the index then
     normalizes it away so `numstat` shows +1/-1 and hides it entirely. The sibling is the tell: it is the
     only reference that shares the tree's own attributes. Same family, 2026-09-13, C1 `d8f74d777`: a
     projitems write assuming CRLF over a BOM+LF file, and `$`-anchored patterns reading 0 over a CRLF
     corpus — every anchor carries `\r?`, and control fixtures are written CRLF. -->
- **A PYTHON HELPER'S OWN `print` KILLS IT ON THE WINDOWS CONSOLE (cp1252) THE MOMENT THE DATA CARRIES A
  NON-ASCII IDENTIFIER** — and a file write that PRECEDES the crashing print leaves a good artifact on
  disk under a NON-ZERO exit. <!-- ⚠ Twice. 2026-09-13, i9 `29815a704` s3-s4: a generator died at a
     `print` on its own glyph, and the `.ps1` ASCII-output doctrine applies to the `.py` beside it —
     ASCII output strings, never a caller-side `PYTHONIOENCODING`, which is a convention nothing asserts.
     2026-09-15: a fold script printing a line of the resume file crashed on `ж` in `New<ж<…>>`
     (UnicodeEncodeError BEFORE save), so the fold silently did nothing while the verifier still read
     clean. Fixed at the script with `sys.stdout.reconfigure(encoding="utf-8", errors="replace")`; a
     fold's EXIT CODE is read before its commit, never the verifier alone. -->
- **`git add` UNDER A GITIGNORED DIRECTORY NEEDS `-f` FOR NEW FILES** — the refusal is silent, exits 1, and
  a `&&` chain stops there. Read the chain's OUTPUT, not the push's exit. <!-- ⚠ 2026-09-15. `.claude/`
     is ignored on these worktrees; TRACKED files under it add normally, which is what makes the trap
     intermittent — a doctrine edit to an existing skill works, and the one new file in the same commit
     vanishes. -->
- **A MONITOR PIPELINE'S LAST STAGE MUST FLUSH PER LINE TOO** — `cut` block-buffers off a tty. <!-- ⚠
     2026-09-15, COORD, run-4 watch: `… | grep --line-buffered … | cut -c1-240` delivered NOTHING for 30
     minutes, with every upstream stage correctly line-buffered. End such a pipeline with
     `awk '{print substr($0,1,N); fflush()}'` instead. -->
- **A CENSUS THAT SPLITS `git ls-files` OUTPUT ON WHITESPACE TEARS EVERY PATH CONTAINING A SPACE INTO
  FRAGMENTS AND REPORTS THE FRAGMENTS AS FINDINGS** — use `-z` and NUL-delimited reads. <!-- ⚠ 2026-09-15,
     C1 `07f57014f6`: "364 files do not parse", every one of them a fragment of a name. Read "N files do
     not parse" naming non-files as a statement about the INSTRUMENT, not about the tree. -->
- **AN INSTRUMENT DERIVES ITS PATHS FROM ITS OWN LOCATION OR REFUSES — A LITERAL THAT RESOLVES SOMEWHERE IS
  WORSE THAN ONE THAT DOES NOT.** <!-- ⚠ 2026-09-13, C1 `203023d89`, live in a shipped seat for the row's
     whole life. A literal absolute path in `src/token-door-census.sh` refused loudly on the i7 (LEG C
     red) but on its author's box resolved to a READABLE corpus in a different checkout from every
     worktree, so the refusal never fired and the census reported on a tree nobody had asked about —
     safety-floor 15 defeated by a path that happened to exist. The re-cut derives the corpus root from
     `$0` and proves the file carries no absolute path ANYWHERE, comments included (a literal in a comment
     is on the pushed surface too). The sibling class the same hour, C1 `5f7fef6683`: a mapping's
     already-ordered slice `[0..($n-2)]` on a ONE-element array counts DOWN and doubles the segment
     without StrictMode — a mis-classification into the largest bucket, invisible to any exit-code gate. -->
- **A SCRIPT THAT RESOLVES ITS WORLD FROM ITS OWN LOCATION IS NOT THE SAME PROGRAM SOMEWHERE ELSE: run an
  instrument where its COMMIT puts it, and report the sibling count.** <!-- ⚠ 2026-09-13, i9 `846cbd849`
     s3. `reconvert-deletions.ps1` dot-sources a sibling `_paths.ps1` which derives repo paths from ITS
     own `$PSScriptRoot` and wants `Directory.Build.props` above it; extracted alone it died, extracted
     WITH every sibling it still died, from a worktree at the SHA it ran. "Verify WHICH artifact you
     measured" covers scripts, not only binaries. -->
- **A BANNER THAT DOES NOT CONSULT THE EXIT STATUS TURNS A MISSING TOOL INTO THE WORD "APPLIED"** — gate
  the tool AND check the status; assert NON-EMPTY digits and compare as integers. <!-- ⚠ 2026-09-13, i9
     `a50d4f8c1` s2-s3. `apply()` ran `python3` on a python-only box and printed APPLIED having edited
     nothing; `verify()`, pure shell, caught it. A guard whose two captures can BOTH be empty passes on
     measurements that did not happen (`[ "" = "" ]`). And a native-Windows python cannot open an MSYS
     `/tmp` path while `tr`/`wc` can — count with the tool that can, or `cygpath -w` first. -->
- **READ A PRODUCER'S VOCABULARY FROM ITS SOURCE BEFORE CONSUMING IT, NEVER DISCOVER IT A ROW AT A TIME —
  and fix a broken parse by RE-PARSING the retained logs, never by editing a running script.** <!-- ⚠
     2026-09-13, i9 `69a23d8dd` s5a. The parser knew four row words and the sweep prints seven; the
     unknown words landed on exactly the rows worth reading (COUNT = a count that moved). A summary
     computed from a broken parse is broken the same way — 8 host deaths reported, 0 true — and the whole
     thing was recoverable only because the RAW artifacts had been retained (C2 `babe063dd`: 205 logs
     turned 8 phantom host deaths into a measured 0). -->
- **`git ls-tree` WITHOUT `-r` RETURNS THE DIRECTORY ENTRY, NOT ITS FILES — assert the per-item lookup is
  NON-EMPTY before classifying, because an empty inner read looks exactly like a uniform population.**
  <!-- ⚠ 2026-09-13, C2 `8013861db` s5b. A per-directory "read the first `.go`" built that way reads every
     package clause as unknown; git exits 0, the loop completes, and the total is absurd (`package main`
     = 0 over 684). The absurdity is what saved it — a subtler ratio would have been believed. The correct
     derivation, reproduced independently on another box and another OS, reads 678 mains. -->
## Second derivations: an instrument built out of the thing under test
- **An instrument built out of the thing under test cannot independently measure it; the corrective is a SECOND
  DERIVATION, chosen by asking what the FIRST's blind spot is.** Two derivations that AGREE share a blind spot;
  two that DISAGREE tell you where it is; **two landing on the same PARTITION is the strongest cross-check
  available.** **A guard keyed on the SAME spellings as the census is not a second derivation, and a CONTROL
  INHERITS ITS INSTRUMENT'S DEFECTS** — name the FLAVOUR an arm linked. **A SECOND NUMBER DERIVED FROM THE
  FIRST and written beside it is FALSE CORROBORATION**: chase a number that moves nothing when it disagrees, and
  REPORT a discrepancy rather than explaining someone else's away — a proposed mechanism makes a miscount look
  SETTLED and stops the checking. **And NO derivation from GOROOT or the corpus can see an UNMERGED BRANCH** — a
  file needing a retarget and a file whose retarget is already written on a branch nobody merged look IDENTICAL,
  so `git branch --contains` plus the announced branches is that check. <!-- General form named after five
     instances in ONE day, 2026-09-01. A ptrout-class population read off the CONVERTED CORPUS saw 6, off GO'S
     OWN SOURCES 16 — the gap is the finding, not an error in either, since a function can be in the class
     without its emission showing the shape the corpus-side probe keys on. Two agreeing parsers that both read
     text and both honoured ^ both matched a raw string literal's contents; GOROOT's own source settled it.
     Partition cross-check: a run's stack trace and a directive census both split runtime/pprof into 1 + 6 = 7,
     name for name — unlike two runs of one instrument, which prove only determinism. Other instances: a probe
     keyed on its own incomplete predicate reports the predicate; a probe blind to unwired slots reports the
     wiring; a type-name census was believable only once a go/parser derivation reproduced it, and a
     classifier's 66 only once an independent predicate agreed. Control/defects, 2026-09-05: two arms run
     without the GoTargetOS pin on Linux both linked the WINDOWS flavour and failed identically — valid
     evidence for "not caused by the cut" and WORTHLESS for "pre-existing at master"; a finding minted on the
     second reading was withdrawn. A same-spelling guard is the census run twice, blind spot included. False
     corroboration, 2026-09-08, i9: a "nine distinct names" written beside a first derivation matched NEITHER
     definition -- 10 excluding one disclosed row, 8 cases -- and the charitable "definitional" reading was too
     charitable, as the author said; C2, the other side of that exchange: "it is definitional" handed the reader
     a story that made a miscount look SETTLED and stopped the checking, and the correction SHARPENED the finding
     rather than softening it (8 of 8 unique cases, zero overlap). Partition instance, 2026-09-08, G: a corpus
     BUILD found the hop ladder's 16 roots in `runtime2.cs` and `mfinal.cs`, and a compiler-free
     GOROOT-plus-master alias census (145 marked files, 94 converted-package aliases: EXISTS 92 / MOVED 2 /
     ABSENT 0) named the same two files and the same alias, so its answer to the rung order is "after runtime
     there is NOTHING ELSE in this class"; free datum, `runtime/internal/math` also moved to
     `internal/runtime/math`, aliased by no hand-own; that census landed as a COMMITTED RECORD rather than as a
     post, because a 94-row table in a post is transport. The unmerged-branch hole, G/C1/R the same day: those
     two derivations PLUS a COMPLETED piece of maintenance sitting on an unmerged branch all named the same two
     files -- three derivations sharing no instrument, and none of them able to see the branch -- so a wall read
     as "NOT DONE, next rung" was a re-base SUBTRACTION, and the ruling that sent a lane to redo it repeated the
     grep-the-implementing-half error. -->
- **"ENV-GATED, FREE WHEN OFF" IS NOT "OBSERVATION-ONLY WHEN ON": prove an instrument's NEUTRALITY on a BANKED
  ROW that SPAWNS CHILDREN, with the instrument ON, before any of its numbers are tabled** — numbers taken
  before that proof are floors or void, never the record, and a remedy is never sized against a population the
  instrument may have manufactured or hidden. **An instrument's reporting channel is a FILE, never the program's
  own stdout/stderr** (a test comparing a CHILD's stream is perturbed by bytes from a child doing zero census
  work), **and a gate carried in the ENVIRONMENT is inherited by children — scrub it or scope it.** **The
  mechanism that also explains the NEGATIVES outranks one that explains only the positive.** <!-- 2026-09-08,
     i9: a census's arm-4 classifier performed an EXTRA `Resolve` on every conversion, and `Resolve` evicts dead
     weak entries and reassigns the count, so the instrument MUTATED the registry at moments the uninstrumented
     program would not -- a BANKED row (`os`, PASS 683) flipped to FAIL with the census ON, twice, both
     directions, one variable. The stderr twin, C2/i9 the same day: the census printed "armed" from a
     `ModuleInitializer` at start and its whole block from a `ProcessExit` hook at exit, while
     `childEnvWithGo2CSPath` copies the ENTIRE parent environment and scrubs only `go2csPath`, so the gate
     variable reached every helper child and a child doing ZERO census work emitted 222 bytes onto the stream its
     parent compares; `os` spawns helpers (a row flipped), `go/types` and `encoding/json` do not (no flip), which
     is how the NEGATIVES picked the mechanism. Two named-and-refuted candidates preceded it, the second an
     `Interlocked` counter placed ON the hot path by the neutrality fix itself -- fixing a false pass introduces
     the next one. -->
- **A PER-PROCESS INSTRUMENT NAMES ITS PROCESS IN ITS FILE, STATES ITS OWN FOLD RULE, AND PRINTS ITS BLOCK
  COUNT.** A SHARED per-row file lets a parent and its helpers RACE and the block that survives is the LEAST
  representative one, so a zero read from it is a LIKELY zero, not a MEASURED one; **a reading with fewer blocks
  than helper processes is not tabled.** **Fold by the per-file LAST value, then SUM across files** — cumulative
  snapshots double-count under a naive sum, and "take the FINAL block" drops exactly the processes the flush
  exists for, so LABEL the partials and let the output STATE its own fold rule, since a census whose output
  invites the wrong fold is the CENSUS's defect. **A row whose main host writes nothing is recorded NO USABLE
  CENSUS, never a near-zero**, and **"no file" is AMBIGUOUS across three candidates** — never armed, armed and
  died before its first conversion, armed with zero conversions and no exit hook — so write a block AT ARM TIME
  to make an ABSENCE a positive reading. <!-- 2026-09-08, C2/i9: with `{pid}` the `os` row writes FIVE files
     (parent 260,132 conversions; children 94, 100, 96, 16); without it the surviving block was the smallest
     child, 16, and was tabled as the row. Every census number taken through the shared path was VOID -- not
     truncated, WRONG -- and the "floor" built on four million conversions went with it, since a destroyed block
     could have held the very hits the floor denied. Modal-block reading, i9: `crypto/tls` carries 1,236 arm-2a
     conversions across 507 of 2,241 bogo processes and ZERO in the other 1,734, so one surviving block drawn
     from that row reads zero with probability 77% -- the old method would MOST LIKELY have reported "the corpus
     takes no arm-2 path" with four million conversions behind it. Three fixes were each NECESSARY to see it
     (instrument neutrality, per-pid files, per-row sums); the population's existence changes nothing about the
     withdrawn remedy (those sites live in a banked row passing 3,643 verdicts) and everything about the record.
     A `ProcessExit`-reporting census reads NOTHING from a host that dies before exit, indistinguishable from no
     conversions: report incrementally and mark partial. The fold, i9: one pid writes PARTIAL at conversions=1,
     PARTIAL at 250,135 and FINAL at 260,132 -- monotone snapshots of one running total -- so the naive sum read
     510,580 against the true 260,440, a factor of 1.96, while "take the FINAL block" silently drops the
     processes that never wrote one; a reconciliation against the earlier measurement (260,440 against 260,438,
     two new one-conversion processes) is what made the fold trustworthy, and a host that dies before its first
     conversion stays UNMEASURED since the flush does not rescue it. C2 accepting i9's ask: NOTHING in the output
     said the blocks were cumulative, so the reader now emits the per-file LAST value and the row total (a fold
     line carrying a control arm), is core cmdlets only, runs on both PowerShell editions, and REFUSES (exit 1)
     on a file carrying no census block; two of seven files held only a PARTIAL, the case the flush exists for.
     "No file", C2: the partial flush moved the census's boundary from EXIT to the FIRST CONVERSION and left
     everything before it in the same hole, the falsifier one step earlier; the honest move was to DECLINE to
     pick the most plausible, take the FREE arm first (correlate the writing pid against the pipeline's own
     process record -- it halves the space at no cost), and build a block written AT ARM TIME (conversions = 0,
     one write at module init, nothing on the per-conversion path), controlled both directions. Keeping the
     hazard and the cause as TWO sentences from the start is what let one be withdrawn without defending the
     other. -->
- **A `-stdlib` census is BLIND to "does the fix reach the row" when the motivating site is in a `_test.go`** —
  it never writes test emission, so **ask the `-tests` dimension whenever the motivating site is a test.**
  **Name the LAYER a census is attached to**; an empty enumeration inside a redirected log is not evidence of
  absence; **an EMPTY diff after a "fix" is the fix saying it was not needed.** <!-- 2026-09-01 structurally;
     2026-09-02 for the instance — every nil construction of pointer-to-array type in Go 1.23.12 lives in a
     _test.go (reflect 10, runtime/arena 2, encoding/binary 1), so the production census of 64 nil-to-pointer
     conversions found none. LAYER, 2026-09-01/02, two retractions in one night: a claude/g-* lookup over bare
     g-* refs returned a confident EMPTY, and a working-tree line-ending count under the eol=crlf pin was
     reported as a COMMITTED fact — the blob is LF, the checkout makes it CRLF, and `git checkout --` "cured" a
     state that was never in the index. -->
- **Count build errors strictly and as TWO numbers — `error CS[0-9]+` and `error (MSB|NETSDK)[0-9]+`, never
  folded**: a contention-born MSB3030 storm reads CS 0 / MSB 36 and clears on a solo re-run, a real regression
  reads CS N / MSB 0. **A lane starts no build into a running gate leg, and holds even a `go build`/`go list`
  while a timing-sensitive measured leg is live** — the arms are re-runnable, the leg is not. **A figure from
  an instrument later shown green for the wrong reason is WITHDRAWN until re-measured.** <!-- A loose grep -cE
     'error ' scored 1 error on a clean 831-assembly build by matching "internal.oserror ->", and matched the
     word inside Go type names ((…, error)) where a case-sensitive ERROR read 0 against the loose grep's 140
     (2026-09-01). Split measured 2026-09-04; the storm came from a filtered build started INTO a running leg.
     Cheap-line rule 2026-09-07: a perturbed verdict count is indistinguishable from a real one afterwards and
     would be scored against a prediction as if clean; the withdrawn instrument used `! -writable`, which
     answers access(2). The CS/MSB two-numbers clause also arrived, redundantly, on the assembly-count rule
     below (2026-09-12 relocation); the sharper wording is this one and the duplicate was dropped. -->
- **NEITHER A `-clp:ErrorsOnly` BUILD LOG NOR A DISK MTIME COUNT CAN CORROBORATE AN ASSEMBLY COUNT**: the flag
  suppresses the very lines the grep counts, so `exit=0 CS=0 MSB=0 asmLines=0` is the INSTRUMENT's zero — and a
  disk count by mtime counts FILES, not assemblies, because every behavioral project's `bin` holds a private
  copy of the shared core closure (a `go2cs.slnx` build read 46,802 and produced 878). **Count the log's OWN
  per-project output lines** (drop `-clp:ErrorsOnly` to get them), **cross-check the wall RATIO at the SAME
  count**, and read a disk count (`find … -newermt <pre-build stamp>`, taken BEFORE the next purge) as proof
  the build WROTE something, never as the population. **A baseline whose population its author cannot name has
  no business being the control**, and the exit code stays the primary verdict. <!-- ARRIVED 2026-09-12 from
     .claude/rules/converter.md, "Reading a `-tests` result". Two derivations, the second SUPERSEDING the
     first's remedy; both narratives kept, newer wins on fact. Verbatim:
     ⚠ **A `-clp:ErrorsOnly` BUILD LOG CANNOT CORROBORATE AN ASSEMBLY COUNT — the flag suppresses the
     very lines the grep counts.** A stdlib leg stamped `exit=0 CS=0 MSB=0 asmLines=0` and the zero was
     the INSTRUMENT, not the build (2026-09-07). **Count artifacts on DISK** (`find … -newermt
     <pre-build stamp>`) **and count them BEFORE the next iteration's purge** — the same chain's
     `clean-bin` destroyed the windows assemblies ~28 s after the leg ended, so a later census reads 0
     for the purge and not for the build. Second instance in one session of a gate whose CLEANUP
     destroys the artifact it measures; the exit code remained the sound primary verdict in both.
     BATCH19, anchor 985 — the reading that SUPERSEDES "count on DISK" in the rule above:
     ⚠ **AN ASSEMBLY COUNT TAKEN FROM DISK BY MTIME COUNTS FILES, NOT ASSEMBLIES** (2026-09-08): every
     behavioral project's `bin` holds a private copy of the shared core closure, so a same-box baseline
     first read **46,802** "assemblies" for a `go2cs.slnx` build that produces **878** — caught by
     IMPLAUSIBILITY against the tree's own recorded figure, re-derived from the build log's per-project
     output lines (878, exact), and cross-checked by the wall RATIO at the SAME count (235 s on the i9
     against 923 s on the i7 class; a faster wall with a smaller count would have meant skipped work).
     **A baseline whose population its author cannot name has no business being the control**, and the
     correction is posted, not quietly replaced. CS and MSB/NETSDK stay two numbers. **This SUPERSEDES the
     2026-09-07 `-clp:ErrorsOnly` remedy's "count on DISK" clause** (which stands as the answer to "did the
     build write anything", not to "how many assemblies"); both narratives are kept, newer wins on fact. -->
- **A census attaches to the DEFECT's boundary — defined by the EXISTING marker set — not the boundary the
  dispatch named.** **A converter hook that FIRES is not a hook that CHANGES the emission**, so instrument then
  DISBELIEVE its agreement with the emission; **a utility exiting 0 with NO output is indistinguishable from
  one that never found its input**; **an instrument built out of the thing under test is refuted by its own
  TOTALS — PRINT the count, zeros included.** **A census over a HAND-OWNED population takes the CLASS, never a
  FILE SUFFIX**, and a hand-own preflight widens to the line-anchored MARKER census and reports BOTH counts. <!-- Boundary: a call-argument census missed two
     composite-literal sites the pointer twin's anyBoxedPtrArgs already marks, one of them a live defect; grep
     the marker set first and attach at every site it covers. 2026-09-02, three of one shape, a property
     INFERRED from an artifact instead of measured: getExprContext returns the FIRST matching context, so cargo
     APPENDED as a second one is unreachable while the instrumentation reads healthy; thirteen typed-nil sites
     were counted correctly by two derivations, then classified off the emissions and wrong twice — what the
     named spelling preserves is C# TYPE IDENTITY, not the dimension; and a zero-output utility is a result
     only after a positive control (delete a known line, re-run, require byte-identical). Totals, 2026-09-04: a
     consumer-side test of a recovered box's IsNative, meant to drop stale label pointers, dropped ALL 91
     labels, because IsNative is the NORMAL state of that number and not evidence of staleness — caught only
     because the guard PRINTED its warning count, 182 drops where at most one was expected. There is no cheap
     consumer-side test separating a live address from a dead one; the honest form WITHHOLDS the half it cannot
     guarantee and writes the witness into the hand-own. Hand-own class, 2026-09-08, R, measured twice in one day
     on two different instruments: "census every `_impl.cs`" scanned 112 companions and missed the 44 whole-file
     `[module: GoManualConversion]` rewrites -- 156 hand-owns in all -- one of which declares a forced-init hook
     (`crypto/internal/boring/bcache/cache.cs:59`); the ANSWER did not move and it gained a REASON, since bcache
     is one of the four hand-owned-by-consequence packages whose `package_info.cs` is never re-emitted, so it can
     never RECEIVE the relocation and the collision class is immune there BY CONSTRUCTION -- the difference
     between "I found nothing" and stating what the population DOES. The hop ladder's PREFLIGHT was blind the
     same way: a 16-root wall, identical on three flavours, sat in two `[module: GoManualConversion]` files
     carrying 1.23's package layout while the set diff read 115/115 against a MARKED set of 145. R's third
     narrowing of one census, self-reported; four lanes probed their own gates in sequence that hour, each
     prompted by the previous one's hole. -->
## Census scope: which population did you actually count
- **AN INSTRUMENT CAN BE PERFECTLY SOUND AND POINTED AT THE WRONG QUESTION — AND THAT FAILURE HAS NO TELL**:
  "which lines LOOK LIKE directives" is not "which lines ARE directives". **CONTROL AN EXCLUSION FILTER IN BOTH
  DIRECTIONS** — its failure mode is silence by construction. <!-- Five entries in a 259-row linkname push map
     were Go source text inside a backticked raw string: inside the literal the lines genuinely DO begin with
     //go:linkname, ^ is true, and the pattern answered the question it was asked — no error, no zero, no
     implausible number, five extra rows indistinguishable from the other 254; corrected to 254 pairs / 253
     destinations. Exclusion: a """-counting state machine desynced on a verbatim string holding an escaped
     quote, flipped into "inside a literal" for the rest of the file, and silently swallowed a REAL directive —
     six exclusions, one false, and nothing in the output said which. Control it with a known-good item KEPT
     and a known-bad one EXCLUDED. The five raw-string rows were found only because a classifier that could not
     resolve their local names SAID SO rather than dropping them. Same shape 2026-09-08, R, the THIRD predicate
     over-match in one day: a census keyed on `partial <type> X` counted 141 "collisions" that were `partial
     class <pkg>_package`, which every file declares BY DESIGN -- a duplicate partial TYPE is legal and only a
     duplicate MEMBER is CS0102 -- so the predicate keys on `[GoType]` and on member declarations per package
     instead; withdrawn by its author before the number was posted. -->
- **PRINT A COUNT and assert it**: a derived set's PARSED ROW COUNT against the population's own total; any
  claim about a SET derived from the WHOLE construct by an enumeration that prints its count; **an UN-PAGINATED
  API call is a silent `WHERE` clause** — state the page size; **a SHALLOW clone answers a CONTENT question
  soundly and a HISTORY question wrongly.** **TOTALS CLOSE BEFORE A NUMBER IS POSTED** — reconcile a split two
  or three INDEPENDENT ways, never by LINE ARITHMETIC between section markers. <!-- A canary-set derivation whose row regex missed the roster's
     markdown link wrapper parsed 5 rows out of 204, took the largest number on each surviving line — a URL
     digit — and named a 6-verdict package as the LARGEST reflect-importing row; caught on absurdity alone,
     where the parse count is the cheap guard. 2026-09-06: a registry was enumerated from a 25-line context
     window showing six of its eight rows — a fixed-context search window is a window with a NUMBER on it and a
     number looks like completeness; two of that evening's three same-shaped failures would have died at the
     count step, because six and eight are visibly different numbers, where a resolution to be careful would
     have caught none. The count goes beside the members wherever the claim is made. API, 2026-09-08: a
     duplicate audit reported a commit count that was a LINE count over the 100 most recent commits (a default
     page size, no pagination flag, grep -c . over multi-line messages) out of a history two orders of
     magnitude larger, so it could not have seen the older duplicate it existed to find; re-run paginated the
     CONCLUSION held, and the two claims were separated — the conclusion was true, the evidence posted for it
     was not sufficient. Clone twin, same hour: content from the tip, ancestry and counts from a full clone or
     ls-remote. Totals, 2026-09-08, i9: the `runtime` row at master reads 185 verdicts of 880 with 695 empties
     reconciled THREE independent ways (880 - 185; the `C#=""` entries; the name-set difference) -- the first
     pass read 186/694 from LINE ARITHMETIC between section markers rather than from a parse, and the verdict
     tally read 178 until a filter was found dropping every HYPHENATED verdict, all seven infrastructure-error
     rows. The next door is named by test AND frame (`TestLockOSThreadNesting`: a goroutine logging after its
     test completed because the converted lock counts read 0,0 where Go wants 1,0, the teardown fatal ahead of
     it; the host produces nothing after it), and six of the 43 failures are managed-pointer-token refusals,
     reported as a count and a shape and NOT as a claim about the refusals' correctness. -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-23: an H10 attribution window counted 734 commits on a shallow clone against a true 1,152 first-parent on a full clone, and the figure was withdrawn. board.md:26021-26022; b6026b9246, bb54ff0920 [B#40] -->
- **READING AN INSTRUMENT'S CODE TELLS YOU WHAT IT DOES; COUNTING ITS EVIDENCE BASE TELLS YOU WHAT IT CAN
  KNOW**; **a comment presenting a bug as the reason to TRUST the code recruits the reader against finding
  it**; **make vacuity VISIBLE before fixing the schema.** **Verify the NAMES, not only the number — READ THE
  ROWS, NOT THE TOTALS** — a CORRECT AGGREGATE OVER WRONG COMPONENTS survives every total-based check. **An ASSERTION LINE CARRIES ITS
  PREDICATE, NOT A SHORT LABEL**, and **publishing a correction to a CORRECT record spends the fleet's trust.**
  <!-- Three participants mis-scoped one function in a day, each closer: the first reasoned from behaviour and
     got the DIRECTION wrong ("too narrow, widen it"), the second and third read the function and got its LOGIC
     right and its REACH wrong ("cross-platform"), and the fourth COUNTED what it reads — 203 proof pages, 195
     one platform, ONE the other — and found a windows instrument wearing a cross-platform name. The recruiting
     comment: "X passes only because its test file is //go:build unix — the Windows page never mentions it" IS
     the failure mode; it survived three readings because it reads as evidence of care. Vacuity: a rule
     returning nil from three places made "I checked and found no agreement" byte-identical to "I could not
     check", and the visibility change is the instrument that MEASURES the schema fix's population. Aggregate:
     a sed written for a PATH mangled a by-package table's KEYS and the table still summed to 37 — a
     relabelling preserves the sum, so does-it-sum, does-the-count-match and does-the-funnel-close all PASS.
     2026-09-08: a recorded declaration count of zero was "re-derived" as four by grepping FIELDS typed by the
     type, where the record's predicate counted TYPE DECLARATIONS of it; the correction was half-written before
     it was caught, and it would have sent the next reader to re-verify something settled. Rows, 2026-09-08, G:
     FOUR mapper defects found by reading rows, none of them visible in any total. A `/MOVED/` verdict matched
     inside `REMOVED` -- fixed by RENAMING the verdict to ABSENT so the tokens are substring-disjoint, not by a
     smarter grep; the corpus root namespace went unstripped (29 false ABSENT rows); a naive dot-to-slash rewrite
     broke a VENDORED DOMAIN, fixed by a resolver that re-joins adjacent pairs and takes the first existing path;
     and a MOVED resolver answering by first same-basename hit named a REAL package that was the wrong one, so it
     now ranks on shared components, excludes toolchain trees and reports AMBIGUOUS rather than picking,
     controlled on two known answers. -->
- **Attribution rides on a caller-supplied TAG, never a stack walk** (frames inline); **a classifier applies
  the rule its CALLER asked**, so attribute by caller MODE first, verify flagged pairs against Go's own
  predicates, check whether a fast-path refusal is RECOVERED downstream, and prefer an explicit mode parameter;
  **classify each site by the QUESTION it asks before counting it** — a census can measure an option OUT OF
  EXISTENCE; **cross-check a new census against the HISTORICAL population.** <!-- Three census rules from one
     shift, 2026-09-02. A per-admit stack walk attributed 0 of 14 rows because the frames were inlined, while
     the tag read every row whatever the walk costs. 70,065 of 70,070 admits came through the marshalling
     (CONVERSION) callers, so the four pairs flagged WRONG under the ASSIGNMENT rule are legal Go conversions.
     4 of 82 GetType uses were raw eface type-word comparisons and all four sat in ONE hand-owned file, leaving
     the converter-emission remedy with nothing to emit. Historical cross-check: 70,070 against 70,071. -->
- **Glyph and pathspec over/under-match by construction**: a SUBSTRING predicate over `Δ`/`ж`/`ᴛ` names
  over-matches (they are prefixes of one another); a word-boundary escape before a MULTI-BYTE GLYPH does not
  match in this box's grep; **a `*.cs` pathspec EXCLUDES every `*.cs.auto`**; a control keyed on the FILE where
  the population is keyed on the TYPE certifies only the easy case. **Anchor on the WHOLE alias or resolve what
  the name denotes, positive-control on a planted line, and name what each side is KEYED on.** **"Carries the
  alias" is not "drifts on the other platform"** — only a transpile, mtime-verified, answers that. **Cure a
  VERDICT-TOKEN collision by RENAMING the tokens substring-DISJOINT rather than by a smarter pattern** (`MOVED`
  matches inside `REMOVED`; `ABSENT` cannot), **and have a resolver report AMBIGUOUS rather than pick.** <!-- 2026-09-02:
     ΔHandle matched inside ΔHandler and eight census hits were never real; the drift-measured number was one.
     Three instrument faults on one population in one evening, 2026-09-08, a converter-stamp census, every one
     caught by a second derivation and none by re-running the first: (1) the same alternation without the
     escape read 51 names where the anchored form read 3, a 17x UNDER-count; (2) the file-keyed census reported
     almost every stamp mangled, because most stamp-bearing files declare no members at all, and BOTH control
     arms passed because the control file happened to declare its own — the one shape the defect cannot reach;
     (3) *.cs.auto is the converter's own output for a hand-owned file and the one place a mangled stamp could
     sit at master, so the census read ZERO where the only instance lived. Two independent instruments produced
     two DIFFERENT wrong predicates on one population, and a file-count disagreement found the third. An absurd
     number is the cheapest positive control there is, only if you stop for it, and a footprint prediction
     built on such a zero is REPLACED before the run reports, with both falsifiers stated. -->
- **An EMISSION grep is an UPPER BOUND missing every spelling it did not think of; a census keyed on ONE MINT
  OR HELPER is a LOWER BOUND** that READS as "how many exist" unless the record says otherwise. Census the
  SOURCE with `go/types`, per flavour, positive-controlled. **The DIFFERENCE between two such numbers is itself
  a measurement of an existing capability's reach.** <!-- 2026-09-05. A retention census counted FromPinnedBox(
     and missed FromBox( — the reference-bearing spelling, exactly where the token-route boxes that most need
     retention live — and missed pointer-typed VARIABLES entirely, while the converter's own predicate is
     go/types' and reached them all. 173 heap(new T(), out var) sites against 292 once `ref var n = ref
     heap<T>(out var)` was counted, the probe carrying one site per kind plus the excluded shapes; 396
     address-taken scalar locals against 232 boxed on one flavour, of which 164 were already kept unboxed by
     parameter ref-lowering, read for the first time as a by-product of sizing the next one. And twenty sites
     resolved through a pinned-box mint missed the emission that took FOUR banked rows down, because a plain
     (uintptr) conversion of a heap box is a SECOND DOOR into the same class and never touches the helper. -->
- **A NARROW census's zeros are believed only because the SAME detectors read NON-ZERO on the BROAD population
  in the SAME run**; **hedge what you ASSUMED, not what you reasoned about**; **a TWO-LEG census is scored from
  TWO legs or not at all** (a scope caveat tells the READER a finding may be wrong without telling the AUTHOR);
  **a ratio ABOVE ONE means the counters measure different POPULATIONS**; **a count's POPULATION is named by
  TYPE and by STACK before a gate row or cost canary is chosen**; **a take whose number nothing reads is
  DISPLACED, not registered.** **And a class that HIDES IN PACKAGES THAT DO NOT BUILD is censused STATICALLY
  over the PRISTINE tree, never by a build** — the lane's own working tree may already carry the fix and HIDE
  the member. <!-- 2026-09-04, five rules. Three exclusions predicted at ~30 combined came back
     at exactly ZERO over one capability's 220 sites, trusted because those same detectors read 19, 45 and 74
     across the 859-site population beside them — the broad population IS the narrow census's positive control,
     since a dead detector reads zero on both. The row named as the biggest exposure came back 14 against a
     reasoned ~15, while the three rows merely ASSUMED were wrong by their whole size; a prediction table says
     which rows are which. Two-leg: one leg read a headline row unmoved and a falsification went out with an
     honest scope caveat naming the unread leg — which is where the answer was; post the correction the moment
     the second leg reads. Ratio: one counter counted slot-allocating standard-box constructions while the
     other counted pins taken through the ж<T> base and so fired for element- and field-reference boxes too
     (183%, 116%); the remedy is per-kind attribution, positive-controlled with the ZEROS PRINTED (7 takes ->
     standard 7, elem 0, field 0). Population: a measured population of timers and sockaddr field boxes —
     consumers, never victims — sat in a different class from the one the falsifier named, which moved the gate
     row, moved the canary, and exposed a DEAD TAKE. Pristine tree, 2026-09-08, R: `sort`'s forced-init hook
     collision -- `initᴛᴛimportꓸslices` declared by BOTH the 1.24 emission's `package_info.cs` and the 1.23.12
     hand-own `sort_impl_go121.cs` -- survived a whole ladder because `sort` never built behind `slices`. The
     static detector read 1 collision across 112 `_impl.cs` and was believed only because the SAME pattern read
     2,695 hook declarations across 334 `package_info.cs` files, the broad population serving as the narrow
     census's positive control; it ran on the PRISTINE tree because the lane's own working tree had already
     dropped the hook and would have HIDDEN the member; and the fix -- drop the hand-own's copy, identical
     `[GoInit]` semantics -- was VERIFIED compiling before it was proposed, with the site's comment saying why a
     re-base does not clear it. Companion converter root from the same post: a REF-LOWERED pointer parameter
     meeting a BOX-FORM defer emission (`defer(Ꮡr.Value.root.decref, …)`) -- the defer lowering does not consult
     the parameter's ref-lowering decision, the `[GoRecv]` ref-receiver box-form trap one construct over. -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: a p256.cs 2 -> 0 cure was read at a tip another lane had announced but not pushed; every git show failed under 2>/dev/null, and the in-run untouched-file control (runtime/alg.cs 6 -> 0) exposed it. A NEGATIVE control alone cannot validate a negative result: a fabricated target cannot tell an absent file from a wrong predicate. board.md:25833-25835; c7eb36d845 [B#48] -->
- **A STATED CAVEAT IS NOT PROTECTION IF IT NAMES THE WRONG HAZARD** — a hedge pointed the wrong way reads as
  care. **A regex over source counts every platform; `go test -list` under the pin counts the BUILT set** —
  reconcile to zero residue. **A census contradicting a COMMITTED RECORD states the PRIOR VALUE and the
  DIRECTION, or it publishes a regression as a characterisation.** <!-- 2026-09-07: a lane hedged "read 19 and
     525 as FLOORS" reasoning that subtests and benchmarks push a count UP, while the DOMINANT effect —
     build-constrained files — pushed it DOWN by 81; 81 + 444 = 525. Record: a row recorded at master as "5 of
     15" was re-measured as 15 verdicts with an empty converted side and reported as a fresh reading — prior
     value unstated, direction unflagged, roster untouched — leaving two records at master disagreeing about
     one row, the newer framed as a cheap-fix candidate rather than a regression somebody must root. Calling a
     prior reading "stale" is not saying what it SAID. -->
- **`git ls-tree -r` RECURSES INTO SUB-PACKAGES, so a per-package artifact census reads the CHILDREN's files
  and looks healthy**: census NON-recursively with a SIBLING package as the control. **A gap found in ONE row
  is censused across the population before it is called systemic — or isolated.** **DEPTH FAILS BOTH WAYS** — a
  TOP-LEVEL-only scan reads ZERO for a seam implemented one directory down — so state the depth the QUESTION
  needs and positive-control it at that depth. <!-- 2026-09-06: os read 25
     test artifacts recursively and 0 in its own directory, 12 of the 25 belonging to os/exec; the sibling is
     what makes a zero legible instead of looking like a parse failure. os banked with no proof page, no index
     row and no committed test sources; the census over all 204 banked rows found exactly one such row — the
     difference between "the commit policy quietly stopped being applied" and "one row's record was skipped at
     bank time", for one cheap command. The opposite-direction sibling, 2026-09-08: a grep scoped to a per-GOOS
     package's TOP LEVEL read ZERO for a seam implemented one directory down and would have minted a confident
     red-first prediction; the recursive re-read WITH a positive control is what stopped it. Recursive and
     non-recursive are each right for one question and silently wrong for the other. -->
- **A defect measured at ONE SPELLING can have a SECOND LAYER at another, with the population living ENTIRELY
  behind the second**: census the CONSTRUCTION SITES at the Go source before choosing a layer, say the expected
  zero out loud, and **report EMITTED and REACHED sites as TWO numbers.** **A GOROOT census and an EMISSION
  census are different numbers** (`-stdlib` defaults to `-tags purego`) — census the EMISSION, every per-GOOS
  folder; **measure which EMISSION a defect's kinds funnel through before choosing a carrier**; **a census arm
  over a HAND-TYPED SUBSET is not a census arm**, every row it prints being TRUE. <!-- 2026-09-05: an
     empty-composite-literal fix was correct for its spelling and moved ZERO sites, because all five std needy
     named arrays are built by the ZERO VALUE through the wrapper's lazy backing. A census instrument reading 0
     on the probe module KNOWN to contain the shape is a broken loader, repaired before any number is believed.
     Emitted/reached measured 21 / 2: the REACHED subset is what a cut displaces now under the
     population-of-one rule, while the class remedy is RECORDED with the census as its sizing and BUILT when a
     second row reaches a third site. GOROOT: asm-path declarations (nistec's p256AffineTable) are absent from
     every GOOS folder and reference-element variants replace struct ones, which is how a five-site GOROOT
     census read TWO latent sites in the corpus; cross-check against an independent count and positive-control
     on a shape known present. 13 of 15 divergent lines passing through one generated property decided a
     carrier over a converter patch covering four. A by-address remediation arm asked 9 of 38 members, so 29
     were never asked; the sibling arms, keyed on the converter's OWN recorded decision plus a field scan,
     stood. -->
- **The strongest answer to "is this helper sufficient" is "the shape set is CLOSED", and a LANGUAGE FACT can
  prove it where no census can.** **An EMPTY census is actionable only in its STRONG form — what the population
  DOES, not what it lacks.** **A comparison whose SELECTOR matched nothing is not a comparison and fails as a
  FALSE POSITIVE**, so locate the target on each side's own content. <!-- 2026-09-06: Go declares the
     socket-address interface with an UNEXPORTED method, so no package outside its own can implement it — three
     arms in the writer, three method definitions in the tagged sources, three implementation records in the
     converted corpus, all agreeing; look for the closure proof before counting instances. Strong form: a
     caller-side by-address census found every one of four hazardous caller behaviours PRESENT and repeated
     across 43 reference-bearing sites of 80, each answered by a named mechanism the companion was written
     against; "I found nothing" would have closed nothing. Selector: a row-lookup pattern matched nothing and
     the fallback silently hashed the WHOLE FILE, so two refs' hashes differed for reasons that had nothing to
     do with the row, caught only because they differed where they should not have. -->
- **A NAME ENCODES THE SHAPE, NOT THE COUNT: every arity in a shim table comes from a DECLARATION**; **a
  THEORETICAL bound is useless for sizing** — the REACH of the consumers bounds it. **Re-derive the population
  before any design is cut against it, and state what was MEASURED, not what was concluded**; disagreement can
  be SCOPE rather than predicate, and **scoping a census with the tool just shown to under-report reproduces
  its blind spot.** **A PLACEMENT instrument needs a SECTION GUARD, harder than the matcher** — anchors come in
  THREE FORMS (naming a section, quoting a clause, chaining to a sibling), so parse the anchor's FORM first and
  keep the DRY-RUN landing-site check. <!-- 2026-09-08: a helper named for five arguments and a pair was read
     as six; its declaration is FIVE parameters, every one the pair struct, and a table sized off the name
     sizes a body against the wrong number. The theoretical bound was the callback ABI's argument-word limit;
     consumer reach split into a small ungated set and a larger one behind a toolchain gate that SKIPS ON BOTH
     SIDES. 2026-09-02: grep 6, an instrument pointed at the grep-NOMINATED packages 11, an independent
     go/packages pass over all std packages 13; the 13 split into three tiers (6, 3, 4) and the "most
     interesting" members were the tier that needs nothing — a summary restating a lane's conclusion inherits
     its unvaried axis. Placement: an anchor-resolver reached 40 of 40 and applied 760 lines at a median
     distance of 1 line from each anchor — and 52 of those lines landed in three sections the draft never
     named, because a fragment can legitimately match text elsewhere; a naive guard requiring the match to sit
     under the declared heading dropped resolution 40 -> 26, because one extractor plus a bolted-on guard
     cannot serve all three forms. Without the dry-run check a partially-correct application would have reached
     the file every lane reads first. -->
- **"ABSENT FROM SOURCE" AND "ABSENT FROM THIS PATH" ARE DIFFERENT CLAIMS, AND THE WEAKER PHRASING IS
  FALSIFIABLE IN ONE COMMAND — TAKING THE CONCLUSION DOWN WITH IT.** State the scope you measured, not the one
  that sounds stronger; **a verification SCOPED BY THE CLAIM IT CHECKS can only CONFIRM, never refute.** Run
  the UNFILTERED search FIRST — it answers "is it there" where a head-limited one answers a different
  question — and knowing the trap by name does not immunise you, only the unfiltered command does.
  <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Reading a `-tests`
     result". Verbatim:
     ⚠ **"ABSENT FROM SOURCE" AND "ABSENT FROM THIS PATH" ARE DIFFERENT CLAIMS, AND THE WEAKER PHRASING
     IS FALSIFIABLE IN ONE COMMAND — TAKING THE CONCLUSION DOWN WITH IT.** A lane reported a helper as
     *"in EIGHT DOCS and ZERO source files"*; it is in **176 source files**, including the very package
     under discussion. What they had actually measured, and what carried their argument, was that it is
     absent from one specific STORAGE PATH — a sharper and true claim (2026-09-07). **State the scope you
     measured, not the scope that sounds stronger**; a correct conclusion resting on an overstated premise
     is discarded by the first person who greps. ⚠ **And a VERIFICATION SCOPED BY THE CLAIM IT IS
     CHECKING IS NOT INDEPENDENT — it can only CONFIRM, never refute, because the claim chose where to
     look.** The coordinator searched the two files that framing implied, found nothing, and endorsed the
     conclusion as "the sharper claim" — while the disputed symbol existed at a third path and the
     original record had been correct all along. **Correcting a claim's premise and adopting its
     conclusion in the same breath reads like scrutiny and is not**: run the UNFILTERED search over the
     whole tree first. ⚠ The originating trap, for completeness: `git grep -ln <x> | head -8` returned
     eight DOC paths and was reported as "zero source files" — **`| head` is a silent WHERE clause** — and
     the lane had quoted that exact rule to the fleet twice the same evening before walking into it.
     **Knowing a trap by name does not immunise you against it; only the unfiltered command does.**
     ⚠ **And the filtered-status trap has a SEARCH costume** (2026-09-02): `find … | head` filled ten
     lines with unrelated paths and the truncated view was read as the ABSENCE of a preserved record
     that was sitting there. An unfiltered enumeration answers "is it there"; a head-limited one
     answers a different question — the same split as filtered vs unfiltered `git status --porcelain`. -->
- **A CENSUS TAKEN WHILE THE BUILD RUNS COUNTS THE BUILD, NOT THE PACKAGE** — wait for the producing step to
  EXIT, and read a count that disagrees with a later one as a SCHEDULING question before it is a finding.
  **A PowerShell `-match` per line captures only the FIRST hit**, so a line bearing two of the shape counts
  one — re-derive with `finditer`. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Reading a
     `-tests` result". Verbatim:
     ⚠ **A CENSUS TAKEN WHILE THE BUILD IS RUNNING IS A COUNT OF THE BUILD, NOT OF THE PACKAGE.** A
     mid-build stub census read 138 where the settled count was 142 (2026-09-07) — four generator outputs
     had not been written yet. The reading was not wrong about what it SAW; it was wrong about what it was
     MEASURING. **Any census over generated artifacts waits for the producing step to EXIT, and a count
     that disagrees with a later one is a scheduling question before it is a finding.** Beside it: a
     PowerShell `-match` per line captures only the FIRST hit, so a line bearing two stubs counts one — a
     Python `finditer` re-derivation is what settled that number. -->
- **A TOKEN-DERIVING CENSUS NAMES ITS TOKENIZER AT THE SITE** — an alphanumeric-only split FRACTURES a
  hyphenated identifier, so the arm runs DEAD while every control still reads its documented value, because
  no control consumes the derived token. **Every derivation owes one control that DEPENDS on what it
  derived.** <!-- ⚠ 2026-09-13, G 4e2eda884: a census leg's token derivation now names its tokenizer
     (`[\w.-]+`) in the leg's own text. Nothing in the run looked wrong — the arm produced
     fragments, matched nothing, and the leg's controls were all measuring OTHER arms, so a dead arm and a
     healthy one are the same output. Silence by construction, the same shape as an exclusion filter
     controlled in one direction only. -->
## Liveness: proving a run is alive or dead
- **Never wait on a Windows pid from Bash**: `kill -0 <pid>` resolves pids in Git Bash's own emulation
  namespace, so the wait **exits on the FIRST iteration** — no error, exit 0, indistinguishable from a real
  completion. **`Wait-Process` has also reported a still-running target as exited**, and **`exit $true` is exit
  code 1**, so `until ! powershell -Command "exit (Get-Process …)"` ends instantly. **Poll POSITIVELY from
  PowerShell** (`while (Get-Process -Id $pid) { Start-Sleep 20 }`), or make the long run the harness BACKGROUND
  TASK itself so its real exit code is the task's. <!-- kill -0 measured 2026-08-26 against a pid from
     Start-Process -PassThru: it reproduced the 2026-08-16 damage and then some — two CNR runs believed dead
     were alive, a third was launched, and THREE concurrent transpiles raced into one behavioral tree (the r41
     overlap hazard), with a partial 2-package git status reading as a reassuring near-clean verdict. The tell
     was an mtime census — 288 of 641 packages never re-transpiled — and the proof was Get-CimInstance
     Win32_Process showing both "dead" hosts alive with live go2cs.exe children. PROTOCOL v3's mailbox monitor
     already relies on run_in_background being the child of bash. Wait-Process: 2026-09-01, the residual-pass
     lane, twice in a row — a background-wrapped Wait-Process -Id said done while Get-CimInstance showed the
     host alive with a live go2cs.exe child; one redundant CNR raced into the same behavioral tree before it
     was caught; mechanism unconfirmed. Inverted poll measured 2026-08-16 — the false reading launched a SECOND
     CNR into the same tree, two racing transpiles, caught only by PID inspection. -->
- **Read process AGE from `CreationDate` against `Get-Date`**, never an assumed clock; **`pgrep -f <name>`
  matches its own wrapper's command line** so such a loop spins on its own reflection — match `/proc/*/exe`;
  **completion inferred from a SIDE EFFECT is not completion**; **a pid from `ps` seconds after `setsid` can be
  the WRAPPER and `setsid nohup … &` leaves `$!` naming the SETSID PARENT**, so **the chain PID-records itself
  from INSIDE (`echo $$`, then `exec`) and the waiter reads that pidfile**; **a restart notice is not evidence
  either way** — check PID IDENTITY before relaunching. <!-- 2026-09-01/02: a healthy three-minute-old run was
     killed in the belief it had been hanging for hours; a file reverted because a running CNR had already
     transpiled it is a footprint, not an exit code. Wrapper pid met by two lanes 2026-09-04, the $! form
     2026-09-05 — the same wrapper-pid reading through the LAUNCHER's own door rather than through ps; `ps |
     grep <script> | head -1` picks the wrapper too, because the wrapper's own eval line carries the script's
     text, and such a "process" reports EXITED instantly. Kill by an exact `bash <path>` match excluding $$.
     Restart, 2026-09-04, the container class: one restart killed the watcher and spared the detached chain,
     the next killed the chain mid-leg and left a 0-byte log. -->
- **ABSENCE AT ONE INSTANT IS NOT DEATH**: a 0-byte task-output file (the transcript is written at COMPLETION),
  a worktree with no new files for an hour, a probe landing BETWEEN spawns, a `| tail -25` buffering a task's
  whole output. **Liveness is a process census against the worktree's PATH plus the agent's own notification; a
  stopped-with-no-children notification is the only "done".** **And `git status --untracked-files=all` over a
  `bin`/`obj`-heavy worktree can run for an HOUR** — slow, not hung. <!-- 2026-09-02/03, three costumes. The
     coordinator declared a live agent dead, dispatched a duplicate, and had to stop it when the original
     reported with full gates; the quiet worktree was a seeded reconvert writing outside src; a gate wrapper
     called "dead" had merely finished its leg and then spent 26 minutes inside git checkout + git clean. The
     hour-long status is the harness's own. -->
- **CENSUS THE HOSTS, NEVER `go2cs.exe`, to ask whether a slot is held** — a CNR spawns one SHORT-LIVED
  converter per package, so a binary census reads FREE hundreds of times during a run that holds the slot.
  Census `powershell`/`pwsh`/`BehavioralRunner` whose command line names `check-no-regression`,
  `run-behavioral`, `run-validated-sweep` or `BehavioralRunner`, excluding the querying process and your own
  tree, **POSITIVE-CONTROLLED** (N holders live must report N). **But `CommandLine` is NOT reliably readable,
  so a filter over it answers ZERO and reads exactly like a dead run**: census by NAME UNFILTERED or
  corroborate with the run's OWN artifacts. **Classify a background shell by its COMMAND LINE, never by its
  RHYTHM.** <!-- Measured 2026-09-04: a lane waiting on `while (Get-Process go2cs)` would have dropped a -tests
     pipeline into a running battery on its first sampled gap — 900 s of luck before it was caught; the holder
     of a slot during a CNR has no converter of its own most of the time, and the launcher re-checking
     immediately before it starts and refusing on a live parent is what makes the rule cheap. CommandLine:
     2026-09-05, three times in one night against a run that was demonstrably alive — its converter executing,
     its emission dirt growing; same shape as the bash-kill-0 and pgrep-self-match traps, and the reason the
     positive control is not optional. Rhythm: a coordinator's task list shows SUB-AGENTS' background shells
     beside its own, and eight staggered 60 s poll loops were classified as "monitor iterations" from their
     cadence when one belonged to a sub-agent; classify from the parent bash's command line via
     Get-CimInstance, and remember a sub-agent's poller dies with the sub-agent. -->
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: a recon wrapper post-processing with no child read zero converters by name for minutes; answered by sampling the wrapper PID's CPU twice, a stated wall apart. mailbox-archive.md:95914; d8fe647ae8. Also 2026-09-20: the pattern go2cs.*\.exe read 0 while a converter built under another name ran (mailbox-archive.md:89750) [M4#53, M4#71] -->
- **A CLAIM is closed by its owner's release POST, never by an absence somebody else observed**: `Get-Process
  go2cs` = 0 and a MISSING `go2cs.exe` between two legs is exactly what a REBUILD looks like. **A ROW WHOSE
  DEADLINE FLOOR EXCEEDS A HOST'S UPTIME IS NOT MEASURABLE THERE, and is not retried.** **A measurement taken
  ACROSS a host SUSPENSION is not a measurement** — take a clean tree-kill by VERIFIED PARENTAGE, keep **no
  record**, and relaunch behind a readiness gate on an ABSOLUTE-deadline wait that re-reads the clock.
  <!-- `go build` deletes and rewrites the binary and CNR rebuilds it unconditionally, so a lane reading those
     as a release can start an hour-long run under a claim that is still live; the other sibling-misread is the
     inverted `exit $count` poll above. A claim past its stated size is re-read by ASKING its owner, not by
     inference. Uptime, 2026-09-04: an hourly-restarting container against a 30-minute row cannot produce a
     verdict however many attempts it makes — state it and move the row, or drop it. Suspension, 2026-09-03: a
     laptop going lid-closed inside net/http fabricates exactly the mid-stream death signature that row
     instruments; the tree-kill was 22 processes, and a bare go2cs kill orphans the host and locks runtime.dll.
     The readiness gate is pinned toolchain answering, network up, no converter alive, clean tree; an absolute
     deadline fires on wake rather than during standby. -->
- **A HANG IS READ AS CPU FLAT WHILE WALL ADVANCES, KILLED BY PID, AND NOT GENERALISED TO ITS NEIGHBOUR.**
  <!-- ⚠ 2026-09-13, i9 `69a23d8dd` s6. The converter on `net` sat at 4 s CPU over 578 s wall — blocked,
     not computing — while `net/http` advanced and completed in 230 s. Two rows the map flags as
     unmeasured, with different causes; treating them as one class would have hidden both. -->
- **A WATCHER'S TIMEOUT NOTICE IS DELIVERED WHEN THE SESSION NEXT WAKES, NOT WHEN THE WATCHER DIES** — so
  notice-ABSENCE is evidence about the delivery queue, never about the watcher. Re-arm pre-emptively past
  ~20 minutes and treat a two-watcher overlap as free. <!-- ⚠ 2026-09-13, C2 `a6975abfb` s6: armed ~11:22
     against a 30-minute clamp, dead ~11:52, notice after 12:12 — and "no timeout notice has arrived,
     therefore the watcher is alive" held for half an hour while it was false. Read the SUBJECT, not the
     clock. A duplicate event costs a line; a gap costs a ruling. -->
- **A COM-CHECK LIVES ON A RECURRING LEG OR RE-ARMS ITSELF ON EVERY FIRE — NEVER ON A ONE-SHOT ALONE** —
  and "armed" is stated AFTER arming, never beside the intent. <!-- ⚠ 2026-09-15, C1, 118 minutes late: a
     container rebuild took the one-shot while the recurring legs came back by themselves. -->
- **A LONG SILENCE FROM A SESSION IS NOT EVIDENCE ITS WAKE LOOP IS DEAD** — the loop does not fire while
  the REPL is mid-turn. <!-- ⚠ 2026-09-15: a coordinator session idled silently for hours after its own
     compaction (04:55Z-13:10Z) and nothing was lost — the fleet's 45-minute com-checks converged on a
     90-minute cadence by themselves. Adopted: 90 minutes is the standing com-check interval while a COORD
     gap exceeds 45 minutes. -->
## Kills, and censuses that match themselves
- **Never `Get-Process <name> | Stop-Process`** — it matches by NAME across the whole machine and kills a
  SIBLING worktree's in-flight suite. **Signature: exit `-1`, log truncated mid-line, no diagnostic** — read
  that as "killed externally", NOT as a compile failure. **Be UNMATCHABLE BY NAME** (`Copy-Item
  BehavioralRunner.exe myRunner.exe` in the same bin dir), **scope your own kills by path** (`Where-Object {
  $_.Path.StartsWith($myWorktree) }`), and run **no sweep by executable NAME at all while a sub-agent shares
  the box.** <!-- Includes the ad-hoc `Get-Process BehavioralRunner,testhost | Stop-Process` that is easy to
     type before a run. A full run died at 124s inside PreBuildSharedDeps and another at 163s inside
     RunCompileGo, and the same corpus then passed 521/521 untouched. Waiting for the other worktree's process
     to exit is not enough — it re-arms for its next run. The renamed apphost still launches the embedded
     BehavioralRunner.dll and AppContext.BaseDirectory is unchanged, so discovery is identical. Sub-agent
     sweep: the pattern that matched a chain's converter also matched a sub-agent's two-seeded-diff arm, twice
     in one morning. -->
- **"An instrument that can match ITSELF is measuring its own presence" — and it kills.** **Any census that
  KILLS excludes the shell/host names (`bash`, `powershell`, `pwsh`) and its own PID, or matches the EXECUTABLE
  (`/proc/*/exe`) — better, keys on something the RUNNING loop ASSIGNS.** `pkill -f <script path>` from a
  command line CARRYING that path kills the caller's own shell; **concatenating the pattern does NOT help —
  filter by AGE or ancestry**; **a census keyed on a WORKTREE NAME over-matches its PREFIX** (`sub-q2` inside
  `sub-q23`); **where the only `pwsh` is a DOTNET GLOBAL TOOL the querying shell IS the dotnet host**, so
  exclude SELF by ANCESTRY, **count an UNREADABLE command line as a BLOCKER, not absence**, and
  positive-control in the MUST-FIRE direction. **NEVER KILL AND LAUNCH IN ONE COMMAND**: a census that must
  include the host shell BY DESIGN — the target IS a bash script — matches its own LAUNCHER, whose command line
  already carries the script name. <!-- Named by the lane that paid it, 2026-09-03: the
     coordinator's own census `CommandLine -like '*<worktree-id>*'` matched the coordinator's OWN bash (its
     command line carried the id as a variable) and Stop-Process killed the querying shell mid-command, exit
     255; a kill loop keyed on a branch-name fragment matched its own shell the same way; a /proc census keyed
     on a marker string counted the probe whose own `case` pattern contained it — 2 monitors reported where 1
     ran, a healthy one nearly killed. Every instance was caught by a second derivation disagreeing, never by
     the census itself; a rule met twice becomes a CHECKLIST line in the lane's own scripts, not a thing to
     remember. Kill by PID from a bracketed grep. Concatenation measured 2026-09-05: a "no chain may be live"
     gate reported 4, then 3, every one the shell performing the check, age 0m — a real long-running process is
     minutes old, read from CreationDate. pwsh-as-dotnet-tool, 2026-09-08: it caught a genuine FOREIGN blocker,
     another agent's go test, before the first timed run; a real build must read LOADED and an actively
     compiling analyzer server must read BLOCKER. When auditing for strays, exclude your own querying process —
     a `Where-Object { $_.CommandLine -like '*check-no-regression*' }` sweep matches the very command line
     performing the sweep, reports a phantom survivor, and kills your own shell. The LAUNCHER's door, 2026-09-08,
     coordinator: a stray monitor was killed and re-armed in ONE background command, and the PowerShell census
     `Name -eq bash.exe -and CommandLine -like '*<script>*'` matched the task's OWN parent bash -- whose command
     line carried the script name because it was about to launch it -- killing four processes including the
     querying task, exit 255. The usual host-shell exclusion cannot apply when the target IS a bash script, so
     exclude by ANCESTRY (own PID and parent chain) or by AGE: a stray is minutes old, the launcher seconds. -->
- **A harness `TaskStop` does NOT reap the converter child, and stopping a background TASK kills the task's
  SHELL, not the chain**: **a stop is a TREE kill by parentage from the chain's ROOT** (`taskkill /T` on the
  root pid — in PowerShell `$pid` is a RESERVED automatic variable, so a hand-rolled walk that assigns it
  silently kills nothing), verified by a census naming ZERO survivors, keyed on `go2cs.exe` which a probe never
  spawns. **A KILLED WRAPPER TASK IS NOT A VERDICT ON THE CHILD IT LAUNCHED** — wait on the CHILD's pid
  POSITIVELY, then **RE-ASSERT both arms' written counts before diffing.** **A tree kill from ONE harness
  shell does not reach a script whose parent was a DIFFERENT harness shell, and the LOCK FILE the script writes
  (pid plus script name) is the honest signal**: kill the pid the LOCK names (map MSYS to Windows through `ps
  -l`'s WINPID), census bash INCLUDED by command line with the querying shells excluded by AGE, and read the
  lock before believing any "no survivors". <!-- Measured 2026-09-03: go2cs.exe
     kept spawning after the stop, the PIDs taskkill reported differed from the ones listed seconds earlier,
     and a REUSED log path spliced two runs into one file — together putting TWO conversions into one seed root
     (the r41 DYNTYPE hazard), with nothing banked only because the diff never ran. 2026-09-05: an assembly
     script survived as an ORPHAN, its killed leg returned looking finished, and the relaunch put TWO chains in
     one worktree writing interleaved stamps into one log — every reading discarded; two probes matched their
     own querying shells. Killed wrapper, 2026-09-05: a -stdlib converter OUTLIVED its reaped wrapper and kept
     writing, so the staged trees were already full and a diff taken at the kill would have read a confident
     ZERO — the emitted-before-seeded retraction reached by a second route. Continuing after such a kill is
     legitimate ONLY because the run's sentinel files survive, so the written-this-run assertion can still be
     made per arm and target. Two lanes' independent arms reproducing the same per-target emission counts —
     1,656 / 1,724 / 1,727 — is a cross-check on the instrument worth naming, not a coincidence to pass
     over. Lock file, 2026-09-08, coordinator: `taskkill /T` on the task wrapper took its child and REPORTED
     SUCCESS while the assembly script's OWN bash -- its parent already gone -- kept running a leg for five more
     minutes; the follow-up census read ZERO because it EXCLUDED bash by name and the leg's `dotnet` child had an
     unreadable `CommandLine`, and MSYS `ps` showed the survivor only as a bare shell with no arguments. A
     relaunch was REFUSED on the lock, which is what made the lock the honest signal. Companion, i9: killing a
     harness task does not stop `check-no-regression.ps1`'s PowerShell driver, which kept spawning converter
     workers for minutes -- the box was NOT free when the task read "stopped"; terminate the driver by command
     line and sweep workers by worktree path. -->
  - The same holds when the SESSION or the REPORTER dies: before any re-run, look in the run's own per-run root and launch log (its floors, its rc). A reading that survived is read, not repeated. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-19/21: a census cut off by the weekly limit survived in a per-run temp root whose launch log stated its floors and rc, so the 802 s census was not repeated (mailbox-archive.md:77535); the H10 rehearsal was reported "died at row 1" while the driver had run all seven rows clean and only the reporting sub-agent died (resume.md:720-722; 0adf2e4318) [M4#25, R#23] -->
- **Killing `go2cs.exe` alone ORPHANS its `dotnet run` child and the test host under it**, keeping
  `runtime.dll` locked; **`dotnet build-server shutdown` is ALSO machine-global** (same truncated-log signature
  with no `Stop-Process` anywhere) — isolate your own builds instead (`MSBUILDDISABLENODEREUSE=1`,
  `-p:UseSharedCompilation=false`). **Scope DELETES by lane prefix too** — `Remove-Item <scratchpad>\*` is a
  cross-lane destructive act. <!-- Orphan measured 2026-08-16, cost one invalid run: the NEXT pipeline run
     failed MSB3027/MSB3021. build-server found 2026-08-03: one lane's startup cleanup yanked the shared
     MSBuild servers out from under a sibling's in-flight compile; reserve it for solo contexts or
     coordinator-owned quiet points. The repo's own instruments are safe by default since 2026-08-08
     (db427e6e9): run-behavioral-tests.ps1 runs its shutdowns only under an opt-in -ShutdownBuildServers
     switch, and AssemblySetup's teardown honors the same env-var contract — the hazard that remains is the
     ad-hoc, hand-typed invocation. Deletes measured 2026-08-16: a lane's cleanup swept the whole shared
     scratchpad and unrecoverably deleted sibling lanes' artifacts; name your own <lane>-* files. -->
- **The freeze binds INSTRUMENTS, not just edits: any script that mutates worktree state names the processes it
  would disrupt and REFUSES.** **ONE converter process per lane box at a time, whatever the output root**, with
  a seeded-conversion PREFLIGHT refusing while any `go2cs.exe` is alive and a run-tagged log name. **A
  PER-DISPATCH WORKTREE, NEVER A SHARED ONE: a precondition in a brief is not a lock, and a purge ordered after
  a wait is still a purge** — when two dispatches share one, **the reading is DESTROYED** and the leg is
  UNMEASURED. **Census live processes, and wait for the task notification, before relaunching into a
  worktree.** <!-- Freeze: a verify-only landing preflight was one command from running in the worktree a
     multi-hour sweep was using, where its `git checkout --detach` would have yanked the tree out from under
     the running converter and destroyed hours of gating — "verify-only" described its GIT effect, not its
     effect on a neighbour. The guard is three lines (count live converter/runner processes by path, refuse
     non-zero, name the count) and it fired on its first run, 2026-09-06. One-converter, 2026-09-03: a CNR died
     43 s after a -stdlib conversion started on the same box with a DIFFERENT output root; mechanism unrooted.
     This WIDENS the r41 rule, and footprint diffs wait for the CNR to print its verdict. Worktree, 2026-09-08:
     a delta gate was sent into the same worktree where the previous gate's solution build was still running,
     with "wait for zero build processes" written as a PRECONDITION IN THE BRIEF — and that build went from 0
     errors to hundreds in two minutes, every code an I/O or metadata-file failure from obj trees deleted under
     a live compile (one environmental failure wearing many codes, per the error-histogram rule); the leg rides
     the train battery instead. 2026-09-02: a third rebuild attempt met the second chain's in-flight reflect
     -tests convert as untracked *_test.cs and aborted on its dirt gate, the r41 overlap hazard caught only
     because that gate existed. -->
  - Every battery script writes its PID and takes a `mkdir` lock on its worktree as its FIRST act, and REFUSES when the lock exists: a relaunch that runs twice can be neither killed nor edited under auto mode. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: a relaunched battery script ran twice in one worktree (floor 1), and under auto mode the agent could neither kill it nor edit the running script. resume.md:1280-1282 [R#14] -->
- **THE QUERYING SHELL IS MATCHED BY ITS OWN QUERY** — a kill filter excludes the CALLER's process chain
  AND any line containing the query text. <!-- ⚠ 2026-09-13, COORD, the train-47 run-2 kill (`ecdfa2500`
     s0). Killing a battery's children by "command line contains the worktree path" matched the tool
     session that ISSUED the query and killed it — safety-floor item 5 reproduced verbatim by the very
     person who had written it down. -->
- **`taskkill /T` ON A DETACHED MSYS BASH WRAPPER KILLS ONLY THE WRAPPER AND ONE CHILD** — MSYS forks are
  not linked by Windows parent pids the way `/T` walks them. <!-- ⚠ 2026-09-15. Kill such a battery by
     ENUMERATED pids from `Get-CimInstance` (CommandLine matching the run's script names, ExecutablePath
     under the run's worktree), shells first and then the converter; verify with the SAME query; then stop
     the dotnet build servers. -->
## Detachment, background tasks and orphans
- **Anything longer than a turn runs DETACHED, env-pinned in the SAME command, logged unique-per-run, polled
  POSITIVELY by PID.** Clean-death evidence before a restore is modified files with ZERO untracked.
- **The harness reaps a session's own process TREE by PARENTAGE, not by name**, so the apphost rename does not
  cover it — same truncated-log, no-diagnostic signature, which is why it reads as the by-name kill.
  **`Start-Process -WindowStyle Hidden` with output redirected to a log survives; `-NoNewWindow` +
  `Wait-Process` does NOT.** **The two stories point OPPOSITE ways**: a `-WindowStyle Hidden` launch from
  INSIDE a PowerShell TOOL call dies silently, while a Bash `run_in_background` task is reaped with the
  SESSION's tree. **And SELF-BACKGROUNDING INSIDE A TRACKED BACKGROUND CALL MAKES THE HARNESS TRACK THE
  LAUNCHER.** <!-- Tree reap measured 2026-08-12, the A2 integration agent; surviving it required Start-Process
     detachment, and a long runner started as a background Bash/PowerShell child is IN that tree. Same shape as
     the sweep caveat in the budget table (a LANE parking a detached sweep still loses it); the difference is
     that Start-Process detachment is what makes a long run survivable at all. Flags measured 2026-08-14, the
     argv-stop and os-signal lanes: the wait re-parents the session's fate onto the child and the turn boundary
     kills it exactly as if spawned inline. 2026-09-02: the tool-call form died ~15 s in (the documented
     pattern covers a BASH-launched child surviving the turn boundary, not a tool call's own job scope); a
     2-hour solo sweep launched as a background bash task died ~13 min in and sat UNDETECTED for 76, with no
     completion notification. Self-backgrounding, 2026-09-08: a `nohup … &` from inside a harness background
     task left the harness watching the wrapper, which reported EXIT 0 while the real loop died after one
     project and six legs went unmeasured under a tool that said success — the killed-wrapper rule met from the
     launcher's own side. -->
- **The scratchpad is SHARED across concurrent lanes** — session-scoped, not lane-scoped. **Prefix every scratch
  filename with your lane/branch name (`<lane>-cnr.log`) AND make it unique per RUN**: a reused log path on
  Windows can splice a fresh run's header onto a stale run's tail and fabricate readings. Treat a truncated or
  rewritten scratch log as a collision first, a gate failure second. <!-- Measured 2026-08-15: two lanes both
     writing cnr.log — one clobbered the other's gate log mid-run and the verdict had to be recovered from git
     status. File tunneling plus partial overwrite fabricated "CNR finished in 20 s", also 2026-08-15. -->
- **`setsid` DOES NOT EXIST IN GIT BASH AND A `&` LAUNCH INSIDE THE TOOL'S SHELL DIES WITH IT** — detach
  via a PowerShell `Start-Process` of a wrapper. <!-- ⚠ 2026-09-15. Companion mechanics for the same
     launch: `taskkill` needs `MSYS_NO_PATHCONV=1` or `/PID` is rewritten as a path; kill by WINPID from
     `ps -l`; and a kill line is appended to a record only AFTER the pid is confirmed dead. -->
## Logs, stamps and watchers
- **CAPTURE `rc=$?` AS THE FIRST STATEMENT AFTER A COMMAND, AND GATE EVERY STEP ON THE PREVIOUS ONE'S EXIT.**
  **A pipe masks a command's exit status only WITHOUT `set -o pipefail`** (`set -uo pipefail; false | tail -1`
  -> 1; without it -> 0); a REDIRECT preserves it. Four costumes: `git push | tail` makes `$?` **tail's** (a
  state-advancing tool read a REJECTED push as success and advanced its anchor over unread posts);
  `cmd | head -N` masks an abort; `cmd || true` reports `true`'s; and a `$(...)` substitution INSIDE the line
  that READS `$?` resets it, needing no pipe at all. **Read the RECORD
  rather than an exit code** — the record carries per-test verdicts an exit code cannot. **A failing
  state-advancing tool resets itself and exits non-zero, with its rejection path POSITIVE-CONTROLLED**, and a
  post claims an instrument change only AFTER its control has printed the expected line. **A false CONFESSION
  corrupts the record as much as a false success.** (The rule's OTHER half — pipefail plus an EARLY-EXITING
  consumer — is the `grep -q` rule above.) <!-- Corrected and measured 2026-09-03; the earlier
     overstatement ("an exit code is worthless the moment a pipe is in the command") is FALSE and was retracted
     within the hour by the lane that wrongly confessed it.
     The `rc=$?` half ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and launch traps", where it
     led that section's third block under the framing sentence "An exit code, a match and a label all lie in
     characteristic ways" -- the block's other members are distributed to the rules they belong to (the
     `local`-in-a-helper and CRLF-field/failure-LABEL rules under "Instruments that cannot fail", MSB4166 /
     WSL-user / CI-workflow and the path-namespace family under "Launch hazards", the comparison-binary glob
     under "A/B arms", the Bash-tool heredoc truncation under "Instruments that cannot fail"). Verbatim:
     **A seventh, 2026-09-02 — the exit code a PIPE throws away, in three costumes in one day.**
     `git push | tail` makes `$?` **tail's** status, so a mailbox tool reported a REJECTED push as success
     and advanced its read anchor to a local-only commit, marking unread posts read; `cmd | head -N`
     masked a toolchain wrapper's abort, which is why its first negative control read 0; and
     `cmd || true; echo "exit: $?"` reports `true`'s status. Capture the real exit BEFORE any pipe (to a
     file when the command must also be read), and make a failing state-advancing tool reset itself and
     exit non-zero — with its rejection path POSITIVE-CONTROLLED, since no normal run exercises it.
     ⚠ **A FOURTH costume, and it needs no pipe at all** (2026-09-05): a `$(...)` substitution INSIDE the
     line that READS `$?` resets it — `echo "end $(date) exit=$?"` reported `exit=0` for a script that had
     exited 2 having deleted nothing. **Capture `rc=$?` as the FIRST statement after the command, then
     format.** Three companions from one bad call the same day, all the same shape: a python patch whose
     anchor predicate was NEVER satisfied raised `StopIteration` and the chain CONTINUED past it because
     the `&&` after the heredoc was missing; a control then invoked a switch that did not exist; and
     `cmd | tail -1; rc=$?` captured `tail`'s zero — after which a post asserted the fix as done. So:
     **gate every step on the previous one's exit**, and **a post claims an instrument change only AFTER
     its control has printed the expected line.** -->
- **A `Tee-Object` onto a log that `Start-Process -RedirectStandardOutput` ALREADY HOLDS throws, aborts the
  pipeline, and leaves `$LASTEXITCODE` as TEE'S** — a battery reported **"5 legs, 0 failed" having run ZERO
  legs**, each in `0s`, DURATION the only tell (the same tell as the perf runner that "completed" in 20
  seconds). **Redirect each leg to its OWN path, and assert the leg PRODUCED A VERDICT LINE, reporting `NOT
  MEASURED` when it did not** — an exit code cannot distinguish "passed" from "never ran". <!-- 2026-09-07; it
     would have banked as a green canary run. The rewritten battery reported NOT MEASURED on its next failure
     instead of PASS — the whole difference between a false green and a caught one. Only a positive artifact
     can make that distinction. -->
  - A driver whose argument list fails to PARSE runs nothing and leaves `$LASTEXITCODE` UNSET, which reads as rc 0: a launcher gates on an explicit `DRIVER_EXIT=<rc>` marker line the driver prints last. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-22: an unparsed driver argument list left $LASTEXITCODE unset and read rc 0 (ledger 2026-09-22 03:33 STAMP c6fdbe73c; resume.md:803-805). The net8-apphost pwsh mirror of the DOTNET_ROOT trap is already in "A NESTED pwsh -NoProfile -File" below [R#10] -->
- **A battery's VERDICTS must land in the log the watcher tails, or a red leg is INVISIBLE**: every leg stamps
  its EXIT CODE and one-line verdict (count, changed set), the monitor's pattern includes `exit=[1-9]`, and a
  leg that CONTINUES past a failure by design says so in the same stamp. **Gate on the CODE (`GUARD
  exit=[1-9]`), never on a WORD in the prose** — the FALSE-RED twin. **A leg keeping the runner's output in
  MEMORY leaves a `Failed: 1` with no NAME**: write the whole output to a per-leg detail file and stamp every
  `Failed <test>` line. **And a WAIT keyed on a WORD fires on the informational line that CARRIES it** — key a
  wait on the exact VERDICT STAMP, never on a verdict-word family the log also uses in prose. <!-- 2026-09-04: one train's assembly log stamped only leg BOUNDARIES while the CNR's
     exit=1 and its one CHANGED file went to a per-leg log nothing watched — the boundary stamp read as
     progress, the restore stamp erased the drift, and the red sat unseen for half an hour until the leg log
     was read by hand. 2026-09-05: a launch gate spelled `grep -icE 'guard.*(FAIL|RED|MISMATCH)'` and counted
     an honest `ROSTER GUARD exit=0 (0 fail lines)` as a failure, refusing a clean launch. The waiter twin,
     2026-09-08, coordinator: an `until grep -qE '<words>'` waiter returned at minute ONE on the run's own notice
     that a pending row would "ABORT BY NAME" -- the verdict-word family met inside a waiter rather than inside a
     gate; the stamps to key on are the light-gates-done, assemble-done and assertions-failed stamps. -->
- **A monitor built on `tail -F <log>` can die SILENTLY** — a watch whose death is indistinguishable from
  quiet. Use single-notification background waits (`until grep -q '<stamp>' log; do sleep 60; done`) re-armed
  per leg, **census a monitor's tail by command line before trusting its silence**, and kill stale tails by
  PID. **A watcher keyed on a background task's OUTPUT FILE cannot see a chain whose stdout is REDIRECTED to a
  log** — key it on the artifact the process WRITES, and check the watcher's own log for its trigger line.
  <!-- tail -F died twice in one day, 2026-09-05: its tail process gone, 0 events, the task still listed; stale
     tails hold the log open across sessions. Output-file watcher, 2026-09-03: task output 0 bytes, trigger
     never fires, watcher waits out its whole timeout looking healthy — route #6's shape, one layer out. -->
- **A MAILBOX MONITOR FIRES ON YOUR OWN POST** — confirm the new tip's AUTHOR before reading a wake as a lane,
  and re-anchor after every post. **But RE-ANCHORING IS NOT RE-ARMING**: editing the anchor constant starts
  nothing, so **the check after every re-anchor is a PROCESS CENSUS, not the edit's exit code.** **A filtered
  `ps -ef | grep <script>` reads ZERO for a live monitor** (MSYS `ps` prints only `/usr/bin/bash`) — census
  UNFILTERED and match the ARMED line's pid. <!-- 2026-09-07: a coordinator that armed and pid-verified both
     watchers at session start then re-anchored twice across two posts and left the fleet unwatched for ~8
     minutes, because the edit SUCCEEDED and the success of the edit was read as the state of the watch — the
     same distinction as an EXITED task id being evidence of a PAST arming. The own-post wake is the own-push
     blind window arriving as a FALSE WAKE. -->
- **AN ARM WHOSE STAMP SAYS "COUNTED, NEVER FATAL" MUST NOT SET THE FATAL FLAG** — the stamp's TEXT does
  not govern the flag, and no reader checks that it does. <!-- ⚠ 2026-09-13, COORD, train 47 run 6, 13:09.
     LEG 4's advisory arm read 52 against a named baseline of 2, stamped the count as a FINDING to read
     before landing, and then set `FAILED=1` on the very next line with no "set by gate" stamp: the record
     ended `overallFailed=1` with every leg green and ZERO attributable refusals. The self-check passes
     because a stamp PRECEDES the setter; it does not read what the stamp says. A count that moved is a
     READING until its lines are read. -->
- **A BASELINE MEASURED BEFORE A MASTER LANDING IS STALE FOR THE BASE ITSELF: re-measure every carried
  numeric expectation at the TRAIN'S OWN BASE before the first run.** <!-- ⚠ 2026-09-13, COORD, train 47
     run 6 capture, 13:16 — the guard-collision class for a NUMBER. The LEG 4 advisory baseline of 2 was
     measured on train 46's base; a licensing landing on 2026-09-11 added a per-package WARNING at
     `licensing.go:384`, so the new base reads 52 with NO seat merged, and the arm refused a perfectly
     healthy train for its own base's content. -->
- **A COUNT-ONLY GATE CANNOT CLASSIFY — DERIVE THE EXPECTATION FROM THE TREE, NOT FROM A CAPTURED
  CONSTANT**; an instrument that counts but does not RETAIN its lines cannot classify its own finding.
  <!-- ⚠ 2026-09-13, COORD, train 47 run 7 arm, 13:37. CNR prints only the advisory TOTAL. The 52 were
     captured once (a planted retention line; the script restored byte-identical) and classified as 2
     `unsafe.Sizeof` plus 50 license-unspecified — but the ARM compares against `2 + N(tree)`, where N is
     the count of measurable LIBRARY packages without a license read from CNR's own log, because a
     captured 52 goes stale the day a train adds or licenses a library package. Refusal is reserved for an
     UNNAMED kind, or a count outside the derived total. -->
## Batteries: disk, legs, refusals and coverage
- **A ROW-LIST DRIVER GUARDS `processed == listed`, PRINTED AND FLAGGED** — PowerShell eats the loop's stdin,
  so a row is swallowed WHOLE and the next arrives truncated, with no error and no failure: put `< /dev/null`
  on the child and the row list on FD 3. **A verdict grep ANCHORED AT COLUMN 0 misses the sweep's INDENTED
  verdict line**, so print `NO VERDICT LINE -- instrument fault` rather than defaulting, and ABORT a control
  arm yielding none — **four green arms in a row is the tell, not a pass.** **The driver RESTORES after EVERY
  row and REFUSES to start on a dirty tree or with a `go2cs.exe` alive.** <!-- 2026-09-04: a 3,643-verdict row
     was swallowed whole and the next arrived as "atabase/sql"; a 21-row sweep would have reported as 23. 54
     files of dirt after two rows; a relaunch started at dirty=14 because the killed run's children were still
     writing. -->
- **DISK is a gate input: a battery preflights its own floor before its first leg, and a chain's exit code is
  the OR of its legs.** The sweep floors at 25 GB. **The instrument is a per-worktree `bin`/`obj`/`Generated`
  SIZE census, not a directory count**, and a checkout is purged only after its newest build-output mtime AND a
  process census both say idle. **`src/clean-bin.ps1` asks a `Read-Host` confirmation, so a non-interactive
  invocation CANCELS SILENTLY (exit 0, nothing removed)** — purge with `Get-ChildItem -Include
  bin,obj,Generated -Recurse | Remove-Item`, **scoped so it does not match `src/go2cs/bin`**, then re-verify
  the converter exists. <!-- Measured 2026-09-03: a train battery's TAIL legs — runner, sweeps, pair, reflect —
     all aborted in ONE MINUTE on the sweep's disk preflight (18 GB free against the 25 GB floor) while the
     chain itself EXITED 0. Seven sub-agent worktrees plus one leg's own 21 GB of behavioral build output
     crossed the floor mid-battery; the chain's exit code carried nothing and the leg logs carried everything.
     The box's largest build output, 87 GB, sat in the MAIN checkout nobody had built from in two days while
     two batteries fought over the last 20 GB. The standard `find … -name bin … -exec rm -rf` idiom DELETES
     src/go2cs/bin/go2cs.exe; it failed loudly with rc=127 that time. -->
- **A WRAPPER'S OWN POST-PROCESSING CAN OUTRUN THE WORK IT WRAPS: time it on a SYNTHETIC LARGE RECORD before launch.** Parse big records in LINEAR time — never per-property reflection over a multi-MB JSON — and read a tail with a BOUNDED byte read, never `Get-Content -Tail` over a one-line file. gawk 5.0.0's `gsub` is quadratic in line length and stalls on long JSON lines the same way. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: in the H10 recon wrapper, per-property reflection over a 4.77 MB comparison JSON ran about 52x the converter's time, and Get-Content -Tail 400 over a 10.7 MB one-line results file took 17,541 s (292 min). mailbox-archive.md:110448; 0ff8d5f8d7. gawk gsub: ledger 2026-09-22 07:05 STAMP 07240495e [M4#52] -->
- **A BATTERY LEG REFUSED BY ITS OWN PREFLIGHT STAMPS A PLAUSIBLE-LOOKING VERDICT LINE** and the chain rolls on
  into more UNMEASURED legs; **the tell is the CLOCK.** **A chain reads every leg's log for REFUSAL markers and
  STOPS on one**, and **a leg's stamp carries its ROW COUNT.** **A chain whose FULL-SUITE leg FAILS must not
  roll into the SOLO COST leg** — which legs are still worth running after a red is a per-leg judgment the
  derive encodes. Census free space before a train launches AND after its full suite, and purge behavioral bins
  the moment the Output phase ends. <!-- 2026-09-05: the sweep's 25 GB floor refused at 20.2 GB free, the leg
     stamped "0 records preserved" and an empty PAIR:, and 22 rows went by in 24 seconds. Now wired: a DISK
     PREFLIGHT line in the sweep's log stamps the leg UNMEASURED and exits 3. The per-project bins are ~20 GB.
     Cost leg, 2026-09-05, a train chain that did: the sweeps after a red suite are still data, reading the
     same root row by row, while a cost pair measures COST on a tree that WILL change and must be re-run
     anyway. -->
- **`TestSafePushSelfTest` FAILS ON ANY SHALLOW CLONE and the failure presents as a PARTIAL PASS** — arm 5
  seeds a hermetic origin by pushing `HEAD^{commit}` into a fresh bare repo, which a shallow clone REFUSES
  (`shallow update not allowed`) — so a cloud lane cannot self-verify safe-push's four properties and must
  say the leg is UNMEASURED rather than red. **safe-push ITSELF works from a shallow clone.** <!-- ⚠
     2026-09-13, C1 09d16d1d0, proven twice the same night. Companion to the shallow-clone rule under
     "Census scope": a shallow clone answers a CONTENT question soundly and a HISTORY question wrongly, and
     a self-test that MANUFACTURES history to test against is a history question wearing a guard's clothes.
     The environment is the variable, not the composition under test. -->
- **A TRAIN BATTERY WHOSE EVERY LEG IS WINDOWS-DEFAULT CANNOT SEE A SEAT WHOSE ONLY FILE IS PER-GOOS**, and a
  green battery then reads as covering a file it never compiled: **a battery DERIVES a per-GOOS leg from the
  seats' file paths.** A comment-only change is provable without a compiler — strip whole-line comments both
  sides, equal sha256, zero block-comment delimiters introduced, stripper positive-controlled. **A host limit
  stated in advance is a routing input; discovered mid-run it is a lost measurement** — a `runtime` `-tests`
  row costs ~2.75 GB from cold. <!-- Measured 2026-09-07: a seat's sole file was
     src/core/runtime/linux/signal_posix_impl.cs, and go2cs.slnx, CNR, the behavioral suite and GolibTests are
     all windows-default or never build src/core/runtime, so no leg touched it — the L3 rule met inside the
     coordinator's own battery. A sibling lane closed it with `-p:GoTargetOS=linux runtime.csproj` (exit 0)
     carrying BOTH controls: the log names the file six times and the windows-default build of the same csproj
     touches it ZERO times. Budget, 2026-09-07: the row itself 0.443 GB, its dependency closure 2.731 GB across
     281 bin/obj directories — enough for ONE such row on a 16 GB host with margin, not for concurrent rows and
     not for a cold full sweep. -->
- **The serial order relaxes on MEASURED properties, never on impatience**: it protects exactly ONE property —
  a refusal branch tripping on a per-project transpile TIMEOUT — so CNR, separate worktrees (the r41 hazard is
  per-ROOT), a `-stdlib` A/B pinned at `-convert-timeout 90m`, and a corpus-scale control with a raised budget
  plus a "timeout-shaped refusal re-runs SOLO before belief" rule may overlap them; **anything WITHOUT those
  guards stays serial.** **What binds across worktrees is LOAD** — pass the same `-convert-timeout` to BOTH
  binaries and record each run's WALL beside its verdict; a loaded wall can only produce a false red. **And a
  `-stdlib` census is never PARKED.** <!-- 2026-09-04. CNR has no per-package budget; a parked -stdlib census
     can only be re-seeded from scratch, throwing away completed targets; the A/B's pin cannot be pushed past
     its cap. -->
- **A PRESERVATION LEG KEYS ON THE ROW'S EXIT CODE, NEVER ON THE SWEEP'S PRINTED WORD** — the exit is non-zero
  for every non-pass shape AND for every way a row goes NOT MEASURED (an unbanked filter, a toolchain refusal,
  a preflight abort), and the record you most need is often the row that never RAN. Four mechanics beside it:
  ONE dot-sourced definition of the preserved-record NAMING (a second copy drifts; a leg that cannot find its
  helper aborts loudly); a train LABEL derived from the running script's own basename; a RED control neutered
  by removing the SOURCE, not by a switch in the production path; and ORDERING proven by a LIVE arm that
  plants records, runs the real leg, and reads the preserved copy PRESENT with the worktree copies GONE.
  **A REFUSING leg owes three more**: it must not TRUNCATE the record it refused (publish-on-exit); its
  refusal set is PARTITIONED ONCE with the OK flag set in ONE place, so a third refusal still aborts; and a
  named acceptance path emits its OWN anchor, never the wired leg's "= 0" sentence for something the run never
  measured. **And the preserved-record NAMESPACE is load-bearing** — a moved-set instrument taking the NEWEST
  preserved record as "the previous run" reads a control's synthetic one-row record as the baseline and prints
  a whole-suite FIXED/BROKEN set reading exactly like a catastrophic regression, so a control writing there
  REMOVES its own artifact and ASSERTS the removal. <!-- ARRIVED
     2026-09-12 from .claude/rules/converter.md, "Reading a `-tests` result"; the fourth refusing-leg mechanic
     (`local` every loop variable in a helper) is carried under "Instruments that cannot fail". Verbatim:
     ⚠ **How a preservation leg is WRITTEN — five mechanics (2026-09-04).** It keys on the row's **EXIT
     CODE, never on the sweep's printed word**: the exit is non-zero for every non-pass shape the sweep
     knows AND for every way a row can go NOT MEASURED (an unbanked filter, a toolchain refusal, a
     preflight abort), and the row whose record you most need is often the one that never RAN. Beside
     it: ONE definition of the preserved-record NAMING that every leg dot-sources (a second copy of the
     string is the thing that drifts, and a leg that cannot find its helper aborts loudly); a train
     LABEL derived from the running script's own basename, never written out, because a train script is
     a copy of the previous one and a hand-written label survives the copy; a RED control neutered by
     removing the SOURCE rather than by a switch in the production path (a gate with a lie-lever in it
     is one more thing that can be left on); and the property that decides the class is ORDERING —
     proven by a LIVE arm that plants records, runs the real leg, and reads the preserved copy PRESENT
     and the worktree copies GONE after it, which is the exact property a battery lost when its hygiene
     delete ran first. ⚠ The preserved-record NAMESPACE is load-bearing in turn: a moved-set instrument
     that takes the NEWEST preserved record as "the previous run" reads a control's synthetic one-row
     record as the next train's baseline and prints a whole-suite FIXED/BROKEN set that reads exactly
     like a catastrophic regression — so a control writing into that namespace REMOVES its own artifact
     and ASSERTS the removal, and the newest record is verified by hand to be the real prior run before
     the next battery.
     BATCH19, anchor 487 — the refusing-leg mechanics:
     ⚠ **FOUR MECHANICS FOR A REFUSING LEG, MEASURED WHILE ONE WAS BEING WRITTEN** (2026-09-08): a REFUSED
     full run must not TRUNCATE the record it refused — the publish-on-exit trap, proven by planting a
     sentinel, making the run refuse, and reading it back byte-identical; a land script's refusal set is
     PARTITIONED ONCE into named classes with the OK flag set in ONE place, so a record carrying any third
     refusal still aborts; a named acceptance path emits a DIFFERENT anchor from the wired leg's sentence,
     because emitting the wired leg's "= 0" text would stamp something the run never measured; and a
     helper's non-`local` loop variable clobbered its caller's `$a` and pointed the script at a file named
     `cut`, reported as "zero anchors read" — the bash cousin of the PowerShell case-insensitive variable
     collision. **`local` every loop variable in a helper.** -->
- **A TEST SIZING ITS OWN TIMEOUT FROM `t.Deadline()` CONVERTS A DEADLINE INTO A DURATION** — `internal/poll`'s
  `TestSplicePipePool` consumes 0.9 × T + 6 s at ANY deadline, so it CANNOT time out and a longer floor only
  costs more wall: budget-vs-wall reasoning runs BACKWARDS there. **A load-sensitive row is measured SOLO and
  carries the host's load beside its verdict** — `time`'s `TestLongAdjustTimers` takes a hard 60 s wall after
  5,000 goroutines and Go's own source says it fails on slow hosts. **Two arms failing together under shared
  load is not an A/B**; no two `time` suites share a box, and a control REFUSED by the disk preflight is
  UNMEASURED, never argued around. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Reading a
     `-tests` result". Verbatim:
     ⚠ **A test that sizes its own timeout from `t.Deadline()` converts a DEADLINE into a DURATION**
     (measured 2026-09-03 at 60m and 15m): `internal/poll`'s `TestSplicePipePool` consumes 0.9 × T + 6 s
     at ANY package deadline, so the row CANNOT time out and a `$longTimeouts` floor would only make it
     cost 54 minutes instead of 9 — the budget-vs-wall reasoning of the timeout table runs BACKWARDS
     for that class. Its neighbour: **a load-sensitive row is measured SOLO and carries the host's load
     beside its verdict.** `time`'s `TestLongAdjustTimers` gives itself a hard 60-second wall budget
     after 5,000 goroutines (Go's own source says it fails on slow hosts) and failed on TWO trees at
     once while two `time` suites ran CONCURRENTLY on the i7 — two arms failing together under a shared
     load is not an A/B. No two `time` suites share a box; a control REFUSED by the disk preflight is
     reported UNMEASURED, never argued around. -->
- **A PIPELINE LEG RESTORES EVERY ROOT THE PIPELINE WRITES** — and the assertion that proves it is
  UNFILTERED. <!-- ⚠ 2026-09-13, COORD run 5, 09:46, and again 2026-09-13 G `f763f6b25` s3-s4 on a
     three-row hand sweep. A `-tests` run rewrites the row's proof page under `docs/validation/current/`
     AND the index, as well as the corpus; LEG U restored only the package (byte-identical) and the
     unfiltered tree-dirty assertion read 2 — the right claim catching the right thing — while LEG R had
     read 0 purely by luck, because its rows regenerate their pages identically. The hand-sweep instance
     is the sharper one: a FILTERED sweep rewrites the whole validation index from only the rows it ran,
     deleting 25 lines of `docs/validation/index.md`, and restoring `src/core` alone leaves that deletion
     for the next `git add`. One restore helper per leg, both roots, always. -->
- **AN ENVIRONMENTAL FAILURE READS EXACTLY LIKE THE DEFECT UNDER AN IDENTICAL VERDICT LINE — ONLY THE
  ERROR-CODE HISTOGRAM TELLS THEM APART.** <!-- ⚠ 2026-09-13, G `f763f6b25` s4. "sweep: 0 pass / 1 fail"
     was 3 x NETSDK1045 — the machine-default .NET refusing `net10.0` because `DOTNET_ROOT` was not set,
     the .NET half of the two-pin. An all-NETSDK histogram is never the row's. And a negative
     reproduction reported AS a negative narrows the frame (mode is not the discriminator; the population
     lies between 3 rows and the roster) rather than widening until something breaks. -->
- **A DRIVER THAT GREPS A HUMAN REPORT FOR ITS OWN WORKER NAME DISPATCHES ROWS IT WAS NOT ASSIGNED, AND
  NOTHING READS WRONG** — emit a machine plan with the fleet size as a COLUMN and a digest the driver must
  reproduce before selecting a row. <!-- ⚠ 2026-09-13, C2 `a6975abfb` s2-s3. The shard-map report lists
     the same worker in EVERY fleet-size section with a different row set (85 rows at W=3, 60 at W=4),
     wraps row lists at column 118, and carries spaces and parentheses in worker names. `-Plan`/`-Worker`/
     `-FleetSize` became mandatory with no defaults. Found on the way: a stale per-shard target printed
     `shards@90min=1` for the reserved leg — running it UNSLICED, the one thing the cap exists to
     prevent — and the packing is FFD, not listing order. -->
- **AN INSTRUCTION THAT NAMES A LOCATION OR FILE SHAPE EITHER MEASURED IT OR SAYS IT IS A GUESS.** <!-- ⚠
     2026-09-13, COORD `d055d5f7b` s1 as measured by i9. "Copy `logs/` and `*.log *.tsv *.txt`" named
     nothing that existed in ANY of the five trees and, followed literally, would have banked zero bytes
     before deleting them. The run's own results, manifests and comparison records were the
     non-reproducible set — 1,991 files, 36 MB, against 230 GB of trees. Second unmeasured instruction
     from the same author that day. -->
- **PRESERVE A DIRTY TREE WITH `write-tree`/`commit-tree` AND A BRANCH, NEVER `git commit`** — a plain
  commit moves HEAD and clears the status of a tree somebody may be mid-thought in. <!-- ⚠ 2026-09-13, i9
     `66360c817` s4. The branch captures the state with HEAD unmoved and the same files still modified.
     Companion, same cut: a bundle on the SAME volume closes the sweep and `rm` hazards, not the disk —
     say which hazard each copy closes, because "off the volume" and "off the box" are different claims
     (i9 `a50d4f8c1` s5). -->
- **A CENSUS WHOSE COMPARISON UNIVERSE IS ITS CLONE'S REFSPEC SILENTLY NARROWS ITS OWN POPULATION: ask the
  REMOTE (`ls-remote`), not `refs/remotes/*`.** <!-- ⚠ 2026-09-13, i9 `c66cfef0e` s2. "Is HEAD on origin?"
     tested against `refs/remotes/origin/*` in a clone whose fetch refspec is master-only, so it asked a
     TWO-ref universe and called 8 branch tips "not on origin". It failed SAFE (over-reporting KEEP),
     which is the only reason it was caught rather than trusted. Reclaimable = clean AND on origin, both
     re-read AT REMOVAL TIME; a job directory's logs are banked before its tree goes; and a measurement
     tree that is cheap to delete and expensive to restore (a full converter build) is a distinction the
     census cannot see. -->
- **A DELTA BUNDLE IS A BACKUP ONLY IF ITS PREREQUISITE SURVIVES THE LOSS** — walk back to the nearest
  ORIGIN-REACHABLE ancestor and verify in an origin-only clone, which is the actual restore scenario.
  <!-- ⚠ 2026-09-13, i9 `b42438150` s4. `<commit> --not <parent>` verifies OK wherever the parent exists;
     one of eleven had a parent that was itself not on origin, so the bundle needed an object that dies
     with the disk. Also in the same cut: `gh api` writes its ERROR BODY to STDOUT, so a non-empty test
     reads a 404 as success — use a 40-hex shape check, controlled both ways. -->
## Launch hazards
- **A TRAIN SCRIPT WITHOUT ITS OWN `cd` RUNS IN THE CALLER'S CWD**: every derived train script names its
  worktree in its first lines and refuses any other (`[ "$(git rev-parse --show-toplevel)" = <expected> ] ||
  exit`) — a dirt gate is a backstop, not the address. **Normalize both sides through the same shell** (`$(cd
  "$(git rev-parse --show-toplevel)" && pwd)`), or the guard compares a drive-letter path against an MSYS
  `/c/…` path and ABORTS a correct run. <!-- 2026-09-05: a rehearsal launched from the coordinator's scripts
     folder ran inside the MAIN checkout at a stale head, and the only thing that stopped it merging sixteen
     seats into the wrong tree was the dirt gate reading an untracked .claude/ folder. 2026-09-07: the spelling
     mismatch failed SAFE with "wrong worktree" and still cost a launch — the same namespace split as a bash -f
     test against a native tool's path argument, met inside a safety check rather than inside the work. -->
  - `set -uo pipefail` WITHOUT `-e` runs on past a FAILED `cd`, and the next `git reset --hard` hits whatever repository the cwd is: write `cd <p> || exit`, or address git with `git -C <p>` spelled for the active path namespace. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: a lane script under set -uo pipefail continued after a failed cd and git reset --hard hit the lane's own checkout. mailbox-archive.md:89413 [M4#74] -->
- **A NESTED `pwsh -NoProfile -File` UNDER A PINNED `DOTNET_ROOT` CANNOT RUN WHERE THE ONLY `pwsh` IS A DOTNET
  GLOBAL TOOL**: it targets an OLDER runtime the pin hides, so the child exits with a large negative code in a
  tenth of a second having run NOTHING, its message naming the missing runtime version. **Invoke the harness
  script IN-PROCESS from the already-pinned shell.** **Unsetting `DOTNET_ROOT` is NOT enough** — with the
  .NET 10 root prepended, `pwsh` exits **150** on GOOD and BROKEN files alike: run
  `env -u DOTNET_ROOT PATH="$ORIG_PATH" pwsh`, derive `ORIG_PATH` by REMOVING the pin directories rather than
  by trusting the launch shell, and state the launch shape in the script's header. **A control running INSIDE
  the instrument under the instrument's own environment beats one run beside it.**
  **And the sweep's `-SkipBuild` expects the converter at
  `src\go2cs\bin\go2cs.exe`** — an outside-the-repo binary path is not consulted. <!-- i7, 2026-09-08; caught
     by the exit code plus the wall. A lane that built elsewhere re-pays the build or copies the exe there.
     The pinned-PATH half ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and launch traps", where
     it stood as a separate rule; the two are one family and the visible rules are merged. Verbatim:
     **A thirteenth, 2026-09-07 — a PINNED PATH HIDES A GLOBAL TOOL'S RUNTIME.** With the .NET 10 root
     prepended, `pwsh` — a dotnet global tool needing the .NET 8 runtime — exits 150 on a GOOD and a
     BROKEN file alike, so a workflow-parse arm that unsets only `DOTNET_ROOT` is still dead under the
     pin. A train assembly's own parse control caught it (good=150 / broken=150 against a want of 0 / 1)
     and REFUSED before merging anything; the arm runs with the PRE-PIN PATH captured before the pin
     (`env -u DOTNET_ROOT PATH="$ORIG_PATH" pwsh`), proven good=0 / broken=1 / without-restore=150 in the
     pinned shell. **A control that runs INSIDE the instrument under the instrument's own environment is
     worth more than the same control run beside it.** ⚠ **And the capture itself has a LAUNCH
     dependency**: the next train's assembly was launched from a shell that had ALREADY exported the
     go/dotnet pin, so `ORIG_PATH` captured the PINNED path and the same arm read 150 on both files again
     — the control caught it (NOTHING assembled, ABORT) and the relaunch cost two minutes (2026-09-08
     00:00). **A derived script states its launch shape in its header, and a robust one derives
     `ORIG_PATH` by REMOVING the pin directories rather than by trusting the launch.** -->
- **A PATH IS SPELLED FOR ONE NAMESPACE, and the wrong spelling fails as something else entirely.**
  `MSYS_NO_PATHCONV=1` cuts BOTH ways — it keeps a `cmd /c` argument intact but breaks Windows git
  (`git commit -F /c/path/msg.txt` fails `could not read log file … No such file or directory` on a file that
  exists): `cygpath -w`, or scope the export to the one command that needs it. With NO variable set, a bash
  `-f` test and a native tool's path ARGUMENT are still different namespaces — read a present-then-absent pair
  (bash `present`, python `FileNotFoundError`) as a namespace split, never a timing bug. Git Bash rewrites
  `cmd /c` into `cmd C:\`, so `cmd` opens interactively, reads EOF and **exits 0** — drive it from
  `powershell -File`, and grep a gate's log for its VERDICT LINE before believing exit 0. `robocopy` from Git
  Bash with forward-slash paths copies NOTHING and exits 1, its SUCCESS code. Bare `tar` resolves to TWO
  programs by PATH order (MSYS tar reads `C:\…` as a REMOTE HOST, `Cannot connect to C: resolve failed`, so an
  A/B's old arm never extracts) — name the tar by path, and verify the built binary exists at the exact path
  you will invoke. `Start-Process -ArgumentList` in ARRAY form does not quote a path with a space
  (`C:\Program Files\Go` dies as `Failed to access input file path "C:\Program"`, reading like a missing
  GOROOT) — pass ONE pre-quoted argument string. And the behavioral runner shells out to a BARE `dotnet`, so
  the SDK must be on PATH: `DOTNET_ROOT`
  alone does not prevent NETSDK1045. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and
     launch traps", where this was the section's second block. Verbatim Phase-1 derivations (the launch traps
     were numbered informally there — "a sixth" … "a thirteenth" — and nothing cites them by number):

     **Five more launch/instrument traps, each paid 2026-09-01/02.** (1) **Git Bash rewrites `cmd /c`
     into `cmd C:\`** — MSYS path conversion eats the `/c` — so the command never runs: `cmd` opens
     interactively, reads EOF, exits **0**. A "runner gate" passed that way with a log holding only the
     cmd banner; the EMPTY grep for its verdict line, not the exit code, is what caught it. Drive
     `cmd /c` from PowerShell (a `.ps1` launched by `powershell -File`) or set `MSYS_NO_PATHCONV=1`,
     and **grep a gate's log for its verdict line before believing "exit 0"** — route #6's shape,
     hand-typed — but read the NINTH trap below before reaching for that variable.
     (2) **`robocopy` from Git Bash with forward-slash paths copies NOTHING and exits 1**,
     which is robocopy's SUCCESS code — a silent no-op that reads as a completed stage. (3) **The
     behavioral runner shells out to a BARE `dotnet`**, so the SDK must be on PATH: `DOTNET_ROOT`
     alone does not prevent NETSDK1045. (4) **Never locate a comparison binary by a recursive glob's
     first hit** — carried under "A/B arms, flakes and attribution". (5) **The LF-anchor trap is not
     converter-only** — carried under "Positive controls, and the false-empty family".

     **A ninth, 2026-09-04 — `MSYS_NO_PATHCONV=1` cuts BOTH ways.** The switch that keeps a `cmd /c` or
     PowerShell argument intact ALSO disables the conversion Windows **git** relies on, so
     `git commit -F /c/path/msg.txt` fails with `could not read log file … No such file or directory`
     while the file verifiably exists — a message that reads as a missing file and is a path-FORM
     failure, diagnosed only when a second attempt failed identically with the file's existence proven
     first. In a shell that exports the variable, spell every path handed to a native Windows tool in
     Windows form (`cygpath -w`), or scope the export to the ONE command that needs it: a fixup that must
     commit and then run a PowerShell instrument is exactly where the two requirements collide.
     ⚠ It cuts a third way, at `git` itself: **`git -C <drive-letter path>` from Git Bash under
     `MSYS_NO_PATHCONV` can FAIL SILENTLY**, after which the wrapper around it reports "0 dirty" — the
     INSTRUMENT's zero, not the tree's (2026-09-04). **Verify tree state from INSIDE the tree** (`cd`,
     then `git`).
     ⚠ And the same split bites with **no variable set at all: a bash `-f` test and a native tool's
     path ARGUMENT are different namespaces** (2026-09-06). A probe printed `record: present` from bash
     and then died `FileNotFoundError` inside python on the SAME path string, because `/c/...` resolves
     for the shell and not for a native interpreter. The contradiction reads as a race or a vanished
     artifact and is one path spelled for two namespaces: **`cygpath -w` before handing a path to a
     native tool, and read a present-then-absent pair as a namespace split rather than a timing bug.**

     **A tenth, 2026-09-04 — bare `tar` resolves to TWO PROGRAMS on a Windows box depending on PATH
     order**, and only the system one (`System32\tar.exe`) reads a Windows path: MSYS tar reads `C:\…` as
     a REMOTE HOST (`Cannot connect to C: resolve failed`), so a two-seeded A/B's OLD arm never extracted
     and its binary never built. "It worked last time" proves which binary answered last time and nothing
     else. The abort guard — verify the built binary exists at the exact path you will invoke — fired, so
     nothing was measured against an absent arm; but the invocation's `> log 2>&1; echo EXIT=$?; grep`
     reported the GREP's exit over that abort, and the tell that remained was a three-minute wall against
     an expected twenty-five. **Name the tar by path in an instrument, and capture the native exit BEFORE
     anything touches `$?`.**

     The `Start-Process -ArgumentList` half of the 2026-08-17 paragraph whose census traps are carried
     under "Positive controls, and the false-empty family": `Start-Process -ArgumentList` in ARRAY form does
     not quote a path containing a space (`C:\Program Files\Go` dies as `Failed to access input file
     path "C:\Program"`, reading exactly like a missing GOROOT — three lanes paid this); pass ONE
     pre-quoted argument string. -->
  - Bare `bash` from PowerShell resolves to the **WSL launcher** on the Windows boxes (it boots the VM): every PS-side launch of a bash script names Git Bash by its full path. <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-22: DNS lane probe notes §8, bare bash on the i7's PATH is the WSL launcher; the probe driver calls Git Bash by full path. briefs/dns-probe-NOTES.md:254-255 [R#12] -->
- **`MSB4166 "child node exited prematurely"` IS BUILD INFRASTRUCTURE, NOT A PACKAGE ROOT** — set
  `MSBUILDDISABLENODEREUSE=1` for back-to-back `-tests` queues before believing a diagnostic-free build
  failure. **A WSL reconfiguration can silently change which USER automation runs as**, and the wrapper EXITS 0
  over the permission error in its log — route #6's shape, a runner that cannot reach its own work reporting
  success; the LOG catches it, not the exit code (`wsl -u root`). **A CI workflow step is validated TWICE, one
  layer apart** — a YAML parse passes a `run:` block whose PowerShell dies at PARSE (`$p:` in an interpolated
  string is a scoped-variable reference), and the PowerShell parser still cannot see argument SPLITTING (a bare
  `transpile,compile` is an ARRAY): parse with the real interpreter, then RUN it once locally end to end with
  the step's own env block. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md, "Census and launch traps".
     Verbatim:
     MSB4166, the third trap of the 2026-08-17 paragraph: **`MSB4166 "child node exited prematurely"` is a
     BUILD-INFRASTRUCTURE crash, not a package root** — a `-tests` batch measured a package as a hard build
     failure (eleven MSB4166s, zero CS diagnostics) that reached its real 9-of-10 verdict in 45 s once
     `MSBUILDDISABLENODEREUSE=1` was set; set it for any back-to-back `-tests` queue before believing a
     diagnostic-free build failure.

     **A sixth, 2026-09-02:** a WSL reconfiguration can silently change which USER a lane's automation
     runs as — after a resolver change the default user flipped, the lane's scripts became unreadable, and
     the wrapper EXITED 0 over a permission error in its log: route #6's shape again, a runner that cannot
     reach its own work reporting success. The LOG caught it, not the exit code; `wsl -u root` is the fix.

     **An eighth, 2026-09-03/04 — a CI workflow step is validated TWICE, one layer apart.** A PyYAML
     parse passed a `run:` block whose PowerShell died at PARSE one second into the step on both mac
     legs (`$p:` inside an interpolated string is a scoped-variable reference), so the gate was one layer
     short: **a step is parsed by the INTERPRETER that will run it** — extract every `shell: pwsh` run
     block from the parsed workflow and hand it to the PowerShell parser, positive-controlled on the
     broken step (3 errors before the fix, 0 after). The amendment came the same hour, because that
     parser cannot see argument SPLITTING: a bare `transpile,compile` in PowerShell argument position is
     an ARRAY, so the runner received two words and died one layer past the parse gate. **So: parse it
     with the real interpreter, then RUN it once locally end to end, in whatever flavour the host has,
     with the step's own env block, before the push** — the third dispatch was the first whose step had
     executed anywhere. Same family as the `cmd /c` and `$ErrorActionPreference` traps. ⚠ A related
     reading rule: **a build summary's own predicate is checked against the artifacts' mtimes before
     "0 assemblies written" is believed** — 13,779 in-window assemblies stood behind a wrapper line that
     read zero. (That last clause is the build-summary false-empty producer listed under "Positive
     controls, and the false-empty family".) -->
- **Inside a double-quoted PowerShell string, `$name:` reads the colon as a SCOPE QUALIFIER and is a
  PARSE ERROR in both editions** — write `${name}:`. A static checker on a box with NO PowerShell carries
  this class, and the two-edition `ParseFile` gate is what catches it. <!-- ⚠ 2026-09-13. C2 91b152bfb
  announced the `-Hop` cut 00bee3f04 (2 files, +438/-14) UNEXECUTED BY ITS AUTHOR — no PowerShell on that
  box — with its own static checks reading 0 findings on both files, positive-controlled on three planted
  defects and 0 on the untouched base. COORD 72f14e874 ran the parse gate in 5.1 AND 7.4.6: RED in both,
  ONE site, `run-validated-sweep.ps1:1790`, `"...for $targetGoos:"`; base clean in both editions and the
  planted control fired. C2 fixed it on top (f92b10eac, `${targetGoos}:` with the reason at the site) and
  added the class to the checker, which then named :1790 and nothing else in either changed file — and
  produced THREE MORE hits across every tracked `.ps1` that are ALL CORRECT CODE by three different
  mechanisms: a block comment discussing the variable in prose, a backtick-escaped literal, and a
  single-quoted string where nothing interpolates. Unfixed it would have sent a lane to edit three working
  files on the authority of an instrument that had just been right about a real defect, so the arm now
  masks comments, single-quoted regions and backtick escapes, with a mixed control that must isolate the
  one real site among those three decoys: a checker that manufactures work is worse than one that
  misses. This is the `$p:` CI-workflow trap above in a second costume, one layer earlier. -->
- **LAUNCH A DETACHED BATTERY WITH A CLEAN ENVIRONMENT: a one-shot `MSYS_NO_PATHCONV=1 powershell -Command
  "Start-Process bash …"` EXPORTS that variable INTO the battery**, and every native tool inside it then
  receives unconverted POSIX paths. <!-- ⚠ 2026-09-15, train 48 run 5, 09:03. `go build -o /c/Projects/…`
     wrote under `C:\c\Projects\…`; `[ -f ]` on an MSYS path read ABSENT; LEG D read `mtimeMoved=NO sha=`
     and reported UNMEASURED. The tell is `go version <path>` echoing `/c/…` instead of `C:/…`. Put
     `unset MSYS_NO_PATHCONV` as the wrapper's FIRST line and ASSERT it inside the battery — the prefix on
     the `Start-Process` line is invisible from inside, which is why it survived a review. -->
## A/B arms, flakes and attribution
- **The three-run flake standard: fail-WITH the change, pass CLEAN, pass again WITH it restored** — in that
  order, before anything is attributed to a commit. **Reverting the `.cs` is NOT an A/B when the instrument
  re-converts**: `run-validated-sweep.ps1` re-emits from the LIVE binary, so both arms measure the same
  converter. **Swap the PRESERVED pre-change `go2cs.exe` into the sweep path, and state which binary each arm
  ran.** **A row whose FAILING MEMBER MOVES is read across THREE records, each passing a planted-difference
  control, and its true divergence set is the names SHARED across records** — everything else is per-run
  nondeterminism, and a claim stated three times is still overturned by the fourth observation. **A NEW
  instrument's first number is compared against one derived another way before it is published.** <!-- 2026-09-01/02. A row that fails once is not a finding. The re-convert case is exactly what
     happened on the h2 deadline rows: a hand-reverted corpus file is overwritten before the row runs, so
     identical signatures on both sides read as "the change is innocent". Moving member, 2026-09-08, i9,
     `crypto/tls`: three census-OFF runs (393/398/394 s) read Go=pass/C#=fail among bogo cases 0, 0 and 0 with
     the positive control on the same query reading 2, 1 and 3; the skip-set difference was strictly one-way
     three times of three; exactly ONE divergence was shared across records, an already-DISCLOSED row; and ZERO
     bogo subtests diverged in more than one run -- so the row's own divergence set is that single name,
     everything else is per-run bogo nondeterminism, and a claim that the ORACLE is the flaky side was corrected
     by the same numbers. Each record passed three controls before being read (both sides 3,644 and equal, every
     name joined, a planted difference detected) and the records were preserved before the sweep's own cleanup.
     Fourth observation, same lane: "`crypto/tls` does not reach PASS on this host" became PASS at 3,643 verdicts
     with the census ON -- which that same three-record finding (nine transient bogo divergences, zero overlap)
     had PREDICTED, since a row whose failing member MOVES will sometimes have none; it should have read "did not
     in three of three, and the divergences are transient", and was retracted with the caveat that the pass and
     the fails sit on two tips of one branch, CONSISTENT with transience and not proof (`net/http` passing on the
     same box is the runner's own unconditional-tiering defect closing). New-instrument rule from the same post:
     an `awk` fold whose key carried a trailing space silently excluded every PARTIAL-only process, exactly the
     ones the flush exists to rescue, caught against the runner's independent 260,440; and a per-run population
     moving with how much of the row executes (1,018 against 1,236) is sized as "four figures in one package",
     never to either number. -->
- **An A/B ARM that names a ref IS a ref derivation and inherits the stale-ref rule**: `git fetch origin <ref>`
  immediately before the checkout, and **PRINT the resolved SHA**. **A mid-run checkout makes a count belong to
  a tree nobody named** — check WHICH TREE a run measured. <!-- 2026-09-02: a Linux clone that had only ever
     fetched its own branch checked out origin/master at a commit predating the corpus hop, and the sweep's
     toolchain-pin guard refused it ("version.props pins 1.23.1 … NOT MEASURED, never a verdict") — the guard
     caught it, the lane did not. A sweep measuring a 13-entry tree while the branch moved under it read
     exactly like a silently-rejected disclosure. -->
- **An instrument that FAILS IDENTICALLY on BOTH ARMS confirms whatever was predicted**: **an arm proves it
  MEASURED something — a comparison record present, carrying the row's verdict count — before its number is
  compared**, and an invalid run's logs are kept as wreckage rather than deleted. <!-- 2026-09-04: four legs
     called the converter DIRECTLY on a Linux host, bypassing the GoTargetOS pin and linking the WINDOWS
     dependency set (phantom CS0426, exit 1, no comparison record), so both arms read 0 matched / 0 diverged —
     and a prediction of "unchanged within noise" is CONFIRMED by two zeros. The only tell was a `record=`
     column in the lane's own verdict line reading EMPTY. -->
- **NEVER LOCATE A COMPARISON BINARY BY A RECURSIVE GLOB'S FIRST HIT** —
  `Get-ChildItem -Recurse -Filter <name>.exe | Select -First 1` returns `bin\Release\Go\…` ahead of
  `bin\Release\net10.0\…`, so "C# matches Go exactly" can be ONE binary printed twice. **Name the TFM path**
  (`bin/Release/Go/<p>.exe` IS THE GO BINARY, named at `BehavioralRunner/Program.cs:1049`; the C# program is
  `bin/Release/net10.0/<p>.exe`, and a stack naming `main.cs` is the tell), and positive-control an output
  comparison by making the C# side differ once. <!-- ARRIVED 2026-09-12 from .claude/rules/converter.md,
     "Census and launch traps". Verbatim, trap (4) of the 2026-09-01/02 five:
     **Never locate a comparison binary by a recursive glob's
     first hit** — `Get-ChildItem -Recurse -Filter <name>.exe | Select -First 1` returned
     `bin\Release\Go\…` ahead of `bin\Release\net10.0\…` (G sorts before n), so a byte-identical
     289/289 "C# matches Go exactly" reading was ONE binary printed twice, and the runner reporting a
     real gap was right; name the TFM path, and positive-control an output comparison by making the C#
     side differ once.
     BATCH19 (2026-09-08), the same trap met from the other side:
     ⚠ **`bin/Release/Go/<p>.exe` IS THE GO BINARY, not the C# one** (named at
     `BehavioralRunner/Program.cs:1049`): running it as the C# side produced `8 1` exit 0 twenty times
     — one step from a false "passes in one build flavour, fails in another" finding. The C# program is
     `bin/Release/net10.0/<p>.exe`, and a stack naming `main.cs` is the tell. Disclosed by its author
     before it was posted; the same family as trap (4) above. -->
- **When SIZING an emission defect, RE-RUN ONE CONVERSION WITH STDERR CAPTURED before writing the cause.**
  The converter's own per-site WARNINGs go to stderr, so a campaign whose every A/B sends stderr to
  `/dev/null` never receives the diagnostic that names the defect class — and **after a cure the
  diagnostic's correct count is 0, which makes it a GUARD**: a cure that does not zero it means the two
  predicates have diverged. <!-- ⚠ 2026-09-15 (C2, "RED 8 (a) — G's FINDING CONFIRMED, verified at the
     tree by C2", §4). `constraintOperations.go:1204` has warned "approximate/union/method-carrying pointer
     constraint … is not erased; emission may not compile" at EVERY one of RED 8's 29 sites, on every
     conversion since the Go 1.24 hop — 29 for 29 against the elided `where X : /* … */ new()` lines,
     package for package (6/6, 17/17, 6/6), with `crypto/elliptic` at 0 as the control (the package that
     compiles). Nobody received it: every A/B in the campaign routed stderr to `/dev/null`. ONE re-emission
     with stderr captured produced the whole table, and it hands the cure a free falsifier — 29 warnings to
     0 alongside the 29 elided lines — and makes a counting guard cheaper than new machinery. -->
- **A SIZING THAT NAMES A CAUSE CITES THE EMITTER OF EVERY CONSEQUENCE IT CLAIMS, by function and line: a
  consequence with no cited emitter is an inference from a CORRELATION.** <!-- ⚠ 2026-09-15, the same post,
     §2. RED 8's sizing wrote that three consequences "follow together" from `constraintProxyFor`'s G4; two
     do. The ELIDED DECLARATION is emitted by `getGenericDefinition`'s inexpressible-union arm
     (`constraintOperations.go:1320`), a separate chain that never consults the proxy gate and merely AGREED
     with G4 on the corpus's two packages — both IsMethodSet-shaped — so a corpus correlation was written
     as a mechanism. Same class as the RED 7 half-read (the emitting matcher read without the registry's own
     guard), the second instance in one day. -->
- **A VERDICT THAT DEPENDS ON THE MODE IS A STATE OR ORDERING EFFECT THE TEXT GATES CANNOT SEE** — and a
  mode-dependent failure over BYTE-IDENTICAL source cannot be settled by any source census. <!-- ⚠
     2026-09-13, i9 `09204c351` s5-s6 and G `131a256da`. `crypto/rsa` PASSED isolated and FAILED in-sweep
     on a source-generator NullReferenceException with a CS9248 partial property. G ran a source census
     anyway, then talked itself out of its own finding — the right order. With no static mutable state in
     the generator the race hypothesis is refuted BY READING, and the discriminator is the BUILD CONTEXT:
     the artifact that settles it is the CS8785 diagnostic TEXT (the throwing frame) in the failing
     sweep's log, or a diff of the two builds' generated-file dumps. Naming a site from reading alone is a
     guess wearing a measurement's clothes. Two runs writing ONE log filename also leave a log count that
     does not equal the run count — it reads fine until someone joins on it. -->
- **ONE DEFECT CAN WEAR TWO CODES: a two-code failure invites two investigations and needs one.** <!-- ⚠
     2026-09-13, G `131a256da`. CS9248 (a partial property with no implementing part) is DOWNSTREAM of
     CS8785 (the generator that emits the implementing part threw). Chasing the partial-property rule
     would have been a complete, self-consistent investigation of a symptom. -->
- **SAME INPUT + STATELESS GENERATOR + DIFFERENT OUTPUT = HOST-LEVEL NONDETERMINISM, NOT AN INPUT-SELECTED
  CODE PATH — and force `-t:Rebuild` when the question is "what did the generator emit".** <!-- ⚠
     2026-09-13, G `7efc221c8`. The member the compiler called missing is emitted BYTE-IDENTICAL (sha256
     `729e7bf4`, 3,838 bytes) in BOTH build contexts with no CS8785 in either; zero static AND zero
     instance fields across the five generators, with Roslyn's factory contract creating the syntax
     receiver per compilation. So the one failing compilation was the analyzer HOST's — a transient — and
     the suspect list moved off "which references did this compilation see". The rebuild flag is
     load-bearing: an up-to-date SKIP would have left the generated tree empty and manufactured "the
     generator emitted nothing", which is the very result under test (route #2's shape). The 110-vs-3,774
     file counts are incremental-versus-rebuild, not a finding. -->
- **FOR A SUSPECTED TRANSIENT, INSTRUMENTATION IS NOT FREE: THE UNCHANGED RE-RUN COMES FIRST.** <!-- ⚠
     2026-09-13, i9 `29815a704` s8. `/p:ReportAnalyzer=true` and a binlog change the timing and memory
     pressure the transient lives in, so an instrumented run that comes back clean cannot distinguish "did
     not fire" from "suppressed". The unchanged re-run's logic breaks if anything is added at all; the
     instrumented run happens only if it fires. Ruled further: fold the unchanged re-run into the next
     full sweep the campaign runs anyway (zero extra cost) and do not delay a rung for a
     two-diagnostics-in-204-rows one-off. -->
- **A GENERATOR'S DEBUG ECHO ON DISK IS WHAT AN EARLIER COMPILATION GENERATED; A BUILD DOES NOT CLEAR IT.**
  The instrument for "is the stub still compiled" is the BUILT DLL. <!-- ⚠ 2026-09-15, i9 `d7aeb33302`.
     `Generated/…/*.stub.g.cs` outlives the build that wrote it, so reading it answers a question about
     history. Search the dll for the stub message instead; a stub-bearing dll is the positive control. -->
## Reading a `-tests` result, and mass-empty verdicts
Four checks BEFORE any shape analysis, in order.

1. **The TAIL of `go2cs_test_results.json`** — a deadline kill states itself:
   `{"test":"","action":"timeout","output":"package timeout after <hh:mm:ss>"}`. Match the ESCAPED JSON
   form or parse the field; a substring count of `"action":"timeout"` returns 0 on a record whose tail
   states the kill. **On a row behind a known capability frontier a throwing managed body is the EXPECTED
   cause and the tail says so** — making the row a frontier question rather than a defect.
2. **Which artifact.** The results file answers WHETHER the run was killed (its event carries
   `"test":""` and never reaches the per-test maps); the FLAT `<pkg>/go2cs_test_comparison.json`
   (`writeComparisonRecord`, `testConversion.go`) answers WHICH verdicts diverged. **There is no
   `go2cs_test_comparison/` DIRECTORY** — a tail read scripted against a subdirectory path reports "the
   run did not get that far" on a run that completed perfectly. Look for BOTH shapes, say which you found.
3. **Freshness** — results-file timestamp against the comparison's. A stale results.json beside a fresh
   comparison is NOT a deadline kill; a gated or filtered census gates on the CAPTURED STREAM.
4. **Which TREE produced it** — a mass-empty from an invalid tree cannot be attributed either way, and a
   careless cleanup afterwards (killing the converter alone orphans a child holding `runtime.dll`)
   manufactures a SECOND mass-empty with an identical shape.

### The shape of an empty set

The host reports in sorted order, in TWO phases: serial tests, then the parallel batch.

- **Contiguous alphabetical TAIL** = died partway; with NO results file it is a DEAD PROCESS and the
  **FIRST MISSING NAME is the first test reaching the defect** — a root placed without a bisect. Its
  complement: **a CRASHED row and a FAILED row are different evidence about ONE defect**, since a process
  that WROTE its results file never reached the faulting call and its failure is UPSTREAM — read the split
  before pricing a bisect. And **a host that dies before producing ANY verdict has measured *NOTHING*, not
  zero**: characterising such a row as "N verdicts, converted side entirely empty" against a committed
  "5 of 15" reads to the channel as a **5 -> 0 regression** where the true statement is **5 -> UNMEASURED**.
- **ALL empty** = the orphaned-`dotnet run` file lock. **A locked `runtime.dll` produces `Go="pass" C#=""`
  for every test, which reads exactly like total conversion failure** — kill the process TREE by verified
  parentage, then re-run before believing any mass-empty verdict.
- **SCATTERED** = genuine divergence, with ONE exception: an empty set EXACTLY EQUAL to the package's
  `t.Parallel()` set is ONE serial-phase death parking the whole parallel batch, scattered-looking only
  because parallel names interleave alphabetically. One grep, and the difference between one root and
  dozens of phantom findings. **The predicate computing that set must FOLLOW HELPER DELEGATION** or a
  `t.Parallel()` one frame down becomes a manufactured divergence.
- **ONE hang is N phantom empties, and a RAISED deadline with a byte-identical result is a BLOCK, not
  slowness**: exclude the hang and re-run before reading any other row as a divergence, and equal terminal
  and orphan SETS across two deadlines mean one block worth N verdicts, not N divergences. **A death
  attributed in the PARALLEL phase is a budget EXPIRY with an arbitrary name** (every row carries its run
  event when the batch opens, no pause/continue events, slots are SCHEDULING), so **the batch's true hang
  is found only by running each member SOLO under its own deadline** — and **a stub can HIDE the frame
  before it**, so measure the EARLIER frame on a probe before predicting a stub's body clears the row.
- **The tail separates a HANG from a FAILURE** and only one is disclosable — the same count comes out
  whether the assertion fails or a finalizer blocks until the deadline kills it — so **a blocker that
  moves one deeper with an UNCHANGED count is a RESULT: compare the SYMBOL, not the count.**

### Host-death signatures

- Goroutine panic: `died on an unrecovered panic in a goroutine`. Package deadline: `"action":"timeout"`
  in the RESULTS file, **not the log** — a kill check that greps the log reads a deadline as an unexplained
  short count. **Markerless**: a .NET exception from an unimplemented linkname stub inside `Goroutine.Run`
  stops the stream mid-test with NO EVENT AT ALL, one stub costing every test after it.
- **Module-init deaths DO state themselves in the tail** — a `NotImplementedException` from the host's
  static constructor verbatim, or a `TypeInitializationException` on a per-GOOS package
  (`syscall/windows` loading `kernel32` on Linux); hundreds of `Go=pass / C#=""` rows around one is ONE
  death, not hundreds of divergences. **On a flavour's FIRST CONTACT that INIT door is billed FIRST** — a
  build-tagged `_test.go` whose `init()` reaches a throwing stub kills the test package's STATIC
  CONSTRUCTOR and shadows every row (record: conversion-blocked, N Go entries, 0 C#). Probe PAST it with an
  ITEMISED unbanked patch, then count **BY DOOR** (build / crash+unreached / stub / oracle / divergence),
  unreached shadows on their own line.
- **`exit status 0xc0000142` (STATUS_DLL_INIT_FAILED) is a TORN `bin`/publish tree, never a finding** —
  delete the publish dir and re-run, however much its shape (every verdict `C#=""`, stream 0/0/0) reads
  like a corpus-wide regression from your own cut. **The host-fatal class is crash OR deadline-consuming
  HANG**, so a hang skips like a crash — but a widening of a RULED class is asked, not assumed, states a
  fact about TODAY's host, and carries its own retirement trigger.
- **A host must write its results file on EVERY exit path** — ALL-PASS stream + exit 1 + no results file
  is `os.Exit(1)` from a `TestMain` leak check skipping the write. **Read the NON-JSON lines of a
  record's error text before naming an exit code**: a crashed host's code lives there
  (`child error exit status 0xc0000005`, child stderr quoted), not in the sweep log's FAIL block — and
  that FAIL block can sit beside a record whose rows all agree and whose acceptance was MET. Three rules
  fall out of that one leak check. **A converted `runtime.Stack` must render the innermost caller and the
  runner's own frames the way Go's filters expect**, since suites string-match their own stacks, so read a
  frame list against Go's OWN call chain before naming its shape (`Stack` never renders its own frame in
  Go either); the ROOT was a host IDENTITY artifact — `TestMain` on a pool thread with no goroutine
  identity is a FRAMELESS block Go's filter cannot drop — fixed by ADOPTING the main identity for the
  scope, never by re-plumbing the deadline. **A guard filtering survivors by SUBSTRING cannot see a
  frameless block and reads green against the defect** (route #8), and a mechanism read on ONE platform is
  not the other's. **And a check that NEVER RAN is not a clean check**: the leak check is guarded by
  `if v == 0 && goroutineLeaked()`, so "no Too-many-goroutines text" is the absence of a failure's text,
  not a pass — confirm the check's own evidence that it EXECUTED.
- **A stub's NAME is not the whole reading when the row's text went to fd 2** — Go's `throw` PRINTS
  before `fatalthrow` and the stream captures the TEST's output, not the process's stderr, so the fix
  may be record-side (a body that continues Go's death path buys fidelity NEGATIVE in verdicts). That
  text can also be PRESENT but UNADDRESSABLE (whole stream in one half-megabyte `errors[]` string) or
  lost outright (a deadline kill's dropped output; a forgiven non-zero exit nil'ing its error); derive a
  bounded tail from the stream the pipeline already holds, never a second pipe.
- **A repair that unlocks hundreds of tests by SUPPRESSING a faithful behaviour is a FALSE GREEN and
  will look like the campaign's biggest win** — `runtime`'s host panics *correctly*, reproducing Go's
  own guard, when an unwaited `testenv.CommandContext` goroutine calls `t.Logf` after its test returned;
  removing it masks the real defect and makes every verdict behind it unbankable. **Price a repair
  BEFORE writing it**; none of three priced in one week was predictable from the bug's shape. And size a
  package off a RUN, never an artifact: **one priced "mostly stub" from its NAMES can read mostly MATCHED**,
  and **many rows can be ONE root** when the package's own ordering leaks a flag (`StartCPUProfile` sets
  `cpu.profiling` before the throw) — proven by skipping ONE test.
- **AN UNRECOVERED GO PANIC ON GOROUTINE 1 INSIDE A `-tests` HOST ENDS THE C# PROCESS (Go semantics), AND
  EVERY LATER TEST LOSES ITS C# VERDICT** — read the counts with "no C# verdict" as a CLASS, and treat the
  FIRST panic's frames as the finding. <!-- ⚠ 2026-09-15, `os` at 1.24: 494 of 1,075 leaves lost their
     verdict behind one panic (`os.Root -> openat -> NtCreateFile`, the refuse door). An agree/differ
     ratio computed over the survivors describes the rows that ran BEFORE the panic and nothing else. -->
- **A STRESS TEST WHOSE WORKER THREADS CATCH NOTHING TURNS ONE BAD RECORD INTO A DEAD HOST AND UNRUN
  SIBLINGS: workers RECORD and REPORT, and the host never exits on a test's behalf.** <!-- ⚠ 2026-09-15,
     i9's Release leg: vstest reported "Test host process crashed", Total Unknown, and two tests never
     started. Attribution needed `--blame`, `--diag` and the host's relayed stderr — three instruments to
     recover what a caught exception would have printed. -->

### Record hygiene, and the instruments around the pipeline

- **A FAILED `-tests` build leaves the PREVIOUS comparison record in place** — the family's nastiest
  member: the record is rewritten only when a run COMPLETES, so a fix whose build DIED re-reads the OLD
  record and reads exactly like "the fix does not work", or worse, like a stable count. **Verify the
  build succeeded and the record is NEWER than the edit.** **The `-tests` pipeline is SILENT on success**
  (no stdout, no stderr, exit 0), so a run's evidence is its ARTIFACTS — `*_test.cs`, host, csproj — and
  never its exit code.
  <!-- 2026-09-26 routing (C1, hop lessons appendix D): 2026-09-20: the recon wrapper read a stale, gitignored comparison record that survived git clean as PASS; fixed by gating each read on the record's write time falling inside the row's run window, stale or unreadable = NOVERDICT. mailbox-archive.md:105615; 4083f2c8e4 [M4#55] -->
- **A gated (`-test-filter`) run REWRITES the record and it is not bank-eligible until an UNGATED run
  overwrites it** — but it is SELF-MARKING: `testFilter` carries the filter expression
  (`commandLineOptions.go:61`), guarded both ways by `filterZeroMatch_test.go` (`:149`/`:176` require
  the key on a filtered run, `:163` its ABSENCE on an unfiltered one). Detection is one read.
- **A paired before/after needs two FILES, not two runs** (the record is git-ignored, so the baseline
  overwrites it in place and the diff compares a file with itself, reading "zero moved"), and **a
  "restored" tree is WARM**: `git checkout HEAD -- src/core` + `git clean -fd` clears NONE of the
  pipeline's ignored state (`bin/`, `obj/`, manifest, records), so a filtered run's record travels into
  the next one — delete records after every sweep and state cold-vs-warm when comparing runs. **But
  PRESERVE a failed row's record to a distinct path BEFORE any restore or cleanup**: deletion is for
  hygiene, never for evidence (restore a diagnostic patch on a BANK host and delete its records first).
- **A record's "differing" count still COUNTS disclosed rows** — print **differing / disclosed /
  UNDISCLOSED** as three figures, and read a regression's row set from the preserved record's own
  `disclosed` and `errors` ARRAYS before assigning a cause; standing disclosures read as regressions.
  **SUBTRACT THE DISCLOSED, THEN COLLAPSE TO ROOTS** — read it off the comparison RECORD rather than
  running anything, and ask for ROOTS rather than for the count.
- **A `C#=""` beside a SUBTEST NAME Go never produced** (`[][]uint8#01`, `t.Run`'s dedup) is two sides
  running DIFFERENT-NAMED subtests, not an empty verdict.
- **`run-validated-sweep.ps1` walks the ROSTER** — `-Filter <pkg> -Exact` on an UNBANKED row throws "No
  banked packages matched" while the wrapping leg exits 0 over the hole. Run such a row through the
  `-tests` pipeline DIRECTLY: it is the STRONGER instrument, since it READS the disclosure manifest and
  hard-errors on an entry naming a test that records a MATCHING verdict. Record that the wrapper was
  ruled and the pipeline substituted, and carry every leg's failure in the wrapper's exit code. **A
  golib-emitted STDERR line is INVISIBLE through that sweep** (log, stderr, results file all silent), so a
  plan driven through it completes GREEN having measured NOTHING — probes drive the published host
  DIRECTLY. **And a gate whose CLEANUP destroys the artifact it measures reads as a clean sweep**:
  exclude the artifact's path from the cleanup AND assert it present before each leg.

<!-- PROVENANCE. The four checks, the subsections above and this section's other rules ARRIVED
     2026-09-12 from `.claude/rules/converter.md`, where they stood as "Reading a `-tests` result" with
     FOUR subsections; converter.md's "Instruments around the pipeline" was merged into "Record hygiene"
     here, and families that stated one trap from several angles were merged into one rule apiece per this
     file's own convention, with every narrative kept below. The
     pre-existing "Mass-empty verdicts" rules of this skill were MERGED into them (the results-file-tail
     rule and its capability-frontier clause into check 1; the locked-`runtime.dll` rule into "ALL empty";
     the measured-NOTHING-not-zero rule into the shape list; SUBTRACT-THE-DISCLOSED into the differing/
     disclosed/UNDISCLOSED rule), which is why this section is headed for both. Rules of the incoming
     section that belong to an existing section of this skill went there instead: the `-clp:ErrorsOnly`
     and disk-mtime assembly counts under "Second derivations"; the mid-build census and the
     absent-from-source/absent-from-this-path rules under "Census scope"; the preservation-leg, refusing-leg
     and `t.Deadline()`/load-sensitive rules under "Batteries"; the `local`-in-a-helper rule under
     "Instruments that cannot fail". Derivations below are verbatim Phase-1 text from converter.md.

     The pre-existing locked-`runtime.dll` derivation, unchanged: measured 2026-08-16 — killing go2cs.exe
     alone orphaned its dotnet run child and the test host under it; the next pipeline run failed
     MSB3027/MSB3021 and its comparison reported the mass-empty shape. Cost one invalid run.
     The pre-existing SUBTRACT-THE-DISCLOSED derivation, unchanged: reflect read 65 differing at master; 60
     were already DISCLOSED, 5 were not, and the 5 collapsed to THREE roots — one manifest entry (which
     closes TWO rows, because entering a missing leaf makes the parent ride the disclosed-parent
     aggregation), one delegate arm (two more rows, both its motivating cases), and one row belonging to a
     different lane entirely. The two natural guesses, "five roots" and "sixty-five things", were both wrong.

     ⚠ **Before ANY shape analysis, read the results-file TAIL — a deadline kill states itself
     outright** (added 2026-08-29 after the third instance in one week): the C# host's
     `go2cs_test_results.json` ends with an explicit
     `{"test":"","action":"timeout","output":"package timeout after <hh:mm:ss>"}` event when the
     package deadline killed it, so the mass-empty diagnosis is a one-line read, not an inference.
     The three lanes that paid it — `bytes` at the 2m default, `sync/atomic` at a lane's own 30m,
     `net/http` at 25m (213 empties published as "divergences across 87 parents" before the tail
     was read) — each had the explicit event sitting in the file the whole time. The shape
     heuristics above remain for the cases the tail cannot settle (a crash leaves no timeout
     event), but the tail is checked FIRST and quoted in any census that reports empty verdicts.

     ⚠ **That tail is a SECOND artifact, and this file named the wrong one until 2026-09-02**
     (corrected against the converter source, not against habit): the package deadline is reported by
     `TestHost` into the host's own `--result` file — `go2cs_test_results.json` — and that event
     carries `"test":""`, so it never reaches the comparison record's per-test maps at all. The
     comparison record is the FLAT `<pkg>/go2cs_test_comparison.json` (`writeComparisonRecord`,
     `testConversion.go`); there is no `go2cs_test_comparison/` DIRECTORY anywhere in the pipeline, and
     `src/core/.gitignore` lists the three files under their real names. Two artifacts, two questions:
     the record answers WHICH verdicts diverged, the results file answers WHETHER the run was killed.

     ⚠ And the tail read has its own false-empty: the event can be carried as an ESCAPED JSON
     string, so a substring count of `"action":"timeout"` returned **0** on a record whose tail states
     the kill (2026-09-02) — match the escaped form too, or parse the field.

     ⚠ **The tail rule is right and its PATH is not universal** (2026-09-06): for a row whose record is
     the FLAT root comparison file holding the full stream, a tail read scripted against a subdirectory
     path reports that the run did not get that far — on a run that completed perfectly, which is the
     worst false reading that rule can produce — so a tail read looks for BOTH shapes and SAYS WHICH IT
     FOUND.

     ⚠ **The tail rule presumes the results file is the RUN'S OWN — verify freshness before
     reading it** (measured 2026-08-29, the gated-census lane): a host invoked **DIRECTLY** with
     `--run` did not rewrite `go2cs_test_results.json`/`.xml` (four-way A/B: order- and
     exit-code-independent; `WriteResults` has no filter guard and the arg parse advances, so the
     mechanism is UNROOTED — do not assert one), while the comparison beside them was written
     fresh. **Scope NARROWED same day by the same lane's own re-test: the `-test-action compare`
     PIPELINE path with a filter DOES write results.json fresh** — the suppression reproduces
     only on direct host invocation, and which half of that difference is load-bearing is
     unmeasured (the routed chip re-measures both paths before anyone asserts a mechanism). The
     durable half of the rule stands regardless: a stale results.json next to a fresh comparison
     is NOT a deadline kill; a gated/filtered census gates on the CAPTURED STREAM; and the cheap
     check is the results file's timestamp against the comparison's.
     ⚠ And the gated/direct freshness split narrows again (2026-09-03): a gated PIPELINE run ALSO
     reproduced the stale `results.json` beside a fresh comparison, so the mechanism stays unrooted and
     **the freshness check — the results file's timestamp against the comparison's — is the rule**, not
     the invocation path.

     ⚠ **And before the tail: check WHICH TREE produced it.** A canary leg returning 232 rows all `C#=""`
     was withdrawn in full without diagnosis, because the tree it came from was not the merge result.
     **Diagnosing a mass-empty from an invalid tree spends real hours on a finding that cannot be
     attributed either way** — and worse, a careless cleanup afterwards (killing the converter alone
     orphans a child holding `runtime.dll`) manufactures a SECOND mass-empty with a different cause and an
     identical shape, whose natural reading is that the first one was real.

     **The tell is the SHAPE of the empty set, and it generalizes to any mass-empty comparison:** a
     contiguous **alphabetical tail** is a run that died partway (deadline or crash) because the host
     reports in sorted order; **scattered** empties are genuine divergence; **ALL** empty is the
     documented file-lock case.

     ⚠ **Refinement measured 2026-08-29 (`net`), and it is the one exception to "scattered =
     divergence": SCATTERED empties that EXACTLY EQUAL the package's `t.Parallel()` test set are ONE
     serial-phase death, not divergence.** The host reports in TWO phases — the serial tests first,
     then the parallel batch — so a single deadlock in the serial phase leaves a contiguous tail there
     AND parks the entire parallel batch unreported, and the union of the two reads as scattered
     because the parallel names interleave alphabetically with the serial ones. `net`'s 43-name
     "deadline family" was exactly this: one deadlock seen from two phases, and the arithmetic closed
     to the verdict once the TransmitFile seam landed. **Compare the empty set against the parallel
     set before reading scattered as genuine divergence** — a set equality is one grep, and it is the
     difference between one root and 43 phantom findings.

     ⚠ **A PREDICATE OVER TEST BODIES MUST FOLLOW HELPER DELEGATION, OR IT MANUFACTURES DIVERGENCES OUT
     OF PARKED TESTS.** A row reported 799 absent verdicts whose set was NOT a contiguous prefix but
     carried 20 holes inside its span; **all 20 were `t.Parallel()` tests and 0 of the package's 67
     parallel tests reported at all** — one serial-phase death parking the whole parallel batch, the
     documented two-phase shape (2026-09-07). ⚠ **The first classification said 18 of 20**: two
     "exceptions" delegate to a helper that calls `t.Parallel()` one frame down, which the regex did not
     follow. Set equality against the parallel set is the discriminator, and the predicate that computes
     that set follows helpers.

     ⚠ **A deadline RAISED with a byte-identical result is a BLOCK, not slowness** (measured 2026-09-02,
     `net` at 40m vs 60m: 501 terminal verdicts / 27 orphans on BOTH runs, both ending at the same test)
     — more budget cannot move a hang, and the stream's last `run` event is what places it. Compare the
     terminal and orphan SETS across the two deadlines before budgeting a longer one: equal sets mean the
     unreported names are one hang plus its serial tail and the parked parallel batch — the re-pricing
     shape (one test worth N verdicts), not N divergences.

     ⚠ **A death attributed in the PARALLEL phase is a budget EXPIRY with an arbitrary name**
     (2026-09-04): a skip-list census names "the last STARTED unfinished row" soundly only in the
     SERIAL phase, because in the parallel phase every row carries its run event when the batch opens,
     the host emits no pause/continue events and several execute at once — the in-flight set at the
     deadline fluctuated 35 → 12 → 33 → 29 → 22 → 20 → 29 → 25 across iterations with rows leaving AND
     joining, so which rows reach a slot inside the budget is SCHEDULING. **The batch's true hang, if
     any, is found only by running each member SOLO under its own deadline.** Companion: **a stub can
     HIDE the frame before it** — rows dying at a hash stub were reinterpreting a slice header one
     frame earlier (a native box over pinned bytes for an unaliasable pair), so measure the EARLIER
     frame on a probe before predicting that a stub's body clears the row.

     ⚠ **One HANG as the FIRST test executed after a gate is N phantom empties** (2026-09-04): every
     later name reads `C#=""` for one blocked test, so EXCLUDE it and re-run to recover the table
     before reading any other row as a divergence.

     ⚠ **THE CRASH SHAPE PLACES A ROOT WITHOUT A BISECT, and the two shapes say OPPOSITE things**
     (2026-09-05, a union whose blast radius on banked rows was read entirely from the sweep leg). A
     contiguous alphabetical tail of empty verdicts with **NO results file** is a DEAD PROCESS, and the
     FIRST MISSING NAME is the first test that reaches the defect — three rows died at their first
     HTTP-server test, their first real connection and their first dial while 18 other rows passed on the
     same host the same hour. Its complement: **a CRASHED row and a FAILED row are different evidence
     about ONE defect** — a process that produced its verdicts and WROTE its results file never reached
     the faulting call, so its failure is UPSTREAM of it (one row completed 341 verdicts and lost only a
     test whose Go source dials in a loop, which moved the suspect off the cert-chain candidates
     entirely). Read the crash/no-crash split before pricing a bisect.

     ⚠ **Three tail-reading rules, 2026-09-06.** **A row's NUMBER can be produced by two mutually
     exclusive mechanisms, and the tail separates them in one command**: 19 of 20 is the same count
     whether the assertion FAILS (the bytes are retained and Go's own `t.Fatal` fires) or the row HANGS
     (the bytes are collected, the finalizer blocks, the collection call never returns and the package
     deadline kills it) — so read the tail BEFORE specifying an instrument, because a hang and a failure
     are not the same question and only one of them is disclosable. ... And **a blocker that moves one
     deeper with an UNCHANGED count is a RESULT**: a host dying on a different symbol in each arm, both
     fatal, reads as an identical verdict count while the wall moved — and what it moved to was the one
     destination neither registry could serve, which turned a declined widening into a measured item on a
     row's critical path. Compare the SYMBOL, not only the count.

     ⚠ **THREE host-death signatures, and the third is MARKERLESS** (measured 2026-09-03): (1) a
     goroutine panic writes `died on an unrecovered panic in a goroutine`; (2) a package deadline
     writes `"action":"timeout"` into the RESULTS file — **not the log**, so a per-slice kill check
     that greps the log reads a deadline as an unexplained short count; (3) a **.NET exception from an
     unimplemented linkname stub thrown inside `Goroutine.Run` stops the results stream mid-test with
     NO event at all** — the mass-empty family's silent member, one stub costing every test after it.
     (The `runtime.Stack(all)` host-killer is a FAMILY of six reached through helpers referenced as
     TABLE VALUES, invisible to a call-graph grep; a derivation with a positive control — one member
     watched killing a slice — is what made the six trustworthy after two confident wrong sets.)

     ⚠ Not every crash is tail-silent: a **module-init** death states itself there too — a
     `NotImplementedException` thrown from the host's static constructor is written into the tail
     verbatim (2026-09-01) — so a mass-empty on a flavor with no run layer is the same one-line
     read, not an inference. ⚠ A second signature for the same door (2026-09-05): 389 rows reading
     `Go=pass / C#=""` whose INNERMOST exception is a `TypeInitializationException` on a per-GOOS
     package — `syscall/windows` loading `kernel32` on a Linux host — is ONE module-init death, i.e.
     the re-pricing shape, not 389 divergences.

     ⚠ **On a flavour's FIRST CONTACT the INIT door is billed separately and FIRST** (2026-09-04): a
     build-tagged `_test.go` whose `init()` reaches a throwing stub takes the host down in the test
     package's STATIC CONSTRUCTOR and shadows EVERY row (436 of 436), the record reading
     conversion-blocked with N Go entries and 0 C# while the classifier's host-crash-at-init
     short-circuit fires. The census probes PAST that door with an ITEMISED, unbanked patch on the
     emitted files before counting anything, then counts BY DOOR — build / crash+unreached / stub /
     oracle / divergence — with unreached shadows on their own line, never as divergences. (A
     prediction can miss in the SHARPER direction — "the first alphabetical half" missing BEFORE the
     first test — and is scored as such.)

     ⚠ A new tail-stated member (2026-09-02, the `chanDir` arm): 388 divergences, every verdict `C#=""`,
     stream 0/0/0 — reading like a corpus-wide regression from the lane's own cut — with the tail saying
     `exit status 0xc0000142` (STATUS_DLL_INIT_FAILED), a TORN `bin`/publish tree from an interrupted
     run. Delete the publish dir and re-run; `0xc0000142` in the tail is a cleanup, never a finding.

     ⚠ **The host-fatal class is crash OR deadline-consuming HANG** (2026-09-05): both lose every test
     after the member in its phase, so a hang belongs in the same skip list as a crash — but **a
     widening of a RULED class is asked, not assumed**, and such an entry states a fact about TODAY's
     host and carries its own retirement trigger. Two companions from the same read: a package priced
     "mostly stub" from its NAMES read mostly MATCHED once run (120 against 35) — the
     phantom-divergence shape, sized off an artifact instead of a run; and **thirteen rows can be ONE
     root** when the package's own ordering leaks a flag (`StartCPUProfile` sets `cpu.profiling`
     before the throw), proven by skipping ONE test and watching exactly one row move.

     ⚠ **A host must write its results file on EVERY exit path, and two 2026-09-03 readings say why.**
     A sweep's printed FAIL block — the stream's last three events plus `oracle-only check: no
     converted-host results file` — read exactly like a dead host while the comparison RECORD held
     1,345 rows both sides, 1,323 passing and three real divergences: the row had reached the END of
     its stream and the acceptance it existed to measure was MET. And an **ALL-PASS stream with exit
     status 1 and no results file** is a third mass-empty member whose cause sat in the record's own
     stderr: `net/http`'s `TestMain` runs Go's goroutine-leak check after the suite, the converted
     `runtime.Stack(all)` rendered the checking goroutine one frame too shallow and through the
     hand-owned host's frame names, none of Go's filter strings matched, the main goroutine counted as
     a leak, and `os.Exit(1)` skipped the results write. **Read the NON-JSON lines of a record's error
     text before naming an exit code**, and note the second rule that falls out: a converted
     `runtime.Stack` must render the innermost caller and the runner's own frames the way Go's filters
     expect, because test suites string-match their own stacks.

     ⚠ **And what that preserved record answers, which the log cannot** (2026-09-02): a crashed host's
     EXIT CODE is nowhere in the sweep log's printed FAIL block (the stream's last three JSON events) —
     it is inside the comparison record's oracle-side error text (`child error exit status 0xc0000005`,
     with the child's stderr quoted). Two neighbours: the `-tests` pipeline is **SILENT on success**
     (nothing on stdout or stderr, exit 0), so a run's evidence is its ARTIFACTS — the `*_test.cs`, host
     and csproj files — never its exit code; and a diagnostic patch applied to a BANK host's tree is
     restored, and its records deleted, before anything banks from that host.

     ⚠ **That leak check's ROOT, measured 2026-09-04: a host IDENTITY artifact, not a leak and not a
     missing frame.** Go runs `M.Run` on the MAIN goroutine with the deadline as a timer; the converted
     host parked the registered main goroutine in its wait and ran `TestMain` on a pool thread with no
     identity — so the host's own main goroutine is a FRAMELESS foreign block Go's leak filter cannot
     drop, and a row whose verdicts all agree exits 1. The fix is the running thread ADOPTING the main
     identity for its scope (one static reference, no per-object state), never a re-plumbed deadline.
     Three companions. A guard arm that filters survivors by a SUBSTRING cannot see a frameless block
     and reads green against the defect (route #8, named by its author). A mechanism read on ONE
     platform is not the other platform's until measured there (the Windows records carry BOTH shapes).
     And **a record's frame list is read against Go's OWN call chain before its shape is named** —
     `Stack` never renders its own frame in Go either, so a block beginning at the caller's caller is
     ONE frame short, and of the three mechanisms that produce it a `NoInlining`-at-the-callee remedy
     fixes exactly one: the guard that DISCRIMINATES them runs before the 35-minute arms.

     ⚠ **And a check that NEVER RAN is not a clean check** (2026-09-04, the same `TestMain`): the leak
     check is guarded by `if v == 0 && goroutineLeaked()`, so on a run where two leaves fail it is
     SKIPPED — and a summariser reading "no Too-many-goroutines text" reported the leak check CLEAN, an
     absence of the failure's text summarised as the check's pass. Confirm the check's own evidence
     that it EXECUTED (here, the per-call dumps, which showed the survivor in every one) before banking
     a clean: the false-empty family's summariser member.

     ⚠ **A stub's NAME in the comparison record is not the whole reading when the row's text went to
     fd 2** (2026-09-05): Go's `throw` PRINTS before it calls `fatalthrow`, the host printed
     `fatal error: …` too, and the record lacked it because the results stream captures the TEST's
     output and not the process's stderr. **Read the host's stderr for the row before sizing a body to
     "make the text print"** — the fix may be record-side (carry the tail) — and note that a body
     which continues Go's death path buys fidelity that is NEGATIVE in verdicts.

     ⚠ **That fd-2 reading can be PRESENT but UNADDRESSABLE, which is a different defect from absent**
     (2026-09-05): the whole combined stream sat inside ONE half-megabyte `errors[]` string with a .NET
     stack trace at its tail, so "unfindable" is the honest statement — while two OTHER paths lose it
     outright (a deadline kill's returned-then-dropped output; a forgiven non-zero exit whose error is
     nil'd). The remedy DERIVES a bounded tail from the stream the pipeline already holds — the lines
     that do not decode as test events — rather than splitting descriptors, because a second pipe
     changes the capture and interleaving of the very stream the verdicts are parsed from; the attach
     predicate snapshots the RAW error BEFORE any forgiveness arm; and because a validated row's record
     stays byte-identical, **the banked row is the no-regression control and the guard is the positive
     control**.

     ⚠ **A REPAIR THAT UNLOCKS HUNDREDS OF TESTS BY SUPPRESSING A FAITHFUL BEHAVIOUR IS A FALSE GREEN,
     and it will look like the biggest win of the campaign.** `runtime`'s host dies because an unwaited
     `testenv.CommandContext` goroutine calls `t.Logf` after its test returned and the converted testing
     host panics — **correctly, reproducing Go's own guard** (2026-09-07). Stopping that panic unlocks
     the parked parallel batch and ~780 unmeasured tests; it also removes real behaviour, masks the
     actual defect (the unwaited command), and makes every verdict harvested behind a weakened host
     unbankable. The legitimate fix is at the tracer root that made the command fail. **Three repairs
     were priced BEFORE being written that week and the answers were all different — pprof's leak WORSE,
     the crash fix BETTER, this one catastrophically better-LOOKING and worse. None was predictable from
     the bug's shape.**

     ⚠ **A FAILED `-tests` BUILD leaves the PREVIOUS comparison record in place** — the family's
     nastiest member, paid three times by one lane (2026-08/09). The pipeline rewrites
     `go2cs_test_comparison.json` only when a run completes, so a fix whose build DIED
     (e.g. a hand-own registered under a bare name where Go declares a method — key `"Type.method"`
     — displacing nothing and duplicating into CS0111) re-reads the OLD record and reports the OLD
     failures: it reads exactly like "the fix does not work", or worse, like a stable count. Before
     believing any post-fix count, verify the build the record claims actually succeeded and the
     record is newer than the edit; for the registry case, checking the placeholder was actually
     emitted is the cheap tell. The record is only the verdict when the run that wrote it completed.

     ⚠ **Three record-file rules, all measured 2026-09-02.** (1) A **gated** (`-test-filter`) run
     REWRITES the package's comparison record — a harvest read `runtime/debug` as bankable off a
     filtered control's record, the only tell being 9 go entries where the full run had 10 — so after
     any gated diagnostic that record is poisoned for banking until an UNGATED run overwrites it.
     ⚠ **This clause said "with nothing marking it gated" until 2026-09-06, and that half is now FALSE:
     a gated record is SELF-MARKING.** The record carries `testFilter` with the filter expression as its
     value (`commandLineOptions.go:61`), guarded BOTH ways by `filterZeroMatch_test.go` — `:149`/`:176`
     require the key on a filtered run, `:163` requires its ABSENCE on an unfiltered one, and `:195`
     records why the key is `testFilter` rather than `gated`. **The ritual above stands unchanged on its
     own merits — a gated record is still not bank-eligible — but "you cannot tell" has become "you can
     tell, and here is the field", so the detection is one read rather than an inference from entry
     counts.** Found by a lane reading a record it had just written, confirmed independently from the
     converter source, and verified at master before this edit: the standing example of why a doc
     describes what was true when it was written and only somebody with a record open ever re-checks it.
     (2) A paired before/after measurement needs two FILES, not two runs: the
     record is git-ignored, so a branch restore cannot bring the "after" back and the baseline overwrites
     it in place — the diff then compares a file with itself and reads "zero moved"; copy each side's
     `results.json` to a distinct path first. (3) `git checkout HEAD -- src/core` + `git clean -fd` clears
     NONE of the pipeline's git-ignored state (`bin/`, `obj/`, the manifest, the comparison and results
     files), so a "restored" tree is WARM and a filtered run's record travels into the next one: delete
     the record files after every sweep, and state cold-vs-warm when comparing two runs.

     ⚠ **Two more, 2026-09-02.** (4) A gate PRESERVES a failed row's comparison record to a distinct
     path BEFORE any restore or cleanup — a union battery deleted the records after a `net/http` sweep
     FAILED, discarding the only evidence of which rows diverged; deletion is for hygiene, never for
     evidence. (5) `run-validated-sweep.ps1` walks the ROSTER, so `-Filter <pkg> -Exact` on an UNBANKED
     row throws "No banked packages matched" while the battery leg wrapping it exits 0 over the hole —
     route #6 in a coordinator instrument: run an unbanked row through the pipeline DIRECTLY, and carry
     every leg's failure in the wrapper's exit code.

     ⚠ **Three record-reading rules from the same week.** A comparison record's **"differing" count
     still COUNTS disclosed rows** — a disclosure is a row that differs by design — so a tail quoted as
     76 was 16 UNDISCLOSED (4.75x inflation on every sizing sentence it appeared in); every tail census
     prints **differing / disclosed / UNDISCLOSED** as three figures. A regression's row set is read
     from the preserved record's own `disclosed` and `errors` ARRAYS before a cause is assigned: two of
     four "regressed" rows were standing disclosures measured four days earlier, and a fix justified by
     them would have rested on a premise the record falsifies. And a **mass-empty member one row wide**:
     a `C#=""` beside a SUBTEST NAME Go never produced (`[][]uint8#01` — `t.Run`'s dedup of two types
     that render to one string) is two sides running DIFFERENT-NAMED subtests, not an empty verdict.

     ⚠ **A GOLIB-EMITTED STDERR LINE IS INVISIBLE THROUGH `run-validated-sweep.ps1`** (2026-09-08): a
     probe's control and summary lines appeared in NEITHER the sweep log, NOR its stderr, NOR the
     results file, so a multi-row plan driven through the sweep would have completed GREEN having
     measured nothing — caught only because the runbook's first rule was "read the CONTROL line before
     any number". **Probes drive the published host DIRECTLY**, and the sweep owes a bounded
     host-stderr capture as its own instrument item. Beside it, the reading that made the probe
     trustworthy: two counters DISAGREEING MAXIMALLY — one pegged at zero on every row while the other
     reached millions — was the prediction's own stated clause, not a fault.

     ⚠ **Two more, 2026-09-06.** (6) **A gate whose CLEANUP destroys the artifact it measures reads as a
     clean sweep**: a checkout over the corpus reverted the very disclosure manifest the leg existed to
     exercise, and the log line for it was an innocuous swept-dirt-restored count of one. The repair is
     BOTH halves — EXCLUDE the artifact's path from the cleanup AND assert the artifact is present before
     each leg — so a future silent revert fails loudly. (7) Rule (5)'s substitute has a standing now:
     **the converter pipeline is not merely what a roster-walking sweep is replaced BY on an unrostered
     row, it is the STRONGER instrument** — it is what READS the manifest, and it hard-errors on any entry
     naming a test that records a MATCHING verdict, so a clean pipeline run with the entries present is
     itself the discriminating check. Record that the sweep wrapper was ruled and the pipeline
     substituted, so the next reader sees a substitution rather than an unexplained difference. -->
