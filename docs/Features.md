# go2cs features

What the converter does for you, then how much of Go it covers, then real converted files to judge it
by. For where it falls short, see [Limitations](Limitations.md). For a feature-by-feature table of what
works, what works with limits and what does not yet, see [Go feature support](GoFeatureSupport.md).

## What the converter does

- **Output that reads like the Go it came from.** Receiver methods become extension methods, multiple
  returns become tuples and embedded structs become promoted fields. Numeric literals keep Go's
  formatting, and `-comments` carries the Go comments across. The machinery behind Go's semantics
  stays out of the converted files, in a runtime library and compile-time source generators.
- **Whole modules, not only files.** `-recurse=nuget` converts a module and every third-party package it
  imports, in dependency order, and writes a C# project and solution for each, ready to build
  ([Converting a real-world Go module](ConvertingAModule.md)).
- **Nothing to stage.** With `-recurse=nuget` the standard library, the runtime and the source
  generators are NuGet package references. A third-party module that someone has already converted and
  published is referenced as its package too, pinned with its hash in a lock file
  ([Mapping modules to NuGet packages](ConvertingAModule.md#mapping-modules-to-nuget-packages)).
- **A built-in check against Go's own tests.** `-tests` converts a package's `_test.go` suite, builds
  and runs it, runs `go test`, and compares the two verdict for verdict
  ([Validate a converted test suite](BuildingGo2cs.md#validate-a-converted-test-suite)). The same command validates a whole module.
- **Platform-aware conversion.** Files are selected by build tag, `GOOS` and `GOARCH` as Go selects
  them, for the platform you name with `-platforms`.
- **Repeatable output.** The same input converts to the same bytes, so converted code diffs cleanly
  in source control.
- **Errors your tools already read.** A problem in the Go input is reported in MSBuild's error format
  with a `GO2CS` code, which CI logs and editors pick up ([Diagnostics](CommandLine.md#diagnostics)).
- **Hand-written files survive.** A file you mark as manually converted is left alone by the next
  conversion ([how](ConversionStrategies.md#manually-converted-declarations)).
- **Managed first.** The output is portable managed C#. Native interop is a last resort, not the
  default.
- **Ordinary .NET deployment.** A converted program builds with `dotnet build`, runs with `dotnet run`
  and publishes self-contained with `dotnet publish`; a native launcher is built beside the assembly.

## Go language coverage

go2cs converts the full Go language surface except a few forms, which it reports and does not yet
convert: a generic type alias whose target is an anonymous struct or interface type
(`type A[T any] = struct{…}`); three shapes of a generic call over a pointer element: one whose
constraint shares the element's storage and names a type constrained the same way (`Walk[*Node]` under
`Walk[N Tree[N]]` with `Children() []N` and `Forest() *Forest[N]`, refused with `GO2CS2002`), and the shapes refused as `GO2CS2005` and `GO2CS2006`; a few sites in generic code
that go2cs's shape witness cannot reach yet (`GO2CS2013`); an identifier spelled like a name go2cs generates
(`GO2CS2015`); and another package's unexported interface method met only through an interface in a field that package
does not export (`GO2CS2016`). [Limitations](Limitations.md#what-wont-make-the-trip) and the
[diagnostic codes](DiagnosticCodes.md) have the detail.

**Types & values**

- Slices and arrays (backing-array aliasing preserved, as in Go), maps, and UTF-8-backed `@string`
- `int` / `uint` as platform-width native integers; named numeric types and untyped-constant semantics
- Constants and `iota`, preserving Go's numeric literal formatting (hex, binary, underscores, exponents)
- Pointers with automatic heap-boxing driven by escape analysis; `nil`; `unsafe.Pointer`
- Type definitions and aliases — including exported aliases that resolve across assembly boundaries, and Go 1.24 generic aliases, which render as their target type (except one whose target is an anonymous struct or interface)

**Functions & methods**

- Multiple return values and named results, as tuples
- Receiver methods as extension methods, with distinct pointer- and value-receiver overloads
- Function values, closures (honoring Go's shared-storage capture semantics), and variadic functions
- `defer` / `panic` / `recover`, including named results observed and mutated by deferred closures

**Concurrency**

- Goroutines with Go's semantics, each on its own thread by default, or on a small shared pool with
  [async twins](AsyncTwins.md) (experimental, opt-in)
- Channels with channel-operator (`<-`) lowering, and `select`-statement lowering

**Composition & polymorphism**

- Struct embedding with promoted fields and methods (multi-hop and cross-package)
- Interfaces, satisfied structurally in Go and realized as nominal C# glue via Roslyn source generators
- Type assertions and type switches
- Generics: type parameters and constraints (unions, `comparable`, `~`-underlying, method sets)

**Control flow & packaging**

- `for` / `range`, labeled `break` / `continue`, expression and type switches, Go 1.22 loop variables
- The built-ins: `append`, `len`, `cap`, `make`, `new`, `copy`, `delete`, `close`, …
- Packages mapped to namespaces; cross-package imports compiled as separate, referenced assemblies
- Build-tag and `GOOS` / `GOARCH` platform file selection, and deterministic, byte-stable output

See [`ConversionStrategies.md`](ConversionStrategies.md) for an example-driven tour of how each construct
maps to C# (with [`ConversionStrategies-Reference/`](ConversionStrategies-Reference/README.md) for the full detail).

## What the C# shows that Go does for you

Go does some things that your source does not mention. The C# writes them out, so a converted file can also teach you something
about your Go. Each example here was converted and run, and prints the same in both languages. A
[table of glyphs](ConversionStrategies.md#reading-converted-code-names-and-glyphs) explains signs such as `Ꮡ` and `ᴛ`, which you will
meet in every converted file.

**Go takes an address for you.** `wg.Wait()` looks like a call on a value. But `sync` declares the method on a pointer,
`func (wg *WaitGroup) Wait()`, so Go calls `(&wg).Wait()`:

```go
var wg sync.WaitGroup
wg.Go(func() { fmt.Println("in a goroutine") })
wg.Wait()
```

<!-- source (not checked): the program of 2026-12-28 below, converted by go2cs 1.26.12.2 (C5) -->
```csharp
ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
Ꮡwg.Go([GoFunc("wait.func1")] () => {
    fmt.Println("in a goroutine");
});
Ꮡwg.Wait();
```

The sign `Ꮡ` marks an address, so `Ꮡwg` is Go's `&wg`, and `wg` is the variable itself.

**Go moves a local variable to the heap.** A function's variables normally end with the function. `wg.Go` starts a goroutine that
uses `wg` later, so `wg` must be somewhere that does not end. The C# says so with `heap(…)`. Go does the same and tells you
only when you ask: `go build -gcflags=-m` prints `moved to heap: wg`.

**It does not, when nothing keeps the address.** Here `add` also has a pointer to `c`, but only while it runs:

```go
func (c *counter) add() { c.n++ }

var c counter
c.add()
```

<!-- source (not checked): the same program -->
```csharp
internal static void add(this ref counter c) { c.n++; }

counter c = default;
c.add();
```

There is no `heap` here, only a plain C# `ref`, and Go's report has no `moved to heap` for this `c`. go2cs decides this for itself, by
rules of its own. In these two examples it agrees with Go; [Pointers](ConversionStrategies.md#pointers) says where it can differ.

**`defer` takes its arguments at once.** The call waits until the function ends, but not the value of `name`:

```go
name := "first"
defer fmt.Println("deferred:", name) // prints first
name = "second"
```

<!-- source (not checked): the same program -->
```csharp
@string name = "first";
defer(ᴛ1 => fmt.Println("deferred:", ᴛ1), name, ref ᒐ);
name = "second";
```

In the C#, `name` is handed over in the line with `defer`, before it changes.

**A copied array is a new array, and a copied slice is not.** In Go both are written `b := a`:

```go
a := [3]int{1, 2, 3}
b := a
b[0] = 9 // a is still [1 2 3]
```

<!-- source (not checked): the same program -->
```csharp
var a = array<nint>([1, 2, 3]);
var b = a.Clone();
b[0] = 9;
```

For an array, the C# has `Clone()`, a copy of every element. For a slice it has a plain assignment, as in `var starsʗ1 = stars;`
on the [first page](README.md#how-the-c-looks): both names share the elements, so what a goroutine writes to one is seen in the other.

<!-- 2026-12-28 (C5; COORD's order, after the owner's question about wg). One program with these functions, Go 1.26.12 and the public
     1.26.12.2, linux-x64: the outputs are equal (1; in a goroutine; now: second, deferred: first; [1 2 3] [9 2 3]). go build -gcflags=-m:
     "moved to heap: wg", "c does not escape" for add's receiver, and no "moved to heap" for the variable c. WaitGroup.Go starts the
     goroutine that calls wg.Done (src/sync/waitgroup.go). -->

## Real standard-library conversions, side by side

The goal — *reads like Go* — is easiest to judge on real code. Below are converted standard-library files
next to their original **Go 1.26.12** source, in order of increasing richness:

| Package | Go 1.26.12 source | Converted C# | What it shows |
|:--|:--|:--|:--|
| `errors` | [errors.go](https://github.com/golang/go/blob/go1.26.12/src/errors/errors.go) | [errors.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/errors/errors.cs) | Error values and an unexported type satisfying the `error` interface. |
| `cmp` | [cmp.go](https://github.com/golang/go/blob/go1.26.12/src/cmp/cmp.go) | [cmp.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/cmp/cmp.cs) | Generics with an ordered-type constraint. |
| `unicode/utf8` | [utf8.go](https://github.com/golang/go/blob/go1.26.12/src/unicode/utf8/utf8.go) | [utf8.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/unicode/utf8/utf8.cs) | Constants keeping Go's hex/binary literal formatting; arrays and structs. |
| `sort` | [search.go](https://github.com/golang/go/blob/go1.26.12/src/sort/search.go) | [search.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/sort/search.cs) | Binary search driven by a `func(int) bool` closure. |
| `strings` | [reader.go](https://github.com/golang/go/blob/go1.26.12/src/strings/reader.go) | [reader.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/strings/reader.cs) | A struct with receiver methods, tuple returns, and interface implementation. |
| `container/list` | [list.go](https://github.com/golang/go/blob/go1.26.12/src/container/list/list.go) | [list.cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/container/list/list.cs) | A doubly-linked list — pointers and receiver methods. |

Browse the whole set under [`src/core`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core).

The [Tour of go2cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/tour/README.md) shows both sides live:

[![Tour of go2cs showing Go and generated C# side by side](images/tour-of-go2cs.png)](images/tour-of-go2cs.png)
