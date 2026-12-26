# nugetgo.github.com.inconshreveable.mousetrap 1.1.0 rev 4: the wave kit

`github.com/inconshreveable/mousetrap` v1.1.0, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | no Go tests: five hosted behavior rows (os-matrix run 51991984284, from master at T), outputs equal on win-x64, linux-x64, linux-arm64, osx-x64 and osx-arm64, each bound by the release pack to the bytes it packs for its RID; read from the rehearsal package on ref claude/c2-nugetgo-1261201-mousetrap-int1 (`5c834ceb46`, package sha256 ff3938e1b6510fab91443d20182cae2316426c67cf74a64a69079d274051ff6b). Binary compatibility: baseline 1.1.0 rev 3 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/mousetrap-cs`, tag `nuget-` plus the package version (rev 4; the previous kit's tag carries rev 3) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list equals the previous wave's kit, file for file. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
ff3938e1b6510fab91443d20182cae2316426c67cf74a64a69079d274051ff6b  int.1/nugetgo.github.com.inconshreveable.mousetrap.nupkg
57f278e3c74595fe0c80c261accf5f328670bdb5be2bc47eb21e3ea3ada1b0e5  release/nugetgo.github.com.inconshreveable.mousetrap.nupkg
```
