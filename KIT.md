# nugetgo.github.com.inconshreveable.mousetrap 1.1.0 rev 5: the wave kit

`github.com/inconshreveable/mousetrap` v1.1.0, built against go.* 1.26.12.2, packed by C2 on 2026-12-28 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `6479066e95b5208b8aef4e6284908ab106e13541`: the go.* 1.26.12.2 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-04dc0744182c19af`, `go2cs.release=1.26.12.2`: the published tool, package go2cs 1.26.12.2 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | no Go tests: five hosted behavior rows (os-matrix run 52195380574, from claude/c2-nugetgo-wave at T), outputs equal on win-x64, linux-x64, linux-arm64, osx-x64 and osx-arm64, each bound by the release pack to the bytes it packs for its RID; read from the rehearsal package on ref claude/c2-nugetgo-1261202-mousetrap-int1 (`4e35a9aeda`, package sha256 bc5b3357753b94bcbd87841661238b64c000951f575024848cedc391f525f270). Binary compatibility: CLEAN -- 6 asset(s) compared with the previous revision by apicompat 10.0.403 |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2026-12-28 on linux-x64 with the package nugetgo.github.com.inconshreveable.mousetrap 1.1.0 rev 5-int.1, prints what the page shows |
| Assets | per platform: linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.2`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.2, 1.27.0); closure: every go.* package restored is the published 1.26.12.2 |
| Conversion repository | mousetrap-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
bc5b3357753b94bcbd87841661238b64c000951f575024848cedc391f525f270  int.1/nugetgo.github.com.inconshreveable.mousetrap.nupkg
89681b528f996b8a3e112ddc2c2451a3c861f7ac35e80486090aeeb90194717b  release/nugetgo.github.com.inconshreveable.mousetrap.nupkg
```
