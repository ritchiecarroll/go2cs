# DRAFT — the go.* release notes after 1.26.12.2

<!-- DRAFT for owner and COORD review, emptied 2026-12-28, after the release of 1.26.12.2. The 150 bullets that stood here had all shipped,
     in 1.26.12.1 or 1.26.12.2; their text is at the tag nuget-1.26.12.2.
     Nothing here is published. The next release's version number and date are set at release. Every bullet opens with
     a status mark: LANDED <sha> is on master; T<n> <branch> is a seat of train n and lands with the train. At release,
     drop the marks, move each bullet to the release's page under docs/news/, give docs/NEWS.md a short lead and
     its highlights (GoCorpusMigration.md, the release ritual, item 1), and empty this page. Each bullet names its source in an
     HTML comment beside it, and says what was wrong, since which release, and what is right now. -->

- SEAT claude/c5-program-name — **Fixed: a program whose module path ends in `/v2` was named `v2`.** `github.com/direnv/direnv/v2`
  built `v2` and `v2.dll`, where Go builds `direnv`. A dot in the name lost what stands before it: `gopkg.in/tool.v3` gave `v3`,
  and `cmd/my.tool` gave `tool`. A program has the name `go build` gives it now. Scripts that start the program by its old name
  need the new one.
  <!-- J506. src/go2cs/assemblyIdentity.go, executableAssemblyName; TestProgramHasTheNameOfGoBuild takes each name from go list. Measured
       with 1.26.12.2 (direnv 2.38.2); earlier releases were not tried. -->
- SEAT claude/c5-program-name — **go2cs names the functions it left without a body once more at the end of a run.** The warnings
  `GO2CS2012` stand in the middle of the log, the build after them is clean, and the program stops when it calls one. The end of the
  run lists them by package and says so.
  <!-- J506. src/go2cs/asmStubSummary.go; TestAsmStubsAreNamedAtTheEndOfTheRun. Found with fzf 0.77.0, which stops at every start. -->
