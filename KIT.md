# nugetgo.github.com.gorilla.websocket 1.5.3: the kit of a first package

`github.com/gorilla/websocket` v1.5.3, a new package ID, against go.* 1.26.12.1, packed by C2 on 2026-12-26 on a linux/amd64 cloud host (docs/PLAN-nugetgo-new-modules.md).

| | |
|:--|:--|
| T | go2cs `6c5c6260a9574596af1f6b64d842f84748071575`: the go.* 1.26.12.1 record commit, documents, and the pack's tools; src/core and src/gen are the record's |
| G | `go2cs.converter=exe-1559feb424d97d54`, `go2cs.release=1.26.12.1`, built from the record commit |
| Tools | go1.26.12, pwsh 7.5.4, and .NET SDK 10.0.405 (linux-x64) |
| Proof | `github.com/gorilla/websocket` 60 + 0: the module table's Expect, MET; 2 of these fail in Go as well, and the page says so. Binary compatibility: a first revision has no baseline |
| Assets | one neutral set; one assembly |
| Legal | LICENSE, byte for byte the upstream's, in the package and in `conversion/` |
| Fresh copy | 1 packed project(s) build from `conversion/` with `-p:GoStdLibVersion=1.26.12.1`; each dll's version, copyright and company equal the packed one's |
| Ranges | every go.* dependency at [1.26.12.1, 1.27.0); closure: every go.* package restored is the published 1.26.12.1 |
| Conversion repository | `ritchiecarroll/gorilla-websocket-cs`, TO BE CREATED; tag `nuget-1.5.3` |

`conversion/` is the conversion commit (runbook 4.5). `nupkg/` holds the unsigned rehearsal (`int.1/`) and release candidate (`release/`); their SHA-256:

```
ee330089ec74c2cd6d593f019d2f22edec3b83c5da0785fb3023ecaead096efa  int.1/nugetgo.github.com.gorilla.websocket.nupkg
5e8241dbc412b51df42d8f30afaf46f507ee1698941f4ec2626ed75a953996bb  release/nugetgo.github.com.gorilla.websocket.nupkg
```
