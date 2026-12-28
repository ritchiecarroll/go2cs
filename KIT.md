# nugetgo.github.com.stretchr.testify 1.12.1 rev 1: the wave kit

`github.com/stretchr/testify` v1.12.1, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `87b4f38f25335bacb73511ae265ff72f8169fa9c`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/stretchr/testify` 1 + 0; `github.com/stretchr/testify/assert` 588 + 1; `github.com/stretchr/testify/assert/internal/unsafetests` 1 + 0; `github.com/stretchr/testify/internal/difflib` 11 + 0; `github.com/stretchr/testify/internal/spew` 9 + 0; `github.com/stretchr/testify/mock` 119 + 0; `github.com/stretchr/testify/require` 116 + 0; `github.com/stretchr/testify/suite` 63 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 60 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.github.com.stretchr.testify 1.12.1 rev 1-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 10 assemblies |
| Fresh copy | 10 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Edges | `nugetgo.github.com.stretchr.objx` 0.5.3 rev 1, `nugetgo.go.yaml.in.yaml.v3` 3.0.5 rev 1, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | testify-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
78278e6affe3398418ce38275f2b97c552f2f9168629ffa5d4ef54d0957d171e  int.1/nugetgo.github.com.stretchr.testify.nupkg
b42dc8b162c83d151c4971979d35c6142a0ffaff16d668b948c919d0598d52e0  release/nugetgo.github.com.stretchr.testify.nupkg
```
