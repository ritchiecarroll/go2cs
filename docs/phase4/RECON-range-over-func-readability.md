# RECON: range over a function, how the C# could read (J627 scout)

> **STATUS: options only, no seat and no cut (P4, 2027-01-01).** Asked by COORD 2027-01-01; G reads it, and the owner
> sees it before anything is cut. Base: master `c60bca05fb`. Box: linux/amd64, 4 cores, Go 1.26.12, .NET SDK 10.0.405,
> Release JIT. Follows [DESIGN-range-over-func-direct.md](DESIGN-range-over-func-direct.md) section 5. The prototypes are
> hand-edited copies of the converter's output; no converter or golib source was changed.

## 1. Short answer

| Route | How the loop reads | ns an element, long loop / loops of 3 | Frame names in the body | Loops it covers |
|:--|:--|:--|:--|:--|
| today: direct call | state variables, `Enter`, `Break`, `Exit` | 1.8 to 2.8 / 15.1 | as Go | all but the kept ones |
| (a) `foreach` | exactly the goal | 1.5 / 19 | **not Go's** | about half |
| (b) golib helper | `range(genFib(), n => { ... })` | 3.7 to 4.2 / 23 | as Go, once the helper's frames are hidden | all that are direct today |
| (c) bare direct call | `genFib()(n => { ... })` | 2.1 to 2.4 / 15 | as Go | about half |

For scale: Go itself measured 2.0 and 26; the old coroutine `foreach` measured 800 to 2,600 long and 3,000 to 7,000
for loops of 3.

**Only (a) reaches the goal line, and it misses one item of the bar: inside the loop body there is no `main-range1`
frame and no iterator frame.** P4's view: if frame names must hold, take (c) where the iterator qualifies and leave the
rest as it is (cheap, no library change), or (b) for one shape everywhere. If the owner values `foreach` more than
frames inside loop bodies, (a) is worth a seat.

## 2. The program (Go by Example, "range over iterators")

```go
func (lst *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := lst.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 1, 1

		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	lst := List[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	for e := range lst.All() {
		fmt.Println(e)
	}

	all := slices.Collect(lst.All())
	fmt.Println("all:", all)

	for part := range strings.SplitSeq("go2cs range over func", " ") {
		fmt.Println("part:", part)
	}

	for n := range genFib() {
		if n >= 10 {
			break
		}
		fmt.Println(n)
	}
}
```

Types, `Push` and the `using` lines are the same under every route and are left out. Today's form, (a) and (b) were
built and run: each printed what `go run` prints. (c) was timed, not built as this program.

## 3. The iterator functions

**Today, (b) and (c)** (unchanged):

```csharp
public static iter.Seq<T> All<T>(this ж<List<T>> Ꮡlst) {
    return [GoFunc("(*List[...]).All.func1")] (Func<T, bool> yield) => {
        for (var e = Ꮡlst.Value.head; e != nil; e = e.next) {
            if (!yield(e.val)) {
                return;
            }
        }
    };
}

internal static iter.Seq<nint> genFib() {
    return [GoFunc("genFib.func1")] (Func<nint, bool> yield) => {
        nint a = 1;
        nint b = 1;

        for (;;) {
            if (!yield(a)) {
                return;
            }
            (a, b) = (b, a + b);
        }
    };
}
```

**(a)**: the iterator is written once, as a C# iterator; Go's push form is made from it.

```csharp
public static iter.Seq<T> All<T>(this ж<List<T>> Ꮡlst) {
    return iterator(All_func1);

    [GoFunc("(*List[...]).All.func1")] IEnumerable<T> All_func1() {
        for (var e = Ꮡlst.Value.head; e != nil; e = e.next) {
            yield return e.val;
        }
    }
}

internal static iter.Seq<nint> genFib() {
    return iterator(genFib_func1);

    [GoFunc("genFib.func1")] static IEnumerable<nint> genFib_func1() {
        nint a = 1;
        nint b = 1;

        for (;;) {
            yield return a;
            (a, b) = (b, a + b);
        }
    }
}
```

Behind it, in the `iter` package (the whole hidden part):

```csharp
public sealed class PullSeq<V>(Func<IEnumerable<V>> body) {
    public IEnumerable<V> Body() => body();

    public void Push(Func<V, bool> yield) {
        foreach (V v in body()) {
            if (!yield(v)) {
                return;
            }
        }
    }
}

public static iter.Seq<V> iterator<V>(Func<IEnumerable<V>> body) => new(new PullSeq<V>(body).Push);

public static IEnumerator<V> GetEnumerator<V>(this iter.Seq<V> seq) =>
    seq.Target is PullSeq<V> pull ? pull.Body().GetEnumerator() : throw new InvalidOperationException();
```

## 4. `main`'s loops

**Today:**

```csharp
    // for e := range lst.All()
    var seqᴛ1 = Ꮡlst.All();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (nint e) => {
        rangeᴛ1.Enter();
        fmt.Println(e);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    var all = slices.Collect(Ꮡlst.All());
    fmt.Println("all:", all);

    // for part := range strings.SplitSeq("go2cs range over func", " ")
    var seqᴛ2 = strings.SplitSeq("go2cs range over func", " ");
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("main-range2")] (@string part) => {
        rangeᴛ2.Enter();
        fmt.Println("part:", part);
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();

    // for n := range genFib()
    var seqᴛ3 = genFib();
    var rangeᴛ3 = new golib.RangeFuncState();
    seqᴛ3([GoFunc("main-range3")] (nint n) => {
        rangeᴛ3.Enter();
        if (n >= 10) {
            return rangeᴛ3.Break();
        }
        fmt.Println(n);
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
```

**(a):**

```csharp
    foreach (var e in Ꮡlst.All()) {
        fmt.Println(e);
    }

    var all = slices.Collect(Ꮡlst.All());
    fmt.Println("all:", all);

    foreach (var part in strings.SplitSeq("go2cs range over func", " ")) {
        fmt.Println("part:", part);
    }

    foreach (var n in genFib()) {
        if (n >= 10) {
            break;
        }
        fmt.Println(n);
    }
```

**(b):**

```csharp
    // for e := range lst.All()
    range(Ꮡlst.All(), [GoFunc("main-range1")] (nint e) => {
        fmt.Println(e);
    });

    var all = slices.Collect(Ꮡlst.All());
    fmt.Println("all:", all);

    // for part := range strings.SplitSeq("go2cs range over func", " ")
    range(strings.SplitSeq("go2cs range over func", " "), [GoFunc("main-range2")] (@string part) => {
        fmt.Println("part:", part);
    });

    // for n := range genFib()
    range(genFib(), [GoFunc("main-range3")] (nint n) => {
        if (n >= 10) {
            return false;
        }
        fmt.Println(n);
        return true;
    });
```

**(c):** today's direct call without the state object, only where the iterator is one that cannot misuse `yield`.

```csharp
    // for e := range lst.All()
    Ꮡlst.All()([GoFunc("main-range1")] (nint e) => {
        fmt.Println(e);
        return true;
    });

    var all = slices.Collect(Ꮡlst.All());
    fmt.Println("all:", all);

    // for part := range strings.SplitSeq("go2cs range over func", " ")
    strings.SplitSeq("go2cs range over func", " ")([GoFunc("main-range2")] (@string part) => {
        fmt.Println("part:", part);
        return true;
    });

    // for n := range genFib()
    genFib()([GoFunc("main-range3")] (nint n) => {
        if (n >= 10) {
            return false;
        }
        fmt.Println(n);
        return true;
    });
```

## 5. What each route breaks or leaves

### (a) `foreach`

- **Which iterators qualify:** every `yield` is `if !yield(x) { return }` (or `break` of the loop the function ends
  with) or the function's last statement; no `defer` or `recover`; `yield` is not passed on and not called inside a
  function literal. `yield return x` says those shapes exactly. Everything else keeps its lambda.
- **Which loops become `foreach`:** those whose range expression calls a function the converter knows qualifies. A
  range over a value (a parameter, a field: `slices.Collect`'s own loop) keeps today's form, because the C# cannot
  know a pull form is there and the only `foreach` left for it is the 1.5 microsecond one. So one program shows two
  shapes.
- **Across packages** the converter must record which functions qualify (`package_info.cs`), and every package with a
  qualifying iterator emits differently, the standard library included.
- **Frames.** Measured with `runtime.Callers`. In the body: Go and today print `main-range1 < count.func1 < main`;
  (a) prints `main.main` alone, because the iterator is not on the stack while the body runs. So `runtime.Caller` in a
  loop body answers differently, and a panic trace loses two frames. Nothing can restore this. Inside the iterator the
  prototype printed `main.MoveNext` for `main.count.func1`; that one golib can cure by naming a C# iterator's frame
  from its `[GoFunc]`.
- **Allocation** on a short loop: 19 ns an element in loops of 3 against today's 15. A direct-call consumer of a
  qualifying iterator (`slices.Collect`) pays for the derived push form: 2.4 / 27 against 2.1 / 15.
- **Checks and `panic`:** a qualifying iterator cannot misuse `yield` or recover a body's panic, so Go's four checks
  cannot fire. `defer`, `recover`, `goto`, labeled jumps and a parking body are native C# in a `foreach`, so the loops
  kept on the coroutine today for those reasons could leave it (by construction, not run).
- **Debugger:** steps as any `foreach` and C# iterator (by construction, not run: this box has no debugger).
- **Size: large.** Iterator emission, the package record, golib's frame naming, a full reconvert, and `iter.Seq2`
  (not prototyped).

### (b) helper

- The body returns `false` for `break` and `true` for `continue`; a body with neither returns nothing. A reader has
  to know that. Named values (`return Break;`) would read better.
- `return` and jumps out of the loop keep the `#next` and result variables and the tests after the call.
- Go's checks stay, inside the helper. Measured on a program with an iterator that ignores `false`, one that
  swallows the body's panic, and a panic through a deferring iterator: today's form and the helper both print what Go
  prints.
- The same loops stay on the coroutine as today (`defer`, `recover`, parking body).
- One more delegate call an element: 3.7 to 4.2 against 2.1 long.
- The prototype's own frames showed in the trace (`range.func0`, `range[...]`); golib must hide them.
- **Size: small to medium.** golib or `iter`, the lowering's emission, goldens.

### (c) bare direct call

- Same speed, same frames, same jumps as today; no library change.
- Reads well only without `return`, labels or `goto` out of the body; those keep their variables.
- Only for qualifying iterators, by the same rule as (a); other loops keep the state object, so again two shapes.
- `break` is still `return false`.
- **Size: small to medium.** The qualifying test and the package record, the emission, goldens.

## 6. How many loops qualify

Counted with `go/types`, by the rule in (a).

| Code | Iterator functions that qualify | Range-over-func loops that qualify |
|:--|:--|:--|
| standard library | 42 of 57 | 17 of 33 |
| standard library tests | 23 of 38 | 53 of 101 |
| typescript-go | 12 of 33 | 79 of 140 |

"Iterator functions" counts every function with an iterator's signature; a few are predicate methods that are never
ranged over, so the loop column is the one to read. Of typescript-go's 61 loops that do not qualify, 19 range over a
value, 14 over a call whose iterator the count could not read, and 18 call `GetLeadingCommentRanges` or
`GetTrailingCommentRanges`, whose one iterator body still runs code after `yield` answers `false`. The other 10 are
iterators that hand `yield` on, call it inside a function literal or a nested loop, or defer. client-go and
apimachinery have almost none (1 loop, 2 iterators).

## 7. Not done

Native AOT, windows and darwin, the async twins, `iter.Seq2` under (a), and stepping in a debugger.

## 8. Added 2027-01-01: a crash trace, pair iterators and Native AOT

Asked by COORD after reading the above. This replaces section 7's "Native AOT" and "`iter.Seq2` under (a)"; the rest of
section 7 stands.

### A crash trace, today and under (a)

```go
func stock() iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		if !yield("apple", 1) {
			return
		}
		if !yield("pear", 2) {
			return
		}
	}
}

func check(name string, n int) {
	if n > 1 {
		panic("too many: " + name)
	}
}

func report() {
	for name, n := range stock() { // line 26
		check(name, n)
		fmt.Println(name, n)
	}
}

func main() {
	report() // line 33
}
```

Release JIT. Each prints `apple 1` and then the panic.

| Go | today | (a) |
|:--|:--|:--|
| `main.check` :21 | `main.check` :21 | `main.check` :21 |
| `main.report-range1` :27 | `main.report-range1` :27 | *missing* |
| `main.report.stock.func1` :13 | `main.stock.func1` :13 | *missing* |
| `main.report` :26 | `main.report` :26 | `main.report` (its line would be 27) |
| `main.main` :33 | `main.main` :33 | `main.main` :33 |

The prototype was edited by hand, so its line map is the original one and it printed `report` at 26 and `main` at 29;
a converter writes the map with the code. Under Native AOT neither form prints file lines and both stop at
`main.report`; (a) is missing the same two frames.

### Pair iterators (`iter.Seq2`)

The same pattern works with a tuple. Built and run; it prints what Go prints.

```csharp
internal static iter.Seq2<@string, nint> stock() {
    return iterator(stock_func1);

    [GoFunc("stock.func1")] static IEnumerable<(@string, nint)> stock_func1() {
        yield return ("apple", 1);
        yield return ("pear", 2);
    }
}

internal static void report() {
    foreach (var (name, n) in stock()) {
        check(name, n);
        fmt.Println(name, n);
    }
}
```

Behind it: `PullSeq2<K, V>`, the same as `PullSeq<V>` over `IEnumerable<(K, V)>`, its `iterator` overload and its
`GetEnumerator` extension.

### Native AOT

(a) works: both crash programs published with Native AOT and printed the same as under the JIT. **It is not faster
there.** Nanoseconds an element, three rounds each, with the other long job on the box paused:

| Loop | Go | today, JIT | (a), JIT | today, AOT | (a), AOT |
|:--|:--|:--|:--|:--|:--|
| one value, long | 2.0 | 2.0 to 2.1 | 1.5 to 1.6 | 2.3 to 2.4 | 3.3 to 3.4 |
| one value, loops of 3 | 16 | 13 to 14 | 18 | 12 to 13 | 21 to 22 |
| pairs, long | 2.0 | 2.0 to 2.1 | 1.8 | 2.3 to 2.4 | 2.4 to 2.5 |
| pairs, loops of 3 | 16 | 14 | 18 | 12 to 13 | 20 to 22 |

A direct call over an (a) iterator, which is what `slices.Collect` would do, costs 2.3 long under the JIT and 5.3 to
5.5 under AOT for one value (3.2 and 4.7 to 5.1 for pairs), and 25 to 27 for loops of 3 under either. The AOT
benchmark was published without golib's AOT defaults, which converted programs take.

Section 1's figures were taken while other tests ran. Its "loops of 3" figures are high for that reason: Go's 26 is
16 on a quiet box.
