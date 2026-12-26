# nugetgo.golang.org.x.time 0.15.0: the kit of a first package

`golang.org/x/time` v0.15.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `a1224efd75d4a1643c63a6df85a602038d7f1975`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/time/rate` 32 + 0: the module table's Expect (P2's reading), MET. Binary compatibility: a first revision has no baseline |
| Assets | one neutral set; one assembly |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/time-cs`, TO BE CREATED; tag `nuget-0.15.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
61d9658f1ab391d0ffeab2ecd91986a47debdfdbb3cd84598550984859ea02bb  int.1/nugetgo.golang.org.x.time.nupkg
4b31cd9c793bb274f1d13fcea8875e4812879fe0a6e3b16f9942699619a50fa9  release/nugetgo.golang.org.x.time.nupkg
```
