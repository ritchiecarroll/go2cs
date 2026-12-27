# nugetgo.github.com.stretchr.testify 1.12.1: the kit of a first package

`github.com/stretchr/testify` v1.12.1, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-27 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `66656040ac909efb3c6c41a3cba6e416f32dd685`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-442787034179fdf2`, `go2cs.release=1.26.12.1`, built from `claude/c2-disclosure-failing-child` 857cb56361: its converter sources are the record's but for the comparison of tests and a help text. The published go2cs 1.26.12.1 converts this module to the same files; compared one by one, they differ alone where a file names the converter: the input digests and the module lock |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/stretchr/testify` 1 + 0; `github.com/stretchr/testify/assert` 588 + 1; `github.com/stretchr/testify/assert/internal/unsafetests` 1 + 0; `github.com/stretchr/testify/internal/difflib` 11 + 0; `github.com/stretchr/testify/internal/spew` 9 + 0; `github.com/stretchr/testify/mock` 119 + 0; `github.com/stretchr/testify/require` 116 + 0; `github.com/stretchr/testify/suite` 59 + 4: the module table's Expect, MET; 28 of these fail in Go as well, 26 of them as the module means them to, and the page says so. Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 10 assemblies, one for each package of the module: `github.com.stretchr.testify.assert`, `github.com.stretchr.testify.assert.internal.unsafetests`, `github.com.stretchr.testify.assert.yaml`, `github.com.stretchr.testify`, `github.com.stretchr.testify.http`, `github.com.stretchr.testify.internal.difflib`, `github.com.stretchr.testify.internal.spew`, `github.com.stretchr.testify.mock`, `github.com.stretchr.testify.require`, `github.com.stretchr.testify.suite` |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 10 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Edges | `nugetgo.github.com.stretchr.objx` 0.5.3, `nugetgo.go.yaml.in.yaml.v3` 3.0.5, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | `ritchiecarroll/testify-cs`, TO BE CREATED; tag `nuget-1.12.1` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
6d6aa6baeb8cff01bc07cad42fe7d4f9885975dcd90a36502857173724d3be6b  int.1/nugetgo.github.com.stretchr.testify.nupkg
771da7ba3111b76836d9c4b7ef9f3935447cf9a171fd8cf9b3264ccba08bd340  release/nugetgo.github.com.stretchr.testify.nupkg
```
