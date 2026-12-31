# nugetgo.github.com.BurntSushi.toml 1.6.0 rev 2: the wave kit

`github.com/BurntSushi/toml` v1.6.0, built against go.* 1.26.12.3, packed by C2 on 2026-12-31 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `82867904992a63d955d10ce162957b41ca2128ed`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/BurntSushi/toml` 1174 + 1: the module table's Expect, MET. Binary compatibility: CLEAN -- 18 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-31 on linux-x64 with the package nugetgo.github.com.BurntSushi.toml 1.6.0 rev 2-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 3 assemblies |
| Fresh copy | 3 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | toml-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
40d5b8da31e8b8b10c7a831567a3b6fe5f4bc97ba9e1002fe4bd688e45525824  int.1/nugetgo.github.com.BurntSushi.toml.nupkg
356ebdf1496989db04f7222c77bb6191c2ae83c64f286cb244617c7535f22dbc  release/nugetgo.github.com.BurntSushi.toml.nupkg
```
