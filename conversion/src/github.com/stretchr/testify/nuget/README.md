# nugetgo.github.com.stretchr.testify

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/stretchr/testify](https://github.com/stretchr/testify/tree/v1.12.1) v1.12.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Mat Ryer, Tyler Bunnell and contributors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-904_matched_%2F_5_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/testify-cs/blob/nuget-1.12.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.12.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/stretchr/testify@v1.12.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

Converted from [github.com/stretchr/testify](https://github.com/stretchr/testify/tree/v1.12.1) source to C# in [ritchiecarroll/testify-cs](https://github.com/ritchiecarroll/testify-cs/tree/nuget-1.12.1); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/testify-cs/blob/nuget-1.12.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.1: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About stretchr/testify

[stretchr/testify](https://github.com/stretchr/testify) is Go's most used set of assertions, mocks and test suites. With it, converted Go tests keep their form. New C# tests have xUnit, NUnit or MSTest.

One limit of this version: two \*testing.T compare equal by ObjectsAreEqual with the go.\* 1.26.12.1 packages, so assert.NotEqual on two of them reports a failure that Go does not. The fault is in the package go.testing, so a later go.\* release cures it for programs that use this package. The 4 tests it touches are disclosed.

28 of the matched tests fail in Go too. testify means 26 of them to: they check what a failing suite reports. The other 2 write into the module's own folder, which was read-only in the run, so they show nothing.
