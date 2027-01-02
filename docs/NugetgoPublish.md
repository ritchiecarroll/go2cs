# Publishing a converted Go module to nuget.org

> **STATUS: DRAFT (C2, 2026-10-09). Its four open questions were RULED by COORD on 2026-10-09 and are folded in
> below; the document as a whole is not yet ruled, and nothing is executed from it until it is.**
> Document type: a [runbook](doctrine/ProcessGlossary.md#runbook). It is the procedure for any one module, on any go2cs release, and
> names no release or module. The first wave's values (hashset, uuid, jwt/v5) and its open questions are the instance
> plan [`PLAN-nugetgo-first-wave.md`](PLAN-nugetgo-first-wave.md). The rulings it follows (B1-B8: publisher, IDs,
> versions, ranges, metadata, rehearsal, first wave) are in [`PLAN-nugetgo.md`](PLAN-nugetgo.md), section 8.

The procedure takes one validated Go module to a signed `nugetgo.*` package on nuget.org, a row in the nugetgo
registry, and a sample program that restores the package instead of converting the module. Steps run in order, and a
failed gate stops the run.

**Names used below.**

| Name | Meaning |
|:--|:--|
| `R` | the go.* release the package is built against (its `ClosureVersion`) |
| `T` | the tools tree: the go2cs commit whose converter and nugetgo scripts run every step (section 0.3) |
| `P` | the target platform, `os/arch`, passed as `-platforms` to every conversion of the module and recorded |
| `M`, `V` | the Go module path and its version, for example `example.com/mod` and `v1.2.3` |
| `ID`, `PV` | the package ID and package version, from `Get-NugetgoPackageId` and `Get-NugetgoVersion` (B2, B3) |
| `SRC` | the module's source directory: `go mod download -json M@V`, its `Dir` field |
| `G` | one go2cs binary built from `T`, used for every conversion of this module |

**Who runs what.** A *lane* runs the conversions, the packs and the consumer runs, on a lane box. The *owner* runs
every step that needs an account or a key: creating the conversion repository, signing, both pushes, and the registry
pull request. *COORD* reads each gate's evidence and rules before the owner's irreversible step.

## 0. Preconditions

Stop at the first one that fails.

1. **`R` is published.** nuget.org's flat container lists `R` for `go.lib`, `go.gen` and every `go.*` package the
   module's closure references: `https://api.nuget.org/v3-flatcontainer/go.lib/index.json` and so on. A version
   appears there only after nuget.org's validation, some time after the push.
2. **`R`'s record commit exists.** `release-nuget.ps1` mints the tag `nuget-R` in its Phase 1 and regenerates
   `src/go2cs/corpus-release.txt` in Phase 4, so at the tag that file still names the previous release. The record
   commit (`release: go2cs converted stdlib R`) is the first commit at which it reads `R`.
3. **`T` is `R`'s record commit with every nugetgo pack-guard branch that `R` does not already contain merged onto
   it, never rebased** (COORD ruling, 2026-10-09: master is not `T` when the train after `R` changes golib). When `R`
   contains every guard, `T` is the record commit itself. `src/tools/nugetgo/New-NugetgoToolsTree.ps1` cuts `T` and
   refuses, by name, each of the following:
   - a `corpus-release.txt` at the record commit that does not read `R`;
   - a guard branch that does not merge cleanly;
   - any change to `src/core/golib` or `src/gen` between the record commit and `T`, because `T` must emit `R`'s dialect;
   - a nugetgo suite that fails or does not run (`TestNugetgoSuitesPass` printing SKIP).

   The script never pushes. The pack's own guards prove the rest at pack time: the published closure against `R`'s
   go.lib and go.gen, the host-path scan of the packed bytes, and the proof's input digest.
4. **The host reaches the services.** `proxy.golang.org`, `api.nuget.org`, `apiint.nugettest.org` (when the rehearsal
   takes the test gallery), `nugetgo.net` and `github.com`. The toolchain is the corpus Go (`go version`), with
   `GOTOOLCHAIN=local`, the .NET SDK and pwsh 7.
   Free disk is preflighted as for any battery, counting the probe cache the conversion fills (trap 13).
5. **`ID` is free on nuget.org.** This reads 404, or an index listing only this project's earlier versions (`id` is
   `ID` in lower case):
   ```
   curl -s -o /dev/null -w '%{http_code}' https://api.nuget.org/v3-flatcontainer/<id>/index.json
   ```
   If another account holds `ID`, stop: which ID a displaced conversion takes is not ruled (B5's named gap).
6. **The conversion repository exists and is public (owner).** It is the package's `RepositoryUrl` (B6). For a
   `canonical` row it sits under the same org on the same host as `M` (PLAN section 2); otherwise the row is
   `community`.
7. **The rehearsal route is stated.** A first publish of `ID` names its route before section 2: the test gallery
   (section 3), or the hosted rows from a local folder feed (section 3, *From a local folder feed*), which pushes
   nothing to int.nugettest.org.

## 1. Convert and validate (lane, at `T`)

1. Build `G` once: `go build -o <bin>/go2cs .` in `T`'s `src/go2cs` (`-o <bin>/go2cs.exe` on Windows: an explicit
   `-o` name gets no `.exe` added). Every conversion of this module uses this one
   binary, because the input digest records the converter (trap 3).
2. Convert with the module's tests, into a fresh output root `VR` (the output directory is the SECOND positional):
   `G -recurse -tests -test-action all -platforms P -go2cspath <T>/src -module-disclosures <T>/src/tests/ModuleDisclosures <SRC> <VR>`.
   `-module-disclosures` applies the disclosures committed for `M@V` (COORD ruling 2026-10-13); without it a module
   whose divergences are disclosed there cannot validate. A slow module may need `-test-timeout` above its 2m default:
   state the value used beside the proof.
3. **Gate: the proof.** Step 2 exits 0. A tested package that did not validate makes it exit non-zero, and MODULE.md
   names it under *Packages that did not validate* instead of giving it a row; the pack refuses to ship it.
   Then `VR/validation/M/MODULE.md` exists, every package row carries an
   `Input digest`, and its disclosed and excluded declarations are read. COORD reads MODULE.md: it is what the
   package ships as VALIDATION.md.
   **Do not run step 2 as root** (measured 2026-12-03, cobra v1.10.2 in a root container). Root writes to a
   read-only file, so `TestFailGenFishCompletionFile` gets no error and dereferences it. On the Go side that panic
   ends the test binary, and every test after it reads `Go=""` against the C# side's pass, which looks like a
   comparison defect. On a host where only root is available, drop the override:
   `setpriv --bounding-set -dac_override --inh-caps -dac_override <step 2>`. Read as root: cobra did not validate.
   Read with the override dropped: 405/0, Expect met.
4. Convert the pack's input into another fresh root `PR`:
   `G -recurse=nuget -nuget-map off -stack-append=on -platforms P -go2cspath <T>/src <SRC> <PR>`. For a module with a proof,
   `-stack-append=on` packs the emission step 2 validated: `-tests` turns the stack-append buffer on by default
   and `-recurse=nuget` turns it off, and `GoInputDigest` records the mode, so a pack converted without it fails
   step 5. The go.* standard-library
   packages carry the buffer too. `Invoke-NugetgoRepack.ps1` and `nugetgo-pack.ps1` pass it.
   For a module whose `-LicenseSpdx` names Apache-2.0, add `-provenance`: its section 4(b) asks every modified file
   to carry a notice that it was changed, and the pack refuses a `PR` whose converted files lack go2cs's.
   `Invoke-NugetgoRepack.ps1` adds it from the module's row.
   <!-- 2026-11-24 (P5, train 12): the owner ruled that a published module is packed with the stack-append hint on,
        the emission its proof validated (COORD 2026-11-24 20:07Z, on P3's review of the -stack-append seat). -->
5. **Gate: the binding.** Each library project under `PR/src/M` records a `GoInputDigest` equal to its MODULE.md row.
   The pack checks this again; reading it here catches a wrong binary before a pack runs.

**A module with no Go tests** (COORD ruling 2026-10-12). Step 2
refuses it ("has no package with Go test files"), so there is no `VR` and no MODULE.md: skip steps 2, 3 and 5. Its
proof is behavioral, one row per shipped RID, each run on a host of that RID (section 3, *A module with no Go tests*).
Its sample program is committed at `T` under `src/tests/ModuleBehavior/M@V/`: `main.go`, `go.mod`, `go.sum`, and
`mappings.txt` with the module's row. `Invoke-NugetgoRepack.ps1` takes it from its `nugetgo-modules.psd1` row, whose
`NoGoTests` is the reason the rehearsal states: run `-Packs int1`, write the rows (section 3), then run
`-Packs release -BehaviorProofDir <rows>`. Step 4's `-provenance` applies to it as to any module (mousetrap is
Apache-2.0).

**A dependency that is published at a higher version than the module asks for** (COORD ruling 2026-12-26: zap asks for
multierr v1.10.0, and the package is v1.11.0). The row's `RaisedRequirement` names the dependency and the version.
`Invoke-NugetgoRepack.ps1` then works from a copy of the module in which that one line of `go.mod` is raised: the tests, `PR`
and every platform's flavor in the pack (`-ModuleSource`), which refuses a copy that differs in anything but `go.mod` and
`go.sum`. The package's page and the conversion README say so. Without it the pack refuses: it compares the version each
package was compiled against with the version `-ThirdPartyPackage` names.

Where the raised version asks for a newer Go than the module does, the row's `GoLine` raises the module's `go` line with it. From Go 1.22
on a loop has a new variable in each round, so a row that crosses that version says that somebody has read the module's loops.

**A package that only some systems have** (golang.org/x/sys: `windows` on Windows, `windows/registry` under it). Go has no file of it on the
others. The pack gives it a place there all the same (`NugetgoAbsent.psm1`): the same project with one C# file, which declares the
package's class without a member, as the `go.*` release does it. A `using` of it then compiles everywhere. `VALIDATION.md` names the
packages that the tests' system does not have as built and not tested. A package that differs by system is described for each of them
in `go2cs/source-metadata.txt`, in the sections that the converter reads for its target.

**Options of go2cs for one module.** The row's `Options` go to the tests, the conversion and every system's conversion in the pack, and the
recipe on the module's pages has them (`Options` in its `page.psd1`, which the pack compares). x/sys has
`-inline-arrays=+golang.org/x/sys/...`: without it, reading a socket address panics on Linux. `DependencyOptions` are those of
a module that this one needs: it is converted beside this one, and must be what its package is, or a field would have another type at run
time. The pages do not name them, since a user gets the dependency as a package.

**A package that does not validate** is left out: the row names it in `ExcludePackage` and in `Unvalidated`, and the run must name
exactly those. A command with tests, and a folder that holds tests alone, need no such entry: `VALIDATION.md` says what they are.

**A module whose tests need a server** (COORD ruling 2026-12-26: lib/pq, go-sql-driver/mysql). No server is installed on a
lane's machine. The hosted stage `nugetgo-repack` ([CIMatrix.md](CIMatrix.md)) starts it and runs `Invoke-NugetgoRepack.ps1`
beside it; its artifact holds the kit's parts. The page names the server.

**A count is what a run reads, and a test that fails in Go too is matched.** Where some do, the page says how many, and why
(COORD ruling 2026-12-26: pkg/errors, gorilla/websocket).

## 2. Pack (lane, at `T`)

Two packs from the same two roots: the rehearsal for int.nugettest.org, and the release candidate. Neither is signed
and neither is pushed by this step.

```
pwsh -NoProfile -File <T>/src/tools/nugetgo/nugetgo-pack.ps1 -ModulePath M -GoVersion V -Revision 0 `
  -RecurseRoot PR -ValidationDir VR/validation/M -ClosureVersion R -Feed https://api.nuget.org/v3/index.json `
  -OutDir <out-rehearsal> -Scratch <scratch-rehearsal> -RepositoryUrl <conversion repo> -Upstream <holder> `
  -LicenseSpdx <SPDX expression> -Converter G [-Icon <PNG or JPEG>] [-UpstreamPublishes] [-ExcludePackage <import path>] `
  -RehearsalSuffix int.1
```

The release candidate is the same command with `-Release` in place of `-RehearsalSuffix int.1`, and its own `-OutDir`
and `-Scratch`. For a module with no Go tests, the rehearsal takes `-UnvalidatedReason <text>` in place of
`-ValidationDir`, because its rows are run on the rehearsal package; the release candidate takes
`-BehaviorProofDir <rows>` in place of `-ValidationDir`, after section 3 has written the rows. Its VALIDATION.md is then the behavioral
page, and its Tests badge says there are no Go tests and how many RIDs ran. `-UpstreamPublishes` is given only when the module's author publishes (B6); the pack refuses the switch
for any other org. `-ExcludePackage` names, by import path, a library package of the module that holds the module's
own test fixtures rather than API a consumer imports; the instance plan names any such package. The pack refuses an
exclusion that names no library of the module, and one that a packed package references. An INTERNAL package that
no production code reaches (imported only from `_test.go` files, or by nothing) is left out without being named, and
the pack log lists each one; one with Go tests of its own is packed and logged `kept: validated`.
`-ExcludePackage` stays the tool for a public helper. **A package carries the module's libraries.** A converted
module is most useful as Go code a .NET program calls, not as a stand-in for a command-line tool Go already runs well,
so a module's command-line packages (a `cli` package, a `cmd/...` package) are left out with `-ExcludePackage` by
default, as gojq's `cli` is (owner, 2026-11-07). The rehearsal label
`int.1` is ruled (COORD, 2026-10-09).

**Flavors** (COORD ruling 2026-10-12). The pack adopts the `go.*`
release's per-OS promotion. A `-recurse` conversion emits one GOOS, so the pack converts `M`'s own source once per GOOS
of the release's RID map (windows, linux, darwin) with `-Converter`, which is `G` from section 1. It refuses unless its
conversion of `P`'s GOOS reproduces every packed project's `GoInputDigest`, because the digest records the converter
(trap 3). It builds every flavor and compares the assemblies with the release's material check. If they are equal in
meaning, the package is one neutral assembly set packed from `PR`, exactly as before. If they differ, it takes the
release's RID-specific layout: `lib/<tfm>/` carries the windows flavor and `runtimes/<rid>/lib/<tfm>/` carries each
RID's flavor, with every flavor's `go.*` dependencies. The pack prints which it chose and why. Without `-Converter`,
the pack builds a converter from its own tree. That matches `G` only when `G` was built from the same directory with
the same toolchain.

**Cgo** (COORD's ruling (a), 2026-11-21). A module with a cgo package packs with
`-Cgo -Zig <zig>`, where `<zig>` is the pinned zig of `.github/cgo-toolchain.ps1` (0.17.0), and `PR` converted with
`-recurse=nuget -cgo`. Each flavor converts with `-cgo`, and its `CC` is that zig with the flavor's target
(`x86_64-windows-gnu`, `x86_64-linux-gnu`, `x86_64-macos`, `aarch64-linux-gnu`, `aarch64-macos`). A cgo package's C binding is per
target, so the package is always RID-specific, and differs from the layout above in three ways:
- It carries every RID the release ships: win-x64, linux-x64, osx-x64, linux-arm64 and osx-arm64, each its own
  flavor. NugetgoCgo.psm1 keeps an exclusion map, empty: a RID it names is left out of the pack, its flavors, VALIDATION.md,
  `go2cs/source-metadata.txt` and the guard's message at once.
  <!-- 2026-11-28 (P5, the cgo arm, claude/p5-cgo-osx-arm64): until it, "osx-arm64 is left out by name: the go.*
       packages ship it their darwin/amd64 flavor, so it waits for true darwin/arm64 go.* assets. This amends the cgo
       plan's R3, which refused to pack a cgo package for fewer RIDs than the release ships, for this one exclusion
       only." D6 made the go.* osx-arm64 assets darwin/arm64, and the cgo arm packs osx-arm64 with zig aarch64-macos, so
       R3 holds again unamended. -->
- `lib/<tfm>/` holds the windows flavor's **reference** assemblies, never an implementation. NuGet falls back to
  `lib/` for a RID with no `runtimes/` folder of its own, and a reference assembly refuses to load there, where an
  implementation would bind another target's C.
- `build/<id>.targets`, and the same file under `buildTransitive/` for a consumer that reaches the package through a
  project reference, fails a consumer build with `NUGETGOCGO001` when the build's RID has no `runtimes/<rid>/lib/`
  folder in the package. That RID is `-r`'s, or the .NET SDK's own for a portable build, so a portable build on an
  unpacked host is refused even when it will run elsewhere: build with `-r` and a packed RID. The guard reads the set
  from the package's folders, so osx-arm64 joined by being packed, with no change to the guard. A portable build made
  on a packed host and run on linux-musl takes `runtimes/linux-x64` by .NET's RID fallback, whose C binding is glibc's.
  There the package's `go.lib` refuses those bindings at load, before any C call: its run-time target check.

The read-back also checks R7: each RID's assembly has exactly the public surface of `lib/`'s reference assembly
(ApiCompat, strict mode). **A `-Cgo` pack is pushed only when the `go.lib` it was packed against carries the run-time
target check**, which its `go2cs/source-metadata.txt` records (`a6:`). The published `go.lib` 1.26.12.2 carries it. Before it pushes anything, `src/_nugetpush.ps1`
refuses a `-Cgo` package without that record: one whose `build/<id>.targets` carries `NUGETGOCGO001`, or whose `lib/`
holds a reference assembly beside `runtimes/`. `-Cgo` runs under
PowerShell 7 only.

**What a program converts against a `-Cgo` package with.** The same record tells the converter that the package was converted with cgo
on. A program converted with `-cgo` is served by it. In a run without `-cgo`, Go sees the module's other files, if it has any: a program that
names the package is refused with `GO2CS2001`, by the file that names it, and one that imports it for its registration alone, `_ "..."`, is
served. A package of a substituted module that names such a package counts as one itself, and so on up, because it was compiled over the
cgo files. A package made without `-Cgo` is refused under `-cgo` when its module has other files for cgo.

**The build tags.** `go2cs/source-metadata.txt` also records the tags the module was converted with (`tags: safe,purego,noasm`), read from what the
five conversions said. A program converted with other `-tags` takes the package only where Go builds the module's packages from the same files
under both. Where a file differs, as with `-tags sqlite_fts5` for go-sqlite3, whose tags choose what its SQLite can do, the run converts the module
from its source and says so in a warning. A package without the record is from before it, and has the default tags.
<!-- 2026-12-28 (C2): go2cs up to 1.26.12.2 refuses every published package with such files under -cgo, a -Cgo one too, so go-sqlite3's
     package waits for the release after it (docs/PLAN-nugetgo-sqlite.md; COORD's ruling of 2026-12-28). GoCgoRunTimeTargetCheck was read in
     buildTransitive/go.lib.targets of go.lib 1.26.12.2 from nuget.org. -->

**A local closure** (`-LocalClosure <folder>`; COORD's ruling (1) for the cgo item's hosted proof, 2026-11-22). Before a
published `go.lib` declares A6, a `-Cgo` pack can be made only against `go.*` packages built from the tree. The folder
is a NuGet folder feed that holds them. The switch is accepted only with `-RehearsalSuffix` and `-Cgo`, and it is
refused with `-Release`.
- Every `go.*` package restores from that folder alone, through package source mapping.
- The published-closure check is replaced by one that each restored `go.*` package is `-ClosureVersion` and
  byte-equal to the folder's nupkg (SHA-512).
- `go2cs/source-metadata.txt` records `local-closure:`. `src/_nugetpush.ps1` refuses any package that carries it, and
  so does `Assert-NugetgoPushable.ps1` before a hand push, so a local-closure pack is never pushed.

Every pack also refuses a `GoPositionMap` record whose Go file is an absolute path or a Go build-cache file, and names
the record. It checks each `package_info.cs` before it builds, and each packed assembly after the pack. A packed
record names its file the way `go build -trimpath` does (`<module>@<version>/<file>`). Until the cgo item's increment
1c, the `-cgo` route recorded the build-cache file that cmd/cgo wrote for each `import "C"` source.

The package README is `PR/src/M/nuget/README.md`, in the style of the `go.*` packages (owner, 2026-10-10). The pack
writes it on the first pack (see *Customizing the package page* below). Its generated block holds the description,
whose module path links the Go source at its version, a badge row, and the license line. There is no "PROOF:" in it
or in the description (owner review, 2026-10-10). VALIDATION.md is packed beside it as a file the README links.
`-LicenseSpdx` names the upstream license for that line (for example `MIT` or `BSD-3-Clause`): the caller states it,
and the pack never infers it. A module's `NOTICE` file is packed beside its license, whatever the license is, and the pack
reads the package back and refuses one that lacks either file or carries another text. A module it depends on is
named with `-ThirdPartyPackage <module>=<ID>@<PV>`, and the pack refuses a package of another version than the one the
conversion compiled; only its revision may differ. The icon defaults to the go2cs icon the conversion carries. The README's links into the
conversion repository name the tag `nuget-<PV>` (COORD ruling, 2026-10-10; section 4, step 5); a rehearsal package
names its release's tag, because a rehearsal version is never tagged.

### The form of the pages

The repository's README.md and the package page have one form (owner, 2026-12-27; the texts are lane C5's,
`docs/phase4/package-readmes`). `src/tools/nugetgo/NugetgoPages.psm1` writes both from two sources:

- **What a person writes**, in `src/tools/nugetgo/pages/<conversion repository>/`: `page.psd1` (what the module is, where its Go
  source is, two or three sentences about it, what .NET has for the same work, the differences that are the module's own, the
  thanks), `program.txt` (the example) and `output.txt` (what it printed). The module's help says what each key holds. A missing
  part is refused by name.
- **What the pack knows**: the five badges, the install line, the test counts, the versions with the module's checksum, the recipe
  and the license.

For a new module, write the parts; look for the module's own differences before you write `Limits = @()`. The rest is the tool's:

1. `Invoke-NugetgoRepack.ps1` checks the parts before its long steps, and its rehearsal pack writes `PR/src/M/nuget/README.md`, the
   package page.
2. It takes the example out of that page, runs it with the rehearsal package (`Invoke-NugetgoPageExample.ps1`), and holds the output to the
   one the page shows. The record, `kit/example-run.txt`, holds for this program, this output, this version of the module and this
   go2cs release.
3. The release pack takes that record.
4. `New-NugetgoConversionRepository.ps1` writes `kit/conversion`: the conversion commit of section 4, step 5, with its README.md. It joins
   the release pack's conversions for the five targets (`-Flavors`), so that the repository has every system's C#.

To try a page's example by hand, with a published package or the converted source:

```powershell
./src/tools/nugetgo/Invoke-NugetgoPageExample.ps1 -Page <page> -Id nugetgo.github.com.stretchr.objx -Version 0.5.3
./src/tools/nugetgo/Invoke-NugetgoPageExample.ps1 -Page <page> -Project <PR>/src/<M>/<assembly>.csproj -ClosureVersion <R>
```

An example that the pack's machine cannot run as the page shows it (a database driver's, which prints "connection refused" where there
is no server) is run elsewhere before, with `-Record run.txt`, and `run.txt` lies beside its parts. It counts only while it holds for
the page: a rebuild for another release needs a new one.

**The pack refuses, by name:** a page without one of the badges or sections, or with them out of order; a release with no parts; a
release whose example has no record, or the record of another program, output, version or release; a page that does not say how many
of its matched tests fail in Go too; and, given `-ConversionReadme`, a repository page that is not in the form. `Assert-NugetgoConversionRepository.ps1` holds the repository's page to it
once more before the push. `Test-NugetgoPages.ps1` has a red arm for each badge and each section. A rehearsal of a module that has no parts
still packs, with the page it had.

The pages of packages that nuget.org had before stay as they were, since a published version cannot change: each gets the new
page with its next version.

### Customizing the package page

The package page belongs to the module's author; the pack keeps its facts true (COORD ruling, 2026-10-10).

This is for a module with no parts in `pages/`: a module's author, who writes the page alone. Where there are parts, the pack
writes the whole page from them each time.

- **The README** is `nuget/README.md` in the converted module's directory (`PR/src/M/nuget/README.md`; in a flat
  conversion repository that is `nuget/README.md` at its root). When it is absent, the pack SEEDS it: the package ID
  as the title, the generated block, then the root package's Go synopsis. It prints `SEEDED <path>` and says to commit
  it. From then on the file is the author's: retitle it, rewrite the synopsis, add sections.
- **The generated block** lies between `[//]: # (nugetgo:generated:begin)` and `[//]: # (nugetgo:generated:end)`.
  Every pack rewrites it from what it measured: the callout with the Go-source link and the security caveat, the
  converted-by, Tests, C# Source, Go module and go2cs badges, the license line (which links the Go source and the conversion
  repository at `nuget-<PV>`), the release line (the package is compiled against the go.* release `-ClosureVersion`
  names, and a release that changes a package's public shape takes the package's rebuild), and the artwork line when
  the icon is go2cs's.
  When the file's block is stale, the pack rewrites it in the file and in the packed copy, and prints `REWRITTEN
  with package version <PV>, tag nuget-<PV>`. A rehearsal pack writes its rehearsal version there, so commit the
  file after the RELEASE pack. Nothing outside the block is ever touched.
- **The pack refuses the file, by name,** when there is no fence; when a marker appears twice, an end has no begin,
  a begin has no end, or the end comes first; when a marker is not on its own line between blank lines; and when a
  line names `nugetgo:generated` without being the marker (an HTML comment shows as text on a page that disables
  HTML). It also refuses a link above the block (the first link is the Go source), and today's README arms: no
  "PROOF:", no inline code in a heading, no table over three columns, no link naming `HEAD`. The packed README must
  equal the file byte for byte.
- **The icon** is `nuget/icon.png` beside the README when present: PNG or JPEG, at most 1 MB, nuget.org's limits.
  Otherwise it is the go2cs icon. `-Icon` still names one for a single pack, but it is refused when `nuget/icon.png`
  exists, because there are then two sources.
- Packages published before this (hashset 1.0.0 and revision 2, uuid and jwt in their first wave) keep their
  generated READMEs. A conversion repository gets the file at its next rebuild.

### The conversion repository's README

The conversion repository's root `README.md` is in *The form of the pages* above. A
THIRD-PARTY conversion, one published by the go2cs project and not by the module's maintainers, ENDS it with an offer
to them (owner item, COORD ruling 2026-10-11). The author form (hashset-cs) carries no such section.

```powershell
Import-Module ./src/tools/nugetgo/NugetgoReadme.psm1
New-NugetgoMaintainersSection -ModulePath github.com/golang-jwt/jwt/v5 -Maintainer golang-jwt
```

`-Maintainer` names who maintains the module and defaults to the module path: uuid-cs names
`github.com/google/uuid`, jwt-cs names the org, `golang-jwt`. Paste the section at the end of the README.
`nugetgo-pack.ps1 -ConversionReadme <path to the root README.md>` checks it (`Test-NugetgoConversionReadme`): a
third-party README that does not end with the section for the module is refused by name, and so is an author README
that carries one. `-ConversionReadme` is OPTIONAL: `Assert-NugetgoConversionRepository.ps1` reads the page that is pushed.

**Gate: both packs exit 0.** The pack itself refuses, by name: a host path in any packed file, a restored `go.*`
closure that is not the published `R`, a proof whose input digest is not the packed project's, any read-back
mismatch of identity, description, copyright, ranges or self-description, a README with inline code in a heading, a
table wider than three columns or a link naming `HEAD`, a README whose generated block is missing or malformed or has
a link above it, a package with no icon, `-Icon` given beside a `nuget/icon.png`, and, when `-ConversionReadme` is
given, a conversion README that does not fit the description's form, and (flavors) a flavor conversion that does
not reproduce `PR`'s digests, a flavor that does not build, a third-party require that differs by GOOS (the cobra
increment unions them; COORD ruling 2026-10-12), a neutral package carrying `runtimes/`, and a RID-specific package
whose `lib/` or `runtimes/<rid>/` is not the measured flavor, or whose two Mac folders differ. (Behavioral proof)
`-BehaviorProofDir` beside `-ValidationDir` or `-UnvalidatedReason`, or for a module with Go tests; and a missing row
for a shipped RID, a row whose outputs differ, a row recorded on another RID or GOOS than its file's, and a row whose
assembly is not the bytes the package carries for its RID.

### A whole wave

`Invoke-NugetgoWave.ps1` does sections 1 and 2 for many modules with one command, after the release's tool and its go.* packages are public:

```
pwsh -File <T>/src/tools/nugetgo/Invoke-NugetgoWave.ps1 -Modules all -T <T> -Release <R> -Converter <the published go2cs> \
  -Closure <a folder with every go.* package of R> -Work <W>
```

It takes the modules in the order of their needs, and each gets the revision after those that nuget.org lists. For each it validates, packs
the rehearsal and the release candidate, builds the conversion repository's C# and compares it with the package, and then does what a user
does: it converts the program of `src/tests/ModuleBehavior/M@V/` against the package, with no option, builds and runs it, and compares
the output with `go run`'s. A module that is red stops itself and the ones that need it, and no other. The table at the end names each one.

- **Call it again** after a fault is cured. A step that is done, and whose input is the same, is not repeated. A validation is kept over a
  change of the pack's scripts: it depends on `src/core`, `src/gen`, `src/go2cs`, `src/tests/ModuleDisclosures`, the converter and the module's
  row, and on nothing else of `T`.
- **Tests that measure time** (cron, golang-lru) need the machine alone. Name them in a call of their own, with nothing else running.
- **Disk:** a module of 50 packages builds 3 GB for its tests. They go when the module is done.
- It commits, signs and publishes nothing. `<W>/pack/<name>/kit` is the kit, and `<W>/log` has every step's output.

## 3. Rehearse on int.nugettest.org (B7)

The rehearsal runs on the test gallery, or from a local folder feed (*From a local folder feed* below); precondition
7 states which.

1. **Owner:** push the REHEARSAL package, unsigned, to the test gallery with that gallery's own API key. The
   release candidate never goes there.
   ```
   pwsh -NoProfile -File src/tools/nugetgo/Assert-NugetgoPushable.ps1 <out-rehearsal>/<ID>.<PV>-int.1.nupkg
   dotnet nuget push <out-rehearsal>/<ID>.<PV>-int.1.nupkg --source https://apiint.nugettest.org/v3/index.json
   ```
   `Assert-NugetgoPushable.ps1` refuses, by name, a package packed against a local `go.*` closure and a `-Cgo` pack
   whose `go.lib` floor lacks the run-time target check: the refusals `src/_nugetpush.ps1` makes on the `go.*` push,
   which a hand push never passes through. `Test-SheetPaste.ps1` refuses a sheet whose push has no such line before it
   in the same block.
2. **Lane:** wait until int's flat container lists `PV-int.1`.
3. **Lane:** convert the module's sample program (named in the instance plan). The registry has no row yet, so a
   local mappings file carries the row, and the feed flag points selection at the test gallery:
   ```
   G -recurse=nuget -nuget-map <mappings.txt> -nuget-map-only \
     -nuget-map-feed https://apiint.nugettest.org/v3/index.json -go2cspath <T>/src <app> <AR>
   ```
4. **Gate: the consumer half.** The provenance report reads `1 referenced as packages`, with
   `PackageReference <ID> [PV-int.1]`. `go2cs.nuget.lock` pins `PV-int.1` and records the mapping source relative to
   `AR`. No directory for `M` exists under `AR/src` or `AR/pkg`: the module was not converted locally.
5. **Gate: the program.** Restore and run with a private `NUGET_PACKAGES` and a nuget.config that maps `nugetgo.*`
   to the test gallery and everything else to nuget.org (`packageSourceMapping`). `dotnet run` prints exactly what
   `go run` prints, byte for byte. A script that waits on `dotnet run` or `dotnet build` as a process passes
   `-p:UseSharedCompilation=false` (trap 9).
6. Record the readings (date, host nickname, `T`, both digests, the two outputs) in the instance's record.

### The hosted rows

For a module with no Go tests these rows are its proof. For a module WITH Go tests (COORD ruling 2026-10-12)
they are an additional row set beside the test proof, never in its
place: they replace steps 3 to 5 above, which then need no owner's machine, and the release candidate takes
`-BehaviorProofDir <rows>` beside `-ValidationDir`. Its VALIDATION.md gains a "Sample behavior" section under the test
comparison, and its README a Sample behavior badge after the Tests badge. A tested module packed without rows is
published exactly as before. The module's sample program and mappings row are committed at `T` under
`src/tests/ModuleBehavior/M@V/`.

After step 2, every shipped RID's row is written on a hosted runner of its own OS. No row is inferred from another.

1. **Lane:** dispatch the OS matrix's `nugetgo-behavior` stage on `T`'s branch, from the Actions page or as:
   ```
   gh workflow run os-matrix.yml --ref <T's branch> -f stage=nugetgo-behavior \
     -f nugetgo_module=M@V -f nugetgo_package=PV-int.1
   ```
   The feed defaults to int.nugettest.org (*From a local folder feed* below names another). Each of the four legs
   (windows-latest, ubuntu-latest, macos-15, macos-15-intel) runs the sample with `go run`, converts it against
   `PV-int.1`, builds it with `-r <rid>` and runs it with dotnet (`Invoke-NugetgoBehaviorRow.ps1`), which is steps 3
   to 5 above on that OS.
2. **Lane:** fetch the rows through the annotations API, which a restricted-egress lane can reach:
   `pwsh -File <T>/src/tools/nugetgo/Get-NugetgoBehaviorRows.ps1 -RunId <run> -OutDir <rows>`.
3. **Gate: four rows.** Each reads `outputs-equal: true`, its `runtime-rid` is its file's RID, its `goos` is that
   RID's GOOS, its `host` names the runner label and image version, and its `assembly` lists every assembly the
   package carries for that RID, one `<file> sha256-<hex>` per Go package. The release candidate's pack (section 2)
   binds each row's `assembly` to the bytes it packs for that RID, so a release whose bytes differ from the rehearsal's
   is refused there.

### From a local folder feed

The hosted rows can read the rehearsal package from a folder of this repository instead of the test gallery. Steps 1
and 2 of the rehearsal are then skipped: nothing is pushed to int.nugettest.org.

1. **Lane:** commit the rehearsal nupkg in a folder of its own to a ref of this repository that holds only the kit (an
   orphan branch), and take the nupkg's SHA-256.
2. **Lane:** dispatch as in *The hosted rows*, step 1, naming the folder and pinning the nupkg:
   ```
   gh workflow run os-matrix.yml --ref <T's branch> -f stage=nugetgo-behavior \
     -f nugetgo_module=M@V -f nugetgo_package=PV-int.1 \
     -f nugetgo_feed=git:<REF>:<FOLDER> -f nugetgo_feed_sha256=<SHA-256>
   ```
   The plan resolves `REF` to one commit, so all four legs read the same bytes. Each leg extracts the folder, refuses
   it unless it holds exactly one nupkg of version `PV-int.1` and that nupkg has the pinned SHA-256, and passes it to
   the row as a local feed. The go.* closure still restores from nuget.org. [CIMatrix.md](CIMatrix.md) lists both
   inputs.
3. Steps 2 and 3 of *The hosted rows* follow unchanged.

This route does not rehearse a push to a gallery or a restore from a NuGet v3 service: section 4's push is the first
time a gallery validates the package.
<!-- 2026-10-26, owner ruling relayed by COORD: the int.nugettest.org push for mousetrap 1.1.0-int.1 was skipped, in the
     owner's words "I am OK with skipping that step". Its four hosted rows ran from a folder feed instead: the kit ref
     claude/c2-nugetgo-wave3-mousetrap-int1 at 477b042ae5, folder nupkg/int.1, os-matrix run 40411532955, 4 of 4 PASS
     (batch 51, 3eea809d44, which added the git:REF:FOLDER feed and its SHA-256 pin). -->

## 4. Publish to nuget.org (owner; irreversible)

COORD rules sections 1-3 green before this step. The owner works this step from a sheet, and the sheet passes
`src/tools/nugetgo/Test-SheetPaste.ps1` before it is handed over (Traps, 11).

1. **Sign** the release candidate with the certificate registered to B1's account, as `release-nuget.ps1` Phase 2
   does: `dotnet nuget sign` with the card. nuget.org rejects an unsigned package from that account.
2. **Verify:** `dotnet nuget verify --all <ID>.<PV>.nupkg`.
3. **Push:** `pwsh -NoProfile -File src/tools/nugetgo/Assert-NugetgoPushable.ps1 <ID>.<PV>.nupkg`, then
   `dotnet nuget push <ID>.<PV>.nupkg --source https://api.nuget.org/v3/index.json`. A published version can be
   unlisted but never deleted.
4. **Lane:** wait until the flat container and the registration list `PV`. The registry's checks read both.
5. **COORD, BEFORE step 1:** push the conversion source to the conversion repository, and mint the signed tag
   `nuget-<PV>` on that commit (the stdlib release's order: the tag exists before the package is signed). The owner
   sheet's first gate checks that the tag exists and resolves anonymously. The commit holds:
   - the contents of `PR/src/M`, including the `Directory.Build.targets` the pack writes there when the upstream
     holder is not The go2cs Authors, and `nuget/README.md` (and `nuget/icon.png`, when present) as the release pack
     left them;
   - `PR`'s root `Directory.Build.props` and `Directory.Build.targets`. Without the root `Directory.Build.props` the
     project does not restore (NU1015), because `GoStdLibVersion` is set there;
   - the module's LICENSE verbatim (B6) and its `NOTICE` where it has one (Apache-2.0 section 4(d); COORD ruling
     2026-12-26), both as the package carries them, a README (for a third-party conversion, ending with the maintainers section:
     section 2, "The conversion repository's README"), and a `.gitignore` for the build output (`.artifacts/`);
   - the packed VALIDATION.md and its per-package proof pages, byte for byte as the package carries them;
   - when a packed project references another converted module (a `ProjectReference` into `PR/pkg/`), the referenced
     projects under `PR/pkg/`, at their own paths. The package declares that module as a NuGet dependency; the
     repository carries its source so the repository builds as-is.

   The license file and VALIDATION.md sit at the repository ROOT in either layout below. The package README links
   `<RepositoryUrl>/tree/nuget-<PV>`, `<RepositoryUrl>/blob/nuget-<PV>/VALIDATION.md` and
   `<RepositoryUrl>/blob/nuget-<PV>/<license file>`: a tag, never `HEAD`, so an older version's page keeps its own proof
   after a rebuild's commit replaces those files (COORD ruling, 2026-10-10). A rebuild whose C# source is unchanged still
   gets a commit and its own tag when a file the README links changes, and a tag on the unchanged commit otherwise.

   **The layout (COORD ruling, 2026-10-09).** When the pack wrote no module `Directory.Build.targets` (the upstream
   holder is The go2cs Authors), the repository is FLAT: everything above sits at its root (hashset). When the pack
   wrote one (a third-party holder), the repository is NESTED: the root `Directory.Build.props` and
   `Directory.Build.targets` sit at the repository root and the contents of `PR/src/M` one directory below it. The
   reason is that the module file imports the nearest `Directory.Build.targets` above its own directory
   (`GetPathOfFileAbove` from its parent directory), so in a flat repository it would find none inside the repository, and the root file it
   must import would collide with it by name. Measured on uuid (2026-10-09, a local pack with a placeholder
   repository URL, never shipped): both layouts build, and both dlls carry the packed dll's version and copyright
   attributes. Only the nested one imports the root file. In the flat one `NugetgoParentBuildTargets` is empty, and
   the generated-files path falls back to a `Generated` folder in the module's own directory instead of `.artifacts`.
   A flat repository for such a module therefore builds, but silently differs from `PR`.

   **A module that references another converted module (COORD ruling, 2026-10-26).** Its projects' references climb
   to `PR`'s root (`../../../../pkg/<module>/...` from `src/M`), so the repository MIRRORS `PR`: the root build files
   at its root, the contents of `PR/src/M` at `src/M`, and the referenced `PR/pkg` projects at their own paths. Measured
   on cobra (2026-10-27, linux/amd64): the mirrored copy builds, and its dll carries the packed linux-x64 dll's
   version, copyright and company attributes; the nested layout with `pkg/` at the root does not (MSB9008: the
   referenced pflag project does not exist). Only the projects the PACKED packages reference are carried. An unpacked
   package that references more (cobra/doc: go-md2man, blackfriday, yaml.v3) does not build from the repository, and the
   README says so.

   **A module whose C# differs by system (owner's find, 2026-12-29; COORD's J614).** Until then the repository held `PR`'s one target,
   and mousetrap-cs had no `trap_windows.cs`: a build of it on Windows compiled the wrong file with no message, while the package was
   right. The repository now holds the C# of all five targets, in the layout of the converted standard library: a file that is the same
   everywhere at its place, any other in `windows/`, `linux/` or `darwin/` beside it, or, where the processors differ too, in
   `linux-arm64/` and so on. The project names its files one by one in the order of their names, because that is the order in which
   Go runs a package's `init` functions and C# its module initializers. The root `Directory.Build.props` takes the machine's own system
   unless `-p:GoTargetOS=` and `-p:GoTargetArch=` name another. What differs is read from the C#, not from Go's file lists:
   `runtime.GOOS` and `runtime.GOARCH` are constants, so go-sql-driver/mysql's one `const.go` is a different `const.cs` for each target. Five of
   the 25 modules differ (mousetrap, cobra, lib/pq, mysql, and gojq's `cli`); the others' repositories are as before.

   Before pushing, run `src/tools/nugetgo/Assert-NugetgoRepositorySource.ps1 <ID>.<PV>.nupkg <folder> -Build`. It refuses a folder that
   lacks the C# of a Go file for one of the targets, or whose projects do not build the package's assemblies for each of them.
   And run `src/tools/nugetgo/Assert-NugetgoConversionRepository.ps1 <ID>.<PV>.nupkg <folder>`, which refuses a
   folder without a license or NOTICE file of the package, and build a fresh copy with
   `dotnet build -c Release -p:GoStdLibVersion=R`. For hashset (2026-10-09)
   the dll it built carried the same version and copyright attributes as the packed one, which is what lets a rebuild
   from the repository reproduce the package's assembly attributes.

   **The links, last of all (COORD, 2026-12-28).** When the tags stand and before the owner starts the sheet, open every link of
   every page once, from a machine with the open internet and without credentials:
   ```
   pwsh -NoProfile -File src/tools/nugetgo/Invoke-NugetgoLinkCheck.ps1 -Ref 'origin/claude/<the wave's kit refs>-*'
   ```
   It reads the pages of `conversion/` and the README inside each release package, names each dead link with its pages, and
   exits 1 when there is one. A file that a page names on `master`, such as a disclosure file, has to be there by then: a published
   page cannot be corrected.

## 5. The registry row (owner, through the nugetgo repository's CI)

A module whose row exists needs no new row for a rebuild or a later version: the row names the package ID, not a
version, and the `ci` workflow's checks 2 to 4 run only on rows a pull request adds or changes. Step 1 still applies,
so that the next row checked against `R` passes check 4(b).

1. If `R` is not listed in the nugetgo repository's `cmd/sitegen/go2cs-releases.txt`, a maintainer adds it in its
   own pull request first. The row's pull request must change only `v1/mappings.txt` to be eligible for the
   `auto-merge-eligible` label, and check 4(b) refuses a package built against an unlisted release.
2. Open the row's pull request: one line in `v1/mappings.txt`, in sorted order, six TAB-separated fields (module path,
   `ID`, the claimed status, the conversion repository's https URL, the date, a contact), with the pull request
   template's checklist filled in. The pull request states `P`, which check 4(c) converts for.
3. **Gate: the CI.** The `ci` workflow runs lint, then checks 2 to 4(b) on the row (existence, provenance, the
   self-description's module and release), then the label job. A `canonical` row that passes every check gets
   `auto-merge-eligible`; a `community` row never does, and waits for review.
4. **Check 4(c), by a maintainer** (the procedure ACCEPTED by COORD on 2026-10-09, and stated in the nugetgo
   repository's CONTRIBUTING). The self-description's sections are the packed packages' surface records
   (`GoTypeAlias`, `GoImplement`, `GoRefPrimary`, `GoSStringTwin`), so a fresh conversion must reproduce them exactly:
   1. Extract `go2cs/source-metadata.txt` from the package version checks 2 to 4 read, and read its `module`,
      `module-version`, `go2cs-release`, `require` and `package` lines.
   2. Install the published go2cs of that release, `dotnet tool install go2cs --version <go2cs-release> --tool-path <dir>`. One built at
      the tag refuses `-recurse=nuget`, which is the released tool's. A module with no `go.mod` (`github.com/pkg/errors`) gets the one line the Go module
      proxy serves for it.
   3. Convert `<module>@<module-version>` into an empty root `FR` with the `P` the pull request states:
      `go2cs -recurse=nuget -platforms P -go2cspath <go2cs>/src <SRC> <FR>`.
   4. In `src/go2cs` at the tag `nuget-<go2cs-release>`, regenerate the self-description: `go run ./internal/gensourcemeta -src <FR>/src -module <module>
      -module-version <module-version> -go2cs-release <go2cs-release> -out fresh.txt`, with one
      `-package <import path>=<assembly>` per `package` line and one `-require <module>@<version>=<nuget-id>` per
      `require` line.
   5. The check passes when `fresh.txt` equals the package's `go2cs/source-metadata.txt` byte for byte. A difference
      fails the row; attach the diff to the pull request.
5. A maintainer merges. The Pages workflow republishes the site; wait until `https://nugetgo.net/v1/mappings.txt`
   serves the row.

## 6. The sample-program demo (lane)

PLAN section 6, step 5: the launch demo and the standing integration test.

1. From a clean clone at `T`, with a fresh go2cs cache (`XDG_CACHE_HOME`, or `%LOCALAPPDATA%` on Windows), a private
   `NUGET_PACKAGES` and NO `-nuget-map` flag, so the default registry answers:
   `G -recurse=nuget -go2cspath <T>/src <app> <DR>`.
2. **Gate.** The provenance report lists `M` with its status and the registry URL as its source, and
   `PackageReference <ID> [PV]`. `go2cs.nuget.lock` records the registry URL and the content hash of the package
   downloaded from nuget.org. Nothing for `M` is converted locally.
3. **Gate.** `dotnet run` prints exactly what `go run` prints.
4. Record the run as for section 3.

## Traps

1. **The release tag is not the release record.** A converter built at `nuget-R` has the previous release in
   `corpus-release.txt` and refuses the package's self-description as another corpus release. Build `T` at or after
   the record commit.
2. **A tree whose golib moved past `R` cannot pack against `R`.** Its emission calls golib API the published
   `go.lib` lacks, so the compile against the published `go.gen` fails (the 2026-10-09 hashset rehearsal, arm 2A). The published-closure guard refuses an unpublished `go.lib` or `go.gen`
   by name before compiling; the diff gate in 0.3 catches the move before any conversion.
   <!-- 2026-10-26: re-read at a6214f0c5d: the branch this record was on no longer exists; the rehearsal record is commit 68d03fc541, which no branch at origin holds. -->
3. **One binary per module.** `GoInputDigest` includes the converter revision, so a rebuild of `G` between 1.2 and
   1.4 makes the pack refuse the proof. Rebuild, then redo both conversions.
4. **Comments do not enter the digest** (COORD ruling, 2026-10-09). `-tests` always converts with comments and the
   pack's root need not, so the two emissions differ in line layout while their digests agree.
5. **A rehearsal version is never published to nuget.org.** go2cs admits a `-RehearsalSuffix` version only from a
   configured `-nuget-map-feed`. The suffix also keeps test-gallery bytes out of every NuGet cache under the release
   version.
6. **Signing on the test gallery is not measured.** Whether int.nugettest.org accepts a package signed with a
   certificate registered only on nuget.org has not been tried; section 3 pushes the rehearsal unsigned.
7. **Frames of a packed module print the `-trimpath` form** (`module@version/file.go`; owner approval, 2026-10-09).
   Until a go.* release carries the runtime half of the host-path change, a process with `GO2CS_DEFAULT_GOROOT` set
   prints that form under the GOROOT's `src` directory instead.
8. **A cloud host may not reach the test gallery or nugetgo.net.** On 2026-10-09 the cloud container's proxy refused
   both, so sections 3 and 6 run on a lane box.
9. **A build leaves the Roslyn compiler server running, and a Windows wait counts it.** On Windows,
   `Start-Process -Wait` waits for every process the command starts, and the compiler server a build starts stays
   alive for minutes: the owner's hashset run of 3.5 on the i7 (2026-10-09) waited about 10 minutes.
   `-p:UseSharedCompilation=false` keeps the build from starting it. Measured on linux: without the flag one
   server is left running after `dotnet run`, with it none, and the output is the same. Linux does not reproduce
   the wait itself, because there `Start-Process -Wait` waits for the process alone.
10. **The owner's sheets start PowerShell 7 first.** The i7's default shell is Windows PowerShell 5.1, and
    PowerShell 7 is installed there as a .NET global tool, which no longer starts once a sheet's environment block
    has put .NET 10 first on `PATH`. So a sheet opens with `& "$env:USERPROFILE\.dotnet\tools\pwsh.exe"`, a check
    that `$PSVersionTable.PSVersion` reads 7.x, and `Set-Location` to the go2cs clone, before its environment
    block. It also says to stop at the first red line: a `throw` stops only its own statement, and pasted lines
    after it keep running. The `pwsh.exe` step runs in a NEW window: a window that ran the release block or an
    earlier sheet keeps `DOTNET_ROOT` and `PATH` pointed at .NET 10, and this `pwsh` needs .NET 8, so it does not start
    there.
    <!-- 2026-10-27: on the S1 sheet of the 1.26.10.1 rebuild wave, the owner's block 0 FIX (run pwsh.exe in THIS
         window) failed in a window that still held the release block's DOTNET_ROOT and PATH; a fresh window ran it. -->
11. **A sheet that parses can still break when pasted.** An interactive pwsh runs each line as soon as it completes a
    statement, so an `if` closed with `}` and an `else {` on the next line runs the `if` alone and then fails on
    "The term 'else' is not recognized". Before a sheet goes to the owner, run
    `pwsh -NoProfile -File src/tools/nugetgo/Test-SheetPaste.ps1 <sheet.md> [<sheet.md> ...]` from the go2cs clone.
    It feeds every PowerShell block to the parser line by line, the way the paste arrives. It also refuses a line that
    starts with `else`, `elseif`, `catch` or `finally` at any depth, and a block that ends inside an unfinished
    statement. Its exit code is the number of findings, each named by file, line and block. With no argument, it runs
    its own suite over `testdata/sheet-paste`, which `go test ./...` runs too.
    <!-- 2026-10-10: COORD found the top-level else in block 3 of the hashset revision-2 sheet, live. The check rode
         each kit and sheet ref from then (pflag, mousetrap, the 1.26.10.1 wave's S1 and S2 sheets) and landed under
         src/tools/nugetgo as seat #39 (2026-10-28). Those copies bound -Path as a plain [string[]], so under pwsh -File
         `-Path a.md b.md` checked a.md alone; measured on the S1 and S2 sheets: "1 file(s), 6 submission(s)" against
         "2 file(s), 12 submission(s)" for the two positionally. -->
12. **A module test can write into its own module directory.** cobra's `TestDeadcodeElimination` writes
    `test_deadcode/` beside its source, and `go mod download` leaves the module directory read-only. A run without
    root's file capabilities, which cobra's permission tests need, then fails it on the Go side (Go "fail", C#
    "pass"). Give such a run a private module cache (`GOMODCACHE`) made writable with `chmod -R u+w`; it is an
    environment fact, not a disclosure.
    <!-- 2026-11-05: the go.* 1.26.10.2 wave's cobra rev 1, first run: "could not write test program: open
         test_deadcode/test_deadcode_elimination.go: no such file or directory". With the cache chmod u+w it read
         405 + 0, the reading the 1.26.10.1 wave had banked; COORD ruled it accepted (2026-11-05). -->

13. **The conversion fills its probe cache.** For each package with an `append` the converter may lower, it
    compiles the package once per corpus target (four) with `go build -trimpath -gcflags=-m ...`, and under `-tests`
    once more per target with `go test -c`, to read the compiler's escape decisions (`src/go2cs/stackAppendHints.go`).
    It does so when `-stack-append` resolves on, which it does by default under `-tests`; a plain or `-recurse`
    conversion runs none of these builds unless it passes `-stack-append=on`, which the pack's conversions do
    (section 1, step 4).
    Those builds go into the probe cache, not `GOCACHE`: `-probe-cache <dir>`, else `GO2CS_PROBE_CACHE`, else
    `go2cs/probe-cache` under the user cache directory ([Known issues](KnownIssues.md#a-conversion-keeps-a-go-build-cache-of-its-own)).
    Each target caches its own dependency closure there, and Go removes an entry only after five days unused, so
    the growth stays after the run. A large module can fill a cloud box's disk mid-run. Before step 1.2 on a large
    module, give the run a probe cache on a volume with room (`-probe-cache` or `GO2CS_PROBE_CACHE`), count it in
    the disk preflight, and delete it after the run's results are recorded if the space is needed; the next
    conversion rebuilds what it needs. Measured on linux/amd64: one package of the TypeScript module, from an empty
    cache, added 322 MB for its `go build` and 1,152 MB more for its `go test -c` on one target; each further
    package added 0 to 76 MB per target.
    <!-- 2026-11-21 (P1, F3; COORD 2026-11-20 08:55Z asked for a BOARD row and a runbook line): the readings and the
         three runs behind them are in the BOARD row of 2026-11-21, "the converter's escape harvest fills the Go
         build cache". Go 1.26.11, GOTOOLCHAIN=local, CGO_ENABLED=0, the harvest's own command line. -->
