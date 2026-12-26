# nugetgo.github.com.golang-jwt.jwt.v5 5.3.1 rev 5: the wave kit

`github.com/golang-jwt/jwt/v5` v5.3.1, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/golang-jwt/jwt/v5` 186 + 0; `github.com/golang-jwt/jwt/v5/request` 3 + 0: the module table's Expect, MET. Binary compatibility: baseline 5.3.1 rev 4 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 2 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/jwt-cs`, tag `nuget-` plus the package version (rev 5; the previous kit's tag carries rev 4) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list differs from the previous wave's kit: new jwt/cmd/jwt/package_init.cs, jwt/package_init.cs. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
324872f81f96b1653c4780ac5c25f69a5ad0b649deab1593cedcd0854b89ff40  int.1/nugetgo.github.com.golang-jwt.jwt.v5.nupkg
a7bec3774815a20b59390b8adedd7cbb6dd9787dc95abccdb81647c832bd4f27  release/nugetgo.github.com.golang-jwt.jwt.v5.nupkg
```
