# nugetgo.github.com.lib.pq

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/lib/pq](https://github.com/lib/pq/tree/v1.12.3) v1.12.3, built on the Go 1.26.12 standard library; not affiliated with or endorsed by the pq contributors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-935_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pq-cs/blob/nuget-1.12.3.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.3.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.3-00ADD8?logo=go)](https://pkg.go.dev/github.com/lib/pq@v1.12.3) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/lib/pq](https://github.com/lib/pq/tree/v1.12.3) source to C# in [ritchiecarroll/pq-cs](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3.1); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/pq-cs/blob/nuget-1.12.3.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About lib/pq

[lib/pq](https://github.com/lib/pq) is a PostgreSQL driver for Go's database/sql: queries, arrays, bulk copies and notifications, in pure Go. It is for converted Go code that uses it. New C# code has Npgsql.

Its own tests ran beside a PostgreSQL 18.7 server, with Go and as C#: 935 of 936 are equal. The one that is not is disclosed: it compares a type that only the test declares.

## Install

```
dotnet add package nugetgo.github.com.lib.pq
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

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

It needs a PostgreSQL server at the address in `sql.Open`, and prints the server's version last. Without a server it prints:

```text
"my table"
'it''s'
dial tcp 127.0.0.1:5432: connect: connection refused
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The tests that need a server ran beside PostgreSQL 18.7, with Go and as C#.

## Differences and limits

- The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("postgres", ...)`, gets the error `unknown driver "postgres" (forgotten import?)`. In the example, the line that makes a `pq.Driver` does what `import _ "github.com/lib/pq"` does in Go.
- One test differs: it compares a type that only the test declares.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.12.3 https://github.com/lib/pq
cd pq
go2cs -recurse=nuget . ../pq-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of the pq contributors: [github.com/lib/pq](https://github.com/lib/pq). Thank you.
