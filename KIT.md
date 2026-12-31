# nugetgo.golang.org.x.time 0.15.0 rev 2: the wave kit

`golang.org/x/time` v0.15.0, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/time/rate` 32 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 1 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-31 on linux-x64 with the package nugetgo.golang.org.x.time 0.15.0 rev 2-int.1, prints what the page shows |
| Assets | one neutral set; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | time-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
ce7a8e3a21656323896171f3ed72686d5a7c6627ccee852186656ff701bea8b2  int.1/nugetgo.golang.org.x.time.nupkg
14be348811bb1eecb76bfa3579b373819d97953cefff457e4e37c55ecd8c1c1a  release/nugetgo.golang.org.x.time.nupkg
```
