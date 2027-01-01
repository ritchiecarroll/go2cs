# go2cs 1.26.12.3: what is new

![go2cs](../images/go2cs-small.png)

> The page of the December 31, 2026 announcement in the
> [go2cs News Archive](../NEWS.md#december-31-2026--modules-convert-faster-log-lines-name-the-right-place-and-many-more-programs-match-go).

<!-- The date stands here, in NEWS.md (the heading), in README.md, and in the link to that heading's anchor.
     2026-12-28 (P1; COORD's order 20261228T230106Z): written from C1's notes of the union (claude/c1-next-union-notes), the
     union's DRAFT-news-next.md and its KnownIssues.md. 2026-12-30: read again on the candidate 8b59e721cb, after the way back. Each number names its system and its source in a comment beside it. -->

The standard library is still converted from Go 1.26.12. Update the `go2cs` tool and convert your program again: most of the fixes
are in the C# that it writes. [When you update](#when-you-update) says what to look at.

## Cured: you may have met these

- **A log line named the wrong place.** In a program built with `-c Release`, `log.Lshortfile` and slog's `AddSource` were right at
  first. After a few hundred lines they could name the line that called the function, not the line that logs. zerolog's `Caller()` was wrong
  in the same way. [Details](../KnownIssues.md#a-log-line-names-the-wrong-place-once-the-program-has-run-for-a-while)
- **A Go file that you deleted or renamed stayed in the C# program.** The build still took it, so a deleted `String` method still printed
  its text. The next conversion sets such a file aside now, as `text.cs.old`.
  [Details](../KnownIssues.md#the-c-of-a-deleted-or-renamed-go-file-stays-in-the-program)
- **`delete(m, 1)` did not build** (`CS0411`) where the map's keys are unsigned, such as `map[uint64]string` or `map[byte]bool`.
  [Details](../KnownIssues.md#delete-with-a-constant-key-of-an-unsigned-type-does-not-build)
- **1.26.12.2 refused a generic function that 1.26.12.1 converts,** with `GO2CS2013`, or wrote C# that did not build (`CS0314`). The
  function has a type parameter `T` and one for its pointer, `P interface{ *T; add(int) }`, and hands on both.
  [Details](../KnownIssues.md#a-generic-func-that-hands-on-t-alone-and-t-with-its-pointer-is-refused)
- **A C# file of your own in a converted project did not build.** `Console.WriteLine("hi")` in it stopped with `GO2CS0006`. Your file is
  ordinary C# now. [Details](../KnownIssues.md#a-c-file-of-your-own-in-a-converted-project-does-not-build)
- **Prometheus' memory metrics were 0.** `go_memstats_heap_alloc_bytes` and nine others of the 22 have real values now. The page
  names those that .NET does not measure. [Details](../KnownIssues.md#prometheus-memory-metrics-and-runtime-metrics-read-0)

**These gave another result than Go, with no error:**

- `x == p`, where `x` is an interface and `p` a variable that holds a nil pointer, was true where Go says false, and the other way
  round. [Details](../KnownIssues.md#an-interface-compared-with-a-nil-pointer-variable-gives-the-wrong-answer)
- A `case` that is a pointer parameter was not taken. [Details](../KnownIssues.md#a-case-that-is-a-pointer-parameter-compares-what-it-points-to)
- In `if c.n == c.next() && ready`, where the call changes `c.n`, the program compared the value from before the call.
  [Details](../KnownIssues.md#a-condition-with-and-or-or-reads-a-variable-before-the-call-beside-it)
- A named constant past 32 bits, shifted right into a `uint32`, lost its high bits.
  [Details](../KnownIssues.md#a-named-constant-past-32-bits-shifted-right-into-a-uint32-is-zero-or-too-small)
- Code that read or wrote through a nil pointer to a slice, a map, an interface or a func went on where Go panics.
  [Details](../KnownIssues.md#a-nil-pointer-to-a-slice-map-channel-interface-func-or-pointer-can-be-read-and-written)

<!-- The count. origin/master..claude/c1-next-union-rehearsal 22ac39822e: 96 issues that a message fixes (`Fixes #N` and
     `Fixes ritchiecarroll/go2cs#N`) or that C1's notes name, without 148, of which two forms are left: 95. With 18 whose entry moved to the
     older versions as "1.26.12.2 or earlier" and that no message fixes (80 155 158 179 181 182 183 185 200 209 210 211 213 214 223
     226 228 230): 113. 2026-12-30, nuget-1.26.12.2..8b59e721cb: 100 issues that a message fixes, less 100 148 221 222 237 238, which are open
     again: 94. With 16 whose entry moved to the older versions and that no message fixes (80 155 158 179 181 182 183 185 200 209 211 213
     214 223 228 230): 110. With 246, by C1's run of the same day: 111. -->
**More than 100 reported issues are fixed in all.** [Known issues](../KnownIssues.md#issues-in-older-versions) has each one, with a
way around it if you stay on an older release. Among them are generic code that was refused or did not build,
methods of embedded types from other packages, `reflect` and `unsafe`, Windows calls that fill in a pointer, and Native AOT programs
that stopped in a JSON decode.

## Faster and smaller

| What | System | 1.26.12.2 | 1.26.12.3 |
|:--|:--|--:|--:|
| Convert the Caddy web server | linux-x64 | 101 s | 63 s |
| The same, memory at its peak | linux-x64 | 2.2 GB | 1.0 GB |
| Convert Kubernetes' client-go | win-x64 | 144 s | 69 s |
| Sign with an RSA key of 2,048 bits | linux-x64 | 12 ms | 3.5 ms |
| SHA-256 over 64 KB | linux-x64 | 1.31 ms | 0.69 ms |
| The program of the [walkthrough](../ConvertingAModule.md), as Native AOT | win-x64 | 271 MB | 223 MB |

<!-- caddy: C1, by turns on an otherwise idle box of 4 cores and 15 GB, two rounds, 101 and 100 s, 63 and 63 s; peak of the largest process 2,221 and 991 MB.
     client-go: G, 663 C# files, windows/amd64, an otherwise idle machine, six rounds by turns, medians 144.1 and 69.4 s.
     RSA: P1, 2026-12-28, linux/amd64, Release, 4 cores, best of 12 rounds of 40 signatures (PKCS #1 v1.5, SHA-256): the published 1.26.12.2 in two runs 12.5 and
     12.2 ms, the union's word loops 3.4-3.5 (03e5ba3053, manual-conversions.md), go1.26.12 0.94. 3,072 bits 39.9, 9.0-9.6 and 2.9; 4,096 bits 77, 19 and 6.1.
     SHA-256: P6 (J503), linux/amd64, 1,306 and 692 us; SHA-512 828 and 412.
     README program: i9, 2026-12-30, win-x64, SDK 10.0.405, bytes without .pdb, the published 1.26.12.2 and the packages of run 52684241447 at
     dbeaf0d05e: 271,313,408 and 223,221,248; ReadyToRun 109,124,688 and 96,001,655. The trimming alone, on master c0e9d4a44d: 271,438,848 and 215,661,568; 106,831,081 and 95,343,612. -->

- **Converting a module** with `go2cs -recurse` reads each package once, where it read a package again for each one that imports it. The more
  packages a module has, the more it saves. The C# is the same, byte for byte. Converting a single package takes as long as before.
- **RSA signatures and SHA-2** matter most to TLS servers. Go, with its assembly, still signs in about 1 ms. The first TLS handshake of a program is
  [still slow](../KnownIssues.md#the-first-tls-handshake-in-a-process-is-slow), about 1.1 seconds on `win-x64`.
- **A published program is smaller,** because unused code of the `go.*` packages is left out now, not only that of .NET. The
  walkthrough's program is 18% smaller as Native AOT, as in the table, and 12% smaller as a ReadyToRun publish.
  [What is removed](../Tuning.md#what-a-trimmed-publish-removes)
- **A Native AOT publish in a Linux container** gives the compiler more of the container's memory, so fewer end with
  `Insufficient memory`. [Settings](../Tuning.md#native-aot-compiler-memory)

## New

- **Change your Go program, convert again into the same folder, and nothing of yours is lost.** go2cs records what it wrote in a
  new file, `go2cs.outputs.lock`; commit it with the C#. A converted file that you changed by hand is kept beside the new one as
  `main.cs.edited`, and a package that you added to the project stays.
  [How it works](../ConvertingAModule.md#convert-again-after-a-change)
- **The end of a run tells you what to do next.** The last line is the command that starts your program. Before it stands what would
  stop it later: functions that Go writes in assembly and that have no C# body, a package that `go.mod` does not list, cgo files that need
  `-cgo`, a module that cannot be downloaded.
- **A Go panic in your C# program names your own line.** A C# program that calls converted Go and panics ends with the methods and
  the lines that led there, such as `Program.cs:15`. 1.26.12.2 named the lines of the Go code alone, and none where your own
  C# indexed past the end of a Go slice.
  <!-- 5fb728cc56 (J564). Run 2026-12-30 (P1), linux-x64, Release, with the published 1.26.12.2 and with the candidate: strings.Repeat with a
       negative count, called from C#, and s[5] of a slice of 3, also with top-level statements. The program had used a converted
       package; one that uses golib alone prints the panic line only, in both. C5 found the same. -->
- **In a C# project on Linux or macOS, a library you converted on your machine builds without naming the platform.** It needed
  `-p:GoTargetOS` and `-p:GoTargetArch`.
  [Details](../KnownIssues.md#a-c-project-that-references-a-local-conversion-can-build-the-standard-library-twice)

## When you update

```shell
dotnet tool update -g go2cs
```

Then convert your program again, with the same command and into the same folder.

- **Save your own changes first, this one time.** A folder that an earlier go2cs wrote has no `go2cs.outputs.lock`, so the first
  conversion with 1.26.12.3 writes over a converted file that you changed by hand, and drops a package that you added to the
  project, as every conversion did until now. From the second one on both are kept.
- **A build can warn `GO2CS3006`** after the update: the folder `.artifacts` still holds copies that 1.26.12.2 made of the converted
  libraries, and they are out of date now. Delete that folder once and build again.
- **A program can have another name.** Where a module's path ends in `/v2`, 1.26.12.2 built `v2.dll`. The program has the name now that
  `go build` gives it, such as `direnv`. Scripts that start it need the new name.
- **A script that reads the exit code** sees 1 now where a conversion is not complete: a package that `go.mod` does not list, or cgo files
  without `-cgo`. It was 0, and the build failed later.
- **C# code that looks up a `go.*` type or member by its name at run time** can miss it in a published program, because unused code is
  removed. `<GoTrimPackages>false</GoTrimPackages>` in the project file keeps the packages whole.
- **`error NU1107`** in a C# project that uses a converted module from NuGet, a `nugetgo.*` package: keep the project's `go.*` packages at 1.26.12.2 until
  that package has a revision for 1.26.12.3, or reference at 1.26.12.3 each `go.*` package that it depends on
  ([Known issues](../KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore)).

Nothing public was removed from the `go.*` packages, so C# code over 1.26.12.1 or 1.26.12.2 keeps building, and a library converted with either
keeps working beside the new packages. If you come from a release before 1.26.12.1, read
[what 1.26.12.1 changed](release-1-26-12-1.md#upgrading-from-an-earlier-release) as well.
