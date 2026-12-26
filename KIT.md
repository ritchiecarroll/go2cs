# nugetgo.go.yaml.in.yaml.v3 3.0.5: the kit of a first package

`go.yaml.in/yaml/v3` v3.0.5, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `a1224efd75d4a1643c63a6df85a602038d7f1975`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `go.yaml.in/yaml/v3` 704 + 0: the module table's Expect (P2's reading), MET. Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; one assembly |
| Legal | LICENSE, NOTICE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/go-yaml-v3-cs`, TO BE CREATED; tag `nuget-3.0.5` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
18f8d40f49ec02a51b0b703f86a5ff57ceb935ee10c778292cd8e4da52663776  int.1/nugetgo.go.yaml.in.yaml.v3.nupkg
6b770e4b5f16fcf2d7d77e6ebe3876e35def745fa4e17edc14a934bd31e30058  release/nugetgo.go.yaml.in.yaml.v3.nupkg
```
