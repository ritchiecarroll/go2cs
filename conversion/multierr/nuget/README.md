# nugetgo.go.uber.org.multierr

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [go.uber.org/multierr](https://pkg.go.dev/go.uber.org/multierr@v1.10.0) v1.10.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Uber Technologies, Inc. or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-112_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/multierr-cs/blob/nuget-1.10.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/multierr-cs/tree/nuget-1.10.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.0-00ADD8?logo=go)](https://pkg.go.dev/go.uber.org/multierr@v1.10.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [go.uber.org/multierr](https://pkg.go.dev/go.uber.org/multierr@v1.10.0) source to C# in [ritchiecarroll/multierr-cs](https://github.com/ritchiecarroll/multierr-cs/tree/nuget-1.10.0); licensed under MIT — see [LICENSE.txt](https://github.com/ritchiecarroll/multierr-cs/blob/nuget-1.10.0/LICENSE.txt).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About uber-go/multierr

[go.uber.org/multierr](https://pkg.go.dev/go.uber.org/multierr) joins several errors into one, appends to it as a function goes on, and gives the single errors back. It is for converted Go code that returns errors so; the logger zap uses it. Go has had errors.Join of its own since Go 1.20.

This is the version that zap v1.28.0 asks for. Take the newest one for anything else.
