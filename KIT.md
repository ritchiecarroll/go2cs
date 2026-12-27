# nugetgo.go.uber.org.multierr 1.10.0: the kit of a first package

`go.uber.org/multierr` v1.10.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-27 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `04a117a618d3cffd0eb9af4b90602a3020e84fb8`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `go.uber.org/multierr` 112 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Assets | one neutral set; one assembly |
| Legal | LICENSE.txt, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/multierr-cs`, TO BE CREATED; tag `nuget-1.10.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
da145e18651381b41d0b4110f24e4306c89b5269a2ba4c807aea8b171de7c4ad  int.1/nugetgo.go.uber.org.multierr.nupkg
427ab8650b8d714ea585efa493245d790b082ef2deee1fe9af559e72719d5c49  release/nugetgo.go.uber.org.multierr.nupkg
```
