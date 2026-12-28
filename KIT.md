# nugetgo.go.uber.org.zap 1.28.0 rev 1: the wave kit

`go.uber.org/zap` v1.28.0, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `87b4f38f25335bacb73511ae265ff72f8169fa9c`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `go.uber.org/zap` 369 + 0; `go.uber.org/zap/buffer` 14 + 0; `go.uber.org/zap/internal/color` 1 + 0; `go.uber.org/zap/internal/exit` 1 + 0; `go.uber.org/zap/internal/pool` 2 + 0; `go.uber.org/zap/internal/stacktrace` 4 + 0; `go.uber.org/zap/internal/ztest` 3 + 0; `go.uber.org/zap/zapcore` 324 + 0; `go.uber.org/zap/zapgrpc` 35 + 0; `go.uber.org/zap/zapio` 12 + 0; `go.uber.org/zap/zaptest` 12 + 0; `go.uber.org/zap/zaptest/observer` 9 + 0: the module table's Expect, MET. Binary compatibility: CLEAN -- 84 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.go.uber.org.zap 1.28.0 rev 1-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 14 assemblies |
| Fresh copy | 14 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Edges | `nugetgo.go.uber.org.multierr` 1.10.0 rev 1, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | zap-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
b622b5caa819cbf2c9ea44f9bd738dee1a8af24a5a6f3502dd551857ac859d2e  int.1/nugetgo.go.uber.org.zap.nupkg
7e88a1ee8379d07559fced70a9ec7f4b937034eaf26d9370bfdd6bf1e99d4f6e  release/nugetgo.go.uber.org.zap.nupkg
```
