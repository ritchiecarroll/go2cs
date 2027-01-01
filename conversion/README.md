# sys-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-184_matched_%2F_3_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/sys-cs/blob/nuget-0.51.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.51.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/sys-cs/tree/nuget-0.51.0)
[![Go module](https://img.shields.io/badge/Go_module-@v0.51.0-00ADD8?logo=go)](https://pkg.go.dev/golang.org/x/sys@v0.51.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[golang.org/x/sys](https://github.com/golang/sys), the Go project's package for calls to the operating system,
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.golang.org.x.sys](https://www.nuget.org/packages/nugetgo.golang.org.x.sys).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The Go
Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has P/Invoke, and CsWin32 for the Windows
API.

## Install

```
dotnet add package nugetgo.golang.org.x.sys
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using unix = go.golang.org.x.sys.unix_package;

// A pipe, on Linux or macOS. For Windows the module has golang.org/x/sys/windows.
var ends = new nint[2].slice();
var err = unix.Pipe(ends);
if (err != null) throw new Exception(err.Error());

unix.Write(ends[1], (slice<byte>)(@string)"hello");

var buffer = new byte[16].slice();
var (count, problem) = unix.Read(ends[0], buffer);
if (problem != null) throw new Exception(problem.Error());
Console.WriteLine($"{count} bytes: {(@string)buffer[..(int)count]}");
```

It prints (run on linux-x64 on 2027-01-01, with this package):

```text
5 bytes: hello
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2027-01-01,
with go2cs 1.26.12.3: **184 matched, 3 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

The tests ran on Linux. Those of `windows` and the packages under it did not run: Go has no file of them there.

2 of the 3 disclosed tests count allocated objects. The third reads a local array through an unsafe pointer.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `golang.org/x/sys` v0.51.0 |
| Checksum | `h1:GiQbI5SIsPK6ijvHbEJTccHfVpu1NeUOzk2I0ojkU/s=` |
| NuGet package | 0.51.0, from the tag [nuget-0.51.0](https://github.com/ritchiecarroll/sys-cs/tree/nuget-0.51.0) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `0.51.0.N`, where N counts up from 1. The package holds
9 assemblies, one for each package of the module: `golang.org.x.sys.cpu`, `golang.org.x.sys.execabs`,
`golang.org.x.sys.unix`, `golang.org.x.sys.windows`, `golang.org.x.sys.windows.registry`,
`golang.org.x.sys.windows.svc`, `golang.org.x.sys.windows.svc.debug`, `golang.org.x.sys.windows.svc.eventlog`,
`golang.org.x.sys.windows.svc.mgr`. Its builds differ by platform, so `lib/net10.0/` carries the Windows one and
`runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64).

## Differences and limits

- `windows` and the packages under it have content on Windows alone, and `unix` on Linux and macOS. On the other
  systems the package is there and empty, so that `using` compiles; naming something of it does not.
- Two pointers to one field inside an array of a struct can be unequal, where they are equal in Go. Compare the
  values, or the indexes.
- A local array read as one number through an unsafe pointer, `*(*uint64)(unsafe.Pointer(&buffer))`, stops with a
  message. One test of the timer descriptors does so, and it is disclosed.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.3. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need the .NET 10 SDK and git. The tool brings the Go it works with.

```
dotnet tool install -g go2cs --version 1.26.12.3
git clone --branch v0.51.0 https://github.com/golang/sys
cd sys
go2cs -recurse=nuget -inline-arrays=+golang.org/x/sys/... . ../sys-converted
```

The C# projects are then under `src/golang.org/x/sys` in the output folder, one in the folder of each Go package, and
`dotnet build` builds each. It can differ from this repository in small things, such as the first lines of each file,
which name the version of the module.

## What is here

| Path | What it is |
|:--|:--|
| `sys/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `windows/`, `linux/`, `darwin/` in a package's folder | the C# files that differ by system. A name such as `linux-arm64/` has the files of one processor. The project compiles the common files and those of the system it is built for |
| `sys/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `sys/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (BSD-3-Clause) |
| `VALIDATION.md`, `cpu.md`, `execabs.md`, `unix.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `sys/Directory.Build.targets` imports the nearest
`Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd sys
dotnet build cpu/golang.org.x.sys.cpu.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

The build takes the files of the system it runs on. For another system, add for example `-p:GoTargetOS=linux
-p:GoTargetArch=arm64`. The systems are `windows`, `linux` and `darwin`, which is macOS; the processors are `amd64`
and `arm64`, and `windows` has `amd64` alone.

### How it was made

Converted with `go2cs -recurse=nuget`, once for each target (`windows/amd64`, `linux/amd64`, `darwin/amd64`,
`linux/arm64`, `darwin/arm64`), and joined into one tree, at go2cs commit `cf3e8194e1`, against the `go.*` packages of
release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared at
the same commit: `golang.org/x/sys/cpu` 16 matched, 0 disclosed; `golang.org/x/sys/execabs` 4 matched, 0 disclosed;
`golang.org/x/sys/unix` 164 matched, 3 disclosed. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (BSD-3-Clause).

The library is the work of The Go Authors: [golang.org/x/sys](https://github.com/golang/sys). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `golang.org/x/sys`. If you
maintain golang.org/x/sys and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
