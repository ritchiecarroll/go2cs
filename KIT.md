# nugetgo.github.com.BurntSushi.toml 1.6.0: the kit of a first package

`github.com/BurntSushi/toml` v1.6.0, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-27 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `66656040ac909efb3c6c41a3cba6e416f32dd685`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-442787034179fdf2`, `go2cs.release=1.26.12.1`, built from `claude/c2-disclosure-failing-child` 857cb56361: its converter sources are the record's but for the comparison of tests and a help text. The published go2cs 1.26.12.1 converts this module to the same files; compared one by one, they differ alone where a file names the converter: the input digests and the module lock |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/BurntSushi/toml` 1174 + 1: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 3 assemblies, one for each package of the module: `github.com.BurntSushi.toml`, `github.com.BurntSushi.toml.internal`, `github.com.BurntSushi.toml.internal.tag` |
| Legal | COPYING, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 3 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/toml-cs`, TO BE CREATED; tag `nuget-1.6.0` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
ef8391ddfe07c243a59743082774d6ffa6623afab572db668ac16c1f84dd5ebe  int.1/nugetgo.github.com.BurntSushi.toml.nupkg
f88085e794fdab5576447e6ee921ea4849518cfceb91736f5844caeb3118c30f  release/nugetgo.github.com.BurntSushi.toml.nupkg
```
