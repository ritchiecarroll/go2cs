# C2's probe programs

Programs written by hand while a fault of go2cs was looked for or cured, December 2026. Each is a small Go program that
prints what it finds. It is right when the converted program prints what Go prints and ends with the same exit code.
There is no generator of random programs here.

## Run them

`compare.sh <out-dir> [program...]` converts, builds and runs each program below `programs/` and compares it with Go. It
needs bash, Go, the .NET SDK and a go2cs converter, and it was used on Linux only. One of two libraries:

```
GO2CS=<go2cs> GO2CSROOT=<clone>/src ./compare.sh <out-dir>
GO2CS=<go2cs> GO2CSFEED=<folder of go.* packages> GO2CSVERSION=<their version> ./compare.sh <out-dir> q4 q5
```

It writes one line for each program: `EQUAL`, `DIFFERS`, `NO-BUILD`, `NO-CONVERT`, or `NO-GO` when Go itself does not build
it. With the packages, no published `nugetgo` package is used (`-nuget-map off`), so the modules a program needs are
converted too.

## What the names mean

| Names | What they try |
|---|---|
| `j85` to `j155`, `k305`, `k436*` | the items of those numbers on the January list of 2026-12: masks and constants past 64 bits, unnamed structs shared between packages, `&*p`, a deferred call with a defined bool or string, an untyped constant beside an `any`, a generic interface over an unnamed struct |
| `q1` to `q9` | J96 and J97: unnamed interfaces in `make`, `new` and `append`; names that are C# words or predeclared types; a type over `unsafe.Pointer`; a type over another package's struct of arrays |
| `n111` to `n115`, `n210`, `n265` | the short examples of the 1.26.12.1 release notes. With 1.26.11.1 most lines differ from Go's: that is what the notes say |
| `m*` | a short program over a module that did not build: caddy's core, cni, docker's archive, flock, fsutil, netlink, go-openapi/spec, moq's generated mocks |
| `r*` | a short program over a module, or a reflect or runtime question: backoff, bbolt, miekg/dns, fiber, gin, gorm, go-hclog, the AWS SDK, gopher-lua |
| `slice*`, `full*`, `append*`, `hdr*` | slices of named types, slice expressions with three indexes, headers read through `unsafe` |
| `defer*`, `fallsw*`, `localt*`, `lab1`, `golit` | deferred calls, `fallthrough`, types declared in functions, labels, `go` with a func literal |
| the others | one form each; the name says which |

`moqt` needs the mocks that moq v0.5.3 writes; `compare.sh` generates them (it takes them from the network).

## Caddy as a server

`caddy-server/server` is a program over caddy v2.11.9 with its HTTP server, file server, compression, headers, rewrite and
reverse proxy: 736 packages. It reads a JSON config and serves until its standard input closes.
`caddy-server/driver` starts an upstream and two of these servers with one config, sends both the same raw requests, and
compares the status, all headers and the body: 104 requests one by one, 400 with 50 at once, the 104 again.

```
driver <empty-dir> <server built by go> <server built by go>       # the control: 0 differ
driver <empty-dir> <server built by go> <converted server's .dll>
```

It leaves out what is random in Go too: the value of `Date`, ports, caddy's nonces, error ids and multipart boundaries, and
the compressed size of proxied and browse answers, whose unpacked bodies are compared. It uses the ports 18010, 18011,
18020, 18021 and 18099, and expects none on 18098.

## Last results

2026-12-25, linux-x64, under the JIT, the converter of 1e78772c53 and the packages 1.26.12.1-ci.51687992725: 128 of the 136
programs are EQUAL, and the caddy server answers all 608 requests as Go's does. The other eight are known:

| Program | What it does | Why |
|---|---|---|
| `hdr1`, `hdr2`, `hdr3`, `hdr5` | DIFFERS | an interface's data word is stored alone and points at a value that does not fit its type: Known issues, "An interface's Type and Data words through `unsafe` have four limits" |
| `mspec` | DIFFERS | go-openapi/core has assembly of its own (`cpuid`), and its first call throws: Limitations, "Hand-written assembly". `mspec21` uses an older version of the module |
| `n114` | DIFFERS in line 315 | a pointer to an unnamed struct over a type parameter, in a program that has an array as a type argument elsewhere. `n114b` is the same without the array, and EQUAL |
| `k305` | NO-BUILD (CS0305) | a generic interface whose method returns an unnamed struct over its type parameter |
| `k436` | NO-BUILD (CS1503) | unnamed structs over a type parameter as parameters, results and methods of generic code |

`k305` and `k436` do not build with 1.26.11.1 either.
