# go2cs Architecture

A map of the converter pipeline, the `visit*`/`conv*` file taxonomy, the analysis passes, the Roslyn
source generators, and the runtime type map. For how to use the converter, see the [command-line page](CommandLine.md).

## Pipeline overview

```
Go source ──► go/parser + go/types ──► typed AST ──► analysis passes ──► visit*/conv* emit ──► C# files + .csproj
              (official Go toolchain)                 (escape, shadow,                          (per package)
                                                       collisions, generics)
```

The converter (`src/go2cs/`, Go) leans on Go's own front-end (`go/ast`, `go/types`, `go/token`,
`go/constant`, `golang.org/x/tools/go/packages`) for parsing and full semantic type information, then
walks the typed AST emitting C#. Because types are fully resolved, conversion decisions (overload
selection, implicit conversions, constant folding, unsigned detection) are semantic, not syntactic.

- **Entry point:** `main.go` — flag parsing, GOROOT/GOPATH resolution, and dispatch: a single file or
  package (`conversionDriver.go`), the standard library (`-stdlib`), a module (`-recurse`), or a
  package's tests (`-tests`), and the `go2cs toolchain` subcommand (`toolchainCommand.go`,
  `toolchainProvision.go`).
- **Symbol constants:** `symbols.go` — the cross-language naming/marker constants (`RootNamespace`,
  `PackageSuffix`, `PointerPrefix` `ж`, `AddressPrefix` `Ꮡ`, …). Generated — together with its C# twin
  `src/core/go2cs/Symbols.cs` (class `go2cs.Symbols`, shared into golib and the `go2cs-gen` analyzer via
  `go2cs.projitems`) — from the **canonical symbol table `src/core/go2cs/symbols.json`** by
  `internal/gensymbols`. Edit the JSON, never the generated files; regenerate with `go generate .` from
  `src/go2cs`, or run `src/check-symbol-sync.ps1` (regenerates + exits 1 on drift).
- **Stdlib driver:** `stdLibConverter.go` — scans stdlib packages, builds the dependency graph, produces a
  topologically sorted queue (`sortedQueue`), and converts in dependency order (optionally filtered to a
  package list). Conversion is sequential — it relies on package-level converter state, so a converted
  importer must observe its dependency's finished `package_info.cs`. The topo order is reusable for bottom-up builds.
- **Module driver:** `moduleConverter.go` — `-recurse`: converts a downloaded module plus every
  third-party package in its import closure, in dependency order, while referencing the pre-converted
  standard library. `nuget*.go` maps third-party modules to published NuGet packages under
  `-recurse=nuget` (`nugetMap.go`, `nugetSubstitution.go`, `nugetLock.go`).
- **Test pipeline:** `testConversion.go` — `-tests`: converts a package's `_test.go` suite, emits a
  runnable test host, and compares its verdicts with `go test -json`. `moduleTestsDriver.go` runs it
  for every package of a module (`-tests -recurse`), and `validationProofPages.go` writes the proof
  pages.
- **Output:** `writeOperations.go` holds the emit helpers (indentation, comments, CRLF line endings).
  `projectFileWriter.go` generates each package's `.csproj` from the embedded `csproj-template.xml`,
  substituting markers (project references derived from detected imports, `unsafe` usage flag, etc.).

## `visit*.go` — AST node → C# declaration/statement

Each `visit*` file handles one Go AST node category, emitting the corresponding C# construct.

| File | Handles |
|---|---|
| `visitFile.go` | Top-level file: namespace, usings, package partial class. |
| `visitDecl.go` / `visitGenDecl.go` / `visitFuncDecl.go` | Declarations: general (var/const/type/import), functions & methods (a method's body is a static `<Name>⁔` member of the package class; the Go-named extension method, `this ref` for a pointer receiver, is a forwarder to it). |
| `visitTypeSpec.go` / `visitValueSpec.go` / `visitImportSpec.go` | Type/value/import specs. |
| `visitStructType.go` / `visitInterfaceType.go` | Struct & interface type defs (embedding, method sets → generators). |
| `visitArrayType.go` / `visitMapType.go` / `visitChanType.go` / `visitFuncType.go` | Composite type forms. |
| `visitStmt.go` / `visitBlockStmt.go` / `visitDeclStmt.go` / `visitExprStmt.go` | Statement dispatch & blocks. |
| `visitAssignStmt.go` / `visitIncDecStmt.go` / `visitSendStmt.go` | Assignment, `++/--`, channel send. |
| `visitIfStmt.go` / `visitForStmt.go` / `visitRangeStmt.go` | Conditionals & loops (range handles ptr deref). |
| `visitSwitchStmt.go` / `visitTypeSwitchStmt.go` / `visitSelectStmt.go` / `visitCommClause.go` | switch / type-switch / select + comm clauses. |
| `visitReturnStmt.go` / `visitBranchStmt.go` / `visitLabeledStmt.go` | return, break/continue/goto, labels. |
| `visitDeferStmt.go` / `visitGoStmt.go` | `defer` (registers into the enclosing `GoFrame`, drained LIFO), `go` (a `goǃ` call; golib runs the goroutine on its own OS thread by default, reused through `GoroutineThreadPool`, or, built with twins and run with `GO2CS_MN=1`, on `GoScheduler`'s pool threads ([Async twins](AsyncTwins.md))). |
| `visitIdent.go` | Identifier emission / name sanitization. |

## `conv*.go` — expression & type converters

| File | Converts |
|---|---|
| `convExpr.go` / `convExprList.go` | Expression dispatch / lists. |
| `convBasicLit.go` / `convCompositeLit.go` / `convFuncLit.go` / `convKeyValueExpr.go` | Literals & composites. |
| `convIdent.go` / `convSelectorExpr.go` / `convParenExpr.go` | Identifiers, selectors, parentheses. |
| `convCallExpr.go` / `convIndexExpr.go` / `convIndexListExpr.go` / `convSliceExpr.go` | Calls, indexing, generic index lists, slicing. |
| `convStarExpr.go` / `convUnaryExpr.go` / `convBinaryExpr.go` | Pointer deref / unary / binary ops. |
| `convTypeAssertExpr.go` | Type assertions (single-value panic vs `(value, ok)` overloads). |
| `convArrayType.go` / `convMapType.go` / `convChanType.go` / `convFuncType.go` | Type expressions. |
| `convStructType.go` / `convInterfaceType.go` | Struct/interface type expressions. |

Supporting: `Stack.go` (a generic stack), the `github.com/ritchiecarroll/hashset` module (a generic set),
`directiveOperations.go` (build tags / `+build ignore` / cgo directives).

## Analysis passes

- `escapeAnalysisOperations.go` — stack-vs-heap escape detection, informs allocation strategy (`ж<T>` boxing).
- `refLoweringAnalysisOperations.go` / `refLoweringEmissionOperations.go` — decide which pointer
  parameters can be C# `ref` parameters instead of `ж<T>` heap boxes, and emit them.
- `variableAnalysisOperations.go` — lexical scope + shadowing; renames a shadowing declaration (`iΔ1` …) so
  Go's shadowing semantics survive in C#.
- `nameCollisionAnalysisOperations.go` — resolves C#-keyword / cross-symbol name collisions.
- `constraintOperations.go` — generic type constraint conversion (Go 1.18+).
- `importOperations.go` — import resolution & dependency tracking; drives generated `.csproj` references.

## Source generators (`src/gen/go2cs-gen/`, Roslyn)

Compile-time emission so converted C# stays visually close to Go. Referenced as an analyzer
(`OutputItemType="Analyzer"`) by every converted project.

| Generator | Trigger | Produces |
|---|---|---|
| `ImplementGenerator` | `[assembly: GoImplement<TStruct, TInterface>]` | Explicit interface implementations / promoted methods (Go duck-typing). |
| `RecvGenerator` | methods whose receiver is `this ref T` | Value/pointer receiver overloads handling `ж<T>` deref. |
| `ImplicitConvGenerator` | `[GoImplicitConv]` | Implicit conversion operators between Go type aliases. |
| `TypeGenerator` | a `partial` type declared in the package class | Wrapper types + field promotion for struct embedding; each struct field's `Ꮡf` accessor and its one accessor token `Ꮡf‿`. |
| `PartialStubGenerator` | a bodyless `partial` method with no implementing part | A throwing stub, so a Go function with no Go body (assembly or cgo) compiles until a hand-owned companion supplies it. A classic partial (no accessibility keyword, `void`, no `out` parameter) is left for C# to erase. |
| `StrGenerator` | a method with an `sstring` parameter | The `@string` forwarder (and, for a package-level function, its value delegate) for an `sstring` twin. |
| `ConstraintProxyGenerator` | a self-referential constraint interface (`where T : Lesser<T>`) | The generic constraint proxy (`жLesser<E>`) other packages bind. |
| `FieldAccessGenerator` | `[GoFieldAccess(...)]` records (one per struct type, in `package_info.cs`) | `ref` field properties on `ж<T>`, so a field reached through a pointer reads and writes as Go spells it, `p.f`, and at its Go offset over native memory; and `ж<F>` address properties, so `&p.f` reads `p.Ꮡf`. |
| `LazyHolderGenerator` | `[GoLazy]` holder classes | The `ref` accessor of a package var built on its first read. |
| `LiteralInterceptorGenerator` | a bare string literal passed to an `any` slot | An interceptor that passes a cached Go `@string` in place of the C# string. |
| `NoInliningPartialGenerator` | a no-inline carrier method (an implementing `partial` part with no declaring part) | Its declaring part, carrying `[MethodImpl(MethodImplOptions.NoInlining)]` or `[StackTraceHidden]`. |
| `ChanDirSigGenerator` | a method whose signature carries a directional channel | A `[GoSigChanDir]` record, so reflection can recover the channel direction C# drops. |
| `MemberRecordGenerator` | a member converted code marks with a fact comment | A `[GoMemberRecord]` that reflection reads back (embedding, tag, array dimensions). |
| `EscapeRegistryGenerator` | a closed golib container converted to an interface | A per-package registration of that container's operations, so reflect can reach them. |
| `FuncMethodSourceGenerator` | a generic func type with Go methods | A class beside the delegate that closes those methods over the type's parameters, so an interface finds them under Native AOT. |
| `NativeArrayOpenerGenerator` | a native array spelled with a pointer element (`*[N]*E` and native struct array fields) | A per-package registration of an opener for each such element. |
| `RuntimeInitHookGenerator` | an executable that references the converted `runtime` package | A module initializer that lets golib initialize `runtime` lazily, so an unrecovered panic prints Go's traceback. |
| `MainEntryGenerator` | an executable whose `main_package` declares Go's `main` and no entry point | The C# entry point, `Main() => MainThread.Run(main)`: Go's `main` runs as the main goroutine on a thread reserving Go's 1 GB stack. |
| `BoundedGoroutineInterceptorGenerator` | `[assembly: GoBoundedGoroutine(...)]` records (in `package_info.cs`), each naming a `goǃ` call the converter proved cannot recurse | An interceptor of that `goǃ` call that starts the goroutine on golib's smaller stack reservation; a record that lands on no such call fails the build (`GO2CS0010`). |
| `TwinGenerator` | a project built with `GoTwins=true` (the opt-in M:N scheduler) | A hidden async twin beside each converted function that can park, so a goroutine run with `GO2CS_MN=1` waits without holding a pool thread ([Async twins](AsyncTwins.md)); inert otherwise. |
| `GoFrameRuleGenerator` | every file that names golib's `GoFrame` | `GO2CS0016`, refusing any copy, store or capture of a function's defer list. It is a generator, not an analyzer, so it still runs when `RunAnalyzers` is off. |
| `NewCallbackShapeGenerator` | a call of `syscall.NewCallback` or `syscall.NewCallbackCDecl` | A module initializer registering each callback's func type, so Native AOT compiles the generic binder the callback needs. |
| `ExtensionHostListGenerator` | every converted project | `[assembly: GoExtensionHostList]` and one `[assembly: GoExtensionHost(typeof(X))]` per top-level static class, which golib's extension-method scan reads in place of `Assembly.GetTypes()` under Native AOT. `go.arrays`, which is built without this generator, states its own empty list (`InlineArrays.cs`). |

Six analyzers ship beside them: `StringLiteralBindingAnalyzer` fails the build when a C# string literal in
converted code binds a C# type where Go has a `string`; `StackAppendBufferAnalyzer` fails it when a
stack-append buffer is passed as anything but a plain local; `MethodLimitAnalyzer` fails it on a type with
more methods than the .NET runtime loads (`GO2CS0012`); `MethodHolderNameAnalyzer` fails it when a name in a
method-holder class binds another member than its package's (`GO2CS0013`); `RefusalDowngradedAnalyzer`
warns, in every build, on each refusal a conversion downgraded with `-warn` (`GO2CS0011`); and
`GoFrameRuleAnalyzer` binds the `GoFrame` uses `GoFrameRuleGenerator` could not bind alone and reports them with
the same code.

## Runtime type map (`src/core/golib/`)

| Go | C# (golib) |
|---|---|
| slice | `slice<T>` (array + low/high/cap) — `slice.cs` |
| array | `array<T>` — `array.cs` |
| map | `map<K,V>` (a `Dictionary`, no lock, as Go's map takes none) — `map.cs` |
| channel | `channel<T>` (queue + wait handles) — `channel.cs` |
| string | `@string` (UTF-8 backed) — `string.cs`; `sstring`, a zero-copy stack view for a non-escaping `string([]byte)` — `sstring.cs` |
| `interface{}` / `any` | `object` |
| builtins (`append`,`len`,`cap`,`make`,`copy`,`panic`,`recover`,`close`,`delete`,`...` spread) | `builtin.cs` (the large one) |
| `nil` | `NilType` + `null` for heap refs |
| pointer-to-value boxing | `ж<T>` heap box |
| `int`/`uint` (platform-sized) | `nint`/`nuint` |
| `uint8`/`rune`/`complex128`/… | aliases (`byte`/`int32`/`Complex`) via global usings |
| `uintptr` | the `uintptr` struct — `uintptr.cs` |
| panic / runtime error | `PanicException` / `RuntimeErrorPanic` |
| per-call `defer` list | `GoFrame` (struct, never copied: GO2CS0016; LIFO drain) — `GoFrame.cs` |

See [`ConversionStrategies.md`](ConversionStrategies.md) for a high-level, example-driven tour of the
per-construct mapping, and [`ConversionStrategies-Reference/`](ConversionStrategies-Reference/README.md) for the
exhaustive rationale and edge cases behind each one.
