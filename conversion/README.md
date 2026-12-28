# mysql-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-397_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/mysql-cs/blob/nuget-1.10.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/mysql-cs/tree/nuget-1.10.0)
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.10.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.2)

[github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql), a MySQL driver for Go's database/sql,
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.go-sql-driver.mysql](https://www.nuget.org/packages/nugetgo.github.com.go-sql-driver.mysql).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The
Go-MySQL-Driver Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has MySqlConnector.

## Install

```
dotnet add package nugetgo.github.com.go-sql-driver.mysql
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.database;
using go.github.com.go_sql_driver;
using static go.builtin;
using mysql = go.github.com.go_sql_driver.mysql_package;
using sql = go.database.sql_package;

var (config, err) = mysql.ParseDSN("ann:secret@tcp(127.0.0.1:3306)/books?parseTime=true");
if (err != null) throw new Exception(err.Error());
Console.WriteLine($"{config.Value.User} at {config.Value.Addr}, database {config.Value.DBName}");

(var connector, err) = mysql.NewConnector(config);
var db = sql.OpenDB(connector);

var version = Ꮡ<@string>("");
err = db.QueryRow("select version()").Scan(version);
Console.WriteLine(err == null ? version.Value : err.Error());
```

It needs a MySQL server at the address in `mysql.ParseDSN`, and prints the server's version last. Without a server it
prints (run on linux-x64 on 2026-12-28, with the converted source):

```text
ann at 127.0.0.1:3306, database books
dial tcp 127.0.0.1:3306: connect: connection refused
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-28,
with go2cs 1.26.12.2: **397 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

The tests that need a server ran beside MySQL 8.4, with Go and as C#.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/go-sql-driver/mysql` v1.10.0 |
| Checksum | `h1:Q+1LV8DkHJvSYAdR83XzuhDaTykuDx0l6fkXxoWCWfw=` |
| NuGet package | 1.10.0, from the tag [nuget-1.10.0](https://github.com/ritchiecarroll/mysql-cs/tree/nuget-1.10.0) |
| go2cs | 1.26.12.2 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.10.0.N`, where N counts up from 1. The package holds
one assembly. Its builds differ by platform, so `lib/net10.0/` carries the Windows one and
`runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64). It depends
on `nugetgo.filippo.io.edwards25519` 1.2.0.1.

## Differences and limits

- 2 of the 397 matched tests fail in Go in the same way, so they show nothing: a test of `loc=Local` and its case. The
  comparison runs in the time zone UTC, where the module's own test does not pass.
- The driver registers itself when the program first uses the package. A program that only names it, in
  `sql.Open("mysql", ...)`, gets the error `unknown driver "mysql" (forgotten import?)`. The line `_ = new
  mysql.MySQLDriver();` before it does what `import _ "github.com/go-sql-driver/mysql"` does in Go. The example needs
  no such line, because it uses the package itself.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.2. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need Go 1.26 and the .NET 10 SDK.

```
dotnet tool install -g go2cs --version 1.26.12.2
git clone --branch v1.10.0 https://github.com/go-sql-driver/mysql
cd mysql
go2cs -recurse=nuget . ../mysql-converted
```

The C# project is then under `src/github.com/go-sql-driver/mysql` in the output folder, and `dotnet build` builds it.
It can differ from this repository in small things, such as the first lines of each file, which name the version of
the module.

## What is here

| Path | What it is |
|:--|:--|
| `src/github.com/go-sql-driver/mysql/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `src/github.com/go-sql-driver/mysql/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/go-sql-driver/mysql/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MPL-2.0) |
| `pkg/filippo.io/edwards25519/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.filippo.io.edwards25519` instead; it is here so that this repository builds as it is |
| `pkg/filippo.io/edwards25519/field/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.filippo.io.edwards25519` instead; it is here so that this repository builds as it is |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The tree is the converter's own: the module's projects reach the ones under `pkg/` by relative paths, so `src/` and
`pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/go-sql-driver/mysql
dotnet build github.com.go-sql-driver.mysql.csproj -c Release -p:GoStdLibVersion=1.26.12.2
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.2` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `9d02a55758`, against the `go.*` packages
of release 1.26.12.2. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `github.com/go-sql-driver/mysql` 397 matched, 0 disclosed. 2 of the matched tests fail in Go as
well: *What was tested* and *Differences and limits* say why. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MPL-2.0).

The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion
repository. A program that uses the package keeps its own license. The library is the work of The Go-MySQL-Driver
Authors: [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/go-sql-driver/mysql`. If you
maintain github.com/go-sql-driver/mysql and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
