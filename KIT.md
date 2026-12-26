# nugetgo.github.com.itchyny.gojq 0.12.19 rev 2: the wave kit

`github.com/itchyny/gojq` v0.12.19, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/itchyny/gojq` 164 + 0; `github.com/itchyny/gojq/cli` 914 + 0: the module table's Expect, MET. Binary compatibility: baseline 0.12.19 rev 1 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Edges | `nugetgo.github.com.itchyny.timefmt-go` 0.1.8 rev 2, as a bare minimum; packed from a local folder feed with their release candidates beside the go.* packages |
| Conversion repository | `ritchiecarroll/gojq-cs`, tag `nuget-` plus the package version (rev 2; the previous kit's tag carries rev 1) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list differs from the previous wave's kit: new src/github.com/itchyny/gojq/cli/package_init.cs, src/github.com/itchyny/gojq/cmd/gojq/package_init.cs, src/github.com/itchyny/gojq/package_init.cs. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
ce74c4946d03d848a0b533fe684d6b3c19e21b68e659a1ba9f0ae3ee6d28e45f  int.1/nugetgo.github.com.itchyny.gojq.nupkg
60eba5ba45375cc0b5701ff7be57e9fc890aab698f820839b3e987ae5de93600  release/nugetgo.github.com.itchyny.gojq.nupkg
```
