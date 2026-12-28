# nugetgo.github.com.lib.pq 1.12.3 rev 0: the wave kit

`github.com/lib/pq` v1.12.3, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a hosted ubuntu runner (os-matrix run 52195039589, stage nugetgo-repack), beside its PostgreSQL server. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `6479066e95b5208b8aef4e6284908ab106e13541`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-c0ef3a59ecd4ef66`, `go2cs.release=1.26.12.2`: built from T by that run as a release build |
| Tools | go1.26.12, pwsh 7.6.11, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/lib/pq` 821 + 1; `github.com/lib/pq/hstore` 6 + 0; `github.com/lib/pq/internal/pqsql` 24 + 0; `github.com/lib/pq/internal/pqtest` 2 + 0; `github.com/lib/pq/internal/pqtime` 64 + 0; `github.com/lib/pq/internal/pqutil` 18 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run the record beside the parts, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 12 assemblies |
| Fresh copy | 12 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Conversion repository | pq-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
97a453059d8fa3812697544f14f9485797a5925822872751ae6baac55eea0754  int.1/nugetgo.github.com.lib.pq.nupkg
aa92909b221cdc5a0e095182d0b3b0a9cac72fb8b00d30d87f0bdb8475f52c2c  release/nugetgo.github.com.lib.pq.nupkg
```
