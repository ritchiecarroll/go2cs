<!-- DRAFT, the GitHub release body of 1.26.12.4, to paste without this comment. Made from docs/news/release-1-26-12-4.md on claude/p6-release-1-26-12-4,
     498339ecf2; that page says in comments which sentences wait for a branch. MEASURE marks a number to be read on the candidate. -->

**NuGet 1.26.12.4.** The standard library is still converted from Go 1.26.12. Update the `go2cs` tool and convert your program again: many of the fixes are in the C# that it writes. [When you update](https://github.com/ritchiecarroll/go2cs/blob/master/docs/news/release-1-26-12-4.md#when-you-update) says what to look at.

## Cured: results that were not Go's, with no error

Each of these gave a wrong result or a wrong line, and nothing reported it.

- **A string made from bytes could change later.** After `s := string(buf)`, in code that only compares `s` or reads its bytes, as a parser does, `s` could show what was written into `buf` afterwards.
- **An array could change after you stored it.** `interface{}(x)`, `for _, v = range list` with an interface variable `v`, a range over a function, and a function made by `reflect.MakeFunc` shared the array with the original, so a later write to one showed in the other. It is the same for a struct with an array in it. [The range over a function](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#the-variable-of-a-range-over-a-function-can-share-the-iterators-array)
- **A log line could still name the wrong place,** in a program built with `-c Release`. It took a helper that adds to the number of functions to skip, `runtime.Caller(skip + 1)`, a logger behind an interface, as with `logr`, or a method kept in a variable, as with `zap.NewStdLog`. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#caller-depth-through-an-inlined-local-function)
- **Two pointers to the same place could be unequal** where `unsafe` or `reflect` made one of them, for example where the pointer to a struct was made from the address of its only field. A map with such pointers as keys could miss them.
- **A cleanup or a finalizer could run while its object was still in use,** and a weak pointer could lose it. This concerned a pointer made by a conversion, such as `(*[4]int)(s)`. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-weak-pointer-made-from-a-converted-pointer-is-lost-at-once)
- **A field could be lost in a struct literal.** `lib.Counter{N: 1}` gave an `N` of 0 where the struct of the other package embeds an empty struct such as `noCopy` before it. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-struct-literal-of-another-package-loses-a-field-beside-an-embedded-empty-struct)
- **Some numbers were wrong.** `1 << bits` as a `float64`, where `bits` is a constant with a type, gave 256 in place of 1.099511627776e+12. `-half * z` with a complex constant lost `z`, and a product of two `complex64` values could differ in its last digits or be `NaN`. [The shift](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-shift-by-a-constant-with-a-type-is-wrong-as-a-float), [the negated constant](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-negated-complex-constant-times-a-value-loses-the-value), [the product](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-product-of-two-complex64-values-can-differ-from-go)
- **A type assertion could be false for a value of another package.** `lib.Load().([]struct{ N int })` failed where the package made exactly such a slice. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#an-assertion-to-a-slice-or-map-of-an-anonymous-type-is-false-for-another-packages-value)
- **An embedded type of your own named `float`, `int` or `uint`** had the built-in type, so `%T` and a type switch gave `float64`. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#an-embedded-type-named-float-has-the-type-float64)
- **`HeapAlloc` could read 17,592,186,044,415 MB, or 0,** in a program that reads `runtime/metrics` often. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#heapalloc-is-wrong-in-a-program-that-keeps-many-unsafe-pointers)
- **`testing.Benchmark` skipped `b.Run` and `b.RunParallel`,** and `b.StopTimer` did nothing, so its times were not those of your code. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#testing-benchmark-does-not-run-sub-benchmarks-or-parallel-benchmarks)

## The C# reads more like your Go

**A loop over an iterator is a `foreach`.** Here is a Go loop over a function that yields numbers:

```go
for n := range genFib() {
	if n >= 10 {
		break
	}
	fmt.Println(n)
}
```

1.26.12.3 wrote a call with the loop's body as a function:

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

```csharp
foreach (var n in genFib()) {
    if (n >= 10) {
        break;
    }
    fmt.Println(n);
}
```

The iterator itself uses C#'s `yield return`. An iterator that C# cannot write so, for example one with a `defer` in it, keeps the longer form. Long loops run about as fast as before with .NET's just-in-time compiler. Under Native AOT each value takes about twice as long, 4 nanoseconds in place of 2.

**A string stands where you wrote it.** For `var v any = "hello"`, 1.26.12.3 put the text into a field above the function:

```csharp
private static readonly object helloˢ = (@string)"hello"u8;
// ...
any v = helloˢ;
```

Now it is one line:

```csharp
any v = (@string)"hello";
```

If your program uses a large text over and over, the option `-hoist-literals` brings the fields back. [What a literal costs](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#what-a-literal-costs-at-each-run)

## More programs build and run

- **Terminal programs on Linux.** A program could end at its start with `bad address`, where its code declares a type of its own over one of the system's, such as `type termios syscall.Termios` in `termbox-go`.
- **Programs that hung at their start,** because a package variable waits for a goroutine that is started through an interface or a function value.
- **Programs that ended too early,** where `main` calls `runtime.Goexit` and only a timer is left to go on.
- **Programs over `golang.org/x/tools/go/callgraph`.** A function that a package pulls by name from another package of its module, with `//go:linkname`, works now. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-function-pulled-by-name-from-another-package-of-a-module-stops-at-its-first-call)
- **A packet filter on a connection,** `SetBPF` of `golang.org/x/net/ipv4` and `ipv6` on Linux, no longer panics. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#the-bytes-of-a-struct-that-holds-a-pointer-panic-at-the-first-read)
- **Code that stopped the C# build:** `unsafe.SliceData` of a slice type with a name, as in the JavaScript engine `goja`; a string made from bytes that a function literal compares; types named by a C# keyword; the address of a field of a variadic argument; a dot import beside another package of the same name; and the tests of `ginkgo`.
- **The stack trace of a panic in a deferred call** names the functions that led there. It had only the lines of the deferred call. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-panic-raised-by-a-deferred-call-prints-a-short-stack-trace)

**MEASURE reported issues are fixed in all.** [Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#issues-in-older-versions) has each one, with a way around it if you stay on an older release.

## Smaller and faster

| What | System | 1.26.12.3 | 1.26.12.4 |
|:--|:--|--:|--:|
| The program of the [walkthrough](https://github.com/ritchiecarroll/go2cs/blob/master/docs/ConvertingAModule.md), as Native AOT | win-x64 | 223 MB | MEASURE |
| One call of `math.Sqrt` | linux-x64 | 45 ns | 5 ns |

- **A Native AOT program is smaller,** because it no longer holds every method of golib's pointer class once for each pointer type in it.
- **`math.Sqrt`, `FMA`, `Floor`, `Ceil`, `Trunc` and `RoundToEven`** run as one machine instruction, as in Go. [Details](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#math-sqrt-of-a-negative-number-has-other-bits-and-math-sqrt-is-slow)
- **Asking for the caller takes the same time from deep code.** `runtime.Caller` read the whole stack, so a log line cost more the deeper it was called. Under Native AOT it still does.

## Also new

- **Windows on Arm64 is validated** with Go's own tests, for 238 of the 239 packages of the standard library; `runtime` is still open. [Where go2cs runs](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Limitations.md#platforms-and-toolchain)
- **Try go2cs without installing it:** write some Go on [play.go2cs.net](https://play.go2cs.net), read the C# it becomes, and run both.

## When you update

```shell
dotnet tool update -g go2cs
```

Then convert your program again, with the same command and into the same folder.

- **Convert your own libraries again too,** if you converted them apart from the program. The log lines, for example, are right only where the library that logs and the program that calls it are both converted with this release.
- **The C# changes in many places that your Go did not,** because of the loops and the strings above. Commit the new C# on its own, so that your next change stays easy to read.
- **Stored results can change.** A hash, a file or a test that holds one of the wrong numbers above has Go's number after the update.
- **`error NU1107`** in a C# project that uses a converted module from NuGet, a `nugetgo.*` package: keep the project's `go.*` packages at
  1.26.12.3 until that package has a revision for 1.26.12.4, or reference at 1.26.12.4 each `go.*` package that it depends on ([Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore)).

Nothing public was removed from the `go.*` packages, so C# code over 1.26.12.1, 1.26.12.2 or 1.26.12.3 keeps building, and a library converted with one of them keeps working beside the new packages. If you come from a release before 1.26.12.1, read [what 1.26.12.1 changed](https://github.com/ritchiecarroll/go2cs/blob/master/docs/news/release-1-26-12-1.md#upgrading-from-an-earlier-release) as well.
