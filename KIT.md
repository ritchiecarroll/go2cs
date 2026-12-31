# nugetgo.github.com.google.uuid 1.6.0 rev 7: the wave kit

`github.com/google/uuid` v1.6.0, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/google/uuid` 54 + 0 (orphaned: TestVersion6): the module table's Expect, MET. Binary compatibility: CLEAN -- 1 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-31 on linux-x64 with the package nugetgo.github.com.google.uuid 1.6.0 rev 7-int.1, prints what the page shows |
| Assets | one neutral set; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | uuid-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
7c523616d1b4d09f43641c5e1ab59df9695e6b7fe37052cfb527af3d51a198c7  int.1/nugetgo.github.com.google.uuid.nupkg
8a01ea3ac68a01aaf96696ac35da732660d50a5307ccd958b45905f62fc24445  release/nugetgo.github.com.google.uuid.nupkg
```
