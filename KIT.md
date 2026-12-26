# nugetgo.github.com.spf13.cobra 1.10.2 rev 4: the wave kit

`github.com/spf13/cobra` v1.10.2, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/spf13/cobra` 405 + 0; `github.com/spf13/cobra/doc` 19 + 0: the module table's Expect, MET. Binary compatibility: baseline 1.10.2 rev 3 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Edges | `nugetgo.github.com.inconshreveable.mousetrap` 1.1.0 rev 4, `nugetgo.github.com.spf13.pflag` 1.0.9 rev 5, as a bare minimum; packed from a local folder feed with their release candidates beside the go.* packages |
| Conversion repository | `ritchiecarroll/cobra-cs`, tag `nuget-` plus the package version (rev 4; the previous kit's tag carries rev 3) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list differs from the previous wave's kit: new pkg/github.com/spf13/pflag/package_init.cs. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
943786d7a2ce253cf1b11a6d69afbbf0a326c99bae9eeae2a5ddba2c4ce614ea  int.1/nugetgo.github.com.spf13.cobra.nupkg
3bdb56596d030b087292982010ad7f0ba3b05024d26646d93fd5334767b69839  release/nugetgo.github.com.spf13.cobra.nupkg
```
