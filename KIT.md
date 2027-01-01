# nugetgo.github.com.robfig.cron.v3 3.0.1 rev 0: the wave kit

`github.com/robfig/cron/v3` v3.0.1, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `48f4520d8d3a4139a9f638402affb898c0758662`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/robfig/cron/v3` 73 + 2: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.robfig.cron.v3 3.0.1-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | robfig-cron-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
17724d1642a139f5fbd65005573a9208a61c4aa0a12b5e4a54623e9d4ebedce6  int.1/nugetgo.github.com.robfig.cron.v3.nupkg
d3da6fcbde682ea0e5fd4be824bc1e9b6dea611234ec8ff5028f416d7070d594  release/nugetgo.github.com.robfig.cron.v3.nupkg
```
