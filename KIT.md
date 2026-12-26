# nugetgo.gopkg.in.yaml.v3 3.0.1: the kit of a first package

`gopkg.in/yaml.v3` v3.0.1, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `9fe1fc1972b444e44047e0effd1b3f54bbd67240`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `gopkg.in/yaml.v3` 1 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; one assembly |
| Legal | LICENSE, NOTICE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/gopkg-yaml-v3-cs`, TO BE CREATED; tag `nuget-3.0.1` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
db6810fc0ee125e635da6a043e20134ef590fdcc4a63cb5bcbab2f7525970ce9  int.1/nugetgo.gopkg.in.yaml.v3.nupkg
38f7a5e75958ad282b4f18fd6abb67bad82a4153cf417f14971d0749e34f3f9b  release/nugetgo.gopkg.in.yaml.v3.nupkg
```
