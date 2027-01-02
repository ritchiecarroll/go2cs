# go2cs 1.26.12.4: what is new

![go2cs](../images/go2cs-small.png)

> The page of the January 4, 2027 announcement in the
> [go2cs News Archive](../NEWS.md#january-4-2027--loops-over-iterators-read-like-go-many-wrong-results-are-cured-and-native-programs-are-smaller).

<!-- The date stands here, in NEWS.md (the heading), in README.md, and in the link to that heading's anchor.
     2027-01-01 (P6; COORD's order 20270101T204827Z): written from claude/c1-union-third e05d43f4b6, its KnownIssues.md and the mails of
     the seats that were to join it. 2027-01-02: read again against the candidate's Known issues, 439f6903d2, whose 87 cured entries are the source of
     the lists below. MEASURE marks a number to be read on the candidate, and is gone when the page is published. -->

The standard library is still converted from Go 1.26.12. Update the `go2cs` tool and convert your program again: many of the fixes are in
the C# that it writes. [When you update](#when-you-update) says what to look at.

## Cured: results that were not Go's, with no error

Each of these gave a wrong result or a wrong line, and nothing reported it.

- **A string made from bytes could change later.** After `s := string(buf)`, in code that only compares `s` or reads its bytes, as a parser
  does, `s` could show what was written into `buf` afterwards.
  [Details](../KnownIssues.md#a-string-made-from-bytes-can-show-what-is-written-to-them-later)
  <!-- J685. -->
- **A store through a converted pointer could be lost,** and could change another variable. It took a function such as
  `func bits(p unsafe.Pointer) *uint64 { return (*uint64)(p) }`, called with the address of a field in a struct that also holds a string or
  a pointer, and a garbage collection after it.
  [Details](../KnownIssues.md#a-converted-pointer-to-a-field-names-the-old-place-after-a-collection)
  <!-- J698. -->
- **An array could change after you stored it.** `interface{}(x)`, `for _, v = range list` with an interface variable `v`, a range over a
  function, and a function made by `reflect.MakeFunc` shared the array with the original, so a later write to one showed in the other. It is
  the same for a struct with an array in it.
  [An interface](../KnownIssues.md#an-explicit-conversion-to-an-interface-can-share-the-operands-array),
  [a range with an interface variable](../KnownIssues.md#an-array-that-a-range-stores-in-an-interface-variable-follows-the-slice),
  [a range over a function](../KnownIssues.md#the-variable-of-a-range-over-a-function-can-share-the-iterators-array),
  [`reflect.MakeFunc`](../KnownIssues.md#a-func-made-by-reflect-makefunc-shares-the-arrays-of-its-arguments-and-results)
  <!-- J581, J662, C3's three. -->
- **A log line could still name the wrong place,** in a program built with `-c Release`. It took a helper that adds to the number of
  functions to skip, `runtime.Caller(skip + 1)`, a logger behind an interface, as with `logr`, or a method kept in a variable, as with
  `zap.NewStdLog`. [Details](../KnownIssues.md#caller-depth-through-an-inlined-local-function)
  <!-- J632, J635, J637, J638, J639, and J664, which has no sentence of its own. -->
- **Two pointers to the same place could be unequal** where `unsafe` or `reflect` made one of them, for example where the pointer to a
  struct was made from the address of its only field. A map with such pointers as keys could miss them.
  [Details](../KnownIssues.md#a-pointer-to-the-only-field-of-a-struct-made-a-pointer-to-the-struct-is-not-equal-to-it)
  <!-- P1's join of the pointer branches; twelve entries. -->
- **A cleanup or a finalizer could run while its object was still in use,** and a weak pointer could lose it. This concerned a pointer made
  by a conversion, such as `(*[4]int)(s)`. [Details](../KnownIssues.md#a-weak-pointer-made-from-a-converted-pointer-is-lost-at-once)
  <!-- The same branch. -->
- **A field could be lost in a struct literal.** `lib.Counter{N: 1}` gave an `N` of 0 where the struct of the other package embeds an empty
  struct such as `noCopy` before it.
  [Details](../KnownIssues.md#a-struct-literal-of-another-package-loses-a-field-beside-an-embedded-empty-struct)
  <!-- J667. -->
- **Some numbers were wrong.** `1 << bits` as a `float64`, where `bits` is a constant with a type, gave 256 in place of 1.099511627776e+12.
  `-half * z` with a complex constant lost `z`, and a product of two `complex64` values could differ in its last digits or be `NaN`.
  [The shift](../KnownIssues.md#a-shift-by-a-constant-with-a-type-is-wrong-as-a-float),
  [the negated constant](../KnownIssues.md#a-negated-complex-constant-times-a-value-loses-the-value),
  [the product](../KnownIssues.md#a-product-of-two-complex64-values-can-differ-from-go)
  <!-- P2's constants and J582. -->
- **A goroutine could get `nil` in place of 0,** in `go func(v any) { … }(0)`.
  [Details](../KnownIssues.md#a-zero-given-to-a-go-statement-over-a-literal-with-an-any-parameter-is-nil)
  <!-- J696. -->
- **Calls on the left of an assignment could run in another order,** as in `n[next()], s[next()] = 7, [2]int{1, 2}`, where one of the values is
  an array. [Details](../KnownIssues.md#the-calls-in-the-targets-of-an-assignment-run-out-of-order-beside-an-array)
  <!-- J687. -->
- **`reflect.DeepEqual` could be false for two equal values** of an unnamed struct type.
  [Details](../KnownIssues.md#reflect-finds-two-equal-unnamed-structs-of-two-types)
  <!-- J611, d. An assertion to a slice of an unnamed type of another package, #79, is not in this release (claude/p1-shared-unnamed-types-2). -->
- **An embedded type of your own named `float`, `int` or `uint`** had the built-in type, so `%T` and a type switch gave `float64`.
  [Details](../KnownIssues.md#an-embedded-type-named-float-has-the-type-float64)
  <!-- J607. -->
- **`HeapAlloc` could read 17,592,186,044,415 MB, or 0,** in a program that reads `runtime/metrics` often.
  [Details](../KnownIssues.md#heapalloc-is-wrong-in-a-program-that-keeps-many-unsafe-pointers)
  <!-- J624, J644. -->
- **`testing.Benchmark` skipped `b.Run` and `b.RunParallel`,** and `b.StopTimer` did nothing, so its times were not those of your code.
  [Details](../KnownIssues.md#testing-benchmark-does-not-run-sub-benchmarks-or-parallel-benchmarks)
  <!-- J590. -->

## The C# reads more like your Go

<!-- J627 (P4). The C# below is from P4's samples of 20270101T172413Z; take it from the converter of the candidate. The C# of 1.26.12.3 was
     converted with the published tool on 2027-01-01 (P6), linux/amd64. -->
**A loop over an iterator is a `foreach`.** Here is a Go loop over `genFib()`, a function that returns an `iter.Seq[int]`:

```go
for n := range genFib() {
	if n >= 10 {
		break
	}
	fmt.Println(n)
}
```

1.26.12.3 wrote a call with the loop's body as a function:

<!-- illustration: a converted program of ten lines, beside its Go above -->
```csharp
var seqᴛ1 = genFib();
var rangeᴛ1 = new golib.RangeFuncState();
seqᴛ1([GoFunc("main-range1")] (nint n) => {
    rangeᴛ1.Enter();
    if (n >= 10) {
        return rangeᴛ1.Break();
    }
    fmt.Println(n);
    return rangeᴛ1.Continue();
});
rangeᴛ1.Exit();
```

1.26.12.4 writes the loop:

<!-- illustration: a converted program of ten lines, beside its Go above -->
```csharp
foreach (var n in genFib()) {
    if (n >= 10) {
        break;
    }
    fmt.Println(n);
}
```

It is the same for the iterators of the standard library, such as `maps.Keys(m)` and `strings.Lines(s)`. The iterator itself uses C#'s
`yield return`. Two kinds keep the longer form: a function whose result is written as `func(func(int) bool)` and not as `iter.Seq[int]`, and
an iterator that does more than yield, for example one with a `defer` in it.
[The rule](../ConversionStrategies-Reference/labels-and-loop-variables.md#a-loop-over-an-iterator-that-only-yields-is-a-plain-foreach)

Long loops run about as fast as before with .NET's just-in-time compiler. Under Native AOT each value takes about twice as long, 4
nanoseconds in place of 2.
<!-- P4, 20270101T184134Z, linux/amd64: JIT 1.75 then 1.3 to 2.2 ns a value in long loops, 16 then 22 in loops of 3; Native AOT 2.1 then 4.2, and 13 then 26. -->

**A string stands where you wrote it.** For `var v any = "hello"`, 1.26.12.3 put the text into a field above the function:

<!-- illustration: a converted program of ten lines, beside its Go above -->
```csharp
private static readonly object helloˢ = (@string)"hello"u8;
// ...
any v = helloˢ;
```

Now it is one line:

<!-- illustration: a converted program of ten lines, beside its Go above -->
```csharp
any v = (@string)"hello";
```

If your program uses a large text over and over, the option `-hoist-literals` brings the fields back.
[What a literal costs](../Tuning.md#what-a-literal-costs-at-each-run)
<!-- J626. -->

**A constant goes into a call as it is.** With `const col = 30` in a function, `fmt.Println(col)` is now `fmt.Println(col)` in C# too. It was
`fmt.Println((nint)(col))`.
<!-- J631. -->

## More programs build and run

- **Terminal programs on Linux.** A program could end at its start with `bad address`, where its code declares a type of its own over one of
  the system's, such as `type termios syscall.Termios` in `termbox-go`.
  [Details](../KnownIssues.md#a-system-call-with-a-type-defined-over-a-struct-with-an-array-gives-bad-address)
  <!-- J676. -->
- **Programs that ended too early,** where `main` calls `runtime.Goexit` and only a timer is left to go on.
  <!-- J674; it has no entry of its own. -->
- **Programs over `golang.org/x/tools/go/callgraph`.** A function that a package pulls by name from another package of its module, with
  `//go:linkname`, works now.
  [Details](../KnownIssues.md#a-function-pulled-by-name-from-another-package-of-a-module-stops-at-its-first-call)
  <!-- J653. -->
- **A packet filter on a connection,** `SetBPF` of `golang.org/x/net/ipv4` and `ipv6` on Linux, no longer panics.
  [Details](../KnownIssues.md#the-bytes-of-a-struct-that-holds-a-pointer-panic-at-the-first-read)
  <!-- J654. -->
- **About 30 kinds of Go code that stopped the C# build,** among them: `unsafe.SliceData` of a slice type with a name, as in the JavaScript
  engine `goja`; a string made from bytes that a function literal compares; types named by a C# keyword; the address of a field of a variadic
  argument; a dot import beside another package of the same name; and a constant expression with a number like `0xF0000000`.
  <!-- The entries whose heading ends in "does not build" or "can fail to build". J663 and J665 are in the candidate; the sentence that the tests of
       ginkgo run is out until P5 has named it ready (COORD 20270101T234444Z). Issue 105, programs that hung at their start, is not in this release. -->
- **The stack trace of a panic in a deferred call** names the functions that led there. It had only the lines of the deferred call.
  [Details](../KnownIssues.md#a-panic-raised-by-a-deferred-call-prints-a-short-stack-trace)
  <!-- J584, J646. -->

**87 known issues are fixed in all.** [Known issues](../KnownIssues.md#issues-in-older-versions) has each one, with a way around it
if you stay on an older release.
<!-- The headings with "1.26.12.3 or earlier" or "1.26.12.3 packages or earlier" in docs/KnownIssues.md at 439f6903d2. No message since
     nuget-1.26.12.3 has "Fixes #N". To be counted again on the candidate. -->

## Smaller and faster

| What | System | 1.26.12.3 | 1.26.12.4 |
|:--|:--|--:|--:|
| The program of the [walkthrough](../ConvertingAModule.md), as Native AOT | win-x64 | 223 MB | MEASURE |
| One call of `math.Sqrt` | linux-x64 | 45 ns | 5 ns |

<!-- Native AOT: i9, 428053f436: 223.2 to 177.5 MB for that change alone; the pointer work and the foreach loops add to it. To be read by i9 on the candidate.
     math.Sqrt: P2, claude/p2-math-instructions, linux/amd64, five million calls. The 45 ns were read with the published 1.26.12.2. -->

- **A Native AOT program is smaller,** because it no longer holds every method of golib's pointer class once for each pointer type in it.
  <!-- claude/i9-assert-keep-2. -->
- **`math.Sqrt`, `FMA`, `Floor`, `Ceil`, `Trunc` and `RoundToEven`** run as one machine instruction, as in Go.
  [Details](../KnownIssues.md#math-sqrt-of-a-negative-number-has-other-bits-and-math-sqrt-is-slow)
- **Asking for the caller takes the same time from deep code.** `runtime.Caller` read the whole stack, so a log line cost more the deeper it
  was called. Under Native AOT it still does.
  <!-- J620, claude/c1-callers-read-the-top. 650 microseconds at 4,000 calls deep before. -->

## Also new

- **Windows on Arm64 is validated** with Go's own tests, for 238 of the 239 packages of the standard library; `runtime` is still open.
  [Where go2cs runs](../Limitations.md#platforms-and-toolchain)
  <!-- J541. -->
- **Try go2cs without installing it:** write some Go on [play.go2cs.net](https://play.go2cs.net), read the C# it becomes, and run both.
  <!-- On the front page since 2026-12-31. -->

## When you update

```shell
dotnet tool update -g go2cs
```

Then convert your program again, with the same command and into the same folder.

- **Convert your own libraries again too,** if you converted them apart from the program. The log lines, for example, are right only where
  the library that logs and the program that calls it are both converted with this release.
- **The C# changes in many places that your Go did not,** because of the loops and the strings above. Commit the new C# on its own, so that
  your next change stays easy to read.
- **Stored results can change.** A hash, a file or a test that holds one of the wrong numbers above has Go's number after the update.
- **`error NU1107`** in a C# project that uses a converted module from NuGet, a `nugetgo.*` package: keep the project's `go.*` packages at
  1.26.12.3 until that package has a revision for 1.26.12.4, or reference at 1.26.12.4 each `go.*` package that it depends on
  ([Known issues](../KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore)).

Nothing public was removed from the `go.*` packages, so C# code over 1.26.12.1, 1.26.12.2 or 1.26.12.3 keeps building, and a library
converted with one of them keeps working beside the new packages. If you come from a release before 1.26.12.1, read
[what 1.26.12.1 changed](release-1-26-12-1.md#upgrading-from-an-earlier-release) as well.
<!-- To be read on the candidate: the guard that compares the public members with 1.26.12.3. -->
