# nugetgo.github.com.cespare.xxhash.v2 2.3.0 rev 0: the wave kit

`github.com/cespare/xxhash/v2` v2.3.0, built against go.* 1.26.12.3, packed by C2 on 2027-01-01 on a linux/amd64 cloud host. A package version is written here as the module's version and its revision, the fourth part of the NuGet version (rev 0 has none).

| | |
|:--|:--|
| T | go2cs `7efd3ff379b17cec1785179aeb5134fa5247b146`: the go.* 1.26.12.3 record commit and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-5445d02cb850bb97`, `go2cs.release=1.26.12.3`: the published tool, package go2cs 1.26.12.3 from nuget.org, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/cespare/xxhash/v2` 153 + 6: the module table's Expect, MET. Binary compatibility: a first revision has no baseline |
| Pages | both in the form (NugetgoPages.psm1); the example out of the package page, run 2027-01-01 on linux-x64 with the package nugetgo.github.com.cespare.xxhash.v2 2.3.0-int.1, prints what the page shows |
| Assets | one neutral set; 1 assembly |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.3`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.3, 1.27.0); closure: every go.* package restored is the published 1.26.12.3 |
| Conversion repository | xxhash-cs, tag `nuget-` plus the package version |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
3757d0114cc7d5f2533234a61ead712efaf9a7480633b766a30567aeec089c6e  int.1/nugetgo.github.com.cespare.xxhash.v2.nupkg
056f1518f8af4b031328c0000cfa7f41b3c789d626bcf0c4ca20eff516f4111c  release/nugetgo.github.com.cespare.xxhash.v2.nupkg
```
