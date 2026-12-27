# testify-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-904_matched_%2F_5_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/testify-cs/blob/nuget-1.12.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1)
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/stretchr/testify@v1.12.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/stretchr/testify](https://github.com/stretchr/testify), assertions, mocks and test suites for Go tests,
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.stretchr.testify](https://www.nuget.org/packages/nugetgo.github.com.stretchr.testify).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by Mat Ryer,
Tyler Bunnell and contributors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# tests have xUnit, NUnit or MSTest.

## Install

```
dotnet add package nugetgo.github.com.stretchr.testify
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using assert = go.github.com.stretchr.testify.assert_package;

var report = new Report();
assert.Equal(report, (@string)"Oslo", (@string)"Oslo");
assert.Contains(report, (@string)"Hello, Ann", (@string)"Bob", "the greeting names the guest");
Console.WriteLine($"{report.Failures} of 2 checks failed");

// What Go's *testing.T does for a Go test: it takes the message of a check that fails.
class Report : assert.TestingT
{
    public int Failures;
    public void Errorf(@string format, params variadic<object> args)
    {
        Failures++;
        Console.WriteLine(go.fmt_package.Sprintf(format, args));
    }
}
```

It prints (run on Linux on 2026-12-27, with the package 1.12.1 from nuget.org):

```text
	Error Trace:	
	Error:      	"Hello, Ann" does not contain "Bob"
	Messages:   	the greeting names the guest

1 of 2 checks failed
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-27,
with go2cs 1.26.12.1 (commit `857cb56361` for the comparison, which is newer): **904 matched, 5 disclosed**. A
disclosed test is one that differs from Go for a known reason, which its proof page gives.

28 of the matched tests fail in Go too: 26 are made to, to check what a failing suite reports, and 2 write into a
folder that was read-only in the run.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/stretchr/testify` v1.12.1 |
| Checksum | `h1:EuwCh5fleGS7H32xRwO3wRGT7DxrDhLAT6FF8MpWDWE=` |
| NuGet package | 1.12.1, from the tag [nuget-1.12.1](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.12.1.N`, where N counts up from 1. The package holds
10 assemblies, one for each package of the module: `github.com.stretchr.testify.assert`,
`github.com.stretchr.testify.assert.internal.unsafetests`, `github.com.stretchr.testify.assert.yaml`,
`github.com.stretchr.testify`, `github.com.stretchr.testify.http`, `github.com.stretchr.testify.internal.difflib`,
`github.com.stretchr.testify.internal.spew`, `github.com.stretchr.testify.mock`,
`github.com.stretchr.testify.require`, `github.com.stretchr.testify.suite`. Its builds differ by platform, so
`lib/net10.0/` carries the Windows one and `runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64,
linux-x64, osx-arm64, osx-x64, win-x64). It depends on `nugetgo.github.com.stretchr.objx` 0.5.3 and
`nugetgo.go.yaml.in.yaml.v3` 3.0.5.

## Differences and limits

- With the `go.*` packages of 1.26.12.1, `assert.NotEqual` on two `*testing.T` reports a failure that Go does not. The
  cause is in the package `go.testing`; four of the tests that differ come from it.
- The fifth test differs in its name alone: the name holds the time of the run.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.1. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need Go 1.26 and the .NET 10 SDK.

```
dotnet tool install -g go2cs --version 1.26.12.1
git clone --branch v1.12.1 https://github.com/stretchr/testify
cd testify
go2cs -recurse=nuget . ../testify-converted
```

The C# project is then under `src/github.com/stretchr/testify` in the output folder, and `dotnet build` builds it. It
can differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `src/github.com/stretchr/testify/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `src/github.com/stretchr/testify/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/stretchr/testify/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `pkg/github.com/stretchr/objx/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.github.com.stretchr.objx` instead; it is here so that this repository builds as it is |
| `pkg/go.yaml.in/yaml/v3/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.go.yaml.in.yaml.v3` instead; it is here so that this repository builds as it is |
| `VALIDATION.md`, `assert.md`, `assert/internal/unsafetests.md`, `index.md`, `internal/difflib.md`, `internal/spew.md`, `mock.md`, `require.md`, `suite.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The tree is the converter's own: the module's projects reach the ones under `pkg/` by relative paths, so `src/` and
`pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/stretchr/testify/assert
dotnet build github.com.stretchr.testify.assert.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.1` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `66656040ac`: the go.* 1.26.12.1
release record with commits to documents and to the pack's tools on top, whose runtime and source generators it
carries unchanged. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
with the converter of go2cs commit `857cb56361`, whose comparison of tests is newer and which converts the module to
the same files: `github.com/stretchr/testify` 1 matched, 0 disclosed; `github.com/stretchr/testify/assert` 588
matched, 1 disclosed; `github.com/stretchr/testify/assert/internal/unsafetests` 1 matched, 0 disclosed;
`github.com/stretchr/testify/internal/difflib` 11 matched, 0 disclosed; `github.com/stretchr/testify/internal/spew`
9 matched, 0 disclosed; `github.com/stretchr/testify/mock` 119 matched, 0 disclosed;
`github.com/stretchr/testify/require` 116 matched, 0 disclosed; `github.com/stretchr/testify/suite` 59 matched, 4
disclosed. 28 of the matched tests fail in Go as well: 26 are made to, to check what a failing suite reports, and 2
write into the module's folder, which was read-only, and show nothing. The package ships that report as
`VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of Mat Ryer, Tyler Bunnell and contributors:
[github.com/stretchr/testify](https://github.com/stretchr/testify). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/stretchr/testify`. If you
maintain github.com/stretchr/testify and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
