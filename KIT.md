# nugetgo.github.com.itchyny.gojq 0.12.19 rev 4: the wave kit

`github.com/itchyny/gojq` v0.12.19, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `1621b1e4e01a053f27404e30fecde7a1e46abd59`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/itchyny/gojq` 164 + 0; `github.com/itchyny/gojq/cli` 914 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 1 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.itchyny.gojq 0.12.19 rev 4-int.1, prints what the page shows |
| Assets | one neutral set; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Edges | `nugetgo.github.com.itchyny.timefmt-go` 0.1.8 rev 4, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | gojq-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
0bb0afcabfbab0800b13c4b75d30cdccfb26cd9b7e39c2d73399af7e74967088  int.1/nugetgo.github.com.itchyny.gojq.nupkg
52d643e32bf7f60e88c58868ca695c1957ef080b3e1ce90a7145d88bedaf9939  release/nugetgo.github.com.itchyny.gojq.nupkg
```
