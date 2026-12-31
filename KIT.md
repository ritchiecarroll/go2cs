# nugetgo.filippo.io.edwards25519 1.2.0 rev 2: the wave kit

`filippo.io/edwards25519` v1.2.0, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `filippo.io/edwards25519` 63 + 2; `filippo.io/edwards25519/field` 16 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 2 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-31 on linux-x64 with the package nugetgo.filippo.io.edwards25519 1.2.0 rev 2-int.1, prints what the page shows |
| Assets | one neutral set; 2 assemblies |
| Fresh copy | 2 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | edwards25519-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
1e7e76859340f7e3a1878144bd2692b345e6a09d674671668f490468338dd40b  int.1/nugetgo.filippo.io.edwards25519.nupkg
6828a34e0977265101d3e024e3053608a1b3255dabd6e94c396a2f54bf1ddcae  release/nugetgo.filippo.io.edwards25519.nupkg
```
