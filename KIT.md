# nugetgo.github.com.hashicorp.go-version 1.9.0 rev 0: the wave kit

`github.com/hashicorp/go-version` v1.9.0, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `2dfbbcf3818964ab93692cd4e7e3df0146c70edc`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/hashicorp/go-version` 34 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.hashicorp.go-version 1.9.0-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | go-version-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
c0674fb9a62b88bbc19457441c512d85527bae9619e0bbae83dfe4f361417f4c  int.1/nugetgo.github.com.hashicorp.go-version.nupkg
db9a06c094c52f251d88e814223e554aafb6b41c4194122218afb05bc0c6536c  release/nugetgo.github.com.hashicorp.go-version.nupkg
```
