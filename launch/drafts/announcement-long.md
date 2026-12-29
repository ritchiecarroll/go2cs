# The announcement of go2cs 1.26.12.2, the long form

**Status, December 29, 2026.** The owner approved this text on December 27. Three sentences of the page have changed since, and the owner has not approved those yet. The post and every other sentence are as approved. It is written for 1.26.12.2 and not yet brought to 1.26.12.3. Nothing is posted.

| Where in the page | The owner approved | Now |
|---|---|---|
| Whole programs | "etcd's server and the Caddy web server answer as Go's do." | "the Caddy web server and etcd's server answer as Go's do. etcd needs a smaller database limit than its default." (with a link) |
| Kubernetes' client library | "All 2,477 results of the API module's own tests are as in Go (measured on Linux); client-go's own tests are still to come." | "All 2,477 results of the API module's own tests are as in Go; of client-go's own tests, 1,893 of 1,910 results are (measured on Linux)." |
| What is new | "Those found are fixed in this release." | "Those found are fixed in this release and in the one of December 26." |

Why: with its default limit, etcd ends at its start. Client-go's own tests have run since. Most of the fixes came on December 26.

---

## The post

go2cs converts Go programs to C# that reads like the Go it came from. The result builds with the .NET 10 SDK, and goroutines, channels and `defer` behave as in Go.

The new release converts whole programs with no change to the C#: hugo writes the same site as in Go, and the Caddy web server answers as Go's does. Microsoft's TypeScript compiler, written in Go, runs as C# too; its parser output matches native Go's on all 17,422 files of TypeScript's parser tests (measured on Linux).

It also fixes many programs that converted, ran and gave another answer than Go, with no error.

What to expect: converted code is usually slower than Go, each goroutine is a thread, and assembly and parts of cgo do not convert.

`dotnet tool install -g go2cs`
https://go2cs.net

---

## The page

**go2cs: Go programs as C#**

go2cs converts Go source code to C# that you can read beside the Go it came from. The result builds with the .NET 10 SDK, needs no native library, and keeps Go's behavior: goroutines, channels, `select`, `defer`, slices and maps come from a small runtime library.

**What it can do**

- **Go's standard library** is converted and on NuGet, so a C# program can call it. It passes Go's own tests, package by package, on Windows, Linux and macOS.
- **Whole programs, with no change to the C#.** hugo builds and writes the same site as in Go, and the Caddy web server and etcd's server answer as Go's do. etcd needs [a smaller database limit](https://go2cs.net/KnownIssues.html#mapping-over-2-gb) than its default.
- **Libraries you know.** Small programs over more than 100 well-known modules print what they print in Go, among them gin, gorm, cobra and viper. The 25 most used Go modules build, and 98 percent of their own tests give Go's answer (measured on Linux).
- **Kubernetes' client library.** client-go is converted and [public](https://github.com/ritchiecarroll/client-go-cs). A C# program written by hand creates Pods with it, lists them by label and watches them, and prints what the same program in Go prints. Both run against client-go's own stand-in for a cluster, not a real one. All 2,477 results of the API module's own tests are as in Go; of client-go's own tests, 1,893 of 1,910 results are (measured on Linux).
- **The TypeScript compiler.** Microsoft's compiler, written in Go, [runs as C#](https://github.com/ritchiecarroll/typescript-go-cs). On Linux it parses all 17,422 files of TypeScript's parser tests as native Go does, and checks and compiles all 7,404 of its single-file compiler tests with the same result.
- **SQLite, twice.** [One program](https://github.com/ritchiecarroll/sqlite-cs) uses SQLite translated to Go and then to C#, [the other](https://github.com/ritchiecarroll/go-sqlite3-cs) the C library through a Go driver. Both write and read a database as the Go program does, on Linux.

**What is new**

Many converted programs ran and gave another answer than Go, with no error: a result read by a deferred function, a copied array, a comparison. Those found are fixed in this release and in the one of December 26. If you converted a program with an earlier one, convert it again. The AWS SDK for Go v2 now builds.

**What it cannot do yet**

- Converted code is usually slower than Go, starts more slowly and uses more memory.
- Each goroutine is an operating-system thread. Thousands work; hundreds of thousands do not.
- Functions written in assembly become stubs, and parts of cgo are refused.
- Some modules do not build. The known issues list what fails and what to do instead.

**Try it in five minutes**

You need the .NET 10 SDK. The tool downloads the Go release it converts with.

```shell
dotnet tool install -g go2cs
cd your-module
go2cs -recurse=nuget . csharp
cd csharp/src/<import path of your module>
dotnet run
```

If the C# does not build, or behaves differently from Go, please open an issue with a small program that shows it.

- [Start here](https://go2cs.net)
- [What is new](https://github.com/ritchiecarroll/go2cs/blob/master/docs/NEWS.md)
- [Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md)
