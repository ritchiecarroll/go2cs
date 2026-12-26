# Draft: the GitHub issues for release day, 1.26.12.1

> **A draft. Nothing here is opened** before the 1.26.12.1 release is out, and then only by COORD's word.
> Read from the open entries of [Known issues](../KnownIssues.md) at `41428c7ddc`.

**182 open entries: 169 become 125 issues, and 13 get none** because they describe an environment, a
packaging limit or a chosen default. Entries with one root share an issue. 58 issues are judged quick and 67 long.

| Kind | Quick | Long | Together |
|:--|--:|--:|--:|
| `silent` | 20 | 28 | 48 |
| `runtime` | 7 | 12 | 19 |
| `build` | 28 | 20 | 48 |
| `native` | 1 | 5 | 6 |
| `scheduler` | 0 | 1 | 1 |
| `performance` | 2 | 1 | 3 |
| **Together** | **58** | **67** | **125** |

The judgement comes from reading the entries, not from the code: *quick* means that the entry's cause names one place to
change. The reason for each is in a comment under the issue in this file.

**The kind** (`silent`, `runtime`, `build`, `native`, `scheduler`, `performance`) is this draft's own word and no label on GitHub.
It gives the order of the pinned issue, silent first. `native` means Native AOT; `runtime` means a panic, a hang or an exit.
**The labels** are the ones the repository has: `known-limitation` with `conversion` or `behavior-difference`. **A long one** gets its
issue and a [Roadmap](../Roadmap.md) item, linked both ways; the items are at the end. An entry gains "Tracked in #N." when its
issue has a number.

[The runbook](../GoCorpusMigration.md) also asks for the test that pins each entry. 22 of the 125 have one that names the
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

### 4. uint32(f) of a negative float64 is 0, and a too large float, infinity or NaN converts to another integer than on amd64

- **What you see:** For `f := -1.0`, `uint32(f)` is 0; Go on amd64 gives 4294967295. A float that does not fit a type of 32 or 64 bits gives the nearest value of that type, a type of 8 or 16 bits gets the low bits of the nearest `int32`, and NaN gives 0. Go's specification leaves this result to the compiler, and Go on arm64 differs from amd64 too.
- **The way around:** Convert a value that fits `int64` through it, `uint32(int64(f))`. Test for NaN, infinity and larger values before you convert, and leave `uint64(f)` as it is where `f` can be 2^63 or more.
- **The entry:** https://go2cs.net/KnownIssues.html#a-float-that-does-not-fit-the-integer-type-converts-to-another-value-than-in-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Conversions to a type parameter already go through a helper that gives Go's answer; the plain cast needs the same one. -->

### 5. Two unnamed structs that embed local type aliases of one name are the same type

- **What you see:** `struct{ C }{}` in two blocks of one function, with `type C = int32` in one and `type C = uint32` in the other, compares equal and shares one map key. In Go they are two types.
- **The way around:** Give the two aliases different names, or name the struct.
- **The entry:** https://go2cs.net/KnownIssues.html#two-unnamed-structs-that-embed-local-aliases-of-one-name-are-one-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The name go2cs gives the struct has to include the alias's target. -->

### 6. %T of a generic type over a function-local type leaves out Go's ·1

- **What you see:** `%T` of `G[loc]{}`, with `loc` declared in `main`, prints `main.G[main.loc]`. Go prints `main.G[main.loc·1]`.
- **The way around:** None is needed unless the program compares the text.
- **The entry:** https://go2cs.net/KnownIssues.html#t-of-a-generic-type-over-a-function-local-type-leaves-out-gos-number

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Text only. -->

### 7. Types declared in a generic function are one type for every instantiation (pointer types, and types with their own type parameters)

- **What you see:** `f[int]() == f[string]()` is true when `f` returns a `box[int]` of a `type box[K any]` declared in `f`. Go says false. `type ptr *int` in `f` does the same.
- **The way around:** Declare the type at package level with the function's type parameter as one of its own.
- **The entry:** https://go2cs.net/KnownIssues.html#a-local-pointer-or-generic-type-in-a-generic-function-is-one-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Every other local type already has this; two kinds are missing. -->

### 8. complex128 `xs[next()] /= b` in generic code gives NaN where Go gives Inf for a zero divisor

- **What you see:** In a generic function, `/=` on a target whose index is a call divides by .NET's rule: `(1+0i)/0` is `(NaN+NaNi)`. Go gives `(+Inf+NaNi)`.
- **The way around:** Read the index once: `k := next()`, then `xs[k] /= b`.
- **The entry:** https://go2cs.net/KnownIssues.html#in-generic-code-x--b-on-a-target-whose-index-is-a-call-can-divide-complex-values-by-nets-rule

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The division is right everywhere else; the target needs a temporary. -->

### 9. A float32 constant written with a shift rounds differently from Go

- **What you see:** `var s float32 = 0.1 * (1 << 3) * 0.3` prints `0.24000001`. Go prints `0.24`.
- **The way around:** Write the shifted operand as its value, `8` for `1 << 3`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-float32-constant-written-with-a-shift-can-round-differently-from-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**. Pinned by `TestKnownIssueShiftInFloat32LiteralArithmeticPinned`.
<!-- why quick: The constant folding has to accept one more operator. -->

### 10. Method values of one method have different func pointers (reflect.ValueOf(t.M).Pointer())

- **What you see:** `reflect.ValueOf(t.M).Pointer()` and `%p` differ between two places that write `t.M`, for a value-receiver method. Go gives one number.
- **The way around:** Take the func value once, keep it in a variable, and compare that variable.
- **The entry:** https://go2cs.net/KnownIssues.html#method-value-code-pointers-differ

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Pointer-receiver methods already have one number. -->

### 11. runtime.Caller reports the real file name after a //line comment (goyacc and other generated code)

- **What you see:** After `//line gram.y:123`, a panic, a stack trace or `runtime.Caller` says `parser.go:123`. Go says `gram.y:123`.
- **The way around:** Read the number against the file that the comment names.
- **The entry:** https://go2cs.net/KnownIssues.html#line-comment-names-another-file

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The line number is already carried; the name is not. -->

### 12. Taking the address of a promoted field through a nil embedded pointer panics late

- **What you see:** `p := &h.n`, where `n` is promoted from a nil embedded `*conn`, does not panic. The panic comes when `p` is first used, or never.
- **The way around:** Test the embedded pointer for nil before you take the address.
- **The entry:** https://go2cs.net/KnownIssues.html#address-through-a-nil-embedded-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: A nil test at the point where the address is taken. -->

### 13. A blank array field prints as [] in a var declaration

- **What you see:** `var x T`, for `type T struct{ a int; _ [2]int }`, prints `{0 []}`. Go prints `{0 [0 0]}`.
- **The way around:** Use `T{}` or `new(T)`.
- **The entry:** https://go2cs.net/KnownIssues.html#blank-array-field-prints-empty

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: One missing constructor call; only printing and `reflect` show it. -->

### 14. A converted program started with & in a shell script ignores kill -QUIT

- **What you see:** On Linux, `prog &` in a script and then `kill -QUIT` does nothing. A Go program prints its goroutine stacks and ends with status 2.
- **The way around:** Put `set -m` before the command in the script, or call `signal.Notify(c, syscall.SIGQUIT)`.
- **The entry:** https://go2cs.net/KnownIssues.html#on-linux-an-inherited-ignored-sigquit-stays-ignored

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The handler has to be installed at the start, as Go does. -->

### 15. []interface{ mover } and []interface{ M(any) } are two types: an unnamed interface that embeds another

- **What you see:** With `type mover interface{ M(any) }`, an assertion from `[]interface{ mover }` to `[]interface{ M(any) }` is false, and an assignment between them does not build (CS0266). Go has one type for the two.
- **The way around:** Give the interface a name, or write it one way.
- **The entry:** https://go2cs.net/KnownIssues.html#an-unnamed-interface-that-embeds-another-and-one-that-writes-its-methods-out-are-two-types

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: Other spellings of one literal already share a C# type; the embedded interface's methods have to count too. -->

### 16. The stack trace of a panic that ends the program stops at the first function with a defer

- **What you see:** When two or more of the running functions have a `defer`, the printed trace ends at the first of them, and its callers are missing. The message, the exit code and the deferred calls are Go's.
- **The way around:** Recover in `main` and call `debug.PrintStack()` there.
- **The entry:** https://go2cs.net/KnownIssues.html#the-stack-trace-of-a-panic-that-ends-the-program-can-stop-early

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: A handler that recovers already sees all the functions; the report at the program's end has to put the same pieces together. -->

### 17. A pointer to a struct that embeds type alias = over calls the embedded interface's method, not over's own

- **What you see:** `type alias = over; type viaAlias struct{ alias }`, where `over` embeds an interface and declares `Name` itself: `var p namer = &a; p.Name()` calls the interface's `Name`. The value and a direct call are right.
- **The way around:** Embed the type by its own name: `type viaName struct{ over }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-pointer-to-a-struct-that-embeds-an-alias-of-a-struct-can-skip-that-structs-own-method

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: The value already takes the right method; the pointer has to look through the alias as well. -->

### 18. %T of an anonymous struct leaves out the name of a field that is named as its type

- **What you see:** `fmt.Printf("%T", struct{ Inner Inner }{})` prints `struct { main.Inner }`, where Go prints `struct { Inner main.Inner }`. It is the text only; the field's `Name` and `Anonymous`, JSON and comparisons are right.
- **The way around:** Declare the struct type under a name of its own, or give the field another name.
- **The entry:** https://go2cs.net/KnownIssues.html#the-printed-type-of-an-anonymous-struct-can-leave-out-a-field-name

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: `Anonymous` is right for the field, so the text only has to ask for it. -->

### 19. f[i], i = fn() stores a returned func in the element the new index names

- **What you see:** With `type F func() int`, `f` a `[]F` and `fn` returning `(func() int, int)`, the func lands in the element of the new `i`; Go uses the old one. The same for `m[k], k = fn()` and `p.f, p = next(p)`. go2cs 1.26.11.1 is right here.
- **The way around:** Assign to variables first: `g, n := fn()`, then `f[i] = g` and `i = n`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-func-result-stored-beside-the-index-it-uses-can-land-in-another-element

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: One place stores the converted func after the rest of the statement; a cure is on a branch. -->

### 20. x, err = f() with an any x loses the type of a nil pointer: x == nil is true

- **What you see:** `f` returns a nil `*T` and an error, and `x` is an `any`. In Go `x == nil` is false and `%T` prints `*main.T`; here it is true, and `%T` prints `<nil>`. The same for a nil func, `x, ok = m[k]` and `for _, x = range ps`.
- **The way around:** Take the result in a variable of its own type: `p, err := f()`, then `x = p`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-nil-pointer-from-a-call-with-several-results-can-become-a-nil-any

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **quick**.
<!-- why quick: A single result gets its type already; the results that one assignment stores together have to get it too. A cure is on a branch. -->

### 21. A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)

- **What you see:** A program built on macOS without `-r` and run on Linux has `os.O_CREATE` as 512, which Linux reads as `O_TRUNC`. No warning is printed, because both platforms are shipped.
- **The way around:** Name the platform when you build: `dotnet build -r linux-x64`.
- **The entry:** https://go2cs.net/KnownIssues.html#platforms-the-packages-do-not-ship

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Go's constants are C# constants, whose value the compiler copies into the program. -->

### 22. fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go

- **What you see:** `%+v` of a zero `sync.Mutex` prints `{state:0 sema:0}`; Go prints `{_:{} mu:{state:0 sema:0}}`. A struct that holds one prints differently too, and a used `sync.WaitGroup` prints an address that changes from run to run.
- **The way around:** Print the fields you mean, or give your struct a `String` method.
- **The entry:** https://go2cs.net/KnownIssues.html#printing-a-sync-type-shows-other-fields-than-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The types are written by hand with fields of their own; each needs Go's fields or a printed form of its own. -->

### 23. A copy of a used sync.WaitGroup shares its count

- **What you see:** After `a.Add(1)` and `b := a`, `b.Done()` ends `a.Wait()`; in Go the copy counts for itself. `==` on two used `WaitGroup`s, or on structs that hold one, is false where Go compares the counts.
- **The way around:** Do not copy a `WaitGroup` that has been used: pass a pointer to it. `go vet` reports such copies.
- **The entry:** https://go2cs.net/KnownIssues.html#a-copy-of-a-used-waitgroup-shares-its-count

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The hand-written type holds a reference to its state; the state has to move into the value. -->

### 24. Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)

- **What you see:** A store through a pointer to one field of the header (`p := &h.Len; *p = n`), through generic code or through `reflect` does not reach the slice, string or interface. The next use of the header panics; if there is none, the write is lost. A Data word stored alone that does not fit the Type leaves the interface as it was.
- **The way around:** Use `unsafe.Slice`, `unsafe.SliceData`, `unsafe.String` and `unsafe.StringData`, or store to the field directly where the pointer is made.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#an-interfaces-type-and-data-words-through-unsafe-have-four-limits
  - https://go2cs.net/KnownIssues.html#some-stores-through-a-slice-or-string-header-are-lost
  - https://go2cs.net/KnownIssues.html#a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestInterfaceHeaderFieldStoresCommit`.
<!-- why long: The header is a copy that is written back at the points the converter knows. -->

### 25. Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic

- **What you see:** `a := (*unsafe.Pointer)(unsafe.Pointer(&p)); *a = v` does not change `p`. The reverse, `*(**T)(unsafe.Pointer(&up)) = &x`, panics with `dereference of a managed pointer with no address`.
- **The way around:** Write `p` through its own type, `p = (*T)(v)`, or keep it in an `atomic.Pointer[T]`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#unsafe-pointer-slot-write
  - https://go2cs.net/KnownIssues.html#a-typed-pointer-stored-through-an-unsafe-pointer-variables-address-panics

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Only the written forms the converter recognizes reach the variable. -->

### 26. The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)

- **What you see:** `p := &otherpkg.ErrMissing; *p = e` does not change the other package's variable when its type is a pointer or an interface.
- **The way around:** Assign to the variable by its name. The entry links the cases.
- **The entry:** https://go2cs.net/KnownIssues.html#writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The declaring package has to publish the variable's own storage. -->

### 27. A uintptr of a Go variable: the pointer made from it is not equal to the original, and it is wrong after a garbage collection

- **What you see:** `n := uintptr(unsafe.Pointer(&s[0])) + 16; y := (*int64)(unsafe.Pointer(n))` reads `s[2]`, but `y == &s[2]` is false. `reflect.NewAt` over such a pointer, with another type, gives a new zero value. After a garbage collection the number can name other memory: a load gives a wrong number and a store can end the program later, with no message. Where the variable holds a pointer itself, the load panics.
- **The way around:** Keep the pointer and not the number: `unsafe.Add(unsafe.Pointer(&s[0]), 16)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-made-from-a-number-kept-in-a-variable-is-not-equal-to-the-variables-own-pointer
  - https://go2cs.net/KnownIssues.html#reflect-newat-over-a-pointer-rebuilt-from-a-uintptr-reads-another-type-as-a-zero-value
  - https://go2cs.net/KnownIssues.html#the-number-of-a-go-variable-is-wrong-after-a-garbage-collection

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The .NET collector moves objects, and a number does not follow its variable. Go's own rules forbid the form, and `go vet` reports it. -->

### 28. Pointers to an array and to its first element are unequal as unsafe.Pointer

- **What you see:** `unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0])` is false, and so is `&arr[0] == (*E)(unsafe.Pointer(&arr))`. A map keyed by such pointers misses.
- **The way around:** Compare typed pointers of the same kind, element with element: `&arr[0] == &pa[0]`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-to-an-arrays-first-element-compares-unequal-to-the-arrays-pointer
  - https://go2cs.net/KnownIssues.html#an-array-inside-a-struct-or-an-array-and-its-own-first-element-are-unequal-as-unsafe-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The array and its elements are two places here. -->

### 29. Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer

- **What you see:** `uintptr(unsafe.Pointer(&t.b)) - uintptr(unsafe.Pointer(t))` is a very large number when `T` holds a pointer, string, slice, map or array. Go gives the offset.
- **The way around:** Use `unsafe.Offsetof(t.b)`, and compare pointers rather than their numbers.
- **The entry:** https://go2cs.net/KnownIssues.html#the-distance-between-two-addresses-in-a-struct-that-holds-a-pointer-can-be-wrong

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: .NET lays such a struct out in its own order and can move it. -->

### 30. reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)

- **What you see:** `reflect.TypeOf(map[string]<-chan int{})` prints `map[string]chan int`. `SetMapIndex`, `Append` and `Send` store a channel of the wrong direction, where Go panics. A `<-chan int` returned by a function that `reflect.MakeFunc` made for a func literal's type panics, where Go returns it. A nil `<-chan int` that generic code converted to `any` can differ from another one in `reflect.DeepEqual` and `reflect.TypeOf`.
- **The way around:** For reading, ask the value again: `reflect.ValueOf(e.Interface())`. For `MakeFunc`, take the type from a declared func. Compare nil channels with `==`.
- **The entry:** https://go2cs.net/KnownIssues.html#reflect-loses-the-direction-of-a-channel-inside-a-container

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The direction is not part of the C# type. -->

### 31. A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)

- **What you see:** `s := a[:]`, then `set(&a, v)` with a generic `set`: `a` has the new values and `s` the old ones. After `slices.SortFunc` on a `[][2]int`, a slice taken of `rows[0]` before the call follows the moved row.
- **The way around:** Take the slice or the pointer after the call, or constrain the type parameter to the array.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-generic-function-that-stores-an-array-leaves-an-earlier-slice-of-it-on-the-old-values
  - https://go2cs.net/KnownIssues.html#a-pointer-into-an-array-element-follows-it-through-a-generic-sort

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericArrayStoreReplacesTheStorage`.
<!-- why long: A test on every generic store would cost all generic code. -->

### 32. Statement evaluation order: a variable read beside a call that changes it has its old value

- **What you see:** In a `case` expression, a package variable's initializer (`var x = pick(g, bump())`), `p.a, p.b = f()` and `h.f(h.reset())`, the converted program reads `g`, `p` or `h.f` before the call. Go reads it after.
- **The way around:** Make the call a statement of its own first: `b := bump()`, then `x := pick(g, b)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#operand-order-limits
  - https://go2cs.net/KnownIssues.html#a-func-value-replaced-by-its-own-arguments

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item. Pinned by `TestKnownIssueOperandOrderKeptFormsStayUnhoisted`, `TestAFuncVariableStaysAheadOfItsArguments`.
<!-- why long: The common statements are ordered; the forms left need a rewrite of the whole statement. -->

### 33. Variables have other values than in Go after an assignment that panicked and was recovered

- **What you see:** After a recovered panic in `x[1], x[3] = 4, 5` with `x[3]` out of range, `x[1]` keeps its old value; Go has stored 4. In `x[k] = bump()` with `k` out of range, `bump` may not have run.
- **The way around:** Use one statement for each target.
- **The entry:** https://go2cs.net/KnownIssues.html#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# finds every target before it stores one. -->

### 34. recover() stops a panic it should not, or returns nil when it should stop it

- **What you see:** In optimized code, a `recover` in a function that the deferred function calls can stop the panic; in Go it returns nil. A deferred func that `reflect.MakeFunc` made from a func literal gets nil where Go recovers.
- **The way around:** Call `recover` in the deferred function itself.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic
  - https://go2cs.net/KnownIssues.html#a-deferred-func-value-can-lose-its-recover

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: go2cs decides from the .NET stack which function was deferred. -->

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

### 39. reflect.Value.UnsafeAddr is not equal to uintptr(unsafe.Pointer(&x))

- **What you see:** For an `x` that holds no pointer, `reflect.ValueOf(&x).Elem().UnsafeAddr() == uintptr(unsafe.Pointer(&x))` is false. A map keyed by one number has no entry for the other. A pointer made from either is right.
- **The way around:** Compare the pointers: `v.Addr().UnsafePointer() == unsafe.Pointer(&x)`.
- **The entry:** https://go2cs.net/KnownIssues.html#reflect-unsafeaddr-is-another-number-than-the-uintptr-of-the-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: One number is made for the variable, so that a pointer can be made from it again; the other is the place where it is now. -->

### 40. A type assertion misses a method that another package's struct also has from an embedded interface

- **What you see:** `S` embeds `lib.Far`, which gets `Decode` from an embedded interface two levels down, and a struct of yours that has a nearer `Decode`. `s.Decode()` works, but `any(s).(lib.Decoder)` is false, and `fmt` does not call such a `String`.
- **The way around:** Declare the method on `S`: `func (s S) Decode() string { return s.mine.Decode() }`.
- **The entry:** https://go2cs.net/KnownIssues.html#an-assertion-misses-a-method-beside-another-packages-struct-that-has-it-from-an-interface

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The method that Go selects lies behind two packages' embeds, and the generated type does not declare the interface for it. -->

### 41. a.(*struct{ X int }) and a.([]struct{ X int }) are false for a value that another package made

- **What you see:** `lib.Ptr()` returns `&struct{ X int }{1}` as an `any`. In another package `lib.Ptr().(*struct{ X int })` is false, or panics without the `ok`. The struct itself, not behind a pointer, a slice or a map, is right.
- **The way around:** Name the struct in one of the packages and use that name in both.
- **The entry:** https://go2cs.net/KnownIssues.html#an-unnamed-struct-behind-a-pointer-that-another-packages-function-makes-is-another-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Each package has a C# type of its own for the literal, and .NET compares the types behind a pointer by identity. -->

### 42. list(&x).([]*T) is false: a slice, map or pointer that a generic function builds of a pointer type argument

- **What you see:** `func list[T namer](v T) any { fmt.Println(v.Name()); return []T{v} }`, called with a pointer, returns a slice for which `.([]*plain)` is false. An assertion to `T` itself is right. `v.(Outer[T])`, with `Outer[T]` a generic interface, misses in the same way in another package's generic function.
- **The way around:** Return `[]T` and not `any`, or write the function for the pointer's own type.
- **The entry:** https://go2cs.net/KnownIssues.html#a-slice-a-generic-function-builds-of-a-pointer-type-argument-is-not-found-by-a-type-assertion

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The pointer reaches the function inside a generated class that meets the constraint, and the slice holds that class. -->

### 43. A nil pointer dereference whose value is not used does not panic: _ = *p as an early nil check

- **What you see:** `_ = *n` on a nil parameter or receiver does nothing, so the statements after it run before the program panics, or it does not panic at all. The same for `x := &p.w` that is never used, where `p` came as the word `nil`.
- **The way around:** Write the check: `if n == nil { panic("nil node") }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-nil-pointer-dereference-whose-value-is-not-used-does-not-panic

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A pointer that is only read through arrives as a C# reference, and a read that is thrown away is not carried out; the address of a field is another case with another cure. -->

### 44. An assertion misses a method that comes through another package's unexported embedded interface

- **What you see:** `lib.K` embeds an unexported interface with a method `W`, and `type T struct{ lib.K }` is yours. `t.W()` is right, but `_, ok := any(t).(lib.Wer)` gives false, and `fmt` does not call a `String` or `Error` that comes this way.
- **The way around:** Declare the method on your struct, or name each conversion once: `var _ lib.Wer = T{}` and `var _ lib.Wer = (*T)(nil)`.
- **The entry:** https://go2cs.net/KnownIssues.html#an-assertion-misses-a-method-through-another-packages-hidden-embedded-interface

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry gives no cause yet, and the embedded pointer is a second form with another workaround. -->

### 45. A struct that embeds a pointer to an alias calls a deeper embed's method through an interface

- **What you see:** `type outer struct { mid; *empty; *intBox }`, with `type intBox = box[int]` and a `Name` on `*box[T]` and on a struct inside `mid`: held as an interface, `outer` calls the one inside `mid`. Go calls the alias's.
- **The way around:** Embed the type by its own name, `*box[int]` in place of `*intBox`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-that-embeds-a-pointer-to-an-alias-can-answer-with-a-deeper-embeds-method

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry says that the cause was not read. -->

### 46. Two embeds with the same method implement the interface when one is another package's func type

- **What you see:** `type both struct { local; lib.Func }`, both with a method `Name`: `any(both{}).(interface{ Name() string })` succeeds and calls the first one's. Go promotes neither, and `ok` is false.
- **The way around:** Embed a func type of your own that calls the other's method.
- **The entry:** https://go2cs.net/KnownIssues.html#two-embeds-with-one-method-implement-the-interface-if-one-is-another-packages-func-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry says that the cause was not read. -->

### 47. reflect.TypeOf(v) == reflect.TypeFor[T]() is false where one side does not know an array's length

- **What you see:** A nil `*[3]string` that `reflect` read out of a struct, or `Set{}` with `type Set = map[[16]byte]bool`, has a type that prints with a `?` for the length and is not equal to the declared one. `AssignableTo` is false and a `map[reflect.Type]` registry finds nothing. go2cs 1.26.11.1 answered true for most of these.
- **The way around:** Ask for the declared type, `reflect.ValueOf(r).Field(0).Type()`, and give the map a type of its own in place of the alias: `type Set map[[16]byte]bool`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#two-reflecttype-values-of-one-go-type-differ-where-one-does-not-know-an-arrays-length
  - https://go2cs.net/KnownIssues.html#an-empty-map-made-under-an-alias-or-a-longer-type-written-in-typefor-is-not-the-type-the-other-side-answers

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has one type for every `[N]T`, as in the issue about `[N]T` as a type argument. -->

### 48. case E: takes every type with the constraint's methods when E is given through a func's result

- **What you see:** `func kind[E failure](f func() E, x any) string`, called with a func that returns `*APIError`: `case E:` and `x.(E)` take an `*other` too, and `errors.As(err, &e)` finds another error type. In Go only an `*APIError` matches.
- **The way around:** Make the constraint `any` where the function calls no method of `E`, or give the function a value of the type too: `kind(newAPI(), newAPI, x)`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-type-switch-on-a-type-parameter-given-through-a-func-result-takes-another-type

Labels: `known-limitation`, `behavior-difference`. Kind: `silent`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# does not convert a func that returns the pointer to one that returns the interface, so `E` is the interface inside the function. A cure for part of it is on a branch. -->

## Runtime: a panic, a hang or an exit where Go goes on

### 49. goleak.VerifyNone panics with "Failed to parse stack trace"

- **What you see:** A converted test that calls `goleak.VerifyNone` fails even when it leaks nothing.
- **The way around:** Do not call goleak's checks in the converted tests.
- **The entry:** https://go2cs.net/KnownIssues.html#leak-checkers-that-read-goroutine-dumps

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The panic goes away when the line for another goroutine has a form that Go's parsers accept. Real frames would be long. -->

### 50. time.LoadLocation: "unknown time zone Europe/Berlin" on Windows

- **What you see:** `time.LoadLocation` returns an error on Windows for every named zone. The Go program finds the zones of the Go installation it was built with.
- **The way around:** Import the data: `import _ "time/tzdata"`. Setting `ZONEINFO` or `GOROOT` works too.
- **The entry:** https://go2cs.net/KnownIssues.html#on-windows-timeloadlocation-finds-no-time-zone-unless-the-program-brings-the-zone-data

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The conversion knows its GOROOT and could record it. -->

### 51. recvmsg / sendmsg through x/sys/unix panic: "cannot be copied to native memory independently"

- **What you see:** On Linux, a `unix.Msghdr` and the `Iovec` it names in one struct, or two headers over one buffer list in descending order, end the program.
- **The way around:** Allocate the header and the buffer list as separate variables, and give the messages their lists in ascending order.
- **The entry:** https://go2cs.net/KnownIssues.html#linux-message-header-beside-its-buffer-list

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: Two arrangements are left of a copy that otherwise works. -->

### 52. (*abi.MapType)(unsafe.Pointer(&t.Size_)) panics with "invalid prefix downcast"

- **What you see:** A map's `internal/abi` type descriptor, read from the address of its first field, panics. No Go source is known to do this.
- **The way around:** Convert `t` itself: `(*abi.MapType)(unsafe.Pointer(t))`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-maps-type-descriptor-read-from-its-first-fields-address-panics

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: One missing case in one conversion. -->

### 53. A nil unsafe.Pointer variable panics in a closure when its address is taken

- **What you see:** `var up unsafe.Pointer; p := &up; isNil := func() bool { return up == nil }`: the call of `isNil` panics with a nil dereference. Go returns true.
- **The way around:** Use the pointer in the func literal: `*p == nil`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-nil-unsafe-pointer-variable-panics-in-a-closure-when-its-address-is-taken

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The read of the captured variable is written with a nil check meant for a pointer to it. -->

### 54. NotImplementedException: getg from github.com/petermattis/goid (lazygit, go-deadlock)

- **What you see:** The first call of `goid.Get` ends the program. `lazygit` calls it when it opens its screen, and `go-deadlock` at the first `Lock`. The conversion warns with `GO2CS2012`.
- **The way around:** Copy the module, let `Get` return `getSlow()`, and use a `replace` line; the entry has the steps.
- **The entry:** https://go2cs.net/KnownIssues.html#a-program-stops-in-goid-get-with-no-implementation-reached-this-compilation

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: The function is assembly, and the module has a way in plain Go that could be taken instead. -->

### 55. reflect.Set: value of type int is not assignable to type main.Any, for type Any interface{}

- **What you see:** `reflect.New(field.Type).Elem().Set(v)` panics when the field's type is a defined empty interface. `Convert`, `MapOf` and `SliceOf` refuse the type too. `encoding/json` is right.
- **The way around:** Declare the type as an alias, `type Any = interface{}`, or set the field itself.
- **The entry:** https://go2cs.net/KnownIssues.html#reflect-new-of-a-field-whose-type-is-a-defined-empty-interface

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **quick**.
<!-- why quick: `reflect` takes the type for an interface that nothing implements; it has no methods, so everything does. -->

### 56. etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length

- **What you see:** A program that maps more than about 2 GB of a file into one `[]byte` panics. etcd's server maps 10 GB by default, and bbolt cannot open a database of more than 1 GB.
- **The way around:** Start etcd's server with `--quota-backend-bytes=970000000` or less. Keep a bbolt database below 1 GB.
- **The entry:** https://go2cs.net/KnownIssues.html#mapping-over-2-gb

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A .NET span holds at most about 2 billion elements. -->

### 57. x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"

- **What you see:** A call of `golang.org/x/sys/unix` that returns a socket address panics, and so does `ReadFrom` of `x/net`'s `ipv4.PacketConn` and `ipv6.PacketConn`. On Windows, `(*windows.Tokenprivileges)(unsafe.Pointer(&b[0]))` fails for the same reason.
- **The way around:** Use `ReadBatch` with one message in `x/net`, or the function of the same name in the standard `syscall` package. For a struct over bytes, read its fields one by one.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#on-linux-reading-a-socket-address-through-golang-org-x-sys-panics
  - https://go2cs.net/KnownIssues.html#a-struct-with-an-array-field-that-is-addressed-cannot-be-read-over-a-byte-slice

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The package takes the address of the array, so its elements are kept outside the struct. -->

### 58. Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)

- **What you see:** `(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), i*8))` over a `[3][4]int` panics from `i` 4 on: `a *int that pointer arithmetic moved outside the Go array or variable it was made from`. `unsafe.Slice(&m[0][0], 12)` is refused too. One form, through a `uintptr`, can write outside the array in silence.
- **The way around:** Declare the storage as one array, `[3 * 4]int`, or walk it row by row. Reach a field from the struct with `unsafe.Offsetof`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written
  - https://go2cs.net/KnownIssues.html#unsafe-slice-outside-a-slice-or-array-of-its-element-type-is-refused-for-some-elements

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Every array has storage of its own. -->

### 59. An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"

- **What you see:** `p := (*[4]byte)(unsafe.Pointer(&b[2]))` converts, and `p[0]` panics when `b` is a view of other memory. So do a kept `(*[1 << 29]uint16)(unsafe.Pointer(&data[0]))` when it is sliced, and such a view passed to a function of another package.
- **The way around:** Use a slice: `b[:4:4]`, or `unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), n)`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-pointer-to-an-array-over-the-bytes-of-another-value-is-refused
  - https://go2cs.net/KnownIssues.html#a-large-array-pointer-over-a-slice-of-another-type-kept-in-a-variable-cannot-be-sliced
  - https://go2cs.net/KnownIssues.html#a-same-type-array-view-of-a-struct-field-has-three-limits
  - https://go2cs.net/KnownIssues.html#an-array-view-passed-to-a-parameter-is-read-in-place-only-within-its-own-package

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A Go array is a .NET array here, and other memory holds none. -->

### 60. A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics

- **What you see:** `*(*[]*B)(unsafe.Pointer(&as))` panics with `dereference of a managed pointer with no address`, also when `A` and `B` have the same fields. So does a whole struct read as another whose pointer field has another defined type.
- **The way around:** Build the other slice or map in a loop, and copy a struct's fields by name.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-slice-of-pointers-or-a-map-read-as-one-of-another-type-is-refused
  - https://go2cs.net/KnownIssues.html#a-struct-viewed-as-another-struct-of-another-field-order-reads-only-its-scalars

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A .NET reference has one type. -->

### 61. [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"

- **What you see:** A miss in a `Cache[string, [3]int]` panics, and so does `reflect` where it is asked for the length of such a type. Some assertions, `v.(G[[3]int])` for one, accept an array of another length **in silence**. `reflect.PointerTo(t)` of a `[]map[[2]int]string` is not equal to the type of its pointer, and two func types with an array in them can be unequal.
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
  - https://go2cs.net/KnownIssues.html#reflect-pointerto-of-a-type-that-holds-a-map-with-an-array-key-is-not-the-type-of-its-pointer

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has one type for every `[N]T`. The planned cure puts the length in the type. -->

### 62. A package variable whose initializer starts a goroutine and waits for it hangs

- **What you see:** `var ready = start()` never returns when `start` reaches the goroutine through an interface method, a func variable or a func in a struct, and the goroutine reads a variable of the package. Packages used without a converted `main` also initialize in .NET's order. With tiered compilation turned off, a package whose `init` starts a goroutine and waits for it hangs too, as `client_golang`'s does.
- **The way around:** Do the work in `func init()`, and leave tiered compilation on.
- **The entry:** https://go2cs.net/KnownIssues.html#package-initialization-outside-the-standard-library

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item. Pinned by `TestInitChainKnownLimitShapes`.
<!-- why long: The converter follows direct calls only. -->

### 63. A few arm64 standard-library members throw when called

- **What you see:** On linux-arm64 and osx-arm64, members that Go writes in assembly, such as `getisar0` in `internal/cpu`, have no body and throw. All are internal to the standard library.
- **The way around:** Do not call them. If your program reaches one, report the call path.
- **The entry:** https://go2cs.net/KnownIssues.html#on-linux-arm64-15-standard-library-members-throw-when-called

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Belongs to the assembly work already on the Roadmap. -->

### 64. Windows: var p *T filled by a system call cannot be read (AccessViolationException; wincred, go-keyring)

- **What you see:** `syscall.SyscallN(addr, uintptr(unsafe.Pointer(&p)))` succeeds, and then reading `p.Field` is a nil dereference or ends the program with a .NET error that `recover` does not catch. `github.com/danieljoos/wincred` does this.
- **The way around:** Receive the address in a `uintptr` and convert it after the call.
- **The entry:** https://go2cs.net/KnownIssues.html#a-pointer-variable-that-a-windows-call-fills-with-an-address-cannot-be-read

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A Go pointer is a .NET object, and Windows writes a plain address over the reference to it. -->

### 65. posix_spawn seam: SysProcAttr.Setctty is not supported (creack/pty, etcd's expect), and Credential, Chroot, Pdeathsig

- **What you see:** On Linux and macOS, `cmd.Start` returns this error and starts nothing. `pty.Start` of `github.com/creack/pty` asks for it. `Setpgid` and `Setsid` work.
- **The way around:** Use `pty.StartWithAttrs(cmd, size, &syscall.SysProcAttr{Setsid: true})`; the command then has no controlling terminal. The entry has a way for the other fields on Linux.
- **The entry:** https://go2cs.net/KnownIssues.html#a-command-started-on-a-terminal-of-its-own-is-refused

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: .NET cannot go on in a forked process, and `posix_spawn` has no form of these requests. -->

### 66. Windows: fsnotify v1.9 or older panics at its first event (slice header not committed)

- **What you see:** A program that watches files stops at the first change, on fsnotify's own goroutine, so it cannot recover. `viper` often brings the module in.
- **The way around:** Update it before you convert: `go get github.com/fsnotify/fsnotify@v1.10.1`.
- **The entry:** https://go2cs.net/KnownIssues.html#on-windows-fsnotify-v19-or-older-stops-at-its-first-event

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: A slice of one element type over an array of another has no form in .NET; the newer version does not ask for it. -->

### 67. errors.As panics on a variable that starts as a copy of a type parameter's value

- **What you see:** In `func find[E failure](like E, err error)`, given a pointer, `e := like` and then `errors.As(err, &e)` panics with `errors: *target must be interface or implement error`.
- **The way around:** Declare the variable without the value: `var e E`.
- **The entry:** https://go2cs.net/KnownIssues.html#errors-as-panics-on-a-copy-of-a-type-parameters-value

Labels: `known-limitation`, `behavior-difference`. Kind: `runtime`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry gives no cause yet. -->

## Build: the conversion refuses it, or the C# does not build

### 68. CS1501 "No overload for method": a struct that embeds two pointers and another package's type

- **What you see:** `type T struct { *A; lib.Str; *B }` does not build when a `T` is converted to an interface whose method comes from inside `*B`.
- **The way around:** Declare the method on `T`: `func (t T) Dec() string { return t.B.Dec() }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-that-embeds-two-pointers-and-another-packages-type-may-not-convert-to-an-interface

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The generated forward goes to the wrong embed. -->

### 69. CS0111: an interface with unexported methods of one name from two packages

- **What you see:** `type Both interface { lib.A; Sealer }`, where each has its own unexported `seal`, does not build: CS0111.
- **The way around:** Give the method in your package another name.
- **The entry:** https://go2cs.net/KnownIssues.html#an-interface-with-unexported-methods-of-one-name-from-two-packages-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The package has to become part of the name, as it is in Go. -->

### 70. A package in a folder named ..._test is left out of a -recurse conversion (CS0234 for whoever imports it)

- **What you see:** `k8s.io/client-go/kubernetes_test` and any other package whose import path ends in `_test` is not converted with its module, and nothing in the output says so. A program that imports it does not build: CS0234.
- **The way around:** Copy the module and rename the folder and the imports of it. `go list ./...` shows whether a module has one.
- **The entry:** https://go2cs.net/KnownIssues.html#a-package-whose-folder-name-ends-in-test-is-left-out-of-a-modules-conversion

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The path alone decides today; the package's own name and files would tell it from external tests. -->

### 71. CS0029 / CS1503: append(s, "x") in a generic function, where S is ~[]any

- **What you see:** `func more[S ~[]any](s S) S { return append(s, "x") }` does not build. A `byte` variable in place of the constant fails too.
- **The way around:** Convert the value: `append(s, any("x"))`.
- **The entry:** https://go2cs.net/KnownIssues.html#append-of-another-type-to-a-type-parameters-slice-of-interfaces

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The converter can write the conversion that the way around writes. -->

### 72. CS0030 / CS0029: map and channel values with type parameters ([M ~map[K]V], [C ~chan E])

- **What you see:** In a generic function, `return M(in)` for a `map[K]V`, `(chan E)(c)`, `(<-chan int)(c)` and a `select` on a `C` do not build.
- **The way around:** Convert at the call, where the type is concrete, or build the value with `make(M, len(in))` and a copy.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile
  - https://go2cs.net/KnownIssues.html#a-select-or-a-conversion-to-a-plain-channel-on-a-channel-type-parameter-does-not-compile
  - https://go2cs.net/KnownIssues.html#chan-type-parameter-to-directional-channel

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestMapAndChannelIntoTypeParameterKnownIssue`, `TestChanTypeParamSelectAndConversionPinned`.
<!-- why quick: Slices already have the factory that maps and channels need. -->

### 73. GO2CS2023: a defined type over another package's func or struct alias is refused

- **What you see:** `type DF lib.FA`, where `lib` has `type FA = func(int) bool`, stops the conversion. A struct alias does the same.
- **The way around:** Declare the type over the literal: `type DF func(int) bool`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-defined-type-over-another-packages-func-or-struct-alias-is-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestDefinedOverAliasTargetRefused`.
<!-- why quick: The declaration can be built from the type checker's answer instead of the syntax. -->

### 74. Two generic functions constrained by interfaces of one name from two packages do not build

- **What you see:** `kindOf[T aapi.Object]` beside `kindOf2[T bapi.Object]`, both packages named `api`, fails with a type `apiꓸObjectΔshape` that lacks a method.
- **The way around:** Declare the second constraint in your package: `type bObject interface{ bapi.Object }`.
- **The entry:** https://go2cs.net/KnownIssues.html#generic-functions-constrained-by-two-interfaces-of-one-name-do-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The helper's name has to come from the import path. -->

### 75. CS0246 with -tests: a _test package that converts one of the package's structs to its own

- **What you see:** `m := mine(chk.Named{N: "x"})` in a `_test` package can stop the test project from building.
- **The way around:** Copy the fields: `m := mine{N: v.N}`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-test-package-that-converts-the-packages-struct-to-its-own-may-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: One name has to be written in full. -->

### 76. CS1929 / CS1950: a composite literal A{1, 2} of a type parameter [A ~[2]T]

- **What you see:** `A{1, 2}` in a generic function whose type parameter is an array type does not build.
- **The way around:** Declare and assign: `var a A; a[0], a[1] = 1, 2`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-composite-literal-of-a-type-parameter-array-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The converter can write the workaround itself. -->

### 77. CS1929 on Assign: storing an array into another package's struct (unix.IPMreqn)

- **What you see:** `m.Multiaddr = arr` does not build for a struct whose package holds its arrays inline, such as `golang.org/x/sys/unix`'s `IPMreqn`.
- **The way around:** Store a literal, or `copy(m.Multiaddr[:], arr[:])`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestInlineArrayForeignNonLiteralStorePinned`.
<!-- why quick: The inline array types lack two members. -->

### 78. CS8761: p == nil on a type parameter of mixed kinds ([T ~*int | ~[]int])

- **What you see:** Comparing such a type parameter with `nil` does not build.
- **The way around:** Write one function for the pointer types and one for the slice types.
- **The entry:** https://go2cs.net/KnownIssues.html#a-nil-compare-on-a-type-parameter-of-mixed-nilable-kinds-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestMixedNilableTypeSetNilCompareKnownIssuePinned`.
<!-- why quick: One run-time nil test for mixed sets. -->

### 79. GO2CS2018: a constant compared with a complex type parameter that also lists a string

- **What you see:** `v == 1` is refused where the constraint is `interface{ ~complex128 | ~string; Cplx }`, although only the complex type is left.
- **The way around:** List only the numeric types in the constraint.
- **The entry:** https://go2cs.net/KnownIssues.html#a-constant-meeting-a-complex-type-parameter-is-not-converted

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestComplexConstantComparisonRefused`.
<!-- why quick: The converter has to intersect the constraint's lines, as Go does. -->

### 80. CS0104 / CS0539: a type named like a .NET or go2cs one (List, Stack, error, string)

- **What you see:** `type lists []List[int]` in a test file, `type error interface{...}` and `type string []byte` can stop the build with an ambiguous reference.
- **The way around:** Give the type another name, `ItemList` or `failure`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#generic-element-named-like-a-net-generic-type
  - https://go2cs.net/KnownIssues.html#a-type-named-error-or-string-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The generated files have to write these names in full. -->

### 81. CS1503 / CS0030: all("x", "") for a variadic parameter of your own string type (v ...Name)

- **What you see:** With `type Name string` and `func all(v ...Name)`, `all("x", "")` and `all("x", "a"+"b")` do not build. The first value may be either of them.
- **The way around:** Convert the value, `all("x", Name(""))`, or name it: `const none = ""` and then `all("x", none)`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-variadic-parameter-of-your-own-string-type-does-not-take-an-empty-string-after-the-first-value

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The first value and a named constant are already right; the values after the first need the same conversion. -->

### 82. CS0102: a generic struct that promotes a field named like its type parameter (T)

- **What you see:** `type Text struct{ T string }` and `type Pair[T any] struct { Held T; Text }` do not build: CS0102, "already contains a definition for 'T'".
- **The way around:** Give the type parameter another name: `type Pair[E any] struct { Held E; Text }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-struct-that-promotes-a-field-named-like-its-type-parameter

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: A field `T` that the struct itself declares already builds; the promoted one needs the same. -->

### 83. CS1061 / CS1929: a method value l.Set of a type declared inside a function

- **What you see:** With `type local base` inside `main`, `f := l.Set` does not build when `Set` is promoted from an embedded field. The call `l.Set(1)` does.
- **The way around:** Declare the type at package level, or write `f := func(v int) { l.Set(v) }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-method-value-of-a-method-a-generic-or-function-local-defined-type-promotes-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestLocalDefinedMethodValueKnownIssuePinned`.
<!-- why quick: Package-level types already have the entries. -->

### 84. CS0411: a method value (*p).Set inside a pointer-receiver method

- **What you see:** `f := (*p).Set` does not build when the method uses its receiver `p` only through `*p`.
- **The way around:** Write the implicit form: `f := p.Set`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-method-value-off-a-dereferenced-pointer-receiver-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**. Pinned by `TestDerefReceiverMethodValueKnownIssuePinned`.
<!-- why quick: The converter chooses the wrong receiver form for the method. -->

### 85. CS1503: s[i] with a uint64 or int64 index, and s in a literal, where s is a type parameter S ~[]E

- **What you see:** `func at[S ~[]E, E any](s S, i uint64) E { return s[i] }` does not build, and neither does `box[E]{v: s}` with a field `v []E`.
- **The way around:** Convert: `s[int(i)]`, and `box[E]{v: []E(s)}`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-slice-type-parameter-indexed-by-a-wide-integer-or-put-in-a-literal

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The conversion that works for an assignment and an argument has to be written in these places too. -->

### 86. CS1061 stmtNode: a struct that embeds *ast.LabeledStmt (built with 1.26.11.1)

- **What you see:** `type marked struct{ *ast.LabeledStmt; n int }` stops the C# build. It takes a field named like its own interface type, where that interface has an unexported method.
- **The way around:** Give the field a name: `stmt *ast.LabeledStmt`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-that-embeds-astlabeledstmt-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: One shape of the generated method, and 1.26.11.1 built it. -->

### 87. CS0234 'arrays' does not exist in the namespace 'go.go': inline arrays beside go.uber.org or go.opentelemetry.io

- **What you see:** A package that converts a struct with an array through `unsafe.Pointer` does not build when a package under a `go.` domain is among its dependencies, as pebble v1's `batchskl` with OpenTelemetry.
- **The way around:** Turn the rule off for the package: `-inline-arrays=-example.com/m/skl`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-package-that-holds-arrays-inline-and-imports-a-package-whose-path-begins-with-go-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The generated file has to name go2cs's own namespace from the root. -->

### 88. CS0311: show(&APIError{}) for func show[T error](e T)

- **What you see:** A generic function whose constraint is the built-in `error`, and which uses the value as an error, does not take a pointer. `errors.AsType[*APIError](err)` builds.
- **The way around:** Call it as `show[error](&APIError{})`, or name the constraint: `type failure interface{ error }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-function-with-the-constraint-error-does-not-take-a-pointer

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: Every other interface has the generated type through which a pointer meets it; `error` needs one. -->

### 89. CS1041 / CS1002: a promoted method or field of a struct from a package named params, event, base or lock (go-ethereum)

- **What you see:** `config.Add("x")` and `&config.Forks`, for `type ClientConfig struct{ ChainConfig }` in a package named by a C# keyword, stop the build with a syntax error.
- **The way around:** Give the import another name: `import cfg "example.com/m/params"`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-promoted-method-or-field-of-a-struct-from-a-package-named-like-a-c-keyword-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The package's name needs its `@` in one more position. -->

### 90. Unresolved dynamic type: two local unnamed structs that hold equal unnamed structs (gh)

- **What you see:** `var a struct{ Removed struct{ Item struct{ node } } }` beside `var b struct{ Added struct{ Item struct{ node } } }`, and `&b.Added.Item.node`, stop the conversion. The GitHub command line `gh` has one such place.
- **The way around:** Name the inner structs.
- **The entry:** https://go2cs.net/KnownIssues.html#two-local-structs-with-equal-unnamed-structs-inside-can-stop-the-conversion

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The second variable shares the first one's inner type, and the names below it are not looked up there. -->

### 91. CS0103 for &r[1].mid.n: a field behind an embedded pointer, in an element of a local array

- **What you see:** With `type Mid struct{ *Base }`, `type Item struct{ mid Mid }` and `r` a local `[2]Item`, `p := &r[1].mid.n` does not build.
- **The way around:** Name the embedded pointer, `&r[1].mid.Base.n`, or take the element first.
- **The entry:** https://go2cs.net/KnownIssues.html#address-of-a-field-behind-an-embedded-pointer-in-an-array-element

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The address needs only the embedded pointer; the code still names a heap place for the array that it did not make. -->

### 92. CS0030 or CS1503 in package_info.cs: two packages of one name, one of them under another name or by a dot import

- **What you see:** One package uses `one/stats` and `two/stats`. The build stops where no file gives the name `stats` to either of them, or where one file has a dot import of the second. The entry shows both programs.
- **The way around:** Import the first package in the file that converts its value, and name the type there; for the dot import, import one of the two under another name.
- **The entry:** https://go2cs.net/KnownIssues.html#two-packages-of-one-name-one-under-another-name-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: Files that import both under one name already get full names; these two forms have to be found too. -->

### 93. CS1739 'Δnil': a field named nil in a literal without its type, in another package's generic slice or map

- **What you see:** An element `{nil: nil}` in a `lib.List[rec]`, with `type rec struct{ nil int }`, `type List[T any] []T` in `lib` and a variable named `nil`, does not build.
- **The way around:** Write the element's type: `lib.List[rec]{rec{nil: nil}}`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-field-named-nil-in-a-literal-with-its-type-left-out-inside-a-generic-slice-or-map-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: The names are given before the other package is read, so the element is not known to be a struct. -->

### 94. NU1101 go.runtime.cgo: a program that imports runtime/cgo without C code (cgo.NewHandle)

- **What you see:** The program converts, and `dotnet build` does not find the package `go.runtime.cgo`. A blank import does the same.
- **The way around:** Remove a blank import; in place of `cgo.Handle`, keep the values in a `sync.Map` of your own.
- **The entry:** https://go2cs.net/KnownIssues.html#a-program-that-imports-runtime-cgo-and-has-no-c-code-does-not-restore

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: `Handle` is plain Go over a map; it could be converted, or the import refused by name. -->

### 95. GO2CS0010: go with a pointer method of another package's struct that is a field or an embed

- **What you see:** `go s.P.Stop()`, with `type Station struct{ P lib.Pump }` and a short pointer method `Stop` without a result, stops the build. So does `go l.Stop()` with `lib.Pump` embedded by value.
- **The way around:** Put the call in a function literal: `go func() { s.P.Stop() }()`.
- **The entry:** https://go2cs.net/KnownIssues.html#go-with-another-packages-pointer-method-on-a-field-or-an-embed-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **quick**.
<!-- why quick: One generator reads the call before another one has added the property that it names. -->

### 96. CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })

- **What you see:** With `type Outer struct{ Gen[string] }` in package `lib`, `o.Get()` and the method value `o.Get` on a `lib.Outer` do not build in your package: CS0411 or CS1929. For a method with a pointer receiver only the method value fails: CS1061.
- **The way around:** Name the embed: `o.Gen.Get()`, `f := o.Gen.Tag`.
- **The entry:** https://go2cs.net/KnownIssues.html#another-packages-struct-that-embeds-a-generic-struct-does-not-give-all-its-methods

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The entry names no cause, and a value receiver and a pointer receiver fail in different forms. -->

### 97. NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion

- **What you see:** A C# project that references a module converted with plain `-recurse` stops with `NETSDK1004: Assets file ... not found`, or now and then with `MSB4018: The "GenerateDepsFile" task failed unexpectedly`. A solution file that lists the converted projects does the same, and can also stop with CS0234 or CS0246. Conversions made with `-recurse=nuget` are not affected.
- **The way around:** Name the platform for the whole build: `dotnet build MyApp.csproj -c Release -p:GoTargetOS=linux -p:GoTargetArch=amd64`. The two flags work for a solution too.
- **The entry:** https://go2cs.net/KnownIssues.html#a-c-project-that-references-a-local-conversion-can-build-the-standard-library-twice

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The library's own default is Windows, and .NET gives your project references to the library that do not name the platform. -->

### 98. GO2CS2025: a constraint with a func type beside a method or another type is refused

- **What you see:** `[F interface{ ~func() int; M() }]`, a union such as `int | func()`, and `~func(struct{ N int })` stop the conversion. So does `_, f = two()` with `f` of a type parameter over a func type.
- **The way around:** Take the func type itself as the parameter. For several values, declare them with `:=` first and assign after.
- **The entry:** https://go2cs.net/KnownIssues.html#func-type-parameter-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestFuncTypeParamRefused`.
<!-- why long: A C# delegate has no methods of its own and shares no constraint with another type. -->

### 99. GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)

- **What you see:** The idiom converts, except where the type is another package's unexported one, where the constraint names `PT` itself (`Next() PT`), and where a method of a generic type calls through it. A generic interface used only as a constraint, met at a pointer, is refused or fails with CS0311.
- **The way around:** Use a named type of the package that declares the method, write the operation as a generic function, or take the interface as the parameter's type.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#three-uses-of-the-pointer-method-constraint-idiom-are-refused
  - https://go2cs.net/KnownIssues.html#value-holder-of-a-generic-interface-at-a-pointer

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestShapeWitnessConstraintOnlyInterfaceKnownIssue`.
<!-- why long: C# asks the type to declare that it meets the constraint. -->

### 100. CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint

- **What you see:** `hours(3 * time.Second)` with `[T interface{ ~int64; String() string }]` does not build, and neither do some calls of another package's generic with such a value, or some calls that pass an interface value where the constraint has `comparable` too.
- **The way around:** Declare a type of your own over it with the method: `type seconds time.Duration`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build
  - https://go2cs.net/KnownIssues.html#a-constraint-with-a-method-and-a-type-term-does-not-compile

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestForeignValueConstraintOpenShapes`, `TestApproxConstraintOpenShapesPinned`, `TestForwardedInlineLiftNamingAnotherParameterPinned`.
<!-- why long: A C# struct can implement an interface only in its own assembly. -->

### 101. CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter

- **What you see:** With `type Marker[U any] interface{ Name() string }`, the call `NameOf(Far[int]{...}, 1)` of `func NameOf[T Marker[U], U any](t T, u U)` does not build. Nor does a package that names a type at one generic struct twice, once with the struct's own type argument for `Marker` and once with another, when the struct has the method through another package's embed.
- **The way around:** Write the type arguments in the call, `NameOf[Far[int], int](Far[int]{...}, 1)`, or declare the method on the struct.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-struct-used-for-a-constraint-whose-methods-leave-out-its-type-parameter-may-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The call is one wrong name in a record; the other case needs two implementations that C# does not allow on one struct. -->

### 102. CS1003 / CS0030: T{X: 5}, and conversions of a type parameter over a struct to an unnamed struct or one with an array

- **What you see:** In `[T ~struct{ X, Y int }]`, the literal `T{X: 5}` and the conversion `struct{ X, Y int }(v)` do not build, and neither does a conversion to or from a named struct that holds an array. `point(v)` and `T(p)` with a named struct without an array build.
- **The way around:** Name the struct and convert a literal of it: `T(point{X: 5})`. With an array, write the function for the struct type and convert at the call.
- **The entry:** https://go2cs.net/KnownIssues.html#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: An unnamed struct can be another C# type at each place it is written, and an array would be shared where Go copies it. -->

### 103. Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)

- **What you see:** `type pair = struct{ K K; V V }` inside `func f[K comparable, V any]`, `type G[T any] map[string]struct{ V T }`, `A[T](struct{ V T }{v})` and `type BS = Box[struct{ X int }]` are refused or do not build.
- **The way around:** Declare the struct at package level as a named generic type, `type pair[K comparable, V any] struct{ K K; V V }`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-generic-shapes-declared-inside-a-function-do-not-build
  - https://go2cs.net/KnownIssues.html#an-anonymous-struct-or-interface-over-a-type-parameter-is-refused
  - https://go2cs.net/KnownIssues.html#a-struct-conversion-to-or-from-an-unnamed-struct-inside-a-generic-function-does-not-build
  - https://go2cs.net/KnownIssues.html#alias-anonymous-struct-type-argument

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericLiftKnownIssuesArePinned`, `TestKnownIssueDefinedComponentLiftRefusalsPinned`, `TestKnownIssueGenericLocalComponentEmissionPinned`, `TestKnownIssueAliasAnonStructTypeArgumentRefusedPinned`.
<!-- why long: The C# name for an anonymous type has to carry type parameters everywhere. -->

### 104. CS0246 / CS0266: returning a value as a generic interface from a generic function

- **What you see:** `func f[T any]() Option[T] { return Some[int]{3} }` does not build, nor does one generic type converted to `Named[A]` in one function and `Named[B]` in another.
- **The way around:** Embed the value in a struct type of your own, `type someInt struct{ Some[int] }`, and return that.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build
  - https://go2cs.net/KnownIssues.html#a-generic-type-converted-to-one-generic-interface-by-two-choices-of-its-type-parameters-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericInterfaceRecordWithTwoChoicesRecordsNeither`.
<!-- why long: One generated class serves one choice of parameters. -->

### 105. Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)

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

### 106. GO2CS2021: a struct that reaches itself through a generic type is refused

- **What you see:** `type B struct{ kids Wrap[A] }`, where `A` holds a `B`, stops the conversion. A blank field that closes a cycle does too.
- **The way around:** Make one link a pointer, `kids *Wrap[A]`, or hold the slice directly, `kids []A`.
- **The entry:** https://go2cs.net/KnownIssues.html#struct-load-cycle-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestStructLoadCycleRefused`.
<!-- why long: .NET's type loader refuses the type (dotnet/runtime#130068). -->

### 107. GO2CS2022: a generic named pointer type (type G[T any] *T) is refused

- **What you see:** `type G[T any] *T`, and `type pt *T` inside a generic function, stop the conversion.
- **The way around:** Use `*T` directly, or declare one pointer type for each type argument.
- **The entry:** https://go2cs.net/KnownIssues.html#generic-named-pointer-refused

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericNamedPointerRefused`.
<!-- why long: The converter, the generator and reflection each need the generic form. -->

### 108. GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface

- **What you see:** `type Gen[V any] Lookup[string, V]` stops the conversion. For a type that is not generic, `reflect.TypeFor[Limiter]().Name()` gives the interface's name **in silence**.
- **The way around:** Declare a generic alias, `type Gen[V any] = Lookup[string, V]`. For the name, use an interface literal: `type Limiter interface{ TypedLimiter[any] }`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#generic-defined-interface-refused
  - https://go2cs.net/KnownIssues.html#defined-interface-reflect-name

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestGenericDefinedInterfaceRefused`.
<!-- why long: Such a type is a C# alias, which has no parameters and no name of its own. -->

### 109. CS0121 / CS0019 / CS0314: constraints that mix a method with cmp.Ordered, *T or comparable

- **What you see:** `slices.Sort(xs)` in `func sorted[T interface{ cmp.Ordered; fmt.Stringer }](xs []T)` does not build. A constraint with a `*T` or `comparable` and two interfaces that list one method does not either.
- **The way around:** Ask for the method alone and pass the comparison: `compare func(a, b T) int`.
- **The entry:** https://go2cs.net/KnownIssues.html#constraints-that-mix-methods-with-types-can-fail-to-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has no one constraint for the operators and the methods together. -->

### 110. CS1503 / CS0030: [4]byte(t) and T(a) for a type parameter T ~[4]byte

- **What you see:** In a generic function with `[T ~[4]byte]`, neither conversion between `T` and the array builds.
- **The way around:** Copy the elements into a declared value: `var a [4]byte; for i, x := range t { a[i] = x }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-conversion-between-a-type-parameter-and-its-array-type-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: C# has no conversion between a type parameter and its array. -->

### 111. CS0527: a constraint that is an array type with no tilde, interface{ [4]byte }

- **What you see:** `type Quad interface{ [4]byte }` does not build as a constraint. `~[4]byte`, a slice, a map and a func do.
- **The way around:** Write `interface{ ~[4]byte }`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-constraint-that-is-an-array-type-with-no-tilde-does-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item. Pinned by `TestAnArrayAloneInAConstraintIsNoTerm`.
<!-- why long: It is left so on purpose: a zero value of such a type parameter would be an array of length 0, so the array lengths come first. -->

### 112. Modules that do not convert or build yet: the MCP go-sdk, goccy/go-json, golang-set v2, bun

- **What you see:** `github.com/modelcontextprotocol/go-sdk` is refused with `GO2CS2013` and `github.com/goccy/go-json` with `GO2CS2027`, and with it the Azure SDK's `azblob` from v1.8.1 on. `github.com/deckarep/golang-set/v2` stops the build with `GO2CS0003`, and `uptrace/bun` with CS0311 in `migrate`; bun also panics at its first query.
- **The way around:** For golang-set, version 1 builds; for `azblob`, use v1.8.0. For the others the entry says who is affected.
- **The entry:** https://go2cs.net/KnownIssues.html#some-widely-used-modules-do-not-convert-yet

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Four modules with four causes. -->

### 113. Three shapes of sigs.k8s.io/controller-runtime do not build (CS0103, CS1929, CS0234)

- **What you see:** A type named `not`, `from`, `partial` or `where`; a method of a third package behind an embedded pointer to another package's struct; and a generic type's argument from `k8s.io` in a module below `sigs.k8s.io`. 55 of the 72 converted packages build.
- **The way around:** In your own code: another name for the type, the method declared on the outer struct, or the conversion inside a generic function.
- **The entry:** https://go2cs.net/KnownIssues.html#three-shapes-that-controller-runtime-uses-do-not-build

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Three causes, each small; the module needs all of them. -->

### 114. CS1503 'method group': Wrap(Create) for func Wrap[B Backend](f func(n string) B), with a pointer (restic)

- **What you see:** A generic function that takes a func returning its type parameter does not build when the type argument is a pointer and the func has a parameter. `func() B` builds, and so does a type argument that is not a pointer.
- **The way around:** Pass a func literal that returns the interface: `Wrap(func(n string) Backend { return Create(n) })`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-generic-function-given-a-func-that-returns-its-type-parameter-may-not-build-at-a-pointer

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The func's result has to be wrapped in the class that meets the constraint, for every form of the func. -->

### 115. CS0029 or CS1056 '«': another package's interface method that writes an unnamed struct out

- **What you see:** `lib` has `type Face interface{ Get() struct{ A int } }`. A type of your package with that method does not build as a `lib.Face`, and neither does your `Box[T lib.Face]` with a pointer as its type argument.
- **The way around:** Name the struct with an alias in the interface's package, `type Un = struct{ A int }`, and use it in the method and in the types that have it.
- **The entry:** https://go2cs.net/KnownIssues.html#an-interface-method-that-writes-an-unnamed-struct-out-does-not-build-in-every-package

Labels: `known-limitation`, `conversion`. Kind: `build`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Each package gives an unnamed struct a C# type of its own. -->

## Native AOT

### 116. Native AOT: a type assertion panics "cannot close method Lock of main.cache[string,int]"

- **What you see:** In a Native AOT program, `any(&c).(sync.Locker)` panics for a generic struct that embeds a `sync.Mutex`. `reflect.Type.Implements` and `MethodByName` do too.
- **The way around:** Convert where the type is known, `var l sync.Locker = &c`, or publish without Native AOT.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-a-type-assertion-can-panic-for-a-method-a-generic-struct-promotes

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **quick**.
<!-- why quick: The promoted methods are missing from a table that go2cs already writes. -->

### 117. Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)

- **What you see:** With `type box[T any] struct { lib.V; value T }`, an assertion of `&box[string]{}` to `lib.Sealed`, which has an unexported method, panics with `this Native AOT program holds no compiled code for the types this operation needs`. Go and the JIT answer true.
- **The way around:** Convert such a pointer to the interface once in the program's code, for each type argument: `var _ lib.Sealed = &box[string]{}` at package level.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-an-assertion-to-another-packages-sealed-interface-can-panic-for-a-pointer-to-a-generic-struct

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Native AOT compiles the generic adapter only for the type arguments that the program's code names. -->

### 118. Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)

- **What you see:** A program published with Native AOT for Windows stops at its start when an `init` function or a package variable's initializer calls `syscall.NewCallback`. `modernc.org/libc` does, so a program that uses `modernc.org/sqlite` stops too. On the JIT it works.
- **The way around:** Publish without Native AOT, or make the callback on first use, from `main` or from a function it calls.
- **The entry:** https://go2cs.net/KnownIssues.html#package-initialization-outside-the-standard-library

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The library's initializer runs before the one that registers the callback's native code. -->

### 119. Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type

- **What you see:** `decode[page](s)`, a generic function that calls `json.Unmarshal(..., &v)`, panics with `this Native AOT program holds no compiled code for the types this operation needs` when `page` has a `map[string][]item` field. `encoding/gob`, `encoding/xml`, `reflect.New` and json-iterator do too, for some shapes.
- **The way around:** Declare the type once as an interface value in the package that defines it: `var _ any = page{}`.
- **The entry:** https://go2cs.net/KnownIssues.html#under-native-aot-a-generic-decode-reflectnew-and-json-iterator-can-panic-for-a-slice-of-your-own-type

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: go2cs-gen finds the types in the package's own source, and in a generic function the type is still `T`. A part of it is cured on a branch for after 1.26.12.1. -->

### 120. Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time

- **What you see:** `reflect.MakeMap(reflect.MapOf(k, v))` and its kin panic with `this Native AOT program holds no compiled code for the types this operation needs` when nothing in the program uses the type.
- **The way around:** Use the type once in the program, `map[K]V{}` or `var f func(int8) int16`, or publish without Native AOT.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time
  - https://go2cs.net/KnownIssues.html#under-native-aot-reflectmakefunc-panics-for-a-func-type-that-only-reflectfuncof-built

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: Native AOT cannot create a generic type over value types at run time. -->

### 121. Native AOT publish is slow and the executable is large

- **What you see:** The README walkthrough's program took about 18 minutes to publish with the 1.26.11.1 packages, as a file of about 150 MB. With 1.26.12.1 the publish is several times faster and the file is larger; the async twins add about 6%.
- **The way around:** Use the default `dotnet publish` (ReadyToRun). [Tuning](https://go2cs.net/Tuning.html#native-aot-method-body-folding) lists the Native AOT settings.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large
  - https://go2cs.net/KnownIssues.html#native-aot-async-twins-size

Labels: `known-limitation`, `behavior-difference`. Kind: `native`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The packages have to become trimmable. Already on the Roadmap. -->

## Goroutines and threads

### 122. Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS

- **What you see:** Each goroutine is a thread by default. A program ends at about 16,000 goroutines alive on Linux, and at about 2,000 to 3,000 on macOS.
- **The way around:** Bound the goroutines with a worker pool, or try the experimental M:N scheduler: build with twins and run with `GO2CS_MN=1`.
- **The entries:**
  - https://go2cs.net/KnownIssues.html#on-linux-a-program-with-more-than-about-16000-goroutines-alive-ends
  - https://go2cs.net/KnownIssues.html#on-macos-a-go-statement-past-the-systems-thread-limit-ends-the-program
  - https://go2cs.net/KnownIssues.html#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them

Labels: `known-limitation`, `behavior-difference`. Kind: `scheduler`. Judgement: **long**, so also a Roadmap item.
<!-- why long: The cure is the M:N scheduler on by default. -->

## Performance

### 123. A map with interface keys gets very slow with many NaN keys

- **What you see:** 40,000 inserts of `m[any(math.NaN())]` take seconds. Go takes milliseconds.
- **The way around:** Test with `math.IsNaN` before you store, or key the map by `float64`.
- **The entry:** https://go2cs.net/KnownIssues.html#a-map-with-interface-keys-that-holds-many-nan-keys-is-slow

Labels: `known-limitation`, `behavior-difference`. Kind: `performance`. Judgement: **quick**.
<!-- why quick: Go gives each NaN a random hash; `map[float64]V` already does. -->

### 124. uintptr(unsafe.Pointer(&b[0])) in a hot loop gets slower with each pass (gorilla/websocket masking)

- **What you see:** Code that turns the address of one buffer element into a number many thousands of times, such as `gorilla/websocket`'s frame masking, runs many times slower than in Go.
- **The way around:** None is known.
- **The entry:** https://go2cs.net/KnownIssues.html#pinning-one-buffer-element-in-a-loop-is-slow

Labels: `known-limitation`, `behavior-difference`. Kind: `performance`. Judgement: **quick**.
<!-- why quick: The same pin can be used again instead of adding one. -->

### 125. The first TLS handshake in a process is slow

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
> - draft 4: uint32(f) of a negative float64 is 0, and a too large float, infinity or NaN converts to another integer than on amd64
> - draft 5: Two unnamed structs that embed local type aliases of one name are the same type
> - draft 6: %T of a generic type over a function-local type leaves out Go's ·1
> - draft 7: Types declared in a generic function are one type for every instantiation (pointer types, and types with their own type parameters)
> - draft 8: complex128 `xs[next()] /= b` in generic code gives NaN where Go gives Inf for a zero divisor
> - draft 9: A float32 constant written with a shift rounds differently from Go
> - draft 10: Method values of one method have different func pointers (reflect.ValueOf(t.M).Pointer())
> - draft 11: runtime.Caller reports the real file name after a //line comment (goyacc and other generated code)
> - draft 12: Taking the address of a promoted field through a nil embedded pointer panics late
> - draft 13: A blank array field prints as [] in a var declaration
> - draft 14: A converted program started with & in a shell script ignores kill -QUIT
> - draft 15: []interface{ mover } and []interface{ M(any) } are two types: an unnamed interface that embeds another
> - draft 16: The stack trace of a panic that ends the program stops at the first function with a defer
> - draft 17: A pointer to a struct that embeds type alias = over calls the embedded interface's method, not over's own
> - draft 18: %T of an anonymous struct leaves out the name of a field that is named as its type
> - draft 19: f[i], i = fn() stores a returned func in the element the new index names
> - draft 20: x, err = f() with an any x loses the type of a nil pointer: x == nil is true
> - draft 21: A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)
> - draft 22: fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go
> - draft 23: A copy of a used sync.WaitGroup shares its count
> - draft 24: Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)
> - draft 25: Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic
> - draft 26: The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)
> - draft 27: A uintptr of a Go variable: the pointer made from it is not equal to the original, and it is wrong after a garbage collection
> - draft 28: Pointers to an array and to its first element are unequal as unsafe.Pointer
> - draft 29: Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer
> - draft 30: reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)
> - draft 31: A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)
> - draft 32: Statement evaluation order: a variable read beside a call that changes it has its old value
> - draft 33: Variables have other values than in Go after an assignment that panicked and was recovered
> - draft 34: recover() stops a panic it should not, or returns nil when it should stop it
> - draft 35: runtime.Caller names the enclosing function inside a range-over-func loop with a defer
> - draft 36: Anonymous structs of two packages are two types to reflect and type assertions
> - draft 37: A generic function that takes a []*T as []N does not see writes to the slice during the call
> - draft 38: reflect2.TypeByName returns nil for every type
> - draft 39: reflect.Value.UnsafeAddr is not equal to uintptr(unsafe.Pointer(&x))
> - draft 40: A type assertion misses a method that another package's struct also has from an embedded interface
> - draft 41: a.(*struct{ X int }) and a.([]struct{ X int }) are false for a value that another package made
> - draft 42: list(&x).([]*T) is false: a slice, map or pointer that a generic function builds of a pointer type argument
> - draft 43: A nil pointer dereference whose value is not used does not panic: _ = *p as an early nil check
> - draft 44: An assertion misses a method that comes through another package's unexported embedded interface
> - draft 45: A struct that embeds a pointer to an alias calls a deeper embed's method through an interface
> - draft 46: Two embeds with the same method implement the interface when one is another package's func type
> - draft 47: reflect.TypeOf(v) == reflect.TypeFor[T]() is false where one side does not know an array's length
> - draft 48: case E: takes every type with the constraint's methods when E is given through a func's result
>
> **Runtime: a panic, a hang or an exit where Go goes on**
>
> - draft 49: goleak.VerifyNone panics with "Failed to parse stack trace"
> - draft 50: time.LoadLocation: "unknown time zone Europe/Berlin" on Windows
> - draft 51: recvmsg / sendmsg through x/sys/unix panic: "cannot be copied to native memory independently"
> - draft 52: (*abi.MapType)(unsafe.Pointer(&t.Size_)) panics with "invalid prefix downcast"
> - draft 53: A nil unsafe.Pointer variable panics in a closure when its address is taken
> - draft 54: NotImplementedException: getg from github.com/petermattis/goid (lazygit, go-deadlock)
> - draft 55: reflect.Set: value of type int is not assignable to type main.Any, for type Any interface{}
> - draft 56: etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length
> - draft 57: x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"
> - draft 58: Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)
> - draft 59: An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"
> - draft 60: A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics
> - draft 61: [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"
> - draft 62: A package variable whose initializer starts a goroutine and waits for it hangs
> - draft 63: A few arm64 standard-library members throw when called
> - draft 64: Windows: var p *T filled by a system call cannot be read (AccessViolationException; wincred, go-keyring)
> - draft 65: posix_spawn seam: SysProcAttr.Setctty is not supported (creack/pty, etcd's expect), and Credential, Chroot, Pdeathsig
> - draft 66: Windows: fsnotify v1.9 or older panics at its first event (slice header not committed)
> - draft 67: errors.As panics on a variable that starts as a copy of a type parameter's value
>
> **Build: the conversion refuses it, or the C# does not build**
>
> - draft 68: CS1501 "No overload for method": a struct that embeds two pointers and another package's type
> - draft 69: CS0111: an interface with unexported methods of one name from two packages
> - draft 70: A package in a folder named ..._test is left out of a -recurse conversion (CS0234 for whoever imports it)
> - draft 71: CS0029 / CS1503: append(s, "x") in a generic function, where S is ~[]any
> - draft 72: CS0030 / CS0029: map and channel values with type parameters ([M ~map[K]V], [C ~chan E])
> - draft 73: GO2CS2023: a defined type over another package's func or struct alias is refused
> - draft 74: Two generic functions constrained by interfaces of one name from two packages do not build
> - draft 75: CS0246 with -tests: a _test package that converts one of the package's structs to its own
> - draft 76: CS1929 / CS1950: a composite literal A{1, 2} of a type parameter [A ~[2]T]
> - draft 77: CS1929 on Assign: storing an array into another package's struct (unix.IPMreqn)
> - draft 78: CS8761: p == nil on a type parameter of mixed kinds ([T ~*int | ~[]int])
> - draft 79: GO2CS2018: a constant compared with a complex type parameter that also lists a string
> - draft 80: CS0104 / CS0539: a type named like a .NET or go2cs one (List, Stack, error, string)
> - draft 81: CS1503 / CS0030: all("x", "") for a variadic parameter of your own string type (v ...Name)
> - draft 82: CS0102: a generic struct that promotes a field named like its type parameter (T)
> - draft 83: CS1061 / CS1929: a method value l.Set of a type declared inside a function
> - draft 84: CS0411: a method value (*p).Set inside a pointer-receiver method
> - draft 85: CS1503: s[i] with a uint64 or int64 index, and s in a literal, where s is a type parameter S ~[]E
> - draft 86: CS1061 stmtNode: a struct that embeds *ast.LabeledStmt (built with 1.26.11.1)
> - draft 87: CS0234 'arrays' does not exist in the namespace 'go.go': inline arrays beside go.uber.org or go.opentelemetry.io
> - draft 88: CS0311: show(&APIError{}) for func show[T error](e T)
> - draft 89: CS1041 / CS1002: a promoted method or field of a struct from a package named params, event, base or lock (go-ethereum)
> - draft 90: Unresolved dynamic type: two local unnamed structs that hold equal unnamed structs (gh)
> - draft 91: CS0103 for &r[1].mid.n: a field behind an embedded pointer, in an element of a local array
> - draft 92: CS0030 or CS1503 in package_info.cs: two packages of one name, one of them under another name or by a dot import
> - draft 93: CS1739 'Δnil': a field named nil in a literal without its type, in another package's generic slice or map
> - draft 94: NU1101 go.runtime.cgo: a program that imports runtime/cgo without C code (cgo.NewHandle)
> - draft 95: GO2CS0010: go with a pointer method of another package's struct that is a field or an embed
> - draft 96: CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })
> - draft 97: NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion
> - draft 98: GO2CS2025: a constraint with a func type beside a method or another type is refused
> - draft 99: GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)
> - draft 100: CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint
> - draft 101: CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter
> - draft 102: CS1003 / CS0030: T{X: 5}, and conversions of a type parameter over a struct to an unnamed struct or one with an array
> - draft 103: Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)
> - draft 104: CS0246 / CS0266: returning a value as a generic interface from a generic function
> - draft 105: Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)
> - draft 106: GO2CS2021: a struct that reaches itself through a generic type is refused
> - draft 107: GO2CS2022: a generic named pointer type (type G[T any] *T) is refused
> - draft 108: GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface
> - draft 109: CS0121 / CS0019 / CS0314: constraints that mix a method with cmp.Ordered, *T or comparable
> - draft 110: CS1503 / CS0030: [4]byte(t) and T(a) for a type parameter T ~[4]byte
> - draft 111: CS0527: a constraint that is an array type with no tilde, interface{ [4]byte }
> - draft 112: Modules that do not convert or build yet: the MCP go-sdk, goccy/go-json, golang-set v2, bun
> - draft 113: Three shapes of sigs.k8s.io/controller-runtime do not build (CS0103, CS1929, CS0234)
> - draft 114: CS1503 'method group': Wrap(Create) for func Wrap[B Backend](f func(n string) B), with a pointer (restic)
> - draft 115: CS0029 or CS1056 '«': another package's interface method that writes an unnamed struct out
>
> **Native AOT**
>
> - draft 116: Native AOT: a type assertion panics "cannot close method Lock of main.cache[string,int]"
> - draft 117: Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)
> - draft 118: Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)
> - draft 119: Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type
> - draft 120: Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time
> - draft 121: Native AOT publish is slow and the executable is large
>
> **Goroutines and threads**
>
> - draft 122: Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS
>
> **Performance**
>
> - draft 123: A map with interface keys gets very slow with many NaN keys
> - draft 124: uintptr(unsafe.Pointer(&b[0])) in a hot loop gets slower with each pass (gorilla/websocket masking)
> - draft 125: The first TLS handshake in a process is slow

## The Roadmap items for the 67 long ones

One line each. The number is this draft's own; on release day it becomes a link to the issue, and the issue links back.

**Silent: another result than Go, with no error**

- draft 21: A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux)
- draft 22: fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go
- draft 23: A copy of a used sync.WaitGroup shares its count
- draft 24: Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface)
- draft 25: Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic
- draft 26: The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX)
- draft 27: A uintptr of a Go variable: the pointer made from it is not equal to the original, and it is wrong after a garbage collection
- draft 28: Pointers to an array and to its first element are unequal as unsafe.Pointer
- draft 29: Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer
- draft 30: reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int)
- draft 31: A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse)
- draft 32: Statement evaluation order: a variable read beside a call that changes it has its old value
- draft 33: Variables have other values than in Go after an assignment that panicked and was recovered
- draft 34: recover() stops a panic it should not, or returns nil when it should stop it
- draft 35: runtime.Caller names the enclosing function inside a range-over-func loop with a defer
- draft 36: Anonymous structs of two packages are two types to reflect and type assertions
- draft 37: A generic function that takes a []*T as []N does not see writes to the slice during the call
- draft 38: reflect2.TypeByName returns nil for every type
- draft 39: reflect.Value.UnsafeAddr is not equal to uintptr(unsafe.Pointer(&x))
- draft 40: A type assertion misses a method that another package's struct also has from an embedded interface
- draft 41: a.(*struct{ X int }) and a.([]struct{ X int }) are false for a value that another package made
- draft 42: list(&x).([]*T) is false: a slice, map or pointer that a generic function builds of a pointer type argument
- draft 43: A nil pointer dereference whose value is not used does not panic: _ = *p as an early nil check
- draft 44: An assertion misses a method that comes through another package's unexported embedded interface
- draft 45: A struct that embeds a pointer to an alias calls a deeper embed's method through an interface
- draft 46: Two embeds with the same method implement the interface when one is another package's func type
- draft 47: reflect.TypeOf(v) == reflect.TypeFor[T]() is false where one side does not know an array's length
- draft 48: case E: takes every type with the constraint's methods when E is given through a func's result

**Runtime: a panic, a hang or an exit where Go goes on**

- draft 56: etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length
- draft 57: x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline"
- draft 58: Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice)
- draft 59: An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference"
- draft 60: A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics
- draft 61: [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known"
- draft 62: A package variable whose initializer starts a goroutine and waits for it hangs
- draft 63: A few arm64 standard-library members throw when called
- draft 64: Windows: var p *T filled by a system call cannot be read (AccessViolationException; wincred, go-keyring)
- draft 65: posix_spawn seam: SysProcAttr.Setctty is not supported (creack/pty, etcd's expect), and Credential, Chroot, Pdeathsig
- draft 66: Windows: fsnotify v1.9 or older panics at its first event (slice header not committed)
- draft 67: errors.As panics on a variable that starts as a copy of a type parameter's value

**Build: the conversion refuses it, or the C# does not build**

- draft 96: CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] })
- draft 97: NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion
- draft 98: GO2CS2025: a constraint with a func type beside a method or another type is refused
- draft 99: GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas)
- draft 100: CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint
- draft 101: CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter
- draft 102: CS1003 / CS0030: T{X: 5}, and conversions of a type parameter over a struct to an unnamed struct or one with an array
- draft 103: Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029)
- draft 104: CS0246 / CS0266: returning a value as a generic interface from a generic function
- draft 105: Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061)
- draft 106: GO2CS2021: a struct that reaches itself through a generic type is refused
- draft 107: GO2CS2022: a generic named pointer type (type G[T any] *T) is refused
- draft 108: GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface
- draft 109: CS0121 / CS0019 / CS0314: constraints that mix a method with cmp.Ordered, *T or comparable
- draft 110: CS1503 / CS0030: [4]byte(t) and T(a) for a type parameter T ~[4]byte
- draft 111: CS0527: a constraint that is an array type with no tilde, interface{ [4]byte }
- draft 112: Modules that do not convert or build yet: the MCP go-sdk, goccy/go-json, golang-set v2, bun
- draft 113: Three shapes of sigs.k8s.io/controller-runtime do not build (CS0103, CS1929, CS0234)
- draft 114: CS1503 'method group': Wrap(Create) for func Wrap[B Backend](f func(n string) B), with a pointer (restic)
- draft 115: CS0029 or CS1056 '«': another package's interface method that writes an unnamed struct out

**Native AOT**

- draft 117: Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method)
- draft 118: Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite)
- draft 119: Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type
- draft 120: Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time
- draft 121: Native AOT publish is slow and the executable is large

**Goroutines and threads**

- draft 122: Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS

**Performance**

- draft 125: The first TLS handshake in a process is slow
