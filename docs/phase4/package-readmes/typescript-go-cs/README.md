# typescript-go-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-577_of_577_match,_4_packages-brightgreen?logo=go)](TESTS.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@master-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/typescript-go-cs)
[![Go module](https://img.shields.io/badge/Go_module-@ba29a56299-00ADD8?logo=go)](https://github.com/microsoft/TypeScript/commit/ba29a562991ceb942481e2a00810b4e5e4062e52) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

TypeScript's native Go port (the `tsc` module of [microsoft/TypeScript](https://github.com/microsoft/TypeScript))
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and run against the native Go build's own outputs.
It is pinned to the last TypeScript commit before TypeScript moved to Go 1.27, and moves forward when go2cs does.

> [!IMPORTANT]
> **This is a work in progress, and a proof of what go2cs can do, i.e., produce operational .NET code transpiled from Go
> source, here a large real-world Go program: TypeScript's own compiler, type checker and emitter. The code in this
> repository is _not_ intended to replace the official TypeScript compiler.** To compile
> TypeScript, use the official [TypeScript](https://www.typescriptlang.org/) toolchain. This repository is not
> affiliated with or endorsed by Microsoft or the TypeScript team. TypeScript is a trademark of Microsoft; its name is
> used here only to say what was converted.

## Install

There is no NuGet package. The repository has everything but the Go standard library, which the build takes from
nuget.org:

```
git clone https://github.com/ritchiecarroll/typescript-go-cs
cd typescript-go-cs
```

Building needs the .NET 10 SDK.

## Example

The type checker, on a small file with three errors, [samples/check.ts](samples/check.ts):

```ts
let x: number = "a";

function len(s: string): number { return s.length; }
const y: string = len("hi");

interface Point { x: number; y: number }
const p: Point = { x: 1, y: "2" };
```

```
dotnet build src/github.com/microsoft/TypeScript/tsc/cmd/checkdemo/checkdemo.csproj -c Release -p:GoStdLibVersion=1.26.12.1
dotnet run --project src/github.com/microsoft/TypeScript/tsc/cmd/checkdemo/checkdemo.csproj -c Release -p:GoStdLibVersion=1.26.12.1 -- samples/check.ts
```

It prints (run on linux/amd64 on 2026-12-27; the build took 5 minutes on 4 cores):

```text
file check.ts (181 bytes)
semantic TS2322 /main.ts [4,+1] Type 'string' is not assignable to type 'number'.
semantic TS2322 /main.ts [81,+1] Type 'number' is not assignable to type 'string'.
semantic TS2322 /main.ts [171,+1] Type 'string' is not assignable to type 'number'.
files 83
```

The same two commands build and run `parsedemo`, `emitdemo` (one or more `.ts` files) and `mfdemo` (one or more
project directories). [PROOF.md](PROOF.md) shows how to run each comparison.

## What was tested

The numbers below are measured, not projected. They come from go2cs 1.26.12.1 (go2cs commit `a6dc9887b8`), built from
its source tree and compared against go1.26.12, on linux/amd64 on 2026-12-26. The builds, the parse comparison and the
demos were repeated against the go.* 1.26.12.1 packages.
Every comparison is byte-for-byte against the native Go build of the same TypeScript source; [PROOF.md](PROOF.md) has
the method and both sides' outputs.

| What runs, converted to C# | Result |
|---|---|
| Parse: a corpus of 17,422 source files drawn from TypeScript's own tests | **17,422 of 17,422** identical to native |
| Type-check: TypeScript's compiler test units, one at a time | **7,404 of 7,404** identical |
| Emit: the same compiler test units (JavaScript, declaration files and emit diagnostics) | **7,404 of 7,404** identical |
| The parse, type-check and emit demos | identical |
| Two multi-file `tsconfig` projects (diagnostics and every output file) | identical |

On windows/amd64 the converted TypeScript code builds, 143 of 143 projects, at go2cs commit `35cdde844d`, before the
release; the comparisons in the table are linux/amd64.

How it was measured:

- **Source:** TypeScript at commit
  [`ba29a562991ceb942481e2a00810b4e5e4062e52`](https://github.com/microsoft/TypeScript/commit/ba29a562991ceb942481e2a00810b4e5e4062e52)
  (Go module `github.com/microsoft/TypeScript/tsc`, `go 1.26.0`).
- **Line endings:** every input file uses LF.
- **One change to TypeScript's `go.mod`:** `github.com/zeebo/xxh3` is replaced by a fork kept in the go2cs repository.
  The fork is xxh3 v1.1.0 with its `unsafe` memory views removed, and it computes the same hashes bit for bit. go2cs
  cannot yet convert those views; a planned go2cs change removes the need for the fork.
- **No hand edits:** none of the converted C# is edited by hand.

TypeScript's own Go tests, converted to C# and run against native `go test`, are tracked in [TESTS.md](TESTS.md): the
unit tests of four compiler packages match native on linux/amd64 at go2cs 1.26.12.1's commit, and on windows/amd64
at an earlier go2cs commit. macOS has not been run.

## Versions

| | |
|:--|:--|
| TypeScript | commit `ba29a56299`, Go module `github.com/microsoft/TypeScript/tsc` |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

## Differences and limits

Performance parity is not a _current_ goal of go2cs, nor of this proof (see the
[FAQ](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). go2cs brings Go code to .NET with behavioral
parity first, while keeping the converted code close to the Go it came from; performance passes come later. Expect
the converted TypeScript code to run slower in .NET than the native Go build. Measured times, and where the time goes,
are in [PERFORMANCE.md](PERFORMANCE.md).

The demo projects turn on server garbage collection with dynamic adaptation off. That makes type-check faster and uses
more memory; go2cs's [tuning guide](https://go2cs.net/Tuning.html) explains the setting.

- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later.
- macOS has not been run. The comparisons are from linux/amd64.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

### What is not covered

- the language service and its LSP server
- `cmd/tsc`, the command-line compiler
- watch mode
- `internal/ls`, `internal/ls/lsconv`, `internal/ls/autoimport`, `internal/project` and `internal/fourslash`, which
  earlier go2cs releases refused. go2cs 1.26.12.1 converts them and they build; they are not on the parse, type-check or
  emit path measured above, and they are not in this repository.

## What is converted

| Path | What it is |
|:--|:--|
| `src/github.com/microsoft/TypeScript/tsc/internal/…` | The 48 TypeScript packages the four demos need, converted by go2cs. Do not edit them: change the Go and convert again. |
| `src/github.com/microsoft/TypeScript/tsc/cmd/…` | The four demos, converted. Their Go sources are under `go/cmd/`. |
| `pkg/…` | The 12 third-party Go packages they import, converted, each module with its own license at its root. |
| `go/` | The Go sources this project added: the four demos and the corpus extractor. They are not part of TypeScript. |
| `samples/`, `proof/` | The demo inputs, the harness and its measured outputs. |
| `LICENSE`, `NOTICE.txt` | TypeScript's Apache-2.0 license and its notices, verbatim. |
| `MODIFICATIONS.md` | What was changed and what was added, as the license requires. |

## Convert it yourself

The conversion runs on the Go sources of TypeScript at the commit above, with the four demos of [go/](go/) added and
the one change to `go.mod` made. [MODIFICATIONS.md](MODIFICATIONS.md) lists what was changed and added. The command is
`go2cs -recurse=nuget`, with the go2cs tool 1.26.12.1 (`dotnet tool install -g go2cs --version 1.26.12.1`), Go 1.26.12
and the .NET 10 SDK.

## Provenance

- **Converted:** with `go2cs -recurse=nuget`, go2cs 1.26.12.1 (commit `a6dc9887b8`).
- **Built:** from that commit's source tree, and against go.* `1.26.12.1`, with the .NET SDK 10.0.405.
- **Compared:** against go1.26.12 building the same Go sources, unmodified.

## License and thanks

- TypeScript is licensed under the Apache License 2.0. The converted code carries TypeScript's license
  ([LICENSE](LICENSE)) and [NOTICE.txt](NOTICE.txt) verbatim, each third-party Go module's license at its root under
  `pkg/`, and [MODIFICATIONS.md](MODIFICATIONS.md), the record of every change made to the source.
- go2cs, the converter, is licensed separately; see its repository.

The compiler is the work of the TypeScript team at Microsoft and its contributors. Thank you.
