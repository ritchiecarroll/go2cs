# nugetgo.github.com.hashicorp.golang-lru.v2 2.0.7 rev 0: the wave kit

`github.com/hashicorp/golang-lru/v2` v2.0.7, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `cf3e8194e12eec55ef5eb48211da0526030192ab`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/hashicorp/golang-lru/v2` 19 + 0; `github.com/hashicorp/golang-lru/v2/expirable` 11 + 0; `github.com/hashicorp/golang-lru/v2/simplelru` 7 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.hashicorp.golang-lru.v2 2.0.7-int.1, prints what the page shows |
| Assets | one neutral set; 4 assemblies |
| Fresh copy | 4 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | golang-lru-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
da558dc2ba708603a15e5e8e0e0c794de5e947f75fb2ee755c4c1262f28e99c0  int.1/nugetgo.github.com.hashicorp.golang-lru.v2.nupkg
c8165f6c1de82d5eb96205fb3b69ea77412b2480c5d935351bb56dcfcaba8298  release/nugetgo.github.com.hashicorp.golang-lru.v2.nupkg
```
