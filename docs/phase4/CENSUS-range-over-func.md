# CENSUS: range-over-func loops, sorted by the direct form's exceptions

> **Record**, point-in-time (2026-11-29, P1). Measurement only: no converter, golib or generator source changes.
> Asked by COORD 2026-11-29 for G's design `docs/phase4/DESIGN-range-over-func-direct.md` (branch
> `claude/g-iter-typeswitch-design` at `f4fccbb1bf`), sections 4 and 6. Read at master `ca3af91e62`, Go 1.26.11.
> TypeScript: `microsoft/TypeScript` `tsc/` at `ba29a562991ceb942481e2a00810b4e5e4062e52`, the commit
> typescript-go-cs converts.

## 1. Answer

- **No production loop anywhere has a `defer` in its body (exception a).** The only twelve defer sites are in
  `cmd/compile/internal/rangefunc/rangefunc_test.go`, the oracle section 2 names. They are there because they
  test Go's `deferrangefunc`.
- **The exception for a body that can park (b) is rare: 7 sites in all, 2 of them production.** The standard
  library has 5, all in tests, and each parks through `testing.T.Run` or `testing.B.Run`. TypeScript has 1 and
  `cmd/dist` has 1. The behavioral corpus has none. Exception (b) matters only in a twinned (M:N) build; a plain
  build takes the direct form for every one of these.
- **The production exits are `break`, `continue` and `return` only.** No production site in the standard library,
  TypeScript or the behavioral corpus uses a labeled `break`/`continue` or a `goto` out of the loop body. Every
  such exit in the census is in the oracle test, so the ported oracle rows are what will exercise them.
- **Rule 4 (a pointer receiver captured by the body): 3 sites in the standard library and 35 in TypeScript.** Each
  of these moves from the `ref` receiver form to the box form under the direct lowering, so the seat's A/B needs
  one method of this shape.

## 2. Counts per tier

A site counts in the first tier that holds: (a) a `defer` in the body, else (b) a body that reaches a park
through a static path, else direct-lowerable.

| Corpus | Sites | Production | Tests | (a) defer | (b) can park | direct | of direct: dynamic call | pointer receiver |
|:--|--:|--:|--:|--:|--:|--:|--:|--:|
| standard library (GOROOT/src minus cmd) | 139 | 34 | 105 | 0 (0) | 5 (0) | 134 (34) | 97 | 3 |
| TypeScript tsc module | 152 | 140 | 12 | 0 (0) | 1 (1) | 151 (139) | 82 | 35 |
| behavioral corpus | 5 | 5 | 0 | 0 (0) | 0 (0) | 5 (5) | 3 | 0 |
| GOROOT/src/cmd (not converted) | 173 | 51 | 122 | 12 (0) | 1 (1) | 160 (50) | 93 | 11 |

The tier columns read "all (production)". "Dynamic call" counts direct-lowerable bodies that reach a call through
a func value or an interface method, directly or through a static callee. Such a body parks only if that target
parks, so these are an upper bound on what exception (b) could add in a twinned build. In a plain build they do
not matter.

## 3. Exits out of the loop body

Counts of sites that take each exit at least once. A site can take several, so the rows do not add up to the
site count. "None" means the body only falls off the end, which lowers to `return true`.

| Exit | std | std production | TypeScript | TS production | behavioral | cmd | cmd production |
|:--|--:|--:|--:|--:|--:|--:|--:|
| none | 98 | 15 | 87 | 79 | 4 | 26 | 11 |
| `break` | 10 | 4 | 12 | 9 | 1 | 63 | 11 |
| `continue` | 23 | 8 | 23 | 22 | 0 | 43 | 27 |
| `return` | 16 | 11 | 38 | 38 | 0 | 39 | 20 |
| `labeled break` | 0 | 0 | 0 | 0 | 0 | 21 | 0 |
| `labeled continue` | 0 | 0 | 0 | 0 | 0 | 15 | 0 |
| `goto` | 0 | 0 | 0 | 0 | 0 | 9 | 0 |

`break` and `continue` count a label that names the loop itself as the plain exit (20 such sites, all in
`cmd`). "Labeled" counts only a label on an enclosing statement outside the body. `goto` counts only a jump to a
label outside the body. Nesting: 6 standard library sites, 1 TypeScript site and 61 `cmd` sites sit inside
another range-over-func loop, which is section 3's propagation case.

## 4. How it was measured

- **Instrument.** A Go program over `golang.org/x/tools/go/packages` (v0.52.0) and `go/types`. It loads every
  package with syntax and type information, including test variants. A range statement is range-over-func when the
  core type of its range expression is a function signature. That includes a type parameter whose constraint has
  a func core type. Each site is read from its package's plain variant, or from the test variant for `_test.go`
  files, and is counted once by file and line.
- **(a) defer.** A `defer` statement anywhere in the loop body, including the bodies of nested loops, but not
  inside a func literal. Go registers such a defer on the enclosing function's frame.
- **(b) can park.** A park is a channel send, a channel receive, a `select` with no `default`, a range over a
  channel, `time.Sleep`, `(*sync.WaitGroup).Wait`, `(*sync.Cond).Wait` or `runtime.Gosched`. sync's locks are
  left out because their twin is weak and never makes a caller a twin (`TwinGenerator.ParkCuts.cs`).
  - A body parks when it holds a park, or when it calls a function that reaches one through statically resolved
    calls. Calls are followed through every loaded package except `runtime`, `internal/runtime/...`, `sync`,
    `sync/atomic`, `internal/sync`, `time` and `iter`, whose blocking members are the seeds above.
  - Not counted: func literals (they run only when called), `go` statements (the call runs on another
    goroutine), and a send or receive inside a select clause's own case (the select is judged as a whole).
  - A call through a func value or an interface method is the "dynamic" reading, never (b). It includes a nested
    range-over-func loop's call to its seq.
  - This follows Go's semantics. It approximates TwinGenerator, which decides twins over the emitted C# with its own
    tables, so a twinned build may differ at the edges.
- **Exits.** Each `break`, `continue`, `return` and `goto` in the body, not inside a func literal, is resolved to
  its target. Unlabeled `break` and `continue` that target an inner `for`, `range`, `switch` or `select` (for
  `break`), or an inner loop (for `continue`), stay internal. A labeled branch whose label is inside the body
  stays internal.
- **Pointer receiver.** The enclosing method has a pointer receiver and the body names it.
- **Platforms.** The standard library is loaded for linux, windows and darwin on amd64 and the sites are merged
  (133 on all three, 6 in a GOOS-specific file). TypeScript is loaded for the same three (152 sites on each).
  `cmd` is loaded for linux only. None of these loads has a package error. The behavioral corpus is loaded for
  the three GOOS through one `go.work` over its 1,112 modules. Each GOOS has packages that do not type-check (9, 7
  and 10, each a program written for another platform), and none fails on all three.
- **Checks on the instrument.** A fixture of seven functions planted every exit kind, a defer, a static park, a
  `select` with and without `default`, a dynamic call, a pointer receiver, a nested loop and a generic seq. Each
  read as planted. The first full run counted a receive inside a select-with-default clause as a park. A `select`
  case added to the fixture then showed it, and the counts here are after that fix.
  - Second instrument: the emitted corpus. The committed production C# carries 33 distinct
    `range<…>(….Invoke)` loops, counting a per-GOOS copy once. The census finds 34 production sites. The extra one
    is `testing/testing.go`'s `parseCpuList`, which is not emitted because `testing` is hand-owned. Per package,
    the two lists agree.
- **Not covered.** `GOROOT/test` (the compiler's own test programs), arm64-only files, and the `ref` local
  captures section 6 also lists. Ref locals are a converter decision that a Go-level census cannot see; the
  pointer-receiver column is the part of rule 4 it can.

## 5. Sites

"Park reading" gives the first park found, or the first dynamic call, and the callee it was reached through.
"Tests" marks `_test.go` files.

### 5.1 Standard library

| Tier | Site | Function | Seq | Exits | Park reading | Notes |
|:--|:--|:--|:--|:--|:--|:--|
| b | `os/root_test.go:2150` | `runRootMultiTest` | call `iter.Seq[os_test.testFileDesc]` | none | static: via (*testing.T).Run: chan receive | test |
| b | `os/root_test.go:2174` | `runRootMultiTest2` | call `iter.Seq[os_test.testFileDesc]` | none | static: via (*testing.T).Run: chan receive | test |
| b | `os/root_test.go:2175` | `runRootMultiTest2` | call `iter.Seq[os_test.testFileDesc]` | continue | static: via (*testing.T).Run: chan receive | test, nested 1 |
| b | `reflect/benchmark_test.go:149` | `BenchmarkIsZero` | call `iter.Seq2[reflect.StructField, reflect.Value]` | none | static: via (*testing.B).Run: chan receive | test |
| b | `reflect/benchmark_test.go:176` | `BenchmarkSetZero` | call `iter.Seq2[reflect.StructField, reflect.Value]` | none | static: via (*testing.B).Run: chan receive | test |
| direct | `bytes/example_test.go:634` | `ExampleLines` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:646` | `ExampleSplitSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:659` | `ExampleSplitAfterSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:673` | `ExampleFieldsSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:679` | `ExampleFieldsSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:699` | `ExampleFieldsFuncSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/example_test.go:705` | `ExampleFieldsFuncSeq` | call `iter.Seq[[]byte]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `bytes/iter_test.go:14` | `BenchmarkSplitSeqEmptySeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `bytes/iter_test.go:22` | `BenchmarkSplitSeqSingleByteSeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `bytes/iter_test.go:30` | `BenchmarkSplitSeqMultiByteSeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `bytes/iter_test.go:37` | `BenchmarkSplitAfterSeqEmptySeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `bytes/iter_test.go:45` | `BenchmarkSplitAfterSeqSingleByteSeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `bytes/iter_test.go:53` | `BenchmarkSplitAfterSeqMultiByteSeparator` | call `iter.Seq[[]byte]` | none | no | test |
| direct | `compress/flate/example_test.go:178` | `func literal in Example_synchronization` | call `iter.Seq[string]` | none | dynamic: via flate.Writer).Write: call through func value step | test |
| direct | `crypto/crypto_test.go:132` | `func literal in TestDisallowedAssemblyInstructions` | call `iter.Seq[[]byte]` | none | dynamic: via (*regexp.Regexp).Match: call through interface method step | test |
| direct | `crypto/x509/verify.go:1274` | `policiesValid` | call `iter.Seq[*x509.policyGraphNode]` | none | no |  |
| direct | `go/ast/ast.go:140` | `(*CommentGroup).Text` | ident `iter.Seq[string]` | none | no |  |
| direct | `go/ast/ast.go:1133` | `generator` | call `iter.Seq[string]` | return | no |  |
| direct | `go/ast/example_test.go:160` | `ExamplePreorder` | call `iter.Seq[ast.Node]` | continue | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `go/ast/walk_test.go:31` | `TestPreorder_Break` | call `iter.Seq[ast.Node]` | break | no | test |
| direct | `go/build/build.go:1699` | `(*Context).saveCgo` | call `iter.Seq[string]` | continue, return | dynamic: via strings.TrimSpace: call through func value f | ptr receiver |
| direct | `go/build/constraint/expr.go:409` | `parsePlusBuildExpr` | call `iter.Seq[string]` | return | dynamic: nested range-over-func seq |  |
| direct | `go/build/constraint/expr.go:411` | `parsePlusBuildExpr` | call `iter.Seq[string]` | return | no | nested 1 |
| direct | `go/doc/example.go:496` | `hasIota` | call `iter.Seq[ast.Node]` | return | no |  |
| direct | `go/token/position_bench_test.go:63` | `func literal in BenchmarkFileSet_Position` | method value `func(yield func(*token.File) bool)` | break | no | test |
| direct | `go/token/serialize.go:54` | `(*FileSet).Write` | call `iter.Seq[*token.File]` | none | no |  |
| direct | `go/types/builtins.go:115` | `(*Checker).builtin` | call `iter.Seq2[types.Type, types.Type]` | break | dynamic: via types.Identical: call through interface method Underlying |  |
| direct | `go/types/builtins.go:378` | `(*Checker).builtin` | call `iter.Seq2[types.Type, types.Type]` | break | dynamic: via types.Identical: call through interface method Underlying |  |
| direct | `go/types/builtins.go:990` | `sliceElem` | call `iter.Seq2[types.Type, types.Type]` | return | dynamic: via types.Identical: call through interface method Underlying |  |
| direct | `go/types/example_test.go:138` | `ExampleMethodSet` | call `iter.Seq[*types.Selection]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `go/types/signature.go:76` | `NewSignatureType` | call `iter.Seq2[types.Type, types.Type]` | break | dynamic: call through interface method Underlying |  |
| direct | `go/types/under.go:81` | `commonUnder` | call `iter.Seq2[types.Type, types.Type]` | continue, return | dynamic: call through func value cond |  |
| direct | `internal/buildcfg/cfg.go:345` | `gowasm` | call `iter.Seq[string]` | none | dynamic: via fmt.Errorf: call through interface method String |  |
| direct | `internal/buildcfg/exp.go:118` | `ParseGOEXPERIMENT` | call `iter.Seq[string]` | continue, return | dynamic: call through func value set |  |
| direct | `internal/runtime/cgroup/line_reader_test.go:169` | `func literal in FuzzLineReader` | call `iter.Seq[string]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `internal/strconv/fp_test.go:103` | `TestFp` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `internal/strconv/fp_test.go:202` | `TestParseFloatTestdata` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `internal/strconv/fp_test.go:238` | `TestFormatFloatTestdata` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `internal/synctest/synctest_test.go:599` | `func literal in TestIteratorPush` | ident `func(yield func(time.Time) bool)` | break | no | test |
| direct | `internal/testenv/testenv.go:492` | `WriteImportcfg` | call `iter.Seq[string]` | continue | dynamic: call through interface method Fatalf |  |
| direct | `internal/trace/event.go:317` | `printStack` | ident `iter.Seq[trace.StackFrame]` | none | dynamic: via fmt.Fprintf: call through interface method Write |  |
| direct | `internal/trace/summary.go:424` | `(*Summarizer).Event` | call `iter.Seq[trace.StackFrame]` | none | no |  |
| direct | `internal/trace/trace_test.go:153` | `func literal in TestTraceCPUProfile` | call `iter.Seq[trace.StackFrame]` | none | dynamic: via fmt.Sprintf: call through interface method String | test |
| direct | `internal/trace/tracev2/events_test.go:26` | `TestSpecs` | call `iter.Seq[tracev2.EventType]` | continue | dynamic: via (*testing.common).Errorf: call through func value partial | test |
| direct | `internal/trace/traceviewer/mmu.go:72` | `requestUtilFlags` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/trace/traceviewer/mmu.go:122` | `(*mmu).HandlePlot` | call `iter.Seq[string]` | break | no |  |
| direct | `log/slog/slogtest_test.go:46` | `parseLines` | call `iter.Seq[[]byte]` | continue, return | dynamic: call through func value parse | test |
| direct | `maps/iter.go:51` | `Insert` | ident `iter.Seq2[K, V]` | none | no | generic |
| direct | `maps/iter_test.go:19` | `TestAll` | call `iter.Seq2[int, int]` | none | dynamic: via (*testing.common).Errorf: call through func value partial | test |
| direct | `maps/iter_test.go:42` | `TestKeys` | call `iter.Seq[int]` | none | no | test |
| direct | `maps/iter_test.go:62` | `TestValues` | call `iter.Seq[int]` | none | no | test |
| direct | `math/big/arith_test.go:56` | `testVV` | call `iter.Seq[[]big.Word]` | none | dynamic: nested range-over-func seq | test |
| direct | `math/big/arith_test.go:57` | `testVV` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test, nested 1 |
| direct | `math/big/arith_test.go:108` | `testVV2` | call `iter.Seq[[]big.Word]` | none | dynamic: nested range-over-func seq | test |
| direct | `math/big/arith_test.go:109` | `testVV2` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test, nested 1 |
| direct | `math/big/arith_test.go:171` | `testVW` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test |
| direct | `math/big/arith_test.go:236` | `testVWW` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test |
| direct | `math/big/arith_test.go:288` | `testVVU` | call `iter.Seq[[]big.Word]` | none | dynamic: nested range-over-func seq | test |
| direct | `math/big/arith_test.go:289` | `testVVU` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test, nested 1 |
| direct | `math/big/arith_test.go:341` | `testVVWW` | call `iter.Seq[[]big.Word]` | none | dynamic: nested range-over-func seq | test |
| direct | `math/big/arith_test.go:342` | `testVVWW` | call `iter.Seq[[]big.Word]` | none | dynamic: call through func value ref | test, nested 1 |
| direct | `math/big/escape_test.go:23` | `TestEscape` | call `iter.Seq[string]` | none | dynamic: via (*testing.common).Error: call through func value partial | test |
| direct | `math/big/internal/asmgen/func.go:51` | `(*Asm).Func` | call `iter.Seq2[int, string]` | none | dynamic: via strings.TrimSpace: call through func value f | ptr receiver |
| direct | `net/http/fs.go:866` | `containsDotDot` | call `iter.Seq[string]` | return | no |  |
| direct | `net/http/fs.go:1053` | `parseRange` | call `iter.Seq[string]` | continue, return | no |  |
| direct | `net/http/httptest/recorder.go:232` | `(*ResponseRecorder).Result` | call `iter.Seq[string]` | continue | no | ptr receiver |
| direct | `net/http/httputil/reverseproxy.go:678` | `removeHopByHopHeaders` | call `iter.Seq[string]` | none | no |  |
| direct | `net/http/httputil/reverseproxy_test.go:202` | `func literal in TestReverseProxyStripHeadersPresentInConnection` | call `iter.Seq[string]` | none | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `net/http/main_test.go:34` | `interestingGoroutines` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `net/http/server.go:1540` | `foreachHeaderElement` | call `iter.Seq[string]` | none | dynamic: call through func value fn |  |
| direct | `net/main_test.go:188` | `runningGoroutines` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `net/net_windows_test.go:243` | `netshInterfaceIPShowInterface` | call `iter.Seq[[]byte]` | continue, return | dynamic: via fmt.Errorf: call through interface method String | test, GOOS windows |
| direct | `net/net_windows_test.go:332` | `netshInterfaceIPv4ShowAddress` | call `iter.Seq[[]byte]` | break, continue | dynamic: via bytes.TrimSpace: call through func value f | test, GOOS windows |
| direct | `net/net_windows_test.go:399` | `netshInterfaceIPv6ShowAddress` | call `iter.Seq[[]byte]` | continue | dynamic: via regexp.MustCompile: call through interface method Error | test, GOOS windows |
| direct | `net/net_windows_test.go:584` | `TestInterfaceHardwareAddrWithGetmac` | call `iter.Seq[[]byte]` | continue | dynamic: call through func value processGroup | test, GOOS windows |
| direct | `os/exec/lp_windows.go:116` | `pathExt` | call `iter.Seq[string]` | continue | no | GOOS windows |
| direct | `reflect/abi_test.go:178` | `func literal in TestReflectCallABI` | call `iter.Seq[reflect.Type]` | none | dynamic: via reflect_test.genValue: call through interface method Seed | test |
| direct | `reflect/all_test.go:8494` | `func literal in TestInitFuncTypes` | call `iter.Seq[reflect.Method]` | none | no | test |
| direct | `reflect/example_test.go:99` | `ExampleStructTag_Lookup` | call `iter.Seq[reflect.StructField]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `reflect/iter_test.go:36` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:48` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:60` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:72` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:84` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:96` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:108` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:121` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:133` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via reflect.Value).String: call through interface method String | test |
| direct | `reflect/iter_test.go:150` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:169` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:181` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:193` | `func literal in TestValueSeq` | ident `iter.Seq[reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:227` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:242` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:257` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:293` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via reflect.Value).String: call through interface method String | test |
| direct | `reflect/iter_test.go:313` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:328` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:343` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/iter_test.go:361` | `func literal in TestValueSeq2` | ident `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: via (*testing.common).Fatalf: call through func value partial | test |
| direct | `reflect/value.go:3281` | `(Value).Comparable` | call `iter.Seq2[reflect.StructField, reflect.Value]` | return | dynamic: via reflect.Value).Comparable: call through interface method Kind |  |
| direct | `runtime/proc_test.go:1355` | `runTestTracesSTW` | call `iter.Seq[trace.StackFrame]` | break | dynamic: via (*testing.common).Logf: call through func value partial | test |
| direct | `runtime/trace_cgo_test.go:101` | `dumpStackV2` | call `iter.Seq[trace.StackFrame]` | none | dynamic: via fmt.Fprintf: call through interface method Write | test, GOOS linux |
| direct | `slices/example_test.go:392` | `ExampleAll` | call `iter.Seq2[int, string]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `slices/example_test.go:403` | `ExampleBackward` | call `iter.Seq2[int, string]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `slices/example_test.go:414` | `ExampleValues` | call `iter.Seq[string]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `slices/example_test.go:534` | `ExampleChunk` | call `iter.Seq[slices_test.People]` | none | dynamic: via fmt.Println: call through interface method Write | test |
| direct | `slices/iter.go:51` | `AppendSeq` | ident `iter.Seq[E]` | none | no | generic |
| direct | `slices/iter_test.go:22` | `TestAll` | call `iter.Seq2[int, int]` | none | dynamic: via (*testing.common).Errorf: call through func value partial | test |
| direct | `slices/iter_test.go:44` | `TestBackward` | call `iter.Seq2[int, int]` | none | dynamic: via (*testing.common).Errorf: call through func value partial | test |
| direct | `slices/iter_test.go:66` | `TestValues` | call `iter.Seq[int]` | none | dynamic: via (*testing.common).Errorf: call through func value partial | test |
| direct | `slices/iter_test.go:169` | `func literal in TestSortedStableFunc` | ident `iter.Seq2[int, slices_test.intPair]` | return | dynamic: call through func value yield | test |
| direct | `slices/iter_test.go:234` | `func literal in TestChunk` | call `iter.Seq[[]int]` | none | no | test |
| direct | `slices/iter_test.go:278` | `TestChunkRange` | call `iter.Seq[[]int]` | break | no | test |
| direct | `strings/example_test.go:464` | `ExampleLines` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:476` | `ExampleSplitSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:489` | `ExampleSplitAfterSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:503` | `ExampleFieldsSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:509` | `ExampleFieldsSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:529` | `ExampleFieldsFuncSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/example_test.go:535` | `ExampleFieldsFuncSeq` | call `iter.Seq[string]` | none | dynamic: via fmt.Printf: call through interface method Write | test |
| direct | `strings/iter_test.go:14` | `BenchmarkSplitSeqEmptySeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:21` | `BenchmarkSplitSeqSingleByteSeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:28` | `BenchmarkSplitSeqMultiByteSeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:35` | `BenchmarkSplitAfterSeqEmptySeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:42` | `BenchmarkSplitAfterSeqSingleByteSeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:49` | `BenchmarkSplitAfterSeqMultiByteSeparator` | call `iter.Seq[string]` | none | no | test |
| direct | `strings/iter_test.go:64` | `findKvBySplitSeq` | call `iter.Seq[string]` | return | no | test |
| direct | `testing/slogtest/example_test.go:26` | `func literal in Example_parsing` | call `iter.Seq[[]byte]` | continue | dynamic: via json.Unmarshal: call through func value step | test |
| direct | `testing/testing.go:2826` | `parseCpuList` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `testing/testing_test.go:932` | `parseRunningTests` | call `iter.Seq[string]` | continue, return | dynamic: via strings.TrimSpace: call through func value f | test |
| direct | `text/template/exec.go:405` | `(*state).walkRange` | call `iter.Seq[reflect.Value]` | none | dynamic: call through func value oneIteration |  |
| direct | `text/template/exec.go:460` | `(*state).walkRange` | call `iter.Seq[reflect.Value]` | none | dynamic: call through func value oneIteration |  |
| direct | `text/template/exec.go:473` | `(*state).walkRange` | call `iter.Seq2[reflect.Value, reflect.Value]` | none | dynamic: call through func value oneIteration |  |

### 5.2 TypeScript (paths relative to `tsc/`)

| Tier | Site | Function | Seq | Exits | Park reading | Notes |
|:--|:--|:--|:--|:--|:--|:--|
| b | `internal/fourslash/fourslash.go:213` | `newFourslash` | call `iter.Seq[string]` | none | static: via tsctests.GetFileMapWithBuild: select |  |
| direct | `internal/api/proto.go:650` | `jsonValueToAny` | call `iter.Seq2[string, packagejson.JSONValue]` | none | dynamic: via api.jsonValueToAny: nested range-over-func seq |  |
| direct | `internal/api/proto.go:825` | `toProtocolJSONValue` | call `iter.Seq2[string, any]` | none | dynamic: via api.toProtocolJSONValue: nested range-over-func seq |  |
| direct | `internal/api/requestfilesystem/requestfilesystem_test.go:55` | `func literal in verifyCompactionWithoutHostReads` | call `iter.Seq[string]` | none | no | test |
| direct | `internal/api/requestfilesystem/requestfilesystem_test.go:278` | `testCompleteDirectoryListing` | call `iter.Seq[string]` | none | no | test |
| direct | `internal/api/requestfilesystem/requestfilesystem_test.go:1162` | `func literal in TestRequestFileSystem` | call `iter.Seq[string]` | none | no | test |
| direct | `internal/api/requestfilesystem/requestfilesystem_test.go:1251` | `func literal in TestRequestFileSystem` | call `iter.Seq[string]` | none | no | test |
| direct | `internal/api/requestfilesystem/requestfilesystem_test.go:1604` | `func literal in TestRequestFileSystem` | call `iter.Seq[string]` | none | no | test |
| direct | `internal/checker/checker.go:2534` | `(*Checker).checkDeferredNodes` | call `iter.Seq[*ast.Node]` | break | dynamic: via checker.Checker).isCanceled: call through interface method Err | ptr receiver |
| direct | `internal/checker/checker.go:21938` | `(*Checker).createUnionOrIntersectionProperty` | call `iter.Seq[*ast.Symbol]` | none | dynamic: via checker.Checker).getTypeOfSymbol: call through func value addType | ptr receiver |
| direct | `internal/checker/checker.go:22024` | `(*Checker).hasCommonDeclaration` | call `iter.Seq[*ast.Symbol]` | continue, return | no |  |
| direct | `internal/checker/emitresolver.go:528` | `(*EmitResolver).IsImportRequiredByAugmentation` | call `iter.Seq[*ast.Symbol]` | return | no | ptr receiver |
| direct | `internal/checker/jsx.go:429` | `(*Checker).elaborateIterableOrArrayLikeTargetElementwise` | ident `iter.Seq[checker.JsxElaborationElement]` | continue | dynamic: call through func value createDiagnostic | ptr receiver |
| direct | `internal/checker/nodebuilderimpl.go:427` | `(*NodeBuilderImpl).mapToTypeNodes` | call `iter.Seq[[]checker.seenName]` | none | dynamic: via checker.arrayIsHomogeneous: call through func value comparer | ptr receiver |
| direct | `internal/collections/ordered_map.go:302` | `DiffOrderedMapsFunc` | call `iter.Seq2[K, V]` | none | dynamic: call through func value onAdded | generic |
| direct | `internal/collections/ordered_map.go:307` | `DiffOrderedMapsFunc` | call `iter.Seq2[K, V]` | none | dynamic: call through func value equalValues | generic |
| direct | `internal/collections/ordered_map_test.go:46` | `TestOrderedMap` | call `iter.Seq2[int, string]` | none | dynamic: via assert.Equal: call through interface method Helper | test |
| direct | `internal/collections/ordered_map_test.go:59` | `TestOrderedMap` | call `iter.Seq[int]` | break | no | test |
| direct | `internal/collections/ordered_map_test.go:66` | `TestOrderedMap` | call `iter.Seq[string]` | break | no | test |
| direct | `internal/collections/ordered_map_test.go:72` | `TestOrderedMap` | call `iter.Seq2[int, string]` | break | no | test |
| direct | `internal/compiler/program.go:1110` | `(*Program).verifyCompilerOptions` | call `iter.Seq2[string, []string]` | none | dynamic: call through func value createDiagnosticForOptionPaths |  |
| direct | `internal/core/bfs.go:34` | `(*BreadthFirstSearchLevel[K, N]).Range` | call `iter.Seq[*core.breadthFirstSearchJob[N]]` | return | dynamic: call through func value f | generic |
| direct | `internal/core/bfs.go:98` | `func literal in BreadthFirstSearchParallelEx` | call `iter.Seq[*core.breadthFirstSearchJob[N]]` | none | no | generic |
| direct | `internal/core/core.go:280` | `FirstOrNilSeq` | ident `iter.Seq[T]` | return | no | generic |
| direct | `internal/core/core.go:601` | `getSpellingSuggestion` | ident `iter.Seq[T]` | continue, return | dynamic: call through func value getName | generic |
| direct | `internal/core/core.go:743` | `func literal in ConcatenateSeq` | ident `iter.Seq[T]` | return | dynamic: call through func value yield | generic |
| direct | `internal/core/core.go:756` | `func literal in Enumerate` | ident `iter.Seq[T]` | return | dynamic: call through func value yield | generic |
| direct | `internal/execute/build/buildtask.go:470` | `(*BuildTask).getUpToDateStatus` | call `iter.Seq[tspath.Path]` | return | no |  |
| direct | `internal/execute/build/buildtask.go:479` | `(*BuildTask).getUpToDateStatus` | call `iter.Seq[tspath.Path]` | none | dynamic: call through func value getBuildInfoRootInfoReader |  |
| direct | `internal/execute/build/buildtask.go:525` | `(*BuildTask).getUpToDateStatus` | call `iter.Seq[string]` | return | dynamic: via build.host).GetMTime: call through interface method Stat |  |
| direct | `internal/execute/build/buildtask.go:599` | `(*BuildTask).getUpToDateStatus` | call `iter.Seq[string]` | return | dynamic: via build.host).GetMTime: call through interface method Stat |  |
| direct | `internal/execute/build/buildtask.go:608` | `(*BuildTask).getUpToDateStatus` | call `iter.Seq[string]` | return | dynamic: via build.host).GetMTime: call through interface method Stat |  |
| direct | `internal/execute/build/buildtask.go:627` | `isContentMapperSupplementalBuildInfoPath` | ident `iter.Seq[tspath.Path]` | continue, return | no |  |
| direct | `internal/execute/build/buildtask.go:787` | `(*BuildTask).updateTimeStamps` | call `iter.Seq[string]` | none | dynamic: call through func value updateTimeStamp |  |
| direct | `internal/execute/build/buildtask.go:802` | `(*BuildTask).cleanProject` | call `iter.Seq[string]` | none | dynamic: via build.BuildTask).cleanProjectOutput: call through interface method FileExists | ptr receiver |
| direct | `internal/execute/build/buildtask.go:829` | `(*BuildTask).updateWatch` | call `iter.Seq[string]` | none | dynamic: via build.host).storeMTimeFromOldCache: call through func value result |  |
| direct | `internal/execute/build/orchestrator.go:410` | `(*Orchestrator).checkTasksForEventChanges` | call `iter.Seq[string]` | break | dynamic: via build.Orchestrator).packageJsonLookupChanged: call through func value comparer | ptr receiver |
| direct | `internal/execute/build/orchestrator.go:417` | `(*Orchestrator).checkTasksForEventChanges` | call `iter.Seq[string]` | break | dynamic: via build.Orchestrator).packageJsonLookupChanged: call through func value comparer | ptr receiver |
| direct | `internal/execute/build/orchestrator.go:557` | `(*Orchestrator).computeDesiredWatches` | call `iter.Seq[string]` | none | dynamic: via build.Orchestrator).addPackageJsonWatchDirs: call through func value mapping | ptr receiver |
| direct | `internal/execute/build/orchestrator.go:560` | `(*Orchestrator).computeDesiredWatches` | call `iter.Seq[string]` | none | dynamic: via build.Orchestrator).addPackageJsonWatchDirs: call through func value mapping | ptr receiver |
| direct | `internal/execute/incremental/affectedfileshandler.go:171` | `(*affectedFilesHandler).forEachFileReferencedBy` | call `iter.Seq[tspath.Path]` | none | no |  |
| direct | `internal/execute/incremental/affectedfileshandler.go:260` | `(*affectedFilesHandler).handleDtsMayChangeOfAffectedFile` | call `iter.Seq[tspath.Path]` | return | dynamic: nested range-over-func seq | ptr receiver |
| direct | `internal/execute/incremental/affectedfileshandler.go:266` | `(*affectedFilesHandler).handleDtsMayChangeOfAffectedFile` | call `iter.Seq[tspath.Path]` | return | dynamic: via incremental.affectedFilesHandler).handleDtsMayChangeOfFileAndReferences: nested range-over-func seq | ptr receiver, nested 1 |
| direct | `internal/execute/incremental/affectedfileshandler.go:288` | `(*affectedFilesHandler).handleDtsMayChangeOfFileAndReferences` | call `iter.Seq[tspath.Path]` | return | dynamic: via incremental.affectedFilesHandler).handleDtsMayChangeOfFileAndReferences: nested range-over-func seq | ptr receiver |
| direct | `internal/execute/incremental/buildInfo.go:538` | `(*BuildInfo).GetCompilerOptions` | call `iter.Seq2[string, any]` | continue | dynamic: via tsoptions.ConvertOptionToAbsolutePath: call through func value f |  |
| direct | `internal/execute/tsc/help.go:303` | `formatDefaultValue` | call `iter.Seq2[string, any]` | none | no |  |
| direct | `internal/execute/tsc/help.go:384` | `getPossibleValues` | call `iter.Seq2[string, any]` | none | no |  |
| direct | `internal/execute/tsc/help.go:390` | `getPossibleValues` | call `iter.Seq[[]string]` | none | no |  |
| direct | `internal/execute/tsc/init.go:38` | `generateTSConfig` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/execute/tsc/init.go:57` | `func literal in generateTSConfig` | call `iter.Seq2[string, any]` | break | no |  |
| direct | `internal/format/indent.go:167` | `getRangeOfEnclosingComment` | ident `iter.Seq[ast.CommentRange]` | return | no |  |
| direct | `internal/fourslash/baselineutil.go:746` | `annotateContentWithTooltips` | call `iter.Seq2[string, []string]` | none | dynamic: via fmt.Sprintf: call through interface method String | generic |
| direct | `internal/fourslash/statebaseline.go:145` | `(*diffTable).print` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/fourslash/statebaseline.go:224` | `sliceFromIterSeqPath` | ident `iter.Seq[tspath.Path]` | none | no |  |
| direct | `internal/ls/autoimport/registry.go:1077` | `(*registryBuilder).updateIndexes` | call `iter.Seq[string]` | none | dynamic: call through interface method GetSourceFile | ptr receiver |
| direct | `internal/ls/change/trackerimpl.go:329` | `(*Tracker).getEndPositionOfMultilineTrailingComment` | call `iter.Seq[ast.CommentRange]` | break, return | dynamic: via scanner.SkipTriviaEx: call through func value reportError |  |
| direct | `internal/ls/crossproject.go:247` | `handleCrossProject` | call `iter.Seq[ls.Project]` | continue, return | dynamic: call through interface method Err | generic |
| direct | `internal/ls/crossproject.go:291` | `handleCrossProject` | call `iter.Seq[Resp]` | break | no | generic |
| direct | `internal/ls/crossproject.go:315` | `combineResponseLocations` | ident `iter.Seq[T]` | none | dynamic: call through interface method GetLocations | generic |
| direct | `internal/ls/crossproject.go:331` | `combineVSReferences` | ident `iter.Seq[lsproto.VSReferencesResponse]` | continue | no |  |
| direct | `internal/ls/crossproject.go:358` | `combineImplementations` | ident `iter.Seq[lsproto.ImplementationResponse]` | return | dynamic: via ls.combineLocationArray: call through interface method GetLocation |  |
| direct | `internal/ls/crossproject.go:374` | `combineRenameResponse` | ident `iter.Seq[lsproto.RenameResponse]` | none | no |  |
| direct | `internal/ls/crossproject.go:427` | `combineIncomingCalls` | ident `iter.Seq[lsproto.CallHierarchyIncomingCallsResponse]` | none | no |  |
| direct | `internal/ls/diagnostics.go:74` | `(*LanguageService).toLSPDiagnostics` | call `iter.Seq2[*ast.SourceFile, []*ast.Diagnostic]` | none | dynamic: via ls.aggregateSynthesizedDiagnostics: call through interface method String | ptr receiver |
| direct | `internal/ls/folding.go:319` | `addOutliningForLeadingCommentsForPos` | call `iter.Seq[ast.CommentRange]` | return | dynamic: call through interface method Err |  |
| direct | `internal/ls/format.go:281` | `getRangeOfEnclosingComment` | ident `iter.Seq[ast.CommentRange]` | return | no |  |
| direct | `internal/ls/inlay_hints.go:923` | `(*inlayHintState).leadingCommentsContainsParameterName` | ident `iter.Seq[ast.CommentRange]` | return | dynamic: via strings.TrimFunc: call through func value f |  |
| direct | `internal/ls/lsutil/userpreferences.go:618` | `collectFieldInfos` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/ls/selectionranges.go:295` | `func literal in getSmartSelectionRange` | call `iter.Seq[ast.CommentRange]` | break | no |  |
| direct | `internal/ls/string_completions.go:891` | `getPatternFromFirstMatchingCondition` | call `iter.Seq[string]` | return | dynamic: via module.IsApplicableVersionedTypesKey: call through func value f |  |
| direct | `internal/ls/string_completions.go:1431` | `(*LanguageService).addCompletionEntriesFromPathsOrExportsOrImports` | ident `iter.Seq[string]` | continue | dynamic: call through func value getPatternsForKey | ptr receiver |
| direct | `internal/lsp/lsproto/structcodec.go:49` | `specFor` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/lsp/lsproto/structcodec.go:133` | `marshalUnion` | call `iter.Seq2[reflect.StructField, reflect.Value]` | none | no |  |
| direct | `internal/lsp/lsproto/structcodec.go:158` | `countNonNil` | call `iter.Seq2[reflect.StructField, reflect.Value]` | none | no |  |
| direct | `internal/lsp/stack_sanitizer.go:34` | `sanitizeStackTrace` | call `iter.Seq2[int, string]` | none | dynamic: via lsp.writeSanitizedModuleOrPath: call through func value f |  |
| direct | `internal/module/resolver.go:713` | `(*resolutionState).loadModuleFromExportsOrImports` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/module/resolver.go:835` | `(*resolutionState).loadModuleFromTargetExportOrImport` | call `iter.Seq[string]` | return | dynamic: via module.resolutionState).conditionMatches: call through func value f | ptr receiver |
| direct | `internal/module/resolver.go:2000` | `TryParsePatterns` | ident `iter.Seq[string]` | none | no |  |
| direct | `internal/module/resolver.go:2019` | `TryParsePatterns` | ident `iter.Seq[string]` | none | no |  |
| direct | `internal/module/resolver.go:2308` | `func literal in (*resolutionState).loadEntrypointsFromExportMap` | call `iter.Seq2[string, packagejson.ExportsOrImports]` | break, continue | dynamic: call through func value loadEntrypointsFromTargetExports |  |
| direct | `internal/module/resolver.go:2346` | `(*resolutionState).loadEntrypointsFromExportMap` | call `iter.Seq2[string, packagejson.ExportsOrImports]` | none | dynamic: call through func value loadEntrypointsFromTargetExports |  |
| direct | `internal/modulespecifiers/specifiers.go:996` | `tryGetModuleNameFromExports` | call `iter.Seq2[string, packagejson.ExportsOrImports]` | return | dynamic: via tspath.GetNormalizedAbsolutePath: call through func value result |  |
| direct | `internal/modulespecifiers/specifiers.go:1055` | `tryGetModuleNameFromPackageJsonImports` | ident `iter.Seq2[string, packagejson.ExportsOrImports]` | continue, return | dynamic: via modulespecifiers.tryGetModuleNameFromExportsOrImports: call through interface method UseCaseSensitiveFileNames |  |
| direct | `internal/modulespecifiers/specifiers.go:1103` | `tryGetModuleNameFromPaths` | call `iter.Seq2[string, []string]` | return | dynamic: via tspath.NormalizePath: call through func value result |  |
| direct | `internal/modulespecifiers/specifiers.go:1313` | `tryGetModuleNameFromExportsOrImports` | call `iter.Seq2[string, packagejson.ExportsOrImports]` | return | dynamic: via module.IsApplicableVersionedTypesKey: call through func value f |  |
| direct | `internal/modulespecifiers/util.go:351` | `allKeysStartWithDot` | call `iter.Seq[string]` | return | no |  |
| direct | `internal/packagejson/cache.go:50` | `func literal in (*PackageJson).GetVersionPaths` | call `iter.Seq2[string, packagejson.JSONValue]` | continue, return | dynamic: via semver.TryParseVersionRange: call through func value f | ptr receiver |
| direct | `internal/packagejson/cache.go:106` | `(*VersionPaths).GetPaths` | call `iter.Seq2[string, packagejson.JSONValue]` | continue | dynamic: via packagejson.JSONValue).AsArray: call through interface method String |  |
| direct | `internal/packagejson/exportsorimports.go:62` | `(*ExportsOrImports).initObjectKind` | call `iter.Seq[string]` | return | no | ptr receiver |
| direct | `internal/parser/parser.go:6460` | `getCommentPragmas` | call `iter.Seq[ast.CommentRange]` | none | dynamic: via parser.extractPragmas: call through func value mapping |  |
| direct | `internal/parser/parser_test.go:91` | `FuzzParser` | call `iter.Seq[parser_test.parsableFile]` | none | dynamic: via os.ReadFile: call through func value read | test |
| direct | `internal/parser/parser_test.go:109` | `FuzzParser` | call `iter.Seq[parser_test.parsableFile]` | none | dynamic: via os.ReadFile: call through func value read | test |
| direct | `internal/parser/utilities.go:31` | `GetJSDocCommentRanges` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/parser/utilities.go:34` | `GetJSDocCommentRanges` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/parser/utilities.go:38` | `GetJSDocCommentRanges` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/printer/printer.go:863` | `(*Printer).hasCommentsAtPosition` | call `iter.Seq[ast.CommentRange]` | return | no |  |
| direct | `internal/printer/printer.go:866` | `(*Printer).hasCommentsAtPosition` | call `iter.Seq[ast.CommentRange]` | return | no |  |
| direct | `internal/printer/printer.go:3075` | `(*Printer).willEmitLeadingNewLine` | call `iter.Seq[ast.CommentRange]` | none | no | ptr receiver |
| direct | `internal/printer/printer.go:3096` | `(*Printer).willEmitLeadingNewLine` | call `iter.Seq[ast.CommentRange]` | return | no | ptr receiver |
| direct | `internal/printer/printer.go:5568` | `(*Printer).emitLeadingComments` | call `iter.Seq[ast.CommentRange]` | none | no | ptr receiver |
| direct | `internal/printer/printer.go:5618` | `(*Printer).emitTrailingComments` | call `iter.Seq[ast.CommentRange]` | none | no | ptr receiver |
| direct | `internal/printer/printer.go:5637` | `(*Printer).emitTrailingCommentsOfPosition` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/printer/printer.go:5698` | `(*Printer).emitDetachedComments` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/printer/textwriter.go:101` | `(*textWriter).updateLineCountAndPosFor` | call `iter.Seq[core.TextPos]` | none | no |  |
| direct | `internal/project/session.go:1485` | `updateWatch` | call `iter.Seq2[project.WatcherID, *lsproto.FileSystemWatcher]` | none | dynamic: call through interface method WatchFiles | generic |
| direct | `internal/project/session.go:1508` | `updateWatch` | call `iter.Seq2[project.WatcherID, *lsproto.FileSystemWatcher]` | none | no | generic |
| direct | `internal/project/session.go:1861` | `(*Session).publishProgramDiagnostics` | call `iter.Seq2[tspath.Path, *project.Project]` | none | dynamic: via project.Session).publishProjectDiagnostics: call through interface method PublishDiagnostics | ptr receiver |
| direct | `internal/project/session.go:1897` | `(*Session).publishProgramDiagnostics` | call `iter.Seq2[tspath.Path, *project.Project]` | continue | dynamic: via project.Session).publishProjectDiagnostics: call through interface method PublishDiagnostics | ptr receiver |
| direct | `internal/project/snapshotfs.go:526` | `(*snapshotFSBuilder).markDirtyFiles` | call `iter.Seq[lsproto.DocumentUri]` | none | no |  |
| direct | `internal/sourcemap/source_mapper.go:76` | `createDocumentPositionMapper` | call `iter.Seq[*sourcemap.Mapping]` | none | dynamic: call through interface method GetECMALineInfo |  |
| direct | `internal/testrunner/compiler_runner.go:386` | `func literal in (*compilerTest).verifyDiagnostics` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/testrunner/compiler_runner.go:556` | `func literal in (*compilerTest).verifyUnionOrdering` | call `iter.Seq[*checker.Type]` | none | dynamic: via checker.Type).Types: call through interface method AsUnionOrIntersectionType |  |
| direct | `internal/testrunner/test_case_parser.go:179` | `ParseTestFilesAndSymlinksWithOptions` | call `iter.Seq[string]` | none | dynamic: via strings.TrimSpace: call through func value f | generic |
| direct | `internal/testutil/baseline/testmain.go:97` | `doWriteRecordedBaselines` | call `iter.Seq[string]` | return | dynamic: via fmt.Fprintln: call through interface method Write |  |
| direct | `internal/testutil/fsbaselineutil/differ.go:52` | `(*FSDiffer).BaselineFSwithDiff` | call `iter.Seq2[string, *fstest.MapFile]` | continue | dynamic: via vfstest.MapFS).GetTargetOfSymlink: call through func value mapping | ptr receiver |
| direct | `internal/testutil/fsbaselineutil/differ.go:156` | `(*FSDiffer).ChangedPaths` | call `iter.Seq2[string, *fstest.MapFile]` | continue | no |  |
| direct | `internal/testutil/harnessutil/harnessutil.go:872` | `(*CompilationResult).GetNumberOfJSFiles` | call `iter.Seq[*harnessutil.TestFile]` | none | no |  |
| direct | `internal/testutil/harnessutil/harnessutil.go:933` | `(*CompilationResult).GetSourceMapRecord` | call `iter.Seq[*sourcemap.Mapping]` | continue | dynamic: call through interface method GetSourceFile | ptr receiver |
| direct | `internal/testutil/harnessutil/harnessutil.go:1093` | `splitOptionValues` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `internal/testutil/tsbaseline/error_baseline.go:104` | `func literal in iterateErrorBaseline` | call `iter.Seq[string]` | continue | dynamic: call through interface method Category | generic |
| direct | `internal/testutil/tsbaseline/js_emit_baseline.go:54` | `DoJSEmitBaseline` | call `iter.Seq[*harnessutil.TestFile]` | continue | dynamic: via parser.ParseSourceFile: call through func value parseElement |  |
| direct | `internal/testutil/tsbaseline/js_emit_baseline.go:73` | `DoJSEmitBaseline` | call `iter.Seq[*harnessutil.TestFile]` | none | dynamic: via tsbaseline.fileOutput: call through interface method Replace |  |
| direct | `internal/testutil/tsbaseline/js_emit_baseline.go:105` | `func literal in DoJSEmitBaseline` | call `iter.Seq2[string, *harnessutil.TestFile]` | none | dynamic: via tsbaseline.removeTestPathPrefixes: call through interface method Replace |  |
| direct | `internal/testutil/tsbaseline/sourcemap_baseline.go:50` | `DoSourcemapBaseline` | call `iter.Seq[*harnessutil.TestFile]` | none | dynamic: via tsbaseline.fileOutput: call through interface method Replace |  |
| direct | `internal/testutil/tsbaseline/type_symbol_baseline.go:68` | `func literal in DoTypeAndSymbolBaseline` | call `iter.Seq[string]` | continue | no |  |
| direct | `internal/transformers/declarations/transform.go:176` | `(*DeclarationTransformer).isInternalDeclaration` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/transformers/declarations/transform.go:179` | `(*DeclarationTransformer).isInternalDeclaration` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/transformers/declarations/transform.go:184` | `(*DeclarationTransformer).isInternalDeclaration` | call `iter.Seq[ast.CommentRange]` | none | no |  |
| direct | `internal/transformers/declarations/transform.go:195` | `(*DeclarationTransformer).isInternalDeclaration` | call `iter.Seq[ast.CommentRange]` | return | no |  |
| direct | `internal/transformers/declarations/transform.go:2941` | `(*DeclarationTransformer).createFullExpandoBlock` | call `iter.Seq[*ast.Node]` | break | dynamic: via ast.Node).Name: call through interface method Name | ptr receiver |
| direct | `internal/transformers/estransforms/classfields.go:955` | `(*classFieldsTransformer).transformPublicFieldInitializer` | call `iter.Seq[*ast.Expression]` | none | no | ptr receiver |
| direct | `internal/transformers/estransforms/esdecorator.go:996` | `(*esDecoratorTransformer).emitMemberInfoDeclarations` | call `iter.Seq2[*ast.Node, *estransforms.memberInfo]` | continue | dynamic: via ast.IsStatic: call through interface method Modifiers | ptr receiver |
| direct | `internal/transformers/estransforms/utilities.go:186` | `(*superAccessState).createSuperAccessVariableStatement` | call `iter.Seq[string]` | none | dynamic: via ast.NodeFactory).NewPropertyAccessExpression: call through interface method AsNode | ptr receiver |
| direct | `internal/transformers/jsxtransforms/jsx.go:223` | `(*JSXTransformer).visitSourceFile` | call `iter.Seq2[string, map[string]*ast.Node]` | none | dynamic: via ast.NodeFactory).NewImportDeclaration: call through interface method AsNode | ptr receiver |
| direct | `internal/transformers/jsxtransforms/jsx.go:240` | `(*JSXTransformer).visitSourceFile` | call `iter.Seq2[string, map[string]*ast.Node]` | none | dynamic: via jsxtransforms.getSortedSpecifiers: nested range-over-func seq | ptr receiver |
| direct | `internal/transformers/moduletransforms/commonjsmodule.go:345` | `(*CommonJSModuleTransformer).transformCommonJSModule` | call `iter.Seq[*ast.FunctionDeclarationNode]` | none | dynamic: via moduletransforms.CommonJSModuleTransformer).appendExportsOfClassOrFunctionDeclaration: call through interface method Modifiers | ptr receiver |
| direct | `internal/tsoptions/commandlineparser.go:73` | `ParseBuildCommandLine` | call `iter.Seq2[string, any]` | none | dynamic: via tsoptions.NameMap).Get: call through func value mapping |  |
| direct | `internal/tsoptions/decls_test.go:38` | `TestCompilerOptionsDeclaration` | call `iter.Seq[reflect.StructField]` | continue | dynamic: via strings.ToLower: call through func value mapping | test |
| direct | `internal/tsoptions/parsedcommandline.go:140` | `func literal in (*ParsedCommandLine).ParseInputOutputNames` | call `iter.Seq2[string, string]` | none | dynamic: via tspath.ToPath: call through func value result | ptr receiver |
| direct | `internal/tsoptions/parsinghelpers.go:49` | `parseStringMap` | call `iter.Seq2[string, any]` | none | no |  |
| direct | `internal/tsoptions/parsinghelpers.go:660` | `mergeCompilerOptions` | call `iter.Seq2[string, any]` | none | no |  |
| direct | `internal/tsoptions/parsinghelpers.go:702` | `convertToOptionsWithAbsolutePaths` | call `iter.Seq2[string, any]` | none | dynamic: via tsoptions.ConvertOptionToAbsolutePath: call through func value f |  |
| direct | `internal/tsoptions/showconfig.go:154` | `getNameOfCompilerOptionValue` | call `iter.Seq2[string, any]` | return | no |  |
| direct | `internal/tsoptions/showconfig.go:286` | `serializeEnumValue` | call `iter.Seq2[string, any]` | return | no |  |
| direct | `internal/tsoptions/showconfig.go:308` | `addImpliedOptions` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/tsoptions/tsconfigparsing.go:628` | `convertMapToOptions` | call `iter.Seq2[string, any]` | none | dynamic: call through interface method ParseOption | generic |
| direct | `internal/tsoptions/tsconfigparsing.go:644` | `convertOptionsFromJson` | call `iter.Seq2[string, any]` | continue | dynamic: call through interface method UnknownDidYouMeanDiagnostic | generic |
| direct | `internal/tsoptions/tsconfigparsing.go:885` | `normalizeJsonValue` | call `iter.Seq2[string, any]` | none | dynamic: via tsoptions.normalizeJsonValue: nested range-over-func seq |  |
| direct | `internal/tsoptions/tsconfigparsing.go:1831` | `handleOptionConfigDirTemplateSubstitution` | call `iter.Seq2[string, []string]` | none | dynamic: via tsoptions.getSubstitutedStringArrayWithConfigDirTemplate: call through func value mapping |  |
| direct | `internal/tsoptions/tsconfigparsing.go:2014` | `getFileNamesFromConfigSpecs` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/tsoptions/tsconfigparsing.go:2017` | `getFileNamesFromConfigSpecs` | call `iter.Seq[string]` | none | no |  |
| direct | `internal/tsoptions/tsconfigparsing.go:2020` | `getFileNamesFromConfigSpecs` | call `iter.Seq[string]` | none | no |  |

### 5.3 Behavioral corpus (paths relative to `src/tests/Behavioral`)

| Tier | Site | Function | Seq | Exits | Park reading | Notes |
|:--|:--|:--|:--|:--|:--|:--|
| direct | `GenericTypeInference/GenericTypeInference.go:170` | `main` | call `main.Seq[int]` | break | no |  |
| direct | `GenericTypeInference/GenericTypeInference.go:177` | `main` | call `main.KVSeq[string, int]` | none | dynamic: via fmt.Println: call through interface method Write |  |
| direct | `GenericTypeInference/GenericTypeInference.go:191` | `main` | call `main.Seq[int64]` | none | no |  |
| direct | `ProxyContainerForwarding/main.go:113` | `Names` | call `iter.Seq[N]` | none | dynamic: call through interface method Label | generic |
| direct | `SelectStatement/SelectStatement.go:168` | `main` | call `func(yield func(int) bool)` | none | dynamic: via fmt.Println: call through interface method Write |  |

### 5.4 GOROOT/src/cmd

| Tier | Site | Function | Seq | Exits | Park reading | Notes |
|:--|:--|:--|:--|:--|:--|:--|
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1533` | `testBreak1BadDefer` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1565` | `testReturn1` | call `rangefunc_test.Seq2[int, int]` | break, return | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1589` | `testReturn2` | call `rangefunc_test.Seq2[int, int]` | break, return | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1613` | `testReturn3` | call `rangefunc_test.Seq2[int, int]` | break, return | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1639` | `testReturn4` | call `rangefunc_test.Seq2[int, int]` | break, return | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1720` | `testGotoA1` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1745` | `testGotoA2` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1770` | `testGotoA3` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1838` | `testGotoB1` | call `rangefunc_test.Seq2[int, int]` | break, goto | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1864` | `testGotoB2` | call `rangefunc_test.Seq2[int, int]` | break, goto | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:1890` | `testGotoB3` | call `rangefunc_test.Seq2[int, int]` | break, goto | dynamic: call through func value | test |
| a | `cmd/compile/internal/rangefunc/rangefunc_test.go:2036` | `m` | call `rangefunc_test.Seq[string]` | return | dynamic: call through func value _return | test |
| b | `cmd/dist/build.go:383` | `findgoversion` | call `iter.Seq[string]` | continue | static: via dist.fatalf: WaitGroup.Wait |  |
| direct | `../../../../gocache/4e/4e0c094c81be5c39486f81e982aaa9a378e3dee30822db9968a623a65b78b0e4-d:451` | `issue7978check` | call `iter.Seq[string]` | return | dynamic: via (*testing.common).Errorf: call through interface method String |  |
| direct | `cmd/cgo/gcc.go:254` | `(*File).loadDefines` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f | ptr receiver |
| direct | `cmd/cgo/gcc.go:431` | `(*Package).guessKinds` | call `iter.Seq[string]` | continue | no |  |
| direct | `cmd/cgo/internal/testcshared/cshared_test.go:930` | `TestIssue68411` | call `iter.Seq[[]byte]` | none | dynamic: via (*testing.common).Errorf: call through interface method String | test |
| direct | `cmd/compile/internal/base/flag.go:582` | `parseSpectre` | call `iter.Seq[string]` | none | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:296` | `TestNoVars` | call `rangefunc_test.Seq2[int, int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:299` | `TestNoVars` | call `rangefunc_test.Seq2[int, int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:323` | `TestCheck` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:334` | `TestCooperativeBadOfSliceIndex` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:360` | `TestCooperativeBadOfSliceIndexCheck` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:387` | `TestTrickyIterAll` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:418` | `TestTrickyIterOne` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:446` | `TestTrickyIterZero` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:474` | `TestTrickyIterZeroCheck` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:502` | `TestTrickyIterEcho` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: via (*testing.common).Logf: call through interface method String | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:529` | `TestTrickyIterEcho` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: via (*testing.common).Logf: call through interface method String | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:556` | `TestTrickyIterEcho2` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: via (*testing.common).Logf: call through interface method String | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:576` | `TestBreak1` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:580` | `TestBreak1` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:599` | `TestBreak2` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:600` | `TestBreak2` | call `rangefunc_test.Seq2[int, int]` | break, labeled break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:623` | `TestContinue` | call `rangefunc_test.Seq2[int, int]` | break, continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:625` | `TestContinue` | call `rangefunc_test.Seq2[int, int]` | labeled break, labeled continue | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:648` | `TestBreak3` | call `rangefunc_test.Seq2[int, int]` | continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:650` | `TestBreak3` | call `rangefunc_test.Seq2[int, int]` | break, continue, labeled continue | dynamic: nested range-over-func seq | test, nested 1, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:659` | `TestBreak3` | call `rangefunc_test.Seq2[int, int]` | continue, labeled continue | no | test, nested 2, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:698` | `TestBreak1BadA` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:702` | `TestBreak1BadA` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:733` | `TestBreak1BadB` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:737` | `TestBreak1BadB` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:754` | `TestMultiCont0` | call `rangefunc_test.Seq2[int, int]` | break, continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:759` | `TestMultiCont0` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:760` | `TestMultiCont0` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:762` | `TestMultiCont0` | call `rangefunc_test.Seq2[int, int]` | continue, labeled continue | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:802` | `TestMultiCont1` | call `rangefunc_test.Seq2[int, int]` | break, continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:807` | `TestMultiCont1` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:808` | `TestMultiCont1` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:810` | `TestMultiCont1` | call `rangefunc_test.Seq2[int, int]` | continue, labeled continue | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:850` | `TestMultiCont2` | call `rangefunc_test.Seq2[int, int]` | break, continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:855` | `TestMultiCont2` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:856` | `TestMultiCont2` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:858` | `TestMultiCont2` | call `rangefunc_test.Seq2[int, int]` | continue, labeled continue | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:898` | `TestMultiCont3` | call `rangefunc_test.Seq2[int, int]` | break, continue | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:903` | `TestMultiCont3` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:904` | `TestMultiCont3` | call `rangefunc_test.Seq2[int, int]` | labeled continue | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:906` | `TestMultiCont3` | call `rangefunc_test.Seq2[int, int]` | continue, labeled continue | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:946` | `TestMultiBreak0` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:951` | `TestMultiBreak0` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:952` | `TestMultiBreak0` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:954` | `TestMultiBreak0` | call `rangefunc_test.Seq2[int, int]` | continue, labeled break | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:994` | `TestMultiBreak1` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:999` | `TestMultiBreak1` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1000` | `TestMultiBreak1` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1002` | `TestMultiBreak1` | call `rangefunc_test.Seq2[int, int]` | continue, labeled break | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1042` | `TestMultiBreak2` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1047` | `TestMultiBreak2` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1048` | `TestMultiBreak2` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1050` | `TestMultiBreak2` | call `rangefunc_test.Seq2[int, int]` | continue, labeled break | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1090` | `TestMultiBreak3` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1095` | `TestMultiBreak3` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1096` | `TestMultiBreak3` | call `rangefunc_test.Seq2[int, int]` | labeled break | dynamic: nested range-over-func seq | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1098` | `TestMultiBreak3` | call `rangefunc_test.Seq2[int, int]` | continue, labeled break | no | test, nested 3 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1134` | `TestPanickyIterator1` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1159` | `TestPanickyIterator1Check` | call `rangefunc_test.Seq2[int, int]` | break | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1184` | `TestPanickyIterator2` | call `rangefunc_test.Seq2[int, int]` | none | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1188` | `TestPanickyIterator2` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, nested 1, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1192` | `TestPanickyIterator2` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1219` | `TestPanickyIterator2Check` | call `rangefunc_test.Seq2[int, int]` | none | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1223` | `TestPanickyIterator2Check` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, nested 1, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1227` | `TestPanickyIterator2Check` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1254` | `TestPanickyIterator3` | call `rangefunc_test.Seq2[int, int]` | none | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1259` | `TestPanickyIterator3` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, nested 1, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1262` | `TestPanickyIterator3` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1288` | `TestPanickyIterator3Check` | call `rangefunc_test.Seq2[int, int]` | none | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1292` | `TestPanickyIterator3Check` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, nested 1, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1295` | `TestPanickyIterator3Check` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 2 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1322` | `TestPanickyIterator4` | call `rangefunc_test.Seq2[int, int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1347` | `TestPanickyIterator4Check` | call `rangefunc_test.Seq2[int, int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1363` | `veryBad` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1367` | `veryBad` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1371` | `veryBad` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1387` | `veryBadCheck` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1391` | `veryBadCheck` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1395` | `veryBadCheck` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1410` | `okay` | call `rangefunc_test.Seq2[int, int]` | break | dynamic: nested range-over-func seq | test, own label |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1414` | `okay` | call `rangefunc_test.Seq2[int, int]` | labeled break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1418` | `okay` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1540` | `testBreak1BadDefer` | call `rangefunc_test.Seq2[int, int]` | break | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1573` | `testReturn1` | call `rangefunc_test.Seq2[int, int]` | return | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1597` | `testReturn2` | call `rangefunc_test.Seq2[int, int]` | return | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1621` | `testReturn3` | call `rangefunc_test.Seq2[int, int]` | return | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1647` | `testReturn4` | call `rangefunc_test.Seq2[int, int]` | return | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1728` | `testGotoA1` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1753` | `testGotoA2` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1778` | `testGotoA3` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1846` | `testGotoB1` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1872` | `testGotoB2` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1898` | `testGotoB3` | call `rangefunc_test.Seq2[int, int]` | goto | no | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:1989` | `g` | call `rangefunc_test.Seq[string]` | return | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2000` | `h` | call `rangefunc_test.Seq[string]` | return | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2010` | `j` | call `rangefunc_test.Seq[string]` | return | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2025` | `k` | call `rangefunc_test.Seq[string]` | return | dynamic: call through func value _return | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2045` | `n` | call `rangefunc_test.Seq[string]` | return | dynamic: call through func value | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2048` | `func literal in n` | call `rangefunc_test.Seq[string]` | return | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2120` | `TestRunBodyAfterPanic` | call `rangefunc_test.Seq[int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2139` | `TestRunBodyAfterPanicCheck` | call `rangefunc_test.Seq[int]` | none | no | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2148` | `func literal in TestTwoLevelReturn` | call `rangefunc_test.Seq[int]` | return | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2149` | `func literal in TestTwoLevelReturn` | call `rangefunc_test.Seq[int]` | return | dynamic: via (*testing.common).Logf: call through interface method String | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2167` | `func literal in TestTwoLevelReturnCheck` | call `rangefunc_test.Seq[int]` | return | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2168` | `func literal in TestTwoLevelReturnCheck` | call `rangefunc_test.Seq[int]` | return | dynamic: via (*testing.common).Logf: call through interface method String | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2186` | `Bug70035` | call `iter.Seq[string]` | none | dynamic: nested range-over-func seq | test |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2188` | `Bug70035` | call `iter.Seq[string]` | none | dynamic: nested range-over-func seq | test, nested 1 |
| direct | `cmd/compile/internal/rangefunc/rangefunc_test.go:2190` | `Bug70035` | call `iter.Seq[string]` | none | no | test, nested 2 |
| direct | `cmd/compile/internal/types2/builtins.go:112` | `(*Checker).builtin` | call `iter.Seq2[types2.Type, types2.Type]` | break | dynamic: via types2.Identical: call through interface method Underlying |  |
| direct | `cmd/compile/internal/types2/builtins.go:375` | `(*Checker).builtin` | call `iter.Seq2[types2.Type, types2.Type]` | break | dynamic: via types2.Identical: call through interface method Underlying |  |
| direct | `cmd/compile/internal/types2/builtins.go:987` | `sliceElem` | call `iter.Seq2[types2.Type, types2.Type]` | return | dynamic: via types2.Identical: call through interface method Underlying |  |
| direct | `cmd/compile/internal/types2/index.go:219` | `(*Checker).sliceExpr` | call `iter.Seq2[types2.Type, types2.Type]` | break, continue | dynamic: via types2.Checker).errorf: call through func value f | ptr receiver |
| direct | `cmd/compile/internal/types2/signature.go:63` | `NewSignatureType` | call `iter.Seq2[types2.Type, types2.Type]` | break | dynamic: call through interface method Underlying |  |
| direct | `cmd/compile/internal/types2/under.go:78` | `commonUnder` | call `iter.Seq2[types2.Type, types2.Type]` | continue, return | dynamic: call through func value cond |  |
| direct | `cmd/dist/build.go:1135` | `shouldbuild` | call `iter.Seq[string]` | break, continue, return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/dist/build.go:2014` | `setNoOpt` | call `iter.Seq[string]` | break | no |  |
| direct | `cmd/distpack/pack.go:274` | `readVERSION` | call `iter.Seq[string]` | continue | dynamic: via strings.Fields: call through func value f |  |
| direct | `cmd/go/internal/auth/gitauth.go:85` | `parseGitAuth` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/auth/netrc.go:27` | `parseNetrc` | call `iter.Seq[string]` | break, continue | dynamic: via strings.Fields: call through func value f |  |
| direct | `cmd/go/internal/doc/dirs.go:244` | `findCodeRoots` | call `iter.Seq[string]` | none | no |  |
| direct | `cmd/go/internal/doc/pkg.go:923` | `trimUnexportedFields` | call `iter.Seq[string]` | none | no |  |
| direct | `cmd/go/internal/fips140/fips140.go:265` | `lookupZipSum` | call `iter.Seq[string]` | continue, return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/fsys/fsys.go:467` | `ReadDir` | call `iter.Seq2[string, fsys.info]` | continue, return | dynamic: call through interface method IsDir |  |
| direct | `cmd/go/internal/fsys/fsys_test.go:139` | `TestStatInfo` | call `iter.Seq2[string, fsys.info]` | none | dynamic: via (*testing.common).Errorf: call through interface method String | test |
| direct | `cmd/go/internal/list/list.go:384` | `(*jsonFlag).Set` | call `iter.Seq[string]` | none | no | ptr receiver |
| direct | `cmd/go/internal/modfetch/codehost/git.go:189` | `(*gitRepo).loadLocalTags` | call `iter.Seq[string]` | none | no | ptr receiver |
| direct | `cmd/go/internal/modfetch/codehost/git.go:289` | `func literal in (*gitRepo).loadRefs` | call `iter.Seq[string]` | continue | dynamic: via strings.Fields: call through func value f |  |
| direct | `cmd/go/internal/modfetch/codehost/git.go:761` | `func literal in (*gitRepo).RecentTag` | call `iter.Seq[string]` | continue | dynamic: call through func value allowed |  |
| direct | `cmd/go/internal/modfetch/codehost/vcs.go:734` | `bzrParseStat` | call `iter.Seq[string]` | break, continue, return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/modfetch/codehost/vcs.go:787` | `fossilParseStat` | call `iter.Seq[string]` | return | dynamic: via strings.Fields: call through func value f |  |
| direct | `cmd/go/internal/modindex/build.go:429` | `(*Context).saveCgo` | call `iter.Seq[string]` | continue, return | dynamic: via strings.TrimSpace: call through func value f | ptr receiver |
| direct | `cmd/go/internal/modindex/scan.go:278` | `extractCgoDirectives` | call `iter.Seq[string]` | continue | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/modload/buildlist.go:322` | `func literal in readModGraph` | call `iter.Seq[string]` | none | dynamic: via fmt.Fprintf: call through interface method Write |  |
| direct | `cmd/go/internal/modload/init.go:1654` | `modulesTextIsForWorkspace` | call `iter.Seq[string]` | return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/modload/vendor.go:56` | `func literal in readVendorList` | call `iter.Seq[string]` | continue | dynamic: nested range-over-func seq |  |
| direct | `cmd/go/internal/modload/vendor.go:106` | `func literal in readVendorList` | call `iter.Seq[string]` | none | dynamic: via strings.TrimSpace: call through func value f | nested 1 |
| direct | `cmd/go/internal/telemetrystats/telemetrystats.go:67` | `incrementConfig` | call `iter.Seq[string]` | continue | dynamic: via counter.Inc: call through func value cleanup |  |
| direct | `cmd/go/internal/test/testflag.go:153` | `(*vetFlag).Set` | call `iter.Seq[string]` | continue, return | dynamic: via fmt.Errorf: call through interface method String | ptr receiver |
| direct | `cmd/go/internal/vcs/vcs.go:102` | `(*Cmd).isSecureScheme` | call `iter.Seq[string]` | return | no |  |
| direct | `cmd/go/internal/vcs/vcs.go:289` | `bzrStatus` | call `iter.Seq[string]` | continue, return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/vcs/vcs.go:680` | `parseGOVCS` | call `iter.Seq[string]` | return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/go/internal/vcweb/vcweb.go:229` | `(*Server).ServeHTTP` | call `iter.Seq[string]` | break, return | dynamic: call through interface method Error | ptr receiver |
| direct | `cmd/go/internal/work/build.go:385` | `(*tagsFlag).Set` | call `iter.Seq[string]` | none | no | ptr receiver |
| direct | `cmd/go/internal/work/exec.go:1137` | `(*Builder).loadCachedVet` | call `iter.Seq[string]` | continue, return | dynamic: via work.Builder).loadCachedObjdirFile: call through interface method Get | ptr receiver |
| direct | `cmd/go/internal/work/exec.go:1161` | `(*Builder).loadCachedCompiledGoFiles` | call `iter.Seq[string]` | continue, return | dynamic: via work.Builder).findCachedObjdirFile: call through interface method Get | ptr receiver |
| direct | `cmd/go/internal/work/gccgo.go:281` | `func literal in (gccgoToolchain).link` | call `iter.Seq[string]` | none | no |  |
| direct | `cmd/internal/objabi/flag.go:274` | `(*DebugFlag).Set` | call `iter.Seq[string]` | continue, return | dynamic: call through func value debugSSA | ptr receiver |
| direct | `cmd/internal/script/cmds.go:516` | `lookPath` | call `iter.Seq[string]` | continue, return | dynamic: call through interface method IsDir |  |
| direct | `cmd/internal/script/scripttest/conditions.go:91` | `hasGodebug` | call `iter.Seq[string]` | return | dynamic: via strings.TrimSpace: call through func value f |  |
| direct | `cmd/link/internal/ld/lib.go:1724` | `(*Link).hostlink` | call `iter.Seq[string]` | break, continue | dynamic: via strings.Fields: call through func value f |  |
| direct | `cmd/link/internal/ld/pe.go:1772` | `peCreateExportFile` | call `iter.Seq[loader.Sym]` | continue | dynamic: via loader.Loader).SymExtname: call through interface method String |  |
| direct | `cmd/link/internal/ld/xcoff.go:1787` | `xcoffCreateExportFile` | call `iter.Seq[loader.Sym]` | continue | dynamic: via loader.Loader).SymExtname: call through interface method String |  |
| direct | `cmd/trace/gstate.go:371` | `lastFunc` | call `iter.Seq[trace.StackFrame]` | none | no |  |
| direct | `cmd/trace/pprof.go:306` | `(*stackMap).profile` | call `iter.Seq[trace.StackFrame]` | break | no |  |
| direct | `cmd/trace/regions.go:75` | `regionTopStackFrame` | call `iter.Seq[trace.StackFrame]` | none | no |  |
