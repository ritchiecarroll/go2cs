# Draft: the GitHub issues for release day, 1.26.12.1

> **A draft. Nothing here is opened** before the 1.26.12.1 release is out, and then only by COORD's word.
> Read from the open entries of [Known issues](../KnownIssues.md) at `2f38cb506a`.

**151 open entries: 138 become 95 issues, and 13 get none** because they describe an environment, a
packaging limit or a chosen default. Entries with one root share an issue. 48 issues are judged quick and 47 long.

| Kind | Quick | Long | Together |
|:--|--:|--:|--:|
| `silent` | 19 | 19 | 38 |
| `runtime` | 5 | 8 | 13 |
| `build` | 21 | 13 | 34 |
| `native` | 1 | 5 | 6 |
| `scheduler` | 0 | 1 | 1 |
| `performance` | 2 | 1 | 3 |
| **Together** | **48** | **47** | **95** |

The judgement comes from reading the entries, not from the code: *quick* means that the entry's cause names one place to
change. The reason for each is in a comment under the issue in this file.

**The kind** (`silent`, `runtime`, `build`, `native`, `scheduler`, `performance`) is this draft's own word and no label on GitHub.
It gives the order of the pinned issue, silent first. `native` means Native AOT; `runtime` means a panic, a hang or an exit.
**The labels** are the ones the repository has: `known-limitation` with `conversion` or `behavior-difference`. **A long one** gets its
issue and a [Roadmap](../Roadmap.md) item, linked both ways; the items are at the end. An entry gains "Tracked in #N." when its
issue has a number.

[The runbook](../GoCorpusMigration.md) also asks for the test that pins each entry. 21 of the 95 have one that names the
gap; the others say nothing about a test.

[ritchiecarroll/go2cs#43](https://github.com/ritchiecarroll/go2cs/issues/43) is open and its cure ships in 1.26.12.1. Its entry is
already under *Issues in older versions*, so it can be closed on release day.

## Silent: another result than Go, with no error

### 1. make(S, n, -1) in a generic function does not panic

- **What you see:** `mk[[]int](5, -1)`, with `mk` doing `return make(S, n, c)`, returns a slice of capacity 5. Go panics with `makeslice: cap out of range`.
- **The way around:** Test the capacity before the call.
- **The entry:** https://go2cs.net/KnownIssues.html#generic-make-with-capacity-minus-one

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: -1 is read as "no capacity given"; one value has to change. -->

### 2. `a, a[0] = d, 10` loses the 10: a whole array or struct assigned with one of its own elements or fields

- **What you see:** `a, a[0] = d, 10` leaves `a` as `d`; Go stores 10 in `a[0]` afterwards. The same with `h, h.n = holder{}, 10` and `*p, p[0] = d, 10`.
- **The way around:** Write two statements: `a = d`, then `a[0] = 10`.
- **The entry:** https://go2cs.net/KnownIssues.html#an-assignment-of-a-whole-array-and-one-of-its-elements

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The converter can see the overlap and write two statements. -->

### 3. %T prints the named func type for a := local of a self-referential func type

- **What you see:** `st := lexStart` beside `type stateFn func(*lexer) stateFn` prints `main.stateFn` for `%T`, and a type switch takes the `case stateFn` arm. Go gives the unnamed func type.
- **The way around:** Declare the local with its type: `var st func(*lexer) stateFn = lexStart`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-self-referential-func-local-reports-the-named-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: C# can write the type; the reassignments need a conversion. -->

### 4. %T prints int32 for f := func() count { return 1 + 2 }: a func literal loses its result type

- **What you see:** `f := func() count { return 1 + 2 }` returns an `int32`: `%T` prints it, a type switch takes another branch, and a `time.Duration` prints as `2000`. The same with `func() int`. It needs `f` used as a value and only constant returns.
- **The way around:** Write the conversion, `return count(1 + 2)`, or declare the variable: `var f func() count = ...`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-func-literal-that-returns-a-constant-expression-can-lose-its-declared-result-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The result type is already written on the literal for `return 3`; a constant expression needs the same. Planned as J36. -->

### 5. One package writes struct{ A interface{} } and struct{ A any }: a type assertion to []struct{ A any } is false

- **What you see:** One struct or interface literal spelled in two ways, with `any` and `interface{}`, `byte` and `uint8`, or an alias and its type, is two types behind a slice, a pointer, a map, a channel or a type argument: `g.([]struct{ A any })` is false for a `[]struct{ A interface{} }`.
- **The way around:** Spell the literal one way, or name the type once at package level.
- **The entry:** https://go2cs.net/KnownIssues.html#one-literal-spelled-in-two-ways-is-two-types

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The cure is written, and waits on a branch for the release after 1.26.12.1. -->

### 6. two(Small(5), 1+2) gives an int32: a constant expression beside a small number type of your own in a generic call, or CS0411

- **What you see:** With `type Small uint8` and `func two[T any](a, b T) T`, `two(Small(5), 1+2)` gives an `int32`: `%T` prints it, a type switch does not take `case Small`, and the value no longer wraps at 256. Over `int32`, `uint32`, `uint64`, `uintptr` and the floating-point types the call does not build: CS0411.
- **The way around:** Write the type, `two[Small](Small(5), 1+2)`, or convert the constant: `two(Small(5), Small(1+2))`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-constant-expression-beside-a-small-number-type-of-your-own-gives-a-generic-call-int32

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Go's type checker already says which `T` it inferred; the constant has to be written with it. -->

### 7. uint32(f) of a negative float64 is 0, and a too large float, infinity or NaN converts to another integer than on amd64

- **What you see:** For `f := -1.0`, `uint32(f)` is 0; Go on amd64 gives 4294967295. A float that does not fit a type of 32 or 64 bits gives the nearest value of that type, a type of 8 or 16 bits gets the low bits of the nearest `int32`, and NaN gives 0. Go's specification leaves this result to the compiler, and Go on arm64 differs from amd64 too.
- **The way around:** Convert a value that fits `int64` through it, `uint32(int64(f))`. Test for NaN, infinity and larger values before you convert, and leave `uint64(f)` as it is where `f` can be 2^63 or more.
- **The entry:** https://go2cs.net/KnownIssues.html#a-float-that-does-not-fit-the-integer-type-converts-to-another-value-than-in-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Conversions to a type parameter already go through a helper that gives Go's answer; the plain cast needs the same one. -->

### 8. Two unnamed structs that embed local type aliases of one name are the same type

- **What you see:** `struct{ C }{}` in two blocks of one function, with `type C = int32` in one and `type C = uint32` in the other, compares equal and shares one map key. In Go they are two types.
- **The way around:** Give the two aliases different names, or name the struct.
- **The entry:** https://go2cs.net/KnownIssues.html#two-unnamed-structs-that-embed-local-aliases-of-one-name-are-one-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The name go2cs gives the struct has to include the alias's target. -->

### 9. %T of a generic type over a function-local type leaves out Go's ·1

- **What you see:** `%T` of `G[loc]{}`, with `loc` declared in `main`, prints `main.G[main.loc]`. Go prints `main.G[main.loc·1]`.
- **The way around:** None is needed unless the program compares the text.
- **The entry:** https://go2cs.net/KnownIssues.html#t-of-a-generic-type-over-a-function-local-type-leaves-out-gos-number

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Text only. -->

### 10. Types declared in a generic function are one type for every instantiation (pointer types, and types with their own type parameters)

- **What you see:** `f[int]() == f[string]()` is true when `f` returns a `box[int]` of a `type box[K any]` declared in `f`. Go says false. `type ptr *int` in `f` does the same.
- **The way around:** Declare the type at package level with the function's type parameter as one of its own.
- **The entry:** https://go2cs.net/KnownIssues.html#a-local-pointer-or-generic-type-in-a-generic-function-is-one-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Every other local type already has this; two kinds are missing. -->

### 11. complex128 `xs[next()] /= b` in generic code gives NaN where Go gives Inf for a zero divisor

- **What you see:** In a generic function, `/=` on a target whose index is a call divides by .NET's rule: `(1+0i)/0` is `(NaN+NaNi)`. Go gives `(+Inf+NaNi)`.
- **The way around:** Read the index once: `k := next()`, then `xs[k] /= b`.
- **The entry:** https://go2cs.net/KnownIssues.html#in-generic-code-x--b-on-a-target-whose-index-is-a-call-can-divide-complex-values-by-nets-rule

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The division is right everywhere else; the target needs a temporary. -->

### 12. A float32 constant written with a shift rounds differently from Go

- **What you see:** `var s float32 = 0.1 * (1 << 3) * 0.3` prints `0.24000001`. Go prints `0.24`.
- **The way around:** Write the shifted operand as its value, `8` for `1 << 3`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-float32-constant-written-with-a-shift-can-round-differently-from-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**. Pinned by `TestKnownIssueShiftInFloat32LiteralArithmeticPinned`.
<!-- why quick: The constant folding has to accept one more operator. -->

### 13. reflect.ValueOf(t).Pointer() and %p of a reflect.Type are the same for map[string]any and map[string]uint8 (ugorji/go/codec)

- **What you see:** Two types whose printed names begin with the same eight bytes have one number. A map keyed by it finds the entry of the other type: `ugorji/go/codec` answers an error when a value holds a `map[string]any`.
- **The way around:** Key the map by the `reflect.Type` itself.
- **The entry:** https://go2cs.net/KnownIssues.html#two-reflect-types-can-have-one-pointer-number

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The number is the first eight bytes of the name; it needs to be one of its own. -->

### 14. Method values of one method have different func pointers (reflect.ValueOf(t.M).Pointer())

- **What you see:** `reflect.ValueOf(t.M).Pointer()` and `%p` differ between two places that write `t.M`, for a value-receiver method. Go gives one number.
- **The way around:** Take the func value once, keep it in a variable, and compare that variable.
- **The entry:** https://go2cs.net/KnownIssues.html#method-value-code-pointers-differ

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Pointer-receiver methods already have one number. -->

### 15. runtime.Caller reports the real file name after a //line comment (goyacc and other generated code)

- **What you see:** After `//line gram.y:123`, a panic, a stack trace or `runtime.Caller` says `parser.go:123`. Go says `gram.y:123`.
- **The way around:** Read the number against the file that the comment names.
- **The entry:** https://go2cs.net/KnownIssues.html#line-comment-names-another-file

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The line number is already carried; the name is not. -->

### 16. Taking the address of a promoted field through a nil embedded pointer panics late

- **What you see:** `p := &h.n`, where `n` is promoted from a nil embedded `*conn`, does not panic. The panic comes when `p` is first used, or never.
- **The way around:** Test the embedded pointer for nil before you take the address.
- **The entry:** https://go2cs.net/KnownIssues.html#address-through-a-nil-embedded-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: A nil test at the point where the address is taken. -->

### 17. A blank array field prints as [] in a var declaration

- **What you see:** `var x T`, for `type T struct{ a int; _ [2]int }`, prints `{0 []}`. Go prints `{0 [0 0]}`.
- **The way around:** Use `T{}` or `new(T)`.
- **The entry:** https://go2cs.net/KnownIssues.html#blank-array-field-prints-empty

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: One missing constructor call; only printing and `reflect` show it. -->

### 18. A converted program started with & in a shell script ignores kill -QUIT

- **What you see:** On Linux, `prog &` in a script and then `kill -QUIT` does nothing. A Go program prints its goroutine stacks and ends with status 2.
- **The way around:** Put `set -m` before the command in the script, or call `signal.Notify(c, syscall.SIGQUIT)`.
- **The entry:** https://go2cs.net/KnownIssues.html#on-linux-an-inherited-ignored-sigquit-stays-ignored

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The handler has to be installed at the start, as Go does. -->

### 19. A goroutine goes on after runtime.Goexit when a deferred call panics and a function further out recovers

- **What you see:** A function calls `runtime.Goexit`, one of its deferred calls panics, and an outer function recovers that panic. Go then ends the goroutine; go2cs returns from the outer function and goes on.
- **The way around:** Recover the panic in the function that calls `runtime.Goexit`, or call it again where you recover.
- **The entry:** https://go2cs.net/KnownIssues.html#a-panic-recovered-further-out-ends-a-runtimegoexit

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The function that recovers has to ask whether a Goexit was under way. -->

### 20. A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)

- **What you see:** A program built on macOS without `-r` and run on Linux has `os.O_CREATE` as 512, which Linux reads as `O_TRUNC`. No warning is printed, because both platforms are shipped.
- **The way around:** Name the platform when you build: `dotnet build -r linux-x64`.
- **The entry:** https://go2cs.net/KnownIssues.html#platforms-the-packages-do-not-ship

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Go's constants are C# constants, whose value the compiler copies into the program. -->

### 21. fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go

- **What you see:** `%+v` of a zero `sync.Mutex` prints `{state:0 sema:0}`; Go prints `{_:{} mu:{state:0 sema:0}}`. A struct that holds one prints differently too, and a used `sync.WaitGroup` prints an address that changes from run to run.
- **The way around:** Print the fields you mean, or give your struct a `String` method.
- **The entry:** https://go2cs.net/KnownIssues.html#printing-a-sync-type-shows-other-fields-than-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The types are written by hand with fields of their own; each needs Go's fields or a printed form of its own. -->

### 22. A copy of a used sync.WaitGroup shares its count

- **What you see:** After `a.Add(1)` and `b := a`, `b.Done()` ends `a.Wait()`; in Go the copy counts for itself. `==` on two used `WaitGroup`s, or on structs that hold one, is false where Go compares the counts.
- **The way around:** Do not copy a `WaitGroup` that has been used: pass a pointer to it. `go vet` reports such copies.
- **The entry:** https://go2cs.net/KnownIssues.html#a-copy-of-a-used-waitgroup-shares-its-count

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The hand-written type holds a reference to its state; the state has to move into the value. -->

### 23. Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)

- **What you see:** A store through a pointer to one field of the header (`p := &h.Len; *p = n`), through generic code or through `reflect` does not reach the slice, string or interface. The next use of the header panics; if there is none, the write is lost. A Data word stored alone that does not fit the Type leaves the interface as it was.
- **The way around:** Use `unsafe.Slice`, `unsafe.SliceData`, `unsafe.String` and `unsafe.StringData`, or store to the field directly where the pointer is made.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#an-interfaces-type-and-data-words-through-unsafe-have-four-limits
  - https://go2cs.net/KnownIssues.html#some-stores-through-a-slice-or-string-header-are-lost
  - https://go2cs.net/KnownIssues.html#a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestInterfaceHeaderFieldStoresCommit`.
<!-- why long: The header is a copy that is written back at the points the converter knows. -->

### 24. Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic

- **What you see:** `a := (*unsafe.Pointer)(unsafe.Pointer(&p)); *a = v` does not change `p`. The reverse, `*(**T)(unsafe.Pointer(&up)) = &x`, panics with `dereference of a managed pointer with no address`.
- **The way around:** Write `p` through its own type, `p = (*T)(v)`, or keep it in an `atomic.Pointer[T]`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#unsafe-pointer-slot-write
  - https://go2cs.net/KnownIssues.html#a-typed-pointer-stored-through-an-unsafe-pointer-variables-address-panics

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Only the written forms the converter recognizes reach the variable. -->

### 25. The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)

- **What you see:** `p := &otherpkg.ErrMissing; *p = e` does not change the other package's variable when its type is a pointer or an interface.
- **The way around:** Assign to the variable by its name. The entry links the cases.
- **The entry:** https://go2cs.net/KnownIssues.html#writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The declaring package has to publish the variable's own storage. -->

### 26. A pointer made from a uintptr kept in a variable is not equal to the original (map lookups miss, reflect.NewAt gives a zero value)

- **What you see:** `n := uintptr(unsafe.Pointer(&s[0])) + 16; y := (*int64)(unsafe.Pointer(n))` reads `s[2]`, but `y == &s[2]` is false. `reflect.NewAt` over such a pointer, with another type, gives a new zero value. Where the variable is itself an `unsafe.Pointer`, `*(*unsafe.Pointer)(p)` reads a wrong number, and a store can end the program later; `segmentio/encoding/json` has the form.
- **The way around:** Keep the pointer and not the number: `unsafe.Add(unsafe.Pointer(&s[0]), 16)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-made-from-a-number-kept-in-a-variable-is-not-equal-to-the-variables-own-pointer
  - https://go2cs.net/KnownIssues.html#reflect-newat-over-a-pointer-rebuilt-from-a-uintptr-reads-another-type-as-a-zero-value

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The number does not know its variable. Go's own rules forbid the form, and `go vet` reports it. -->

### 27. Pointers to an array and to its first element are unequal as unsafe.Pointer

- **What you see:** `unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0])` is false, and so is `&arr[0] == (*E)(unsafe.Pointer(&arr))`. A map keyed by such pointers misses.
- **The way around:** Compare typed pointers of the same kind, element with element: `&arr[0] == &pa[0]`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-to-an-arrays-first-element-compares-unequal-to-the-arrays-pointer
  - https://go2cs.net/KnownIssues.html#an-array-inside-a-struct-or-an-array-and-its-own-first-element-are-unequal-as-unsafe-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The array and its elements are two places here. -->

### 28. Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer

- **What you see:** `uintptr(unsafe.Pointer(&t.b)) - uintptr(unsafe.Pointer(t))` is a very large number when `T` holds a pointer, string, slice, map or array. Go gives the offset.
- **The way around:** Use `unsafe.Offsetof(t.b)`, and compare pointers rather than their numbers.
- **The entry:** https://go2cs.net/KnownIssues.html#the-distance-between-two-addresses-in-a-struct-that-holds-a-pointer-can-be-wrong

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: .NET lays such a struct out in its own order and can move it. -->

### 29. reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)

- **What you see:** `reflect.TypeOf(map[string]<-chan int{})` prints `map[string]chan int`. Reading gives a two-way channel type with no error; `SetMapIndex`, `Append` and `Send` of a directional channel panic.
- **The way around:** For reading, ask the value again: `reflect.ValueOf(e.Interface())`. For writing, store the channel in Go code.
- **The entry:** https://go2cs.net/KnownIssues.html#reflect-loses-the-direction-of-a-channel-inside-a-container

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The direction is not part of the C# type. -->

### 30. A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)

- **What you see:** `s := a[:]`, then `set(&a, v)` with a generic `set`: `a` has the new values and `s` the old ones. After `slices.SortFunc` on a `[][2]int`, a slice taken of `rows[0]` before the call follows the moved row.
- **The way around:** Take the slice or the pointer after the call, or constrain the type parameter to the array.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-generic-function-that-stores-an-array-leaves-an-earlier-slice-of-it-on-the-old-values
  - https://go2cs.net/KnownIssues.html#a-pointer-into-an-array-element-follows-it-through-a-generic-sort

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericArrayStoreReplacesTheStorage`.
<!-- why long: A test on every generic store would cost all generic code. -->

### 31. Statement evaluation order: a variable read beside a call that changes it has its old value

- **What you see:** In a `case` expression, a package variable's initializer (`var x = pick(g, bump())`), `p.a, p.b = f()` and `h.f(h.reset())`, the converted program reads `g`, `p` or `h.f` before the call. Go reads it after. In `fmt.Println(k(h(), f(g())), f(g2()))`, with `g` and `g2` returning two values, `g` runs before `h`.
- **The way around:** Make the call a statement of its own first: `b := bump()`, then `x := pick(g, b)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#operand-order-limits
  - https://go2cs.net/KnownIssues.html#a-spread-call-runs-before-a-call-to-its-left
  - https://go2cs.net/KnownIssues.html#a-func-value-replaced-by-its-own-arguments

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestKnownIssueOperandOrderKeptFormsStayUnhoisted`, `TestAFuncVariableStaysAheadOfItsArguments`, `TestSpreadBeforeALaterSpreadKeepsTheUnitsClosed`.
<!-- why long: The common statements are ordered; the forms left need a rewrite of the whole statement. -->

### 32. Variables have other values than in Go after an assignment that panicked and was recovered

- **What you see:** After a recovered panic in `x[1], x[3] = 4, 5` with `x[3]` out of range, `x[1]` keeps its old value; Go has stored 4. In `x[k] = bump()` with `k` out of range, `bump` may not have run.
- **The way around:** Use one statement for each target.
- **The entry:** https://go2cs.net/KnownIssues.html#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# finds every target before it stores one. -->

### 33. recover() stops a panic it should not, or returns nil when it should stop it

- **What you see:** In optimized code, a `recover` in a function that the deferred function calls can stop the panic; in Go it returns nil. A deferred func that `reflect.MakeFunc` made from a func literal gets nil where Go recovers.
- **The way around:** Call `recover` in the deferred function itself.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic
  - https://go2cs.net/KnownIssues.html#a-deferred-func-value-can-lose-its-recover

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: go2cs decides from the .NET stack which function was deferred. -->

### 34. A panic in a range-over-func loop runs the iterator's code after the loop: a transaction commits where Go rolls back

- **What you see:** When the body of a `for ... range` over an iterator function holds a `defer` or can block, and panics, `yield` returns `false` and the iterator goes on, as after a `break`. Go runs only the iterator's deferred functions.
- **The way around:** Put the loop's body in a function literal and call it there: `for v := range rows { func() { ... }() }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-panic-in-a-range-over-func-loop-kept-as-a-foreach-lets-the-iterator-go-on

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Such a loop runs the iterator on a goroutine of its own, and that goroutine is told only that the loop ended. -->

### 35. runtime.Caller names the enclosing function inside a range-over-func loop with a defer

- **What you see:** In the body of a `for ... range` over an iterator function, when the body holds a `defer` or can block, `runtime.Caller` reports `main.f`. Go reports `main.f-range1`.
- **The way around:** None that keeps the program's behavior.
- **The entry:** https://go2cs.net/KnownIssues.html#inside-a-range-over-func-loop-kept-as-a-foreach-runtimecaller-names-the-enclosing-function

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: These loops need a second emitted form. -->

### 36. Anonymous structs of two packages are two types to reflect and type assertions

- **What you see:** `lib.Load().([]struct{ N int })` is false when another package made the value, and `reflect.TypeOf` gives two types for one `struct{ X, Y int }`. Go has one type.
- **The way around:** Name the struct once, or give it an alias, `type Row = struct{ N int }`, and use that name in both packages.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface
  - https://go2cs.net/KnownIssues.html#an-assertion-to-a-slice-or-map-of-an-anonymous-type-is-false-for-another-packages-value
  - https://go2cs.net/KnownIssues.html#a-generic-function-value-over-an-anonymous-struct-is-two-functions-across-packages

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Each package writes a C# type of its own. -->

### 37. A generic function that takes a []*T as []N does not see writes to the slice during the call

- **What you see:** A callee with a `[]N` parameter, called with a `[]*T`, reads the old element after a callback replaced it in the caller's slice. A visitor that edits `n.List[i]` during `ast.Walk` is one case.
- **The way around:** Declare the parameter as `[]*T`, or copy the slice before the call.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-callee-can-miss-a-write-made-to-a-widened-slice-during-the-call

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The argument is a copy, element by element. -->

### 38. reflect2.TypeByName returns nil for every type

- **What you see:** `reflect2.TypeByName` and `TypeByPackageName` find no type, where Go finds the program's own.
- **The way around:** Take the type from a value, `reflect2.TypeOf(T{})`, and keep your own map of names.
- **The entry:** https://go2cs.net/KnownIssues.html#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Go's linker writes the table; here it would have to be generated. -->

## Runtime: a panic, a hang or an exit where Go goes on

### 39. goleak.VerifyNone panics with "Failed to parse stack trace"

- **What you see:** A converted test that calls `goleak.VerifyNone` fails even when it leaks nothing.
- **The way around:** Do not call goleak's checks in the converted tests.
- **The entry:** https://go2cs.net/KnownIssues.html#leak-checkers-that-read-goroutine-dumps

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The panic goes away when the line for another goroutine has a form that Go's parsers accept. Real frames would be long. -->

### 40. time.LoadLocation: "unknown time zone Europe/Berlin" on Windows

- **What you see:** `time.LoadLocation` returns an error on Windows for every named zone. The Go program finds the zones of the Go installation it was built with.
- **The way around:** Import the data: `import _ "time/tzdata"`. Setting `ZONEINFO` or `GOROOT` works too.
- **The entry:** https://go2cs.net/KnownIssues.html#on-windows-timeloadlocation-finds-no-time-zone-unless-the-program-brings-the-zone-data

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The conversion knows its GOROOT and could record it. -->

### 41. recvmsg / sendmsg through x/sys/unix panic: "cannot be copied to native memory independently"

- **What you see:** On Linux, a `unix.Msghdr` and the `Iovec` it names in one struct, or two headers over one buffer list in descending order, end the program.
- **The way around:** Allocate the header and the buffer list as separate variables, and give the messages their lists in ascending order.
- **The entry:** https://go2cs.net/KnownIssues.html#linux-message-header-beside-its-buffer-list

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: Two arrangements are left of a copy that otherwise works. -->

### 42. zerolog up to v1.34.0 panics at log.Error().Err(err): unsafe pointer arithmetic on a managed pointer with no address

- **What you see:** A program with `github.com/rs/zerolog` v1.18.0 to v1.34.0 stops at the first error that it logs. A line without an error is right.
- **The way around:** Use zerolog v1.35.1, or set `zerolog.ErrorMarshalFunc` to a function that returns the error's text.
- **The entry:** https://go2cs.net/KnownIssues.html#zerolog-panics-when-it-logs-an-error

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The second word of an interface has to be readable as a number, `(*[2]uintptr)(unsafe.Pointer(&i))[1]`, as it is through a struct. -->

### 43. (*abi.MapType)(unsafe.Pointer(&t.Size_)) panics with "invalid prefix downcast"

- **What you see:** A map's `internal/abi` type descriptor, read from the address of its first field, panics. No Go source is known to do this.
- **The way around:** Convert `t` itself: `(*abi.MapType)(unsafe.Pointer(t))`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-maps-type-descriptor-read-from-its-first-fields-address-panics

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: One missing case in one conversion. -->

### 44. etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length

- **What you see:** A program that maps more than about 2 GB of a file into one `[]byte` panics. etcd's server maps 10 GB by default, and bbolt cannot open a database of more than 1 GB.
- **The way around:** Start etcd's server with `--quota-backend-bytes=970000000` or less. Keep a bbolt database below 1 GB.
- **The entry:** https://go2cs.net/KnownIssues.html#mapping-over-2-gb

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A .NET span holds at most about 2 billion elements. -->

### 45. x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"

- **What you see:** A call of `golang.org/x/sys/unix` that returns a socket address panics, and so does `ReadFrom` of `x/net`'s `ipv4.PacketConn` and `ipv6.PacketConn`. On Windows, `(*windows.Tokenprivileges)(unsafe.Pointer(&b[0]))` fails for the same reason.
- **The way around:** Use `ReadBatch` with one message in `x/net`, or the function of the same name in the standard `syscall` package. For a struct over bytes, read its fields one by one.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#on-linux-reading-a-socket-address-through-golang-org-x-sys-panics
  - https://go2cs.net/KnownIssues.html#a-struct-with-an-array-field-that-is-addressed-cannot-be-read-over-a-byte-slice

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The package takes the address of the array, so its elements are kept outside the struct. -->

### 46. Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)

- **What you see:** `(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), i*8))` over a `[3][4]int` panics from `i` 4 on: `a *int that pointer arithmetic moved outside the Go array or variable it was made from`. `unsafe.Slice(&m[0][0], 12)` is refused too. One form, through a `uintptr`, can write outside the array in silence.
- **The way around:** Declare the storage as one array, `[3 * 4]int`, or walk it row by row. Reach a field from the struct with `unsafe.Offsetof`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written
  - https://go2cs.net/KnownIssues.html#unsafe-slice-outside-a-slice-or-array-of-its-element-type-is-refused-for-some-elements

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Every array has storage of its own. -->

### 47. An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"

- **What you see:** `p := (*[4]byte)(unsafe.Pointer(&b[2]))` converts, and `p[0]` panics when `b` is a view of other memory. So do a kept `(*[1 << 29]uint16)(unsafe.Pointer(&data[0]))` when it is sliced, and such a view passed to a function of another package.
- **The way around:** Use a slice: `b[:4:4]`, or `unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), n)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-to-an-array-over-the-bytes-of-another-value-is-refused
  - https://go2cs.net/KnownIssues.html#a-large-array-pointer-over-a-slice-of-another-type-kept-in-a-variable-cannot-be-sliced
  - https://go2cs.net/KnownIssues.html#a-same-type-array-view-of-a-struct-field-has-three-limits
  - https://go2cs.net/KnownIssues.html#an-array-view-passed-to-a-parameter-is-read-in-place-only-within-its-own-package

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A Go array is a .NET array here, and other memory holds none. -->

### 48. A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics

- **What you see:** `*(*[]*B)(unsafe.Pointer(&as))` panics with `dereference of a managed pointer with no address`, also when `A` and `B` have the same fields. So does a whole struct read as another whose pointer field has another defined type.
- **The way around:** Build the other slice or map in a loop, and copy a struct's fields by name.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-slice-of-pointers-or-a-map-read-as-one-of-another-type-is-refused
  - https://go2cs.net/KnownIssues.html#a-struct-viewed-as-another-struct-of-another-field-order-reads-only-its-scalars

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A .NET reference has one type. -->

### 49. [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"

- **What you see:** A miss in a `Cache[string, [3]int]` panics, and so does `reflect` where it is asked for the length of such a type. Some assertions, `v.(G[[3]int])` for one, accept an array of another length **in silence**.
- **The way around:** Name the array type, `type row [3]int`, or put the array in a struct, and use that as the type argument.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array
  - https://go2cs.net/KnownIssues.html#slices-grow-on-a-nil-slice-of-an-unnamed-array-type-gives-elements-of-length-0
  - https://go2cs.net/KnownIssues.html#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value
  - https://go2cs.net/KnownIssues.html#a-defined-containers-inner-array-reports-length-0-through-reflect-when-a-type-parameter-a-func-or-another-map-holds-it
  - https://go2cs.net/KnownIssues.html#a-nil-slice-of-maps-or-an-array-of-nil-maps-names-a-different-type-through-reflect-than-its-struct-field
  - https://go2cs.net/KnownIssues.html#reflection-refuses-the-length-of-a-func-types-array-result-without-a-func-value
  - https://go2cs.net/KnownIssues.html#some-assertions-to-a-type-that-holds-an-array-ignore-its-length
  - https://go2cs.net/KnownIssues.html#a-generic-struct-read-as-another-instantiation-with-an-array-of-another-length-reads-the-wrong-length
  - https://go2cs.net/KnownIssues.html#two-array-pointers-of-different-lengths-can-be-equal-in-an-interface

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has one type for every `[N]T`. The planned cure puts the length in the type. -->

### 50. A package variable whose initializer starts a goroutine and waits for it hangs

- **What you see:** `var ready = start()` never returns when `start` reaches the goroutine through an interface method, a func variable or a func in a struct, and the goroutine reads a variable of the package. Packages used without a converted `main` also initialize in .NET's order.
- **The way around:** Do the work in `func init()`.
- **The entry:** https://go2cs.net/KnownIssues.html#package-initialization-outside-the-standard-library

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item. Pinned by `TestInitChainKnownLimitShapes`.
<!-- why long: The converter follows direct calls only. -->

### 51. A few arm64 standard-library members throw when called

- **What you see:** On linux-arm64 and osx-arm64, members that Go writes in assembly, such as `getisar0` in `internal/cpu`, have no body and throw. All are internal to the standard library.
- **The way around:** Do not call them. If your program reaches one, report the call path.
- **The entry:** https://go2cs.net/KnownIssues.html#on-linux-arm64-15-standard-library-members-throw-when-called

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Belongs to the assembly work already on the Roadmap. -->

## Build: the conversion refuses it, or the C# does not build

### 52. CS0234: a replace with a fork whose go.mod names the fork (gorilla/mux => containous/mux in traefik)

- **What you see:** A `go.mod` replaces a module with a fork, and the fork's module line has the fork's own name. The module converts, and the C# build stops with CS0234 at the replaced name.
- **The way around:** Copy the fork, write the replaced module's name in the copy's `go.mod`, and replace with the copy.
- **The entry:** https://go2cs.net/KnownIssues.html#a-replace-with-a-fork-that-keeps-its-own-module-name

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The fork's packages have to be named after the path that imports them. -->

### 53. CS0234: a module with a vendor folder converts, and its C# does not build (lazygit)

- **What you see:** A module that carries its dependencies in a `vendor` folder converts with `-recurse` and no error. The C# build stops with many CS0234 errors that a part of a dependency's import path does not exist.
- **The way around:** Set `GOFLAGS=-mod=mod` for the conversion, into an empty output folder. It may add lines to `go.mod` and `go.sum`, so use a copy of the module.
- **The entry:** https://go2cs.net/KnownIssues.html#a-module-with-a-vendor-folder-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The converted package is named by its place in the folder; Go's import path is known and has to be used. -->

### 54. CS1501 "No overload for method": a struct that embeds two pointers and another package's type

- **What you see:** `type T struct { *A; lib.Str; *B }` does not build when a `T` is converted to an interface whose method comes from inside `*B`.
- **The way around:** Declare the method on `T`: `func (t T) Dec() string { return t.B.Dec() }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-that-embeds-two-pointers-and-another-packages-type-may-not-convert-to-an-interface

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The generated forward goes to the wrong embed. -->

### 55. CS0111: an interface with unexported methods of one name from two packages

- **What you see:** `type Both interface { lib.A; Sealer }`, where each has its own unexported `seal`, does not build: CS0111.
- **The way around:** Give the method in your package another name.
- **The entry:** https://go2cs.net/KnownIssues.html#an-interface-with-unexported-methods-of-one-name-from-two-packages-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The package has to become part of the name, as it is in Go. -->

### 56. A package in a folder named ..._test is left out of a -recurse conversion (CS0234 for whoever imports it)

- **What you see:** `k8s.io/client-go/kubernetes_test` and any other package whose import path ends in `_test` is not converted with its module, and nothing in the output says so. A program that imports it does not build: CS0234.
- **The way around:** Copy the module and rename the folder and the imports of it. `go list ./...` shows whether a module has one.
- **The entry:** https://go2cs.net/KnownIssues.html#a-package-whose-folder-name-ends-in-test-is-left-out-of-a-modules-conversion

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The path alone decides today; the package's own name and files would tell it from external tests. -->

### 57. CS0149 / CS8030: defer func() int { ... }() and go func() int { ... }()

- **What you see:** A func literal with results that `defer` or `go` calls with no arguments does not build: CS0149, "Method name expected", or CS8030.
- **The way around:** Give the literal no results, since Go discards them there: `defer func() { ... }()`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-function-literal-with-results-under-defer-or-go

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The results can be left out of the C# lambda; the same literal with an argument already builds. -->

### 58. CS0029 / CS1503: append(s, "x") in a generic function, where S is ~[]any

- **What you see:** `func more[S ~[]any](s S) S { return append(s, "x") }` does not build. A `byte` variable in place of the constant fails too.
- **The way around:** Convert the value: `append(s, any("x"))`.
- **The entry:** https://go2cs.net/KnownIssues.html#append-of-another-type-to-a-type-parameters-slice-of-interfaces

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The converter can write the conversion that the way around writes. -->

### 59. CS1503 / CS0315: a type defined over another defined channel type

- **What you see:** With `type C chan int` and `type C3 C`, `make(C3, 2)`, `len` and `cap` do not build, and neither does `D(c)` between two defined channel types (CS0030).
- **The way around:** Define the type over the channel itself, `type C3 chan int`, and convert through it, `D((chan int)(c))`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-channel-type-defined-over-another-defined-channel-type

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: Other defined types over defined types already work. -->

### 60. CS0030 / CS0029: map and channel values with type parameters ([M ~map[K]V], [C ~chan E])

- **What you see:** In a generic function, `return M(in)` for a `map[K]V`, `(chan E)(c)`, `(<-chan int)(c)` and a `select` on a `C` do not build.
- **The way around:** Convert at the call, where the type is concrete, or build the value with `make(M, len(in))` and a copy.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile
  - https://go2cs.net/KnownIssues.html#a-select-or-a-conversion-to-a-plain-channel-on-a-channel-type-parameter-does-not-compile
  - https://go2cs.net/KnownIssues.html#chan-type-parameter-to-directional-channel

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestMapAndChannelIntoTypeParameterKnownIssue`, `TestChanTypeParamSelectAndConversionPinned`.
<!-- why quick: Slices already have the factory that maps and channels need. -->

### 61. GO2CS2023: a defined type over another package's func or struct alias is refused

- **What you see:** `type DF lib.FA`, where `lib` has `type FA = func(int) bool`, stops the conversion. A struct alias does the same.
- **The way around:** Declare the type over the literal: `type DF func(int) bool`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-defined-type-over-another-packages-func-or-struct-alias-is-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestDefinedOverAliasTargetRefused`.
<!-- why quick: The declaration can be built from the type checker's answer instead of the syntax. -->

### 62. Two generic functions constrained by interfaces of one name from two packages do not build

- **What you see:** `kindOf[T aapi.Object]` beside `kindOf2[T bapi.Object]`, both packages named `api`, fails with a type `apiꓸObjectΔshape` that lacks a method.
- **The way around:** Declare the second constraint in your package: `type bObject interface{ bapi.Object }`.
- **The entry:** https://go2cs.net/KnownIssues.html#generic-functions-constrained-by-two-interfaces-of-one-name-do-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The helper's name has to come from the import path. -->

### 63. CS0246 with -tests: a _test package that converts one of the package's structs to its own

- **What you see:** `m := mine(chk.Named{N: "x"})` in a `_test` package can stop the test project from building.
- **The way around:** Copy the fields: `m := mine{N: v.N}`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-test-package-that-converts-the-packages-struct-to-its-own-may-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: One name has to be written in full. -->

### 64. CS1929 / CS1950: a composite literal A{1, 2} of a type parameter [A ~[2]T]

- **What you see:** `A{1, 2}` in a generic function whose type parameter is an array type does not build.
- **The way around:** Declare and assign: `var a A; a[0], a[1] = 1, 2`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-composite-literal-of-a-type-parameter-array-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The converter can write the workaround itself. -->

### 65. CS1929 on Assign: storing an array into another package's struct (unix.IPMreqn)

- **What you see:** `m.Multiaddr = arr` does not build for a struct whose package holds its arrays inline, such as `golang.org/x/sys/unix`'s `IPMreqn`.
- **The way around:** Store a literal, or `copy(m.Multiaddr[:], arr[:])`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestInlineArrayForeignNonLiteralStorePinned`.
<!-- why quick: The inline array types lack two members. -->

### 66. CS8761: p == nil on a type parameter of mixed kinds ([T ~*int | ~[]int])

- **What you see:** Comparing such a type parameter with `nil` does not build.
- **The way around:** Write one function for the pointer types and one for the slice types.
- **The entry:** https://go2cs.net/KnownIssues.html#a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestMixedNilableTypeSetNilCompareKnownIssuePinned`.
<!-- why quick: One run-time nil test for mixed sets. -->

### 67. GO2CS2018: a constant compared with a complex type parameter that also lists a string

- **What you see:** `v == 1` is refused where the constraint is `interface{ ~complex128 | ~string; Cplx }`, although only the complex type is left.
- **The way around:** List only the numeric types in the constraint.
- **The entry:** https://go2cs.net/KnownIssues.html#a-constant-meeting-a-complex-type-parameter-is-not-converted

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestComplexConstantComparisonRefused`.
<!-- why quick: The converter has to intersect the constraint's lines, as Go does. -->

### 68. CS0104 / CS0539: a type named like a .NET or go2cs one (List, Stack, error, string)

- **What you see:** `type lists []List[int]` in a test file, `type error interface{...}` and `type string []byte` can stop the build with an ambiguous reference.
- **The way around:** Give the type another name, `ItemList` or `failure`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#generic-element-named-like-a-net-generic-type
  - https://go2cs.net/KnownIssues.html#a-type-named-error-or-string-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The generated files have to write these names in full. -->

### 69. CS1503 / CS0030: all("x", "") for a variadic parameter of your own string type (v ...Name)

- **What you see:** With `type Name string` and `func all(v ...Name)`, `all("x", "")` and `all("x", "a"+"b")` do not build. The first value may be either of them.
- **The way around:** Convert the value, `all("x", Name(""))`, or name it: `const none = ""` and then `all("x", none)`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-variadic-parameter-of-your-own-string-type-does-not-take-an-empty-string-after-the-first-value

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The first value and a named constant are already right; the values after the first need the same conversion. -->

### 70. CS0102: a generic struct that promotes a field named like its type parameter (T)

- **What you see:** `type Text struct{ T string }` and `type Pair[T any] struct { Held T; Text }` do not build: CS0102, "already contains a definition for 'T'".
- **The way around:** Give the type parameter another name: `type Pair[E any] struct { Held E; Text }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-struct-that-promotes-a-field-named-like-its-type-parameter

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: A field `T` that the struct itself declares already builds; the promoted one needs the same. -->

### 71. CS1061 / CS1929: a method value l.Set of a type declared inside a function

- **What you see:** With `type local base` inside `main`, `f := l.Set` does not build when `Set` is promoted from an embedded field. The call `l.Set(1)` does.
- **The way around:** Declare the type at package level, or write `f := func(v int) { l.Set(v) }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-method-value-of-a-method-a-generic-or-function-local-defined-type-promotes-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestLocalDefinedMethodValueKnownIssuePinned`.
<!-- why quick: Package-level types already have the entries. -->

### 72. CS0411: a method value (*p).Set inside a pointer-receiver method

- **What you see:** `f := (*p).Set` does not build when the method uses its receiver `p` only through `*p`.
- **The way around:** Write the implicit form: `f := p.Set`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-method-value-off-a-dereferenced-pointer-receiver-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestDerefReceiverMethodValueKnownIssuePinned`.
<!-- why quick: The converter chooses the wrong receiver form for the method. -->

### 73. CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })

- **What you see:** With `type Outer struct{ Gen[string] }` in package `lib`, `o.Get()` and the method value `o.Get` on a `lib.Outer` do not build in your package: CS0411 or CS1929. For a method with a pointer receiver only the method value fails: CS1061.
- **The way around:** Name the embed: `o.Gen.Get()`, `f := o.Gen.Tag`.
- **The entry:** https://go2cs.net/KnownIssues.html#another-packages-struct-that-embeds-a-generic-struct-does-not-give-all-its-methods

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry names no cause, and a value receiver and a pointer receiver fail in different forms. -->

### 74. NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion

- **What you see:** A C# project that references a module converted with plain `-recurse` stops with `NETSDK1004: Assets file ... not found`, or now and then with `MSB4018: The "GenerateDepsFile" task failed unexpectedly`. A solution file that lists the converted projects does the same, and can also stop with CS0234 or CS0246. Conversions made with `-recurse=nuget` are not affected.
- **The way around:** Name the platform for the whole build: `dotnet build MyApp.csproj -c Release -p:GoTargetOS=linux -p:GoTargetArch=amd64`. The two flags work for a solution too.
- **The entry:** https://go2cs.net/KnownIssues.html#a-c-project-that-references-a-local-conversion-can-build-the-standard-library-twice

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The library's own default is Windows, and .NET gives your project references to the library that do not name the platform. -->

### 75. GO2CS2025: type parameters constrained to a func type are refused (ginkgo v2, samber/lo/it, ent)

- **What you see:** `func poll[F ~func() (bool, error)](f F)` stops the conversion. `github.com/onsi/ginkgo/v2`, `github.com/samber/lo/it` and `entgo.io/ent`'s `dialect/sql` are refused for this.
- **The way around:** Use the func type itself as the parameter: `func poll(f func() (bool, error))`. For `lo`, use the root package without `it`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#func-type-parameter-refused
  - https://go2cs.net/KnownIssues.html#some-widely-used-modules-do-not-convert-yet

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestFuncTypeParamRefused`.
<!-- why long: The type parameter has to be erased at the declaration and at every use. Planned. -->

### 76. GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)

- **What you see:** The idiom converts, except where the type is another package's unexported one, where the constraint names `PT` itself (`Next() PT`), and where a method of a generic type calls through it. A generic interface used only as a constraint, met at a pointer, is refused or fails with CS0311.
- **The way around:** Use a named type of the package that declares the method, write the operation as a generic function, or take the interface as the parameter's type.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#three-uses-of-the-pointer-method-constraint-idiom-are-refused
  - https://go2cs.net/KnownIssues.html#value-holder-of-a-generic-interface-at-a-pointer

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestShapeWitnessConstraintOnlyInterfaceKnownIssue`.
<!-- why long: C# asks the type to declare that it meets the constraint. -->

### 77. CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint

- **What you see:** `hours(3 * time.Second)` with `[T interface{ ~int64; String() string }]` does not build, and neither do some calls of another package's generic with such a value, or some calls that pass an interface value such as an `fmt.Stringer`.
- **The way around:** Declare a type of your own over it with the method: `type seconds time.Duration`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build
  - https://go2cs.net/KnownIssues.html#a-constraint-with-a-method-and-a-type-term-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestForeignValueConstraintOpenShapes`, `TestApproxConstraintOpenShapesPinned`, `TestForwardedInlineLiftNamingAnotherParameterPinned`.
<!-- why long: A C# struct can implement an interface only in its own assembly. -->

### 78. CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter

- **What you see:** With `type Marker[U any] interface{ Name() string }`, the call `NameOf(Far[int]{...}, 1)` of `func NameOf[T Marker[U], U any](t T, u U)` does not build. Nor does a package that names a type at one generic struct twice, once with the struct's own type argument for `Marker` and once with another, when the struct has the method through another package's embed.
- **The way around:** Write the type arguments in the call, `NameOf[Far[int], int](Far[int]{...}, 1)`, or declare the method on the struct.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-struct-used-for-a-constraint-whose-methods-leave-out-its-type-parameter-may-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The call is one wrong name in a record; the other case needs two implementations that C# does not allow on one struct. -->

### 79. CS1003 / CS0030: T{X: 5} and conversions of a type parameter constrained to a struct

- **What you see:** In `[T ~struct{ X, Y int }]`, the literal `T{X: 5}` and the conversions `point(v)` and `T(p)` do not build.
- **The way around:** Pass the conversion as a function argument, or convert at the call.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has neither for a type parameter, so a witness has to be passed in. -->

### 80. Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)

- **What you see:** `type pair = struct{ K K; V V }` inside `func f[K comparable, V any]`, `type G[T any] map[string]struct{ V T }`, `A[T](struct{ V T }{v})` and `type BS = Box[struct{ X int }]` are refused or do not build.
- **The way around:** Declare the struct at package level as a named generic type, `type pair[K comparable, V any] struct{ K K; V V }`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-generic-shapes-declared-inside-a-function-do-not-build
  - https://go2cs.net/KnownIssues.html#an-anonymous-struct-or-interface-over-a-type-parameter-is-refused
  - https://go2cs.net/KnownIssues.html#a-struct-conversion-to-or-from-an-unnamed-struct-inside-a-generic-function-does-not-build
  - https://go2cs.net/KnownIssues.html#alias-anonymous-struct-type-argument

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericLiftKnownIssuesArePinned`, `TestKnownIssueDefinedComponentLiftRefusalsPinned`, `TestKnownIssueGenericLocalComponentEmissionPinned`, `TestKnownIssueAliasAnonStructTypeArgumentRefusedPinned`.
<!-- why long: The C# name for an anonymous type has to carry type parameters everywhere. -->

### 81. CS0246 / CS0266: returning a value as a generic interface from a generic function

- **What you see:** `func f[T any]() Option[T] { return Some[int]{3} }` does not build, nor does one generic type converted to `Named[A]` in one function and `Named[B]` in another.
- **The way around:** Embed the value in a struct type of your own, `type someInt struct{ Some[int] }`, and return that.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build
  - https://go2cs.net/KnownIssues.html#a-generic-type-converted-to-one-generic-interface-by-two-choices-of-its-type-parameters-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericInterfaceRecordWithTwoChoicesRecordsNeither`.
<!-- why long: One generated class serves one choice of parameters. -->

### 82. Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)

- **What you see:** A struct that gets a method through an unexported field of another package converts in most cases. A few interface conversions, method values, `defer p.Show()` and calls from a third package do not. Some type assertions report false **in silence**.
- **The way around:** It depends on the form, and each entry gives its own. A func literal, `defer func() { h.Inc() }()`, or a method of your own that calls the promoted one covers most.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused
  - https://go2cs.net/KnownIssues.html#method-value-past-unexported-embed-refused
  - https://go2cs.net/KnownIssues.html#a-method-promoted-through-hidden-fields-of-two-other-packages
  - https://go2cs.net/KnownIssues.html#a-method-named-like-its-struct-through-a-hidden-embed
  - https://go2cs.net/KnownIssues.html#a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestPromotionChainThroughThreePackagesPinned`, `TestKnownIssueForeignUnexportedMethodRecordsNoUnexportedInterface`, `TestKnownIssueForeignUnexportedMethodRunsWithTheDisclosedAnswers`.
<!-- why long: The unexported field is internal to the other assembly; that package has to publish a way through. -->

### 83. GO2CS2021: a struct that reaches itself through a generic type is refused

- **What you see:** `type B struct{ kids Wrap[A] }`, where `A` holds a `B`, stops the conversion. A blank field that closes a cycle does too.
- **The way around:** Make one link a pointer, `kids *Wrap[A]`, or hold the slice directly, `kids []A`.
- **The entry:** https://go2cs.net/KnownIssues.html#struct-load-cycle-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestStructLoadCycleRefused`.
<!-- why long: .NET's type loader refuses the type (dotnet/runtime#130068). -->

### 84. GO2CS2022: a generic named pointer type (type G[T any] *T) is refused

- **What you see:** `type G[T any] *T`, and `type pt *T` inside a generic function, stop the conversion.
- **The way around:** Use `*T` directly, or declare one pointer type for each type argument.
- **The entry:** https://go2cs.net/KnownIssues.html#generic-named-pointer-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericNamedPointerRefused`.
<!-- why long: The converter, the generator and reflection each need the generic form. -->

### 85. GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface

- **What you see:** `type Gen[V any] Lookup[string, V]` stops the conversion. For a type that is not generic, `reflect.TypeFor[Limiter]().Name()` gives the interface's name **in silence**.
- **The way around:** Declare a generic alias, `type Gen[V any] = Lookup[string, V]`. For the name, use an interface literal: `type Limiter interface{ TypedLimiter[any] }`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#generic-defined-interface-refused
  - https://go2cs.net/KnownIssues.html#defined-interface-reflect-name

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericDefinedInterfaceRefused`.
<!-- why long: Such a type is a C# alias, which has no parameters and no name of its own. -->

## Native AOT

### 86. Native AOT: a type assertion panics "cannot close method Lock of main.cache[string,int]"

- **What you see:** In a Native AOT program, `any(&c).(sync.Locker)` panics for a generic struct that embeds a `sync.Mutex`. `reflect.Type.Implements` and `MethodByName` do too.
- **The way around:** Convert where the type is known, `var l sync.Locker = &c`, or publish without Native AOT.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-a-type-assertion-can-panic-for-a-method-a-generic-struct-promotes

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **quick**.
<!-- why quick: The promoted methods are missing from a table that go2cs already writes. -->

### 87. Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)

- **What you see:** With `type box[T any] struct { lib.V; value T }`, an assertion of `&box[string]{}` to `lib.Sealed`, which has an unexported method, panics with `this Native AOT program holds no compiled code for the types this operation needs`. Go and the JIT answer true.
- **The way around:** Convert such a pointer to the interface once in the program's code, for each type argument: `var _ lib.Sealed = &box[string]{}` at package level.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-an-assertion-to-another-packages-sealed-interface-can-panic-for-a-pointer-to-a-generic-struct

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Native AOT compiles the generic adapter only for the type arguments that the program's code names. -->

### 88. Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)

- **What you see:** A program published with Native AOT for Windows stops at its start when an `init` function or a package variable's initializer calls `syscall.NewCallback`. `modernc.org/libc` does, so a program that uses `modernc.org/sqlite` stops too. On the JIT it works.
- **The way around:** Publish without Native AOT, or make the callback on first use, from `main` or from a function it calls.
- **The entry:** https://go2cs.net/KnownIssues.html#package-initialization-outside-the-standard-library

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The library's initializer runs before the one that registers the callback's native code. -->

### 89. Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type

- **What you see:** `decode[page](s)`, a generic function that calls `json.Unmarshal(..., &v)`, panics with `this Native AOT program holds no compiled code for the types this operation needs` when `page` has a `map[string][]item` field. `encoding/gob`, `encoding/xml`, `reflect.New` and json-iterator do too, for some shapes.
- **The way around:** Declare the type once as an interface value in the package that defines it: `var _ any = page{}`.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-a-generic-decode-reflectnew-and-json-iterator-can-panic-for-a-slice-of-your-own-type

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: go2cs-gen finds the types in the package's own source, and in a generic function the type is still `T`. A part of it is cured on a branch for after 1.26.12.1. -->

### 90. Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time

- **What you see:** `reflect.MakeMap(reflect.MapOf(k, v))` and its kin panic with `this Native AOT program holds no compiled code for the types this operation needs` when nothing in the program uses the type.
- **The way around:** Use the type once in the program, `map[K]V{}` or `var f func(int8) int16`, or publish without Native AOT.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time
  - https://go2cs.net/KnownIssues.html#under-native-aot-reflectmakefunc-panics-for-a-func-type-that-only-reflectfuncof-built

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Native AOT cannot create a generic type over value types at run time. -->

### 91. Native AOT publish is slow and the executable is large

- **What you see:** The README walkthrough's program took about 18 minutes to publish with the 1.26.11.1 packages, as a file of about 150 MB. With 1.26.12.1 the publish is several times faster and the file is larger; the async twins add about 6%.
- **The way around:** Use the default `dotnet publish` (ReadyToRun). [Tuning](https://go2cs.net/Tuning.html#native-aot-method-body-folding) lists the Native AOT settings.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large
  - https://go2cs.net/KnownIssues.html#native-aot-async-twins-size

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The packages have to become trimmable. Already on the Roadmap. -->

## Goroutines and threads

### 92. Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS

- **What you see:** Each goroutine is a thread by default. A program ends at about 16,000 goroutines alive on Linux, and at about 2,000 to 3,000 on macOS.
- **The way around:** Bound the goroutines with a worker pool, or try the experimental M:N scheduler: build with twins and run with `GO2CS_MN=1`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#on-linux-a-program-with-more-than-about-16000-goroutines-alive-ends
  - https://go2cs.net/KnownIssues.html#on-macos-a-go-statement-past-the-systems-thread-limit-ends-the-program
  - https://go2cs.net/KnownIssues.html#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them

Labels: `known-limitation`, `behavior-difference`. Kind: `scheduler`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The cure is the M:N scheduler on by default. -->

## Performance

### 93. A map with interface keys gets very slow with many NaN keys

- **What you see:** 40,000 inserts of `m[any(math.NaN())]` take seconds. Go takes milliseconds.
- **The way around:** Test with `math.IsNaN` before you store, or key the map by `float64`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-map-with-interface-keys-that-holds-many-nan-keys-is-slow

Labels: `known-limitation`, `behavior-difference`. Kind: `performance`. Judgement: **quick**.
<!-- why quick: Go gives each NaN a random hash; `map[float64]V` already does. -->

### 94. uintptr(unsafe.Pointer(&b[0])) in a hot loop gets slower with each pass (gorilla/websocket masking)

- **What you see:** Code that turns the address of one buffer element into a number many thousands of times, such as `gorilla/websocket`'s frame masking, runs many times slower than in Go.
- **The way around:** None is known.
- **The entry:** https://go2cs.net/KnownIssues.html#pinning-one-buffer-element-in-a-loop-is-slow

Labels: `known-limitation`, `behavior-difference`. Kind: `performance`. Judgement: **quick**.
<!-- why quick: The same pin can be used again instead of adding one. -->

### 95. The first TLS handshake in a process is slow

- **What you see:** On Linux, the first TLS request can pass a one-second client timeout. Later ones are faster, but slower than in Go.
- **The way around:** Give the first request a longer timeout, or make one request when the program starts.
- **The entry:** https://go2cs.net/KnownIssues.html#the-first-tls-handshake-in-a-process-is-slow

Labels: `known-limitation`, `behavior-difference`. Kind: `performance`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Not measured apart yet: JIT compilation and the crypto code both take part. -->

## Entries that get no issue

| Entry | Why |
|:--|:--|
| [Converting modernc sqlite for Windows needs a seed for libc's `largeInteger`](../KnownIssues.md#converting-modernc-sqlite-for-windows-needs-a-seed-for-libcs-largeinteger) | the tool does it by itself with `-recurse`; only a libc converted alone needs the flag |
| [A slice, array or string holds at most about 2.1 billion elements](../KnownIssues.md#slice-element-ceiling) | a .NET limit on array length |
| [A nugetgo package built on an earlier release fails at restore beside newer go.* packages](../KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore) | a packaging limit: it goes away for a package when its author publishes a revision built on the newer release |
| [Building a converted project by a path that runs through a symbolic link can fail with MSB3202](../KnownIssues.md#building-a-converted-project-by-a-path-that-runs-through-a-symbolic-link-can-fail-with-msb3202) | environment: how .NET records paths |
| [Ubuntu's packaged .NET 10 can end a converted program early](../KnownIssues.md#ubuntus-packaged-net-10-can-end-a-converted-program-early) | environment: one vendor's .NET build |
| [A single-file publish with composite ReadyToRun runs out of memory](../KnownIssues.md#a-single-file-publish-with-composite-readytorun-runs-out-of-memory) | packaging: projects converted since 1.26.10.3 carry the cure |
| [A conversion keeps a Go build cache of its own](../KnownIssues.md#a-conversion-keeps-a-go-build-cache-of-its-own) | describes how the tool works; nothing to fix |
| [By default, `cap()` after appending to a slice that does not escape can differ from Go](../KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go) | a chosen default with a switch, `-stack-append=on` |
| [In optimized code, `runtime.Caller` can report an earlier line of the calling function](../KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function) | a limit of .NET's optimizing JIT, with a switch |
| [A caller depth counted through inlined functions can land one or more frames off](../KnownIssues.md#caller-depth-through-an-inlined-local-function) | the same limit: inlined frames |
| [A converted test that checks an object was collected can fail](../KnownIssues.md#converted-tests-that-check-collection) | a limit of .NET's collector, with a switch, `-test-optimize` |
| [Two goroutines writing one map are not always caught](../KnownIssues.md#two-goroutines-writing-one-map-are-not-always-caught) | ruled: the check costs up to 5%, and Go promises no more than best effort |
| [A value method called through a nil pointer can panic with Go's wrapper text where Go prints the nil-pointer text](../KnownIssues.md#a-value-method-through-a-nil-pointer-panics-with-the-wrapper-text) | Go's own text depends on its optimizer |

## The pinned issue

**Title:** Known issues in 1.26.12.1

The numbers below are this draft's own. Each becomes the number GitHub gives.

> Before you open an issue, look for yours here. Each one links to its entry on [Known issues](https://go2cs.net/KnownIssues.html),
> which has the cause and the way around it.
>
> **Silent: another result than Go, with no error**
>
> - draft 1: make(S, n, -1) in a generic function does not panic
> - draft 2: `a, a[0] = d, 10` loses the 10: a whole array or struct assigned with one of its own elements or fields
> - draft 3: %T prints the named func type for a := local of a self-referential func type
> - draft 4: %T prints int32 for f := func() count { return 1 + 2 }: a func literal loses its result type
> - draft 5: One package writes struct{ A interface{} } and struct{ A any }: a type assertion to []struct{ A any } is false
> - draft 6: two(Small(5), 1+2) gives an int32: a constant expression beside a small number type of your own in a generic call, or CS0411
> - draft 7: uint32(f) of a negative float64 is 0, and a too large float, infinity or NaN converts to another integer than on amd64
> - draft 8: Two unnamed structs that embed local type aliases of one name are the same type
> - draft 9: %T of a generic type over a function-local type leaves out Go's ·1
> - draft 10: Types declared in a generic function are one type for every instantiation (pointer types, and types with their own type parameters)
> - draft 11: complex128 `xs[next()] /= b` in generic code gives NaN where Go gives Inf for a zero divisor
> - draft 12: A float32 constant written with a shift rounds differently from Go
> - draft 13: reflect.ValueOf(t).Pointer() and %p of a reflect.Type are the same for map[string]any and map[string]uint8 (ugorji/go/codec)
> - draft 14: Method values of one method have different func pointers (reflect.ValueOf(t.M).Pointer())
> - draft 15: runtime.Caller reports the real file name after a //line comment (goyacc and other generated code)
> - draft 16: Taking the address of a promoted field through a nil embedded pointer panics late
> - draft 17: A blank array field prints as [] in a var declaration
> - draft 18: A converted program started with & in a shell script ignores kill -QUIT
> - draft 19: A goroutine goes on after runtime.Goexit when a deferred call panics and a function further out recovers
> - draft 20: A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)
> - draft 21: fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go
> - draft 22: A copy of a used sync.WaitGroup shares its count
> - draft 23: Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)
> - draft 24: Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic
> - draft 25: The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)
> - draft 26: A pointer made from a uintptr kept in a variable is not equal to the original (map lookups miss, reflect.NewAt gives a zero value)
> - draft 27: Pointers to an array and to its first element are unequal as unsafe.Pointer
> - draft 28: Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer
> - draft 29: reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)
> - draft 30: A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)
> - draft 31: Statement evaluation order: a variable read beside a call that changes it has its old value
> - draft 32: Variables have other values than in Go after an assignment that panicked and was recovered
> - draft 33: recover() stops a panic it should not, or returns nil when it should stop it
> - draft 34: A panic in a range-over-func loop runs the iterator's code after the loop: a transaction commits where Go rolls back
> - draft 35: runtime.Caller names the enclosing function inside a range-over-func loop with a defer
> - draft 36: Anonymous structs of two packages are two types to reflect and type assertions
> - draft 37: A generic function that takes a []*T as []N does not see writes to the slice during the call
> - draft 38: reflect2.TypeByName returns nil for every type
>
> **Runtime: a panic, a hang or an exit where Go goes on**
>
> - draft 39: goleak.VerifyNone panics with "Failed to parse stack trace"
> - draft 40: time.LoadLocation: "unknown time zone Europe/Berlin" on Windows
> - draft 41: recvmsg / sendmsg through x/sys/unix panic: "cannot be copied to native memory independently"
> - draft 42: zerolog up to v1.34.0 panics at log.Error().Err(err): unsafe pointer arithmetic on a managed pointer with no address
> - draft 43: (*abi.MapType)(unsafe.Pointer(&t.Size_)) panics with "invalid prefix downcast"
> - draft 44: etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length
> - draft 45: x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"
> - draft 46: Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)
> - draft 47: An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"
> - draft 48: A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics
> - draft 49: [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"
> - draft 50: A package variable whose initializer starts a goroutine and waits for it hangs
> - draft 51: A few arm64 standard-library members throw when called
>
> **Build: the conversion refuses it, or the C# does not build**
>
> - draft 52: CS0234: a replace with a fork whose go.mod names the fork (gorilla/mux => containous/mux in traefik)
> - draft 53: CS0234: a module with a vendor folder converts, and its C# does not build (lazygit)
> - draft 54: CS1501 "No overload for method": a struct that embeds two pointers and another package's type
> - draft 55: CS0111: an interface with unexported methods of one name from two packages
> - draft 56: A package in a folder named ..._test is left out of a -recurse conversion (CS0234 for whoever imports it)
> - draft 57: CS0149 / CS8030: defer func() int { ... }() and go func() int { ... }()
> - draft 58: CS0029 / CS1503: append(s, "x") in a generic function, where S is ~[]any
> - draft 59: CS1503 / CS0315: a type defined over another defined channel type
> - draft 60: CS0030 / CS0029: map and channel values with type parameters ([M ~map[K]V], [C ~chan E])
> - draft 61: GO2CS2023: a defined type over another package's func or struct alias is refused
> - draft 62: Two generic functions constrained by interfaces of one name from two packages do not build
> - draft 63: CS0246 with -tests: a _test package that converts one of the package's structs to its own
> - draft 64: CS1929 / CS1950: a composite literal A{1, 2} of a type parameter [A ~[2]T]
> - draft 65: CS1929 on Assign: storing an array into another package's struct (unix.IPMreqn)
> - draft 66: CS8761: p == nil on a type parameter of mixed kinds ([T ~*int | ~[]int])
> - draft 67: GO2CS2018: a constant compared with a complex type parameter that also lists a string
> - draft 68: CS0104 / CS0539: a type named like a .NET or go2cs one (List, Stack, error, string)
> - draft 69: CS1503 / CS0030: all("x", "") for a variadic parameter of your own string type (v ...Name)
> - draft 70: CS0102: a generic struct that promotes a field named like its type parameter (T)
> - draft 71: CS1061 / CS1929: a method value l.Set of a type declared inside a function
> - draft 72: CS0411: a method value (*p).Set inside a pointer-receiver method
> - draft 73: CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })
> - draft 74: NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion
> - draft 75: GO2CS2025: type parameters constrained to a func type are refused (ginkgo v2, samber/lo/it, ent)
> - draft 76: GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)
> - draft 77: CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint
> - draft 78: CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter
> - draft 79: CS1003 / CS0030: T{X: 5} and conversions of a type parameter constrained to a struct
> - draft 80: Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)
> - draft 81: CS0246 / CS0266: returning a value as a generic interface from a generic function
> - draft 82: Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)
> - draft 83: GO2CS2021: a struct that reaches itself through a generic type is refused
> - draft 84: GO2CS2022: a generic named pointer type (type G[T any] *T) is refused
> - draft 85: GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface
>
> **Native AOT**
>
> - draft 86: Native AOT: a type assertion panics "cannot close method Lock of main.cache[string,int]"
> - draft 87: Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)
> - draft 88: Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)
> - draft 89: Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type
> - draft 90: Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time
> - draft 91: Native AOT publish is slow and the executable is large
>
> **Goroutines and threads**
>
> - draft 92: Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS
>
> **Performance**
>
> - draft 93: A map with interface keys gets very slow with many NaN keys
> - draft 94: uintptr(unsafe.Pointer(&b[0])) in a hot loop gets slower with each pass (gorilla/websocket masking)
> - draft 95: The first TLS handshake in a process is slow

## The Roadmap items for the 47 long ones

One line each. The number is this draft's own; on release day it becomes a link to the issue, and the issue links back.

**Silent: another result than Go, with no error**

- draft 20: A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)
- draft 21: fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go
- draft 22: A copy of a used sync.WaitGroup shares its count
- draft 23: Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)
- draft 24: Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic
- draft 25: The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)
- draft 26: A pointer made from a uintptr kept in a variable is not equal to the original (map lookups miss, reflect.NewAt gives a zero value)
- draft 27: Pointers to an array and to its first element are unequal as unsafe.Pointer
- draft 28: Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer
- draft 29: reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)
- draft 30: A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)
- draft 31: Statement evaluation order: a variable read beside a call that changes it has its old value
- draft 32: Variables have other values than in Go after an assignment that panicked and was recovered
- draft 33: recover() stops a panic it should not, or returns nil when it should stop it
- draft 34: A panic in a range-over-func loop runs the iterator's code after the loop: a transaction commits where Go rolls back
- draft 35: runtime.Caller names the enclosing function inside a range-over-func loop with a defer
- draft 36: Anonymous structs of two packages are two types to reflect and type assertions
- draft 37: A generic function that takes a []*T as []N does not see writes to the slice during the call
- draft 38: reflect2.TypeByName returns nil for every type

**Runtime: a panic, a hang or an exit where Go goes on**

- draft 44: etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length
- draft 45: x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"
- draft 46: Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)
- draft 47: An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"
- draft 48: A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics
- draft 49: [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"
- draft 50: A package variable whose initializer starts a goroutine and waits for it hangs
- draft 51: A few arm64 standard-library members throw when called

**Build: the conversion refuses it, or the C# does not build**

- draft 73: CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })
- draft 74: NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion
- draft 75: GO2CS2025: type parameters constrained to a func type are refused (ginkgo v2, samber/lo/it, ent)
- draft 76: GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)
- draft 77: CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint
- draft 78: CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter
- draft 79: CS1003 / CS0030: T{X: 5} and conversions of a type parameter constrained to a struct
- draft 80: Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)
- draft 81: CS0246 / CS0266: returning a value as a generic interface from a generic function
- draft 82: Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)
- draft 83: GO2CS2021: a struct that reaches itself through a generic type is refused
- draft 84: GO2CS2022: a generic named pointer type (type G[T any] *T) is refused
- draft 85: GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface

**Native AOT**

- draft 87: Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)
- draft 88: Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)
- draft 89: Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type
- draft 90: Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time
- draft 91: Native AOT publish is slow and the executable is large

**Goroutines and threads**

- draft 92: Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS

**Performance**

- draft 95: The first TLS handshake in a process is slow
