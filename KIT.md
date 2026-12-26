# nugetgo.golang.org.x.sync 0.19.0 rev 5: the wave kit

`golang.org/x/sync` v0.19.0, rebuilt against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version ("1.6.0 rev 5"); the READMEs under `conversion/` spell it in full (COORD ruling A, 2026-11-20).

| | |
|:--|:--|
| T | go2cs `a2444c05cebf5dae77ee75b2a5904d65fea2784f`: the go.* 1.26.12.1 record commit |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from T |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `golang.org/x/sync/errgroup` 5 + 0; `golang.org/x/sync/semaphore` 7 + 1; `golang.org/x/sync/singleflight` 12 + 0; `golang.org/x/sync/syncmap` 3 + 0: the module table's Expect, MET. Binary compatibility: baseline 0.19.0 rev 4 built below the break floor 1.26.12.1 (go.lib [1.26.11.1, 1.27.0)): not compared (reported, not gated) |
| Fresh copy | 4 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/sync-cs`, tag `nuget-` plus the package version (rev 5; the previous kit's tag carries rev 4) |

`conversion/` is the conversion commit (runbook 4.5): the module tree as the release pack left it, the root build files, the root README, and
the license file, VALIDATION.md and proof pages taken out of the release package byte for byte. The file list equals the previous wave's kit, file for file. `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
10f7fa7f6044e3b18bcf2a57c21263e50d2130cffe4af9598bf3e2eac43c3854  int.1/nugetgo.golang.org.x.sync.nupkg
53129ebf85f0c35c0fbfc5bff21c1e71a227aaa1601478a40fa1529f90f474e9  release/nugetgo.golang.org.x.sync.nupkg
```
