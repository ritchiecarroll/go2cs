# nugetgo.github.com.pkg.errors

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/pkg/errors](https://github.com/pkg/errors/tree/v0.9.1) v0.9.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Dave Cheney or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-44_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pkg-errors-cs/blob/nuget-0.9.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.9.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pkg-errors-cs/tree/nuget-0.9.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.9.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/pkg/errors@v0.9.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [github.com/pkg/errors](https://github.com/pkg/errors/tree/v0.9.1) source to C# in [ritchiecarroll/pkg-errors-cs](https://github.com/ritchiecarroll/pkg-errors-cs/tree/nuget-0.9.1); licensed under BSD-2-Clause — see [LICENSE](https://github.com/ritchiecarroll/pkg-errors-cs/blob/nuget-0.9.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About pkg/errors

[pkg/errors](https://github.com/pkg/errors) makes errors that keep their cause and the stack trace of the place they were made. Many older Go modules still return them. Go has had errors.Is, errors.As and wrapping with %w of its own since Go 1.13, and this package works with them.

13 of the 44 matched tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one for a function name that Go 1.26 writes in another form.
