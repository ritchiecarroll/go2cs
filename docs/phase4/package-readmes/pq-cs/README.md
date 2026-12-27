# pq-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-935_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pq-cs/blob/nuget-1.12.3/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3)
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.3-00ADD8?logo=go)](https://pkg.go.dev/github.com/lib/pq@v1.12.3) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/lib/pq](https://github.com/lib/pq), a PostgreSQL driver for Go's database/sql, converted to C# by
[go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.lib.pq](https://www.nuget.org/packages/nugetgo.github.com.lib.pq).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by the pq
contributors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has Npgsql.

## Install

```
dotnet add package nugetgo.github.com.lib.pq
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.database;
using static go.builtin;
using pq = go.github.com.lib.pq_package;
using sql = go.database.sql_package;

Console.WriteLine(pq.QuoteIdentifier("my table"));
Console.WriteLine(pq.QuoteLiteral("it's"));

_ = new pq.Driver(); // registers the driver, as an import does in Go
var (db, err) = sql.Open("postgres", "postgres://ann:secret@127.0.0.1:5432/books?sslmode=disable");
if (err != null) throw new Exception(err.Error());

var version = Ꮡ<@string>("");
err = db.QueryRow("select version()").Scan(version);
Console.WriteLine(err == null ? version.Value : err.Error());
```

It needs a PostgreSQL server at the address in `sql.Open`, and prints the server's version last. Without a server it prints
(run on Linux on 2026-12-27, with the source in this repository):

```text
"my table"
'it''s'
dial tcp 127.0.0.1:5432: connect: connection refused
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-26,
with go2cs 1.26.12.1: **935 matched, 1 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

The tests that need a server ran beside PostgreSQL 18.7, with Go and as C#.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/lib/pq` v1.12.3 |
| Checksum | `h1:tTWxr2YLKwIvK90ZXEw8GP7UFHtcbTtty8zsI+YjrfQ=` |
| NuGet package | 1.12.3, from the tag [nuget-1.12.3](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.12.3.N`, where N counts up from 1. The package holds
12 assemblies, one for each package of the module: `github.com.lib.pq`, `github.com.lib.pq.hstore`,
`github.com.lib.pq.internal.pgpass`, `github.com.lib.pq.internal.pgservice`, `github.com.lib.pq.internal.pqsql`,
`github.com.lib.pq.internal.pqtest`, `github.com.lib.pq.internal.pqtime`, `github.com.lib.pq.internal.pqutil`,
`github.com.lib.pq.internal.proto`, `github.com.lib.pq.oid`, `github.com.lib.pq.pqerror`, `github.com.lib.pq.scram`.
Its builds differ by platform, so `lib/net10.0/` carries the Windows one and `runtimes/<rid>/lib/net10.0/` carries
each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64).

## Differences and limits

- The driver registers itself when the program first uses the package. A program that only names it, in
  `sql.Open("postgres", ...)`, gets the error `unknown driver "postgres" (forgotten import?)`. In the example, the
  line that makes a `pq.Driver` does what `import _ "github.com/lib/pq"` does in Go.
- One test differs: it compares a type that only the test declares.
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
git clone --branch v1.12.3 https://github.com/lib/pq
cd pq
go2cs -recurse=nuget . ../pq-converted
```

The C# project is then under `src/github.com/lib/pq` in the output folder, and `dotnet build` builds it. It can differ
from this repository in small things, such as the first lines of each file, which name the version of the module.

## What is here

| Path | What it is |
|:--|:--|
| `pq/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `pq/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `pq/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `VALIDATION.md`, `hstore.md`, `index.md`, `internal/pqsql.md`, `internal/pqtest.md`, `internal/pqtime.md`, `internal/pqutil.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `pq/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd pq
dotnet build github.com.lib.pq.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.1` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `9fe1fc1972`: the go.* 1.26.12.1
release record with commits to documents and to the pack's tools on top, whose runtime and source generators it
carries unchanged. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared at
the same commit, beside a PostgreSQL 18.7 server: `github.com/lib/pq` 821 matched, 1 disclosed;
`github.com/lib/pq/hstore` 6 matched, 0 disclosed; `github.com/lib/pq/internal/pqsql` 24 matched, 0 disclosed;
`github.com/lib/pq/internal/pqtest` 2 matched, 0 disclosed; `github.com/lib/pq/internal/pqtime` 64 matched, 0
disclosed; `github.com/lib/pq/internal/pqutil` 18 matched, 0 disclosed. The package ships that report as
`VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of the pq contributors: [github.com/lib/pq](https://github.com/lib/pq). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/lib/pq`. If you
maintain github.com/lib/pq and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
