# nugetgo.github.com.ritchiecarroll.hashset 1.0.0 rev 7: the wave kit

`github.com/ritchiecarroll/hashset` v1.0.0, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/ritchiecarroll/hashset` 37 + 0: the module table's Expect, MET. Binary compatibility: baseline 1.0.0 rev 6 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/hashset-cs`, tag `nuget-` plus the package version (rev 7; the previous kit's tag carries rev 6) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list equals the previous wave's kit, file for file. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
cda8aa2052e640beeae11e2b2a3fd5eb15abe3eef27295469f202411d028bcbc  int.1/nugetgo.github.com.ritchiecarroll.hashset.nupkg
e2ffcbc96f182b6453688e3fe42af6657e11b1e772198cccbf725627d11d50e3  release/nugetgo.github.com.ritchiecarroll.hashset.nupkg
```
