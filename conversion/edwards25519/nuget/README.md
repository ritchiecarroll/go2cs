# nugetgo.filippo.io.edwards25519

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) v1.2.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-79_matched_%2F_2_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/edwards25519-cs/blob/nuget-1.2.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.2.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.2.0-00ADD8?logo=go)](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) source to C# in [ritchiecarroll/edwards25519-cs](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/edwards25519-cs/blob/nuget-1.2.0/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About filippo.io/edwards25519

[filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519) is the arithmetic of the curve under Ed25519: points, scalars and, in its package field, the field elements. It is for a protocol that needs more than signing and verifying, which crypto/ed25519 does. The Go original is written to run in constant time; the C# has not been measured for that, so do not rely on it where a secret must not show in the time an operation takes.

2 of the module's 81 tests are disclosed: they ask for no memory allocation at all, and the C# allocates where Go does not. The results of the calculations are equal.
