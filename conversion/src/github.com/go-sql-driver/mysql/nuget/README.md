# nugetgo.github.com.go-sql-driver.mysql

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql/tree/v1.10.0) v1.10.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go-MySQL-Driver Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-397_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/mysql-cs/blob/nuget-1.10.0.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.0.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/mysql-cs/tree/nuget-1.10.0.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.10.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql/tree/v1.10.0) source to C# in [ritchiecarroll/mysql-cs](https://github.com/ritchiecarroll/mysql-cs/tree/nuget-1.10.0.1); licensed under MPL-2.0 — see [LICENSE](https://github.com/ritchiecarroll/mysql-cs/blob/nuget-1.10.0.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About go-sql-driver/mysql

[go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) connects Go's database/sql to MySQL and MariaDB servers. It is written in Go alone and speaks the server's own protocol, over TCP or a Unix socket, with TLS where the server has it.

## Install

```
dotnet add package nugetgo.github.com.go-sql-driver.mysql
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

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

It needs a MySQL server at the address in `mysql.ParseDSN`, and prints the server's version last. Without a server it prints:

```text
ann at 127.0.0.1:3306, database books
dial tcp 127.0.0.1:3306: connect: connection refused
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The tests that need a server ran beside MySQL 8.4, with Go and as C#.

## Differences and limits

- 2 of the 397 matched tests fail in Go in the same way, so they show nothing: a test of `loc=Local` and its case. The comparison runs in the time zone UTC, where the module's own test does not pass.
- The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("mysql", ...)`, gets the error `unknown driver "mysql" (forgotten import?)`. The line `_ = new mysql.MySQLDriver();` before it does what `import _ "github.com/go-sql-driver/mysql"` does in Go. The example needs no such line, because it uses the package itself.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.10.0 https://github.com/go-sql-driver/mysql
cd mysql
go2cs -recurse=nuget . ../mysql-converted
```

## License and thanks

The conversion carries the license of the module, MPL-2.0. The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion repository. A program that uses the package keeps its own license. The library is the work of The Go-MySQL-Driver Authors: [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql). Thank you.
