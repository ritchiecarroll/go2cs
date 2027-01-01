# nugetgo.github.com.robfig.cron.v3

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/robfig/cron/v3](https://github.com/robfig/cron/tree/v3.0.1) v3.0.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Rob Figueiredo or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-73_matched_%2F_2_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/robfig-cron-cs/blob/nuget-3.0.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@3.0.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/robfig-cron-cs/tree/nuget-3.0.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v3.0.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/robfig/cron/v3@v3.0.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/robfig/cron/v3](https://github.com/robfig/cron/tree/v3.0.1) source to C# in [ritchiecarroll/robfig-cron-cs](https://github.com/ritchiecarroll/robfig-cron-cs/tree/nuget-3.0.1); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/robfig-cron-cs/blob/nuget-3.0.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About robfig/cron

[robfig/cron](https://github.com/robfig/cron) reads schedules in the form of cron, such as `30 9 * * MON-FRI` or `@every 5m`, says when the next time is, and runs functions at those times.

## Install

```
dotnet add package nugetgo.github.com.robfig.cron.v3
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using cron = go.github.com.robfig.cron.v3.cron_package;
using time = go.time_package;

// Half past nine, Monday to Friday.
var (schedule, err) = cron.ParseStandard("30 9 * * MON-FRI");
if (err != null) throw new Exception(err.Error());

var day = time.Date(2027, time.January, 1, 12, 0, 0, 0, time.UTC);
for (var i = 0; i < 3; i++)
{
    day = schedule.Next(day);
    Console.WriteLine(day.Format("Mon 2 Jan 15:04"));
}
```

It prints:

```text
Mon 4 Jan 09:30
Tue 5 Jan 09:30
Wed 6 Jan 09:30
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The test with the limit of 2 ms passes in some runs and fails in others. Where it failed it is counted as disclosed, with the test that holds it.

## Differences and limits

- One test, `TestChainSkipIfStillRunning/runs_immediately`, gives a job 2 ms to start and end. In C# the first run of a job can take longer, because .NET compiles it then. The job runs.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v3.0.1 https://github.com/robfig/cron
cd cron
go2cs -recurse=nuget . ../cron-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Rob Figueiredo and the contributors: [github.com/robfig/cron](https://github.com/robfig/cron). Thank you.
