# DRAFT — the go.* release notes after 1.26.12.2

<!-- DRAFT for owner and COORD review, emptied 2026-12-28, after the release of 1.26.12.2. The 150 bullets that stood here had all shipped,
     in 1.26.12.1 or 1.26.12.2; their text is at the tag nuget-1.26.12.2.
     Nothing here is published. The next release's version number and date are set at release. Every bullet opens with
     a status mark: LANDED <sha> is on master; T<n> <branch> is a seat of train n and lands with the train. At release,
     drop the marks, move each bullet to the release's page under docs/news/, give docs/NEWS.md a short lead and
     its highlights (GoCorpusMigration.md, the release ritual, item 1), and empty this page. Each bullet names its source in an
     HTML comment beside it, and says what was wrong, since which release, and what is right now. -->

- SEAT claude/i9-trimmable-packages-merge — **A published program is smaller, because the `go.*` packages are trimmed too.**
  Until now a publish kept golib and every `go.*` package whole. On `win-x64` the README walkthrough's program is 11%
  smaller as a ReadyToRun publish and 21% smaller as Native AOT. Your own code, your modules and other .NET libraries are
  still kept whole. `GoTrimPackages=false` in the project file keeps the packages whole as before
  ([what a trimmed publish removes](Tuning.md#what-a-trimmed-publish-removes)).
  <!-- src/core/Directory.Build.props, src/core/golib/buildTransitive/go.lib.trim.targets, go2cs-gen TypeGenerator (every
       struct of a package class is registered), golib GoTypeRegistry (List<T>). Upgrade note: .NET code that looks up a go.*
       type or member by name at run time may need the switch. -->
