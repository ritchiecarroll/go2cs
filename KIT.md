# nugetgo.github.com.BurntSushi.toml 1.6.0 rev 1: the wave kit

`github.com/BurntSushi/toml` v1.6.0, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `87b4f38f25335bacb73511ae265ff72f8169fa9c`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/BurntSushi/toml` 1174 + 1: the module table's Expect, MET. Binary compatibility: CLEAN -- 18 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.github.com.BurntSushi.toml 1.6.0 rev 1-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 3 assemblies |
| Fresh copy | 3 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Conversion repository | toml-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
a19a221306eb682d719f2f9f00f1094ced6def767ad4029f8e1bf4c5b029aa16  int.1/nugetgo.github.com.BurntSushi.toml.nupkg
fe3b4d7f000a3fd5de298dc1a8599f029163e9235c45ad74562e9f7897d3c3ac  release/nugetgo.github.com.BurntSushi.toml.nupkg
```
