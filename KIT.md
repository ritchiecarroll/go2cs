# nugetgo.github.com.lib.pq 1.12.3 rev 1: the wave kit

`github.com/lib/pq` v1.12.3, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a hosted ubuntu runner beside PostgreSQL, os-matrix run 53049611231 (stage nugetgo-repack). A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `9c424c12b65bd1806cf37f56db8e1f055ee33f0c`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.6.11, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/lib/pq` 821 + 1; `github.com/lib/pq/hstore` 6 + 0; `github.com/lib/pq/internal/pqsql` 24 + 0; `github.com/lib/pq/internal/pqtest` 2 + 0; `github.com/lib/pq/internal/pqtime` 64 + 0; `github.com/lib/pq/internal/pqutil` 18 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 72 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run the record beside the parts, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 12 assemblies |
| Fresh copy | 12 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | pq-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
f989faf104311d8dc170720c1c9ea436d32236e09e0f4a123ea077aeea8198ec  int.1/nugetgo.github.com.lib.pq.nupkg
9c2ed4f644ddbecf88ea17b740274fb2f7f45c6a6b87ebf70a1fb041e50c9f40  release/nugetgo.github.com.lib.pq.nupkg
```
