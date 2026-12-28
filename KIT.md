# nugetgo.github.com.itchyny.gojq 0.12.19 rev 3: the wave kit

`github.com/itchyny/gojq` v0.12.19, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `87b4f38f25335bacb73511ae265ff72f8169fa9c`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/itchyny/gojq` 164 + 0; `github.com/itchyny/gojq/cli` 914 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 1 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.github.com.itchyny.gojq 0.12.19 rev 3-int.1, prints what the page shows |
| Assets | one neutral set; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Edges | `nugetgo.github.com.itchyny.timefmt-go` 0.1.8 rev 3, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | gojq-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
bce7abd902c915ff081bb07f03528709c160316e1c8b18e5f5dc648b6a110e11  int.1/nugetgo.github.com.itchyny.gojq.nupkg
a65a8fb97bf4ce08051c8b48f8c3d91192f2ee5597002fa1f9e62be8f9a27baf  release/nugetgo.github.com.itchyny.gojq.nupkg
```
