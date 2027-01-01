# nugetgo.golang.org.x.sys 0.51.0 rev 0: the wave kit

`golang.org/x/sys` v0.51.0, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `cf3e8194e12eec55ef5eb48211da0526030192ab`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/sys/cpu` 16 + 0; `golang.org/x/sys/execabs` 4 + 0; `golang.org/x/sys/unix` 164 + 3; `golang.org/x/sys/unix/internal/mkmerge` 10 + 0; `golang.org/x/sys/windows/mkwinsyscall` 9 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.golang.org.x.sys 0.51.0-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 9 assemblies |
| Fresh copy | 9 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | sys-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
9c050607bf04fa790373e5b7b1ddd35a7b5ae3d46f12a33f697d0b86d2d01e9c  int.1/nugetgo.golang.org.x.sys.nupkg
017f6a27a732b5821cd8be9a8d99506234a53c513f9edba5b324b9360ff72652  release/nugetgo.golang.org.x.sys.nupkg
```
