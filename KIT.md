# nugetgo.go.uber.org.zap 1.28.0: the kit of a first package

`go.uber.org/zap` v1.28.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-27 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `04a117a618d3cffd0eb9af4b90602a3020e84fb8`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `go.uber.org/zap` 369 + 0; `go.uber.org/zap/buffer` 14 + 0; `go.uber.org/zap/internal/color` 1 + 0; `go.uber.org/zap/internal/exit` 1 + 0; `go.uber.org/zap/internal/pool` 2 + 0; `go.uber.org/zap/internal/stacktrace` 4 + 0; `go.uber.org/zap/internal/ztest` 3 + 0; `go.uber.org/zap/zapcore` 324 + 0; `go.uber.org/zap/zapgrpc` 35 + 0; `go.uber.org/zap/zapio` 12 + 0; `go.uber.org/zap/zaptest` 12 + 0; `go.uber.org/zap/zaptest/observer` 9 + 0: the module table's Expect, MET. TestSamplerConcurrent of zapcore steps a clock once each real millisecond: whole suite on a quiet box 25 of 25 runs equal; it can fail beside other work, and alone in a fresh process, where the first run is still being compiled (2026-12-27). Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 14 assemblies, one for each package of the module: `go.uber.org.zap.buffer`, `go.uber.org.zap`, `go.uber.org.zap.internal.bufferpool`, `go.uber.org.zap.internal.color`, `go.uber.org.zap.internal`, `go.uber.org.zap.internal.exit`, `go.uber.org.zap.internal.pool`, `go.uber.org.zap.internal.stacktrace`, `go.uber.org.zap.internal.ztest`, `go.uber.org.zap.zapcore`, `go.uber.org.zap.zapgrpc`, `go.uber.org.zap.zapio`, `go.uber.org.zap.zaptest`, `go.uber.org.zap.zaptest.observer` |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 14 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Edges | `nugetgo.go.uber.org.multierr` 1.10.0, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | `ritchiecarroll/zap-cs`, TO BE CREATED; tag `nuget-1.28.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
c28188ef238fdbb7b39cc9d23414c1352441ef36ac53062b11861eeffb77b4e3  int.1/nugetgo.go.uber.org.zap.nupkg
7abdcd89277db1b34b88022597da3a3d12a36cf17fe594245d120abdd3e26b39  release/nugetgo.go.uber.org.zap.nupkg
```
