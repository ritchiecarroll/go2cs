# The announcement of go2cs 1.26.12.2, the short form

**Status, December 29, 2026.** The owner has not approved this one yet: it was written after the long form. Nothing is posted.

---

go2cs converts Go programs to C# that reads like the Go it came from. Goroutines, channels and `defer` behave as in Go, and the result builds with the .NET 10 SDK.

Whole programs run with no change to the C#: hugo writes the same site as in Go, and the Caddy web server answers as Go's does. Microsoft's TypeScript compiler, written in Go, parses all 17,422 files of TypeScript's parser tests with the same result (measured on Linux).

Converted code is usually slower than Go, each goroutine is a thread, and assembly and parts of cgo do not convert.

`dotnet tool install -g go2cs`
https://go2cs.net
