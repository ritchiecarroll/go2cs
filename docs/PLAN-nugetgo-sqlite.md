# PLAN — SQLite as nugetgo packages

> **STATUS: RULED by COORD, 2026-12-28 (20261228T050155Z), written by C2: go-sqlite3 becomes a package, after the release that follows
> 1.26.12.2; modernc.org/sqlite stays source.** Section 2 was corrected the same day, when a rehearsal package was made.
> Document type: an instance plan. The procedure is the runbook [`NugetgoPublish.md`](NugetgoPublish.md), and it leads where the two differ.

Go programs reach SQLite by two modules. **github.com/mattn/go-sqlite3** calls SQLite's own C code through cgo.
**modernc.org/sqlite** is SQLite's C code translated to Go. go2cs converts both, and both are public as source, in
[go-sqlite3-cs](https://github.com/ritchiecarroll/go-sqlite3-cs) and [sqlite-cs](https://github.com/ritchiecarroll/sqlite-cs).
The question here is whether a converted program can take each as a NuGet package.

## The proposal

1. **Make go-sqlite3 a package.** It is one new ID, about 5 MB, and it brings no other new package. It would be the first nugetgo
   package that carries C code. A change in the converter (section 3) and two in the packer and the runtime library (section 2) come first.
2. **Leave modernc.org/sqlite as source for now.** It takes nine new IDs, one of them with a trap on Windows, and it is slow: the
   program that both repositories measure takes 3.1 s with go-sqlite3 and about 96 s with modernc.org/sqlite, where Go takes 1.2 s with
   go-sqlite3. A program that needs it converts it from source, as today, in one command.

A new C# program should use Microsoft.Data.Sqlite, and both pages say so. The packages are for Go code that was converted.

## 1. modernc.org/sqlite: IDs, sizes, platforms

v1.64.0 needs these modules at run time (`go list -deps` for the five platforms of the release):

| Module | Platforms | Package today |
|:--|:--|:--|
| modernc.org/sqlite v1.64.0 | all | none |
| modernc.org/libc v1.80.1 | all | none |
| modernc.org/memory v1.12.1 | all | none |
| modernc.org/mathutil v1.7.1 | all | none |
| golang.org/x/sys v0.49.0 | all | none |
| github.com/remyoudompheng/bigfft | all | none |
| github.com/dustin/go-humanize v1.1.0 | all | none |
| github.com/ncruces/go-strftime v1.1.0 | Windows, macOS | none |
| github.com/mattn/go-isatty v0.0.24 | Windows, macOS | none |
| github.com/google/uuid v1.6.0 | Linux, macOS | yes |

- **bigfft has no version tag**, only a dated commit. The runbook has no rule yet for the package version of such a module.
- **One package for each module serves all five platforms**, with one assembly set for each under `runtimes/`, as the pack does today. The
  Go files of `sqlite/lib`, `libc` and `x/sys` differ for every system, and for most by processor.
- **Size.** On linux-x64 the assemblies of sqlite are 7.2 MB and libc's main one is 6.3 MB; compressed they are 2.0 and 1.6 MB. Five
  platforms make about 10 MB for each of the two packages, and about 25 MB for the whole chain. That is an estimate from one platform.
- **The trap.** sqlite converts one struct of libc through `unsafe`, and on Windows the two have to be converted together, or the first
  database in WAL mode ends the program
  ([Known issues](KnownIssues.md#converting-modernc-sqlite-for-windows-needs-a-seed-for-libcs-largeinteger)). A package of libc is converted
  on its own, so its row needs the flag `-inline-arrays=modernc.org/libc#largeInteger`. The pack's table has no column for it yet.
- **macOS** has not been measured for this module.

## 2. go-sqlite3: how the C code is delivered

**One package with everything in it.** For each of win-x64, linux-x64, linux-arm64, osx-x64 and osx-arm64 the package holds the C# assembly
in `runtimes/<rid>/lib` and the native library in `runtimes/<rid>/native`. A consumer needs no C compiler and installs nothing. One package for each platform would mean six IDs to sign and to keep in step, for
a saving of about 4 MB.

- **What was missing.** The first form of this page said that the pack's cgo form does all this already. It does not: the rehearsal package had the
  assemblies and no native library, because go-pointer, the sample that proved the form, only calls the system's C library. The packer
  takes the libraries now, and refuses a package without one. The runtime library looked for them beside the assembly alone, which is
  right for a build for one platform (`-r`) and fails in a portable one; it reads the .NET host's own list of directories now. With both,
  the page's example runs from the rehearsal package on linux-x64, portable and with `-r`.
- **Size.** On linux-x64 the assembly is 0.7 MB and the native library 1.4 MB; compressed 0.2 and 0.7 MB. The rehearsal package is 5.0 MB.
- **Who builds the C code.** The pack does, for all five platforms on one machine, with the pinned zig 0.17.0 of
  `.github/cgo-toolchain.ps1`. No hosted machine is needed to build, only to run the result on each system (section 5).
- **How a reader can check it.** The C source is go-sqlite3's own, unchanged: the amalgamation `sqlite3-binding.c` of the module at that
  version, whose checksum the Go checksum database has. Two builds with the pinned zig give the same bytes for Linux and macOS, on x64 and arm64. The
  Windows library differed in two bytes, the time it was linked; the pack sets a fixed date. So the page can name the zig
  version, the command and each library's SHA-256, and a reader can build them again and compare.
- **What stood in the way is gone.** The runbook calls cgo packs "not yet publishable", because the published `go.lib` had to refuse a
  binding for another platform when it is loaded. go.lib 1.26.12.2 declares that check (`GoCgoRunTimeTargetCheck`, read in the
  published package), so a pack against the published packages can be made and pushed. The runbook's line needs the correction.

## 3. The consumer

`go2cs -recurse=nuget` finds a package by the registry at nugetgo.net, and takes it when it was built for the converter's own release.
Nothing about that is new for modernc.org/sqlite.

**For go-sqlite3 there is a gap in the converter.** go-sqlite3 has two sets of Go files, one for cgo and a stub without it.

| The program | Today, with a package published |
|:--|:--|
| imports the driver for its name alone, `_ "github.com/mattn/go-sqlite3"`, converted without `-cgo` | should convert, build and run: the package holds the real driver |
| names the driver's types, such as `sqlite3.Error`, converted without `-cgo` | stops as in Go: the stub does not declare them |
| any program that imports it, converted with `-cgo` | **refused.** The converter takes every published package for one converted without cgo (`refuseCgoSplitSubstitutions`) |

This is read in the code and not run. The cure: a package made with `-Cgo` says so in its own description, so the converter can compare
the program's view with the files that the package was made from. It is a small change, and it needs a test with a package that has both
sets of files, which go-pointer, the sample of the hosted proof, has not.

**A platform that is not served** is refused at build time with `NUGETGOCGO001`, which names the platform, and a wrong library is
refused when it is loaded. Both are proved on hosted machines with go-pointer.

## 4. Licenses

| Module | License | What the package has to carry |
|:--|:--|:--|
| go-sqlite3 | MIT | `LICENSE`, and the header of `sqlite3-binding.c`: SQLite is in the public domain |
| modernc.org/sqlite | BSD-3-Clause | `LICENSE`, `AUTHORS`, `LICENSE-3RD-PARTY.md`, `LICENSE-SQLITE`, and `LICENSE-SQLITE_VEC` (MIT) for the vector extension |
| modernc.org/libc | BSD-3-Clause | `LICENSE`, `AUTHORS`, `LICENSE-3RD-PARTY.md` |
| modernc.org/memory | BSD-3-Clause | `LICENSE`, `AUTHORS`, `LICENSE-GO`, `LICENSE-MMAP-GO`, `LICENSE-LOGO` |
| the others | BSD or MIT | `LICENSE`; `x/sys` also `PATENTS` |

The two repositories hold all of these files already. The pack takes one license file and a `NOTICE`. For modernc's modules it would
have to take every `LICENSE-*` file, which is a small change of the pack.

## 5. What is tested, and from what

**The modules' own tests cannot run from a package.** Nearly all of them belong to the package they test and read its unexported names: every
test file of go-sqlite3, and 41 of the 43 in modernc's root package. So they run where every nugetgo proof runs, over the conversion
that is then packed; the pack refuses assemblies whose input differs from the tested one.

| | Results, converted beside Go | Where |
|:--|:--|:--|
| go-sqlite3 v1.14.53 | 110 of 110 | linux/amd64 (1.26.12.1), windows/amd64 (before that release) |
| | 101 of 101 | darwin/arm64 and darwin/amd64 (before that release) |
| modernc.org/sqlite v1.62.0, four packages | all match, one test disclosed | linux/amd64 (1.26.12.1) |
| | 461 of 461 | windows/amd64 (before that release) |

**From the package itself**, on all five systems: sample programs, as mousetrap has them (stage `nugetgo-behavior`). Two are written
already: the demo in memory, and the workload of 100,000 rows over a file. Each converts against the package, and its output has to
equal `go run`'s on that system.

## 6. The work, if the answer is yes to go-sqlite3

1. The converter's change of section 3, with its test. It goes out with the release after 1.26.12.2.
2. A row in the pack's table for v1.14.55, its page parts, and a sample program under `src/tests/ModuleBehavior`: written, 181 of 181 tests equal.
3. The validation on linux/amd64, then the pack for five platforms, against that release.
4. Five hosted runs of the samples from the rehearsal package.
5. The runbook's correction, the registry's row, and the package in the next wave's sheet.

With 1.26.12.2 the package would load in a build with `-r` alone, and only a program of section 3's first row could be converted against it.
That is why it comes after the next release.

<!-- 2026-12-28 (C2), the corrections: branches claude/c2-cgo-package-substitution (converter, golib) and claude/c2-nugetgo-go-sqlite3 (packer, row,
     sample). Double build: go2cs 1.26.12.2 with zig 0.17.0 (PyPI's ziglang), five targets, two runs with caches of their own; Windows differed at offsets 129 and
     130 of the file, the PE header's TimeDateStamp, and zig takes that from SOURCE_DATE_EPOCH. -->
<!-- Provenance (2026-12-28, C2). Dependencies: go list -deps for windows/amd64, linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 at modernc.org/sqlite
     v1.64.0. Sizes: csharp/linux-amd64/demo of sqlite-cs 98ce310 (v1.62.0) and go-sqlite3-cs 7af0c7c (v1.14.53), built Release with .NET SDK 10.0.405;
     compressed with gzip -9: sqlite.lib 5,981,696 -> 1,669,291, sqlite 858,624 -> 247,189, vtab 380,928, libc 6,281,728 -> 1,604,109, x/sys/unix 2,382,336 ->
     683,116, go-sqlite3 718,848 -> 204,963, its library 1,382,488 -> 706,693. Both demos ran and printed what their READMEs show. Test results and times: TESTS.md and
     PERFORMANCE.md of the two repositories (P4, G); the times are G's, windows/amd64. GoCgoRunTimeTargetCheck: buildTransitive/go.lib.targets
     line 836 of go.lib 1.26.12.2 from nuget.org. Test files by package clause: go-sqlite3 v1.14.53 23 of 23 sqlite3; modernc v1.64.0 41 sqlite, 2 sqlite_test. -->
