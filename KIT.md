# nugetgo.filippo.io.edwards25519 1.2.0: the kit of a first package

`filippo.io/edwards25519` v1.2.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-27 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `e23858e82fab35c6e4d6daae3d1cbefea3d32147`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `filippo.io/edwards25519` 63 + 2; `filippo.io/edwards25519/field` 16 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Assets | one neutral set; 2 assemblies, one for each package of the module: `filippo.io.edwards25519`, `filippo.io.edwards25519.field` |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 2 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/edwards25519-cs`, TO BE CREATED; tag `nuget-1.2.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
e5a59112f290f2c7cdceb322a5de984a850e66f364d396b8c9591a8c2ab6957a  int.1/nugetgo.filippo.io.edwards25519.nupkg
1cb6a8f43f2214810f301307cd8eda016410f8ba0ca43e474d79edd9fc003792  release/nugetgo.filippo.io.edwards25519.nupkg
```
