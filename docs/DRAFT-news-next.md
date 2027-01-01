# DRAFT — the go.* release notes after 1.26.12.2

<!-- DRAFT for owner and COORD review, emptied 2026-12-28, after the release of 1.26.12.2. The 150 bullets that stood here had all shipped,
     in 1.26.12.1 or 1.26.12.2; their text is at the tag nuget-1.26.12.2.
     Nothing here is published. The next release's version number and date are set at release. Every bullet opens with
     a status mark: LANDED <sha> is on master; T<n> <branch> is a seat of train n and lands with the train. At release,
     drop the marks, move each bullet to the release's page under docs/news/, give docs/NEWS.md a short lead and
     its highlights (GoCorpusMigration.md, the release ritual, item 1), and empty this page. Each bullet names its source in an
     HTML comment beside it, and says what was wrong, since which release, and what is right now. -->

- SEAT claude/c2-i97-library-default-is-the-host — **On Linux and macOS, a C# project of your own can reference a locally converted
  module with no platform named.** The build stopped with NETSDK1004, or built each standard-library project twice, unless
  you passed `-p:GoTargetOS` and `-p:GoTargetArch`. The local standard library now builds for the machine it is built on
  where nothing is named. If you build `src/core` of a go2cs clone on Linux or macOS and want its Windows flavor, which a
  plain build gave you until now, pass `-p:GoTargetOS=windows`. Convert your modules again with this release to have the
  new behavior. The `go.*` packages from nuget.org are not affected.
  <!-- Issue 140 (COORD 20261227T072503Z). src/core/GoHostTarget.props; moduleConverter.go recurseTargetPlatformLines. -->
- SEAT claude/h-i50-default-goroot — **`-trimpath=false` also records the Go installation, as an untrimmed `go build`
  does.** `runtime.GOROOT()` in such a program returned an empty string without a `GOROOT` variable, and on Windows
  `time.LoadLocation` found no zone. It now returns the installation the program was converted with, and the zone file is
  found there. The default is unchanged: it records no directory of your machine, as `go build -trimpath` does.
  <!-- src/go2cs/defaultGorootStamp.go, src/core/golib/GoDefaultGorootAttribute.cs, runtime/goenvs_impl.cs GoLinkTimeRoot;
       TestOnlyAnUntrimmedConversionRecordsItsGoroot. COORD 20261226T195620Z (issue 93, choice A). -->
- SEAT claude/h-j445-embed-field-box — **Fixed: under Native AOT, decoding JSON could panic for a type defined over a struct
  with an embedded struct.** The usual `UnmarshalJSON` that decodes into `type Alias Event` stopped with "a pointer to the
  field Meta of main.Alias needs an accessor generated at run time" where `Event` embeds `Meta`. The JIT was right.
  1.26.12.2 and earlier have it.
  <!-- go2cs-gen InheritedTypeTemplate (HasFieldReference), TypeGenerator's foreign arm; GenTests DefinedTypeOverEmbedTests;
       row AotDecodeStructValues, groups 18 and 19. Issue 195. -->
- SEAT claude/h-i119-escape-registry — **Fixed: under Native AOT, a decode in a generic function, `reflect.New` and
  json-iterator could panic for a slice, map or array of your own type.** `decode[page](s)` with `var v T` and
  `json.Unmarshal(data, &v)` inside stopped with "holds no compiled code for the types this operation needs". The JIT was
  right. 1.26.12.2 and earlier have it. Left open: a generic function of another package that writes the slice, map or array
  over a type which that package does not export.
  <!-- P6's claude/p6-escape-registry-2 on master: go2cs-gen EscapeRegistryGenerator, GenericCalls, GeneratedSignatures;
       GenTests EscapeRegistryGeneratorTests. The containers of another package's generic function: SEAT
       claude/h-i119-library-escapes. Part of issue 162. -->
- SEAT claude/h-i64-pointer-out-argument — **Fixed: a Go pointer that a Windows call fills with an address.** With `var p *T`
  and `uintptr(unsafe.Pointer(&p))` as the argument, Windows stored the address over a .NET reference: `p` could read as nil,
  and `p.Field` could end the program with an `AccessViolationException`. It is now a pointer to that memory, as in Go. 1.26.12.1
  and earlier have it.
  <!-- converter markSystemCallPointers (syscallKeepAliveAnalysis.go); row WindowsPointerOutArgument,
       TestSyscallPointerArgumentIsItsBox. Issue 107, first part. -->
- SEAT claude/h-i64-foreign-struct-fields — **Fixed: the pointer fields of a structure that a Windows call allocated can be
  read.** With `var p *T` filled by the call, `p.Name` for a `Name *uint16` panicked with `cannot read native memory as`. It
  now reads as in Go, and a store of nil or of an address from outside Go is written. A store that cannot be written panics by
  name. With it `github.com/danieljoos/wincred` reads a stored sign-in without attributes. 1.26.12.1 and earlier have it.
  <!-- converter foreignStructs.go, golib's GoCgoStruct accessors, slice.OverNativeMemory (a list of no elements); row
       WindowsForeignStructFields, TestAStructASystemCallAllocatesIsMarked. Issue 107, second part. A stored entry, on hosted
       Windows: run 52289426553, 2026-12-28. -->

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
- SEAT claude/i9-shared-box-code — **Native AOT programs hold less repeated code.** golib's generic classes held helpers that
  did not depend on their type, and Native AOT compiles a method of a generic class once for each type argument: about 1,600
  copies of each in a program of some size. Each is now in the program once, which takes 12.5 MB out of the README's first
  program on Windows. The other fixes of this release add 11 MB to it, so it stays at the size it has with 1.26.12.2: 270 MB,
  against 271 MB.
  <!-- golib PointerHelpers, FieldRefBox, InterfaceHeaderBox, SliceHelpers, MapHelpers and others, all in namespace go.golib;
       GolibTests GenericSharedCodeTests. win-x64, packages whole: 282,663,936 -> 270,136,320 bytes on C1's union 287be44dd1;
       master with claude/i9-trimmable-packages-merge 271,438,848. J510. -->
- SEAT claude/h-j493-memmove-bool — **Fixed: `runtime.memmove` and `runtime.memclrNoHeapPointers`, pulled by a package with
  `//go:linkname`, covered a quarter of a `[]bool`.** Eight elements moved were two, with no message. In a Native AOT
  program a call over a slice of numbers could stop with "'System.Byte' is missing structure marshalling data".
  1.26.12.1 and 1.26.12.2 have it.
  <!-- runtime/memmove_impl.cs GoSizeOf; GolibTests RuntimeMemmoveTests.ABoolIsOneByte; row RuntimeLinknamePull. J493. -->
- SEAT claude/h-j493-memmove-bool — **Fixed: under Native AOT, a type assertion could still panic for a pointer to a generic
  struct that embeds a pointer to a generic type**, `struct{ *box[T] }`, the form of issue 159 that 1.26.12.2 left open.
  `reflect.New` of `struct{}` could stop there too, and no longer does.
  <!-- go2cs-gen MethodSource.PromotedArms, golib GoTypeOps; GenTests GoMethodSourceTests, GolibTests TrimStage3c2bTests; rows
       AliasReceiverForms, InterfaceWordNumbers. Issue 159. -->
- SEAT claude/h-j448-func-kind-source — **Fixed: under Native AOT, a type assertion panicked for a method of a generic func
  type.** With `type Handler[T any] func(T) string`, `any(h).(interface{ Handle(int) string })` stopped with "cannot close
  method Handle of main.Handler[int]". The JIT was right. 1.26.12.2 and earlier have it. golib gains the public type
  `go.golib.GoFuncMethodSources`, for generated code only.
  <!-- go2cs-gen FuncMethodSourceGenerator, EscapeRegistryGenerator; golib GoFuncMethodSources; GenTests
       FuncMethodSourceTests, GolibTests GenericMethodSourceTests; rows GenericReceiversSameMethod and
       GenericDelegateAdapter. Issue 196. -->
- SEAT claude/h-i120-neighbour-types — **Fixed in part: under Native AOT, a library that builds a slice, array or map type from
  the type of your value could panic.** `reflect.New(reflect.ArrayOf(n, t.Elem()))` over a `[]T`, and `reflect.SliceOf` or
  `reflect.MapOf(key, struct{})` over a `map[K]V`, stopped with "holds no compiled code for the types this operation needs".
  testify, OpenTelemetry, go-cmp and `encoding/json/v2` do this. Other types built at run time are still open.
  <!-- go2cs-gen EscapeRegistryGenerator NeighbourTypes; GenTests TheContainersALibraryBuildsFromATypeAreRegistered; row
       ReflectNeighbourTypes. Part of issue 163. -->
- SEAT claude/c5-no-go-mod-message — **A folder without `go.mod` gets an instruction in place of an error.** `go2cs -recurse` names the
  folder and the two commands that write the file, and says how to run them where no Go is installed. This refusal and three others that
  stop a run before it starts, a folder with no Go files, a newer Go and a `go.mod` that cannot be read, no longer begin with a date
  and "Recursive module conversion failed".
  <!-- src/go2cs/moduleInputRefusal.go; TestModuleInputRefusalsStandAlone. The exit code is 1 as before. -->
- SEAT claude/i9-trimmable-packages-merge — **A published program is smaller, because the `go.*` packages are trimmed too.**
  Until now a publish kept golib and every `go.*` package whole. On `win-x64` the README walkthrough's program is 12%
  smaller as a ReadyToRun publish and 18% smaller as Native AOT. Your own code, your modules and other .NET libraries are
  still kept whole. `GoTrimPackages=false` in the project file keeps the packages whole as before
  ([what a trimmed publish removes](Tuning.md#what-a-trimmed-publish-removes)).
  <!-- src/core/Directory.Build.props, src/core/golib/buildTransitive/go.lib.trim.targets, go2cs-gen TypeGenerator (every
       struct of a package class is registered), golib GoTypeRegistry (List<T>). Upgrade note: .NET code that looks up a go.*
       type or member by name at run time may need the switch. -->
- SEAT claude/c5-no-go-mod-message — **A program that imports a package its `go.mod` does not list no longer converts "in full".**
  `go2cs -recurse` ended with "1/1 packages converted" and exit code 0, and the build then stopped with `CS0246`. The run counts such
  a package as incomplete, ends with exit code 1, and names the package and the cure, `go mod tidy`. The files stay written.
  <!-- src/go2cs/unlistedImports.go; TestUnlistedImportFailsTheRun. A script that took exit code 0 for such a module sees 1 now. -->
- SEAT claude/i9-ilc-container — **A Native AOT publish in a Linux container with a memory limit uses more of that memory.** .NET
  gave the compiler three quarters of the limit, and a publish could end with `Insufficient memory` while memory was free. The
  compiler now gets all but 1.7 GB, at most 90 percent, and compacts its heap; the build says so in one line. Your own `DOTNET_GC…`
  variables win, and `GoNativeCompilerMemory=false` turns it off ([Tuning](Tuning.md#native-aot-compiler-memory)).
  <!-- golib buildTransitive/go.lib.aot.targets; TestNativeCompilerMemoryReachesTheCompiler. Issue 164. -->
- SEAT claude/p1-one-package-load — **Converting a module takes a fifth to a half of the time, and a quarter to two
  thirds of the memory.** `go2cs -recurse` read and type-checked everything a package imports again for each package it converted. It now does
  so once for the module. A program over etcd's server, 342 packages, converts in 4 minutes where it took 20, in 1.3 GB
  where it took 4.9. The files are the same. `GO2CS_RELOAD_PACKAGES=1` goes back to a load for each package.
  <!-- src/go2cs/closureLoad.go; closureLoad_test.go. Measured 2026-12-28 on linux/amd64, four cores beside other work, both ways
       with one converter: client-go 119 packages 84 s and 275 s, Azure resourcegraph 41 packages 29 s and 116 s, raft and
       protobuf 29 packages 13 s and 42 s, gopher-lua 5 packages 5 s and 10 s; every file equal, also with
       -recurse=nuget. -->
- SEAT claude/c5-newcomers-ten — **Fixed: a Go file deleted or renamed stayed in the C# program.** `go2cs -recurse` into the folder of
  an earlier conversion left the old C# file there, and every build took it. A deleted `String` method still wrote its text where Go
  wrote a number, with no error; a renamed file stopped the build with `CS0111`. The conversion now sets such a file aside as
  `<name>.cs.old`, which is not built, and names it. Files of your own in that folder stay as they are.
  <!-- src/go2cs/staleOutputs.go; TestCSharpOfARemovedGoFileIsSetAside. In 1.26.12.2, measured; earlier releases were not tried.
       Converting for two targets (-platforms) into one folder sets the first one's own files aside: the two never built together. -->
- SEAT claude/c5-newcomers-ten — **A program with cgo is told of `-cgo`.** Without the option its cgo files are left out. That was "no
  packages found", or C# that could not build with exit code 0. The run names the files and the option now, and ends with 1.
  <!-- src/go2cs/cgoLeftOut.go; TestCgoProgramWithoutTheOptionNamesIt. -->
- SEAT claude/c5-newcomers-ten — **`go2cs <folder> <output>` says that its output needs `-recurse=nuget` to build** where no converted
  standard library is at hand, in place of a warning on "ImportedTypeAliases blocks".
  <!-- TestConversionWithoutAStandardLibraryNamesRecurseNuget. -->
- SEAT claude/c5-newcomers-ten — **The last line of `go2cs -recurse` is the next step:** `Run it: dotnet run --project <folder>`, or
  `Reference it: <project>` for a library. The program lies some folders deep in the output, and no line named it.
  <!-- src/go2cs/runHint.go; TestRunEndsWithTheCommandThatStartsTheProgram. -->
- SEAT claude/c5-newcomers-ten — **A module that cannot be downloaded is named first,** with the question whether `go mod download` works in
  that folder, and then the go command's own words. A private repository without credentials is the usual case.
  <!-- goModDownloadFailure; TestDownloadFailureAsksForGoModDownload. -->
- SEAT claude/c5-newcomers-ten — **A converted file that you changed by hand is no longer lost at the next conversion.** `go2cs -recurse`
  wrote over it with no word. The changed text is kept beside the
  new file as `<name>.edited`, and the run names it. The new file `go2cs.outputs.lock` in the output folder makes that possible: commit
  it with the C#. An output of 1.26.12.2 or before has none until it is converted again
  ([Convert again after a change](ConvertingAModule.md#convert-again-after-a-change)).
  <!-- src/go2cs/outputsLock.go; TestFileChangedByHandIsKept. -->
- SEAT claude/c5-newcomers-ten — **Fixed: the second conversion into a folder changed the projects of dependencies once more.** go2cs took
  its own copy of a dependency's `LICENSE` for a file of yours, and wrote the project in another form.
  <!-- src/go2cs/licensing.go, isModuleLicenseCopy; TestSecondConversionWritesTheSameBytes. -->
- SEAT claude/c5-own-csharp-file — **Fixed: a C# file of your own in a converted project builds.** A line such as
  `Console.WriteLine("hi")` in it stopped with `GO2CS0006`, a method with `[GeneratedRegex]` with `CS0757`, and a class of yours with a
  name such as `gift_package` with `CS0260`. Your file is ordinary C# now. A text that you pass from it to a Go function still arrives as
  a Go string.
  <!-- Issue 243. src/gen/go2cs-gen/Common.cs, IsUserSourceFile; OwnCSharpFileTests. -->
- SEAT claude/c5-newcomers-ten — **A package that you add to a converted project stays in it.** `go2cs -recurse` wrote the project anew
  without what `dotnet add package` or `dotnet add reference` had put there.
  <!-- src/go2cs/userReferences.go; TestAddedReferenceStaysInItsProject. By go2cs.outputs.lock, so from the second conversion with this release on. -->
- SEAT claude/c5-newcomers-ten — **The output folder has a `.gitignore`** for `.artifacts`, where the build output goes. `git add` took it
  along with the C#. One of your own is left as it is.
  <!-- writeOutputGitIgnore; TestOutputHasAGitIgnore. -->
- SEAT claude/c5-newcomers-ten — **Shorter, clearer messages.** Where no Go is installed, the advice to run `go mod tidy` names the `go`
  command that go2cs brought. A module whose NuGet package is for another go2cs release takes one line, in place of a warning for each
  version of it. The license of a package is asked for when you make the package, not at each conversion.
  <!-- goCommandForUser; nugetMapDecision.builtFor; GoWarnUnspecifiedLicense in the output's Directory.Build.targets. newcomerHour_test.go. -->
- SEAT claude/h-j610-closesocket — **Fixed: on Windows, `net.FileListener` could fail after the program had dialed.** It returned
  "getsockname: An invalid argument was supplied", by chance. Go 1.26 has the same fault, its issue 75282, and later Go cured
  it in this way. 1.26.12.3 and earlier have it.
  <!-- J610. syscall.LoadConnectEx and internal/syscall/windows.loadWSASendRecvMsg close their temporary socket with closesocket;
       TestHandOwnedSocketsAreClosedWithClosesocket. -->
- SEAT claude/h-j683-overlay-behind-a-link — **Fixed: on Linux and macOS, a test comparison of a module behind a symbolic link
  could run Go's side from the wrong files.** Where go2cs converts a package from its portable files in place of its assembly, `-tests`
  has `go test` build the same files. Behind a link it built the assembly's, and nothing said so.
  <!-- J683; Known issues, gos-side-of-a-test-comparison-behind-a-link-runs-the-assembly. src/go2cs/testConversion.go runCommandWithTimeoutEnv sets PWD; TestPortableFilesOfATestClosure, behind a link on
       Linux and macOS. Red and green on linux/amd64, 2027-01-01. -->
