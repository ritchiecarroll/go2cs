# nugetgo.github.com.stretchr.testify

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/stretchr/testify](https://github.com/stretchr/testify/tree/v1.12.1) v1.12.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Mat Ryer, Tyler Bunnell and contributors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-904_matched_%2F_5_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/testify-cs/blob/nuget-1.12.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/stretchr/testify@v1.12.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [github.com/stretchr/testify](https://github.com/stretchr/testify/tree/v1.12.1) source to C# in [ritchiecarroll/testify-cs](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/testify-cs/blob/nuget-1.12.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About stretchr/testify

[stretchr/testify](https://github.com/stretchr/testify) is Go's most used set of assertions, mocks and test suites. With it, converted Go tests keep their form. New C# tests have xUnit, NUnit or MSTest.

One limit of this version: two \*testing.T compare equal by ObjectsAreEqual with the go.\* 1.26.12.1 packages, so assert.NotEqual on two of them reports a failure that Go does not. The fault is in the package go.testing, so a later go.\* release cures it for programs that use this package. The 4 tests it touches are disclosed.

28 of the matched tests fail in Go too. testify means 26 of them to: they check what a failing suite reports. The other 2 write into the module's own folder, which was read-only in the run, so they show nothing.

## Install

```
dotnet add package nugetgo.github.com.stretchr.testify
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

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

It prints:

```text
	Error Trace:	
	Error:      	"Hello, Ann" does not contain "Bob"
	Messages:   	the greeting names the guest

1 of 2 checks failed
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

28 of the matched tests fail in Go too: 26 are made to, to check what a failing suite reports, and 2 write into a folder that was read-only in the run.

## Differences and limits

- With the `go.*` packages of 1.26.12.1, `assert.NotEqual` on two `*testing.T` reports a failure that Go does not. The cause is in the package `go.testing`; four of the tests that differ come from it.
- The fifth test differs in its name alone: the name holds the time of the run.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#, and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With Go 1.26 and the .NET 10 SDK:

```
dotnet tool install -g go2cs
git clone --branch v1.12.1 https://github.com/stretchr/testify
cd testify
go2cs -recurse=nuget . ../testify-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Mat Ryer, Tyler Bunnell and contributors: [github.com/stretchr/testify](https://github.com/stretchr/testify). Thank you.
