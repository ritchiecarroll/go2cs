# nugetgo.golang.org.x.sync 0.19.0 rev 7: the wave kit

`golang.org/x/sync` v0.19.0, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/sync/errgroup` 5 + 0; `golang.org/x/sync/semaphore` 7 + 1; `golang.org/x/sync/singleflight` 12 + 0; `golang.org/x/sync/syncmap` 3 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 4 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-31 on linux-x64 with the package nugetgo.golang.org.x.sync 0.19.0 rev 7-int.1, prints what the page shows |
| Assets | one neutral set; 4 assemblies |
| Fresh copy | 4 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | sync-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
7bb31c619a154444a3af06b40e97e6b5925ff89d35850e3e92417c4dfef742c8  int.1/nugetgo.golang.org.x.sync.nupkg
83e7279c2c68a10a5678432f681068106ab325e280a744b8f83d2ae1d87a4b47  release/nugetgo.golang.org.x.sync.nupkg
```
