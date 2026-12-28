# nugetgo.golang.org.x.sync 0.19.0 rev 6: the wave kit

`golang.org/x/sync` v0.19.0, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `87b4f38f25335bacb73511ae265ff72f8169fa9c`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/sync/errgroup` 5 + 0; `golang.org/x/sync/semaphore` 7 + 1; `golang.org/x/sync/singleflight` 12 + 0; `golang.org/x/sync/syncmap` 3 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 4 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.golang.org.x.sync 0.19.0 rev 6-int.1, prints what the page shows |
| Assets | one neutral set; 4 assemblies |
| Fresh copy | 4 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Conversion repository | sync-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
f766fbebe26da6310017e0a0be00b8d25c68224aa6f4ad5cc4bda4991c9f112e  int.1/nugetgo.golang.org.x.sync.nupkg
0bd9917441231a097ca88fa6b167dd3d091bfa2c65256034bec31c7b58c77588  release/nugetgo.golang.org.x.sync.nupkg
```
