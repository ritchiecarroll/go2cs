# DESIGN: name a project that an older go2cs converted (J399)

Lane i9, 2026-12-26. PROPOSED, for COORD to read. No code is written.

**The problem.** `-recurse=nuget` writes `GoStdLibVersion` as `1.26.*`, so a project converted with 1.26.11.1 now builds
against the 1.26.12.1 packages. The README program then stops with `GO2CS0003` inside `golang.org/x/sys/windows`,
which does not say what to do.

**What a project records today: nothing that names the release.** No 1.26 release writes it, 1.26.12.1 included. Each
converted project has a `GoInputDigest`, and `go2cs.modules.lock` has a hash of the converter's executable. Neither can
be read back to a release.

**The record.** The converter writes `<GoConvertedWith>1.26.12.2</GoConvertedWith>` in each project file, beside
`GoInputDigest` and for the same projects only, so the standard library's project files do not move. It belongs in the
project file and not in the shared `Directory.Build.props`, because a project can be copied out of its tree.

**A project without the record.** No record does not mean too old, because 1.26.12.1 writes none either. But one line
separates the two: 1.26.12.1 writes `TreatAsLocalProperty="PublishAot"` in the generated `Directory.Build.targets`, and
1.26.10.1, 1.26.10.2, 1.26.10.3 and 1.26.11.1 do not. So:

| The project | Counts as |
|---|---|
| has the record | the release it names |
| no record, generated targets file without that line | 1.26.11.1 or older |
| no record, generated targets file with that line | 1.26.12.1 |
| no `GoInputDigest`, or a targets file go2cs did not generate | unknown: no check |

**The check.** Yes, in `go.lib.targets` beside `GO2CS3002`, as its own code, `GO2CS3005`. An old project restores the
newest go.lib, so the check reaches it with nothing to change in the project. It compares with the same
`$(GoBreakFloor)`, runs before the C# compiler, and becomes a warning under the same `GoAllowBelowBreakFloor=true`. Text:

> `example.com.colordemo` was converted with go2cs 1.26.11.1, older than go.* 1.26.12.1, whose packages it now builds
> against. Convert it again with the current go2cs, or build with `-p:GoStdLibVersion=1.26.11.1`.

With no record it says "1.26.11.1 or older", and "the release that converted it" in place of the version to pin.

**Tried from outside, win-x64, against the published 1.26.12.1 packages.** A scratch targets file with the no-record
rule, passed on the command line:

- the README program converted with 1.26.11.1: stopped by the new error, and `GO2CS0003` no longer appears;
- the same tree converted again with 1.26.12.1: builds, no error;
- a small two-package program converted with 1.26.11.1: stopped as well.

**Three things to know before deciding.**

1. That last program builds against 1.26.12.1 today and prints what it printed with 1.26.11.1, one line of it not as Go
   does. Converted again with 1.26.12.1 it prints the same as Go. So the error is right to stop it, but some users will
   see a build stop that worked yesterday, and the release notes should say so.
2. A build stops at the first projects it reaches, so one old tree can give the error twice, as the README's does.
3. The check can only ship with the next `go.*` release. Until then, the Known issues entry is the answer.

**Work.** The property and its test in the converter, the target and code in `go.lib.targets`, the row in
`DiagnosticCodes.md`, and a guard that builds the four rows of the table.

<!-- Measured 2026-12-26, .NET SDK 10.0.405, 4 of 24 CPUs. The trait was read in src/go2cs/moduleConverter.go at the five
     nuget-1.26.* tags (0, 0, 0, 0, then 3 matches) and in the trees that the published 1.26.11.1 and 1.26.12.1 tools
     wrote. Converting again over the old tree rewrote Directory.Build.targets and all five project files.
     The small program: a package with a variadic ...any, a named func type and a Stringer, plus sort, errors and os
     in main. Its %T of a named func value reads "func(string) string" where Go prints "lib.Handler", with 1.26.11.1's
     packages and with 1.26.12.1's alike. Converted by 1.26.12.1 the whole output is the same as Go's. -->
