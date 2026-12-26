# nugetgo.github.com.lib.pq 1.12.3: the kit of a first package

`github.com/lib/pq` v1.12.3, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on GitHub's ubuntu runner (os-matrix stage nugetgo-repack, run 52024490099) (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `9fe1fc1972b444e44047e0effd1b3f54bbd67240`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-cdbf0f59ad799f86`, `go2cs.release=1.26.12.1`, built from T, whose converter sources are the record's but for a help text |
| Tools | go1.26.12, pwsh 7.6.11, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/lib/pq` 821 + 1; `github.com/lib/pq/hstore` 6 + 0; `github.com/lib/pq/internal/pqsql` 24 + 0; `github.com/lib/pq/internal/pqtest` 2 + 0; `github.com/lib/pq/internal/pqtime` 64 + 0; `github.com/lib/pq/internal/pqutil` 18 + 0: the module table's Expect, MET; every test that needs a server ran beside PostgreSQL 18.7, set up from the module's own compose.yaml. Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 12 assemblies, one for each package of the module: `github.com.lib.pq`, `github.com.lib.pq.hstore`, `github.com.lib.pq.internal.pgpass`, `github.com.lib.pq.internal.pgservice`, `github.com.lib.pq.internal.pqsql`, `github.com.lib.pq.internal.pqtest`, `github.com.lib.pq.internal.pqtime`, `github.com.lib.pq.internal.pqutil`, `github.com.lib.pq.internal.proto`, `github.com.lib.pq.oid`, `github.com.lib.pq.pqerror`, `github.com.lib.pq.scram` |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 12 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/pq-cs`, TO BE CREATED; tag `nuget-1.12.3` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
2580813420439c24b590589f3dac28471135c2e534f8678e2715ab0046d606ed  int.1/nugetgo.github.com.lib.pq.nupkg
cb9070950104c1356058a14de0889f4350154f255c836d4be3f1d8a619201dc1  release/nugetgo.github.com.lib.pq.nupkg
```
