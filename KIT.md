# nugetgo.github.com.spf13.pflag 1.0.9 rev 5: the wave kit

`github.com/spf13/pflag` v1.0.9, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/spf13/pflag` 177 + 0: the module table's Expect, MET. Binary compatibility: baseline 1.0.9 rev 4 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/pflag-cs`, tag `nuget-` plus the package version (rev 5; the previous kit's tag carries rev 4) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list differs from the previous wave's kit: new pflag/package_init.cs. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
a53bcbf1d1f54e2a08b66c06d35b6fe8d8759261f3d72b5d2e1829fcc7a608df  int.1/nugetgo.github.com.spf13.pflag.nupkg
e4bedf6457979ece5c3aca26255a344cfafef8d0bfc2e554391fd1670c5f54b6  release/nugetgo.github.com.spf13.pflag.nupkg
```
