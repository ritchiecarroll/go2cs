# nugetgo.go.uber.org.multierr 1.11.0: the kit of a first package

`go.uber.org/multierr` v1.11.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `6c5c6260a9574596af1f6b64d842f84748071575`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `go.uber.org/multierr` 123 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Assets | one neutral set; one assembly |
| Legal | LICENSE.txt, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/multierr-cs`, TO BE CREATED; tag `nuget-1.11.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
7601fafcefdbb170714b6b6a6c8eb4a319d0a22340cc0fbae5c7fb9e0afa0acb  int.1/nugetgo.go.uber.org.multierr.nupkg
f1bbf46ed26a791f151fab6ef5cb562d9d742e72b0d3f317532b69b62cdd2d05  release/nugetgo.go.uber.org.multierr.nupkg
```
