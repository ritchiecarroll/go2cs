# nugetgo.github.com.lib.pq

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/lib/pq](https://github.com/lib/pq/tree/v1.12.3) v1.12.3, built on the Go 1.26.12 standard library; not affiliated with or endorsed by the pq contributors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-935_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pq-cs/blob/nuget-1.12.3/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.3-00ADD8?logo=go)](https://pkg.go.dev/github.com/lib/pq@v1.12.3) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [github.com/lib/pq](https://github.com/lib/pq/tree/v1.12.3) source to C# in [ritchiecarroll/pq-cs](https://github.com/ritchiecarroll/pq-cs/tree/nuget-1.12.3); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/pq-cs/blob/nuget-1.12.3/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About lib/pq

[lib/pq](https://github.com/lib/pq) is a PostgreSQL driver for Go's database/sql: queries, arrays, bulk copies and notifications, in pure Go. It is for converted Go code that uses it. New C# code has Npgsql.

Its own tests ran beside a PostgreSQL 18.7 server, with Go and as C#: 935 of 936 are equal. The one that is not is disclosed: it compares a type that only the test declares.
