# nugetgo.github.com.stretchr.testify 1.12.1 rev 2: the wave kit

`github.com/stretchr/testify` v1.12.1, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/stretchr/testify` 1 + 0; `github.com/stretchr/testify/assert` 588 + 1; `github.com/stretchr/testify/assert/internal/unsafetests` 1 + 0; `github.com/stretchr/testify/internal/difflib` 11 + 0; `github.com/stretchr/testify/internal/spew` 9 + 0; `github.com/stretchr/testify/mock` 119 + 0; `github.com/stretchr/testify/require` 116 + 0; `github.com/stretchr/testify/suite` 63 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 60 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.stretchr.testify 1.12.1 rev 2-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 10 assemblies |
| Fresh copy | 10 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Edges | `nugetgo.github.com.stretchr.objx` 0.5.3 rev 2, `nugetgo.go.yaml.in.yaml.v3` 3.0.5 rev 2, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | testify-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
93413a1e380c380f44f6f6730780b741e78ad197f599985c7141205a1419128a  int.1/nugetgo.github.com.stretchr.testify.nupkg
5ba32b757c194ac46b1d9be2e6388d8e9380d06235fe8a9689234ebdc9cc8054  release/nugetgo.github.com.stretchr.testify.nupkg
```
