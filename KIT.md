# nugetgo.github.com.go-sql-driver.mysql 1.10.0 rev 0: the wave kit

`github.com/go-sql-driver/mysql` v1.10.0, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host, over the validation of os-matrix run 52205827897 (stage nugetgo-repack, a hosted ubuntu runner beside its MySQL 8.4.13). A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `9d02a5575833e03260c5f3358eff15e8f8760346`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit, there and here |
| Tools | go1.26.12, pwsh 7.6.11, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/go-sql-driver/mysql` 397 + 0: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run the record beside the parts, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Edges | `nugetgo.filippo.io.edwards25519` 1.2.0 rev 1, as a bare minimum; packed from a local folder feed with their release candidates |
| Conversion repository | mysql-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
cf612e38aa88d20395a0a109044f977e331a004745d0a97e47702dacdb901b9e  int.1/nugetgo.github.com.go-sql-driver.mysql.nupkg
ab4e90100bdb18aad35feec30b07e9f15520e5ca2ceed5533e6b83ad2370980d  release/nugetgo.github.com.go-sql-driver.mysql.nupkg
```
