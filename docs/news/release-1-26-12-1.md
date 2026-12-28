# go2cs 1.26.12.1: the full release notes

![go2cs](../images/go2cs-small.png)

> Full text of the December 26, 2026 announcement, condensed in the
> [go2cs News Archive](../NEWS.md#december-26-2026--many-programs-that-gave-wrong-results-with-no-error-now-match-go-and-start-and-stop-as-go-programs-do).

<!-- 2026-12-04 (G), the .5 release docs seat (claude/g-dot5-release-docs on master b84fd81611, COORD dispatch
     20261204T074925Z and its steers): this page carries the release's full text. Its sections from "What changed" to
     "Upgrading from an earlier release" are docs/DRAFT-news-next.md's held entry, moved here on the .4 precedent
     (the release-controls batch, 0da8ce11c4): each status mark dropped, every source comment kept, every relative link
     rebased for this directory. Every bullet the draft marked QUEUED had landed by b84fd81611: r-r7-chan-map-num
     (11f0a5dde1), i9-alias-keyword-escape (c7cba87148), p5-darwin-arm64-d6 (794356390d), p2-numeric-caster
     (067cccd25e), p2-new-zero (b297ccaa5e), g-template-accessor-compat (93ba8fd1a3), h-registry-key-compat
     (b84fd81611), c2-d-named-functype (as i9-d-union, d62a18c559), i9-asm-forward-ref (4b5dd225ec) and i9-xxh3-closeout
     (6c470216a4), p5-stackappend-optin (cfdaddaa02), p2-embed-iface-assert (71d314e93c), p2-embed-iface-depth2
     (f74324baa4), p4-cli-help (354da6fa52). The draft's header said GoBreakFloor was still 1.26.11.1 and wall E had
     not landed; both were overtaken (train 10, cb6def82a2; train 11, 58124df9a9), so wall E now leads Upgrading. The
     Δ-name cure's merge, a placeholder in the draft, is 528c057cfa (claude/p2-delta-go-name, train 11). The M:N
     bullet's "works only inside a go2cs repository clone" was overtaken by train 15's 22884b0d6e and is corrected. The
     section ordering follows the owner's 2026-11-26 rule: upgrade notes in their own section toward the bottom. The
     date is set on publish day, in this page's quote and link as in the entry. -->

---

## What changed

Unless an entry says otherwise, what it describes was so in go2cs 1.26.11.1, the previous release, and can be so in older
ones. Wrong results come first: programs that converted, built and ran, and gave another answer than Go with no error. Convert a program again with this release to get the corrected code; the fixes that are in the libraries arrive
with the 1.26.12.1 packages.

**Check these first.**

- **A deferred function that reads a named result, or anything that reads one after `return x`, could see an old
  value.** No error was reported ([the shape](#a-deferred-function-sees-the-results)).
- **A `recover` could be lost, and a panic that Go lets continue could be stopped.** It concerns
  a deferred func value, and programs built with optimization ([the shapes](#a-recover-follows-gos-rule)).
- **A slice expression with three indexes copied the elements of a slice whose type has a name.** `raw[:n:n]` of a
  `json.RawMessage` was sent as a base64 string, with no error ([the shape](#a-full-slice-expression-shares-its-elements)).
- **Arithmetic on a masked shift could overflow 32 bits.** `(1 << (n & 15)) * 1000000` could give a wrong number, with no
  error ([more](#a-masked-shift-is-an-int)).
- **A panic in a loop over an iterator function did not stop the iterator.** An iterator that wraps a transaction could commit
  it ([the shape](#a-panic-in-a-loop-over-an-iterator-reaches-the-iterator)).
- **`google.golang.org/protobuf` converts, builds and runs**, also when several goroutines marshal one message while
  memory is collected ([more](#protobuf-reads-and-writes-its-messages)).
- **`github.com/json-iterator/go` converts, builds and runs with reflect2 as its authors publish it**
  ([more](#json-iterator-and-go-toml-run)).

All of the 25 most used Go modules build whole, and 98 percent of their own tests give Go's answer (measured on Linux).
<!-- P5, hosted run 51209270264 at 65e2f23e4c, linux/amd64, 2026-12-23: 1,153 of 1,153 packages build; 41,366 of 41,848 tests end as in
     Go. -->

The standard library is converted from Go 1.26.12, Go's December 2026 security release
([below](#the-standard-library-the-runtime-and-platforms)).

In this section: [wrong results with no error](#wrong-results-with-no-error-now-gos),
[starting, stopping and stack traces](#starting-stopping-and-stack-traces),
[`reflect` and `unsafe`](#reflect-and-unsafe-now-gos), [Go code that did not build](#go-code-that-did-not-build),
[cgo](#cgo), [the C# that go2cs writes](#converted-c-that-reads-closer-to-go), [speed](#speed), and
[the standard library, the runtime and platforms](#the-standard-library-the-runtime-and-platforms).

### Wrong results with no error, now Go's

Much of this list comes from comparing generated programs with Go, statement by statement: arithmetic, conversions,
copies, pointers, assignments, methods and generics. The rest comes from Go's own test programs and from converting
well-known modules.

- <a id="a-deferred-function-sees-the-results"></a>**A deferred function that reads a named result sees the value
  `return` set.** It read the value the result had at the `defer` statement, so a log line, a check or a cleanup in a
  deferred function could act on the wrong value. Many programs have this form:

  <!-- illustration: the shape of rows NamedResultReadByDefer and NamedResultReadAfterReturn -->
  ```go
  func load() (xs []int, err error) {
      defer func() { log.Println(len(xs), err) }() // logged "0 <nil>", now "2 <nil>" as in Go
      return make([]int, 2), nil
  }
  ```

  It happened for a result of a struct, array, slice, map or channel type that the deferred function only reads, and for
  an `err` that a `:=` in the function also assigns: after `f, err := os.Create(name)`, a deferred
  `if err != nil { f.Close() }` did not run when a later `return nil, errors.New("too big")` set `err`. In a function
  without `defer`, a result of any type had the wrong value in a function literal called after the return, such as one
  given to `t.Cleanup` or started with `go`, and through a pointer to the result.
  <!-- Train 39, merges 302037ed1f (row 204) and bb7f300737 (row 240); rows NamedResultReadByDefer and
       NamedResultReadAfterReturn. The published 1.26.11.1 gives the same wrong results (probes w1defer and x2, and the
       second row, linux, 2026-12-22); the err form was found in internal/fuzz's sharedMemTempFile. -->
- <a id="a-recover-follows-gos-rule"></a>**A `recover` works in the deferred function and nowhere else, as in Go.** With
  `type hook func()`, a deferred func value of that type lost its `recover`, and the panic ended the program:

  <!-- illustration: the shape of row RecoverThroughFuncValue -->
  ```go
  func run(f hook) {
      defer f() // f calls recover: it read nil here, and the panic went on
      panic("boom")
  }
  ```

  The same held for a func value with a result, `defer f()` with `f` a `func() int`; for one taken from a slice or a map,
  `defer handlers[i](x)`; for a method expression kept in a variable, `me := (*T).clean` and `defer me(t)`; and for
  `defer recover()` inside a deferred function.

  The opposite happened in code built with optimization, as a Release build that has run for a while or a
  Native AOT program: in `defer func() { f() }()`, a `recover` in `f` stopped the panic, where Go lets it go on.
  A helper deferred through a variable, `h := helper` and `defer h()`, did the same in any build when it called a function
  that recovers. Known issues has two rarer forms that still differ:
  [one that stops the panic](../KnownIssues.md#a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic), and
  [one that loses the `recover`](../KnownIssues.md#a-deferred-func-value-can-lose-its-recover).
  <!-- Train 39, merges 4fab9d802e (row 238) and d010755862 (row 267); row RecoverThroughFuncValue. The published 1.26.11.1
       gives both wrong results (that row in Debug and with DOTNET_TieredCompilation=0 in Release, and probe dr1: a slice, a
       map, a method expression, a helper in a variable, linux, 2026-12-23). `defer helper()` written directly, a method
       value and `f := h1; defer f(4)` were right there. -->
- <a id="a-panic-in-a-loop-over-an-iterator-reaches-the-iterator"></a>**A panic in a loop over an iterator reaches the
  iterator, as in Go.** Go runs the body of `for v := range seq` inside the iterator's call of `yield`, so the iterator's
  deferred functions see a panic of the body. A converted iterator saw the loop end as after a `break`, and went on:

  <!-- illustration: the shape of row RangeFuncLoweredCaptures, keptpanic.go -->
  ```go
  func transaction(t *Tx) iter.Seq[*Tx] {
      return func(yield func(*Tx) bool) {
          defer func() {
              if p := recover(); p != nil {
                  t.Rollback()
                  panic(p)
              }
          }()
          yield(t)
          t.Commit() // ran after a panic in the loop's body, now it rolls back as in Go
      }
  }
  ```

  A `runtime.Goexit` in the body goes through the iterator too, and an iterator that recovers the panic, or that calls `yield`
  again after it, gets Go's own messages for that.
  <!-- Train 39, claude/c4-jan-loop-panic 43527684d2 (row 446, C4, J111); row RangeFuncLoweredCaptures (keptpanic.go), GolibTests
       RangeOverFuncTests. 1,250 random functions beside Go (C4), 27 lines of the A reviewer, 18 of them wrong before. 1.26.11.1
       has it in every loop over an iterator. A loop without a panic is no slower. -->
- In `for x = range seq`, with `x` declared before the loop, `x` has the value of an iterator that calls `yield` once more after the loop
  ended, as in Go, when the program recovers from the panic that follows.
  <!-- Train 39, a5eecb0211 (row 501, claude/c4-day-range-assign 38160d20d1, C4, J189); row RangeFuncAssignVars (goeson.go). Found by random programs. -->
- A nil func of a defined type as a map key panics, as in Go: `m[handler(nil)] = 1` on a `map[any]int` stored an entry.
  <!-- Train 39, b2f7320d52 (row 503, claude/c4-day-nil-func-key aaf8d2c34a, C4, J201); row MapKeyUpdateAndHashPanic (nilfunckey.go). The same in 1.26.11.1.
       Found by random programs. -->
- `x := -(3 &^ 1) + n`, with `n` an `int64`, makes `x` an `int64`. Its type was that of an untyped constant: `%T`, a type switch, an interface
  and a generic function saw it; the value was right.
  <!-- Train 39, 7a95646468 (row 504, claude/c4-day-const-bits 48c1a8d0e9, C4); row UntypedIntUnsignedArithmetic (bitconstants.go). The same in
       1.26.11.1. Found by random programs. -->
- <a id="a-full-slice-expression-shares-its-elements"></a>**A slice expression with three indexes shares its elements when
  the slice's type has a name.** `a[low:high:max]` gave a copy:

  <!-- illustration: the shape of row SliceAliasing, threeindex.go -->
  ```go
  type list []int

  a := list{1, 2, 3, 4}
  b := a[1:2:3]
  a[1] = 9
  fmt.Println(b[0]) // printed 2, now 9 as in Go
  ```

  A write through `b` did not reach `a`, and `append(b, 8)` went to a new array where Go writes into the one of `a`. The
  result was also a plain `[]int`, without the methods of `list`: such a slice of a `net.IP` printed as a list of
  numbers, and one of a `json.RawMessage` was encoded as a base64 string and not as the JSON it holds. `a[1:2]` was right,
  and so was a slice of type `[]int`.
  <!-- Train 39, merge f0dfe32cc0 (row 361, COORD); row SliceAliasing. The published 1.26.11.1 gives all of these wrong
       results (probes fullslice and fullip, linux, 2026-12-24). -->
- **A `switch` without a value that holds a `fallthrough` runs one clause, as in Go.** It could run a second one:

  <!-- illustration: the shape of probe fallsw2 -->
  ```go
  switch {
  case age < 6:
      s += "free"
  case member:
      s += "gift "
      fallthrough
  case age < 18:
      s += "half"
  case age < 200:
      s += "full" // ran too for an age of 3: s was "freefull", now "free" as in Go
  }
  ```

  It took a clause that matches above the one with the `fallthrough`, and a further case below the clause that it falls
  into. That case's condition was tested, and its body ran when it was true. So it was with a `break` before the
  `fallthrough`, and with a `switch n` whose cases are variables. `switch n { … }`, with a value and constant cases, was
  right.
  <!-- Train 39, 48dfd512b0 and c39c397647 (rows 387 and 389, COORD). The published 1.26.11.1 runs both clauses, and
       tests a condition that Go does not (probe fallsw2, linux, 2026-12-24). The `break` gave "ac" for Go's "a", the
       variable cases "xagain" for "x" (C2, 20261224T043338Z, the published 1.26.11.1, linux). -->
- <a id="a-masked-shift-is-an-int"></a>**Arithmetic on a masked shift is done in Go's `int`.** With `n` an `int` of 15,
  `(1 << (n & 15)) * 1000000` gave `-1591738368`, where Go gives `32768000000`: go2cs computed the shift and what followed it
  in 32 bits. It concerned a shift of a constant by a count masked with a small constant, used in the same expression. A
  shift stored in a variable first, or an expression assigned to an `int64`, was right.
  <!-- Train 39, merge d010755862 (row 267); row ShiftBoundedCountWidth. The published 1.26.11.1 gives the wrong number
       (probe sh1, four of its seven lines, linux, 2026-12-23). -->
- **A conversion that changes nothing keeps its parentheses.** With `d` a `time.Duration` already,
  `time.Duration(d + time.Second) * 2` gave `d + time.Second*2`: 1m32s for a `d` of 1m30s, where Go gives 3m2s. It concerned
  a conversion of an expression to the defined number type that it has, used under an operator, as a method's receiver or in
  another conversion. As a value of its own, and with a value of another type inside, such as `time.Duration(n+1) * time.Second`,
  it was right.
  <!-- Train 39, claude/c1-jan-identity-conversion b66a3f35e0 (row 399, C1). The published 1.26.11.1 writes the same text
       (C1 20261224T055831Z). Probe idc, 17 lines, 12 of them wrong before. In the standard library three such conversions,
       none under an operator; none under an operator in about 1,450 packages of modules (C1). -->
- **A sum of small constants is cut to its type before a shift.** `int((uint8(200) + uint8(50)) << n)` gave 500 with `n` 1,
  where Go gives 244. It concerned a constant expression of `int8`, `uint8`, `int16` or `uint16` written with conversions and
  shifted by a variable. One conversion alone, `uint8(200) << n`, a declared constant and variables were right.
  <!-- Train 39, coord/const-operand-types 1e7fe83ee9 (row 398, COORD); row ConstShiftAtOperandWidth. The published 1.26.11.1
       gives 500 (probe omd, windows, 2026-12-24). The A reviewer: 22 of 22 units as Go, 11 of them wrong before. -->
- **A large constant of a type defined over `int` keeps its type.** With `type Size int`, `any(Size(1)<<40 | 1)` held a
  plain `int`: `%T` printed `int`, a type switch took the `int` case, and a `map[any]string` did not find the key. It
  concerned expressions whose value is beyond 32 bits; types over `int64`, such as `time.Duration`, were right. A declared
  constant, `const big Size = 1 << 40`, did not build.
  <!-- The same commit; probe ome. The published 1.26.11.1 writes the same (nint) cast. -->
- **A constant beside a typed argument takes the type Go infers.** With `type small uint8` and
  `func two[T any](a, b T) T`, the call `two(small(5), 200+50)` gave an `int32`, where Go gives a `small`: `%T`, a type
  switch and the wrap at 8 bits were wrong after it. It concerned a constant expression, a sign before one, a named string
  constant and the result of a comparison, beside an argument of your own type over a one- or two-byte number. A plain
  number, `two(small(5), 3)`, was right.
  <!-- Train 39, claude/c4-jan-generic-const 56a87f50c1 (row 409, C4); row GenericUntypedConstInfer, typed.go. "in every
       release" (C4 2026-12-24 07:01Z). 2,781 calls as Go, linux/amd64; read by P3. -->
- **A generic function copies an array also where its constraint reaches one interface twice.** In
  `func keep[S narrow](v S)`, `w := v` shared the array of `v`, and a write to `w` showed in `v`, when `narrow` embeds
  `labeled` and `sized`, and `sized` embeds `labeled` itself.
  <!-- Train 39, claude/c4-jan-two-declarations b99ae4134c (row 416, C4); row GenericBodyArrayCopies, constraint.go. The
       published 1.26.11.1 does the same (C4). The A reviewer: 43 units, 12 of them wrong before, all as Go. -->
- **A copy of an array element in generic code stays a copy.** After `o := x[1]; x = y`, with `x` a `[2]E` whose elements are arrays
  themselves, `o` had the element of `y`.
  <!-- Train 39, 015d56d3fb (row 521, COORD, from the second reader's remark on a conversion); row GenericBodyArrayCopies (wholeassign.go).
       The struct forms are right in 1.26.11.1 and never were published wrong; the element and the type parameter over an array are wrong
       there too. Row 522 (COORD), the second reader's three places. -->
- **A deferred or spawned method of a type parameter's value has the value of the statement.** After `defer x.show(); x[0] = 77`, with `x` of
  a type parameter `T` and an array type for its argument, `show` had 77. In generic code a copy is also kept before a store further down in
  such an array, `o := x; x[0][1] = 77`, and before a loop that receives from a channel.
  <!-- Train 39, 213e75691d (row 530, COORD, the second reader's programs); row GenericBodyArrayCopies (receivers.go, wholeassign.go). In 1.26.11.1 the
       deferred form with an array in the constraint did not build; the others are wrong there too. -->
- **A swap of two variables in generic code over an array type gives each the other's value.** After `o, q = q, o; return q`, with `P ~[3]int`,
  `q` had its own old value where `o` was not read again. So it was with `o[0], q = 9, o`, and a copy of a named result, `v := res; v[0] = 9; return`,
  changed the result.
  <!-- Train 39, fdff1433ea (row 533, claude/c4-day-generic-swap 2040b50aaf, C4, found by 1,940 random functions); row GenericBodyArrayCopies
       (sameassign.go, namedresult.go). The swap is right in 1.26.11.1 and was never published wrong. -->
- **A struct type declared in a function does not take over the unnamed struct with the same fields.** After `type local struct{ A int }` in
  one function, `v := struct{ A int }{2}` in a later one printed `main.local` for `%T`, and `v.(struct{ A int })` answered false, in a package
  that asserts a pointer to, a slice of or a map of that unnamed struct.
  <!-- Train 39, 287adb8e35 (row 531, COORD, found and explained by P3, 20261224T222447Z); row PointerToLiteralAssert (localtype.go). Right in
       1.26.11.1 and never published wrong. -->
- **An unnamed struct over a type parameter copies its array in every function.** Two generic functions that each write
  `struct{ V T }` shared one C# type, made for the first of them. Where the first had a constraint such as `~int`, a copy in the
  second, with `T` an array, shared the array.
  <!-- Train 39, claude/c5-generic-call-literal-address d4bdab2e65 (row 436, C5); row GenericCallOfLiteralAddress. P3's
       program of 2026-12-24 10:05Z; the published 1.26.11.1 gives [9 2] [9 2] for Go's [1 2] [9 2] (COORD, probe lsh). -->
- **One unnamed type written in two ways is one type.** In one package, `[]struct{ A any }` and
  `[]struct{ A interface{} }` were two types in the converted program, so an assertion or a type switch from one to the
  other read false. The same for `byte` and `uint8`, and for an alias and the type it names.
  [Known issues](../KnownIssues.md#an-unnamed-interface-that-embeds-another-and-one-that-writes-its-methods-out-are-two-types)
  has the pair that is left.
  <!-- Train 39, claude/c3-literal-type-spelling c343124c8c (row 414, C3); row LiteralTypeSpellings. Old (C3); read by P3,
       39 cases in one package and 7 lines over two. -->
- **A pointer to a generic struct has the unexported marker method of a type it embeds.** With
  `type G[E any] struct{ lib.T }` and an empty `func (T) sealed() {}` in `lib`, `v.(lib.Sealed)` read false for a
  `&G[int]{}`, and a type switch took another case. The value `G[int]{}` read true, as in Go, and so did the pointer where
  the method returns something.
  <!-- Train 39, claude/c3-jan-sealed-generic-pointer 2627eca530 (row 408, C3); row SealedMarkerGenericPointer. The A
       reviewer: 14 units, 8 of them wrong before. -->
- **Two calls that each hand several results on run in Go's order.** `fmt.Println(k(h(), f(g())), f(g2()))`, where `g` and
  `g2` return two values that `f` takes, ran `g` before `h`. The same held inside `append`, `min`, a slice expression and an
  assertion, and for a map literal with such a call among several assignments.
  <!-- Train 39, claude/c4-jan-spread-order eb28bccf62 (row 410, C4); row SpreadCalleeOrder, spreadtwice.go. In every
       release (C4). 3,887 random statements: 446 wrong before, 21 after, all of forms that Known issues lists. -->
- **A deferred call with sixteen arguments or more keeps the receiver it was given.** `defer t.report(…)` and `go t.report(…)`
  read `t` when the call ran, so a later change to `t` showed in it. With seventeen arguments or more many forms did not build.
  <!-- Train 39, claude/c1-jan-defer-many-args cef4c5f209 (row 429, C1). Found by the A reviewer (J126). -->
- **A func literal that returns a constant expression has its declared result type.** `f := func() int { return 1 + 2 }`, used as a
  value, gave an `int32` to a type switch, to `%T` and to a map with `any` keys, and `func() float64 { return 3 / 2 }` an `int32`
  too. The same for a string or bool type of your own: `f := func() flag { return n > 2 }`, with `type flag bool`, gave a plain `bool`,
  without the methods of `flag`. `var a int = 6 / 2.0`, a constant that is a whole number, did not build.
  <!-- Train 39, claude/p5-jan-constant-results c2a89f65ba (row 442, P5, J36 with J42) and claude/c4-day-literal-result ed7269c3e2 (row
       460, C4); rows FuncLitUntypedConstReturn and FractionalIntConst. The quotient found by the A reviewer. -->
- **A type switch takes a case that names an alias of an unnamed interface.** With `type Messager = interface{ Message() string }`,
  in the program or in another package, `case Messager:` was passed over for a value that has the method. An alias of another
  package's alias of such an interface, as in `github.com/cockroachdb/errors`, converts.
  <!-- Train 39, claude/p5-jan-alias-of-alias-interface 699a8c55bb (row 444, P5); rows TypeSwitchInterfaceAliasCase and
       ForeignAnonInterfaceAliasAlias. The A reviewer: 13 units over three packages, 10 of them wrong before. -->
- **An assertion to a pointer to an unnamed struct finds what another function made.** `x, ok := a.(*struct{ N int })` was false for a
  `&struct{ N int }{1}` from another function of the package, and `*a.(*struct{ N int })` panicked. Between two packages it is still so
  ([Known issues](../KnownIssues.md#an-unnamed-struct-behind-a-pointer-that-another-packages-function-makes-is-another-type)).
  <!-- Train 39, claude/c3-jan-pointer-to-literal-assert 0ba52dd163 (row 458, C3, J173); row PointerToLiteralAssert. Found by C5. -->
- **An assertion to a type parameter finds a pointer.** In a generic function that calls a method of its constraint, `v.(T)` and
  `case T:` were false for a value that holds a pointer of the type `T` stands for.
  <!-- Train 39, claude/p2-day-assert-to-type-param 6896b2d409 (row 466, P2); row GenericConstraintProxy (assert.go). The same in
       1.26.11.1. In a main package below its module's root such an assertion did not build here, CS0234, and did in 1.26.11.1. -->
- **`math.Exp` has Go's last bit on x64.** Go computes it there with assembly of its own, and its last bit differs from the
  portable version's for many arguments. `Pow`, `Sinh`, `Cosh`, `Tanh`, `Erf` and `Gamma` are built on it and follow.
  <!-- Train 39, claude/c5-math-exp-bits f9d7fbb12b (row 468, C5); row MathExpBits. math/exp_asm_impl.cs is a port of
       exp_amd64.s, with and without the fused multiply-add. The same difference in 1.26.11.1. arm64 keeps the portable version. -->
- **`math.Log` of a denormal number gives what Go gives on x64.** Go's assembly reads the exponent from the bits there: `math.Log(5e-324)` is
  -709.09 on x64, and was -744.44 here. Every other number had Go's bits already.
  <!-- Train 39, claude/c5-math-log-bits 30da8cbe77 (row 490, C5); row MathLogBits; math/amd64/log_asm_impl.cs is a port of
       log_amd64.s. The same difference in 1.26.11.1. -->
- **A deferred call's receiver runs before its arguments.** `defer lock(mu).release(note(pair()))`, where the receiver is a value and an
  argument holds a call whose results spread, ran the receiver last; so did `go`.
  <!-- Train 39, claude/c4-day-defer-receiver-order c7f0717671 (row 476, C4, J187); row SpreadCalleeOrder (deferreceiver.go). In 1.26.11.1
       most of these forms run in another order than Go's. -->
- **`p != nil && *p` does not read `p` when it is nil.** With `p` a parameter of type `*bool`, the converted program read the pointer whatever
  the left side said, and stopped with a nil dereference, in a `return`, an argument and an `if` alike. `p == nil || *p` was the
  same. `esbuild` stopped there on an async function.
  <!-- Train 39, claude/p6-guarded-bool-deref 726f6b8ad6 (row 488, P6); row GuardedNilPointerParamDeref. The compiler writes a && b as a & b
       where b is a plain local or parameter, a ref local too (SDK 10.0.40x and 11.0.101, Release and Debug: COORD, sixteen shapes). The same
       in 1.26.11.1. -->
- **Another package's unexported method is called through a pointer.** A struct that promotes `lock()` from an interface that a struct of
  that package embeds answered with the zero value where the method is named like a C# keyword, or where the interface lies below two
  of that package's structs, below a type defined over one (that package's or your own), or below a struct of a third package. A struct
  that has `lock()` from one embed and `Name()` from another answered so as well (`struct{ lib.Locker; lib.Namer }`); with the two
  interfaces inside structs of that package, or with a wider interface there, the program did not build. Both answer as Go now.
  <!-- Train 39, 3e63308a6c (row 473, COORD; found and cured by P3) and claude/p2-day-keyword-behind-pointer a21efc0226 (row 489, P2); rows
       SealedInterfaceThroughEmbed and DynamicInterfaceKeywordMethod (behind.go; far.go for the last three shapes, P3's programs,
       61ee8b97a5, row 505, claude/p2-day-empty-through-pointer 8f901345a1, P2; apart.go for two embeds and a wider interface,
       three shapes of P3's, 358bfe0ed5, row 518, claude/p2-day-pointer-through-value ed11669c55, P2). In 1.26.11.1 the same, or CS1061 and CS1929. -->
- **A pointer to an unnamed struct that names a type parameter is one type in two generic functions.** One returns `&struct{ X T }{v}`,
  another asks for `a.(*struct{ X E })`, and the assertion was false. It is Go's answer now in a program whose type arguments hold no
  array; the rest is on [Known issues](../KnownIssues.md).
  <!-- Train 39, claude/c3-jan-generic-pointer-to-literal 099aa947e1 (row 481, C3, J184; found by P3); row GenericPointerToLiteralAssert.
       The same in 1.26.11.1. -->
- **A constant expression beside an `any` in a generic call keeps Go's default type.** With `func second[T any](a, b T) T`,
  `second(any(1), 1+2)` gave an `int32` where Go gives an `int`. `slices.Contains(list, 1+2)` over a `[]any` and
  `slices.Contains([]float64{3}, 7/2)` did not build and do now, and `var u uint8 = mask & 200` with a constant `mask` wider than 64 bits no
  longer panics.
  <!-- Train 39, claude/c2-jan-inferred-any 5d9a1bf418 (row 445, C2, J155); rows GenericUntypedConstInfer (beside.go) and
       WideConstMaskInt. Found by P3. -->
- **A type named like its own package keeps the methods it overrides.** Package `store` declares `type store struct{ kinds.Store }`
  over an embedded interface, gives it a `Get` of its own and imports a subpackage of its own, such as `store/kinds`: called
  through an interface, `Get` ran the embedded value's method. Over an embedded struct the package did not build (`CS0121`). In
  package `main`, a type named like a standard-library package with subpackages in view, `math` or `unicode`, could do the same.
  <!-- Train 39, claude/r-package-named-type 39064f394d (row 454, R); row MethodHolderNames (embeds.go), GenTests
       ReceiverThroughPackageClassTests. In 1.26.11.1 and at 2f38cb506a: Go "100 [1] wrapped mem 0", C# "1 1 mem 0". -->
- **Arrays are copied where Go copies them.** With `m` a `map[string][2]int`, `if v, ok := m[k]; ok { v[0] = 9 }` wrote
  into the map, and so did a generic cache whose `Get` returns `v, ok`. A map element, a slice element and a pointer
  target that hold an array now take the value in place or as a copy, as Go does: after `m[k] = arr`, a change to `arr`
  no longer shows in a map inside a slice; `append` within the capacity, `clear`, `sort.Slice` and
  `reflect.Swapper` store into the elements a pointer or another slice already sees; `reflect.Copy` and
  `reflect.AppendSlice` copy each element's value; a named result returned by a bare `return` is a copy; and so is what
  `p := new(T)` and then `*p = v` store in a generic function, where `*p` shared the array of `v`.
  <!-- src/go2cs/arrayCloneOperations.go commaOkValueCopy, golib ArrayExtensions.ΔCopy over the pair; behavioral row
       MapCommaOkArrayCopy, converter TestACommaOkMapReadCopiesAnArrayValue, GolibTests MapCommaOkCopyTests. Found by i9
       reviewing claude/h-array-storage. COORD, 2026-12-22. -->
  <!-- Train 39 merges 97b55cb16e (row 147), 2daf4e58c4 (rows 113 and 114), f5203888e9 (rows 115 to 117), 4d84027805
       (row 152) and c290093882, a4a7427bb0, 632af3f913 (rows 54, 39 and 70). new(T) and a store: merge ff9c278d92 (row
       355); row GenericArrayTypeArgZero; the published 1.26.11.1 shares the array (probe foldcopy, linux, 2026-12-23). -->
- **In generic code, the address of a slice element is the element's own.** It was the address of a copy, so a write was lost:

  <!-- illustration: the shape of row TypeParamSliceElementAddress -->
  ```go
  func set[S ~[]E, E any](s S, v E) {
      p := &s[1]
      *p = v // lost, now written into s as in Go
  }
  ```

  It happened where the slice itself is a type parameter, `S ~[]E`, for a plain `[]int` too. With
  `func set[E any](s []E, v E)` the write was kept.
  <!-- Train 39, merge ad7688a294 (row 367, claude/c1-typeparam-element-address c031807c27); row
       TypeParamSliceElementAddress. The published 1.26.11.1 loses the write, and keeps it with []E (probe sliceset, linux,
       2026-12-24). The same commit cures &s[1][2] and &s[1].N, which do not build there in the programs tried (CS0103 in
       probe slicecell, CS0234 in slicefield, whose constraint names a type of the package). -->
- **Addresses of fields, constants and loop variables are Go's.** Taking the address of a field reached through a
  pointer (`&r.e.f` through an embedded `*E`) addresses the field itself, so writes through it are kept, and a call of
  a pointer method on a captured struct, or on a parenthesized operand, works on the variable, not on a copy. An
  untyped constant shifted into a named integer type, integer constants above `MaxInt64`, exact float constants,
  `float32` rounding and complex division give Go's value. A file written for Go before 1.22 gets one loop variable
  per loop, as that Go gave it.
  <!-- Train 22 and train 20, about twenty merges; the companion page, "Silent wrong results, now Go's", lists each.
       unsafe.Slice: claude/r-defined-ptr-struct fold 2 (COORD 005734Z item 2, accepted 011903Z): measured at 41db85fbc4,
       `k := 7; s := unsafe.Slice(&k, 1); s[0] = 9` left k at 7 (a snapshot, unsafe.cs's fixed-span fallback); the row
       DefinedPointerStorageReinterpret's "slice of a variable" arm pins it, red with the alias removed. -->
- **Go's order of evaluation.** Where a call in a statement can change a variable read to its left, the statement's
  calls run first and the plain operands are read after them, as Go's compiler does. Calls whose results spread into
  another call (`f(g())`), and method values, keep Go's order with the calls around them. The forms this does not
  reach are listed ([Known issues](../KnownIssues.md#operand-order-limits)).
  <!-- Train 17, merge 6ac2b1d71f (claude/p4-operand-order e3983a2d81); train 22, merges 10de31bba7
       (claude/c2-spread-chain b50aaadec5) and 56dfefdb8b (claude/p1-typeswitch-defer-row 7d003e2ea2). -->
- **Arrays have their full length in three more places.** The gaps of a keyed literal such as `[][2]int{2: {1, 1}}`, a
  receive from a closed channel of arrays, and the spare capacity of a slice of arrays held an array of length 0; each
  now holds a zero array of Go's length.
  <!-- Train 39, merges 93d824d4db (row 83) and f5203888e9 (row 115). -->
- **An array inside a struct keeps its length in generic code.** For `type block struct { n int; sum [4]int }`, the
  elements of `make([]T, n)` and `[2]T` in a generic function, and a field of type `T` that a literal leaves out, held
  a `block` whose `sum` had length 0.
  <!-- claude/h-generic-zero-with-array, merge d6087fa41a (row 177); row ZeroValueNeedyStructPaths. The published 1.26.11.1
       prints the wrong lengths (probe z1zero, linux, 2026-12-22). -->
- **A constant expression has Go's type and value.** `any(uint8(3) + 1)` and `gen(uint16(1) + 1)` arrived as an
  `int32`, and `gen(nm + "y")`, for `const nm Name = "nm"`, as a `string`; each now has its Go type. `(1<<100)>>98`
  printed 0 and `300 >> 40` printed 1, where Go prints 4 and 0. `int(0.29 * 100)` was 28 and is 29. With `n := 40`,
  `1 << (n & 63)` was shifted in 32 bits and gave 256. `+half`, for `const half = 0.5`, was 0. Several constant forms
  that did not build now do, such as `var sum uint64 = 4000000000 + 4000000000`, `var min int64 = -(1 << 63)`,
  `var t uint64 = 123456789.0 * 1000`, `var t float32 = ^0` and `1.0 << 3`.
  <!-- narrowArithmeticOperations.go narrowConstantProducer / narrowConstantReachesTypeSlot; convBinaryExpr.go
       overflowingConstLiteral, constExprOperandExceeds, uintLiteralArithmeticOverflowsUint32,
       floatLiteralShiftOperand, concatYieldsNamedString, constShiftOperandOutsideType, constRshMaskedReceiver;
       convUnaryExpr.go. Unit tests constExprTypeAndValue_test.go; behavioral rows ConstExprTypeSlots,
       ConstExprTypeSlotKinds, ConstStepPastInt64, ConstExprCSharpRefuses, ConstSignLedOperand,
       ConstShiftAtOperandWidth. The first three and the int64 minimum found by C4 on the T39 tree, COORD
       223407Z and 231243Z 2026-12-21; the shift width by the seat's own probes. The cast of a negative left
       operand, `(nint)(-8) & 0xff`, is claude/c3-negative-operand-cast, row NegativeConstOperand;
       ConstSignLedOperand adds forms. -->
  <!-- src/go2cs/convBinaryExpr.go boundedShiftLeavesInt32; behavioral row ShiftBoundedCountWidth; unit test
       TestBoundedShiftOfUntypedConstantRunsAtIntWidth. Found by the account A reviewer's generated probe, COORD
       20261222T120902Z. Present at master too. -->
  <!-- int(0.29 * 100): train 39, merge 35366ff621 (row 125, Go's bug402). Unary plus: d0b77c68ea (row 145) and
       claude/c5-hex-float-complex-2 (row 162). -->
- **A `case` label that is a logical expression is compared as a whole.** In a `switch` with a tag, `case a && b:` was
  compared as `(tag == a) && b`, so the switch could skip a case Go takes, and `case b || a:` could take one Go skips.
  `case x == y:` and a constant label such as `case ^int(0):` did not build.
  <!-- src/go2cs/visitSwitchStmt.go caseLabelAsEqualityOperand, compoundLabelHasNoCSharpConstant; convCallExpr.go
       genericInferenceArgCastType, isStringLiteralConcat; convBinaryExpr.go smallLiteralArithmeticOverflowsInt32,
       overflowingConstLiteral; untypedConstOperations.go; visitValueSpec.go definedUintConstNeedsULongLiteral.
       Rows SwitchLabelOperatorPrecedence, SwitchLabelComparison, SwitchLabelBeyondCSharpConstant,
       ConstSignOverSignTypeSlot, ConstFloatLiteralUnsignedOverflow, ConstComplementFloatContext,
       ConstDefinedNarrowWideStep, ConstDefinedUintBeyondUint32, GenericStringConstConcatArg. Found by the account A
       reviewer's generator, COORD 20261222T113650Z items 1 to 9. All present at the assembly tip f2016d7b96. -->
- **An assignment stores after it has read everything on its right.** `x, y := next(), next()`, where `next` changes
  `x`, and `x, a := 2, *p`, where `p` is `&x`, read the new `x` too early. So did a read through a pointer to a field
  of the variable, a slice of its array, `append` and `copy`, and one inside a generic function.
  `for m[key()] = range xs` stored under the wrong key, and `for i, a[i] = range xs` wrote the wrong element. All of
  them follow Go's order.
  <!-- Train 39, merges 41f1f7c193 (row 81), 071db31282 (row 109), d0b77c68ea and 3b0447f55f (rows 145 and 146),
       19ffbf4a59 (row 202) and 21a8fa2709 (row 220, claude/p1-order-and-address; TestAssignStoreOrderForms). Rows AssignmentStoreOrder, RangeIntoMapElement, RangeAssignPairOrder. -->
- **More expressions read their operands when Go does.** Where a call in the same statement changes a variable, these
  read it too early or too late: a map literal, whose key and value were read before the entry's own call ran
  (`map[int]int{g: f()}`, where `f` sets `g`); the arguments of a call with several results, `v, w := f(x, g())`; the
  comma-ok forms, as in `v, ok := m[k+g()]`; a slice converted to an array, `string(b)` and `x.(*T)`, each beside a
  later call; and a `switch` over an array, when a label's call changes the array.
  <!-- Train 39, merge fdccea9499 (C2); rows OperandOrderEntries, OperandOrderMultiValue, OperandOrderCopies. Which forms the
       published 1.26.11.1 has wrong: COORD 20261222. Slice bounds, && and || without a call, map keys by address, == of
       structs and arrays, boxed values and new(x) were wrong only between releases, so they are not named here. -->
- **A swap whose targets stand in parentheses swaps.** `(*p), y = y, (*p)`, and a swap function with the body
  `(*a), (*b) = (*b), (*a)`, left one value in both places. The same was so for a variable, a field, an element or a map
  entry in parentheses. When the right side panics, nothing is stored, as in Go.
  <!-- parenTargets.go; behavioral row ParenthesizedTargets, TestAParenthesizedTargetEmitsAsThePlainOne. Found by the
       account A reviewer, COORD 20261222T185751Z and 190646Z. Also in this seat, text only: Known issues says that a
       single assignment whose target panics does so before the call on its right. -->
- **An assignment inside a new variable's own initializer reaches the outer variable.** With an outer `x`,
  `x := do(func() { x = 5 })` assigns the outer `x` in Go. The converted program assigned the new one, so the write was
  lost, or it did not build, as for `if err := run(func() { err = inner() }); err != nil`. `if s[i] = 5; …` and
  `if put(s); …`, in a block with its own `s`, used the outer one.
  <!-- variableAnalysisOperations.go, reassignVar and visitInit; row ShadowInitializerAssign. Known issues,
       "With go2cs 1.26.11.1 or earlier, an assignment inside a new variable's initializer is lost". -->
- **Each pass of a backward `goto` has its own variables.** A variable declared inside the loop such a `goto` makes
  was one variable for every pass, so closures that kept it all read the last value.
  <!-- Train 39, merge a6414e67b6 (row 90); row GotoLoopVariables. -->
- **An assignment to a variable of a dot-imported package stores in it.** With `import . "example.com/config"` and
  `Count` a variable there, `Count = 5` made a new local variable, so the store was lost, and `p := &Count` pointed to
  a copy. `Count += 2` did not build.
  <!-- Train 39, merges e908209f02 (row 205) and 21a8fa2709 (row 220); row DotImportVariableAssign. The published 1.26.11.1 loses the store too (probe t2dot,
       linux, 2026-12-22). -->
- **A recovered run-time error is an `error` in a program that imports little.** In a program that imports nothing, or
  only packages such as `math` or `unicode/utf8`, `err, ok := recover().(error)` answered false for an index out of
  range, a nil dereference and every other run-time error, and `recover()` after `panic(nil)` gave nil. An unhashable
  map key is now reported by its own type, `hash of unhashable type main.T`.
  <!-- src/core/golib/runtime/RuntimeFallbackErrors.cs, RuntimeErrorPanic.cs, GoEqualityComparer.cs; behavioral row
       RecoverWithoutRuntime; GolibTests RuntimeErrorPanicValueTests, RuntimeErrorClassesTests, NilPanicHookTests,
       NestedUnhashableKeyTests. Go's test/recover2.go and maplinear.go match; interface/embed3.go also needs the
       promotion of an unexported method through an embed. -->
  <!-- src/go2cs/typeNameResolution.go genericAliasTarget, convStructType.go, visitFuncDecl.go, visitSwitchStmt.go,
       convCallExpr.go; behavioral rows GenericEmptyInterface, GoTestProgramShapes. Found by Go's own test programs
       typeparam/issue50109b, issue47925b, typeswitch1, typeswitch2, blank, interface/fail, append, switch, chan/powser1
       and chan/powser2, all ten the same as Go now. -->
- **A waiting system call no longer undoes what another goroutine stored** (Linux and macOS). With
  `rsas := make([]unix.RawSockaddrAny, 2)` and a receive into `&rsas[0]` that waits, the address a second receive
  stored in `rsas[1]` went back to zero when the first one returned.
  <!-- golib NativeStructMarshal.marshalCall: a run reaches the end of its backing, and all of it was written back.
       GolibTests NativeStructMarshalTests.ARecordAnotherGoroutineFillsDuringTheCallKeepsItsValue. R's program m4,
       COORD 20261222T211412Z. -->
- **A deferred call and a method value keep the receiver they had at the statement.** For `outer` embedding `*point`,
  `defer o.Show()` followed by `o.point = other` showed `other`, and `f := o.Show` called later did the same. Go fixes
  the receiver at the statement, and so does the converted code now, through every pointer on the path and for a
  parameter the function points elsewhere. `defer o.Move(7)` and `go o.Later(c)` through such an embed did not build
  in some forms (CS1503, CS1620, CS1615, CS1113), nor did a method promoted through two embedded fields. A method
  value in the index of an increment, `xs[store(o.Get)]++`, saw later writes to `o` too.
  <!-- visitDeferStmt.go pointerPromotedBoxGroup; behavioral row PromotedPointerEmbedDeferGo; census std 0 on
       three targets. P3 NOTE 2 at 105805Z, COORD 111855Z. Fold 3 NITs 1-2 and NOTE 3 (P3 131932Z) ride here,
       COORD 132648Z: parenMethodCalls.go also takes an index callee; the type guard stays, pinned (it
       keeps runtime mfinal.cs.auto's echoed `unsafe.Sizeof((any)(nil))`). P3 170100Z SF1-SF2 fold: the walk
       takes nameablePromotionPath; methodValuePastPointerRefusal.go refuses the rest; four row arms added.
       Reviewer read of b65a06da5d (COORD 174302Z): the result-method shape takes the ᴛ0 snapshot through
       deferGoLateReceiver and deferGoPointerPromotedReceiver; nil arms; unit pin promotedPointerBoxGroup_test.go.
       Follow-up branch claude/p2-promoted-value-embed-defer (COORD 183434Z): pointerMethodBelowPointerEmbed.
       Uniform rule (COORD 191851Z, 195716Z): pointerMethodFinalBox binds the last pointer's box at every defer,
       go and method-value site; GO2CS2026 extends to a method value and to a value below an unexported pointer. -->
  <!-- The defer was lowered into the method's finally, which read the field at exit (deferFinallyLowering.go,
       interfaceMethodValue). Behavioral row DeferNilInterface, arms "receiver's field" and "embedded twice". -->
  <!-- The call was lowered into the method's finally, which reads at exit. deferFinallyLowering.go fixedReceiverAddress;
       behavioral row DeferBindsReceiver; docs/ConversionStrategies-Reference/defer-panic-recover.md, "Only a receiver
       whose address is fixed is lowered". Found by P3 closing claude/c2-defer-nil-interface. -->
- **A deferred or spawned call on a nil interface panics at the statement.** With `c` nil, `defer c.Close()` ran the
  rest of the function before it panicked, and `go c.Close()` ended the program from the new goroutine. Both now panic
  where Go does. The C# reads closer to the Go as well: `deferᶠ(c.Close, ref ᒐ)`.
  <!-- Behavioral row DeferNilInterface; docs/ConversionStrategies-Reference/defer-panic-recover.md, "A nil interface
       receiver panics at the defer or go statement", which lists the three differences that remain. -->
- **A `Recover` promoted from an embedded interface recovers.** With `type wrap struct{ recoverer }`,
  `defer w.Recover()` left the panic running.
  <!-- recoverForms.go isInterfaceMethod; witnessReceiverSnapshot; golib GoFrame.DiscardingCall. -->
- **A type assertion asks for the exact type.** `v.([4]int)` succeeded for a `[3]int`, `case func() any:` took a
  `func() error`, and `v.(chan int)` succeeded for a `<-chan int`, so a program could send on a receive-only channel. An
  assertion to an unnamed struct accepted a struct whose fields had the same names and other types. A value of a
  defined func type, `type H func() int`, passed to an `any` arrived as the plain `func() int`. Each now answers as Go
  does, and so do a type switch, `==` between two interfaces and a `map[any]` key. A channel keeps its direction when it
  is stored in a slice, a field, a literal or a variadic argument. A few forms still ignore an array's length
  ([Known issues](../KnownIssues.md#some-assertions-to-a-type-that-holds-an-array-ignore-its-length)).
  <!-- golib's sized assertion overloads and _ᶠ; rows AssertExactType, GolibTests.SizedAssertionTests. -->
  <!-- golib _ᶜʰ (builtin.ChanAssertions.cs), channel.HasDirection(s) and GoEquals; behavioral row ChanDirectionAssert;
       GolibTests ChanAssertionTests; converter TestChanTypeAssertForms. -->
  <!-- P3's review of claude/c2-chan-direction-literals (F1, F2 and its variadic note); src/go2cs/chanDirectionCargo.go
       markChanDirNarrowSlots and chanDirNarrowedValue; behavioral row ChanDirectionLiterals (followups.go). -->
  <!-- Anonymous structs: merges 931429937b (row 84) and 3b0447f55f (row 146). Func values: 56003797e0 (row 98). Channel
       literals and conversions: 829f7d3e54 (row 69), 484d9a0eb9 (row 47). -->
- **A struct has the methods of another package's type that it embeds, also as an interface.** With
  `type cache[K comparable, V any] struct { sync.RWMutex; … }`, `any(&c).(sync.Locker)` was false, and a generic
  struct that embeds `time.Time` was printed and marshaled to JSON field by field, where Go uses the methods of the
  time. The same held for a struct two or more embeds above a type with pointer methods. Calls written in the program,
  `c.Lock()`, were right. Where a method name occurs at two depths, the shallower one counts.
  <!-- src/gen/go2cs-gen/Templates/StructType/StructTypeTemplate.cs EmitCrossPackage; behavioral test
       EmbeddedGenericPromotion (generic_struct.go, repeated_embed.go) and XpkgPromotedMethodSet (levels.go); GenTests
       CrossPackagePromotedForwarderTests. COORD 20261222T052906Z. -->
- **An embedded type of another package gives the fields Go selects.** With `type Args struct{ Name string }`,
  `type MapArgs struct{ Args }` and `type Far struct{ MapArgs }` in `lib`, and `b` a struct of yours that embeds `lib.Far`
  beside another struct whose `Name` is one embed nearer, `b.Name` read and wrote `lib`'s, where Go takes the nearer one
  ([the forms](../KnownIssues.md#with-go2cs-126111-or-earlier-a-field-that-another-packages-struct-promotes-can-be-taken-for-a-shallower-one)).
  A type that `lib` defines over a
  struct of its own (`type Def Base`) could give the wrong field through a pointer, and an unexported `id` of yours could
  read and change `lib`'s. Beside an embed that declares the name, the program did not build, as in
  `sigs.k8s.io/kustomize/api`.
  <!-- claude/p2-promoted-field-depth-2: go2cs-gen StructTypeTemplate, FieldAccessGenerator, InheritedTypeTemplate; rows
       PromotedShallowestSelection, BoxedForeignDefinedEmbed, ForeignDefinedEmbedNames. Of the library's 18,055 generated
       files 14 lose an accessor that a method hides, and nothing else moves. P2 and account A's reviewer, 2026-12-23. -->
- **An interface call reaches the method Go selects.** With `type T struct{ lib.A }`, where `lib.A` is an interface
  with an unexported `seal`, and your own `func (T) seal() string`, the library's `a.seal()` called your method; Go
  calls the one of the value in `lib.A`, since an unexported name belongs to its package. With
  `type T struct{ lib.M; lib.A }`, where `lib.M` itself embeds `lib.A`, a `*T` in a `lib.A` called the method one
  level too deep.
  <!-- embeddedInterfaceMethodNeedsRecord (foreignUnexportedPromotionRefusal.go); go2cs-gen ForeignPromotions.Find and
       StructTypeTemplate.UnexportedElsewhere. Behavioral row UnexportedNameIdentity. COORD, 2026-12-22. -->
  <!-- go2cs-gen ImplementGenerator.GoSelectedEmbed. Behavioral row CrossPackageInterfaceDepth. COORD, 2026-12-22. -->
- **The template node of `(index . 0).Name` answers for itself.** Through the `Node` interface, `Type` and `Position` of a
  `*parse.ChainNode` of `text/template/parse` were those of the pipeline in the parentheses, or a nil dereference without
  one, and `text/template` named the wrong column when a method called there failed.
  <!-- Row 545 (3338b2b12b, R): ChainNode embeds NodeType and Pos and has an ordinary field Node of type Node. Run by P1 on linux/amd64,
       2026-12-25, beside go1.26.12: wrong with the published 1.26.11.1, equal with 3338b2b12b. -->
- **A method that two embedded types both have is promoted from neither, as in Go.** With
  `type T struct{ C; Decoder }`, where `Decoder` is an interface and `C` has its `Decode` too, `any(T{}).(Decoder)`
  succeeded where Go's fails, and `fmt` could print through a `String` that Go does not find. Calls written in the
  program were always right. The rule holds through a type defined over such a struct (`type Over Two`), and for a
  field that is as deep as the method.
  <!-- go2cs-gen StructTypeTemplate, m_interfaceMethods; GenTests EmbeddedInterfaceTieTests, behavioral row
       PromotedForeignDepth (ifacetie.go). R's random programs, COORD 20261222T141050Z. -->
  <!-- converter definedTypeTiedPromotions.go, go2cs-gen GoMethodHosts.RankedMethods and StructTypeTemplate; behavioral row
       PromotedForeignDepth (definedtie.go). R's random programs, COORD 20261222T195115Z. -->
  <!-- go2cs-gen StructTypeTemplate, DefinedOver; row PromotedForeignDepth (definedtie.go). R's random programs. -->
- **`==` and map keys see a struct as Go does.** For `type T struct{ a int; _ int }`, `T{1, 7} == T{1, 8}` was false
  and the two were two map keys; a blank field now counts in neither, and printing `T{1, 7}` gives `{1 0}`, because
  the value a literal gives a blank field is evaluated and dropped. Two functions that both return
  `struct{ X int }{1}` as an `any` returned values that compared unequal; they are now equal and one map key.
  <!-- go2cs-gen StructTypeTemplate, ComparedMembers and GenerateConstructor; behavioral row GenericStructEquality
       (blank.go). C3's find, COORD 20261221T231603Z. -->
  <!-- Anonymous structs: train 39, merge 3b0447f55f (row 146), row AnonStructEquality. -->
- **`sync.Map` and `map[any]T` compare keys as Go does.** After `conns.Store(c, v)` with `c` a pointer, `Load`,
  `LoadOrStore`, `Swap` and `Delete` through an interface holding `c` did not find the entry, so a registry cleaned up
  through its interface kept every entry. An unhashable key now panics, a NaN is never found again, and
  `CompareAndSwap` with an old value of another type answers false instead of panicking. Lookups of `int`, `string` and
  `float64` keys are also faster.
  <!-- internal/sync/hashtriemap.cs takes golib's GoEqualityComparer.ForKeys and builtin.AreEqual; the identity leg of
       GoEqualityComparer.Equals is for pointers alone; ж<T>.Equals(object) answers for an adapter over the pointer.
       Row InterfaceAssertionMapKey, GolibTests SyncMapGoEqualityTests. Found by the hunter C4 at 691f8bb007. -->
- **Two pointers to one place are equal.** `(*[4]int)(s)` was unequal to a second `(*[4]int)(s)`, `(*[4]int)(a[:])` to
  `&a`, and `unsafe.Pointer(&a)` to `unsafe.Pointer(&a[0])`, and a map keyed by one pointer missed the other. So did a
  pointer made with `unsafe.Add` and the ordinary pointer to the same element, and `atomic.Pointer.CompareAndSwap`
  refused a second `&s[1]`. They are now equal and hash alike, however each was made. One pair of `unsafe.Pointer`
  values stays unequal, an array inside a struct and its own first element ([Known issues](../KnownIssues.md)).
  <!-- src/core/golib/ж.ArrayIdentity.cs; behavioral row ArrayPointerIdentity and GolibTests ArrayPointerIdentityTests.
       COORD's finding and the owner's ruling, 2026-12-21. -->
  <!-- The fold over every pair: train 39, merge bd23c6fe92 (row 155). atomic.Pointer: 48a1efd1ce (row 149). -->
- **The address of a promoted field keeps naming its own struct.** With `type Session struct{ *Conn }` and
  `type Handler struct{ Session }`, and `h` a pointer to a `Handler`, `p := &h.n` followed by `h.Conn = &Conn{}` made
  `p` write the new `Conn`. A method bound or deferred on such a field, as in `defer h.counter.Add(1)`, went to the
  wrong value the same way. Embedding the pointer directly was always right.
  <!-- go2cs-gen StructTypeTemplate, GetPromotedStructMembers' crossesPointer; GenTests
       PromotedFieldBelowValueEmbedTests, behavioral rows EmbeddedPointerFieldIdentity (valuehop.go) and
       CrossPackagePointerEmbedHop. C3's find, COORD 20261221T231603Z. -->
- **A method named `Invoke` on a func type is called.** With `type Handler func(string)` and a method `Invoke`,
  `h.Invoke("a")` ran the func `h` itself. The methods `Clone`, `Method`, `Target` and any other named like a member of
  every C# delegate had the same problem or did not compile.
  <!-- src/go2cs/identifierNaming.go getMethodName; go2cs-gen Common.IsDelegateMemberName; behavioral test DelegateNames;
       GenTests SystemDelegateMemberNamesTests and DelegateMethodForwardTests. -->
- **A function named `Main` in package `main` is the program's own.** A program with `func Main()` beside `func main()`
  called itself again until it ran out of memory.
  <!-- claude/c5-func-named-main (row 163). -->
- **A type assertion finds another package's interface through an embedded field.** For `type W struct{ lib.V }`,
  where `lib.V` has an unexported method that `lib.Sealed` asks for, `v.(lib.Sealed)` and `case lib.Sealed:` read
  false, unless the package that declares `W` also converted one to `lib.Sealed`. `reflect.Type.Implements` read false
  for a pointer to such a type. The same held for a struct with several embeds, and for a generic one. A few assertions
  still read false
  ([Known issues](../KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
  <!-- src/go2cs/sealedThroughEmbed.go; golib GoImplements and TypeImplements ask AdapterRegistry. Behavioral row
       SealedInterfaceThroughEmbed. Found by R's three-package generator. COORD, 2026-12-22. Several embeds and generic
       structs: merge a5b07ec14b (row 297); probes le1, le2 and li3 read false with the published 1.26.11.1, linux,
       2026-12-23. -->
  An assertion also holds where the unexported method comes from an interface below a struct or a field of its name, as for
  a wrapper `type Outer struct{ Span }` over `type Span struct{ trace.Span }` of go.opentelemetry.io, and a method
  `m` of your own is not taken for another package's `m` below an embed.
  <!-- Train 39, e946880a15 (row 500, claude/p2-day-own-name-hidden-2 14c23ec7ca, P2, J89, J103, J146; with P1's rule for J109); rows SealedInterfaceThroughEmbed
       (behind.go, beside.go) and SameNameWrapperHiddenMethod. -->
- **`interface{}` as a type argument is `any`.** For a value of type `Set[any]`, `v.(Set[interface{}])` read false, and
  `case Set[interface{}]:` did not match. The same held inside `[]Set[interface{}]` and in a map. Where the two met in one
  expression, as in a call, the program did not build.
  <!-- claude/c3-empty-interface-argument (row 298); row EmptyInterfaceTypeArgument. The published 1.26.11.1: probe lb1 reads
       false three times, lb2 does not build (CS9174, CS1503), linux, 2026-12-23. -->
- **A pointer to an element of a type parameter's array points into the array.** With `[T [4]byte | [8]byte]` and `d *T`,
  `p := &(*d)[0]; *p = 0` changed a copy, and so did `&b.sum[i]` for a field of type `T`. It concerned a constraint with
  arrays of more than one length, as code for several digest sizes has.
  <!-- Train 39, merge ef262be2ff (row 291); row TypeParamArrayLengths. Probe lc1 loses all three stores with the published
       1.26.11.1, linux, 2026-12-23. -->
- **Values passed to a library's own sealed interface reach the library.** With `func New(options ...option)`, where
  `option` is an interface with an unexported method, `lib.New(lib.WithName{"x"})` compiled and ran, and the library's
  call of that method did nothing or got a zero value. The same held for a function type, a generic type or a deeper
  embed passed to an exported interface. Each call now runs the library's method.
  <!-- src/go2cs/foreignUnexportedPromotionRefusal.go and foreignPromotionRecord.go, go2cs-gen ForeignPromotions.cs;
       behavioral row SealedInterfaceForeignValue. 20 of 27 conversions answered "" on a probe. COORD 20261222T030904Z. -->
- **A store through the address of a variadic parameter reaches the parameter**, as in `p := &opts; *p = append(*p, o)`.
  <!-- Train 39, merge 4f1c9872b2 (row 77); row VariadicParamAddress. -->
- **A package variable is initialized after the variables it reads.** When an initializer reached a variable of another
  file only through functions that call each other, or through a method of a generic type, the variable could be read
  before it was set, and whether it was could change from one conversion to the next. It is now always initialized in
  Go's order.
  <!-- initOrderReach.go computeFuncReach (one answer per call-graph component) and initOrderOperations.go collectRefs
       (callees keyed by Origin); pinned by TestInitOrderRelocationIgnoresVisitOrder. COORD 132621Z; the account-A
       reviewer's NIT 1 (CLEAR WITH NITS, COORD 192253Z): `var F = func() int { return even(2) }` moves outside std. -->
- **A package variable set from a multi-line string literal keeps the literal's indentation.** When the literal was an
  argument of a call that passes several results to another call (`var help = join(split(prefix + "..."))`), and the
  initializer had to wait for another variable, the spaces and tabs at the start of each line were dropped.
- **`make` with a capacity below the length panics.** `make([]int, n, c)` with `c` below `n`, a negative `c` included,
  now panics with `makeslice: cap out of range`, as in Go. One case remains: a capacity of exactly `-1` in a generic
  function that makes its type parameter ([Known issues](../KnownIssues.md#generic-make-with-capacity-minus-one)).
  <!-- golib slice.cs, the constructors a written capacity binds to; go2cs-gen ISliceTypeTemplate for a named slice; row
       MakeSlicePanicRange. -->
- **An untyped rune or complex constant prints as Go prints it.** `next := first + 1`, for `const first = 'a'`, printed
  `{98 false}`, and `const c = 3 + 0i` printed `{(3+0i)}`.
  <!-- claude/c5-hex-float-complex-2 (row 162) and train 39's constant merges. Probes untypedplus and b_compl against the
       published 1.26.11.1, 2026-12-22. -->
- **A type declared in a generic function prints with its type arguments**: `%T` of a local `box` in `g[int]` is
  `main.box[int]`, where it was `main.box`. The error of a failed type assertion between two types of one name can be
  read, where calling `Error()` on the recovered value panicked again.
  <!-- runtime rtype.pkgpath, src/core/runtime/typestring_impl.cs; behavioral row ParenthesizedTypeAssertion
       (samename.go). Found by Go's test/fixedbugs/issue26094.go. -->
  <!-- Local type names: train 39, merge 852f62cab3 (row 89). -->
- **A deferred call that writes through a named array result changes what the function returns.** The write may go
  through a slice, an element pointer or an `unsafe` view of the result, taken before `return v`. A function literal's
  named array result has Go's length.
  <!-- 2026-11-23 (P1): train 3, merges 4029f81426 (claude/p5-doorc-assign-limit d7df22c615: the escaping result's
       storage 901eb8fbf2, the for-clause tuple copy bb687e3e32; the return shape recorded as a known issue) and
       1dfb01cfdc (claude/p5-return-defer-inplace e12b25a4a6: the return assigns in place; the known issue removed).
       docs/phase4/DESIGN-array-pointer-doors.md 21 and 22: the return shape predates door C. -->
- **A pointer parameter that a function literal assigns is read through its new target after the assignment**, where the
  function went on reading the old one. It may also hold nil, and pass it on, as in Go.
  <!-- 2026-11-23 (P1): train 2, merge d4f9ca9311 (claude/p1-f5-closure-rebind e9be5c1897: 65036cc094 "a silent wrong
       read, and an endless loop", e8c6ef082d (CS0029 before), 6cf0ee95c5 (DerefOrNull)); behavioral
       PointerParamClosureRepoint. -->
- **A pointer parameter in parentheses is the pointer.** In `func f(p *T) { x := (p); x.n++ }`, `x` was a copy of the struct, and the
  write was lost. `g((p))`, `return (p)` and `(p) == q` did not build.
  <!-- Train 39, 16bfd07233 (row 514, claude/r-paren-pointer fd976be289, R); row ParenthesizedPointer. The same in 1.26.11.1. Found with
       hugo's common/hugio tests, qt.New((t)). -->
- **A method from an embedded interface counts when a struct is asserted to another interface.** With `nv{worker}`,
  where `worker` is an interface with an unexported `name() string`, an assertion to `namer{ name() string }`, or a
  `case namer:`, answers as in Go.
  <!-- 2026-11-29 (P2): COORD 045859Z, from P6's finding (inbox/COORD/20261129T044407Z-P6.md). golib
       UnexportedMethodPackageMatches read a twin's package from the twins class, which has none; behavioral
       EmbeddedIfaceSecondAssert. The text: ConversionStrategies-Reference/interfaces.md, "A twin's Go package is
       the package of the interface it forwards to". -->
- **A constant stored into a map inside a map has its Go type.** With `config` a `map[string]map[string]any`, a whole number
  written without a type was stored as an `int32`:

  <!-- illustration: the shape of row NestedMapStore -->
  ```go
  config["server"]["port"] = 8080
  port, ok := config["server"]["port"].(int) // ok was false, and port was 0
  ```

  `%T` printed `int32`, and a type switch did not take `case int`. A key had the same error: with `names` a
  `map[string]map[any]string`, a value stored as `names["en"][1]` was not found with an `int` variable that holds 1. A map
  that is not inside another map was right.
  <!-- Train 39, merge 1989e4e0f1 (row 326) for the value, merge 1a2a037387 (row 338) for the key; row NestedMapStore. The
       published 1.26.11.1 gives both wrong results (probes mapval and mapkey, linux, 2026-12-23). -->
- **A string passed to a `go` func literal arrives.** With `name` a string, the goroutine saw nil:

  <!-- illustration: the shape of row GoStmtValueReturn -->
  ```go
  go func(x any) {
      fmt.Println("hello", x) // printed "hello <nil>"
  }(name)
  ```

  It took a func literal with one parameter, of type `any`, and an argument of type `string`. A number, a second
  parameter and `defer` were right.
  <!-- Train 39, merge 1989e4e0f1 (row 326); row GoStmtValueReturn. The published 1.26.11.1 prints nil for a variable and
       for a literal (probe gostr, linux, 2026-12-23); the number and the second parameter are in the probe, defer is
       from fe7ca5d2fd's message. -->
- **A type assertion finds an interface embedded two levels down.** Where a struct embeds a struct that embeds an
  interface, an assertion to that interface was false:

  <!-- illustration: the shape of row EmbeddedIfaceSecondAssert -->
  ```go
  type base struct{ Store } // Store is an interface
  type service struct{ base }

  var v any = service{base{memory{}}}
  s, ok := v.(Store) // ok was false
  ```

  A `case Store:` was not taken, and an assertion to a smaller interface, with some of `Store`'s methods, was false too.
  The assertion was false, and is true now, also when a field of the struct has the interface's name, as in
  `type labeled struct{ base; Store string }`.
  <!-- Train 21, merge f74324baa4 (claude/p2-embed-iface-depth2); for the hidden name train 39, merge b92a06feba (row 339); row
       EmbeddedIfaceSecondAssert. The published 1.26.11.1 answers false for the value, the pointer, the smaller interface
       and the hidden name (probes deepassert, deepother and hidden, linux, 2026-12-23). -->
- **`encoding/json` leaves out an `omitzero` field of an interface type when Go does.** With
  `type zeroer interface{ IsZero() bool }`, a field `At zeroer` that has the tag `json:"at,omitzero"` was written
  even when its value's `IsZero` returns true.
  <!-- Train 39, merge 1a4c73910b (row 354, COORD); found by G in Kubernetes' apimachinery. The published 1.26.11.1 writes the
       field (probe omitz, linux, 2026-12-24). -->
- **Two functions that each declare a local type of one name keep them apart in an unnamed struct.** Code for reading JSON
  often has this form, one method for each type:

  <!-- illustration: the shape of row LocalTypeLift -->
  ```go
  func (v *Volume) UnmarshalJSON(b []byte) error {
      type tmp struct {
          Name string `json:"label"` // the tmp of Server.UnmarshalJSON has `json:"name"`
      }
      var s struct {
          tmp
          ID any
      }
      err := json.Unmarshal(b, &s) // read "name", now "label" as in Go
      v.Name = s.Name
      return err
  }
  ```

  The second method decoded through the fields of the first one's `tmp`. Where it used a field that only its own `tmp` has,
  it did not build. gophercloud and go-openapi's `spec` have the form.
  <!-- Train 39, merge 492965cb64 (row 357, claude/c3-local-type-lift af1e47578a); row LocalTypeLift. The published
       1.26.11.1 reads the other type's name (probe localtag), and stops with CS1061 or CS0030 (probes localtmp and
       localtmp2, linux, 2026-12-24). The modules are from af1e47578a's message. -->
- **A sum of a number type of your own and a constant shift wraps.** With `type hash uint32` and `h` a `hash` of 4000000000,
  `h + (1<<31 - 1)` gave 6147483647, where Go gives 1852516351. A plain `uint32` was right.
  <!-- Train 39, 250d35f1ac (row 377, P5). The published 1.26.11.1 gives the wrong number (probe hwrap, linux,
       2026-12-24). -->
- **A nil `[]struct{}` stays nil when it is sliced.** After `var s []struct{}`, `s[:0] == nil` was false. A nil slice of
  another element type was right.
  <!-- Train 39, d85dbb94dc (row 383, COORD). The published 1.26.11.1 gives false for s[:0] and s[0:0:0], and is right for []int and
       [][0]int (probe nilzero, linux, 2026-12-24). -->

### Starting, stopping and stack traces

- **Packages initialize in Go's order.** A converted program's entry point initializes every package it uses before
  `main`, in the order Go does, where 1.26.11.1 initialized a package outside the standard library when .NET first
  touched it. A package variable whose initializer starts a goroutine and waits for it no longer hangs. Some shapes
  remain, each with a workaround
  ([Known issues](../KnownIssues.md#package-initialization-outside-the-standard-library)).
  <!-- Train 22, merges 884cffe787 (claude/p5-package-var-init bbad7f0788, W1 and W2) and 9227361baa
       (claude/p5-m17-goroutine-init 88d5e1c000, hunt m17). Companion page, "Package initialization". -->
- **Deadlocks and fatal errors read as Go's.** When every goroutine is blocked, the program prints Go's
  `fatal error: all goroutines are asleep - deadlock!` with its goroutines and exits with status 2, where it hung;
  `GO2CS_DEADLOCK=0` turns the check off ([Tuning](../Tuning.md)). Concurrent writes to a map, an unrecovered panic of a
  struct or pointer, a reused `sync.WaitGroup` and an unhashable map key now end with Go's messages, and `==` on
  arrays follows Go's rules.
  <!-- Train 22, merges 343c922b00 (claude/g-deadlock-detect 22c86d540b) and 7bc52c8373 (claude/g-map-race-text
       4438d2747f); train 20, merge 0a7d4ed97e (claude/p4-wg-reuse 2d4dee7c2f). Tuning.md's deadlock paragraph names
       GO2CS_DEADLOCK and GO2CS_DEADLOCK_GRACE_MS; Limitations.md where detection is off. -->
- **Stack traces and `runtime.FuncForPC` name functions as Go does.** Every
  function literal now carries its Go name in a `[GoFunc]` attribute (`[GoFunc("main.func1")] () => …`, and
  `(*runner).fork.func1` for one inside a method), and a frame of a method body is named as Go names the method. A
  stack trace, a panic's trace and `runtime.FuncForPC` print those names, on every converted platform.
  <!-- 2026-11-23 (P1): train 6, merge 4029e7f3d4 (claude/c1-literal-names-t6 6d33e12c75): golib GoFuncAttribute
       832b50c1e8, the converter aaf504e10b ("every function literal carries GoFunc"), runtime e67d2eac5c ("a literal's
       frame is named from its GoFunc attribute first"), behavioral LiteralFrameNames be4a4eae9c (red first); the corpus
       regen 561f10a45b (560 files on four targets). Method frames: train 4, merge 027073dd1f (c1-glyph-methods), runtime
       82b890a1b1 ("a function literal in a method is named under the method's receiver, as Go names it") and
       GlyphLibraryFrameNames f4175e4135. Samples: ConversionStrategies.md (GetPrintLn.func1) and
       defer-panic-recover.md ((*runner).fork.func1). -->
- **A helper that passes its skip count on reports the right line in an optimized build.** `zap.Stack` calls
  `StackSkip`, which adds one and calls on down to `runtime.Callers`; the stack began one function too far out.
  <!-- claude/p5-record-spelling, train 39, merge a1a01918bd (row 199); behavioral test CallerViaInterface. zap v1.28.0
       TestStackField. -->
- **A function go2cs renames keeps its Go name in traces.** A method named `ToString` or `Invoke` was printed as
  `main.str.ΔToString`; stack traces, `runtime.Caller` and `runtime.FuncForPC` now print `main.str.ToString`.
  <!-- claude/p2-delegate-names-followups, merge a2a5042679 (row 180); row DelegateNames. The published 1.26.11.1 prints the
       mark (probe u5trace, linux, 2026-12-22). -->
- **A stack taken while packages initialize ends as Go's does.** What runs beneath a package variable's initializer or an
  `init` function is `runtime.doInit` and `runtime.main` for `runtime.Callers`, and no function or file of the generated code
  is shown.
  <!-- Train 39, claude/c4-jan-init-frames 29b3ae6c8f (row 437, C4); row InitFrameNames. Go's test/fixedbugs/issue29919 passed
       with 1.26.11.1 and not with the state before this row. -->
- **A call that stands below the first line of its statement reports its own line** where it passes a string literal to an `any`
  parameter, as `entry("one", 1)` in a list of arguments over several lines. `runtime.Caller`, and `log` with
  `Lshortfile`, named the first line of the statement.
  <!-- Train 39, claude/c3-jan-literal-call-line 2eea438090 (row 443, C3); row CallerLineLiteralArgs. ginkgo's report of a
       DescribeTable. -->
- **`runtime.Callers` from `main` ends as Go's does**, with `runtime.main` and `runtime.goexit` beneath `main.main`. With
  `SetReportCaller(true)`, `github.com/sirupsen/logrus` printed no function and no file for a call made directly in `main`, and
  `%+v` of a `github.com/pkg/errors` error left the last two lines of Go's stack out.
  <!-- Train 39, claude/c5-callers-below-main e780dc6cb5 (row 459, C5); row CallersBelowMain. The same in 1.26.11.1. pkg/errors v0.9.1:
       the A reviewer, seven forms as Go, two before. -->
- **A handler that recovers a panic sees where it happened.** In a deferred function, `runtime.Callers` and `runtime.Caller` list the
  functions that panicked, for an index out of range, a failed assertion, a write to a nil map and the other runtime errors, and
  past functions that have a `defer` of their own, such as `defer mu.Unlock()`. `debug.Stack` prints them where Go does, after
  `panic(...)`: `chi`'s `Recoverer` begins with the function that panicked.
  <!-- Train 39, c53b0f2cb2 (row 493, claude/c4-day-panic-frames 413fdfa81d, C4); row RuntimeCallerFrames (panicframes.go, panicpath.go).
       Silent in earlier releases: the frames were missing, or at the end of the printed stack. -->
- **A log line inside an inline middleware names its own line.** In a function literal that another literal returns,
  `func(next http.Handler) http.Handler { return http.HandlerFunc(func(…) { … }) }`, `runtime.Caller`, `log.Lshortfile`, `slog`'s source
  and stack traces reported the line where the outer statement starts.
  <!-- Train 39, 42b718d19c (row 499, claude/c4-day-literal-lines b0cb437726, C4); row CallerLineLiteralArgs (middleware.go). Silent, in
       1.26.11.1 as well. The library's position records follow. -->
- **`runtime.Goexit` ends the goroutine also where a deferred function panics and a function further out recovers.** The goroutine went on
  living. `t.FailNow` and `t.SkipNow` end a test that way, so a test could go on after them.
  <!-- Train 39, 78d3d74677 (row 509, claude/h-goexit-outer-recover 77188116e5, H, J116); rows GoexitDefers and GoexitFromMain. Silent, in 1.26.11.1 as
       well. -->

### `reflect` and `unsafe`, now Go's

These are for code that uses `reflect` or `unsafe`. Most of them gave another answer than Go with no error.

- **Decoding JSON into a nil slice or map of arrays fills the arrays.** With `x := [][2]int(nil)`,
  `json.Unmarshal([]byte("[[1,2]]"), &x)` left `[[]]`, with no error, where Go gives `[[1 2]]`. The same held for a
  nil that came from a parameter or a function's result, and for a struct field with the array under two containers,
  such as a GeoJSON polygon's `[][][2]float64`. Where the array's length cannot be known, as in some generic code,
  decoding panics and names the type.
  <!-- src/go2cs/typedNilInterfaceBoxing.go pointerBoundaryAccessor, fieldDimsCargo.go fieldCargoDims, golib
       GoReflect.PointeeDims.cs, reflect value_impl.cs SetLen, MakeSlice and MakeMapWithSize; behavioral row
       NilSliceArrayLength. Found by the account A reviewer on 8e69c097d8; the nested shapes by this seat's probe. -->
- **`reflect` reports the length of an array it reads out of a map or a func type.** `Value.Type()` of a value read
  from a `map[string][2]int` said `[]int`, and `%T` of a `func([2]int) [3]int` printed `func([]int) []int`. Five
  positions still carry no length, and `Len` refuses there: [Known issues](../KnownIssues.md) lists them.
  <!-- src/core/reflect/value_impl.cs, mapEntryDims: MapIndex and the MapIter binding now type an entry with the map
       descriptor's keyDims and arrayDims. Found by the O2 fold's StructLoadCycleFieldTwins row (hosted Output red at
       79f7e875bf, one line); pinned there by a non-twin control, mapdims(). COORD's wording, 2026-12-10. -->
  <!-- The mark: COORD's ruling of 2026-12-10 routed this to T33 if it is READY before assembly, else to T34; the mark
       follows the train it lands on. Source: row ReflectFuncTypeStringDims (red at master on 18 of 20 lines, matching
       go run once cured) and the cure in golib's goFuncTypeString with rtype.String's cargo. A position whose
       descriptor carries no length still prints []T; that spelling is queued item C beside the dims-less refusal in
       KnownIssues. Found by the i9 MAKEFUNC re-check's FuncOf probe. -->
- **An array type keeps its length wherever `reflect` reaches it.** `reflect.TypeFor[[4]int32]()`, the element of a
  nil `*[4]int`, of a `[]*[4]int` or of an empty `map[string][4]int`, a map's array key behind a pointer, the type
  `reflect.New` makes, and a nil slice or map of arrays stored in an `any` all answer `Len`, `Size` and `%T` as Go
  does. Where the length cannot be known, the type prints with a question mark, `[?]int`, instead of as the slice type
  `[]int`, and `Len` panics by name
  ([Known issues](../KnownIssues.md#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value)).
  <!-- Queue item D, claude/i9-typefor-dims, stacked on claude/i9-slice-array-addr-dims (COORD rulings 2026-12-07:
       scope, base, and the map-key limitation disclosed here). Guard: src/tests/Behavioral/ReflectTypeForArrayDims;
       the converter emits Go's own TypeFor body, TypeOf((*X)(nil)).Elem(), at the call site. The array-of-named
       limitation is COORD ruling (a) on i9's RED: its typed nil would carry the named element's length, and golib's
       MakeSizedArray follows that cargo into the named element and throws where recover() cannot see it. The crash
       seat on master lifts it. -->
  <!-- I9-NILPTR-DIMS, claude/p2-nilptr-dims on claude/i9-typefor-dims df695f89bd (COORD ruling 2026-12-07T21:50Z).
       Guard: src/tests/Behavioral/NilPtrArrayDimsProducers, 22 lines output-compared, 17 red at df695f89bd. The
       "interface with methods" clause it carried is gone: P2-DIMS-FOLLOWON measured those shapes equal to go run. -->
  <!-- P2-DIMS-FOLLOWON step 1, claude/p2-dims-followon (COORD rulings 2026-12-08T05:45Z and 06:32Z). Guard:
       src/tests/Behavioral/ReflectArrayDimsCarriers, 34 lines output-compared, 13 red at 6983c808c9. -->
  <!-- P2-DIMS-FOLLOWON E1 (COORD rulings 2026-12-08T08:55Z and 09:42Z). Guard: src/tests/Behavioral/ReflectNilSliceDims
       rows 7, 8 and 7m, red at 43232038925. -->
  <!-- P2-DIMS-FOLLOWON c type level (COORD ruling 2026-12-08T08:55Z, item iv). Guard:
       src/tests/Behavioral/ReflectSliceArrayPtrDims, 22 lines output-compared, 16 red at 914ef0eabc. -->
- **A type defined over a named array type has that type's length in `reflect` and in what `fmt` prints.** After
  `type E [3]int; type E2 E`, `reflect.TypeFor[E2]().Len()` was 0, `reflect.Zero` and `reflect.New` made an array
  with no elements, and a `[2]E2`, a map with `E2` as its key or value, and a struct field of type `E2` said so too.
  <!-- 7546a732ca (row 513), C1's own generator (2026-12-24): eaed2e8369. golib's DefinedArrayDims takes the length of the type
       it is defined over where the marker is a name and not a [N]. On the day's tip fmt.Printf("%T", [][2]E2{}) panicked
       ("descriptor cargo ... disagrees with its stamp"), which 1.26.11.1 printed. Row ReflectNamedArrayIdentity;
       GolibTests DefinedArrayDescriptorTests. -->
- **`reflect.Value.Convert` between pointer types follows Go's rule.** Converting a pointer to a pointer type Go
  refuses, such as `*int` to `*float64`, now panics with Go's `cannot be converted`, a nil pointer included, where it
  answered a pointer to the same storage. `CanConvert` and `ConvertibleTo` already answered no.
  <!-- T33 is the status mark for a bullet that lands with train 33 (this draft's LANDED/HOP marks have no train mark
       yet). I9-VALUECONVERT-PTR-OVERREACH, c89cb8d786 (VALUECONVERT 73c310a9ad);
       GolibTests ValueConvertPointerRuleTests. Merged into the restack at 9d55b08f16. -->
- **`reflect.NewAt` and a pointer cast through `unsafe.Pointer` read memory as Go does.** `reflect.NewAt(T2, p)` over
  a variable of another type read a zero value and lost its writes; it now reads the variable as `T2` (a `float64` as
  `uint64`, a struct as a struct of the same fields). `(*Vec)(unsafe.Pointer(&p.A))`, over a struct's first field,
  aliases the struct instead of panicking. A pair with no one representation still panics, naming both types. A value
  of a named pointer type, `type P *T`, written to or read from an interface's two-word header is a pointer, as in Go.
  <!-- I9-NEWAT-CROSS 66a1b3caef (NewAtCrossPointee); NEWAT-FIRSTFIELD 14ed7825df (NewAtFirstField, f9f8f072eb);
       I9-CAST-OUTWARD-CONTAINER a465e253b9 (CAST-OUTWARD 053d6bc06f, CastOutwardContainerTests); P5 NAMEDPTR
       b00ff952a9 (InterfaceHeaderNamedPointer, 13 rows equal to Go 1.26.11; trial seat fa8654a509). The remaining
       divergences are disclosed in docs/KnownIssues.md. Restack tip fe8676ff09. -->
- **An `unsafe.Pointer` read through `reflect` is still the same pointer.** `reflect.ValueOf(u).UnsafePointer() == u`,
  for `u` an `unsafe.Pointer`, was false. So was `unsafe.Pointer(uintptr(u)) == u` once `fmt` had printed `u` with
  `%p`, or `reflect`, `hash/maphash` or a printed map's keys had read it, and that rebuilt pointer missed its own entry
  in a map. All of them now answer as Go does.
  <!-- 2026-12-22, claude/c1-reflect-unsafe-pointer: reflectPointerToken (src/core/reflect/value_impl.cs) registered the
       Pointer object under its number where the registry needs what it points at. Held by the row
       InterfaceHeaderPointerFamily, "UnsafePointer of an unsafe.Pointer Value" and "unsafe.Pointer rebuilt after %p",
       both red without the fix. Published 1.26.11.1, run 2026-12-22: false on
       every route. -->
- **A type defined as `unsafe.Pointer` reflects as one.** For `type P unsafe.Pointer`, `reflect` says
  `Kind() == reflect.UnsafePointer`, where it said `reflect.Struct`, so `fmt` prints a `P` as the pointer and not in
  braces, and `IsNil`, `Pointer`, `UnsafePointer` and `ConvertibleTo` answer as Go does. `reflect.Value.SetPointer`,
  which panicked, stores the pointer, for a `P` and for an `unsafe.Pointer`.
  <!-- 2026-12-22, claude/c1-unsafe-pointer-kind: GoReflect.KindOf and ZeroValueOf (golib), reflectPointerToken and a
       hand-owned SetPointer (src/core/reflect/value_impl.cs). The row: NamedUnsafePointerReflect. -->
- **A pointer to an array converted to a pointer to another array type is the same pointer.** With `type arr [3]int`
  and `var b arr`, `(*[3]int)(&b)` reached `b`'s elements but was equal to no other pointer, `unsafe.Pointer` and
  `weak.Make` of it did not name `b`, and a nil `*arr` converted this way panicked. `(*arr)(&a)` for `a` a `[3]int`,
  and `*(*[3]int)(&h.s) = v` in a file that does not import `unsafe`, did not compile. All of them now do what Go
  does, and so does the same conversion made with `reflect.Value.Convert`.
  <!-- 2026-12-22, claude/c1-array-pointer-conversion-own: src/core/golib/ж.SharedArrayBox.cs, IGoArrayStorage.cs,
       src/go2cs/arrayPointerConversion.go. The rows: ArrayPointerConversion; GolibTests SharedArrayPointerTests. -->
- **`%p` prints the number `unsafe.Pointer(p)` carries.** `fmt`'s `%p`, `reflect.Value`'s
  `Pointer` and `UnsafePointer`, and the order `fmt` prints a map with pointer keys in, now read the same number as
  `unsafe.Pointer(p)`, so `fmt.Sprintf("%p", p) == fmt.Sprintf("%v", unsafe.Pointer(p))` holds as in Go. A pointer to
  storage that holds no references reports its pinned address, and the pin lasts as long as the pointer. A
  number read from `reflect.Value.UnsafeAddr` and turned back into a pointer, including through the field's
  underlying type, now names the field, where its first dereference panicked.
  <!-- 2026-11-23 (P1): train 6, merge a61eec7463 (claude/h-pfmt-identity 8426a92c29), COORD's %p ruling 2026-11-22,
       option A (1721a77ac4). The text: ConversionStrategies-Reference/pointers.md, the order-token paragraph and the
       convert-back paragraph (gojq's code tests); docs/phase4/DATA-pfmt-identity-2026-11-22.md. -->
- **A pointer word stored through `*unsafe.Pointer` or into a func variable is
  kept.** `*p` and `*p = v`, where `p` is a `*unsafe.Pointer` that names a word of C memory or of Go memory rebuilt
  from a number, read and write that word. Storing a func value's word into a func variable through `unsafe.Pointer`
  now sets the func, where the write was lost. A word that is not a func value's word, or that names a closure
  nothing else holds, panics by name ([Limitations](../Limitations.md)).
  <!-- 2026-11-23 (P1): train 1, merge 90e20f2d49 (claude/h-cgo-32 c41bb9d3a1: the word doors df230c8d43; nil-holding
       managed slots a40cceb435 and d02c2dda3b); train 5, merge 3d7d5e6ec0 (claude/h-tc13-funcword 4dac8b5fc6: the
       func-word lost write, w4). The text: ConversionStrategies-Reference/pointers.md "The pointer WORD through a
       `*unsafe.Pointer`" and Limitations.md's two func-word bullets. -->
- **A write through `(*unsafe.Pointer)(unsafe.Pointer(&p))` reaches `p`.** Where `p` is a `*T`,
  `*(*unsafe.Pointer)(unsafe.Pointer(&p)) = w`, and `atomic.StorePointer`, `SwapPointer` and `CompareAndSwapPointer` on
  that address, now write `p` itself with any `unsafe.Pointer` value; most of these wrote a copy, and `p` kept its
  value with no error. The assignment also writes a `uintptr`, and a map or a channel from `nil` or another
  variable's word. A write into any other type through it stops the conversion with `GO2CS2027`, naming it
  ([Known issues](../KnownIssues.md#unsafe-pointer-slot-write)).
  <!-- 2026-12-22 (C1): claude/c1-unsafe-cast-store, composed with claude/g-unsafe-slot-write and its follow-ups. The
       text: ConversionStrategies-Reference/pointers.md "The pointer-word STORE". Rows UnsafePointerCastStore and
       UnsafePointerSlotWrite. -->
- **A pointer rounded to a boundary keeps its buffer.**
  `unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)` is how a program finds a 64-byte boundary. The
  result did not hold `buf`, so after a garbage collection moved the buffer, the program read and wrote other memory
  with no panic, and could end in a .NET runtime error.
  <!-- src/go2cs/pointerArithmetic.go, golib unsafe.Number and unsafe.MoveTo; behavioral row RoundedPointer, GolibTests
       RoundedPointerTests. Found answering COORD's question on the identity seat, 2026-12-22; the same at cb4422509e. -->
- **A slice or string read out of a header the program built has the program's data.**
  `h := reflect.StringHeader{Data: d, Len: n}` followed by `*(*string)(unsafe.Pointer(&h))`, and the same with
  `reflect.SliceHeader`, gave an empty value or other data. gin's `StringToBytes` converts this way. A header type of
  the program's own works too.
  <!-- golib HeaderValues (ж.HeaderValueBox.cs); behavioral row HeaderReadBack. COORD 20261222T061427Z.
       The field of a struct laid over another: headerStore.go; behavioral row HeaderStoreCommits. COORD 20261222T090154Z. -->
- **A pointer to an array converted to a pointer to a shorter one has the shorter length.** With `var k [32]byte`,
  `v := (*[16]byte)(unsafe.Pointer(&k))` had 32 elements, so `v[:]` and `range v` ran too far and `*v = [16]byte{}`
  cleared all of `k`. A view that cannot share the array's memory now stops at its first read or write with a message
  that names it.
  <!-- claude/c4-array-view-length, merge 349bf03114 (row 172); row ArrayPointerShorterView, GolibTests
       ArrayPointerLengthTests. The published 1.26.11.1 is wrong (probe z2short, linux, 2026-12-22). -->
- **A pointer moved out of its array stops the program instead of touching other memory.** With
  `type T struct { arr [4]int; n int }`, `(*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))` is `&t.n` in Go. go2cs
  keeps the array apart from the struct, so a read gave a wrong value and a write went into another object, with no
  error. Both now panic by name; start from the struct and `unsafe.Offsetof(t.n)`, which works as in Go
  ([Known issues](../KnownIssues.md#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written)).
  <!-- golib NativeExtent, NativeBox; GolibTests OutsideItsArrayTests; behavioral row RoundedPointer (moves). -->
- **`unsafe.Slice` shares the memory it is given.** `unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b))` over a
  `[]byte`, `unsafe.Slice((*byte)(unsafe.Pointer(&a)), len(a))` over an array, a number or a struct, and the same
  through `unsafe.SliceData` made a copy: writes on either side did not reach the other. Each now shares the storage.
  A length past the storage read unrelated memory and now panics by name, which also stops `unsafe.Slice(&m[0][0], 6)`
  over a `[3][2]int32`, a flattening Go allows. A pair whose elements hold references in different layouts is refused
  by name ([Known issues](../KnownIssues.md)).
  <!-- golib ReinterpretWindow (ж.ElemRefBox.cs), reached from unsafe.Slice after ElementWindow; GolibTests
       UnsafeSliceReinterpretAliasTests, 9 cases, 7 red with the window neutered; PointerWordViewTests pins the PT
       refusal. COORD's ruling 2026-12-20 ("alias, not refuse") and its NEWS order: a refusal became an alias. -->
  <!-- src/core/unsafe/unsafe.cs ArrayWindow and HeldSlice; behavioral row UnsafeSliceArrayPointer and GolibTests
       UnsafeSliceArrayPointerTests. Found by G beside the array-window address seat; the 2-D read by the account-A
       reviewer on i9's Note A; COORD, 2026-12-21. -->
- **`unsafe.Pointer` of an array pointer into the middle of a slice names that element.** For `w := (*[2]int)(s[1:])`,
  reading or writing through `unsafe.Pointer(w)` reached `s[0]` where Go reaches `s[1]`. `w[0]` and `w[1]` were always
  right.
  <!-- src/core/golib: IArray.WindowLow, PinnedBuffer.OfWindow and WindowPointer, and the readers of the pin; behavioral
       row ArrayWindowAddress and GolibTests ArrayWindowAddressTests. COORD's finding, 2026-12-21. -->
- <a id="protobuf-reads-and-writes-its-messages"></a>**`google.golang.org/protobuf` reads and writes its messages.**
  Marshalling, sizing or merging a message with a repeated field or an optional enum panicked, and `reflect/protodesc`
  could not start. protobuf reads the first word of a slice as a pointer, a `*Enum` field as `**int32` and a `[]*Msg`
  field as a slice of pointers. These work now, and a store that cannot work is warned about at the conversion
  ([Known issues](../KnownIssues.md#a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost)).
  Several goroutines can marshal one message while memory is collected, and a message held by value in a struct keeps
  its message, list and map fields under reflection, so `proto.Equal` and `protojson` see them.
  <!-- golib PointerWordViews.cs, unsafe.cs OfWordValue; converter headerStore.go. Behavioral row PointerFieldWords; GolibTests
       PointerFieldWordTests; converter TestPointerWordStoresCommit. protobuf's own tests: P5's hosted run. -->
  <!-- golib ManagedPointerTokens.IsTokenArithmetic, Resolve, CarriedAt. GolibTests TokenOwnerTests; behavioral row
       TokenOwnerUnderCollection. Found by P5's run of protobuf's TestParallelMarshalMixed. -->
  <!-- Messages held by value: train 39, merge fd81780db4 (row 245); behavioral test NewAtFirstField. A program over structpb,
       eight goroutines that clone, marshal and compare under collection, gives Go's output at 65e2f23e4c; with the
       published 1.26.11.1 it did not convert (linux, 2026-12-23). -->
- **`reflect.Copy` between overlapping parts of one slice keeps every element.** `reflect.Copy(s[1:], s)`, through
  `reflect.ValueOf`, repeated the first element. `reflect.MakeMap` of a map whose values are arrays keeps the arrays'
  length in its type.
  <!-- claude/p6-reflect2-as-published, train 39, merge ea9e72757e (row 239). The published 1.26.11.1 gives [1 1 1 1] and
       map[string][]int (probe rcopy, linux, 2026-12-23). -->
- **`reflect.NewAt` of a nil pointer is a nil pointer.** It answered a pointer to a new zero value, so protobuf's
  `proto.Clone` of a nil message gave an empty one.
  <!-- claude/p5-newat-nil, train 39, merge 9ea0cfcc80 (row 208); behavioral test ReflectNewAtField. protobuf v1.36.12's own
       protodesc TestNewFile, 2026-12-22. -->
- **A nil map or channel is nil as an `unsafe.Pointer`.** `*(*unsafe.Pointer)(unsafe.Pointer(&m)) == nil` was false
  for a nil map `m`. For another map the pointer is the one `reflect.Value.Pointer` answers.
  <!-- converter convCallExpr.go reinterpretManagedEmission; unsafe.Pointer.OfWordValue. Behavioral rows UnsafePointerWordRead,
       AtlasNamedRefusals; reflect 451 + 15 on windows, linux-x64, linux-arm64, osx-x64 and osx-arm64. -->
- **A handle read as an `unsafe.Pointer` is its value.** `*(*unsafe.Pointer)(unsafe.Pointer(&h))` was the address of `h`
  when `h` has a defined type over `uintptr`, as `windows.Handle` has.
  <!-- converter convCallExpr.go reinterpretManagedEmission. Behavioral row UnsafePointerWordRead, converter test
       TestUnsafePointerWordReadTakesTheStoredWord. lazygit v0.67.0's integration tests, 2026-12-23. -->
- **A slice or string changed by storing its header changes.** `*(*sliceHeader)(ptr) = *(*sliceHeader)(val)`, and a
  store through `reflect.SliceHeader` or `reflect.StringHeader` (`h.Len = n`), lost the write or stopped the program;
  they now change the slice or string. A store through the address of a header field (`p := &h.Len; *p = n`) and a few
  rarer forms still do not ([Known issues](../KnownIssues.md#some-stores-through-a-slice-or-string-header-are-lost)),
  and the conversion warns where that address is taken (`GO2CS2029`).
  <!-- headerStore.go, golib HeaderStore.Copy and SliceHeaderBox's kept word, go2cs-gen IsHeaderShaped's number word;
       behavioral row HeaderStoreCommits. COORD 20261221T211023Z. -->
- **`unsafe.Offsetof` of a promoted field counts from the outer struct in a generic function.** For
  `type S[K any] struct{ A K; Embedded }`, `unsafe.Offsetof(d.B)` with `B` in `Embedded` gave the offset inside
  `Embedded`.
  <!-- convCallExpr.go unsafeFieldOperandPath and unsafe.cs Offsetof; behavioral row UnsafeOperations (offsetof.go).
       Found by Go's test/fixedbugs/issue53137.go. -->
- **Under Native AOT, `reflect.ValueOf(f).Pointer()` answers one number for one function.** Two reads were unequal, so a
  table of handlers keyed on the number never found its entry, and `fmt.Sprintf("%p", f)` changed from call to call. A
  program run without Native AOT was always right.
  <!-- golib ManagedPointerTokens.MethodKey, read by reflect/value_impl.cs delegateMethodToken: Native AOT builds a new
       MethodInfo per read of Delegate.Method. Behavioral row FuncPointerIdentity. Found by i9's AOT pass over the train's
       new rows (ConstraintFuncValue). COORD, 2026-12-22. -->
- **A field read through a pointer made from `unsafe.Pointer` reads the struct beneath.** For `type d s`,
  `(*d)(unsafe.Pointer(&s)).x` compiles and reads and writes `s`, also through a chain of defined types, a generic
  one, or one over another package's struct.
  <!-- 2026-12-06 (G): claude/g-defined-ptr-field-access, COORD ruling (the protobuf scope's converter wall:
       impl's MessageStateOf reads ms.atomicMessageInfo through type messageState MessageState). Red at
       961eca583c, 14 sites, CS1061/CS1929; behavioral DefinedTypePointerFields. The text:
       ConversionStrategies-Reference/pointers.md, "A DEFINED type over a struct takes the properties of the
       struct beneath". -->
- **An interface can be read as Go's two words.** `(*eface)(unsafe.Pointer(&i))` gives the type word `reflect` hands
  out and the data word, and a header written back rebuilds the interface, whole or one word at a time
  (`e.rtype = r; e.data = d`), as protobuf and reflect2 do. A pointer cast to a defined type over its first field,
  `(*messageState)(unsafe.Pointer(m))`, views that field, and casts back to the same pointer.
  [Known issues](../KnownIssues.md#an-interfaces-type-and-data-words-through-unsafe-have-four-limits) lists four
  limits.
  <!-- 2026-12-06 (G): claude/g-iface-header-box, COORD ruling (protobuf option 1, golib intrinsics, plus one
       converter arm for the whole store). Red at 00b3f3e93b: "cannot read native memory as main.eface", exit 2;
       behavioral InterfaceHeaderWords; GolibTests InterfaceHeaderBoxTests, FirstFieldDefinitionViewTests. The
       text: ConversionStrategies-Reference/pointers.md, the two sections after "Reinterpreting a pointer to a
       defined type with identical underlying". -->
  <!-- 2026-12-07 (G): claude/g-unsafe-to-first-field-view, COORD W10 ruling (protobuf's next runtime wall:
       ProtoReflect -> LoadMessageInfo -> atomic.LoadPointer(nil)). Red at f452b7c77e, exit 2 with a nil
       dereference; behavioral UnsafePointerToFirstFieldDefinition; GolibTests FirstFieldDefinitionViewTests. -->
- **`unsafe.Pointer(r)` of a pointer receiver keeps the receiver alive** for as long as the pointer lives, when it is
  stored in a struct, returned or handed to a call, so protobuf's `pointer{p: unsafe.Pointer(ms)}` reads the message
  after the method returns.
  <!-- 2026-12-07 (G): claude/g-unsafe-receiver-pinned-box, COORD W11 ruling (protobuf's wall past W10: reflect get
       read "" and Marshal panicked makeslice). Red at ea6a6e0a37, exit 2, "reflect: array index out of range";
       behavioral UnsafePointerReceiverOutlives; unit TestReceiverPointerEmitsItsBoxAtEveryUse; GolibTests
       ReflectOffsetResolutionTests. The text: ConversionStrategies-Reference/pointers.md, "A pointer receiver
       inside its own method"; DESIGN-interior-pointer-root.md 10.12's dated line. -->
- **`reflect.Select` sees a channel of a type of your own.** With `type ticks chan int` and a value waiting in `c`:

  <!-- illustration: the shape of row ReflectDefinedFuncAndChan -->
  ```go
  i, v, ok := reflect.Select([]reflect.SelectCase{
      {Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)},
      {Dir: reflect.SelectDefault},
  }) // always chose the default
  ```

  Without a default the program ended with `all goroutines are asleep - deadlock!`. A `chan int` was right.
  <!-- Train 39, 94a0ae729c (row 372, C1); row ReflectDefinedFuncAndChan. The published 1.26.11.1 gives both (probes
       rselect and rselect2, linux, 2026-12-24). -->
- **`Slice` and `Slice3` of a `reflect.Value` keep the type of the slice.** For `type list []int`, `v.Slice(0, 2)` was a
  plain `[]int` without the methods of `list`. `PkgPath` of a struct type without a name is empty, where it was `main`.
  <!-- Train 39, f7286b9dca (row 369, C1), row ReflectSliceKeepsDefinedType, and 94a0ae729c (row 372). The published 1.26.11.1
       gives both (probe rslice, linux, 2026-12-24). -->
- **An interface type implements another interface that asks for its methods.**

  <!-- illustration: the shape of row ReflectConvertAssignable -->
  ```go
  type Reader interface{ Read() string }
  type Source interface{ Read() string }

  reflect.TypeFor[Reader]().Implements(reflect.TypeFor[Source]()) // was false
  ```

  `AssignableTo` and `ConvertibleTo` were false too, and so was the case where the first interface has more methods. Where
  the first interface embeds the second, and for a type that is not an interface, the answer was right. Kubernetes'
  `apimachinery` asks this question when it converts an object, and kept an `omitzero` field that Go leaves out.
  `text/template` asks it too: it refused a nil result of one interface type for a function that takes another one, with
  "wrong type for value".
  <!-- Train 39, merge 1a4c73910b (row 354, COORD); row ReflectConvertAssignable. The published 1.26.11.1 answers false for
       all of them, and true for one interface and itself (probe rimpl, linux, 2026-12-23). An interface that embeds the
       other: dd22769661's message. The apimachinery reading is G's; text/template: probe
       tmplnil. -->
- **`FieldByNameFunc` works**, on a `reflect.Type` and on a `reflect.Value`. It panicked for every struct.
  `github.com/jinzhu/copier` and go-git's reader of configuration files call it.
  <!-- Train 39, merge 9728fb225f (row 356, claude/c5-field-by-name-func); row ReflectFieldByNameFunc. The published
       1.26.11.1 panics with "cannot read native memory as abi.StructType" (probe fbnf, linux, 2026-12-23). copier and
       go-git's gcfg: C5, cf63eef629. -->
- **A pointer kept in a number type of your own reads back as that pointer.**

  <!-- illustration: the shape of row UnsafePointerWordRead -->
  ```go
  type Handle uintptr

  h := Handle(uintptr(unsafe.Pointer(p)))
  q := *(*unsafe.Pointer)(unsafe.Pointer(&h)) // q was the address of h, now p
  ```
  <!-- Train 39, merge 9553e509f5 (row 365, claude/h-defined-uintptr-pointer, H); row UnsafePointerWordRead. The
       published 1.26.11.1 gives the address of h (probe handle, linux, 2026-12-23). -->
- **Two generic types with a method of one name keep a type each for it.** For two types such as `one[T]` and `two[T]`
  that both have a pointer method `Send(ch chan<- T)`, the method's type in `reflect` lost its channel direction or took
  the other's, and its array lengths were refused.
  <!-- Train 39, claude/c1-jan-receiver-key 1ecb93f1b9 (row 407, C1); row GenericReceiversSameMethod. The A reviewer: 12
       units word by word, 69 words right that were wrong, none the other way. The type of a BOUND method,
       ValueOf(v).Method(i).Type(), still lacks both, for every type (J154). -->
- **A promoted method and a method expression give their array lengths to `reflect`.** `reflect.TypeOf(v).Method(i).Type` for a method
  that an embedded type declares, `func (*Base) Sum(a *[3]int, r *int) error`, had none, so a `net/rpc` server that registered
  such a type stopped at a call with an array argument.
  <!-- Train 39, claude/c1-jan-method-lengths 454c19d3fe (row 452, C1); row MethodTypeArrayLengths, GolibTests MethodFormDimsTests.
       1.26.11.1 answered the client with an error. What it costs in comparisons with the type of a nil func is on Known issues. -->
- **Each type has a pointer number of its own.** `reflect.ValueOf(t).Pointer()`, with `t` a `reflect.Type`, was made from
  the first letters of the type's name, so `main.User` and `main.UserID` had one number. A table that a library keeps by
  that number, as `ugorji/go/codec` does for the types it encodes, could give one type the entry of the other.
  <!-- Train 39, claude/p5-jan-type-number 8a1fede420 (row 426, P5); row ReflectTypeIdentity. The published 1.26.11.1: 77
       named types had 47 numbers (the A reviewer, at 2f38cb506a, the same code). -->
- `reflect.StructOf` takes a field of an unexported type, also one of another package; it stopped with a TypeLoadException.
  <!-- Train 39, claude/c5-structof-unexported f6ac535dba (row 491, C5); golib's GoStructSynthesis. The same in 1.26.11.1. -->
- **A `reflect.Value` that holds an interface is assigned and converted by the interface's type.** `Set`, `SetMapIndex`, `Call`, `Send` and
  `Convert` looked at the value inside, so a `Value` of type `any` that held an `int` could be stored in an `int`, where Go panics.
  <!-- Train 39, 48f1be8453 (row 497, claude/g-reflect-declared-interface 51fc7e6890, G, J107 and J110); row ReflectConvertAssignable
       (declared.go). The same in 1.26.11.1. -->
- **`reflect` does not take a field's value for a struct with that one field.** `Convert`, `Set`, `Append` and
  `SetMapIndex` stored an `int` as a `struct{ N int }`, where Go panics.
  <!-- Train 39, 80385dd4c6 (row 515, claude/g-one-field-struct-convert c4b12b65aa, G, J199); row ReflectConvertAssignable (onefield.go).
       The same in 1.26.11.1. -->
- **`reflect.DeepEqual` of two pointers to one element is true.** `DeepEqual(&table[i], &table[i])` was false where the element of the slice or
  array holds a func or a NaN, and so was `DeepEqual` of two values that each hold such a pointer. A protobuf message that has been used
  keeps one, so a message and its `proto.Clone` were unequal, through testify's `require.Equal` too.
  <!-- Train 39, 5f95e81316 (row 542, claude/p1-jan-deepequal-pointers 1a437af5cb, P1, J262, found by the own tests of go.etcd.io/raft v3.7.0); row
       DeepEqual. The published 1.26.11.1 answers false (P1, linux, 2026-12-25). -->
- **`reflect.DeepEqual` sees a changed `reflect.Value`, `atomic.Pointer` or `sync.Map`.** Two unlike ones were deeply equal, also inside a
  struct, a slice or a map, and so were two `sync.WaitGroup`s, `sync.Pool`s and `weak.Pointer`s. A test that asserts with `DeepEqual` or
  testify's `NotEqual` that a copy differs can pass now, and one that asserts that two `reflect.Value`s are equal can fail, as in Go.
  <!-- claude/p1-day-deepequal-state (P1, J303, found by the own tests of traefik v3.7.16); row DeepEqual (state.go). The same in the
       published 1.26.11.1. -->
- **`reflect` keeps the direction of a channel type that is given by itself.** `reflect.TypeOf((*chan<- int)(nil)).Elem()` and
  `reflect.TypeFor[<-chan T]()` are one-way types, where they were two-way ones.
  <!-- Train 39, claude/c1-day-reflect-call-chan-dir d36201f135 (row 483, C1); row ReflectCallChanDir. Call and Set with a one-way channel
       panicked since the direction of a channel type was first kept; right in 1.26.11.1, never published. A slot whose type does not
       say its direction takes a one-way channel, where Go may stop. go.uber.org/dig v1.19.0 runs with declared constructors. -->
- **A pointer variable is not read or written through a number of its address.** With `n := uintptr(unsafe.Pointer(&p))` kept in a variable
  or passed through a helper, `*(*unsafe.Pointer)(unsafe.Pointer(n))`, the `atomic` functions over it, and a map or a channel read that way
  stop with a panic that says what to do; go2cs 1.26.11.1 read a wrong map there, or a wrong word through a field beside the variable, or
  ended the process. The same in one expression is right, and so is every number of plain storage
  ([Known issues](../KnownIssues.md#reflect-newat-over-a-pointer-rebuilt-from-a-uintptr-reads-another-type-as-a-zero-value)).
  <!-- Train 39, claude/p5-word-refusal 1772283a79 (row 487, P5); row PointerVariableNumberRefused, GolibTests UnsafePointerWordTests. Read by
       the A reviewer: 224 units of 14 routes, 356 of plain words, 108 of a field beside. A mark is kept for the address of a variable that
       holds a .NET reference when it is taken as a number. -->

### Go code that did not build

Each of these stopped the conversion or the C# build. All of them now convert, build and run as in Go, except the last
group, which go2cs refuses by name.

**Generic code.**

- **Generic code that Go programs commonly write converts.** The pointer-method constraint idiom
  (`func F[T any, PT interface{ *T; M() }]`), constraints built from named type sets (`interface{ Integer | Float }`),
  `~string`, `~chan E` and `bool` in a type set, constraints that mix type terms and methods, and a type assertion
  to an instantiated generic interface all convert and run. A site go2cs cannot yet convert is refused by name
  ([Diagnostic codes](../DiagnosticCodes.md): `GO2CS2013`, and `GO2CS2018` for one form of constraint that mixes
  complex numbers with another type). Within its own package, a generic whose constraint lists methods
  converts, where go2cs refused it with `GO2CS2005`.
  <!-- Train 22, merges bcc8d85081, dc23d64667, d736e32520, e278c8ca71, a92536875c, e24bf2bb49, 3036fb7bb4,
       dc8e5a33b1, fcd7945088, 4f1c748952 and the rows of the companion page's "Generic code"; the shape witness:
       train 1, merge 5cd4536a09 (the draft's bullet, in full on the companion page). GO2CS2013 and GO2CS2018 read
       from DiagnosticCodes.md at b84fd81611. -->
- **A type parameter constrained by methods converts.** A generic function or type whose constraint lists methods, and
  whose signature uses the type parameter in a generic type, a result, a map, a channel or a pointer, was refused with
  `GO2CS2005`. The type parameter now stays the Go type, and its method calls go through a small witness type that
  go2cs declares for the instantiation. This works for a constraint, a generic or a type argument from another package
  too, and for a pointer, a func type or another package's value type, so client-go's typed clients and listers,
  `show[S fmt.Stringer](s S)` called with a `time.Duration`, zap's `ObjectValues` and `inspector.All` of
  golang.org/x/tools convert. A function may ask for more than the generic type it returns: with
  `type Holder[S Labeler] struct{ … }` and an interface `Both` that embeds `Labeler`, `func Hold[S Both](s ...S) *Holder[S]`
  takes a pointer too. A constraint with a method and a type term, `interface{ ~int; String() string }`, compiles
  however its type parameter is bound. A site the witness cannot place is refused with `GO2CS2013`, which names it, and
  a few calls that give another package's generic a value type still do not build
  ([Known issues](../KnownIssues.md#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build)).
  <!-- R shape-witness stage 1, READY 2026-11-19 11:53Z at 202d0ee3ad (inbox/COORD/20261119T115335Z-R.md), P3's
       review fixes at 529de5fc92, tip 5a4655646b (20261119T201550Z-R.md, run 8 20261119T224840Z-R.md). Stage 1 is
       same-package constraints only; %T and stack traces naming a carrier are stage 3. Design:
       docs/phase4/DESIGN-constraint-proxy-nonself.md section 12. Footprint in the standard library: one package, on
       all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 5cd4536a09 (claude/r-shape-witness-on-p5 68a7818821, the stage-1 seat
       rebased on the GODEBUG adapter). "a new error code" became GO2CS2013, registered at 97cca467a2. -->
  <!-- P1 seat TERMMETHOD-INDIRECT-BINDING (COORD 20261210T025129Z, ruled T33 20261210T084107Z), branch
       claude/p1-termmethod-indirect; row TermMethodIndirectBinding; docs/KnownIssues.md, the dated amendment under
       "A constraint with a method and a type term does not compile". -->
  <!-- P1 seat DYN-CUT (COORD 20261212T141442Z GO; ruling (b) 150054Z; EXTEND C1-C4 173441Z; SF1 option (a)
       220303Z), stages A and B plus the kept bodies: shapeWitness.go, interfaceConversion.go, golib
       GoShapeWitness.cs; rows WitnessDynCrossAssembly, WitnessDeclIntrinsic, WitnessKeptBody and WitnessCrossFamily; 11.8 census under (b): std
       internal/runtime/gc/internal/gen 4 declarations (binary break suppressed, internal package), client-go 19. -->
  <!-- Train 39, 5a7b89aa3f (row 543, claude/r-day-witness-func-types 62e217c7dc, R, J283, found by restic): the func and map types of a constraint's
       methods; row WitnessFuncMapTypes. 1.26.11.1 built the form over another package's interface and refused the own one with a pointer. -->
  <!-- Train 39, R's 95ff4b8e9b and 12c1849834 (row 397): a generic type is named by the witness of its own constraint.
       Probe wit2: 1.26.11.1 refuses the pointer argument with GO2CS2005, and is right with a value. -->
  <!-- src/go2cs/shapeWitnessValuePair.go and foreignGenericValueCall.go; behavioral rows ValueTypeMethodConstraint and
       ForeignValueTypeConstraint. COORD 20261222T003228Z finding 1. -->
  <!-- 2026-12-05 (G): claude/g-zap-ptcore-dynamic, COORD ruling (zap layer B, types only). Unit
       TestUnerasedPointerCoreValuesConvert; behavioral PointerCoreTypeDynamic, also published Native AOT. The text:
       ConversionStrategies-Reference/generic-constraints.md, "A generic type's pointer-core parameter that no
       witness carries is cast through `object`". -->
  <!-- 2026-12-06 (G): claude/g-unwitnessed-ptr-iface-conv, COORD's follow-up (2) to train 29's GO2CS2013
       unwitnessed refusal. Unit TestUnwitnessedPointerMethodConvertsToInterface; behavioral
       UnwitnessedPointerMethodNearMiss, also published Native AOT. The text:
       ConversionStrategies-Reference/generic-constraints.md, the pointer-method idiom section. -->
  <!-- Also: a method value taken through a type parameter (f809f3e3fc, row 93), an exported generic interface over a
       method constraint (37408f995d, row 73), a constraint met by a method another package hosts (8eb084e70f, row 78),
       type arguments written at the call (082f08ecce, row 100), and an operator beside a method
       (claude/c5-witness-operator-clause, row 164). -->
- **Generic constraints meet pointers in more forms, and urfave/cli v2 builds.**
  `type Ciphertext[K Key] interface{ … }` can be used as `Ciphertext[*privateKey]`. A pointer type argument meets a
  constraint that is generic, written in place or declared in another package; a constraint that names its own
  parameter, `N Tree[N]`, takes a value held in a field, a slice or a map; and `var z T; return z` for a pointer type
  argument is a nil pointer with its type. A generic function that reverses a `[]T` of pointers writes the caller's
  slice, where go2cs refused the call (`GO2CS2006`). A generic type of another package can be the type argument under
  that package's own interface, `lib.Reduce[lib.Last[string]]("a", "b")`.
  <!-- shapeWitness.go shapeWitnessInTypeParams; rows WitnessGenericInterface, WitnessMethodValue; claude/p1-generic-constraint-forms holds both. -->
  <!-- rows GenericInPlaceInterface, GenericInPlaceInterfaceCrossPackage, GenericConstraintProxy, WitnessConstraintForms, SelfConstraintValues,
       SelfConstraintStorage, SelfConstraintCrossPackage,
       ClosedAdapterInstantiations, SliceIntoTypeParameter, InferredInterfaceArgument; closedCarrier.go
       assignClosedAdapterOrdinals, coreTypeParamAssign.go. -->
  <!-- samePackageImplements.go recordSamePackageGenericImplements; row GenericHomePairs, TestGenericSamePackageImplements. -->
- **A type declared in a generic function has the name and identity Go gives it.** Two instantiations of the function
  make two types, also when the type does not mention the type parameter, and `%T` prints `main.box[int]` where it
  printed `main.box`. Such a type converts to an interface declared in the same function.
  <!-- rows LocalTypeOpenForms, PointerReceiverMapKey and the generic function's local type rows; pair D. -->
- **Another package's generic function takes a value type in more bodies.** With `func Names[S fmt.Stringer](x S)` in
  `lib`, `lib.Names(time.Second)` did not build when the body makes a slice, a map or a channel of `S`, or uses `S` in
  a function literal, as a map key, as a type argument or in `unsafe.Sizeof(s)`, nor when the constraint also has
  `comparable`. `f := lib.Names[time.Duration]` did not build either.
  <!-- src/go2cs/shapeWitness.go shapeWitnessMakesContainer, shapeWitnessValuePair.go, nonSelfConstraintProxyFuncValue.go
       funcValueForeignValue; behavioral row ForeignValueSlice. COORD 20261222T172813Z. -->
  <!-- src/go2cs/foreignGenericValueCall.go; behavioral rows ForeignValueConstraintBody and ForeignValueTypeConstraint
       (lib/unsafe.go, lib/dot.go, lib/renamed.go, lib/mid). COORD 20261222T160347Z and 20261222T200308Z. -->
- **A type parameter can be handed on to another package's generic function.** With `func Show[T Namer](t T)` in `lib`, a
  function `func twice[T Named](t T) string { return lib.Show(t) }` did not build when `Named` is an interface of your
  own with the same methods.
  <!-- Train 39, merges ceb8cd83ba (row 277), 137a005de3 (row 290) and 8aeb4dd737 (row 294); row ForeignValueTypeConstraint
       (lib/hand, middle.go, bases.go). Probe lk1 ends in CS0314 with the published 1.26.11.1, linux, 2026-12-23. -->
- **A generic type builds at a value whose method returns the value's own type.** With
  `type Map[K comparable, V Cloneable[V]]` in a library, `Map[string, CloneableMap[string, string]]` did not build when
  `CloneableMap`'s `Clone` returns a `CloneableMap`. TypeScript's compiler in Go has this shape, and all of its 138
  packages convert now.
  <!-- Train 39, merge 92d23d1141 (row 281); row GenericValueHomeWitness. Probe lf1 does not build with the published
       1.26.11.1, linux, 2026-12-23. The 138 packages: COORD, 2026-12-23. -->
- **`append` to a slice type of your own takes the element's type.** With `type Name string` and `type Names []Name`,
  `names = append(names, "c")` did not build. `v := append(Names(nil), "c")` built and stopped with a .NET cast error.
  The same held for an untyped number, and for a value of a type of its own, such as a `Row` appended to a
  `[][]string` type.
  <!-- coord/append-element-casts (row 299). The published 1.26.11.1, linux, 2026-12-23: probes la1 (a package variable), la3
       (a field), lh2 (a local), lh4 (a number), la4 (a Row) end in CS0029; lh1, li1 and li2 in an InvalidCastException.
       A bool expression and a func literal, lh3 and lh5, were right there. -->
- **A blank name beside another in a `for` clause builds**, as in `for i, _ := 0, 1; i < 2; i++`.
  <!-- Train 39, merge 331c528f7e (row 273); row LoopTwoKinds. Probe ld5 ends in CS1003 with the published 1.26.11.1; two
       variables of two kinds, ld6, built there. -->
- **A type parameter constrained by a slice, a map, a pointer or a number converts in more places.** `[S ~[]Shape]` with
  the package's own `Shape`, a composite literal of a type parameter's type, `m["x"]["n"]++` on a type parameter over a
  nested map, and a constant given to a type parameter that admits complex numbers, as in samber/lo's `Sum`, all
  build. With a type set of pointers, such as `[T ~*node]`, a value compares with `nil`, converts to and from `*node`,
  and `*p` dereferences it.
  <!-- 2026-12-15 (P1): claude/p1-typeparam-pointer-nil off 2fee9c02ae; behavioral TypeParamPointerCoreNil, CS8761 x6
       at its base. The exact pointer union already took GoReflect.IsNilGoValue. -->
  <!-- 2026-12-16 (P1): claude/p1-core-pointer-conv off 2fee9c02ae; golib ICorePointer, go2cs-gen's named pointer
       template, behavioral TypeParamPointerCoreConv (CS0030 x10, CS1061 x5 at its base). -->
  <!-- Train 39, merges 06841ac614 (row 95), 9931fb811c (row 96), 5b2426038e (row 99); claude/c5-nested-map-store-2
       (row 165). -->
- **More shapes of generic type build.** A type defined over an instantiated generic container (`type list[T any] []T;
  type ints list[int]`), a generic type declared inside a function, a generic struct that holds an unnamed struct over
  its type parameters (`type Cache[K comparable, V any] struct{ entries []struct{ k K; v V } }`), a struct that embeds
  another package's generic struct, as every client-go lister does, and a conversion between two generic numeric types.
  One that names a type parameter of a generic function around it still does not build.
  <!-- go2cs-gen TypeGenerator reads the base at the definition's arguments; row DefinedOverGenericContainer,
       GenericDefinedContainerWrapperTests. -->
  <!-- converter genericDeclarationName / liftedGenericName; row LocalGenericTypes, TestLocalGenericTypeNamesItsLift. -->
  <!-- src/go2cs/genericStructLift.go; row GenericUnnamedStructFields, TestGenericStructUnnamedFieldLiftIsGeneric. -->
  <!-- go2cs-gen GetUnderlyingTypeName unwraps a box only at the head of a name (`Indexer<ж<Pod>>` read as `Pod>`);
       StructTypeTemplate.GetMetadataPromotedMethods binds a cross-package generic embed's methods to its
       instantiation (ResolveEmbedInstantiation, BindToInstantiation); EmitCrossPackage serves a generic embed of a
       non-generic struct. Behavioral row EmbeddedGenericPromotion; GenTests CrossPackagePromotedForwarderTests.
       674 CS0411 in 51 client-go listers packages (P2 pass 5, 2fee9c02ae). -->
  <!-- applyImplicitConversionOf records no operator over a generic operand (isGenericNamedInstance): the site already
       hops through the underlying number. Row GenericDefinedForeignShapes, TestGenericNumericConversionRecordDeclined;
       wording from P3's read of 704739aa7a. -->
- **A generic function returns a plain type as a generic interface**,
  `func find[T any]() Option[T] { return None{} }`, by value or by pointer, and with the type or the interface from
  another package. A few values returned this way still do not build
  ([Known issues](../KnownIssues.md#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build)).
  <!-- claude/c3-generic-interface-return, merge ea7967e4ca (row 182); Go's own typeparam/issue52026, issue49049 and
       issue44688. -->
- **Generic interfaces and func types convert.** A struct of another package, or a value of another generic interface,
  converts to a closed generic interface (`var a Nower[int] = clock.Real{}`); a type defined over an instantiated
  generic interface, as in client-go's `type RateLimiter TypedRateLimiter[any]`, is the interface it names; a string
  literal reaches a method of `Limiter[any]`; and inside a generic function a func value converts to a defined generic
  func type.
  <!-- P1 seat VALUE-ADAPTER-CLOSED-GENERIC (COORD 20261210T215809Z, cut GO 20261210T224606Z), branch
       claude/p1-value-adapter-closed-generic on P4's union; row ValueAdapterClosedGeneric. Found by P4's probes
       r7/r7b. -->
  <!-- P4 seat VALUE-ADAPTER-IFACE-SOURCE-CLOSED-GENERIC (COORD 20261211T023400Z, GO 032235Z), branch
       claude/p4-iface-source-generic-adapter on P1's VACG tip; row ValueAdapterIfaceSourceGeneric. -->
  <!-- visitTypeSpec.go interfaceAliasRHS + genericDefinedInterfaceRefusal.go, behavioral row
       DefinedTypeOverGenericInterface; COORD 122235Z; P3 SHOULD-FIX 1 of 153930Z. -->
  <!-- hoistedLiteralOperations.go interceptableAnyArgAs; behavioral row GenericInterfaceAnyLiteral and the
       TestAnySlotsGoInterceptorsCannotReachKeepTheHoist pins; COORD FLEET 021515Z. -->
  <!-- delegateArgWrap.go funcSlotDelegateName, convCallExpr.go named delegate arguments and convCompositeLit.go
       element and field slots take typeParamsDeclaredByCurrentFunc; elidedElemContext gains the func element
       conversion; behavioral row GenericFuncTypeAssign; NOTE 2 of the select-convert review and its A-review. -->

**Embedding and interfaces.**

- **Methods and fields promoted through embeds are found in every form Go allows.** These build now: a type defined
  over a struct that embeds another (`d.n`, `&d.n`), also with a field named like the type; a struct of another
  package that embeds one of the same name (`type Buffer struct{ bytes.Buffer }`), or that embeds a struct of a
  package with the same name (k8s.io's two `v1` packages); a promoted method that returns its receiver, as every
  Kubernetes API type has; an embed written through an alias; a call through another package's pointer embed and an
  unexported embed below it; a struct with a field named like a method it gets from an embedded interface; and a
  struct embedded type named `field`.
  <!-- go2cs-gen InheritedTypeTemplate + TypeGenerator, behavioral row DefinedTypeOverEmbed; COORD's ruling on P3's
       verdict of 2026-12-10: a user-visible fix that rides T33 owes one line here. -->
  <!-- go2cs-gen InheritedTypeTemplate.ForwardName + TypeGenerator.DeclaredGoMethodNames, behavioral row
       DefinedTypeOwnNamePromotedField; COORD's GEN-DOE-OWNNAME-FORWARD, 2026-12-10, T34 by default. -->
  <!-- go2cs-gen StructDeclarationSyntaxExtensions.GetForeignValueEmbeds, behavioral row ForeignSameNameValueEmbedIface;
       COORD's GEN-ATLAS-KLOG-CBOR, 2026-12-10, F1 of i9's atlas batch 6. -->
  <!-- go2cs-gen StructTypeTemplate.AccessorHop, behavioral row EmbeddedStructNamedField; COORD's GEN-ATLAS-KLOG-CBOR,
       2026-12-10, F3 of i9's atlas batch 6. -->
  <!-- Lane H, ADAPTER-NAME-ROOTS (COORD's GO of 2026-12-12; reconciled onto VACG's value-pair mechanism at T35,
       COORD 2026-12-13). Rows PromotedImplFieldShadow (the shadow fix) and ValueAdapterIfaceNameCollision +
       ValueAdapterIfaceNameCollisionLib (VACG's value-adapter naming over an aliased foreign module and a
       keyword-named package), output-compared vs Go. -->
  <!-- go2cs-gen ImplementGenerator, the foreign-struct pointer adapter binds {pkg}ᴛ{S}ᴛxpkg.M(m_box), whose ж<S>
       overloads StructTypeTemplate mints for every promoted method of a marked embed; behavioral row
       ForeignValueEmbedBoxReceiver (its Pair line is the named-*X-beside-*E shape, compared with go run); GenTests ForeignValueEmbedBoxReceiverAdapterTests (the named-*X-beside-*E arm)
       and ForeignValueEmbedBoxReceiverMintTests (the minted forwarder); COORD's GEN-FOREIGN-VALUE-EMBED-BOX-RECEIVER
       (F1b), 2026-12-10, and P3's three NITs, ruled 2026-12-11. A two-level promotion through value embeds from other
       packages binds by the same rule, by reading; it is not pinned. A named *X field beside a real *E embed, both
       declaring M, now routes through the box forwarder too, but that shape was NOT broken before: at master the
       adapter's m_box.Value.M() fallback binds the value overload StructTypeTemplate mints, and the row's Pair line
       compiles there; the CS1061 seen in GenTests came from a fixture whose hand-written class has no value overload.
       The earlier draft's CS1061 claim (fb4683416c) is withdrawn. -->
  <!-- go2cs-gen StructTypeTemplate.GetGoPackageIdentity: the [GoPackage] name plus the ImportPath stamp or the package
       class namespace, at all five same-package tests. Behavioral row SameNamePackagePromotion (18 CS1929 at
       88a8e5dd5c);
       GenTests SameNamePackageIdentityTests. 1925 CS1929 of the client-go closure's 1971 (P1, b8d59ddcc1). -->
  <!-- convSelectorExpr.go, the pointer-embed-then-value-tail arm (the census's ptrtail kind) calls the method on the
       pointer embed's box when a tail hop is a foreign unexported embed. Behavioral row
       PromotedPointerEmbedUnexportedTail; census std 0 on three targets, client-go 1 (typed/core/v1). -->
  <!-- go2cs-gen GetPointerEmbeds SpellsPointerTo and ImplementGenerator soleValueHopForeign; behavioral row
       ForeignAliasPointerEmbed; GenTests ForeignAliasPointerEmbedTests; the A-reviewer's N2, COORD 190127Z. -->
  <!-- 2026-11-23 (P1): train 1, merge 224bbe2bf2 (claude/c1-promoted-unexported-embed e2a2e3a066: 1e98a50fb4,
       1855b4590a, 7dc112e959; board pp); train 2, merge fb8b8ec897 (claude/c2-1b-one-hop 402041735d, TS perf item
       1b). -->
  <!-- The depth rule through another package's embeds: train 39, merge 986a7f8f84 (row 154), row PromotedForeignDepth. -->
- **A variadic method promoted from an embedded interface takes a list.** With a `Logger` interface embedded in a base
  type and the base embedded in `server`, `s.Logf("listening on %d", port)` did not build.
  <!-- Train 39, merge 74a328bc4e; row VariadicPromotedInterface. -->
- **A type that implements another package's sealed interface by embedding converts.** etcd's client has one:
  `type retryOption struct{ grpc.EmptyCallOption; … }` meets grpc's `CallOption` through two unexported methods it
  promotes. grpc calls the embedded value's own methods, as in Go. A few shapes are still refused by name, `GO2CS2016`
  ([Known issues](../KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
  <!-- src/go2cs/foreignPromotionRecord.go, golib GoForeignPromotionAttribute, go2cs-gen ForeignPromotions.cs; behavioral
       row ForeignUnexportedPromotion. COORD 20261222T003228Z. -->
- **Another package's inline array reads as a value**, as in `d := p.ID.Data4` where another package declares the GUID
  type.
  <!-- claude/c4-foreign-inline-array-read, merge 588cd39061 (row 173); row InlineArrayFields (foreign_read.go). -->
- **Names of other packages' types resolve in four more places**: an unexported alias read as a result type, an alias
  through a renamed import, two imported packages of one name such as `html/template` and `text/template`, and a
  package named with a C# keyword. A struct may embed two interfaces of one name, or have a field with its own name
  that an embedded struct has too, and a type may be a slice of maps that hold another package's type,
  `type list []map[string]json.RawMessage`. gin, golang/protobuf, grpc and Kubernetes' apimachinery build.
  <!-- behavioral tests ForeignAliasSpelling, ForeignGenericClosedAdapterPairs, SameNameInterfaceEmbed, FieldNamedAsType,
       DefinedOverForeignNamedSlice; Go tests TestDefinedContainerOfAForeignTypedMapNamesTheMap,
       TestForeignClosedInstantiationsShareTheOpenAdapter, TestInlineArrayRecordsAreInOneTestFile,
       TestExternalVariantNonSelfProxyAnchorsAtTheTestClass, TestInlineArrayCopyConvertsANamedSliceOperand. Found by the hosted
       builds of the 25 most used modules, 2026-12-22. -->
  <!-- claude/p5-foreign-alias-names, merge a6556cb723 (row 176); row ForeignAliasSpelling. -->
- **A generic type defined over a struct has the methods of the struct's embedded fields as an interface.** With
  `type locked[V any] cache[int, V]` over a struct that embeds `sync.Mutex`, `var l sync.Locker = &x` and
  `f := x.Lock` did not build (CS1929, CS1061).
  <!-- definedTypePromotedForwarders.go; behavioral row ForeignGenericInstantiations, which also holds two instantiations
       of another package's generic struct as one interface (cured by the Ordinal of claude/p1-generic-constraint-forms
       and the forwarders of claude/p2-generic-struct-foreign-methods). P3's verdict 20261222T190720Z, 1 to 3. -->
- **A type parameter constrained by `~bool` works**: comparisons, `if v`, `!v`, `&&`, `||`, a `switch`, constants and
  conversions.
  <!-- src/go2cs/boolTypeParam.go; golib BoolToType, TypeToBool, IGoBoolWrapper; go2cs-gen InheritedTypeTemplate; behavioral
       row BoolTypeParam; the Known issues entry moved to Issues in older versions. Go's
       test/typeparam/issue54537.go is the same as Go now. -->
- **Names that Go predeclares can be used for your own things in more places**: a type parameter (`[string any]`), a
  local variable named `nil`, and the variable of a type switch. A method whose name starts with a letter that has no
  case, as in Chinese, is unexported as in Go, and builds
  ([two forms still do not build](../KnownIssues.md#a-type-named-error-or-string-can-fail-to-build)).
  <!-- Train 39, merge b77d7385a1 (row 227). -->
- **A `:=` of several values may give a pointer parameter a new pointer.** `n, depth := n.next, 0`, with `n` a
  parameter or the receiver, did not build (CS0029). With a parameter that points to an interface it built, and wrote
  into the caller's variable.
  <!-- Train 39, merge bb7f300737 (row 240); row PointerParamDefinedAgain. The published 1.26.11.1 does the same (probes
       p1redef and p2redef, linux, 2026-12-22). -->
- **A method expression of a type written in place converts**: `interface{ m(string) }.m`, which was refused, and
  `struct{ T }.m`, where the method comes from an embedded type.
  <!-- src/go2cs/convSelectorExpr.go; behavioral row MethodExprInPlaceType. Go's test/method4.go, method7.go and
       typeparam/issue51521.go, all three the same as Go now. -->
- **More shapes from Go's own test programs convert**: a generic type over the empty interface,
  `type E[T any] interface{}`; a type switch case on a struct over a type parameter; an alias, in a generic function,
  of a type that uses its parameters; methods named `_`; `append(s)` with no values on a defined slice type; a
  `switch` without a tag whose case is an interface; and `go f(p)` or `defer f(p)` where `p` is of a defined pointer,
  slice, map or channel type.
  <!-- claude/c3-conformance-4, train 39, merge 3c23e44ea7 (row 222); behavioral rows GenericEmptyInterface,
       GoTestProgramShapes. Ten of Go's test programs, all the same as Go now. -->
- **More generic code from Go's own test programs builds**: a constraint that is a type literal, `interface{ []byte }`; a type set of a
  slice and an array, `[T []int | [5]int]`; a constraint over two parameters, `[T Pairing[T, K], K any]`, with a pointer for `T`; a
  pointer at its own constraint, `f[T I[T]]`, and a variable of such an interface; an interface as the type argument of a constraint
  whose methods it has, `setup[error](…)`; an element without its type, `{f: 1}`, in a `[]P` with `P` a type parameter over a pointer; a conversion to
  an interface that a type parameter is part of; a generic type over the function's own parameters as a type argument,
  `Two[Node[V]]()`; and a defined pointer to an array, `type P *[4]int`, in `P(s)`, `*p = [4]int{1}` and `&p[0] == &s[0]`.
  <!-- Train 39, d62f7e9f12 (row 519, claude/c3-day-go-test-stack-3 342d6defde, C3, J190 with it); rows TypeLiteralConstraint, TypeParamSliceOrArray,
       ConstraintOfTwoParameters, SelfArgumentConstraint, SelfConstrainedInterfaceValue, ForeignSelfConstraintValue, InterfaceAsTypeArgument,
       ElidedPointerLiteral, GenericInterfaceConversion, GenericTypeArgumentConstraint, DefinedArrayPointer. Twelve of Go's test programs.
       Read by COORD's second reader in three rounds. An array alone in a constraint stays CS0527 (0f30f5e7af, Known issues). -->
- **Constants of different kinds in one expression build**: a constant past 64 bits beside a smaller named one
  (`huge + one`), a shift by a complex constant (`x << (1 + 0i)`), a local constant named `iota`, `T(complex(re, im))`
  for a complex type parameter, and a deferred `println` of more than 16 constants.
  <!-- golib UntypedInt.cs; convBinaryExpr.go, untypedConstOperations.go, visitValueSpec.go, convCallExpr.go,
       goDeferConstArgs.go; behavioral row ConstantOperandKinds. Go's test/const.go, const8.go, intcvt.go, shift3.go,
       deferprint.go and typeparam/absdiff3.go, all six the same as Go now. -->
- **An interface value of one type fills a field of another.** With `type holder struct{ O Obj }` and `dp` another
  interface that has `Obj`'s methods, `holder{dp}` builds as `holder{O: dp}` did.
  <!-- convCompositeLit.go recordStructFieldInterfaceCasts; behavioral row LiteralInterfaceField; the account-A reviewer's
       finding, COORD 2026-12-22. -->
- **A struct that embeds a struct and an interface converts to an interface that needs methods from both**, as in gin's
  `github.com/ugorji/go/codec`. So does `for k, p := 0, path`, where `path` is a pointer parameter, in the same module.
  <!-- go2cs-gen ImplementGenerator.InterfaceFieldRoutes + InterfaceImplTemplate, visitAssignStmt.go forInitTupleDecl;
       behavioral rows ValueAndInterfaceEmbedUnion and ForInitTupleCopiesPointerParam;
       COORD's GO of 034055Z (12-12). -->
- **Methods a struct gets from an interface inside an embedded struct are its own.** `outer{wrap}`, where `wrap`
  embeds an interface, calls that interface's methods and asserts to an interface that asks for them. When the struct
  itself supplies some of the methods, the others are still promoted.
  <!-- 2026-11-29 (P2): COORD 094601Z, from P3's review of the embed-iface seat (BOARD row 2026-11-29, P2). The
       converter records the Promoted GoImplement pair for an interface below a struct embed, or a forwarder
       per method when only some are promoted through it (GoPromotedFromAttribute for a foreign unexported
       one); behavioral EmbeddedIfaceSecondAssert depth-two arms. The text:
       ConversionStrategies-Reference/interfaces.md, "An interface embedded below a struct embed promotes its
       methods, as a Promoted pair or one forwarder each". -->
- **A struct may have the name of the interface it embeds, and be embedded itself.** With
  `type Reader struct{ io.Reader; N int }` and `type Doc struct{ Reader }`, `doc.Read(b)` did not build.
  `github.com/miekg/dns` has this form: its `Transfer` embeds a `*Conn`, and that `Conn` embeds `net.Conn`.
  <!-- Train 21, merge f74324baa4, and train 39, merge b92a06feba (row 339, claude/p2-embed-path db299a3a27); row
       EmbeddedIfaceSecondAssert. The published 1.26.11.1 stops with CS0120 (probes reader and dns, linux, 2026-12-23).
       miekg/dns beside Go: v1.1.57 by P2 (20261223T215801Z), v1.1.74 by a small program that parses a record; with
       the pointer embed it did not build before row 339 either. -->
- **A struct declared in a function gets the methods of an interface below its embed**, also when the embedded struct has
  one of those methods itself. With `type statement struct{ Pool }`, where `Pool` is an interface, a method of `Pool` called
  on a function's own `type entry struct{ *statement }` did not build. gorm's migrator has this form.
  <!-- Train 21, merge f74324baa4, and train 39, merge 74f3416807 (row 329); row EmbedIfacePartialPromotion. The published
       1.26.11.1 stops with CS1929, and with CS1510 where the embedded struct has a method of its own (probes localtype
       and gorm3, linux, 2026-12-23). gorm.io/gorm's migrator v1.31.2 builds and runs in a small program. -->
- **A struct that embeds a defined func type converts**, and the func type's methods are its own: go-redis's `Client`
  embeds `cmdable`, and `client.Ping()` through a `*Client` compiles. A generic struct that embeds a generic func
  type, `struct{ Pipe[T] }`, converts to a generic interface too.
  <!-- 2026-12-05 (G): claude/g-embedded-func-promote, COORD dispatch (C2's root list, item 2: go-redis v8,
       mongo-driver, gomega, ginkgo/v2). GenTests EmbeddedFuncTypePromotionTests; behavioral
       EmbeddedFuncTypePromotion. The text: ConversionStrategies-Reference/struct-embedding.md, "An embedded FUNC
       type is a nil delegate whose methods promote". -->
- **A value of another package's unnamed interface type passes where each interface it embeds is expected.**
  <!-- 2026-11-23 (P1): train 1, merge 532d067c08 (claude/p4-anon-iface-embed 03db19b86a, 84442b47ed; board ii). The
       text: ConversionStrategies-Reference/interfaces.md, "Another package's anonymous interface that embeds named
       interfaces takes that package's lift". -->

**Types and names.**

- **A type defined over an alias of a literal type is the type the literal declares.** For `type SA = []fs.FileMode;
  type DS SA`, `DS` converts as `type DS []fs.FileMode` does, for every kind of literal. Another package's func or
  struct alias is refused by name with the new error `GO2CS2023`.
  <!-- definedAliasTypeExpr.go + definedOverAliasTargetRefusal.go, behavioral row DefinedTypeOverLiteralAlias;
       COORD's DEFINED-ALIAS ruling 133807Z option 3; P3 NIT 3 of 205455Z. -->
- **A conversion between two struct types builds when one is generic**, `A[int](b)` for two types with the same
  fields, and so does a conversion between two types defined over `unsafe.Pointer`.
  <!-- src/go2cs/genericStructConversion.go calls golib's structcast, which reads the storage as the other type. Row
       GenericStructConversions; GolibTests StructConversionTests; P3's neighbour 1 of SF1. -->
  <!-- isNamedUnsafePointerType: no conversion record, the wrappers' own operators carry it. Row
       NamedUnsafePointerConversion; P3's neighbour 2 of SF1. -->
- **Types defined over arrays, channels and pointers convert to, from and beside their plain type.** That covers a
  chain of defined types, a comparison such as `b == [2]int{1, 2}` for `type board [2]int`, and a conversion in either
  direction.
  <!-- Train 39, merges 8a23070ac9, 38ea1d7607, 23aeeb1f0b (rows 127 to 129) and fd6876d161 (row 140). -->
- **A type defined over an array of pointers builds when the struct they point at holds an array**, as in
  `type nodes [3]*node` with `type node struct{ keys [2]int }`. wazero has such types.
  <!-- Train 39, merge 6a445f188d (row 341, claude/r-array-of-pointers); row NamedArrayZeroValue. The published 1.26.11.1
       stops with CS0144 (probe ptrarr, linux, 2026-12-23); wazero's regalloc: R, 0b2b022a46. -->
- **A Go type may be named like a .NET one.** A type named `Action`, `Exception` or `Func` broke the C# beside it, and a
  generic type named like a generic .NET type (`Lazy[T]`, `Tuple[A, B]`, `Span[T]`) did not build when it was converted
  to an interface in a generic function. An import may have such a name too: `import Exception "errors"` did
  not build in a file with a `defer`.
  <!-- src/go2cs/hiddenSystemNames.go; behavioral test SystemTypeNameShadows; go2cs-gen's `ICloneable` is rooted too. -->
  <!-- src/go2cs/packageInfoWriter.go openGenericTypeofRef: the unbound argument list goes to
       qualifySystemCollidingLocalTypeRefs with the name. Row SystemCollidingGenericName declares all 59 names, read
       from the net10.0 reference pack. COORD's order of 2026-12-20. -->
  <!-- src/go2cs/hiddenSystemNames.go; src/core/runtime/managed_impl.cs goFunctionName and goTypeName, golib GoSyntheticPC.GoNameOf; behavioral test DelegateNames (alias/, names.go). COORD
       20261222T032806Z, from i9's read of the delegate names seat. -->
  <!-- src/gen/go2cs-gen/ImplementGenerator.cs PromotesGoMethod, StructDeclarationSyntaxExtensions.cs
       ReceiverParameterNames; behavioral test EmbeddedFuncTypePromotion (generic.go);
       GenTests GenericPointerInterfaceReopenValidationTests. COORD 20261222T030904Z. -->
- **An exported field may name an unexported type as a type argument**, as in `Pods lib.Box[*pod]`.
  <!-- typeAccessibilityOperations.go collectUnexportedNamedTypes TypeArgs; behavioral row
       ExportedFieldTypeArgUnexported; COORD 002741Z (NOTE1). -->
- **A type declared in parentheses, `type T (struct{ X int })`, and a type named `_` build.**
  <!-- src/go2cs/parenTypeSpec.go, removed from the syntax once at load. Row GenericDefinedForeignShapes,
       TestParenthesizedDefinedTypeBaseDeclares. -->
  <!-- Type named _: train 39, merge 4695c6b11c (row 131). -->
- **A func type declared inside a function compiles whatever it mentions**: another local type, or itself,
  `type step func(int) step`. So do a func type whose unnamed parameter is a struct literal, a conversion called on
  the spot, `(func(int) int)(f)(3)`, and a conversion to an interface literal, `interface{ Sum() int }(x)`.
  <!-- 2026-12-22 (C1): claude/c1-func-type-folds. CS0058, CS0059 and CS0246 before; Go source in the C#; CS0246 and
       CS0149; the literal reached the C# as Go source. Rows LocalFuncTypeDeclarations, FuncTypeNilConversion and
       ConversionOnlyInterfaceLiteral, output-compared with Go. The text:
       ConversionStrategies-Reference/struct-types.md and nil-and-zero-values.md. -->
- **A type defined over another package's named slice or map is a slice or map.** `type headers otherpkg.Header` is
  ranged, indexed, assigned, deleted from and passed to `len` and `make`; x/text's
  `type entrySort colltab.ContractTrieSet` also takes slicing and `append`, so x/text's `collate/build` builds.
  <!-- 2026-12-06 (G): COORD's order after the x/text (c1) seat, its named-map twin. go2cs-gen's TypeGenerator
       gave a defined type over a named map no map surface; it now follows a chain to its map[K]V in source, and
       reads K and V from the IMap<K, V> a base reached as metadata had declared by its own pass. A generic foreign
       base keeps the plain wrapper. In the emitted corpus: testing/fstest's and net/http's own tests (shuffledFS,
       headerOnlyResponseWriter) and DefinedOverNamedComposite. GenTests ADefinedTypeOverAForeignNamedMapIsAMap
       (red at the base) and behavioral DefinedOverForeignNamedMap. -->
  <!-- 2026-12-05 (G): COORD's Monday item 2, the target atlas's (c1) root, as R read it (inbox/COORD/
       20261205T105158Z-R.md). go2cs-gen's TypeGenerator walked a defined-over-defined slice chain in source only, so
       a base reached as metadata kept the plain named-base wrapper; it now reads the element from the
       ISliceWrap<Self, E> the base's own pass declared. A generic foreign base keeps the plain wrapper. GenTests
       ADefinedTypeOverAForeignNamedSliceIsASlice (red at the base: 14 errors) and behavioral
       DefinedOverForeignNamedSlice. -->
- **A Go package named `extension`, a C# keyword, converts** and is imported under its own name.
  <!-- 2026-11-23 (P1): train 1, merge c57acd45e0 (claude/p4-alias-keyword c97ceeaf61, 1ac5ba4b23; CS9306; board qq).
       The text: ConversionStrategies-Reference/shadowing.md. -->

**Statements and expressions.**

- **`defer` and `go` take more calls.** `defer out.Write(b)`, a pointer method that returns values, builds; so do
  `defer f(*p)` and `go f(*p)` with a pointer parameter `p`, a func literal passed to a deferred or spawned call, as in
  `go wait.PollImmediateUntil(d, func() (bool, error) {…}, stopCh)`, `defer println()`, and a method call in
  parentheses, `(p.Send)(c)`.
  <!-- P1 seat KLOG-REFERENCES-CALL (COORD 20261210T153352Z, cut GO 20261210T161939Z), branch claude/p1-klog-defer;
       row DeferPointerMethodResults; atlas top-25 red in klog k8s_references.go:197. -->
  <!-- src/go2cs/convStarExpr.go, the parameter shortcut's lambda arm, which now has the ref-lowered guard convIdent's has;
       behavioral row DeferDerefParam. Found as A's NOTE 2 on the L1 follow-ups (a ***int parameter); G, 2026-12-21. -->
  <!-- convCallExpr.go markDeferFuncLitArg + typeNameResolution.go discardTargetTypeName; behavioral rows
       GoDeferFuncLitDelegateArg and BlankGenericFuncDiscard; COORD 142734Z; P3 READ 163456Z. -->
  <!-- convSelectorExpr.go nameablePromotionPath (promotedThroughHop); methodValuePastPointerRefusal.go,
       TestMethodValuePastPointerSites; COORD 002741Z, ruling 011028Z. -->
  <!-- defer println(): train 39, merge 6741156d87 (row 68). -->
- **A function literal in a loop's condition or post statement uses the loop's variables.** A loop over a struct whose
  condition or post holds such a literal did not build, or never ended. A literal in the tag of a `switch` that
  captures a variable builds too.
  <!-- variableAnalysisOperations.go capturedInClause, visitForStmt.go forClausePerIterVars, visitIncDecStmt.go; rows
       ClauseFuncLiterals and IncDecIndexOrder; two Known issues moved to the fixed entries. The type switch guard's
       came with claude/c2-shadow-literal-assign. -->
- **A loop may take the address of its own variable in its condition.** `for it := start(); it.next(); { … }`, where `next`
  has a pointer receiver and keeps the pointer, did not build. `github.com/gabriel-vasile/mimetype` has such loops, and the
  newest `go-playground/validator` needs it, so gin with that validator builds too.
  <!-- Train 39, merge 9da72a6efc (row 349, claude/p5-cure-line 9a9ae5be62); row FuncLitCaptureInCondition, parts 5 and 6. The
       published 1.26.11.1 stops with CS0103 (probe loopaddr, linux, 2026-12-23). gin v1.12.0 with validator v10.30.6 and
       mimetype v1.4.16 checks a JSON body as Go does (probe rgin). -->
- **A `select` case receives into any variable Go allows**: a pointer parameter, an `error` from a `chan *MyErr`, an
  `any` from a `chan int`.
  <!-- src/go2cs/visitSelectStmt.go, selectRepointedPointerBinding; COORD 213016Z FOUND from the reviewer's read of
       the uniform-rule seat. Pinned by TestSelectReceiveRepointsADerefAliasedPointer and PointerParamWalk's
       select arms, both red at 2fee9c02ae. -->
  <!-- src/go2cs/visitSelectStmt.go, selectReceiveConverts; COORD 20261217T024713Z queue item. Pinned by
       TestSelectReceiveConvertsIntoAnAssignableTarget and the SelectRecvConvertedTarget row, both red at
       f4f50da5d0. -->
- **`var a, b = f(g())` builds when `g` returns several values.** With `:=`, `=` and one name it already did. In a
  function such a declaration now also copies a method value's receiver as Go does.
  <!-- src/go2cs/visitValueSpec.go (visitPackageTupleVarSpec, writeSpilledInitMethod, the in-function tuple branch);
       row SpreadCalleeOrder (vardecl.go, pkglevel.go), output-compared with Go. COORD's queue item CS7036. -->
- **A func value in an element written without its type builds.** In `[]pbox{…}` with `type pbox struct{ f nf }`, an
  element `{f: h}` or `{h}` for a `func() int` value `h` converts as `pbox{f: h}` did.
  <!-- convCompositeLit.go recordStructFieldFuncWraps, called by the typed and both elided struct arms; behavioral
       row GenericFuncTypeAssign; the A close-check of the NOTE 2 fold. -->
- **A multi-line raw string beside a defined string type builds**, and so does a string that holds a raw byte,
  `n + "\xff"`.
  <!-- convBinaryExpr.go castNamedUntypedStringConst casts a literal that renders as an @string,
       convBasicLit.go stringLiteralRendersAsGoString; behavioral row NamedStringConcat (rawliteral.go); COORD's
       order of 2026-12-21 18:30Z, item 4, from G's protobuf finding. -->
- **Constants, conversions and literals in more forms.** Complex constants in comparisons, `switch` cases and
  arithmetic; hexadecimal floating-point literals; `string(i)` of an integer wider than a rune; an `int64` index of an
  array behind a pointer; `map[string]map[string]int` elements updated in place (`m[a][b]++`); a slice of a string
  literal; and a `switch` on a string literal.
  <!-- Train 39, merges ea90ecac62, cdd4e71368, de3abf95e0 (rows 134, 126, 110), 7c3420541f (row 123), 6a504892e0
       (row 106), d0b77c68ea (row 145), 81d43ff210 (row 82); claude/c5-hex-float-complex-2 (row 162). -->
- **A pointer stored as an error into a map inside a map builds**, `failures["db"]["read"] = &timeoutError{}` for a
  `map[string]map[string]error`, and so does one stored as another interface.
  <!-- Train 39, merge 1989e4e0f1 (row 326); row NestedMapStore. The published 1.26.11.1 stops with CS1503 (probe mapiface,
       linux, 2026-12-23). -->
- **Two methods or functions with one name and parameter list, called with the same string literals in one file, each
  reach their own callee**: logr's `Logger.Info` beside slog's, and `fmt.Println` beside `log.Println`.
  <!-- 2026-12-05 (G): COORD's Monday item 1, the target atlas's interceptor-signature-mismatch root (go-logr/logr
       examples/slog/main.go). go2cs-gen's LiteralInterceptorGenerator grouped call sites by the method's bare name,
       so the second callee's site was attached to the first callee's interceptor; it now keys on the method's
       documentation-comment id. GenTests SameNamedMethodsOfTwoReceiversGetTwoInterceptors (red at the base: one
       body for two receivers) and behavioral LiteralInterceptorSameNamedMethods (red at the base: CS9144). -->
- **`defer close(c)` and `go close(c)` build** when `c` has a channel type of your own.
  <!-- Train 39, 7d974abfd7 (row 370, C1). The published 1.26.11.1 stops with CS0839 (probe deferclose, linux,
       2026-12-24). -->
- **A copy of a request's URL can be stored back in a file that does not import `net/url`.** `url := *req.URL` and then
  `req.URL = &url` did not build in a file that imports `net` and `net/http` alone. etcd's transport package has the form.
  <!-- Train 39, f783c27ab0 (row 378, P2). The published 1.26.11.1 stops with CS0426 (probe netalias, linux,
       2026-12-24); with net/url imported it built. -->
- **`x &^ (1<<3 - 1)` builds** when `x` is a `uint64`.
  <!-- Train 39, 250d35f1ac (row 377, P5). The published 1.26.11.1 stops with CS0019 (probe andnot, linux, 2026-12-24). -->
- **A `switch` over a value of a type of your own takes a label of an interface type.** `switch n { case zero: }` did not
  build with `var zero Value` and an `n` whose type implements the interface `Value`. `github.com/dop251/goja`, a JavaScript
  engine, has this form. Its version of December 12, 2026 builds and runs. The one after it uses `weak.Pointer`, and is
  refused with `GO2CS2021`.
  <!-- Train 39, 250d35f1ac (row 377, P5). The published 1.26.11.1 stops with CS0019 (probe ifacelabel, linux, 2026-12-24).
       goja, 26 of 26 projects, and 12 scripts beside Go, and the refusal of the newer commit: P5 (20261224T004624Z and
       20261224T011150Z). -->
- **A string literal passed to a `...any` method builds when the interface value comes from a field.** With `a := &app{…}`,
  whose field `Log` has another package's interface type, `logger := a.Log` and then `logger.Println("one", 1)` stopped
  with `GO2CS0004`.
  <!-- Train 39, 8c2ddbf807 (row 380, R). The published 1.26.11.1 stops with GO2CS0004 (probe ptrlog, linux, 2026-12-24);
       in a method, with a from its pointer receiver, it built (probe fieldlog). -->
- **A package may use `html/template` beside a fork of it.** Both have a type `FuncMap`, and a package that also reaches
  `go/token` did not build.
  <!-- Train 39, 0f0c78bd87 (row 380, R). The published 1.26.11.1 stops with CS0426 (probe tfork2, linux, 2026-12-24). -->

**Modules.**

- <a id="json-iterator-and-go-toml-run"></a>**json-iterator and go-toml run.** `github.com/json-iterator/go` reaches
  every type through `github.com/modern-go/reflect2`, which calls into Go's runtime and reads slices and interfaces as
  raw words. Both convert as published, with no copy and no `replace` line, and `Marshal` and `Unmarshal` give Go's
  results, for slices and `jsoniter.RawMessage` too. `github.com/pelletier/go-toml/v2` steps between the nodes of its
  parse tree by pointer arithmetic, and runs too.
  <!-- reflect.GoLinknameUnsafeNewArray and GoLinknameTypedslicecopy; InterfaceHeaderBox.OnHeaderFieldStore and
       headerStore.go's field commits; the size-equal pun over references. Behavioral row ReflectSliceLinknamePull.
       COORD 20261221T231114Z. -->
  <!-- golib SliceHeaderBox, reached from unsafe.To's three entrances (SliceHeaderViews); GolibTests
       SliceHeaderViewTests and the AtlasNamedRefusals row's slice line, now served. COORD 20261212T164831Z, T35. -->
  <!-- golib ж.ElementStorage, the interior pun and the interface words view; the linkname forward to
       reflect.GoLinknameTypedmemmove. Rows UnsafeInteriorReach, ReflectTypedmemmovePull and AtlasNamedRefusals.
       COORD's C45 seats of 2026-12-10 (owner yes on go-toml), T34. -->
  <!-- T32 seat claude/i9-reflect2-fork (i9), cut on master 63c6e07e88: the fork's FORK.md, identity/check.sh (110
       lines, differing only on the six LikePtr lines until the interface model moves to InterfaceHeaderBox, T31 seat
       6) and json-iterator v1.1.12's suite under Go 1.26.11 (1287 tests, the same verdict for each, original vs fork).
       COORD rulings 2026-12-07: NEWS in this block (b); LikePtr stays printed, parity never exclude. -->
- **bbolt and etcd's server run.** `go.etcd.io/bbolt` converts and builds with no change. It keeps databases of up to 1 GB,
  in files that Go's bbolt reads and changes too. etcd's server, 357 packages with what it imports and no change by hand,
  answers health, key-value, transaction, lease, maintenance and authentication requests as Go's does, and needs a quota of 970 MB or less
  ([Known issues](../KnownIssues.md#mapping-over-2-gb)).
  <!-- Train 39, merge f3a689ab09 (row 351, claude/p1-bbolt-cures), and the entry's merge (row 352). The published 1.26.11.1
       does not build bbolt (CS0234, probe rbolt, linux, 2026-12-23). P1 ran bbolt v1.5.1 and etcd v3.7.5 on linux/amd64
       beside Go, and gave the two limits. A small program that writes a database, opens it again and reads it prints what
       Go prints (probe rbolt, linux).
       From packages, 1.26.12.1-ci.51582481836: P1, 2026-12-24 14:40Z, one node over its HTTP gateway, 28 requests, the same answers but
       for a random token; again from ci.51628934476, 33 checks, 19:25Z (the spaces after commas are protobuf's own coin toss). -->
- **hugo builds whole and writes the same site.** `github.com/gohugoio/hugo`, 510 packages with what it imports and no change by hand,
  made each file of a small test site byte for byte as Go's hugo does.
  <!-- hugo v0.165.0, windows/amd64 (R, 20261224T164317Z, from the packages 1.26.12.1-ci.51582481836 with row 480, r-ent, and row 495,
       r-later-struct): 495 projects, no build error, a site of 14 files. Its own unit tests have not been run converted. -->
- **lazygit builds whole, and works in the terminal once one line of a dependency is changed.** `github.com/jesseduffield/lazygit`,
  171 projects with what it imports, needs no change to its C#. With the line of Go that
  [Known issues](../KnownIssues.md#a-program-stops-in-goid-get-with-no-implementation-reached-this-compilation) gives for
  `petermattis/goid`, it shows and changes a repository, and 680 of its 681 integration tests pass on Windows, three of them only when each
  runs alone. The last one allows the screen two seconds, and the converted program takes longer.
  <!-- lazygit v0.67.0, windows/amd64 (H, 20261224T232338Z), converted from Go with the generator of row 508 (now in), in a real terminal:
       status, files with a diff, branches, commits. Go passes the same 681 on that machine. The tests need two more changed lines of Go, for the
       tests alone: a path in pkg/integration/components/test.go:244, which Go needs on Windows too, and deadlock.Opts.Disable in
       pkg/gui/gui.go:1051, since their debug mode turns go-deadlock's checks on. The three that pass alone had met lazygit's own limit of
       40 seconds; the one left is ui/range_select_with_autoscroll, right with a limit of 30 seconds in both. -->
- **traefik runs whole, after changes by hand to two of its packages.** `github.com/traefik/traefik/v3`, 2,384 packages with what it
  imports, converts and builds. As a proxy in front of a small web server, over plain HTTP and on Linux, it answered the requests we
  sent it, its own API and its help as Go's traefik does. It starts slowly: a debug build answers after about 25 seconds, Go's after two.
  The changes are in one DNS provider
  ([Known issues](../KnownIssues.md#a-generic-function-with-the-constraint-error-does-not-take-a-pointer)) and in wazero, which asks the
  processor for its features in assembly.
  <!-- 2026-12-25 (P1, 20261225T004141Z): v3.7.16 whole, linux/amd64, Debug, converter 4adb592cc8: 36 requests through the proxy (path, host, method,
       regexp, query and header rules, basic auth, redirect, gzip, strip, headers, weighted balancing, rate limit, a dead backend, a body of 3 MB,
       the dashboard), 9 API answers, the metric names, the exit code after SIGTERM: 1,613 lines equal; the log's 60 lines but for the order
       at the stop. The four: Azure armresourcegraph (two struct conversions of a type parameter, cured since by rows 519 and 528), ucloud/error
       (a namespace, cured at the tip), lego's rage4 (J239), wazero's cpuid. Read again whole (P1, 20261225T051752Z) with the packages and the
       converter of 1e78772c53: the same 1,613 lines, twice; two left, each tried without its change: rage4 (two CS0311) and wazero's
       cpuid (it builds, and traefik stops at its start). Start, alone on the box: 23.5 and 24.7 s, Go's 1.8.
       Not read: other providers, ACME, TLS, HTTP/3, WASM plugins. The older reading: -->
  <!-- github.com/traefik/traefik/v3 v3.7.16, linux/amd64, Debug (P1, 20261224T045141Z; corrected 20261224T183905Z: the whole program is 2,384
       packages, all convert at 4fd8b1ce93, its build was running then). Converted at pass 70 of train 39,
       built with golib and the generator of f335ab415f. 19 packages were changed by hand; rows 373 and 378 cure two of them
       (feature/ec2/imds, etcd's transport), so 17 are left: gateway-api's typed clients (5), wasi-go (4), wazergo (2),
       influxdb-client-go (2), go-github, nomad/api, yaegi's stdlib and the fork of gorilla/mux. The function: the cpuid of
       wazero, which is assembly. P1 wrote zerolog's isNilValue by hand too; it converts since claude/p5-jan-interface-words. Compared: version, --help (1,746 lines), healthcheck --help
       (1,738 lines), and 235 lines of answers: path, host, method and regexp rules, basic auth, a redirect, gzip, weighted
       servers, a body of 3 MB, the admin API, the metric names. The published 1.26.11.1 stops at the smallest program
       of each cause (probes r18, r31 to r40, r45 to r47), and does not build wazero v1.8.0 (CS1929, probe r54). -->
- **`github.com/rs/zerolog` logs errors.** `log.Error().Err(err).Msg("failed")` stopped the program with a panic, in every
  zerolog from v1.18.0 to v1.34.0. The library asks whether an interface holds a nil pointer by reading the interface's second
  word as a number, `(*[2]uintptr)(unsafe.Pointer(&i))[1] == 0`; go2cs now answers it.
  <!-- claude/p5-jan-interface-words (P5, 2026-12-24); row InterfaceWordNumbers, which has zerolog's function. The published
       1.26.11.1 panics in Err (P1, probe r51). -->
- **`github.com/gofiber/fiber/v2` builds and runs.** Its brotli library computes with a constant shift,
  `var mask uint32 = 1<<bits - 1` where `bits` is a constant: that did not build where the result is unsigned or narrower
  than `int`. fiber also uses two packages named `gzip` that each have a type `Reader`; giving both to an `io.Reader`
  in one package did not build.
  <!-- Train 39, merge 9da72a6efc (row 349, claude/p5-cure-line: ba60bc6fc1, 9793b4672f, 2ce0555ad2); rows
       UntypedConstUnsignedContext and AdapterStructSideCollision. The published 1.26.11.1 stops with CS0266 (probe mask,
       and fiber v2.52.16 itself, linux, 2026-12-23). A small fiber service prints what Go prints (probe rfiber, and P5,
       20261223T211744Z). -->
- **The AWS SDK for Go, version 2, builds and runs.** A program that uses its `config`, `credentials` and `service/s3`
  packages converts whole and prints what Go prints. The SDK has two packages named `http` that each have a type
  `ResponseError`, and go2cs took one for the other.
  <!-- Train 39, d91601a0bd (row 373, C5); row AdapterOfSameNamePackage. The program and its reading are C5's. The
       published 1.26.11.1 does not build the SDK (CS0412 and CS1628 in a program over feature/ec2/imds, probe rimds,
       linux, 2026-12-24). -->
- **`github.com/hashicorp/go-hclog` builds and runs.** Its `ExcludeFuncs` is a slice of functions that take `...any`. A
  function value can be appended to such a slice.
  <!-- Train 39, ca098518bb (row 375, P1) and ed40ba5efd (row 379, P1). The published 1.26.11.1 stops with CS0051, CS0102
       and CS0106 for v1.6.3, and with CS0246 for the append (probes rhclog and appendfn, linux, 2026-12-24). -->
- **`github.com/cenkalti/backoff/v5` can be called with a function literal**, as in
  `backoff.Retry(ctx, func() (*answer, error) { … })`.
  <!-- Train 39, ca098518bb (row 375, P1). The published 1.26.11.1 stops with CS0411 for v5.0.3 (probe rbackoff, linux,
       2026-12-24). -->
- **`github.com/yuin/gopher-lua` runs.** It keeps most numbers that a script computes in a block of memory of its own, and
  points an interface value at them through `unsafe`. A script stopped at the first such number, with "cannot read native
  memory".
  <!-- Train 39, 099e241476 (claude/p5-header-named-data, P5), after f335ab415f. With the published 1.26.11.1 the script of
       probe rlua (fib(18), a sum, 1/3 in a loop, a table of 300 numbers sorted; gopher-lua v1.1.2) ends with that error;
       with the cure it prints what Go prints (linux, 2026-12-24). -->
- **`google.golang.org/grpc` builds in two more places**: its health package, where a function literal returns the
  results of a call with other result types, and its xds client, where two imported packages named `status` each keep
  their own type. grpc's test projects compile too.
  <!-- The six test projects: merge 68769dc714 (row 295). -->
  <!-- src/go2cs/convFuncLit.go forwardedTupleDiffers; behavioral test FuncLiteralDeclaredResultIface. -->
  <!-- src/go2cs/importOperations.go markAliasKeysOfUnpublishedTypes; TestTypeKeepsItsPackageBesideASameNamedAlias. Found
       in go-control-plane's discovery service, which grpc's xds client reads. -->
- **A package below a command's directory, and a package at a module's root named unlike the module, build.** A module
  may keep packages under a command, as client_golang keeps `examples/middleware/httpmiddleware`; such a package is
  now named by its import path. Reconverting an earlier conversion writes the new project file beside the old one,
  which is named after the command's directory (`mw/sub/mw.sub.csproj`): delete the old one, or `dotnet build` with no
  project argument in that folder stops with MSB1011.
  <!-- importOperations.go getProjectName (a command's main.go above the package is a fallback, not a stop);
       TestProjectNameBelowACommandIsItsImportPath, behavioral row PackageBelowCommand; COORD 120004Z. P3 seat read
       92: with no go.mod, the nearest command names the package even past a folder with no Go files (SHOULD-FIX 1);
       the old project file left beside the new one (NOTE 3). -->
  <!-- Lane H, ROOT-NAME RECORD (COORD's GO of 2026-12-12). Row RootPackageName, output-compared vs Go. -->
- **The test of an external test package builds in two more forms** (`go2cs -tests`): a generic test function
  constrained by another package's interface, in a package whose only tests are `package foo_test`, and a type there
  under a name `foo` has.
  <!-- testConversion.go writeExternalVariantMetadata; TestShapeWitnessRecompiledExternalSuiteDeclaresItsFamilyInTheTestClass. -->
- **A module's converted tests start and end as Go's do** (`go2cs -tests`). A package that a test file imports for its
  side effects is initialized before the test file's variables, and a goroutine that logs after its test has ended no
  longer ends the whole run while other tests run. An `init` function that starts a goroutine and waits for it
  returns.
  <!-- src/go2cs/testConversion.go testHostImportInits; converter tests TestTestHostInitializesTheTestFilesImportsFirst
       and ...Runs. protobuf v1.36.12's own tests, 2026-12-22. -->
  <!-- src/core/golib/builtin.PackageInit.cs initPackages; src/go2cs/testConversion.go writeTestHost,
       withProductionInit; converter test TestTestHostInitializesTheTestFilesImportsFirstRuns (packages waits and
       asks). github.com/prometheus/client_golang's own tests, 2026-12-22. -->
  <!-- claude/p5-newat-nil, train 39, merge 9ea0cfcc80 (row 208); GolibTests LogAfterCompleteTests. gin v1.12.0's own
       tests, 2026-12-22. -->
- **A package with its own struct named like another package's struct can pass the other one as an interface**, as
  client-go's `tools/events` does.
  <!-- go2cs-gen StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName /
       GetRefReceiverMethodNamesBySimpleName bind each candidate's receiver; behavioral row
       ForeignAdapterSameNameStruct; GenTests FriendBridgeBoxReceiverTests; COORD GO 121833Z. -->
- **Converting a module: two packages that spell one
  unnamed struct now agree on its layout by themselves.** When code such as ccgo's output declares the same
  unnamed struct in two packages (modernc.org/sqlite's `TLARGE_INTEGER` and modernc.org/libc's `largeInteger`),
  a `go2cs -recurse` run now seeds the declaring import so that both packages hold the struct's arrays the same way,
  and a value of it crosses between them by value. Before, this took `-inline-arrays=<import path>#<TypeName>` by
  hand, which still works; converting modernc.org/sqlite for Windows no longer needs it. This was measured on
  windows/amd64, linux/amd64, linux/arm64 and darwin/amd64. See [`-inline-arrays`](../CommandLine.md).
  <!-- C2 seat (3)+(A), the -recurse importer seed (W18 ruling C item 3, scope b), merged with master at 18960ca538
       (inbox/COORD/20261120T065353Z-C2.md); the dotnet legs were run by P2 (20261120T065907Z-P2.md onward). The rule:
       docs/ConversionStrategies-Reference/slices-and-arrays.md, "A struct read from native memory holds its arrays
       inline, and seeds make two packages agree" (f8ad290f77, ae7eaf1ee4). Check C2's final READY post before release:
       READY waited for the CNR leg when this draft was started. -->
  <!-- 2026-11-23 (P1): landed by train 2, merge 00b0dc37dd (claude/c2-recurse-importer-seed 752d4d63db). The sqlite
       sentence: KnownIssues.md "Converting modernc sqlite for Windows needs a seed for libc's `largeInteger`" (master
       seeds it; 1.26.11.1 needs the flag). -->
- **Converting a module: github.com/zeebo/xxh3 converts as is.** Plain xxh3 v1.1.0 now converts with
  `go2cs -recurse`, with no `replace`, and computes the same hashes as Go on windows/amd64, linux/amd64,
  linux/arm64 and macOS on Intel and Apple silicon. Its `unsafe` views of a string's or a slice's bytes convert, and
  on arm64 its NEON assembly is forwarded to the package's own Go functions. The `replace` that the 1.26.11.1 notes
  describe still works but is no longer needed. See [Limitations](../Limitations.md#unsafe-header-views).
  <!-- 2026-11-30 (i9). The header views: train 10's C45 (3063d7e7cc). The arm64 forward: the sibling rows of train 2
       (ac764e5c5d), which compile only with claude/i9-asm-forward-ref (4af8a7203b, ref at the forward, COORD
       20261130T100159Z). Readings: TestXxh3LongInputsHashAsGoDoes on the union a17e2053fc (not for merge), os-matrix
       cgo-e2e: PASS on linux-arm64 and linux-x64 (46394410319), win-x64 (46394420521), osx-arm64 and osx-x64
       (46396121903). The 1.26.11.1 notes' replace: NEWS.md, "github.com/zeebo/xxh3 converts through a copy go2cs
       carries". The fork stays in the repository for .5 for ritchiecarroll/typescript-go-cs (COORD 084023Z). -->

**Types and values of your own names.**

- **An interface used by its own name and by another package's alias of it builds.** With `type Tty = tty.Tty`, a pointer
  type converted to both names stopped the C# build with `CS0102`.
  <!-- go2cs-gen ImplementGenerator.cs emittedPointerPairs; GenTests AliasedInterfacePointerRecordTests. lazygit v0.67.0's gocui
       with tcell's Tty, 2026-12-23. -->
- A conversion to another package's type builds where your package has a type of the same name: `uv.Key(k)` beside a `Key`
  of your own, as in `charm.land/bubbletea`. A type defined over a struct named `file`, `required`, `scoped` or `await` has
  its fields, and a package variable named by a C# keyword, such as `var char = …`, builds with a large value.
  <!-- Train 39, claude/c1-jan-foreign-name-twin f05b71691d (row 405) and claude/c1-jan-keyword-type-name 9944dbe5b5 (row
       404), C1; claude/c3-lazy-keyword-var b5e27c284f (row 412), C3. The A reviewer: 10 units over three packages, and 92
       keyword names. -->
- `return 1, "a" + "b"` into a result of your own string type builds, and so do joined string constants among several
  assignments and as the second value of a `...T` parameter.
  <!-- Train 39, coord/day-joined-literals 328fdc25ee (row 413, COORD); row NamedStringConcat, joined.go. The published
       1.26.11.1 stops with CS0029 and CS1503. -->
- `f(&*p)` builds, and so does `defer h.set(false)` for a parameter of your own bool type, `v << (Big & 7)` with a constant past
  64 bits, and a package where an unexported variable and an exported type share one unnamed struct type.
  <!-- Train 39, claude/c2-jan-small-builds 5993cc6b7d (row 428, C2); rows ReAddressedPointer, AnonLiftPublicMember,
       WideConstMaskInt, DeferNamedBool. Red at the published 1.26.11.1 (COORD's probes of 2026-12-24, and C2). -->
- A type defined over another package's array type builds (`type arr lib.Arr`), and so do a method that a generic embedded
  struct promotes behind an interface, `go x.get()` for such a method with a result, and a conversion between structs with
  several unnamed struct fields.
  <!-- Train 39, C1: claude/c1-jan-foreign-array-type 6add5e716a (row 432), claude/c1-jan-generic-embed 8e675d50ba (row
       431), claude/c1-jan-nested-lift-record 9669ce7fc5 (row 430). CS0246, CS0029, CS1929 and GO2CS0010 before. -->
- A conversion between two struct types that are both defined over a third one, `tea.KeyReleaseMsg(k)` with `k` a
  `tea.KeyPressMsg`, builds in every combination of packages.
  <!-- Train 39, claude/c1-jan-foreign-defined-pair 962998a5ca (row 420, C1); row ForeignDefinedPairConversion. CS0030 before;
       charm.land/bubbletea. -->
- Prometheus's `tsdb/index` and libopenapi's `datamodel/low/v3` build. A variadic parameter may have the name of the package
  its element's type comes from (`chunks ...chunks.Meta`), and a generic function may use another package's
  `interface{ Build(string) error; *T }` as its constraint.
  <!-- Train 39, C3: claude/c3-variadic-package-name 2e2af09bce (row 417), claude/c3-pointer-method-foreign-constraint
       973aa6ddad (row 418), claude/c3-forwarder-witness-using dd611e46a5 (row 419); rows VariadicPackageName,
       PointerMethodForeignConstraint, ForwarderWitnessUsing. Both packages were built, not run (C3, 2026-12-24). -->
- `github.com/google/go-github` converts and runs: a generic call may take the address of an unnamed struct literal beside
  the type arguments it writes out. So does a module with an import path element that starts with a digit, such as
  `github.com/42wim/httpsig`, and a struct may promote a pointer method from another package's empty struct.
  <!-- Train 39, C5: claude/c5-generic-call-literal-address d1e1120e56 (row 421), claude/c5-digit-path-element e417ec4949
       (row 422), claude/c5-zero-size-embed-forwarder f3f38f4329 (row 423). go-github v89: a program that lists issues with
       paging and a rate limit, and reads a 404, against a local server, and httpsig's signature, as Go, linux/amd64 (C5,
       2026-12-24 09:29Z). The published 1.26.11.1: the conversion fails, CS1514, CS0192. -->
- `github.com/onsi/ginkgo/v2` and the `it` package of `github.com/samber/lo` convert and run. A type parameter may have a
  func type as its constraint, `[I ~func(func(T) bool)]`: a call, a `range` over it, an assignment and a conversion are
  Go's. [Known issues](../KnownIssues.md#func-type-parameter-refused) has the forms that are still refused.
  <!-- Train 39, C3: claude/c3-jan-func-type-param 56f9581698 (row 424), claude/c3-jan-defined-struct-view be95d94233 (row
       425); rows ConstraintFuncType, StructViewOfDefinedStruct. Three specs over ginkgo v2.40.1 give Go's report
       (its last line number with row 443), and six functions of lo/it v1.53.0 are as Go, linux/amd64 (C3, 2026-12-24 09:39Z). ginkgo's own tests were
       not run. The published 1.26.11.1 could not convert either. -->
- A module with a vendor folder, or with a `replace` to a fork, converts with `-recurse`: each package keeps the path that the
  program requires it by. A package path that begins like a nearer namespace is written from the root, and a pointer to
  another package's slice type can be viewed as a pointer to the plain slice.
  <!-- Train 39, P1: claude/p1-day-replaced-module 8b88655c73 (row 433), claude/p1-day-root-paths 280c491db6 (row 434),
       claude/p1-day-foreign-slice-pointer ad89c0099a (row 435); tests TestRecurseReplacedModules and TestRecurseVendorFolder,
       rows NearerNamespaceRoot and ForeignSlicePointerView. traefik's fork of gorilla/mux, lazygit's vendor folder; three real
       modules beside Go, linux/amd64 (P1, 20261224T102529Z). The published 1.26.11.1: CS0234, CS0117. -->
- A type defined over another defined channel type, `type Requests Queue` with `type Queue chan Request`, is a channel: it is made,
  sent to, ranged over and closed. A Go type may be called `System` or `Microsoft`, as in `github.com/hashicorp/nomad/api`.
  <!-- Train 39, P1: claude/p1-day-channel-over-channel dbb318941e (row 440), claude/p1-day-type-system 1526f1ee83 (row 441); row
       TypeNamedSystem. CS0118, CS0426 and CS0576 before. -->
- A type defined over another package's array type, `type MyKey lib.Key` with `type Key [4]byte`, converts to and from the plain array,
  and an element of a `[]MyKey` may leave its type out, `{1, 2}` for `MyKey{1, 2}`.
  <!-- Train 39, claude/c1-day-foreign-array-conversion bc53f1d188 (row 457, C1, J165); row ForeignArrayDefinedType. CS0030 and CS0029
       before. Found by the A reviewer. -->
- A variable declared behind a label, `retry: err := open()`, builds where a block ahead of it has one of the same name
  (`github.com/gofrs/flock`).
  <!-- Train 39, 5a4fa45981 (row 506, claude/p2-day-label-scope 61ab7d089f, P2, h4); row GotoLoopVariables (scope.go). CS0136 before, in 1.26.11.1 too. -->
- A method promoted from an embedded generic type stays callable from another package where the type argument comes from a third one,
  `Branches.GetItems()` over `type BranchesContext struct{ *FilteredListViewModel[*models.Branch] }`. `lazygit` builds with no error.
  <!-- Train 39, 164d4454d9 (row 508, claude/h-witness-promoted-scope 5a6af47cd0, H); row WitnessTypeOwnConstraint (lists.go). CS1929; an old
       fault: lazygit needed 12 lines by hand for it on the 23rd (H, 20261224T041250Z). -->
- `make`, `new` and `append` take an unnamed interface, `make(chan interface{ Close() error })`: `caddy`'s core, 137 packages, builds with no change by hand. Beside it: an
  exported alias of an unnamed struct in a package named like a C# keyword (`in.A`), and a folder named like a predeclared type
  (`error/` with a package below it).
  <!-- Train 39, 9e536278bb (row 511, claude/c2-jan-rest-of-j96 57dc150f25, C2, J96 and J97); rows UnnamedInterfaceOperand, KeywordPackageTypeAlias,
       PredeclaredNameFolder. Loud, in 1.26.11.1 as well. The folder's namespace is Δerror. -->
- A type parameter may be named like a C# keyword or a name of go2cs's runtime, `func conv[in, out any]` or `type set[record any]`.
  <!-- Train 39, 2b60f7f012 (row 516, claude/c5-type-param-keyword 6ac6cf9e52, C5, J208); row TypeParamKeywordNames. CS1031 and CS1960
       before, in 1.26.11.1 as well. -->
- A method is reached through an embedded struct that itself embeds a type of its own name, `type Header struct{ in.Header }`.
  <!-- Train 39, f8fded2a33 (row 517, claude/c5-embed-named-as-type e38a2475cc, C5); row EmbedNamedAsType. CS0117 before, in 1.26.11.1 as well. -->
- Two small forms build: an array literal with keys of combined constants, `[...]string{optRead | optWrite: "rw"}`, and a pointer as the
  type argument where the constraint is an alias, `type Messager = interface{ Message() string }`.
  <!-- Train 39, e33a0eb1af (row 523, claude/p5-key-and-alias-constraint 15292a85a2, P5); rows SparseArrayNamedIntKey (combinedkeys.go),
       ConstraintAliases (aliaspointer.go). goccy/go-json's table of escapers. CS1503 and CS0311 before; some of the key forms built in
       1.26.11.1 (Known issues says which). -->
- **The Caddy web server builds and serves as in Go.** `caddy` v2.11.9 with its HTTP server, file server, compression and reverse proxy, 736
  packages, converts and builds with no change by hand, and answered some 600 requests over plain HTTP as Go's does, on Linux. It takes some
  seconds to start, where Go's takes a fraction of one. The last piece was a type defined over another package's struct
  that has arrays and no exported field, as `circl`'s `kyber768.PublicKey` is.
  <!-- Train 39, 25fb8ab4f2 (row 524, claude/c2-day-unexported-array-wrapper a5c5c59c5a, C2); row ForeignUnexportedArrayWrapper. CS0192 before, in
       1.26.11.1 as well. C2's comparison, 2026-12-24, linux: 104 raw requests one by one, 400 with 50 at once, the 104 again. -->
- A struct converts to and from a type parameter over struct types, `T(t)` with `[T PlainDate | RFC3339]`, both defined over `time.Time`:
  the Azure SDK's `armresourcegraph` builds. A struct that holds an array still does not
  ([Known issues](../KnownIssues.md#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build)).
  <!-- Train 39, 61937c67d5 (row 528, claude/p1-eve-struct-typeparam-cast 213ac22fb9, P1); row StructTypeParamConversion. CS0030 before, in
       1.26.11.1 as well. The last package of traefik v3.7.16 that did not build. Azure's client answers a query, an error and the times
       as Go. Arrays wait for January with C3's general form (J211). -->
- `github.com/nats-io/nats.go` builds and runs: publish, subscribe, request, timeouts and drain. A type of a package that is named
  like something in go2cs's runtime, nats.go's `builtin` or a package `slice`, can be stored in an interface.
  <!-- Train 39, claude/c5-adapter-reserved-package 1544f3a918 (row 451, C5); row AdapterOfReservedNamePackage. nats.go v1.56.0
       against a small local server, as Go, linux/amd64 (C5, 2026-12-24 11:57Z). CS0246 before. It needs row 417's variadic cure
       too. -->
- A deferred or spawned call of a method may take an expression of constants, `defer s.push(5 << 1)` or `go s.name("a" + "b")`.
  <!-- Train 39, claude/c4-day-defer-constant 62c7e44588 (row 461, C4); row DeferNamedBool (basic.go). CS0123 before. -->
- A struct that promotes a method named with a C# keyword, `lock` or `object`, from an embedded interface converts to an interface
  through a pointer.
  <!-- Train 39, claude/p2-day-keyword-promotion ff6ae07e09 (row 465, P2, J147); row DynamicInterfaceKeywordMethod (promoted.go).
       CS1929 before. -->
- A deferred method call, or one started with `go`, builds when it reads a variable twice inside a function literal: in its
  receiver, and in a call whose results spread among its arguments, `defer T{len(s)}.add(sum(sizes(len(s))))`.
  <!-- Train 39, fd43e0aad4 (row 467, COORD, found by random programs, qx9302 f33); row DeferMultiValueSpread. CS0841 before; the
       random function builds in 1.26.11.1, the two small forms do not. -->
- A type parameter that is a string or a slice of runes, `[T string | []rune]`, converts to `[]rune` and to `string`. `lipgloss` and
  what is built on it need it.
  <!-- Train 39, claude/c5-rune-string-constraint 44ca3dfb07 (row 469, C5); row RuneStringConstraint. CS1503 before, in
       charmbracelet/x/cellbuf. -->
- Joined string literals convert to a defined byte or rune slice, `Runes("a" + "b")`, and a sign may stand before a quotient of
  float constants where an integer is wanted, `f(-(4.0 / 2))`.
  <!-- Train 39, a222bcfcc4 and a6c17b39aa (rows 470 and 471, COORD, J122 and J134); rows DefinedElemStringConversion and
       FractionalIntConst. CS1503 before, in 1.26.11.1 as well. -->
- Programs over `github.com/urfave/cli/v3` convert with its flag types, `cli.StringFlag` and the others: aliases of a generic type whose
  argument the package does not export.
  <!-- Train 39, claude/p6-cli-alias-witness c95c324805 (row 472, P6); row AliasOverHiddenWitness. GO2CS2013 before. -->
- An `unsafe.Pointer` may be given to a type parameter, `slices.Contains(path, p)` over a `[]unsafe.Pointer`. `go.starlark.net` needs it.
  <!-- Train 39, c366e4674e (row 474, COORD); row UnsafePointerArgPassing. CS0315 before. -->
- Three forms met in mocks and file libraries build: an unnamed struct given to an exported generic type, a package's own type with the
  name of an alias it imports (`golang/mock`), and a type named like a package beside it (`fsutil`).
  <!-- Train 39, claude/c2-jan-generic-lift-public 27716c764e (row 477), claude/c2-jan-same-name-alias 2c2ececc79 (row 478) and
       claude/c2-jan-type-named-package 84f1b3497f (row 479), all C2. CS0050 and CS0426 before, in 1.26.11.1 as well. -->
- **A client that `ent` generates converts, builds and runs its migrations.** `ariga.io/atlas/schemahcl`, which they import, fills another
  package's unnamed struct field with a third package's struct, `Start: r.Start`. go2cs writes that move, in both directions, wherever
  Go assigns a value.
  <!-- Train 39, claude/r-ent c77bd14642 (row 480, R); row ForeignUnnamedStructMove; converter foreignUnnamedStructMove.go. CS1503 before,
       in 1.26.11.1 as well. ent v0.14.6, atlas v0.36.2. -->
- A pointer parameter that has the name of an imported package, `source *source.Source`, can be given another pointer, in a `select`, a tuple
  and a `for` clause as well. `graphql-go` does so.
  <!-- Train 39, claude/c5-pointer-param-package-name 217d6b788b (row 492, C5, with row 484); row RepointedParamNamedAsPackage. CS0118
       before, in 1.26.11.1 as well. -->
- A variable of an unnamed struct type, `var nop = struct{ namer; sizer }{…}`, is given to an interface above its declaration or in another
  file of the package. `hugo` does this.
  <!-- Train 39, 245cb1be1b (row 495, claude/r-later-struct fb0fe48d5a, R); row LaterDeclaredUnnamedStruct. CS0029 and CS1503 before, in
       1.26.11.1 as well. -->
- `[]unsafe.Pointer(nil)` builds, also in `append([]unsafe.Pointer(nil), s...)` and for a slice of such slices.
  <!-- Train 39, 0b4e194d01 (row 498, claude/p5-nil-pointer-slice e96f278ab5, P5); row NilSliceConversion. CS1503 before, in 1.26.11.1 as well. -->
- `append(b, ("ab" + "cd")[:n]...)`, a joined or parenthesized string literal that is sliced and spread, builds.
  <!-- Train 39, claude/p2-day-sliced-literal-spread 6a7087d4b1 (row 485, P2, J186); row AppendSlicedStringLiteral. CS1061 before, in
       1.26.11.1 as well. -->
- Seven small forms build: a func literal with results in `defer` or `go`; a parameter that has the name of an imported package, in
  every statement; a variable that hides another below a label; a type defined over `unsafe.Pointer` to and from `uintptr`; a named map
  keyed by a one-way channel; an exported alias of `struct{}` in the packages that import it; and an interface of a package whose
  directory has another name than the package.
  <!-- Train 39, claude/p5-loud-seats 05b71f37a5 (row 484, P5). CS0149, CS8030, CS0103, CS0136, CS0030, CS0246 and CS0234 before, in
       1.26.11.1 as well. -->
- Three forms from Open Policy Agent build. A struct type may have a field of its own name and other types defined over it, which is how
  `mna/pigeon` writes its parsers (`type expr struct{ expr any }`, `type andExpr expr`). A func type may be called `Equals`. An alias may
  name, at any depth, a type defined over an interface: `type HashMap = TypedHashMap[T, T]` over `type T any`.
  <!-- Train 39, 32653f9680 (row 486, COORD, J120 with it); rows FieldNamedAsType (definedover.go), ReservedNameShadows and
       UsingAliasMapTarget. CS1061, CS1739, CS0246 and CS0426 before, in 1.26.11.1 as well. -->
- `github.com/go-openapi/spec` builds: one unnamed struct type in the fields of two unexported structs, in two files, is one C# type.
  A struct converts through another package's chain of definitions below a generic type, `type GenInt Gen[int]` and `type GenInts GenInt`,
  and a method of a generic func type meets an interface where the type's constraint has methods, as in `github.com/stealthrocket/wazergo`.
  <!-- Train 39: claude/c1-day-module-builds 7e0eac902e (row 464, C1; row AnonLiftPublicMember; CS0029), P1:
       claude/p1-day-struct-chain-rest 5d9cd0c665 (row 462; row DefinedForeignStructChain; CS0030), claude/p1-eve-func-adapter-witness
       a61ed2aaad (row 463; row WitnessedFuncTypeAdapter; CS0305). -->
- `github.com/antlr4-go/antlr/v4` and `github.com/google/cel-go` convert, build and run. A pointer to a generic type that calls its
  type parameter's methods can be the type argument of another such type, `NewStore[*Word, *Equal[*Word]](…)`, which stopped with
  `GO2CS2013`. A struct whose fields do not use such a parameter, `type Repo[T Lesser[T]] struct{ name string }`, takes a pointer for it
  (`CS0311`), and an interface embedded through an alias is found below a pointer embed (`CS0103`).
  <!-- Train 39, R: claude/r-pointer-to-witnessed 4c30bc8ae0 (row 453, C3's cure 5b7d5c4dc5, J145), claude/r-package-named-type
       39064f394d (row 454); rows PointerToWitnessedGeneric and AliasEmbedMapPtrAtomicStore. antlr v4.13.0 and v4.13.1, a program over
       each, and cel-go v0.31.0, a program that compiles and evaluates expressions: as Go, windows/amd64 (R). Repo: COORD's probe
       sc1, 25 lines as Go, and no build without row 453. -->
- `github.com/dgraph-io/ristretto` hashes its keys, and go-ethereum reads its clock. Modules pull such functions of Go's runtime
  by name, `//go:linkname memhash runtime.memhash`, and the first call of one stopped the program with a
  `NotImplementedException`. The eight that Go keeps open for them work now: `memhash`, `strhash`, `nanotime`, `cputicks`, `memmove`, `memclrNoHeapPointers`, `throw`, and
  `mallocgc` for bytes. The stores of badger v4 and pebble v1 still stop later, at their skip list
  ([Known issues](../KnownIssues.md#a-module-that-pulls-a-runtime-function-by-name-stops-at-its-first-call)).
  <!-- Train 39, claude/p5-jan-runtime-pulls 777ee49984 (row 447, P5); row RuntimeLinknamePull has the modules' own functions. The A
       reviewer: 12 units, memory kept and zeroed over collections. -->

**Refused by name.** Where go2cs cannot convert a construct, the conversion stops and names it, instead of writing C# that
does not build or behaves otherwise:

- `GO2CS2024`, a generic type defined over a named interface (`type Gen[V any] Lookup[string, V]`); `GO2CS2025`, a type
  parameter whose constraint has a func type beside a method or another kind of type; `GO2CS2026`, a method value, deferred call or `go` call bound past another
  package's unexported embed and a pointer, where a plain call converts; `GO2CS2027`, a store through
  `*(*unsafe.Pointer)(…)` into a type it cannot reach. [Diagnostic codes](../DiagnosticCodes.md) has every code, and
  [Known issues](../KnownIssues.md) has the way around each.
  <!-- funcTypeParamRefusal.go, TestFuncTypeParamRefused; P3 SF1 on the funclit seat; COORD 000015Z option A. -->
- **The converter stops where it would have left a marker in
  its output.** Some names are known only after a package's records are final, so the converter writes a marker and
  rewrites it afterwards. When that pass cannot finish a file, go2cs now stops with error `GO2CS2014`, which names the
  file and line, where it warned and left a marker that does not compile. This applies on every converted platform.
  See [Diagnostic codes](../DiagnosticCodes.md).
  <!-- P5 godebug adapter seat, READY 2026-11-19 12:37Z at 95d7d7b04f (inbox/COORD/20261119T123751Z-P5.md),
       renumbered at cbc0aa3cc8 (20261119T185441Z-P5.md). The one corpus file it moves:
       internal/godebug/godebug.cs.auto, the same line on all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge f4f933aac7 (claude/p5-dot5-godebug-adapter cbc0aa3cc8). "a new error
       code" became GO2CS2014. Dropped as internal (a review copy, not shipped code): "A package written entirely by
       hand now has the markers in its review copies (`.cs.auto`) rewritten too." -->

### cgo

- **cgo packages convert with their module and build their own C code.** `go2cs -cgo` combines with `-recurse`, so a
  module's cgo packages convert with it. The C functions a cgo preamble defines and a package's own `.c` files are
  compiled into a library beside the package (warning `GO2CS2017` names a file the go command links and go2cs does
  not), C can call an `//export`ed Go function back on the same thread, `C.x` reads and writes a C global, and more of
  C's memory reads as Go's. github.com/mattn/go-sqlite3 converts, builds and runs. For security, a package's `#cgo`
  flags are held to the go command's list of allowed flags, and on Windows a C library's dependencies are never loaded
  from the current directory or `PATH` ([Limitations](../Limitations.md#cgo)).
  <!-- Train 3, merges 8de0f7ece2, f74b4d7385, 640d45c9eb (-cgo with -recurse, the draft's bullet); train 19, merges
       299d32d798 (claude/h-cgo-p4-sidebuild), ca3af91e62 (claude/h-cgo-p4b-own-sources, GO2CS2017), f72cb41c75
       (claude/p1-cgo-resolve-dllsearch); train 20, merge 412d698677 (claude/h-cgo-p5-same-thread); train 12, merge
       ca855400f3 (claude/p2-cgo-cvars); train 21, merge f5862b0ac1 (claude/h-cgo-sqlite-compile). The memory rows:
       the companion page's "cgo". -->
- **`go2cs -cgo` combines with `-recurse`.** A module's cgo packages
  convert with the module; under `-recurse=nuget -cgo` they reference the `go.*` packages, for the machine's own
  operating system and architecture. A cgo package whose C use go2cs refuses is skipped by name and the rest of the
  module converts (a single-package `-cgo` run still stops). A `-cgo` conversion can also target another operating
  system or architecture with `-platforms` when `CC` names that target's C compiler (for example
  `zig cc -target <triple>`). Such a module uses the standard library converted without cgo, so `net` resolves host
  names with Go's own resolver and `os/user` reads the user database files; a package that imports `runtime/cgo` or
  `plugin` is refused by name. Packing a cgo package for every platform is still to come. See
  [Limitations](../Limitations.md#cgo).
  <!-- 2026-11-23 (P1): train 3, merges 8de0f7ece2 (claude/c2-cgo-nuget-pack ef5c439ee1: -cgo with -recurse 32c6b517e5;
       another target with CC 07378119f9 and 3fe912eafd; runtime/cgo and plugin 4e98cf5fab), f74b4d7385
       (claude/c2-cgo-route-skip 1207fc9db1: a route refusal skips its package, 2b4e84400e) and 640d45c9eb (re-seat
       78e369a4a9: no C compiler, no target check). The text: Limitations.md "One target", DotnetTool.md (the
       `-recurse=nuget -cgo` paragraph) and CommandLine.md's `-cgo` row. -->
- **More of C's memory reads as Go's under `-cgo`.** A pointer field of a C struct
  (`l.next`) is read and written at its Go offset in C memory, and `*pp` and `*pp = v`, where `pp` is a `**C.T`, load
  and store the C pointer itself.
  <!-- 2026-11-23 (P1): train 4, merge 1f2a9afdfc (claude/h-cgo-sb2a ad632f3c2b: [GoCgoStruct] afdfa55880, the golib
       read and write 8352e4c998, go2cs-gen's properties 0b223db1a0; three of the four cgo phase 3 layout pins
       retired); train 6, merge 5f2f2d0aa3 (claude/h-cgo-1c 487a168cb1: the **C.T load and store 68220bfa6f).
       docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9 and 18.11. -->

### Converted C# that reads closer to Go

- **Converted C# reads closer to Go.** An array literal is `array<nint>([1, 2, 3])`. Package `main` keeps its methods
  beside its functions. A library method's body sits in the package class as Go wrote it, behind a one-line
  forwarder. A function with `defer` opens on its signature line and each `defer` keeps the Go statement as a
  comment. `var c, python, java bool` is one declaration. `for v := range seq` over an iterator function is a direct
  call of the iterator with the loop body as its `yield`, as Go's compiler lowers it. A blank import's comment says
  what happens to the package's `init`.
  <!-- Train 1, merges 07483fc78a (array literal), 098b83f9a1 (main's methods), c869fc13a7 (blank import); train 4,
       merge 027073dd1f (method bodies); train 22, merges 29aa53015f (claude/p5-defer-layout) and e35b87f835
       (claude/p1-tour-multiname-spec); train 21, merges fb2526882a and 356c633636 (range-over-func). -->
- **A defined func type is a delegate of its own.** On every converted platform, a Go func type declared with `type`,
  such as `context.CancelFunc` or `bufio.SplitFunc`, is now a C# delegate named for it, whether or not it has methods;
  one without methods was written as its underlying `Action` or `Func<…>` delegate wherever it was used. So `%T`,
  reflect's `Name()` and a type switch now tell `type F func(string) error` from `func(string) error`, as Go does.
  Thirty exported types of the standard library change this way, among them `context.CancelFunc` and
  `CancelCauseFunc`, `bufio.SplitFunc`, `io/fs.WalkDirFunc`, `path/filepath.WalkFunc`, `go/types.Qualifier` and
  `archive/zip`'s `Compressor` and `Decompressor`. Compiled C# code that passed or received `Action` or `Func<…>`
  there must be rebuilt; C# source that assigns a lambda to one of these types compiles unchanged, and source that
  assigns an `Action` or `Func<…>` value wraps it, as in `new CancelFunc(action)`. See
  [Every defined func type declares its own delegate](../ConversionStrategies-Reference/struct-types.md#every-defined-func-type-declares-its-own-delegate).
  <!-- C2's D seat, COORD rulings 2026-11-23 02:36Z (cure 1) and 05:38Z (the break floor moves at the .5 release,
       F = R; this line and the binary-compatibility suppressions are owed by the seat). The thirty types are the
       exported collapse markers of the corpus at 1079ca371f, the same on windows, linux and darwin. -->
- **A blank import's comment says what happens to the package's
  `init`.** On every converted platform, Go's `import _ "image/png"` converts to the comment
  `// import _ "image/png" (init forced in ImportInitializers)`. The other two endings are `nothing to initialize`
  and, for a test file's blank import of the package under test, `compiled into this assembly; no hook`.
  <!-- P4 blank-import note, READY 2026-11-19 08:13Z at 7de4e2e267 (inbox/COORD/20261119T081355Z-P4.md); landing order
       after Tour item 4 and P1's main-holders (COORD). The text: docs/ConversionStrategies.md, the blank-import
       paragraph, and ConversionStrategies-Reference/package-conversion.md. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge c869fc13a7 (claude/p4-blank-import-note 7de4e2e267); the three
       endings read again at 97cca467a2 in visitImportSpec.go. -->

### Speed

- **A large converted package compiles in a fraction of the time.** The source generator searched the whole package
  again for every struct it filled in; it now reads the package once. The converted `runtime` package took several
  times as long before, and a build of the whole standard library takes about a third less time, both on Linux, where
  we measured it. The generated code is the same.
  <!-- src/gen/go2cs-gen/DeclarationIndex.cs, GenTests DeclarationIndexTests. Readings 2026-12-22, core/runtime, Release,
       linux, another conversion running beside both: csc over 9 min of CPU before, 1 min 43 s after. -->
  <!-- The library build: train 39, merge e007d7015d (row 86), measured on Linux x64, one machine, the whole library both
       ways (COORD, 2026-12-22). -->
- **Converted SQLite is faster and needs less memory.** A program that works on a table of 100,000 rows through the
  converted `modernc.org/sqlite` takes about a fifth less time than with 1.26.11.1, and about a third less memory
  (measured on linux/amd64, under the JIT).
  <!-- C1's readings against the published 1.26.11.1, linux/amd64, JIT, COORD 2026-12-23: 47.4 s against 60.1 (-21%), and
       467 MB against 688 (-32%); at 35cdde844d, five pairs, 49.8 s against 61.9 (-20%), and 471 MB against 676 (-30%). Go's
       own program takes 0.32 s and 20 MB. -->
- **A small program starts more slowly.** A program that prints two lines and ends takes about a fifth longer than with
  1.26.11.1, up to a tenth of a second more at each start (measured on linux/amd64 with four processors, under the JIT).
  On Windows the share is about the same, for a ReadyToRun publish too, and a Native AOT program takes about a quarter longer to start,
  which is a much shorter time to begin with.
  A program that runs for minutes does not notice it; a command-line tool that is called often can. With one processor,
  as in a small container, setting `GoCallCountingDelayMs` to `runtime` wins back more than was lost; with four it
  changes nothing ([Tuning](../Tuning.md#start-up-or-steady-state-the-call-counting-delay)).
  The first calls of a library are slower as well: the first few times a program writes or reads a thousand structs with
  `encoding/json` take up to about a quarter longer. A program that goes on doing so is soon faster than with 1.26.11.1 (measured on
  windows/amd64, under the JIT).
  <!-- Read at 35cdde844d (2026-12-23) against the published 1.26.11.1, linux/amd64, JIT: C1, 60 pairs, 440 ms against 366
       (+20%, 74 ms, slower in 60 of 60); P1, 520 against 444 (+17%). H, windows/amd64, against 69fd4a1f5f: 27 ms more in 179
       of 190 pairs. C5's, another box, 40 starts each, medians, 1.26.11.1 / dbcca8e098 / the same with the delay at
       runtime: 487 / 582 / 572 ms with four CPUs, 610 / 750 / 549 ms on one (taskset).
       i9 at 1e78772c53 (2026-12-25), an empty program, win-x64, 4 of 24 CPUs, paired rounds, each reading twice, 1.26.11.1 / now: JIT
       281 / 329 and 291 / 339 ms, ReadyToRun 204 / 236, Native AOT 84.5 / 107.8. The cause is being looked for (J257).
       encoding/json, i9 with the packages of 1e78772c53 (J270, 2026-12-25), 1,000 structs, 9 processes each, medians, twice, new over
       1.26.11.1, the best of 5 calls / of 100: Marshal 1.16 and 1.24 / 0.87; Unmarshal into structs 1.27 and 1.22 / 0.96; into any
       1.23 and 1.10 / 0.76; Indent 0.89 / 0.86. -->
- **Converting takes somewhat longer.** go2cs reads more of a program before it writes the C# than 1.26.11.1 did. The modules we timed took
  about a fifth to a third longer to convert, and a program of one page about the same time (measured on linux/amd64).
  <!-- C3, 2026-12-25 02:08Z, converter of 1e78772c53 against 1.26.11.1, a small box, two runs each, the second counted: samber/lo's it
       13.5 s for 11.4, ginkgo v2.40.1 44 s for 35, a file of 530 KB with 1,960 generic functions 66 s for 50, one page 1.7 s for 1.5. J264. -->
- **Taking the address of one slice element many times no longer slows down as it goes.** Each `&b[0]` converted to
  `unsafe.Pointer` was checked against every earlier one at that address, so gorilla/websocket's mask loop, which does
  this once per 8-byte word, slowed down as a message grew. Each one now costs the same (measured on windows/amd64).
  Several threads doing this at one address could also lose track of an earlier pointer; they no longer can.
  <!-- golib ManagedPointerTokens KeepIn, Registrants.Compact and StoreKeeping; GolibTests
       ManagedPointerTokenRunningCountTests (PinningOneAddressCostsTheSameHoweverManyBoxesItHas,
       TwoBoxesTakingTurnsAtOneAddressKeepAShortList, CompactingTheListChangesNoReadersAnswer,
       APromotionKeepsTheOrderReadersAreOffered) and PinRegistryRaceTests. Measured by i9 on a probe of the mask
       loop's shape, win-x64, 4 of 24 CPUs, 2026-12-20: a 256 KiB message took 1.36-1.40 s before and 13.2-15.6 ms
       after, about 0.4 us per pin (57651 ns per pin with 20000 boxes pinned before). The root is G's profile of
       client-go's TestWebSocketClient_MultipleWriteChannels, whose package ran 235 s before and 46 s after on G's
       box. The race: 8 threads x 200 pins of one address lost 4219-4791 of 80000 live boxes at e1e1c70955 and
       26582-29844 at 0806a9835e, 0 with the fix; A found it not observable from Go programs. -->
- **A converted C library reads and writes its own memory faster.** Code like that of `modernc.org/libc` does so
  through `*(*int32)(unsafe.Pointer(p))`, `(*T)(unsafe.Pointer(p)).f` and `unsafe.Slice`. All three now skip the
  bookkeeping that only a pointer to a Go value needs, with and without Native AOT.
  <!-- golib ManagedPointerTokens.IsNeverRegistered (the span of registered addresses) and NativeBox.FieldRef (an accessor
       found to land at Go's offset is kept). GolibTests NativeMemoryFastPathTests. COORD, 2026-12-22. -->
- **A Native AOT publish turns concurrent garbage collection off by default.** A converted program published with
  `PublishAot=true` now collects garbage in the foreground with a larger youngest generation. The converted TypeScript
  checker runs faster and starts faster this way, with more peak memory and longer pauses, and not every program gains.
  A server or an interactive program should set `ConcurrentGarbageCollection=true`, or `DOTNET_gcConcurrent=1` for one
  run, to have the .NET default back ([Tuning](../Tuning.md#native-aot-concurrent-gc), with the measurements). The JIT
  keeps the .NET default.
  <!-- golib buildTransitive/go.lib.aot.targets, pinned by TestRecurseLocalRefsImportTheAotFoldDefault; owner ruling
       relayed by COORD 2026-12-15; readings in Tuning.md's comment beside the section. -->
- **Faster reslicing, smaller Native AOT builds, and faster method sets.**
  Reslicing inlines again: a string-building benchmark that ran markedly slower on 1.26.11.1 than on 1.26.10.2
  under the JIT and ReadyToRun is back at the 1.26.10.2 speed (measured on win-x64). The pointers of golib, go2cs's
  runtime library, keep their per-type tables in one shared holder, so a Native AOT publish of the converted TypeScript parser demo on win-x64 has
  fewer symbol names and a smaller image, and the AOT compiler needs less memory. A program with many types builds
  its method sets, a part of its start, faster (measured on linux-x64).
  <!-- 2026-12-04 (G), the .5 release docs seat: the draft's figures ("about twice as slow", "about 29% fewer symbol
       names and a 13% smaller image", "about 25% lower", "about 0.3 s less") moved into this comment, by the
       dispatch's rule of no exact figures in durable docs; the measurements are the comment below. -->
  <!-- 2026-11-23 (P1). Reslicing: train 1, merge b72a8a405c (claude/r-window-inline ad1c7acf24; golib slice.cs Window
       and WindowRare), docs/phase4/DATA-pgo-window-inline.md sections 4 and 5: PerfString JIT median 588/582 ms at the
       cut against the .2 record's 606/610 and master's bimodal 1156/677; ReadyToRun 1114/1104 against .2's 1171/1199
       and master's 2294/2346 (Windows 11 x64, .NET 10.0.11). Lever E: train 1, merge 61b23a9888 (claude/i9-lever-e
       43982146a0); the draft's earlier source comment, kept: "i9 lever E, READY 2026-11-18 04:54Z at 43982146a0
       (inbox/COORD/20261118T045402Z-i9.md). The readings: the BOARD row "lever E seat" in 43982146a0 (parsedemo at
       f36b6b0d48, win-x64: names -29.18%, image -12.64%, ILC peak -24.56%). JIT timing within noise; process
       allocation about 53 KB lower per run." Start-up: train 1, merge 2506d6d48f (claude/p5-b3-a1-keys ec60592f47,
       golib 0a59f08ab1), docs/phase4/DATA-startup-method-sets-a1.md: BigAst wall -297 ms paired median, 30/30 faster
       (cloud linux/amd64, 4 vCPU, JIT). -->

### The standard library, the runtime and platforms

- **The standard library moves to Go 1.26.12.** The converted `mime`, `mime/multipart`, `net/http`, `net/http/httputil`,
  `crypto/tls`, `net`, `time` and `internal/poll` carry the fixes of Go's December 2026 security release, and media-type
  parsing lives in a new package, `internal/mediatype`, as it does in Go.
  <!-- Upstream delta go1.26.11..go1.26.12 (the hop's prediction, H3's population commit); H5's emission commit. -->
- **`crypto/tls` prefers P-384 among the classical key exchanges.** As in Go 1.26.12, a default `Config` orders the
  classical curves P-384, P-521, X25519, P-256, after the post-quantum hybrids; `GODEBUG=tlsdemote256ecc=0` restores
  X25519 and P-256 first.
  <!-- src/crypto/tls/defaults.go, go1.26.11 -> go1.26.12, defaultCurvePreferences and the tlsdemote256ecc setting;
       COORD's ruling on the hop fork's milestone: a user-visible behaviour change owes one line here. -->
- **Windows, macOS and Native AOT.** On Apple silicon the packages carry the `arm64` standard library, and
  `-platforms darwin/arm64` is a conversion target. On Windows, `syscall.NewCallback` takes callbacks of up to 16
  arguments, also under Native AOT; a system call returns a float result and passes up to 42 arguments; a program that
  handles `SIGTERM` receives it when its console closes. In a Native AOT program built with Control Flow Guard, a system
  call's target is checked as the program's own calls are ([Limitations](../Limitations.md)). A Native AOT publish leaves
  identical-method folding and native debug symbols off by default, so it publishes faster; set
  `IlcFoldIdenticalMethodBodies=true` or `NativeDebugSymbols=true` to have them back ([Tuning](../Tuning.md)).
  <!-- Train 19, merge 794356390d (D6); train 17, merge 195544727e (D2); train 20, merges 4385f03f0c
       (claude/p1-syscall-stack-block, SECURITY: CFG and the stack-block check), 23be375b13, 9a55ccbd4f, 3d7aa8fbf1
       (claude/i9-aot-fold-default); train 22, merges 787d62cafa (claude/i9-ctrl-close-grace) and d093136bab
       (claude/i9-aot-nopdb-default). -->
- **The project's test programs now also run on Linux on ARM.** Each converted program's output is compared with the
  same program run by Go, and on linux/arm64 all of them match.
  <!-- Train 39, merge 40847a0541 (row 161): the behavioral stages run on linux-arm64; its subject line has the first
       reading. -->
- **`GOMAXPROCS`
  follows Go's rule.** `runtime.NumCPU` is the number of CPUs the operating system lets the process run on, and the
  starting `GOMAXPROCS` is the `GOMAXPROCS` environment variable or Go's default for that count, on every converted
  platform; neither reads .NET's `DOTNET_PROCESSOR_COUNT`. `runtime.SetDefaultGOMAXPROCS` now works. On linux, the
  default is lowered to the cgroup's CPU limit, as in Go. While the setting is not custom, it follows a change of the
  process's CPU affinity or CPU limit at run time, as Go 1.25 and later do. A converted test suite's `-parallel`
  defaults to `GOMAXPROCS`.
  <!-- P2 GOMAXPROCS seat, re-gated at d017656199 (inbox/COORD/20261119T090538Z-P2.md and the READYs after it), and
       W-gmp-e, the automatic update, at 55efd75b6e (20261119T140946Z-P2.md, 20261119T152831Z-P2.md). The record:
       docs/ConversionStrategies-Reference/manual-conversions.md, the GOMAXPROCS and SetDefaultGOMAXPROCS rows
       (535af1736e, 68e89965ad, ca516221a1). Measured on linux/amd64; the affinity arm runs in GolibTests. Known cost,
       recorded and not emulated: the update tick runs while the program is idle, where Go parks it. -->
  <!-- 2026-11-23 (P1): landed by train 1, merges ebbb1c850f (claude/p2-set-default-gomaxprocs d017656199) and
       0f96e28773 (claude/p2-gomaxprocs-update 55efd75b6e). -->
- **`sync.RWMutex` is Go's own code.** On every converted
  platform, `sync.RWMutex` is now the converted `rwmutex.go`, Go's five fields over the semaphore golib already
  provides, where it was a hand-written class around a managed monitor. A copy of a `RWMutex` is a separate lock, as
  in Go, and `reflect` sees its fields. golib's semaphore now drops the state of a word nothing is waiting on, so a
  lock that once blocked no longer keeps its owner alive, and a waiter that asks to queue first (Go's `lifo`) is
  queued first.
  <!-- P2 RWMutex, re-READY 2026-11-19 19:07Z at 7df4159494 (inbox/COORD/20261119T190738Z-P2.md; P3's read
       20261119T195639Z-P3.md). The record: docs/ConversionStrategies-Reference/manual-conversions.md, "sync.RWMutex
       is Go's own code, and an empty semaphore bucket is retired" (dd2a8479cb); lifo 7df4159494. Rows re-read on
       linux: sync, internal/sync and runtime. golib's API only gained an overload (ApiCompat 0). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge bfdb234ea5 (claude/p2-rwmutex-go-layout 7df4159494). -->
- **`sync.Pool` and `atomic.CompareAndSwapPointer` behave as Go's.** A
  `sync.Pool` ages its caches at every garbage collection, as Go's runtime does.
  `atomic.CompareAndSwapPointer` compares the pointers' addresses: an old value that names the stored address through
  another `unsafe.Pointer` swaps, where it reported `true` and swapped nothing, and a nil address panics as in Go.
  <!-- 2026-11-23 (P1): train 2, merges cfab663076 (claude/p5-pool-cleanup-per-gc 4e855b3716: efa75d1c8c "age
       sync.Pool at every collection, as Go's clearpools does") and bf262dff62 (claude/c1-atomic-casp-address
       aad61a927c: 8c80148c92 and 23528457b0; GolibTests AtomicCompareAndSwapPointerAddressTests). -->
- **`go2cs -cgo` follows Go 1.26.12's checks on `#cgo` linker flags.** `CGO_LDFLAGS_ALLOW` also admits a linker input,
  search directory or `-Wl,--just-symbols` file it matches, and embedded LLVM bitcode sections in an object file are no
  longer refused, as in `go build`.
  <!-- src/go2cs/cgoFlagSecurity.go, the port of src/cmd/go/internal/work/security.go at go1.26.12 (b36498573c). -->
- **A converted program runs on a newer .NET when .NET 10 is missing.** A
  converted executable, Windows GUI program or test host that references the `go.*` packages rolls forward to the
  newest installed .NET when no .NET 10 runtime is present, and a go2cs clone builds with a newer .NET SDK. The
  packages are validated on .NET 10; set `RollForward` to `Disable` or `LatestMinor` in your project to require it.
  A `RollForward` the project sets, or a `runtimeconfig.template.json`, takes precedence.
  <!-- 2026-11-23 (P1): train 1, merge 69feb33d6b (claude/i9-rollforward-major 9b672cc964: Exe, WinExe and the test
       host; a project's own value and a runtimeconfig template win), and merge d0659896d7 (claude/i9-sdk11-latestmajor
       6e65454fec: global.json rollForward latestMajor, floor 10.0.400). The text: docs/README.md Requirements. -->
- **An experimental M:N scheduler, off by default.** go2cs can run goroutines on a small pool of threads, as Go does,
  instead of one operating-system thread each. The technique is **async twins**: a second copy of each function that
  waits by giving its thread back to the scheduler. It is opt-in: a program gets it only when its projects are built
  with twins, through the `GoTwinsFor` property that go.lib's build files read, so it works for a program converted
  anywhere, and it runs with `GO2CS_MN=1`. The `go.*` packages are built with their twins; a program that does not opt
  in never calls them and runs each goroutine on its own thread, as before, but a Native AOT publish of it compiles
  them all the same ([Known issues](../KnownIssues.md)). The diagnostics `GO2CS0014`, `GO2CS0015`, `GO2CS0017`,
  `GO2CS0018`, `GO2CS0019`, `GO2CS0020` and `GO2CS0021` come only from a build with twins
  ([Async twins](../AsyncTwins.md),
  [Known issues](../KnownIssues.md#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them)).
  <!-- 2026-11-24 (P4, row 18): "async twins" named and docs/AsyncTwins.md linked (COORD 2026-11-21 15:49Z, step 0).
       GO2CS0019 added: it landed with row 7's N1 (train 9, 66125bc06d; 2026-12-04 (G): the draft named the train's
       union fix b2c9435159) and is reported only in a build with twins
       (DiagnosticCodes.md row 0019 at cb6def82a2). -->
  <!-- 2026-12-04 (G): "which works only inside a go2cs repository clone" corrected: train 15, merge 22884b0d6e
       (claude/r-twin-optin 01c276263e), ships the opt-in in go.lib's buildTransitive go.lib.twins.targets; KnownIssues.md
       says so ("These properties are read by go.lib's build files, so they work for any converted program"). -->
  <!-- 2026-11-29 (G, row 17): the sentence on the packages, rewritten for the twinned form the owner ruled on
       2026-11-27 (GoStdlibTwins defaults to true, src/core/Directory.Build.props; repoguard TestStdlibTwinsDefaultOn).
       The size it costs is P4's KnownIssues entry native-aot-async-twins-size (HOLD-R17), seated in the same train:
       link that anchor once both are on master. -->
  <!-- 2026-11-23 (P1): the M:N rows, by first-parent merge: train 3 1c9c6a224e (claude/g-mn-proto-b1 1cfee4a63e, the
       scheduler, the twin generator, GO2CS0014/0015/0017/0018) and da3273f975 (claude/h-mn-origin-table 1fc98cd07c);
       train 4 467912f059 (g-mn-row6-parkstep), 817c346d85 (g-mn-gosched-park); train 5 13c748a241
       (g-mn-row7-lock-sleep), 2b46f750ce (c1-mn-polish: the "experimental" prefix and the KnownIssues section),
       f9ba32f48b (g-mn-fv-fields, GO2CS0020), f82c70ab45 (g-mn-convoy); train 6 46702b196c (g-mn-twins-p1, GO2CS0021)
       and f0f44ca4eb (g-mn-twins-p45, GoStdlibTwins default off); train 7 e280cae69d (g-mn-refblock, the Go-order
       note). The text: KnownIssues.md "Goroutines on a shared pool of threads (M:N) are experimental". GO2CS0016 is
       not listed here: it is the GoFrame rule, reported in every build (Upgrading, above). -->
- **A conversion keeps its Go build cache apart from yours.** The `go build` runs that read the Go compiler's escape
  decisions for each converted package now use their own cache, `go2cs/probe-cache` under the user cache directory, or
  the directory named by `-probe-cache` or `GO2CS_PROBE_CACHE`, not your `GOCACHE`. The cache is reused across
  conversions and is safe to delete
  ([Known issues](../KnownIssues.md#a-conversion-keeps-a-go-build-cache-of-its-own)).
  <!-- 2026-11-23 (P1): train 1, merge dcfc9c99a1 (claude/p4-probe-cache 7f14c1bb4d; board hh, COORD 2026-11-20
       09:41Z). The text: CommandLine.md's `-probe-cache` row and the KnownIssues.md entry. -->
- **The stack-append buffer is emitted only where it
  is needed: `-stdlib` and `-tests`.** Go 1.25 and later give the first `append` to a slice that does not escape a
  32-byte buffer, which only `cap()` can observe. go2cs 1.26.11.1 reproduced it in every conversion, at the cost of a
  `go build -gcflags=-m` per package and target. The new option `-stack-append=on|off|auto` controls it; the default,
  `auto`, keeps it on for `-stdlib` and `-tests`, whose converted tests compare against Go's own, and turns it off for
  a plain or `-recurse` conversion, which then runs none of those builds and creates no probe cache. With it off,
  `cap()` after such an `append` can read lower than Go's; pass `-stack-append=on` to reproduce Go's
  ([Known issues](../KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go)).
  <!-- 2026-11-24 (P5, train 12): P3's review of 57f318f4b0, finding 3 (COORD 19:52Z). The owner's ruling: COORD
       2026-11-24 17:50Z, option 2 of P5's scout. The text: CommandLine.md's -stack-append entry and the KnownIssues
       entry. -->
- **Socket options of `golang.org/x/net` work on Linux and macOS.** `SetTTL`, `SetMulticastInterface`,
  `SetControlMessage` and the other options of its `ipv4` and `ipv6` packages stopped the program with a
  `NotImplementedException`.
  <!-- src/go2cs/visitFuncDecl.go linknameForwardBridges, syscall.getsockopt and syscall.setsockopt; behavioral test
       SocketOptionLinknamePull. -->
- **System calls that take a message header or a list of buffers work on Linux.** `unix.Sendmsg`, `unix.Readv` and
  `unix.Writev` from `golang.org/x/sys`, and `WriteTo` and `ReadBatch` on the packet connections of
  `golang.org/x/net`, panicked, and so did an HTTP/3 server over `quic-go`. `unix.Recvmsg` and `ReadFrom` receive now,
  and then panic on the sender's address
  ([Known issues](../KnownIssues.md#on-linux-reading-a-socket-address-through-golang-org-x-sys-panics) has what to
  use). The standard library's own network calls were not affected.
  <!-- golib NativeStructMarshal: the linux keystone takes the deep form when an argument has a pointer field.
       GolibTests NativeStructMarshalTests, one arm on the real kernel. Found by the top 25 modules' own tests
       (gin's TestRunQUIC, x/net), 2026-12-22. -->
- **A panic with a message that starts with `go2cs:` can be recovered.** That is how the runtime libraries refuse an
  operation they cannot do. A deferred `recover` did not catch it, so the program ended.
  <!-- Train 39, merges 0e25cbb8b2 (row 210) and 63cffbafbf (row 221); row RecoverHostRefusal. -->
- **`runtime.Version()` names the Go release of the converted library**, `go1.26.12`. It was an empty string, and so was
  `GoVersion` in `debug.ReadBuildInfo()`.
  <!-- Train 39, merge f3a689ab09 (row 351, claude/p1-bbolt-cures 9beae9d763). The published 1.26.11.1 prints "" (probe
       rtver, linux, 2026-12-23). -->
- **`testing.Testing()` is false in a program that is not a test**, as in Go. A program that imports `testing` was always told that it runs
  a test, and some libraries behave differently then. `testing.Init`, `testing.Coverage` and the other missing names of the package
  are there too.
  <!-- Train 39, d2827d0530 (row 496, claude/p1-eve-testing-in-a-program e3bc674715, P1); row TestingInProgram. Silent, in 1.26.11.1 as well. -->

## Converting and testing modules

- **Many well-known libraries run with no change to the converted C#.** For each of these a Go program was converted with
  `-recurse`, built, and compared with the same program under Go; it printed the same. That is a check of the program, not of the
  library's own tests; for those see [Validated modules](../ValidatedModules.md).
  - *Web and network:* `chi`, `echo`, `fiber`, `gin`, `gorilla/mux`, `gorilla/sessions`, `gorilla/websocket`, `rs/cors`, `resty`,
    `golang-jwt/jwt`, `jwx`, `golang.org/x/oauth2`, `nats.go`, `watermill`, `go-redis`, `google/go-github`, `slack-go`, `aws-sdk-go-v2`
    (S3), `colly`, `graphql-go`, `casbin`.
  - *Data:* `gorm`, `ent`, `pgx`, `lib/pq`, `go-sql-driver/mysql`, `squirrel`, `sqlx`, `go-sqlmock`, `bbolt`, `buntdb` (not its spatial
    index), `ristretto`, `tidwall/btree`, `modernc.org/sqlite`, `mattn/go-sqlite3`, etcd's server.
  - *Command lines and configuration:* `cobra`, `pflag`, `urfave/cli` (v2 and v3), `kong`, `viper`, `validator`, `mapstructure`,
    `BurntSushi/toml`, `go-toml`, `yaml.v2`, `yaml.v3`, `goccy/go-yaml`, `ini.v1`, `hashicorp/hcl`, `go-cty`, `godotenv`, `sprig`,
    `afero`, `bubbletea` with `bubbles` and `glamour`, `lipgloss`, `tablewriter`, `fatih/color`.
  - *Interpreters and parsers:* `mvdan/sh`, `go.starlark.net`, `tengo`, `gopher-lua`, `goja`, `wazero`, `expr-lang/expr`, `cel-go`,
    `participle`, ANTLR's Go runtime, `goldmark`, `chroma`, `goquery`, `htmlquery`, `bluemonday`, `minify`, `gjson`, `sjson`,
    `fastjson`, `buger/jsonparser`, `msgpack`, `ugorji/go/codec`, `gojq`, `kin-openapi`, `santhosh-tekuri/jsonschema`.
  - *Files, images and numbers:* `excelize`, `fpdf`, `imaging`, `fogleman/gg`, `golang.org/x/image`, `go-qrcode`, `klauspost/compress`,
    `brotli`, `lz4`, `xz`, `snappy`, `go-git`, `gonum`, `shopspring/decimal`.
  - *Logging and tools:* `zap`, `zerolog`, `go-hclog`, `lumberjack`, OpenTelemetry's SDK, `prometheus/client_golang`, `pkg/errors`,
    `google/uuid`, `samber/lo`, `go-cmp`, `golang-lru`, `go-cache`, `ttlcache`, `robfig/cron`, `gocron`, `clockwork`,
    `cenkalti/backoff`, `ants`, `gofrs/flock`, `gopsutil`, `pquerna/otp`, `go-humanize`, `golang/mock`, `moq`, `uber-go/fx`,
    `uber-go/dig`, `go-i18n`, `golang.org/x/text`, `golang.org/x/time`.

  Programs that still need something are on [Known issues](../KnownIssues.md).
  <!-- 2026-12-23 and 24, by lane, module version and state of this release: C5 (chi v5.5.0, echo v4.16.6, mux v1.8.1, jwt v5.4.0, nats.go
       v1.56.0, 2026-12-24 17:00Z its second ten from the same packages: colly to jsonschema; pgx v5.13.0, goquery v1.14.0, go-github v89, S3 v1.119.3 and the image, file and utility group), P5 (gin v1.12.0, gorm
       v1.31.2, cobra, zap v1.28.0, lib/pq v1.12.3, goja, OpenTelemetry), COORD on the packages of run 51582481836 (sh v3.15.0,
       starlark, tengo v2.17.0, goldmark v1.8.8, chroma v2.27.0, participle v2.1.4, kong v1.17.0, viper v1.21.0, validator v10.30.6,
       mapstructure v2.6.0, hcl v2.26.0, go-cty v1.20.1, squirrel v1.5.4), R (antlr v4.13.0, cel-go v0.31.0, ent v0.14.6), P6 (cli
       v3.16.2, gojq), P1 (bbolt v1.5.1, zerolog v1.35.1, go-hclog v1.6.3), C2 (fiber v2.52.16, gopher-lua v1.1.2, mock v1.6.0,
       mysql), C3 (lo v1.53.0), P4 (both SQLite projects). The list by line: COORD's proof/libs-run.md, 16:19Z.
       22:48Z: the names from the same record that the list did not have: C5 (oauth2, jwx, slack-go, watermill, gocron, clockwork, ttlcache,
       otp, gopsutil, go-qrcode, ini.v1, ants, brotli, lz4, xz, snappy, client_golang), C2 (cors, pflag, go-humanize, lumberjack, x/time as rows
       of nugetgo; moq v0.5.3), P1 (backoff v5.0.3, etcd's server v3.7.5), P2 (flock v0.13.0), P5 (sessions, wazero, minify, msgpack, fastjson,
       jsonparser, btree, codec v1.3.2, go-toml v2, goccy/go-yaml, yaml.v2), C1 (dig v1.19.0). -->
- **Modules whose tests use testify convert and match Go.** github.com/stretchr/objx (v0.5.2
  and v0.5.3), whose tests use testify, go.yaml.in/yaml/v3 v3.0.5 and github.com/pmezard/go-difflib v1.0.0 are
  validated: each converted test suite matches Go's results (on linux/amd64), and objx's runs convert the testify
  packages its tests import, with testify's own dependencies. See [Validated modules](../ValidatedModules.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (claude/c2-stack-union 2de868d53e, carrying C2's stack 9a6c4e1019):
       the banks 519ffacf51 (go-difflib, 14 matched, vet disclosed), 00fe5194b8 (objx v0.5.2, 255 matched),
       67d79b0b1f (objx v0.5.3), 9a6c4e1019 (yaml v3 v3.0.5, 704 matched). The text: ValidatedModules.md. -->
- **A converted test assembly is compiled without optimization**, so a line that test code reads (`t.Logf`, testify's
  failure locations) matches Go, while the package under test stays optimized. Set `-p:GoTestOptimize=true` to build
  it optimized, for a benchmark run. Optimized code elsewhere can still report an earlier line
  ([Known issues](../KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4, carrying claude/c2-m2-test-switch d881e25220 (golib de46ae4938 "a
       converted test assembly is compiled without optimization"; docs de97f0e231 and dc6af56c5c). -->
- **`-tests` on a module.** A module-cache release is converted and tested from a
  copy, so a run leaves the module cache unchanged, and a release that ships no `go.mod` converts. `-tests -recurse`
  finds what a test file imports under the run's build tags. `-test-oracle-vet-off` runs Go's side without vet, for a
  package whose own `go test` fails at vet before any test runs, and states each vet finding; it is refused for a
  package vet passes. `-module-version` names the version of a module copy, and the run, its record and its proof
  page say the version is claimed. See [Command line](../CommandLine.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (C2's stack: 85efd7b257 "every module-cache release converts and
       tests from a copy", 601dc1d111 (cache byte-unchanged), 7a624b68af (go.mod-less release), a39148c5ae (the test
       closure with the run's tags), 3f94b4818a and f3fa1f7362 (-test-oracle-vet-off)); train 1, merge 1397c07b06
       (claude/c1-mint-module-evidence 292da5d1e8, -module-version). The text: CommandLine.md's rows. -->
- **A converted test project references what its extension-method
  calls need.** A test that calls a method which C# resolves among same-named extension methods needs every
  assembly those candidates' signatures name; a `-tests` project now references them, where a module's converted
  tests could fail to compile for a missing reference. modernc.org/sqlite's tests are the case: they now reach
  `math/big` and `database/sql/driver`. Standard-library test projects gain at most a reference or two (measured on
  windows/amd64, linux/amd64 and darwin/amd64).
  <!-- C1 CLASS A, re-READY 2026-11-20 07:37Z (inbox/COORD/20261120T073727Z-C1.md), claude/c1-test-refs-ext
       a750c69c8c; the census and the ruling: 20261117T145045Z-C1.md onward. The footprint: windows adds
       internal/reflectlite+iter and internal/syscall/windows/registry+io/fs, linux and darwin internal/reflectlite+iter
       (docs/phase4/data/test-refs-ext/footprint-1120/). The sqlite reading is linux/amd64 from the module probe;
       the full sqlite conversion with this seat is P5's rerun, not measured by C1. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 19fd193789 (claude/c1-test-refs-ext a750c69c8c). -->
- **A module's converted tests build in two more cases.** The tests of a `package main` now reach the
  program's unexported types: the test project took the program's full import path as its name, while the program
  is named after the path's last element, as `go build` names it, and grants access only to that name's test
  project. And a test of another package that reads an array that package holds inline
  (golang.org/x/sys/windows's `GUID.Data4`) now compiles: the test copies, compares and slices the array as the
  package holds it, and its project references the assembly that holds such arrays. An array literal compared with
  such an array, with `==`, with `!=` or as a case of a `switch` on it, compiles too; a comparison with
  any other array value still does not
  ([Known issues](../KnownIssues.md#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile)).
  No standard-library test project changes.
  <!-- 2026-12-15 (P1): claude/p1-xsys-test-classes off 2fee9c02ae. The atlas test arm's x/sys v0.47.0 classes:
       unix/internal/mkmerge CS0122 x1 (package_test_info.cs, main_package.codeSet) and windows CS0012 x5 (array8<>
       in go.arrays) + CS1061 x2 (GUID.ΔClone; behind them CS1503 x4 + CS0019 x1, the external variant reading no
       foreign inline record, and then CS0019 x1, `guid.Data4 == [8]byte{}`, a literal compared with an inline
       array). Guards: TestProgramTestAssemblyFollowsTheExecutableName (assemblyIdentity_test.go),
       TestTestProjectReferencesTheInlineArrayFamily, TestExternalTestCopiesAForeignInlineStructWhole and
       TestForeignInlineArrayComparesWithALiteral (moduleTestsDriver_test.go), each red at its base; the last one and the
       InlineArrayFields row also hold a switch on an inline array with literal cases (P3 SF1). -->
- **Test comparison: the Go side builds a module that reaches
  `math/big` through a linkname.** The `go test` run that a converted test suite is compared against now drops the
  `math_big_pure_go` tag everywhere except on `math/big`'s own row, so a module that pulls `math/big` by linkname
  links. A module's proof page now records the build tags of that Go run. Measured on windows/amd64, linux/amd64 and
  darwin/amd64: `math/big` is the only standard-library row whose files change.
  <!-- C1 CLASS D, merged with master at 2a7225ce67 (inbox/COORD/20261120T072952Z-C1.md, 20261120T073802Z-C1.md);
       the fix 366fca939d, the tags on proof pages 8d9104967f, the go list reading ae9a2a8e55
       (docs/phase4/data/oracle-tags-1120/). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 30a590a94f (claude/c1-oracle-tags 3443259102). -->
- **A module that imports golang.org/x/crypto or golang.org/x/net converts the same way every
  run.** The standard library carries its own copies of a few of those packages (`cryptobyte`,
  `chacha20poly1305`, `idna` among them) under the same import paths. A `-recurse` conversion could take the
  module's package for the standard library's copy in some runs and not others, and then its build failed with
  CS0234. A module's own package now always wins, so the converted tree is the same from run to run.
  <!-- 2026-12-06 (G): claude/g-vendored-x-race off 961eca583c. Root: captureImportDirs keyed importPackageDirs by the
       import path as written, first writer winning over a Go-map walk; std's crypto/x509, crypto/tls and net/http
       import the vendored copies by the module's spelling. Reconverting 10 times each at the base, a GOPATH-shaped
       reference appeared in 7 (x/crypto/ssh), 8 (labstack/echo v4.15.4) and 9 (quic-go) runs; with the fix 0 of 10
       each, and two echo conversions byte-identical (242 files). Guard: TestModuleTwinOfVendoredPathWinsEveryWalk
       (55-58 of 400 walks lost at the base). Atlas root "vendored-x-binding-in-module" (C2, Task 61). -->

## The go2cs tool

- **A `-recurse=nuget` conversion no longer reads an older local go2cs root.** Such a
  conversion reads standard-library names only from the metadata built into go2cs, and says once when it finds a local
  go2cs standard library that it does not read. With go2cs 1.26.11.1 and earlier, it read `~/go2cs` (or `GO2CSPATH`,
  or `-go2cspath`) ahead of that metadata and could emit names the published packages lack
  ([Known issues](../KnownIssues.md)).
  <!-- The entry: batch 319 (2d6cf69fd6, P4 a0d69468d4), measured on windows-amd64 and linux-x64. The fix is i9's .5
       seat, not cut when this draft was started (COORD 2026-11-20 08:02Z): replace this mark with its branch and tip
       when it is READY, and check the wording against its READY post. -->
  <!-- 2026-11-23 (P1): the mark was "[QUEUED i9, not cut yet]"; the fix landed by train 1, merge 6379495c3b
       (claude/i9-nuget-metadata-precedence 188e9db532; the converter 954b184a3d). Its wording read from KnownIssues.md
       "A `-recurse=nuget` conversion reads an older local go2cs root" (725bfc923c, "Fixed in the next go2cs
       release"). The first draft's text, replaced: "The known issue added after 1.26.11.1, where such a conversion
       read `~/go2cs` (or `GO2CSPATH`, or `-go2cspath`) ahead of the metadata embedded in go2cs and emitted names the
       published packages lack, is fixed, and its entry leaves [Known issues](../KnownIssues.md)." -->
- **Each published go2cs binary names its commit.** `go2cs -version` of a
  release archive reports the commit it was built from, unmodified; some 1.26.11.1 archives (linux-x64, osx-arm64)
  reported `vcs.modified=true`.
  <!-- 2026-11-23 (P1): batch 321, merge 01693f142c (claude/p4-release-vcs-clean 02bc5861f9: "the published 1.26.11.1
       linux-x64 and osx-arm64 archives" read modified=true; win-x64 false); batch 323, merge 47ce71a520
       (claude/p4-release-record-first 20c4b956e2: the tool packed from the clean record commit). -->
- **The "converted by go2cs" badge shows on nuget.org.** The badge a converted module's
  README carries is now served from cdn.jsdelivr.net, a host nuget.org shows images from
  ([Converting a module](../ConvertingAModule.md)).
  <!-- 2026-11-23 (P1): train 1, merge cfec06486f (claude/p2-nugetgo-tools-12611 ffaebde09e; readmeValidationBadge.go
       go2csBadge). -->
- **`go2cs -help` lists the ten options a first conversion
  needs.** `go2cs -help all` lists every option, sorted into common, advanced and experimental, and
  `go2cs -help <option>` explains one, for example `go2cs -help tests`. Help prints to standard output and exits 0. A
  mistyped option names the nearest ones (`there is no option -test-actoin. Did you mean -test-action?`) instead of
  printing every option. [Command line](../CommandLine.md) is written from the same table: its common options link to
  an option reference that explains every option.
  <!-- 2026-11-24 (P4): the owner's CLI-help item, train 12; rulings: -stdlib and -cgo are common, the reference
       covers all options sorted common, advanced, experimental. -->

- **A Native AOT publish in a `-recurse=nuget` program's folder no longer stops on its libraries.** With current
  .NET 10 SDKs, `dotnet publish -r <rid> -p:PublishAot=true` run in the program's folder, where `go2cs -recurse=nuget`
  writes a solution, built each converted library without the runtime identifier and then stopped on it
  (`The ResolvedILCompilerPack ItemGroup is required`), although the program itself was published. The output root's
  build file now keeps `PublishAot` off for a converted library, as it already kept the library from being published
  on its own ([Tuning](../Tuning.md#choosing-a-deployment)).
  <!-- 2026-12-04 (COORD): found by the release-day linux-x64 Native AOT publish of the README walkthrough (hosted
       run 47293573564, SDK 10.0.404, ILCompiler 10.0.15); reproduced on win-x64 with a plain exe + library solution
       and no go2cs. claude/coord-dot5-aot-lib-publish; train 26.
       2026-12-04 (G's read): it reproduces on SDK 10.0.400 with ILCompiler 10.0.11 too, so the visible text names no
       SDK release; and only -recurse=nuget writes the per-project .slnx (generatePerProjectSolutions), so a
       local-reference output's in-folder publish builds the .csproj and never met it. First text, replaced: "A Native
       AOT publish in a `-recurse` program's own folder no longer stops on its libraries. With .NET SDK 10.0.404, ...
       where `go2cs -recurse` writes a solution, ..." -->
- **`go2cs -stdlib` exits 1 when a package fails to convert.** A package that failed for a reason other than
  `-convert-timeout` was named in the log and listed in `failed_packages.txt`, but the run still exited 0. A failed
  package keeps what its output root already held, so a run into a folder that held an earlier conversion read as no change for
  it, and a run over every `-platforms` target merged a target that had failed a package into the output, placing
  that package from the targets that converted it as though the failing target did not build it. Every other package
  still converts, and the run then exits 1; a run over every `-platforms` target refuses to merge a target that
  failed a package, and `-platform-census` writes its manifest and then exits 1
  ([Command line](../CommandLine.md#option-stdlib)). A converted file that cannot be written, on a full disk or over
  a read-only file, now fails its package in every kind of conversion; the error was only printed, and the package
  counted as converted. So does a project file, `package_init.cs`, `package_info.cs`, `.editorconfig` or earlier
  output file that the conversion cannot read back or write: `.editorconfig` was only a warning, and the others ended
  the whole run, before the list of failed packages.
  <!-- 2026-12-10 (R): the last sentence is STDLIB-WRITE-ERROR-FAILS-PACKAGE, claude/r-stdlib-write-error, COORD
       ruling 20261210T143754Z: conversionDriver.go only logged a failed writeOutputFile. Red at 62b6f66048 with
       TestUnwritableSourceFailsThePackage (a read-only output file holding other text). -->
  <!-- 2026-12-10 (R): the sentence after it is STDLIB-WRITE-ERROR-2, claude/r-stdlib-write-error-2, COORD ruling
       20261210T171139Z: writePackageInfoFile's read and write failures were log.Fatal (packageInfoWriter.go) and
       updateWarningEntries' failure a showWarning, on both the production and the -tests path. Red at 604a3c3066
       with TestUnwritablePackageMetadataFailsThePackage. -->
  <!-- 2026-12-11 (R): STDLIB-WRITE-ERROR-3, claude/r-stdlib-write-error-3, COORD ruling 20261211T093828Z on P3's
       SHOULD-FIX 1: "a converted file that cannot be written" also covers the project file (both conversion paths),
       package_init.cs and an output file the hand-own marker check cannot read, each log.Fatal until then. Red at
       e03ca79b7c with four rows of TestUnwritablePackageMetadataFailsThePackage. The package's first write (its
       directory and go2cs.ico, prepareProjectFiles) followed on P3's SHOULD-FIX 1 on 3ece0feaac; red there with a fifth
       row, "go2cs.ico a directory". -->
  <!-- 2026-12-10 (R): claude/r-stdlib-failed-exit, COORD ruling 20261210T115152Z. Found by P4: a two-seeded A/B read
       differ=0 on a full disk while 294 of 366 packages had emitted. Measured with a plain-error failure forced in a
       scratch seed (sync's hand-own no longer declaring a registered primary): the converter before the fix exited 0
       on the single-target run, on a two-target -platform-census and on a five-target emission, which merged; after
       it, all three exit 1, the census still writes its manifest, and the emission refuses before the merge. The
       merge placing a package that failed on SOME targets as not built there is read from convertedPackages
       (platformEmit.go), not measured: a package that failed on EVERY target merged as unchanged. -->
- **`go2cs -tests -recurse` names every package it could not convert.** A package without tests, or from another
  module, that failed to convert or lost a file to a converter defect was never named: a tested package importing it
  failed to build with an error that pointed elsewhere, and with no tested importer the run exited 0. A lost file was
  also reported against the first tested package, whether or not it was that package's. Now each such package is
  named with its reason, so is each tested package whose tests import one, which gets no test project, and the run
  exits 1 ([Command line](../CommandLine.md#option-recurse)). A lost `.cs.auto` file, a copy written for review only, also fails the run, but
  its package's tests still run, since every file that compiles was written.
  <!-- 2026-12-11 (R): R-RECURSE-TESTCLOSURE-FAILED-EXIT, claude/r-recurse-testclosure, COORD ruling
       20261210T215738Z on P6's measurement 20261210T213056Z (arms A1-A6 at master 85f14bbaf4). Red at e03ca79b7c
       with TestTestsRecurseNamesAPackageThatFailedInPhaseA and TestTestsRecurseAttributesAFileDroppedInPhaseA. -->
  <!-- 2026-12-11 (R): the review-sibling sentence is P3's NIT 3 on 5b8833ba40, ruled OUT of the skip by COORD
       20261211T111418Z; red at 5b8833ba40 with TestTestsRecurseAttributesAFileDroppedInPhaseA/hand-owned_file's_review_sibling. -->
- **Converting the same source twice writes the same records.** A value type that implements a chain of embedded
  interfaces sometimes kept one redundant `GoImplement` record in `package_info.cs`, so two conversions of one package
  could differ. The records now depend on the source alone.
  <!-- src/go2cs/packageInfoWriter.go, the interface-inheritance prune now intersects against the implementation sets as
       they stood before it. Rooted from P3's read of ADAPTER-NAME-ROOTS (3/30 and 5/30 fresh conversions); pinned by
       TestInterfaceInheritancePruneIsDeterministic, red at d9b1b9f4d5 in 3 of 3 readings (7, 3, 8 of 40). -->
- **A long conversion run no longer keeps every converted package in memory.** Three caches were never emptied between
  packages, so a `-stdlib` run, or any run over many packages, held each package's type information until it ended.
  <!-- claude/p1-leak-gotest-heap; docs/phase4/BOARD-next-validation-candidates.md, 2026-12-11 (P1). -->
- **A damaged entry in the Go build cache no longer goes unnoticed.** When such an entry made `go build` replay no
  compiler output, the stack-append buffers of that package were left out without a message. go2cs now builds the
  package again, which repairs the entry, and prints a warning that names the cache.
  <!-- P4 seat PROBE-CACHE-SILENT-DROP (COORD 20261211T160413Z), branch claude/p4-probe-cache-silent-drop on master
       85f14bbaf4; red pin TestStackAppendHarvestRecoversADroppedReplay. Found by H's TESTS-CNR twin. -->

<!-- Dropped 2026-12-24 (C2): three entries whose fault no published release had. The published 1.26.11.1 gives Go's answer (one program for each,
     on linux-x64; row 520's with a map): the update of a map element keyed by string(b) (row 475, a0b7fd18d3), a type over a defined container of arrays in reflect
     (row 520, dfce1a75fd; guard UnknownArrayLengthNameTests.cs, P2-DIMS-FOLLOWON 3b and E2, ReflectNilSliceDims, NilContainerBoxTests.cs) and
     `var v E = a` in generic code (row 526, a6a3e1af1e; row GenericArrayTypeArgZero). -->

## Known issues

- **Newly described: a struct that reaches itself through a generic type of its own package is refused.** Go
  allows a struct cycle through a slice or map, but .NET cannot load the C# such a cycle becomes as plain structs, and
  the converted package used to fail with a bare `TypeLoadException` before `main`. When the cycle closes through a
  field of a named, non-generic struct (protobuf's `internal/filedesc` descriptors, `k8s.io/kube-openapi`'s
  `spec.Schema`), go2cs now stores that field in a form .NET loads and the package converts. So does a cycle through a
  named slice or channel type (`type Node struct{ kids Nodes }` with `type Nodes []Node`), a field of a generic or
  unnamed struct, or a named array. When it closes through a generic type of the package's own (`B` holding a
  `Wrap[A]`), the conversion stops with error `GO2CS2021`, naming the cycle and the field that closes it
  ([Known issues](../KnownIssues.md#struct-load-cycle-refused)).
  <!-- 2026-12-06 (G): claude/g-clr-struct-cycle-diagnose (O1, the diagnostic) and claude/g-clr-struct-twin-fields
       (O2a, field twins), the W9 seats the owner ruled; 2026-12-07 claude/g-clr-named-wrapper-twin (O2b, named-wrapper
       twins, generic and anonymous owners, the named-array admit). -->

  <!-- 2026-12-18 (P5, the KnownIssues #43 docs seat, COORD dispatch 20261218T051105Z item 4b): a bullet "Newly
       described: under Native AOT, code that often converts a function to a Go-defined func type is markedly slower"
       is removed, because this release carries the fix (8af9691a5a, a nil-safe delegate copy with no reflection, on
       master since 12-04). The slow form is in 1.26.11.1 and earlier, and its Known issues entry moved under Issues in
       older versions (P3's VERDICT 20261218T070227Z). -->
- **Newly described: the standard library's async twins make a Native AOT executable larger.** The `go.*` packages
  carry their twins from this release, and a Native AOT publish compiles them whether or not the program opts in
  ([Known issues](../KnownIssues.md#native-aot-async-twins-size)).
  <!-- 2026-12-04 (G): train 22, merges 05bf73402a (claude/g-row17-stdlib-twins-flip) and 74eab69512
       (claude/p4-twin-aot-size-disclosure). -->
- **Fixed: under Native AOT, a type assertion to `error` that the method set decides answers as Go's does.** With the
  go.* 1.26.11.1 packages, a Native AOT executable could answer `ok == false` for `p.(error)` on a value whose method
  set has `Error() string`. golib's `error` now declares a run-time shell that holds any value, so Native AOT has code
  for it
  ([Known issues](../KnownIssues.md#under-native-aot-a-type-assertion-to-error-that-the-method-set-decides-can-answer-false)).
  <!-- 2026-11-23 (P1): train 3, merge a9ee17b1eb (claude/p2-aot-structural-hit 24fcc0026b: golib 05728981b3,
       KnownIssues 782e563b50 "reads fixed in the next release"), re-seated at 82110652f9 and 42d78181d4. Measured on
       linux-x64 (KnownIssues.md source comment). -->
- **Fixed: under Native AOT, decoding a map whose values are structs works as in Go.** With the go.* 1.26.11.1
  packages, a Native AOT executable that decoded JSON or gob into a map whose values or keys are structs, or named
  types over a number, string or slice, exited with code 2. Every converted struct, and every named type emitted as a
  C# struct, now carries its own operations for reflection, so Native AOT has the code `reflect.New` needs for it
  ([Known issues](../KnownIssues.md#with-the-go-126111-packages-or-earlier-under-native-aot-decoding-a-map-whose-values-are-structs-can-exit-2)).
  <!-- 2026-12-09 (P6): claude/p6-aot-typeops, COORD's .5 showstopper dispatch 20261209T124004Z. Measured on linux-x64
       with the behavioral row AotDecodeStructValues (KnownIssues.md source comment). -->
- **Newly described: in optimized code, `runtime.Caller` can report an earlier line of the calling function.** A
  program reports Go's lines in a `Debug` build, or at a large cost with the JIT settings the entry names; converted
  tests are not affected
  ([Known issues](../KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (dc6af56c5c), measured on linux-x64. -->
- **Fixed: under Native AOT, `reflect.DeepEqual` over a slice of a basic type answers as Go's does**, where the go.*
  1.26.11.1 packages and earlier exit with status 2
  ([Known issues](../KnownIssues.md#under-native-aot-reflectdeepequal-over-a-slice-of-a-basic-type-exits-with-status-2)).
  <!-- Seat P5-AOT-DEEPEQUAL (COORD 20261209T094101Z), branch claude/p5-aot-deepequal; the Known issues entry carries the
       measurement. The fix ships in 1.26.12.1, the release this held section announces (COORD 20261209T134736Z). -->
- **Fixed: under Native AOT, a slice of `complex128` works**, where the go.* 1.26.11.1 packages and earlier exit with
  status 2 at its first use
  ([Known issues](../KnownIssues.md#under-native-aot-a-slice-of-complex128-exits-with-status-2)).
  <!-- Seat P5-AOT-DEEPEQUAL, unmasked by the DeepEqual fix (COORD 20261209T143348Z); the Known issues entry carries
       the measurement. -->
- **Fixed: `reflect.SliceAt` works under Native AOT and over a pointer element type**, where the go.* 1.26.11.1
  packages and earlier exit with status 2 under Native AOT and refuse a pointer element type in every build
  ([Known issues](../KnownIssues.md#with-the-go-126111-packages-or-earlier-reflectsliceat-exits-with-status-2-under-native-aot)).
  <!-- Seat P5-AOT-SLICEAT (COORD 20261209T121551Z (a), 124149Z), branch claude/p5-aot-sliceat; the Known issues entry
       carries the measurement. The fix ships in 1.26.12.1, the release this held section announces. -->
- **Fixed: a function made by `reflect.MakeFunc` with two or more results works under Native AOT**, where with the
  go.* 1.26.11.1 packages and earlier it exits with status 2
  ([Known issues](../KnownIssues.md#with-the-go-126111-packages-or-earlier-reflectmakefunc-with-two-or-more-results-exits-with-status-2-under-native-aot)).
  <!-- Seat AOT-MAKEFUNC-MULTIRESULT (COORD 20261210T034119Z), branch claude/p5-aot-makefunc; the Known issues entry
       carries the measurement. The fix ships in 1.26.12.1, the release this held section announces. -->
- **Under Native AOT, `reflect.MakeFunc` panics by name for a func type that only `reflect.FuncOf` built**, where it
  exited with status 2; declaring the func type in the program avoids it
  ([Known issues](../KnownIssues.md#under-native-aot-reflectmakefunc-panics-for-a-func-type-that-only-reflectfuncof-built)).
  <!-- Seat P5-AOT-FUNCOF-UNDECLARED (COORD 20261210T083516Z), branch claude/p5-aot-funcof; the Known issues entry
       carries the measurement. -->
- **`TypeByName` of `github.com/modern-go/reflect2` finds no type.** It and `TypeByPackageName` return nil for every
  name. json-iterator, which uses reflect2 for every type, does not need them
  ([Known issues](../KnownIssues.md#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal)).
  <!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy): reworded from "stops with a named refusal on pointer fields and
       slices, and a map ends the program", which trains 34 to 39 cured. 54 cases on the T39 union; the entry has them. -->
  <!-- 2026-12-12, P5: narrowed by the T34 C45 line above. go-toml's Unmarshal, json-iterator's int and
       defined-integer fields and reflect2's UnsafeStructField.Set are cured, so the bullet names only what still
       stops (AtlasNamedRefusals at C45's tip: the pointer-field and sliceHeader lines still refuse). -->
  <!-- The mark: COORD's ruling ATLAS-NAMED-REFUSALS-KI of 2026-12-10, T33 if READY before assembly. Source: AOT reach
       batch 6 (master 85f14bbaf4), the three JIT-RED+AOT-RED cases, pinned by row AtlasNamedRefusals. The section
       heading is new in this draft; the release entry's own Known issues list is where it merges at release. -->

## Documentation

- A page answers [Did AI write this?](../AIAssistance.md), with an FAQ entry and
  a link from the README and the milestones table.
  <!-- The owner's text with COORD's review pass (a98c5175be); the links 42541a338c. -->
- [Known issues](../KnownIssues.md) reads the Native AOT cost again on the published packages
  (linux-x64), and says what to do when a `nugetgo` package (a Go module that go2cs publishes converted on
  nuget.org) built on 1.26.10.3 meets the 1.26.11.1 packages at restore (NU1107). [The go2cs tool](../DotnetTool.md) says that it downloads Go on first use. The FAQ says which
  parts of cgo convert.
  <!-- Batch 318, P4 2df5299bfa (COORD 2026-11-20 07:19Z). Its NEWS change edits the 1.26.11.1 entry itself and needs no
       bullet here. -->
<!-- 2026-11-23 (P1): dropped, as the draft said to once the fix shipped (it landed, 6379495c3b): "- [Known issues](../KnownIssues.md) names the stale local go2cs root that a `-recurse=nuget` conversion
     reads (see the known issue above; drop both bullets together if the fix ships). <!- - Batch 319, P4 a0d69468d4.
     - ->" The known-issue bullet itself stays, rewritten as the fix, under The go2cs tool. -->

## Upgrading from an earlier release

- **Packages built with go2cs 1.26.11.1 need a rebuild.** The build stops with error `GO2CS3002`, which names the
  package. Convert that package again with this release, or take the version its author publishes for it. Convert your own
  program again too: C# that an earlier go2cs wrote is not meant to build against these packages. A project
  that references a `nugetgo` package built on 1.26.11.1 can stop earlier, at restore, with `NU1107`
  ([Known issues](../KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore)):
  move that package to its revision built on 1.26.12.1.
  <!-- src/core/golib/buildTransitive/go.lib.targets, GoBreakFloor 1.26.12.1; the nugetgo modules are rebuilt beside the release (COORD,
       2026-12-22). -->
- **A Go variadic parameter is `go.variadic<T>`.** A Go function's variadic
  parameter converts to golib's `variadic<T>` pack, where it was a `System.Span<T>`. A spread call `f(s...)` now hands
  the callee the caller's slice, as Go does, so the callee's writes to its elements are kept; they were lost when the
  parameter moved to the heap. Every package whose public methods take a variadic parameter changes its signatures,
  so an assembly built against an earlier release must be rebuilt, and the build stops one that is not with error
  `GO2CS3002`, which names the package. C# source that passes the values one by one, or a `Span<T>`, compiles
  unchanged.
  <!-- 2026-12-04 (G): wall E, train 11, merge 58124df9a9 (claude/p2-wall-e-spread-alias ddff8b8319: f7d4dd8a62
       "docs: variadic parameters are variadic<T> packs", "golib: the break floor moves to 1.26.11.2", "compat: wall
       E's suppression entries, 393 in 57 files"); the floor: train 10, merge cb6def82a2 (claude/coord-t10-floor
       a9e098be0c, GoBreakFloor 1.26.11.2 in src/core/golib/buildTransitive/go.lib.targets). The rule:
       docs/ConversionStrategies-Reference (the variadic sections). Not in the 2026-11-23 draft, whose header said
       wall E had not landed. -->
- **A major-version package keeps its version in its namespace.** A package whose import path ends in a major
  version, as `math/rand/v2` or `gopkg.in/yaml.v3` do, converts to its package class in a namespace that keeps the
  version: `math/rand/v2` is `rand_package` in `namespace go.math.rand.v2`, where it was `go.math.rand`. Two majors of
  one module declare the same package name, and a program may reference both (Kubernetes' client-go reaches two
  majors of a YAML library); without the version they were one fully qualified type in two assemblies, and the
  build failed with CS0433. C# source written by hand against `go.math.rand.v2` writes
  `go.math.rand.v2.rand_package`; the NuGet package keeps its id, `go.math.rand.v2`. One public signature outside the
  package moves with it: `crypto/ecdsa`'s generated adapter `rand_ChaCha8жReader`, whose constructor takes a pointer
  to `ChaCha8`, now takes it from `go.math.rand.v2`. Error `GO2CS3002` already stops an assembly built
  against an earlier release.
  <!-- 2026-12-14 (P6): COORD ruling A (inbox/P6 20261214T122314Z), branch claude/p6-major-version-siblings, converter
       commit beec1e9f99; the guard row VersionedImportSiblings. The rule: docs/ConversionStrategies-Reference
       (struct-types.md, "Major-version import directories"; package-conversion.md, the sibling-namespace table).
       Published packages it moves: go.math.rand.v2 (CompatibilitySuppressions.xml beside it) and, among nugetgo's,
       golang-jwt/jwt/v5, whose rebuild joins the post-publish nugetgo wave. math/rand and math/rand/v2 never
       collided: their classes were math.rand_package and math.rand.rand_package. -->
- **`for range` over an iterator function is a direct call.** `for v := range seq` converts to a call of `seq` with
  the loop body as its `yield` function, as Go's compiler lowers it. One public signature changes: `net/http/httptest`'s
  `ResponseRecorder.Result` loses its `ref` form. Rebuild an assembly built against it.
  <!-- 2026-12-04 (G): train 21, merges fb2526882a (claude/p4-rangefunc-direct 7906bd9696: f9bf09ed63, 245df56588; the
       CP0002 suppressed) and 356c633636 (claude/p4-rangefunc-s3 76cd64318c). -->
- **The zero value of a type parameter whose type argument is an unnamed array panics by name.** In a generic type's
  method, or in a struct that holds the type parameter by value, `var z T` with `T` instantiated as `[4]int` built a
  length-0 array without a word; it now panics, and warning `GO2CS2019` names each instantiation site the compiler
  can see. You meet it in a generic container that holds arrays, such as a cache of `[32]byte`, even where the program
  never reads the zero. Use a named array type or a struct as the type argument, or run the program with
  `GO2CS_SHORT_ARRAY_ZERO=1` to get the earlier behavior.
  See [Known issues](../KnownIssues.md#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array).
  <!-- 2026-12-04 (G): train 22, merge f22961960c (claude/p6-array-type-arg-zero b3c1c074f0); DiagnosticCodes.md row
       GO2CS2019 at b84fd81611; KnownIssues.md "The panic and the warning are new". -->
- **A `case` of a type parameter can take another type.** In a generic function whose type parameter `E` has methods and is
  given only through a func that returns it, `func kind[E failure](f func() E, x any)`, with a pointer type as `E`, `case E:`
  in a type switch now takes every value that has those methods, with no message. In 1.26.11.1 it took no value, not even
  one of its own type. Go takes only `E`. [Known issues](../KnownIssues.md#a-type-switch-on-a-type-parameter-given-through-a-func-result-takes-another-type)
  has three workarounds.
  <!-- 2026-12-26 (P1, claude/p1-day-func-result-switch-note 58e97c9e28); run again on Windows by COORD with the converter of the
       release and with 1.26.11.1, beside go1.26.12. The cure is planned for the next release. -->
- **Warning `GO2CS0022` for C# that reaches into a Go `internal` package.** A converted Go `internal` or vendored
  package's assembly records the root that may use it, and hand-written C# outside that root that names one of its
  types gets the warning, where Go would refuse the import.
  <!-- 2026-12-04 (G): train 22, merge 9b71871b51 (claude/c1-oq1-internal-marking 4702a2db75); DiagnosticCodes.md row
       GO2CS0022 at b84fd81611. -->
- **Error `GO2CS0023` for a hand-written `GoType` interface in the wrong place.** go2cs-gen, the source generator, completes a type inside its package class, a
  class whose name ends in `_package` and that stands in a namespace. An interface declared anywhere else built, and every type
  assertion to it read false. The build stops at it now, and at a struct with fields; a fieldless struct or a type with a
  definition gives a warning. [The C# page](../ConsumingGoFromCSharp.md#how-a-go-declaration-appears-in-c) shows the right place.
  <!-- Train 39, claude/c5-jan-gotype-interface 6943eca3e9 (row 438, C5, J62); GoTypePlacementTests. -->
- **golib's internal helpers are called as `builtin.<name>`.** Converted code calls golib's internal helpers through
  the `builtin` class, so a Go declaration of the same name (a package function `tmpstring`, a local `len`) cannot
  capture them; `m[tmpstring(b)]` called the program's own `tmpstring`. Converted output changes where it calls them.
  <!-- 2026-12-04 (G): train 12, merge 8d1c616466 (claude/p1-r2-golibcall c28714081e: 838d211907, the red row
       GolibIntrinsicShadow d773fbc266). -->
- **An exported generic under a named pointer-method constraint takes a witness type parameter.** A generic function
  whose type parameter is constrained by a named generic interface holding a pointer to another of its type parameters
  beside methods, as zap's `ObjectValues[T any, P ObjectMarshalerPtr[T]]` is, converts with a shape-witness type
  parameter in that parameter's place, whether or not its own package instantiates it:
  `ObjectValues<T, PΔObjectMarshalerPtr>`. A generic type under such a constraint drops the parameter, and takes the
  witness in its place where its methods call the parameter's methods. A program that instantiates one at a pointer
  now converts and passes the dynamic witness (`zap.ObjectMarshalerPtrΔshapeDyn<ж<T>, T>`), where the conversion
  stopped with `GO2CS2005`, and the package's tests are no longer refused with `GO2CS2013`. A generic interface under
  such a constraint drops the parameter and takes no witness, so a generic can hand it the witnessed parameter.
  C# source written by hand that calls such a generic adds the witness
  argument. No package of the converted standard library declares one.
  <!-- 2026-12-15 (P1): COORD GO 083802Z (inbox/P1), branch claude/p1-zap-pointer-method-tests; the guard row
       WitnessNamedPointerMethod and the shapeWitness_test.go tests (with P3's SF1 and NOTE1 folds). The std census
       of affected declarations, over go1.26.12 for windows, linux and darwin: 0. The rule:
       docs/ConversionStrategies-Reference (generic-constraints.md, the shape witness sections). -->
- **A generic that keeps or writes a `[]T` parameter shares the caller's slice.** A generic function whose type
  parameter is constrained by a named interface it needs, and whose body may write a `[]T` parameter or keep it, as
  zap's `Objects[T zapcore.ObjectMarshaler](key string, values []T)` keeps it in the field it returns, converts with a
  shape-witness type parameter, `Objects<T, TΔObjectMarshaler>`, and a call passes the caller's slice as it is. A
  later write the caller makes to the slice is then seen where Go sees it. Such a call with a slice of pointers
  stopped with `GO2CS2006`, since the slice was copied element by element to reach the constraint. A call with a
  value type of another package, as zap's `ExampleObjects` makes with a `[]addr`, takes a dynamic witness over that
  type, where it was refused with `GO2CS2013`. A generic whose body only reads the slice is unchanged. C# source
  written by hand that calls such a generic adds the witness argument. No package of the converted standard library
  declares one.
  <!-- 2026-12-15 (P1): COORD GO 131518Z (inbox/P1), branch claude/p1-zap-slice-widening; the guard row
       WitnessRetainedSlice and TestShapeWitnessSelection (Reversed) and TestShapeWitnessForeignInstantiations (the
       value arms). The std census of affected declarations, over go1.26.12 for windows, linux and darwin: 0. -->
- **An unnamed array literal now reads `array<nint>([1, 2, 3])`.**
  On every converted platform, a Go array literal of an unnamed array type converts to a call of golib's
  `array<T>(…)` over a C# collection expression, where it was `new nint[]{1, 2, 3}.array()`. C# source written by
  hand outside namespace `go` that has `using static go.builtin` and reaches a static member of golib's array or
  slice type, such as `array<T>.Alias`, now fails to compile with CS0119, because the builtin functions `array<T>(…)`
  and `slice<T>(…)` are found first. Write `go.array<T>.Alias` and `go.slice<T>` instead. See
  [Public surface](../PublicSurface.md).
  <!-- P1 Tour item 4, READY 2026-11-19 01:50Z (inbox/COORD/20261119T015056Z-P1.md), claude/p1-vp-array-literal
       c9c62bed56. The emitted form: 09efdde4df (converter + golib) and the regen 49a75818de, measured on windows/amd64,
       linux/amd64, darwin/amd64 and linux/arm64. The CS0119 break: docs/PublicSurface.md (63a8fd6037), accepted by
       COORD 2026-11-14 without the priced fix. Named, keyed, sparse and empty literals, and named array types, keep
       their earlier forms (convCompositeLit.go arrayLiteralTakesBuiltin). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 07483fc78a (claude/p1-vp-array-literal cc3d1c1d26). -->
- **Package `main` keeps its methods in the package class.** On every
  converted platform, a method of a type declared in package `main` is now a member of `main_package`, beside the
  package's functions, as the Go file reads; it was a member of a separate holder class, `mainᴛ<Type>`. A type of
  `main` keeps its holder only where one of its methods has the name of something the package reads bare (a
  package-level name, a universe name such as `len`, an import's name, or a member of golib's `builtin` class),
  which the method would otherwise hide. Library packages keep their holders. C# source written by hand against a
  converted program that names `mainᴛ<Type>` names `main_package` instead.
  <!-- P1 main-holders, owner ruling 2026-11-18 (FLEET 11-19), READY at a2035f6656 2026-11-19 21:12Z
       (inbox/COORD/20261119T211252Z-P1.md; P3's read 20261119T212356Z-P3.md). The rule and the clash list:
       docs/ConversionStrategies.md, "Package main keeps its methods in the package class" (383eeb05c3, b9195efa78);
       the converter 4d22819305 and 3a5109de87; a type a test file adds a method to keeps its holder, a2035f6656. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 098b83f9a1 (claude/p1-main-holders ea04c09f95). Dropped the bullet's
       last sentence, "A converted file whose last method sits in a holder now closes it with a bare `}`.": since
       train 4's c1-glyph-methods (027073dd1f, converter 187c6f88d0) no converted file switches into a holder, so the
       sentence no longer describes the emission. -->
- **A library method's body is now a static method of the package class.** On every
  converted platform, the body of a Go method in a library package is written as Go wrote it, in the package class,
  named with a `⁔` after the Go name (`Add⁔`), its receiver the first parameter. The method with the Go name, in the
  receiver type's method holder (`timeᴛTime`), is a one-line forwarder to it that `package_info.cs` declares, so
  calls, interfaces and method sets read as before and a stack trace shows one frame, named as Go names the method
  (`time.Time.Month`). The forwarders keep the methods' names, access and signatures, so C# source that calls a Go
  method compiles unchanged; the `⁔` body is internal and is not for hand-written code to call. A type of `main` that
  keeps its holder (above) takes the same form.
  <!-- 2026-11-23 (P1): train 4, merge 027073dd1f (claude/c1-glyph-methods 94ec8ab494); the converter 187c6f88d0 ("a
       method with a holder takes the suffix form"), 149dab1f70 (promoted forwarders), the corpus regen 0bf1e9dabf.
       The text: docs/ConversionStrategies.md, "A library method's body stands in the package class, named
       `<Name>⁔`" and "A method named like a built-in does not hide it". -->
- **A Go method on a named slice or array type takes the
  generated wrapper member of the same name.** A Go method named `Slice`, `Append`, `ToSpan`, `GetEnumerator`,
  `Length`, `Source`, `Capacity`, `Low`, `High`, `Available`, `IsNil`, `Make` or `Wrap` on a named slice or array type
  (or on a type defined over a named array) now runs when Go code calls it; before, the wrapper's own member of that
  name could run instead, silently when the call fit its parameters. The wrapper member stays reachable through its
  golib interface, e.g. `((ISlice)s).Capacity`; an array's `Slice`, which no interface declares, becomes `ΔSlice`. A
  type named like one of those members now converts as well. C# source written by hand that called such a member on
  such a type calls it through the interface instead.
  <!-- R7 seat 1 (COORD 212140Z, the name-collision campaign; P3's read inbox/COORD/20261122T061749Z-P3.md, its wording).
       The rule: ISliceTypeTemplate / IArrayTypeTemplate / IArrayViewTypeTemplate ClaimableMembers, bf8153dbb8; the
       guard GenTests NamedSliceArrayClaimedMemberTests; behavioral NamedSliceMethodShadow b5c2b6b7a2. Census by the
       generator over src/core's 4126 generated slice/array/struct wrappers: the only claiming types are hash/fnv's
       sum128 and sum128a (Clone, claimed before this seat). sqlite-cs's modules and typescript-go, by the syntactic
       census: no slice or array type claims a listed name. -->
  <!-- 2026-11-23 (P1): landed by train 4, merge 0f93005fbd (claude/r-r7-slice-array 59c61e4734). The member list read
       again at 97cca467a2 from ISliceTypeTemplate.ClaimableMembers (it also lists Clone, claimed before this
       change). -->
- **The same holds for named channel, map, numeric,
  string and pointer types.** A Go method named `Capacity`, `Length`, `IsClosed`, `IsUnbuffered`, `Receive`,
  `Received`, `Receiving`, `Sending`, `Make` or `GetEnumerator` on a named channel; `Length`, `IsNil`, `Count`, `Make`
  or `GetEnumerator` on a named map; `CompareTo` on a named number; or `Length`, `CompareTo` or `GetEnumerator` on a
  named string now runs when Go code calls it, and the type still ranges, selects, sorts and measures as Go's does. A
  type named like one of its own wrapper's members converts as well, a named pointer type included: `type Value
  *[3]int`, `type of *point`. The member stays reachable through its golib interface where one declares it, e.g.
  `((IChannel)ch).Capacity`, and becomes `Δ<name>` otherwise (`ΔIsClosed`); a pointer type named `Value` reads its
  pointee through `Value‿`. With `-uco=false`, a channel whose type declares one of those methods is sent to and
  received from with the default mode's operators. Slicing a named pointer to an unnamed array (`type P *[3]int`,
  `p[1:]`) also converts now. C# source written by hand that called such a member on such a type calls it through
  the interface instead.
  <!-- R7 seat 2: GenTests NamedChanMapNumericClaimedMemberTests (red b6733d8a1a); behavioral NamedChanMapNumericShadow;
       go2cs TestNamedChanMethodModeSpelling; the fix 62f1816922. Census over std at go1.26.11 through go/types, four
       targets (windows, linux, darwin amd64; linux arm64), 966-968 packages each: the only claiming types are net/http
       Header, net/textproto MIMEHeader and net/url Values (Add, Set: claimed before this seat), no named pointer or
       channel carries a listed name, and no site slices a named pointer to an array. -->
- **A defined type over a struct with a field named `Value` converts.** `type Gt Eq`, where `Eq` has a field `Value`
  (gorm's `clause` package), declared `Value` twice. The wrapper forwards the field as `Value`, as Go selects it, and
  its own accessor for the underlying struct is now `Value‿`. C# source written by hand that read such a wrapper's
  underlying struct through `.Value` reads `.Value‿`, or converts it: `Eq e = gt;`.
  <!-- 2026-12-05 (G): claude/g-struct-wrapper-value-name, COORD dispatch (C2's root list, item 1: gorm "duplicate
       member"). GenTests StructWrapperValueFieldTests; behavioral StructWrapperValueField. A go/types census of std
       production files found no such type, so the corpus is unchanged. -->
- **golib's `GoFrame` is a plain struct, not a `ref struct`.** `GoFrame` holds
  the deferred calls of one call of a converted function. The C# compiler no longer refuses a copy, a store, boxing or
  a capture of it; the source generator does, with error `GO2CS0016`, which names the site. A frame may only be a
  local initialized to `default`, a `ref` parameter or argument, or the receiver of its own members. The rule also
  runs where `RunAnalyzers` is `false`, and cannot be turned off. With `RunAnalyzers` set to `false`, one part is not
  checked: a use that binds only with code another source generator writes, such as a `defer(…, ref ᒐ)` whose lambda
  names a generated member, because the analyzer that checks those uses does not run. F# and Visual Basic get no
  check. Hand-written C# that follows the converted `defer` pattern keeps the frame a local of its function and passes
  it only by `ref`. See [Public surface](../PublicSurface.md) and [Diagnostic codes](../DiagnosticCodes.md).
  <!-- 2026-11-23 (P1), CQ-6: the ref-struct drop 1b8cc2658c (with 95165eb212), landed by train 3, merge 1c9c6a224e
       (claude/g-mn-proto-b1 1cfee4a63e); GO2CS0016 (GoFrameRuleGenerator) and its analyzer net (GoFrameRuleAnalyzer)
       landed by train 3, merge da3273f975 (claude/h-mn-origin-table 1fc98cd07c). The caveat: GoFrameRuleAnalyzer's
       remarks ("A project that sets it keeps the generator's rule and loses only this net"), the GO2CS0016 row of
       DiagnosticCodes.md, PLAN-public-surface-stability.md (item 8, 2026-11-20). Disclosed in PublicSurface.md, tier 2,
       in the same pass. -->
- **A Go name spelled with a letter go2cs uses in generated
  names refuses its package.** A package that declares an identifier spelled with one of those letters (`Ꮡ`, `ᴛ`, `ж`
  and the others), or a `Δ` name equal to one go2cs generates in that package, stops with error `GO2CS2015`, which
  names each identifier: such a name could bind silently to a generated one. Every other `Δ` name converts, and a
  struct field, method or type whose name starts with `Δ` keeps its Go name in reflection, encoding and `fmt` output.
  Rename a refused identifier ([Diagnostic codes](../DiagnosticCodes.md)).
  `TΔshapeOf` and `TΔshapeDyn`, beside a type `T` of the same package, are refused as well.
  <!-- P1 seat RESERVED-NAME (COORD 20261212T115541Z, stage 1 of the shape-witness Dyn plan): markerGlyphRefusal.go,
       shapeWitnessReservedSuffixes; unit TestMarkerGlyphIdentifiersAreRefused. Tier: a widened refusal under an
       existing code (PublicSurface.md, Diagnostic codes). P3's NIT on the full read, 2026-12-12. -->
  <!-- 2026-11-24 (P2, .5 Δ cure seat claude/p2-delta-go-name): the cure retires the Δ-led field, method and type arm
       and its KnownIssues entry (#delta-led-field-method-type-refused); this entry's link pointed there. Text
       adjusted to the cured state; P4 owns this file and may reword. -->
  <!-- 2026-11-23 (P1): train 4, merge e25362aedc (claude/i9-marker-glyph-refusal b1105e20a5); the refusal a0806c5d38,
       the folds 577eb7138e, 7286bd1e0e, b1105e20a5; behavioral DeltaNameEdgeCases 1cea7c8bdb. The text: the GO2CS2015
       row of DiagnosticCodes.md and KnownIssues.md "A Go struct field, method or type whose name starts with `Δ`
       refuses its package". -->
- **One C# type for each unnamed Go type in a package.** A Go struct or interface type written without a name now
  becomes one C# type in each package, which every site that spells it uses, so some generated names a hand-written C#
  file could have named (`Box_T`, `pair_T`) are gone. Those names were never a promise:
  [Public surface](../PublicSurface.md) now lists them as names that can change in any release. Name the declared Go
  type instead.
  <!-- 2026-11-23 (P1): train 2, merge 27edc19447 (claude/p4-lift-dedup 29f9c49496); the converter bdaa9df223 ("one
       lift per anonymous type; a public site reuses a lift declared public"); COORD ruling 2026-11-20 on board (jj),
       cited in PublicSurface.md tier 3. -->
- **A Go type named `record` is spelled `Δrecord`.** At the start of a C# member, `record` begins a record
  declaration, so a Go type declared with that name now takes the `Δ` prefix, like other names C# reserves. In the
  converted standard library this renames `net/http/fcgi`'s `record` type, and its method holder `fcgiᴛrecord` becomes
  `fcgiᴛΔrecord`. C# source written by hand that names the old spelling names the new one. See
  [Shadowing](../ConversionStrategies-Reference/shadowing.md).
  <!-- 2026-11-25 (i9): owner ruling COORD 020915Z ("Δrecord, as ruled"); the seat claude/i9-alias-keyword-escape
       bf4cc3a23d; release-smoke's binary-compatibility guard read the holder's CP0001 on the train 12 union (417fd87146,
       run 45583774592), suppressed in src/core/net/http/fcgi/CompatibilitySuppressions.xml (COORD 2026-11-25T12:24:43Z). -->
- **On Apple silicon the packages carry the `arm64`
  standard library.** The `osx-arm64` assets of every package that differs by platform are now the `darwin/arm64`
  build, where they were the `darwin/amd64` build that `osx-x64` also carries. On an Apple-silicon Mac,
  `internal/goarch` reports `arm64` and Go's `_arm64.go` files are in the packages, as `runtime.GOARCH` already
  reported. Go declares 24 of `syscall`'s `darwin/amd64` constants for no other Mac, among them `F_MARKDEPENDENCY`,
  `SYS_PROFIL` and the `SIOC…` and `SO_RESTRICT…` sets, so they are gone from the `osx-arm64` asset, as they are from
  Go on that Mac. An assembly built for `osx-arm64` against an earlier package that reads one of them fails with
  `MissingMethodException`. Take every `go.*` package from this release or later; go2cs's build check stops a build
  that mixes them.
  <!-- P5 D6 (docs/phase4/DESIGN-darwin-arm64-flavour.md section 3), branch claude/p5-darwin-arm64-d6. The breaks: the D6
       census (2026-11-27, at 4a56f17a3a, the 20 packages with an arch folder built at both arches, os/net/time control at
       zero) read 33 in 5 packages, of which only syscall is reachable (internal/cpu 3, internal/runtime/gc/scan 4,
       internal/runtime/startlinetest and runtime/race/internal/amd64v1 one whole-type removal each); a second read against
       the published 1.26.11.1 osx-arm64 assets reads the same 33 and nothing else. P2's floor ruling
       (2026-11-27T20:49:08Z): suppress all 33, the floor is the release D6 ships in, and this line names osx-arm64
       consumers, the 24 constants and the go.* release. The "build check" is GoBreakFloor (go.lib.targets). On release day
       docs/KnownIssues.md "On Apple silicon, the standard library is the amd64 build" is rewritten with this entry: until
       then it describes the published packages. -->
- **A converted package built by an older
  go2cs needs a rebuild to convert into a named number through a type parameter.** golib now converts `T(x)`,
  `uint64(v)`, `float64(v)` and `float32(v)` into or out of a named numeric type argument (`type small uint8`) through
  members the go2cs analyzer gives that type, where it used reflection. A package built by an earlier go2cs has no such
  members, so the conversion throws `NotSupportedException` ("no numeric wrapper surface"); the build
  already stops at such a package (`GO2CS3002`). Rebuild it with this release.
  <!-- 2026-11-28 (P2): the IL2091 numeric-caster seat (COORD rulings 065546Z and 122949Z, P3 read 122533Z SHOULD 2);
       the floor comment in src/core/golib/buildTransitive/go.lib.targets names it. -->
- **`@new<T>()` of a struct you wrote in C# holds
  its `default`.** golib builds Go's `new(T)` without reflection now, so a converted package trims cleanly. A converted
  struct is still constructed as before. A hand-written C# struct is not: its parameterless constructor and field
  initializers no longer run under `@new<T>()`. Box a constructed one with `Ꮡ(new MyStruct())`.
  <!-- 2026-11-29 (P2): the new<T> seat (COORD 151238Z item 2, option A; P3 read 004342Z NIT 3).
       docs/ConsumingGoFromCSharp.md, Pointers, says the same. -->
- **A package built against
  1.26.11.1 that takes the address of a `text/template.Template` field it reaches through the embedded `*parse.Tree`
  needs a rebuild.** `Template`'s promoted field accessors `ᏑName`, `ᏑParseName`, `ᏑRoot` and `ᏑMode` now return the
  field's pointer, `ж<T>`, taken once through the embedded `*parse.Tree`, where they returned a `ref`. In Go,
  `p := &t.Root` keeps pointing at the tree `t` held when the address was taken, even after `t.Parse` replaces that
  tree; the `ref` form followed the new tree. A package built against the earlier accessors fails with
  `MissingMethodException` when it takes such an address. Rebuild it with this release.
  <!-- 2026-12-03 (G): COORD's ruling of the .5 release blocker (H's pack at 199442ba5b, the binary-compat guard's
       CP0002 on the four). The change: go2cs-gen ba660e7292 (train 22, e3163c185d), a cross-package pointer embed
       takes its hop once where the inner type declares the accessor; behavioral CrossPackagePointerEmbedHop. The
       four entries: src/core/text/template/CompatibilitySuppressions.xml. text/template is in this release's
       rebuild wave already, through the variadic retype. Go probe, go1.26.11: after `p := &t.Root; t.Parse("two")`,
       t.Tree is a new tree, *p is the old tree's Root ("one") and t.Root is "two". -->
- **A type written over another package's named string or number wraps the basic type.** `type X pkg.N`, where `N` is
  a named string, integer, float or bool, converts to a wrapper of `N`'s basic type, as a type over a same-package
  name already did, so `string(x)`, `int64(x)`, arithmetic and fmt behave as Go's do. In the standard library this
  changes only the internal package `internal/syscall/windows/registry`: its `Key` wraps `uintptr`, not
  `syscall.Handle`, and loses its constructor, `Value` and implicit conversions over `Handle`. No Go code outside the
  standard library can import that package, so no action is needed. See
  [Named numeric types](../ConversionStrategies-Reference/named-numeric-types.md).
  <!-- 2026-12-03 (H): the cure 730008ab2e (claude/h-named-foreign-basic, train 22 merge 80f1bfb249, regen
       fb7cac1744); push-nuget's binary-compatibility guard read the eight CP0002 against 1.26.11.1 at 199442ba5b,
       suppressed in src/core/internal/syscall/windows/registry/CompatibilitySuppressions.xml (COORD 2026-12-03). -->

- **Interface adapters are no longer public, and twelve of them are gone.** Where a value meets an interface its C#
  type does not implement directly, go2cs generates an adapter type, `SourceᴠTarget`, from one interface to another or
  from a struct, function or other named type to an interface. Only the converted package itself names an adapter, so
  adapters are now internal. 1.26.11.1 published 57 of them as public types, in 27 packages.
  Twelve are gone altogether, because a converted interface now inherits the interfaces it embeds: a Go interface that
  embeds another (`io.ReadWriteCloser` embeds `io.Reader`, `io.Writer` and `io.Closer`) converts to a C# interface
  that inherits the embedded ones, so a value of the larger interface already is the smaller one and needs no adapter.
  They are `flate_ReaderᴠReader` in compress/zlib, `net_Errorᴠerror` in crypto/tls, `io_ReadSeekerᴠReader` in
  debug/elf, `io_WriteCloserᴠWriter` in net/http/httputil, `io_ReadCloserᴠReader` in net/http/pprof, and the
  `io_ReadWriteCloserᴠ…` adapters in net/rpc (`Reader`, `Writer`), net/rpc/jsonrpc (`Closer`, `Reader`, `Writer`) and
  net/textproto (`Reader`, `Writer`).
  The other 45 are still generated, as internal types. Among them are `net_ConnᴠReader` and its `Writer`,
  `ReadWriter` and `ReadWriteCloser` siblings across net, net/http, net/rpc, net/smtp and x/net/nettest;
  `http_ResponseWriterᴠWriter` and `http_HandlerFuncᴠHandler` across the net/http packages; `syscall_SignalᴠSignal` in
  os and os/signal; and `fs_FileᴠReader` in os, archive/tar, archive/zip and testing/fstest.
  Code compiled against 1.26.11.1 that names one of these 57 types fails when it reaches that type at run time
  (`TypeLoadException` for one that is gone). Rebuild it with this release; the nugetgo packages are rebuilt with it.
  <!-- 2026-12-11 (H): the change is IFACE-INHERIT-ORDER (claude/h-iface-inherit-order 4ae2ee6e5c, train 33 merge
       548446bdfa; std regen 72167b4d55). push-nuget's binary-compatibility guard read the twelve CP0001 against
       1.26.11.1 at the T33 union d1bc96ab80 (release-smoke 48738230905, aot-smoke 48738197904), suppressed in the
       CompatibilitySuppressions.xml of those eight packages (COORD 2026-12-11). -->
  <!-- 2026-12-11 (H): widened by ADAPTER-TIER-INTERNAL (claude/h-adapter-tier-internal; COORD ruling (c): one entry,
       the same rebuild sentence, wider scope). go2cs-gen's AdapterTierScope makes the interface-sourced and value
       adapters internal; the Sж pointer-form adapters and the constraint proxies keep their scope. The 57 / 27 / 45
       counts are the guard's CP0001 list from the pack at the cut bf38970531 (ci.hati1, baseline 1.26.11.1): 103
       entries, 57 distinct types, T33's twelve all inside; New-GoApiCompatAdapterSuppressions.ps1 wrote the same
       set. Re-read at the merged tip d09690e454 (pack ci.hati2): the guard listed 91 CP0001 failures, the
       generator wrote exactly those 91 (45 types, 25 files) and found T33's 12 already held, and the tree then
       carries 57 adapter types in 27 packages. The run-time exception for an INTERNAL adapter was not measured,
       so only the gone case is named. -->
- **A promoted method that Go hides behind a field is no longer generated.** Go selects the shallowest occurrence
  of a name, a field counting like a method, and promotes neither of two at one depth. go2cs-gen wrote a promoted
  method where a field of that name sits as shallow or shallower, so the type had a method Go says it does not have,
  and a type assertion to an interface succeeded where Go's fails. Those methods are gone. The measured case is
  `internal/abi`: `ArrayType`, `ChanType`, `MapType`, `PtrType` and `SliceType` lose the `Elem`, `Len` and `Key`
  that their embedded `Type` promoted past their own fields of those names. Converted Go never called them, since
  Go selects the field; hand-written C# built against 1.26.11.1 that called one fails when it is rebuilt, and must
  call through the embed instead (`x.Type.Elem()`).
  <!-- 2026-12-17 (G): SF1-NOTE1 fold 2 (claude/g-sf1-note1-defgen fe70820564) removed them; GDF2's aot-smoke
       binary-compat guard named the CP0002 removals against 1.26.11.1; fold 3 (e0ee0d1969) ranks fields at every
       depth and adds no removal; the suppression entries were generated over its pack-only rehearsal, 42 in
       src/core/internal/abi (seven on lib/ and on each runtimes/<rid>), and the guard re-read CLEAN with them.
       Fold 4 (the account-A reviewer's NIT 3 on fold 3): the caller's remedy is the embed, not a rebuild, and the
       Breaks table carries the row. -->
- **A promoted field that Go hides behind a method no longer has an accessor.** `text/template`'s `Template` has a method
  `Name` and embeds a `parse.Tree` with a field `Name`; the C# struct showed both. The property is gone: call the method,
  `t.Name()`, or read the tree's field through the embed, `t.Tree.Value.Name` on a `Template` (`t.Value.Tree.Value.Name` on a
  `ж<Template>`). In the standard library this is the one public member.
  <!-- claude/p2-promoted-field-depth-2; go2cs-gen StructTypeTemplate, OwnMethodNames; suppressed in
       src/core/text/template/CompatibilitySuppressions.xml (one CP0002, the ApiCompat tool against 1.26.11.1, 2026-12-23). -->
- **A named pointer type is a struct.** A Go defined pointer type, `type P *T`, converts to a C# struct over its
  `ж<T>` box, where it was a class. Its zero value is therefore `P`'s typed nil, never a C# `null`, and converted code
  tests it with `== nil`, as before. In the standard library the one public such type is `syscall.Pointer` on Windows,
  a class in 1.26.11.1 and a value type now, so a binary compiled against 1.26.11.1 that uses it must be rebuilt; C#
  written by hand that tests one against `null` writes `== nil` instead. One behavior moves with it, under Native AOT
  only: `reflect.New` of an `ArrayOf` type, `MakeSlice`, `MakeMap` and `MakeChan` panic, with a text that `recover`
  can catch, for a type built at run time over a named pointer element, where they ran before, because a struct
  element needs its own compiled instantiation
  ([Known issues](../KnownIssues.md#under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time)).
  <!-- Measured by the probe src/tests/GolibTests/testdata/aotprobe-definedptr, win-x64: at 918ef457b3 all twelve
       cases print go's line; at the seat 0b8b1f2541 cases 1-6 and 12 exit 2. -->
  <!-- 2026-12-16 (R): the seat claude/r-defined-ptr-struct (COORD 090759Z, option A). push-nuget's
       binary-compatibility guard compare of go.syscall's win-x64 asset against 1.26.11.1 read CP0007 and CP0009 on
       T:go.syscall_package.Pointer, now suppressed in src/core/syscall/CompatibilitySuppressions.xml. 2026-12-17 (R,
       COORD 104332Z): the hosted windows aot-smoke guard at ba5e205d4a read the same pair on lib/net10.0, which
       carries the windows flavour too, and the file now lists both assets; it compared all 362 packages and named
       only these, so nothing else in this seat breaks against 1.26.11.1. The census of
       exported defined pointer types over std (go/build, four targets) found syscall.Pointer (windows) and the
       hand-owned unsafe.Pointer, a class this seat does not change. If this seat ships after 1.26.12.1, this
       bullet moves to that release's entry and the break floor is re-read. -->
- **`atomic.LoadPointer` over a typed pointer variable returns `unsafe.Pointer`.** Go's
  `atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p)))`, with `p` a `*T`, converts to a call of
  `LoadPointer<T>(ж<ж<T>>)` on `p`'s own box. That method returned `ж<T>` in 1.26.11.1; it now returns
  `unsafe.Pointer`, Go's own result type, so the result passes to a `func(unsafe.Pointer)` as Go passes it. The
  parameter is unchanged. Rebuild an assembly built against 1.26.11.1 that calls it; C# written by hand that wants the
  typed pointer back writes `@unsafe.Pointer.To<T>(LoadPointer(addr))`, as converted code does for `(*T)(...)`.
  <!-- 2026-12-21 (C1): claude/c1-unsafe-cast-store, the change itself 2d77b7b727. push-nuget's binary-compatibility
       guard compared all 362 packages of that seat's aot-smoke pack against 1.26.11.1 and named this one CP0002,
       now suppressed in src/core/sync/atomic/CompatibilitySuppressions.xml (COORD 2026-12-21T13:08:30Z). -->
- **In C#, a capacity below the length panics.** `new slice<int>(5, 3)` panics as Go's `make([]int, n, c)` does when
  `c` is below `n`, a negative one included, and `make<slice<T>>(length, capacity)` follows the same rule. Leave the
  capacity out to mean "the same as the length". C# code compiled against an earlier release that passes exactly `-1`
  changes only when it is recompiled.
  <!-- golib slice.cs: a written capacity binds to a constructor of its own, hidden and tier 2 (COORD ruling,
       2026-12-22). Older binaries call the three-parameter constructor, which refuses every capacity below the length
       but -1, its default's value. -->
- **In C#, `make<T>()` of a defined map or slice type returns a made value**, as Go's `make` does. It returned the
  type's nil value.
  <!-- Train 39, merge 9931fb811c (row 96). -->
- **A type assertion to an unnamed struct type needs identical field types**, as in Go. The same field names were
  enough before, so an assertion that succeeded can now fail.
  <!-- Train 39, merge 931429937b (row 84). -->
- **A func type with an unnamed array in it may not be found by `reflect.Type`.** `reflect` knows the array's length in
  `func([]byte) [32]byte` for a func value now, and not yet for a struct field's type and a few other places, so the two are no
  longer equal: a container that looks a dependency up by its type may miss it. Give the func type or the array a name
  ([Known issues](../KnownIssues.md#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value)).
  <!-- C1's finding of 2026-12-24 12:20Z, row 455 (claude/c1-day-func-type-equality-note 1414e0e281); the lengths of results came with
       0cfecfb64c. The cure is January's (J176). -->
- **In C#, `Equals(object)` on a pointer, `ж<T>`, is true for an interface value that holds the same pointer.**
  <!-- Train 39, merge 9549cf9361 (row 76). -->

## Every change since 1.26.11.1, merge by merge

The announcement groups the changes by what a Go developer would notice. This section lists each one, under the
same groups, with the merge on the master branch that brought it. The sections above carry the full text of the
changes the announcement names.
<!-- 2026-12-04 (G), the .5 release docs seat (COORD dispatch 20261204T074925Z, the gap table 20261204T080124Z, ruled
     at once with steers): `git log --first-parent 97cca467a2..b84fd81611` (trains 8-24), the 204 merges that touch
     src/go2cs, golib, gen or src/core, each read through its own branch commits; the rows before 97cca467a2 are the
     sections above, whose source comments name their merges. A merge that cures a defect made and found inside this
     cycle has no row (the draft's rule). Held out as not visible at 1.26.11.2: 02e7c06790 (darwin's syscall
     window, an M:N scheduler signal), 3b6dbd24cc (the native seam's status rollback on a refusal path), 478865687f
     (the keyed deferred-registration drain, no user-level reading).
     2026-12-22 (C5), trains 26 to 39: the rows added at the end of each table come from
     `git log --merges --first-parent b84fd81611..coord/t39-assembly`, one row for the merges about one thing. Merges
     that cure a defect made in this cycle, move cited lines, regenerate output or change only the project's own tests
     and publishing scripts have no row.
     2026-12-23 (C2), the merges after dd13a45f23: rows 326, 329, 338, 339, 341, 344, 345, 349, 351,
     354 to 357, 361, 365 to 367, 369, 370, 372 to 375 and 377 to 380 and 383 have a line (366 with
     354, 379 with 375).
     Rows 318 to 322, 324, 325, 327, 328, 332 to 337, 340, 342, 343, 346, 350, 358 to 360, 362, 363 and 376 cure
     defects of this cycle (337: go.arrays is not in 1.26.11.1); 323, 330, 331, 347, 348, 352, 353, 364, 368, 371 and 382
     are documents and goldens. -->

### Package initialization

| Merge | Change |
|---|---|
| 884cffe787 | A package outside the standard library initializes as Go does: package `main`'s entry point initializes every package of the program in Go's order before `main`, where 1.26.11.1 initialized a package when .NET first touched it. Init frames are named `main.init.0` and so on, as Go names them. |
| 9227361baa | A package variable whose initializer starts a goroutine, directly or by handing a function to another package or to a standard-library function that runs it on a goroutine, and waits for it, no longer hangs. |
| 1ee779533c | A package variable reached only through functions that call each other, or through a method of a generic type, is initialized after the variables it reads. |
| b5e12e6a27 | A package variable copied from one that an earlier initializer changes holds the changed value. |
| 5d80117ef2 | `var a, b = f(g())`, with a `g` of several results, builds at package level and in a function. |
| 088be98e27 | A stack taken while packages initialize has Go's frames, and no file of the generated code. |
| 925fb00325 | `runtime.Caller` names the line of a call that passes a literal to an `any` parameter below the first line of its statement. |

### Deadlocks and Go's fatal errors

| Merge | Change |
|---|---|
| 343c922b00 | When every goroutine is blocked on a channel, `select`, `sync.WaitGroup`, `sync.Cond` or `sync.RWMutex`, the program prints `fatal error: all goroutines are asleep - deadlock!` with its goroutines and exits 2, where it hung. `GO2CS_DEADLOCK=0` turns the check off. |
| 7bc52c8373 | Concurrent map writes end with Go's `fatal error: concurrent map writes`; an unrecovered panic of a struct, pointer, slice, map, array or channel prints Go's `(T) 0x…`; a panic value whose `Error` or `String` panics prints Go's fatal error; array `==` follows Go (a NaN element is unequal; an uncomparable interface element panics); a map key holding an unhashable value panics with Go's message. |
| 0a7d4ed97e | A `sync.WaitGroup` reused before the previous `Wait` returned panics with Go's message, where it slept through. |
| 93f87fce0a | A panic that leaves a deep recursion no longer copies all the frames it has passed at every level. |

### Silent wrong results, now Go's

| Merge | Change |
|---|---|
| 6399fea4b1 | An array, or a struct holding one, is copied at every site Go copies it: a type assertion, a for-clause variable's per-iteration copy, an explicit interface conversion, a deferred or spawned receiver. Several shared storage. |
| 61df87eb64 | In generic code instantiated with an array, binding, storing, sending, ranging over or returning a `T` copies the array, where it shared the caller's. |
| b66bcf50cf | Slicing a value whose type parameter has an array core shares the array's storage, as Go does. |
| 1771cb83a8 | A keyed struct literal that leaves out an embedded struct holding an array builds the embed at Go's zero value. |
| 7f7bc336c3 | `unique.Make` over an unnamed array type argument gets a descriptor of the right size. |
| 8ae0d5d146 | The address of a field whose path crosses a pointer (`&r.e.f` through an embedded `*E`, `&m[k].f.g`, `&p.q.f`) is the real field's; writes through it, and pointer methods called through the chain, were lost on a copy. |
| e3163c185d | `&(*r).c` and the value-field chains of a named pointer type (`type PS *St`) address the real field, and a field promoted through an embedded pointer to another package's struct is addressed through that pointer once, as in Go. |
| 30b190a358 | An immediately invoked function literal given the enclosing function's pointer parameter or receiver receives the pointer; an interface parameter there held the struct value. |
| b584a43382 | A nil value of a named pointer type stored in an `any` is Go's typed nil. |
| a6947b36fe | A call whose results spread into interface parameters converts each result as a direct argument does: a nil `*T` spread into `any` is no longer Go's nil interface. |
| 39599814ac | In generic code with an erased pointer type parameter, a `P` value converted to an interface holds the pointer. |
| 6de84c454b | An untyped constant shifted by a variable count into a named integer type gives Go's result. |
| 006feaabc4 | A named untyped integer constant above `MaxInt64` computes arithmetic, bit operations and shifts on Go's value. |
| 85690ecb86 | A float constant expression evaluates to Go's exact value; an untyped complex constant prints as Go prints it; `complex128` division follows Go's algorithm. |
| 5413fa5be4 | A named untyped float constant converted to `float32` rounds once, as Go does; two imported packages with the same name, in different files of one package, bind the right package. |
| dd71b563dd | An untyped constant expression typed as a type parameter whose set holds floats, or ints and floats, is folded exactly, where C# integer arithmetic could overflow. |
| 51dfd72b8f | A file whose Go version is before go1.22 gets one loop variable per loop, as that Go did; in a go1.22 file a loop variable written after a closure captured it, in the same iteration, is the closure's too. |
| f91b32e4c7 | A captured for-clause loop variable that the body changes through a pointer method or a field is copied back. |
| 74782d1fa5, e806c6fa90 | A shadowed variable used as an assignment target in a `select` receive, a range assignment, a parenthesized target or through a slice expression binds the inner variable, where it bound the outer one. |
| 19bfc20cb9 | `var a, b T = pair()` assigns both results. |
| 9afa29f4c0, bb31450268, 5ae4731ec9 | A closure, deferred or spawned call of a pointer method deep in a captured struct, or on a parenthesized operand, works on the variable, not on a copy. |
| 5829e77d01, b8e4447714 | A `go` or `defer` whose callee is a variable, a field, an element, a map entry, a dereference or a call reads the function at the statement, as Go does. |
| 7bdefdd720 | `f(xs...)` hands the callee the caller's slice, so `cap` in the callee is Go's. |
| 4a56f17a3a | Another package's unexported interface method met through a struct embed is refused by name, `GO2CS2016`, where a call could reach the wrong method. |
| 97b55cb16e, 4d84027805, 2daf4e58c4, f5203888e9 | An array is copied, or stored in place, where Go does so: `v, ok := m[k]`, a bare `return` of a named result, `append` within the capacity, `clear`, `sort.Slice`, `reflect.Swapper`, `reflect.Copy` and `reflect.AppendSlice`. |
| a4a7427bb0, 3bbab48c3f, c290093882, 632af3f913 | An array element, and an array whose type is a type parameter, is copied, stored and addressed in place. |
| 93d824d4db | The gaps of a keyed slice literal of arrays, and a receive from a closed channel of arrays, hold arrays of Go's length. |
| 19ffbf4a59 | An assignment with `:=` that reuses a variable stores after it has read through pointers and calls on its right. |
| d6087fa41a | A struct that holds an array has Go's array lengths in every zero value that generic code makes. |
| 0801a06b92 | A `case` label that is a logical or comparison expression is compared as a whole; seven more constant forms build. |
| 54daf0aa24, 35366ff621, ebc7e6148a, 803d137db9 | A constant expression reaches an interface or a type parameter at its Go type, shifts at its own width, and folds to Go's exact value: `int(0.29 * 100)` is 29. |
| 0dcfbc9163 | A constant with a unary plus, an untyped rune or complex constant in a declaration, and a hexadecimal floating-point literal have Go's value and type. |
| de3abf95e0, cdd4e71368, ea90ecac62 | Complex constants: `real` and `imag` are `float64`, an untyped operand takes the other operand's type, and comparisons and `switch` cases give Go's answer. |
| 1dd055e457 | An assignment names the variable Go assigns, where a new variable of the same name is being declared. |
| a6414e67b6 | A variable declared inside a loop made with a backward `goto` is new on each pass. |
| 237fc3c8e6 | A deferred method call uses the receiver it had at the `defer` statement. |
| e908209f02 | An assignment to a variable of a dot-imported package stores in it. |
| 302037ed1f, bb7f300737 | A function literal that reads a named result, deferred or called after the return, sees the value `return` gave it. |
| b80c25c32f | `defer c.Close()` and `go c.Close()` on a nil interface panic at the statement. |
| 44f7b56ce1 | `defer recover()` inside a deferred function, a range that assigns an enclosing range's variable, and a promoted pointer method through a nil embedded pointer behave as in Go. |
| 8070f37a3e, 1aaea19d08, 931429937b | A type assertion asks for the exact type: an array's length, a func type's results, a channel's direction and an anonymous struct's field types count. |
| 56003797e0, 8567089de3, 51780ea416 | A func value keeps its defined type in an `any`, and a func converted to a defined func type is still the same func. |
| 484d9a0eb9, 829f7d3e54, 45453602d1 | A channel converted to a directional type, or placed where one is declared, keeps the direction for `reflect` and `%T`. |
| aa34cc072d | A generic struct, and a struct several embeds up, has the methods of another package's type it embeds. |
| 369e1822d4 | A method that an embedded struct and an embedded interface both have at one depth is promoted from neither. |
| 494e0980b6, 3b0447f55f | `==`, map keys and printing leave blank fields out; an anonymous struct type written in two functions is one type. The address of a field promoted through an embedded struct and a pointer keeps naming its own struct. |
| 9549cf9361, 980d05e0d6 | `sync.Map` and `map[any]T` compare keys as Go does, faster for `int`, `string` and `float64` keys; `make` panics for a capacity below the length. |
| bd23c6fe92, c0936bcbc9, 48a1efd1ce | Two pointers to one place are equal, hash alike and swap in `atomic.Pointer.CompareAndSwap`, however each was made. |
| 80db5f6b59 | A method named `Invoke` on a func type is called; a Go type may be named `Action`, `Func` or `Exception`. |
| ec49323a3c | A function named `Main` in package `main` is no longer taken for the entry point. |
| 1ce5ae68d0 | A value passed to another package's sealed interface reaches that package. |
| 4f1c9872b2 | A store through the address of a variadic parameter reaches the parameter. |
| 5d80117ef2 | A multi-line raw string in a package variable's initializer keeps its lines' indentation. |
| 852f62cab3, deac1e67a3, f2a18fd9be | A type declared in a generic function prints with its type arguments; `%T` spells type arguments as Go does; one anonymous interface type is one type across packages. |
| 947e92b8d9 | The error of a failed assertion between two types of one name can be read; `unsafe.Offsetof` of a promoted field is right in generic code. |
| 7a9dca64ca | `print` and `println` write a nil pointer, map, channel, func or slice as Go does. |
| df8fa1c309 | A function literal of a `for` clause keeps its own iteration's variable, a number or a string too. |
| 20b86b781e | An assignment whose targets stand in parentheses, `(*p), y = y, (*p)`, stores both values. |
| b2164643c8 | A type assertion finds another package's interface with an unexported method through an embedded field. |
| 02d019da22 | A value of a `~bool` type parameter compares, switches and converts as in Go; constants of different kinds build in one expression. |
| 3c23e44ea7 | A type declared in a generic function is its own type for each instantiation; run-time errors recover as errors in a program without package `runtime`; methods named `_`, and a method expression of a type written in place. |
| 3d41462be4 | A waiting system call on Linux and macOS stores only the records it wrote. |
| 4fab9d802e | `recover` works in the deferred function alone: a func value of a defined type keeps it, and optimized code does not recover where Go does not. |
| d006622051 | Another package's unexported method is not replaced by one's own of the same name; a pointer in an interface calls the shallower embed's method. |
| de94fd08b4 | A type embedded twice at different depths gives an interface the nearer one's method. |
| 2469351814 | A name that two embeds tie for stays ambiguous through a defined type, and another package's defined type ranks its fields at their own depth. |
| d010755862 | A masked shift is an `int` where its type is read, so arithmetic on it is not done in 32 bits; a func value from a slice, a map or a method expression keeps its `recover` when it is deferred. |
| ef262be2ff | A pointer to an element of a type parameter's array, over arrays of several lengths, points into the array. |
| a5b07ec14b | A type assertion to an interface with an unexported method finds a struct with several embeds, and a generic one. |
| f74324baa4, b92a06feba | A type assertion finds an interface embedded two levels down, also where a field has the interface's name. |
| 1989e4e0f1, 1a2a037387 | An untyped constant stored into a map that is inside a map, as the value or the key, has Go's default type; a string passed to a `go` func literal with one `any` parameter arrives. |
| ff9c278d92 | In a generic function, `p := new(T)` with `*p = v` copies an array, or a struct holding one. |
| f0dfe32cc0 | `a[low:high:max]` of a defined slice type shares the elements of `a` and keeps its type, where it was a copy of the plain slice type. |
| 492965cb64 | An unnamed struct over a type declared in a function belongs to that function, where two functions with a local type of one name shared one. |
| ad7688a294 | In a generic function over `S ~[]E`, `&s[i]` is the address of the element, where it was the address of a copy. |
| 250d35f1ac | A sum of a defined unsigned type and a constant shift wraps at the width of the type. |
| d85dbb94dc | A nil slice of a type without a size, such as `[]struct{}`, stays nil when it is sliced. |
| 48dfd512b0, c39c397647 | A `switch` without a value runs no second clause below a `fallthrough`. |
| b66a3f35e0 | `time.Duration(d + s) * 2` with `d` and `s` of that type already keeps the parentheses of the conversion it drops. |
| 1e7fe83ee9 | A constant sum of `int8`, `uint8`, `int16` or `uint16` conversions is cut to its type before a shift by a variable; a constant beyond 32 bits of a type defined over `int` keeps its type in an interface. |
| 51c5b238e7 | A constant expression beside a typed argument of a generic function takes the inferred type, where it could make the result an `int32`. |
| 0dbca318e4 | A generic function copies an array also where its constraint reaches one interface twice. |
| 4339e7b8ab | One unnamed struct or interface type written in two ways, `any` and `interface{}`, is one type. |
| eedb1fe587 | An unnamed struct over a type parameter, written in two generic functions, copies its array in both. |
| f2b2c89888 | A pointer to a generic struct has the empty unexported method of a type it embeds, so an assertion to that package's interface finds it. |
| ae073bf8a5 | A method expression through a pointer to a nil func calls the method, where it panicked. |
| 8f61900ef4 | A func literal that returns a constant expression has its declared result type. |
| 5013274a8d | A type switch takes a case that names an alias of an unnamed interface for every value that has its methods. |
| c9a338f035 | An untyped constant beside an `any` in a generic call keeps Go's default type; `slices.Contains([]float64{3}, 7/2)` builds. |
| f25c09e964 | A panic or a `runtime.Goexit` in the body of a loop over an iterator function goes through the iterator, whose deferred functions see it. |
| a04fefebef | A type named like its own package keeps the methods it declares over promoted ones; an interface embedded through an alias is found below a pointer embed. |
| 6f7fde8ddc | An assertion to a pointer to an unnamed struct finds a value that another function of the package made. |
| a5e911b60b | `runtime.Callers` answers `runtime.main` and `runtime.goexit` beneath `main.main`: logrus finds the caller of a log call in `main`. |
| a51248300a | A func literal with a result of a defined string or bool type keeps that type when it returns an untyped constant or a comparison. |
| 52aea83cd6 | `v.(T)` and `case T:` in a generic function that calls its constraint's methods find a pointer. |
| 8bbe4c0562 | `math.Exp`, and what is built on it, gives the bits of Go's assembly on x64. |
| 15a239694c | An update of a map element keyed by `string(b)` reaches the map. |
| 3e63308a6c | An unexported method named with a C# keyword is found through a pointer embed. |
| 588e1542f6 | A pointer to an unnamed struct that names a type parameter, made by one generic function, is found by another's assertion. |
| 4cdb66dc25 | The right side of `&&` and <code>&#124;&#124;</code> over a dereferenced `*bool` parameter is read only when the left side lets it. |
| f7611ce792 | `math.Log` of a denormal number gives the bits of Go's assembly on x64. |
| c53b0f2cb2 | `runtime.Callers` and `debug.Stack` in a deferred function show the functions that panicked, for every runtime error. |
| d2827d0530 | `testing.Testing()` is false in a program that is not a test; the package has its missing names. |
| 42b718d19c | Code inside a function literal that another literal returns reports its own lines. |
| a5eecb0211 | `for x = range seq` assigns `x` before it panics over an iterator that goes on after the loop ended. |
| e946880a15 | An assertion to an interface that a struct hides below a field or a method of its own name answers as in Go (OpenTelemetry's wrappers). |
| b2f7320d52 | A nil func of a defined type is refused as a map key. |
| 7a95646468 | A sum with a signed constant bit operation has the type of its other operand. |
| 61ee8b97a5 | Another package's unexported method is called through a pointer to a type defined over its struct, and below a third package's struct. |
| 78d3d74677 | A `runtime.Goexit` goes on after a panic of a deferred call that a function further out recovers. |
| 16bfd07233 | A pointer parameter in parentheses, `x := (p)`, is the pointer and not a copy of the struct. |
| 358bfe0ed5 | An unexported method promoted from an embedded interface of another package is called, through a pointer and through the value. |
| 015d56d3fb | A copy in generic code stays a copy when the variable it came from is assigned as a whole. |
| 213e75691d | A deferred or spawned method of a type parameter's value, a store further down in its array and a range over a channel keep a copy. |
| 287adb8e35 | A struct type declared in a function does not take over the unnamed struct with the same fields. |
| fdff1433ea | A swap of two variables in generic code over an array type, and a copy of a named result, keep their values. |
| d9a8249e7f | A constant `min` or `max` with an operand beyond its type, `var u uint8 = min(1000, 200)`, has its value; it was 0, or did not build. |
| 66fdd20db5 | A local variable of an array alias, `type vec = [4]int`, whose address is taken or which a closure writes has its length; it was empty. |

### `reflect` and `unsafe`

| Merge | Change |
|---|---|
| 2dec173e66, 0bac27718b | An `unsafe.Pointer` read through `reflect` is the same pointer, and a type defined as `unsafe.Pointer` reflects as one. |
| 66c53fcfe0, 1652fd07f6, da4e3df957, dab4e8377b | A store, a swap or a compare-and-swap through `(*unsafe.Pointer)(unsafe.Pointer(&p))`, also by `sync/atomic`, writes `p`, or is refused by name. |
| 3c8a2793d5, e6e5165dea, f3082def72, 114b4a6b8e | A view of a slice element as another type of the same size shares the element. |
| 6d7a4eb809, 65257b2232, ce26f9c01e, c7e7270868, 9321f3b547 | `unsafe.Slice` shares the memory it is given, also over one field, one variable or an array, or is refused by name. |
| 96c5832405, dbf1f3555b, bd3935aa2d | The address of an array window is its own first element; `*(*[N]T)(s)` and `(*p)[i]` read and write in place. |
| 08e05cdc72, d427512174, c95e42b923 | A slice or string header stored whole through a pointer changes the slice or string; a store the converted program cannot make is refused by name. |
| f401778d26 | JSON decoded into a nil slice or map of arrays fills the arrays. |
| 624dbf4319 | A slice or string read out of a header the program built has the program's data. |
| 349bf03114 | A pointer to an array converted to a pointer to a shorter one is as long as its type. |
| 1c52bee54b | A pointer moved outside the array it came from panics by name when it is read or written. |
| e2abdacc20 | A pointer rounded to a boundary with `&^` keeps its buffer in place. |
| 83be1fd7ec, b422aa2e20 | A field read through a pointer conversion written in place reads the struct, as through a variable. |
| 7d442281b4, d460790460, cfb2e1abda, 3f5fe39909, 33acc71578 | An interface read as Go's two words gives the type word and the data word, for numbers, one-pointer arrays and structs too. |
| b833c2ac26, d0a4bcc9bd, b283792f2f, 667369334c, f1503881f9 | Pointer arithmetic from one element or field reaches its neighbors, a pointer to a struct's first field views the struct, and an address keeps its variable alive. |
| 4e759508e5, 9680335232, 45797c535c, 74ae94185f | `reflect.NewAt` and a cast between pointer types read the memory as the type asked for. |
| 187c2bf87c, 513cb073c6, 608831ddba, b3695c785a, 7c9bd2e35e, f0cc1bb7fe, dae7328e37, 1721e519a0 | `reflect` carries an array's length through pointers, slices, maps, func signatures and `reflect.TypeFor`, and refuses by name where it does not know it. |
| 71b157e8ac, 81266c7ed3 | Types made with `reflect.StructOf` and `reflect.ArrayOf` are equal where Go's are. |
| e63d405a40, 7648005bff, 7d33cb4557 | The lookups that `modern-go/reflect2` makes into Go's runtime are answered, so json-iterator's `Marshal` runs. |
| ffd487c698 | A goroutine started from a `reflect.MakeFunc` function can block. |
| 5273b5ae2a | A pointer field stored through its view as another pointer type reaches the variable; protobuf's messages marshal and merge. |
| ade650d83b | The pointer word of a nil map or channel reads as nil. |
| b26d8ad306, d750d25c4e | A store through a converted pointer that cannot reach the variable is warned about in more places. |
| 9ea0cfcc80 | `reflect.NewAt` of a nil pointer is nil; a log after a finished test no longer ends the run. |
| f139b583d3 | A struct found by an offset is found while any pointer to it lives. |
| df35d1e67d | Two more stores through a slice or string header that would be lost are warned about. |
| ea9e72757e | json-iterator runs over reflect2 as published; one word of an interface's header can be stored alone; `reflect.Copy` of overlapping slices. |
| fd81780db4 | `reflect.NewAt` finds the variable a carried pointer came from, so protobuf messages held by value keep their fields. |
| 955d960a02 | `runtime.Caller` gives the line of a call through a func value. |
| 1a4c73910b | `reflect`: an interface type implements, and is assignable and convertible to, another interface whose methods it has. |
| 9728fb225f | `reflect`'s `FieldByNameFunc` finds a field, where it always panicked. |
| 9553e509f5 | An `unsafe.Pointer` read out of a variable of a type defined over `uintptr` is the variable's value, not its address. |
| 94a0ae729c | `reflect.Select` receives from and sends to a channel of a defined type, where it took it for a nil channel; `PkgPath` of an unnamed struct type is empty. |
| f7286b9dca | `Slice` and `Slice3` of a `reflect.Value` keep a defined slice type. |
| 099e241476 | A pointer stored in the data word of an interface's header is read under the type in its other word, as gopher-lua does for its numbers. |
| 18d66e199d | Two generic types with a method of one name keep their own channel directions and array lengths in the method's type. |
| c625a20a92 | `reflect.ValueOf(t).Pointer()` of a type is a number of that type alone, which ugorji/go/codec keys its functions by. |
| c218f63bc5 | The two words of an interface variable can be read through `(*[2]uintptr)(unsafe.Pointer(&i))`, as zerolog does to find a nil pointer in it. |
| c2699e311a | A promoted method and a method expression carry the array lengths of their parameters and results to `reflect`; `net/rpc` calls such a method. |
| 2c3b0f471f | `reflect` keeps the direction of a channel type given by itself, and gives and takes one-way channels as Go does. |
| 708643200f | A pointer variable's word is refused by name through a number of its address, and a number of plain storage is read and written as before. |
| adc9213538 | `reflect.StructOf` takes a field of an unexported type of any package. |
| 48f1be8453 | A `reflect.Value` that holds an interface is assigned, sent, passed and converted by its declared type. |
| 7546a732ca | A type defined over a named array type has that type's length |
| 80385dd4c6 | `reflect` refuses to convert or assign the value of a field to a struct with that one field. |
| dfce1a75fd | A type over a defined slice, map, channel or pointer of arrays keeps their length. |
| 5f95e81316 | `reflect.DeepEqual` of two pointers to one element is true, also where the element holds a func, as each used protobuf message does. |

### Go's order of evaluation

| Merge | Change |
|---|---|
| 6ac2b1d71f | Where a call in a statement can change a variable read to its left, the statement's calls run first and the plain operands are read after them, as Go's compiler does. |
| 10de31bba7 | A call whose results spread into another call runs in Go's order: calls written to its left first, inside `&&` and <code>&#124;&#124;</code> only when reached; it now converts in switch tags, type-switch guards and `go` and `defer` arguments. |
| 56dfefdb8b | A method value is evaluated in Go's order with the calls around it, and a deferred or spawned promoted method copies its receiver's arrays. |
| 41f1f7c193 | `x, y := f(), g()` stores `x` only after `g` has run, when a closure or a pointer reaches `x`. |
| d0b77c68ea | The callee is evaluated before its arguments, and a range clause's targets are evaluated and assigned in Go's order. |
| 071db31282 | A range clause that assigns a map element stores under its own key. |
| fdccea9499 | Map literal entries, multi-value calls, comma-ok forms, slice conversions and a `switch` over an array read their operands when Go does. |
| 21a8fa2709 | A `:=` that reuses a variable stores after reads through a field, a slice and a type parameter too; `&Count` of a dot-imported variable is that variable's address. |
| 2916b65899 | Two calls whose results each spread into another call, in one statement, keep what stands to their left ahead of them. |
| 51dff95b05 | A deferred or `go` call of sixteen arguments or more takes its receiver and arguments when the statement runs, and builds at any number. |
| a5a2c3a143 | A `defer` or `go` statement runs a value receiver before an argument's spread call. |
| 438428dbf1 | `defer s[i].Flush()` and `go s[i].Flush()`, `Flush` a pointer method promoted through an embedded struct, with a result or a variadic, use the element of the statement, not that of the time the call runs. |

### Generic code

| Merge | Change |
|---|---|
| bcc8d85081 | The pointer-method constraint idiom (`func F[T any, PT interface{ *T; M() }]`) converts and runs; four uses are refused by name. |
| dc23d64667 | Constraints built from named terms (<code>interface{ Integer &#124; Float }</code>) are read through those terms; numeric conversions into named numeric types compile; a constant takes the type of a parameter that admits complex types, and `GO2CS2018` refuses the one form of constraint where it would have compared false. |
| d736e32520, e278c8ca71 | A `~string` constraint, also beside a method, compiles and runs; `min` and `max` of three or more values compile. |
| a92536875c | A type parameter constrained to a channel type converts: send, receive, close, range, `len`, `cap`, `make` and nil comparison. |
| e24bf2bb49 | A union constraint holding `bool` compiles. |
| 3036fb7bb4 | A constraint mixing type terms and methods compiles. |
| fcd7945088 | A type-parameter value converted to an interface its constraint does not embed compiles and works. |
| dc8e5a33b1 | A type assertion to an instantiated generic interface answers by method set, also under Native AOT. |
| 4f1c748952 | `case T:` in a type switch matches by method set; `T.String` method expressions and float conversions of numeric type parameters compile. |
| f22961960c | The zero value of a type parameter whose type argument is an unnamed array panics by name where it built a length-0 array, and `GO2CS2019` warns at the instantiation site; named array results and `maps.Equal` over arrays work. |
| e9cad4647a, 2183bd9392, 0680af45b6, 354ce40c3f, c34bf7ae9f, 5635e9eb20 | A named constraint over another type parameter, a generic pointer type implementing a generic interface twice, a generic struct embedding an interface it satisfies, generic structs embedded two levels down, a slice bound of an integer type parameter, and a local reusing a type parameter's name compile. |
| b087c7ef4d, c0255fbd8b, 1aac862b9a, e34b244253, 64664645a2, 22fb26a6a3, a223633873, eb7f695fe0, 2112006baf, 8eb084e70f, f809f3e3fc | A constraint with methods converts in more places: beside `comparable` or a type term, across packages, with a pointer type argument, and through a method value. |
| ea7967e4ca | A generic function returns a plain type as an interface over its own type parameter. |
| f531436780 | Method constraints take pointers and other packages' types in more forms, and types declared in a generic function have Go's names. |
| af6e24fd92, d605729462 | A func type or another package's value type meets a method constraint, and a constraint may hold both an operator's types and a method. |
| 4f8ead52d6, 32a5059d90, d413f567ee, 171100f60d, b68315fb87, 854c452b95, cb351cf2ce, 58ab254124, 648a4b4cc1, 796b58bd5b, ae429999a1 | A type parameter whose types are pointers converts to and from the pointer, compares with `nil`, is dereferenced and indexed, and is stored as an interface. |
| 06841ac614, 9931fb811c, 5b2426038e, 1adaa8f485 | A constraint on a slice or map of the package's own type, a literal of a type parameter's type, a constant for a parameter that admits complex numbers, and a write into a nested map of a type parameter build. |
| eec8af7dba, 3943f47859, dbc99f5d41 | A type defined over an instantiated generic type builds, and so does a generic type declared inside a function. |
| de1431e9d6 | A generic struct may hold an unnamed struct over its type parameters. |
| 769f22f3a7, 315c35e86c, 60599606c3, 8202f950ae | Generic func types with methods, string literals passed to a generic interface's method, and structs converted to a closed generic interface build. |
| aedccae346, 5f55437d4e, 44a5cd2433, cde1c07b94, 082f08ecce | A func type declared in a function may name itself, `nil` converts to a func type, and generic functions called with written type arguments build under a method constraint. |
| e8ef89dacc | A type defined over an instantiated generic interface is the interface it names. |
| 1a753396e3 | A conversion between two struct types where one is generic builds, and one between two types over `unsafe.Pointer`. |
| 954221580a | A generic Go type named like a generic .NET type builds. |
| 1dfc83960f, e1a794937c | Blank receivers and method type parameters, and `T(string)` for a type parameter over `string` and `[]byte`, build. |
| c8d43a99e6, 98fd598d11 | A type parameter whose constraint mixes a func type with a method or another kind of type, and a generic type defined over a named interface, are refused by name: `GO2CS2025` and `GO2CS2024`. |
| e0e27d621f, 81ea06f419 | A type parameter constrained to a func type converts, and a struct viewed through `unsafe.Pointer` as a type defined over it shares its fields: ginkgo v2 and samber/lo's `it` run. |
| ec41f18d75, 418a325517 | Another package's generic function takes a value of a third package's type where its body makes a slice, a map or a channel of it, and as a func value. |
| 579ba5b5ef, 72593acdce | An array reached through a type parameter in a slice, an array or a map has Go's length. |
| 87e087af87 | A generic type defined over a struct satisfies the interfaces its embedded fields give it. |
| 57599d4ac8 | Another package's generic function that reads its value through `unsafe` gets the value. |
| 5227d3cf62 | A map of another package's type in a defined slice keeps its name inside a generic type or a func type. |
| 97d9d94305 | A value handed on to a generic that uses `unsafe` and to one that does not; `unsafe` dot-imported or renamed. |
| ceb8cd83ba, 137a005de3 | A type parameter is handed on to another package's generic function whose constraint is spelled another way. |
| 92d23d1141 | A generic type builds at a value whose method returns the value's own type, in every package that names it. |
| c7838e1d85 | A pointer to a generic type that takes witnesses can be the type argument of another such type: `antlr` and `cel-go` convert and run. |
| 7d897529aa | An exported alias of a generic type makes its unexported type argument public, so an importer's witness can name it. |
| c366e4674e | An `unsafe.Pointer` given to a type parameter passes as itself. |
| d62f7e9f12 | More generic code from Go's own test programs builds: type literals as constraints, constraints over two parameters, an interface as a type argument, defined pointers to arrays. |
| a6a3e1af1e | `var v E = a` in generic code takes the value at once, also for a variable whose address is taken. |
| 5a7b89aa3f | A constraint's method may take or give a func or a map over another package's types, such as `WithTx(ctx, func(context.Context) error)`; the package did not build. |

### Code that failed to compile

| Merge | Change |
|---|---|
| 500ee417d5, 56c2222534, 5621837295 | `&p` of a pointer parameter or receiver, `any(p)`, `interface{}(p)` and `PP(p)` compile; a pointer method on a named func type compiles, whether its receiver has a name or not. |
| 4129024a67 | The address of an array element reached through a slice element, a pointer or a boxed variable compiles. |
| f57d44637f | A method value taken in a function literal, with its receiver through a pointer, compiles. |
| 3c98da4150, 5f116351bf | Func-valued tuple results, and func results spread into parameters of another func type, compile. |
| 0b6295683d, b41f41814c, 027815b1d0 | A struct value-embedding another package's struct converted to an interface through a pointer, an interface promoted through an alias, and a defined type over a named interface compile. |
| 8ece076f79, 3cedb5e773 | A defined string type compared with an untyped string constant, and a named untyped constant given to a defined float type, compile. |
| beb10acc62 | A pointer type written through an alias is read as a pointer everywhere. |
| b0bd159e8f, 95d1f4b605 | `break L` out of a labeled `select`, and `f(nil...)`, compile. |
| 3f127a36b7, 8625f3cd13, 6d0ca4a2c7, 08438e2244, f3fd95b5fa | Type switches: a binding whose address is taken, a lone `case nil:` arm, array labels of different lengths, constant labels under an interface tag, and a method value beside a named func type convert as Go reads them. |
| f8b40575c3 | Converted code no longer raises C# warnings CS0649, CS8778 or CS0108. |
| a2a5042679 | An import named like a .NET type, and a generic struct that embeds a generic func type, build; tracebacks print Go's name of a renamed function. |
| 642447cfa5 | A function literal in a loop's condition or post, or in the tag of a `switch`, uses the right variables. |
| 588cd39061 | An array that another package's struct holds inline reads as a value. |
| a6556cb723 | An unexported alias, an alias through a renamed import, two packages of one name and a package named with a C# keyword resolve. |
| 7984884321, ac830bada0, 6d18bc2d49, 531ef25021, 54dd3aeb31, e60cd97174, 986a7f8f84 | A method promoted through several embeds, another package's or a generic struct among them, is found where Go finds it. |
| a1e78e2371, 7910b1b70c, e24b347b52, a2cf14d2c0, 1e88c09b99, fac938cdba | A type defined over a struct has the promoted fields and methods of that struct's embeds, and their addresses. |
| ee73d36717, fe0c6a7064, fcef38855e, bf1eaecabd, ac82ac44ee | Structs, interfaces and packages that share a name work together: an embed named like its struct, and two packages' types of one name converted to one interface. |
| a8e374c164, 5d838e14b8, 15dbc00d10, 46365a2686, 4cd3e57333 | A type meets another package's unexported methods through an embed; embeds through an alias, and pointer embeds of unexported types, promote their methods; a method value past such an embed is `GO2CS2026`. |
| 74a328bc4e | A variadic method promoted from an embedded interface takes a list of values. |
| 83b725b51b, 58d60cbfff, 04a55a542e, ca8a14a2e8 | A partly hidden embedded interface, interfaces that share a method, and an interface value of one type in a field of another compile. |
| 71b9948488 | A struct that embeds a defined func type has the func type's methods. |
| 12fd2cfe25 | Two methods or functions with one name and parameter list, called with the same string literal, each reach their own callee. |
| bf3965fa1d, a161f09a5e, 522fcaf005, 8a23070ac9, 38ea1d7607, 23aeeb1f0b, fd6876d161 | Types defined over aliases, arrays, channels, pointers and chains of defined types convert to, from and beside the type below them; `GO2CS2023` refuses another package's func or struct alias. |
| 24d847d71f, 364fcf9065, 4695c6b11c | An unexported type as the type argument of an exported field, a type in parentheses and a type named `_` compile. |
| 1e248c6624, 07eb49e4d8, 2726de2740, 191f471ca4, 747aa6032e, 6741156d87 | `defer` and `go` take pointer methods that return values, promoted methods, func literals as arguments, `*p` of a parameter and `println()`. |
| 7831bc1e5b, 09312b7f9f, 8f65c7b676 | A `select` case receives into a pointer parameter or a variable of another type. |
| 6c373a4ac8, 085d3cc4f8, 469e9ce15a, 81d43ff210, 74ce2b2ee1, 90bb4f90e4, 7c3420541f | Strings: a multi-line literal beside a defined string type, a slice of a literal, a `switch` on a literal, and conversions of integers and named slices. |
| 6a504892e0, 88ae85181e, e5485322aa, fed10a4c54, b2290eb53d, 9c17d75c42 | An `int64` index behind an array pointer, a negative constant beside a bitwise operator, a func literal in a case label or compared with `nil`, and `len` of an array behind a nil pointer compile. |
| a15f64d6a5, 4677442861, fe00f3d218, 97971c53cb, c767613576, 4daf841fc4, ecb890d8d5, 7639b905dd | Anonymous structs and interfaces compile in more positions: ranged over, promoted, under func types, and in assertions. |
| 576708cd0b, 7b54870bae, b3d25e8281 | A type defined over another package's named slice or map is a slice or map, and one over a struct with a field named `Value` compiles. |
| abcb57478d, 6628771030 | A struct that reaches itself through a slice or map field loads in .NET; a cycle through a generic type of the package's own is refused by name, `GO2CS2021`. |
| 7decec8714, 09f9d93674, 092b1a9009 | Interfaces embedded through an alias, and unexported interfaces embedded in an exported one, compile. |
| c0b85912d5, ec4dc90884, f8a2d4360b, 14023163ed, 0048841771, 4f08dfb85d, 8d471e708f, 4a49d3a7de, 8500dcd96f | Names that meet a C# keyword, a .NET class or a namespace compile, in embeds, aliases and package paths. |
| 06d7edb82e, 4b89b37265 | A pointer method is called on an array element behind a pointer, and on an embedded struct without fields. |
| f3bee4768f, a561c7f6f6, f27a442992, 58a48dbdea, 067da3fa68, 8896c59ffe, 1117819fa2 | A func literal that returns a struct as an interface, a package variable of a func type set from a function, nested type switches, a comma-ok form in parentheses, and typed constant keys in a slice literal compile. |
| c7552d2cbd | `[]*Box[T]{ {V: x} }` in a generic function no longer crashes the converter. |
| d2dd5da599, 5b815d3433, 99fb72ac2f, 70384c8e8b, 2e62754fb8, a3ee63d387 | A package at a module's root named unlike the module, a package below a command's directory, and names that meet C#'s `Main` or a directory's name build. |
| bc5b1a7b25 | A type Go itself could not check is refused by name, with its cause. |
| a1a01918bd | A defined slice of maps that hold another package's type builds, and so does a field named as its struct. |
| 88fba2c6b9 | A method that a struct promotes from another package's type is written once, where a second embedded struct made it twice. |
| 2f33d3e550 | A package whose only tests are an external package with a generic test function builds. |
| b77d7385a1 | Type parameters, locals and type switch variables named like a predeclared name; a name whose first letter has no case is unexported. |
| bb7f300737 | A `:=` of several values can give a pointer parameter a new pointer. |
| d9da54f604 | A function literal that returns a call's results states its declared result types. |
| 1476c85aa1 | Two imported packages with one name each keep their own types. |
| 331c528f7e | A blank name beside another in a `for` clause builds. |
| 68769dc714 | grpc's test projects compile: two packages of one name that no file imports are told apart, and four smaller causes. |
| 74f3416807 | A struct declared in a function promotes the methods of an interface below its embed when the embedded struct has one of them itself. |
| b92a06feba | A struct that embeds a pointer to a struct named like the interface below it, as miekg/dns's `Transfer` does, has the interface's methods. |
| 6a445f188d | A type defined over an array of pointers builds when the struct they point at holds an array. |
| 9da72a6efc | Arithmetic around a shift by a named constant takes the type of the place it is stored in; a loop whose condition takes the address of its variable builds; an import named `any`, `array` or `slice` builds; two packages of one name with types of one name can both be passed as an interface, also when one is the standard library's. |
| 7d974abfd7 | `defer close(c)` and `go close(c)` with a defined channel type build. |
| d91601a0bd | Two packages of one name that each have a type of one name are told apart when a pointer becomes an interface, as in the AWS SDK for Go v2. |
| ca098518bb, ed40ba5efd | A defined slice of variadic functions builds, and so does an `append` to it, as in hashicorp/go-hclog; a function literal passed for a generic function type gives the type argument, as in cenkalti/backoff v5. |
| f783c27ab0 | A variable whose type comes from a package that the file does not import, such as `url := *req.URL`, builds beside an import of `net`. |
| 250d35f1ac | `x &^ (1<<3 - 1)` with a `uint64` builds, and so does a `switch` over a concrete value with a label of an interface type. |
| 0f0c78bd87 | A string literal passed to a `...any` method of an interface value that comes from a field builds; a type that two packages of one name both have is named in full beside one of Go's `go/` packages. |
| 9a4b37c789 | A conversion to another package's type builds beside a type of the same name in your package. |
| de5ce7e3da, 84bc0bf84d | A type defined over a struct named `file`, `required`, `scoped` or `await` has its fields; a package variable named by a C# keyword builds with a large value. |
| 076d229289 | Joined string constants build as a value of your own string type in a tuple, among several results and as a later value of a `...T` parameter. |
| d355b52c68 | `f(&*p)`, `defer h.set(false)` for your own bool type, a mask of a constant past 64 bits as a shift count, and an unnamed type shared by an unexported variable and an exported type build. |
| c9fc399560, a329f678ad, 0b2a425ee2 | Conversions between structs with several unnamed struct fields, a method promoted through a generic embedded struct behind an interface, and a type defined over another package's array type build. |
| ec2d008234 | A module with a vendor folder or a `replace` to a fork converts with `-recurse`. |
| 3d381ee1d3, af592a8777 | A package path that begins like a nearer namespace, and a view of another package's slice type through a pointer, build. |
| 0274adc644 | A conversion between two struct types that are both defined over a third one builds. |
| be4bbb194e | A variadic parameter named like the package of its element's type builds. |
| 6516d714ed, bea68ffd47 | A generic function under another package's constraint of methods and a pointer converts; `package_info.cs` imports each package that its generic clauses name. |
| 358ce43642, 73f77c976d, 73e1790a84 | google/go-github and 42wim/httpsig convert: the address of an unnamed struct literal in a generic call with written type arguments, an import path element that starts with a digit, a pointer method promoted from another package's empty struct. |
| c528fa868f, 88cd0c7c07 | A type defined over another defined channel type is a channel; a Go type may be called `System` or `Microsoft`. |
| ac1ed61cdb | Eight functions of Go's runtime that modules pull by name with `//go:linkname` have bodies: `memhash`, `strhash`, `nanotime`, `cputicks`, `memmove`, `memclrNoHeapPointers`, `mallocgc` for bytes, `throw`. |
| f16f7c818b | A type of a package named `builtin` or `slice`, stored in an interface, builds; `nats.go` runs. |
| 15dfc32d7b | A type defined over another package's array type converts to and from the unnamed array, and an element literal may leave it out. |
| 1876e49179 | `defer s.push(5 << 1)` and `go s.name("a" + "b")`, a method with an expression of constants, build. |
| 5e7fbedfc9, fcfc2d7103, c809dbc272 | One unnamed struct type in two unexported structs is one type (`go-openapi/spec`); a struct converts through another package's chain below a generic type; a generic func type with methods meets an interface. |
| 47fbf3184a | A promoted interface method whose name is a C# keyword is called through a pointer's adapter. |
| fd43e0aad4 | A `defer` or `go` statement takes its copies of captured variables before the calls that read them. |
| 4b39305d5d | A type parameter of `string` and `[]rune` converts to `[]rune` and to `string`. |
| a222bcfcc4 | Joined string literals, and one in parentheses, convert to a defined byte or rune slice. |
| a6c17b39aa | A sign before a quotient of float constants folds where an integer is wanted. |
| e2ae9a6bc4 | An unnamed struct type given to an exported generic type is public. |
| 0be4dbf7b2, 538f8eddc1 | A package's own type may have the name of an alias it imports, or of a package beside it. |
| c4afa7000b | A struct value moves into and out of another package's unnamed struct type. |
| 32653f9680 | A field may have its struct's name where other types are defined over the struct, a func type may be called `Equals`, and an alias may nest a type defined over an interface. |
| cb7e889846 | Seven small forms: func literals with results in `defer` and `go`, names that hide packages and variables, and others. |
| 738cdcdb67 | A sliced string literal, joined or in parentheses, spreads into `append`. |
| db70e38903 | A pointer parameter named like an imported package can be assigned again. |
| 245cb1be1b | A variable of an unnamed struct type is given to an interface above its declaration, or in another file. |
| 0b4e194d01 | `[]unsafe.Pointer(nil)` builds. |
| 5a4fa45981 | A variable declared behind a label builds beside one of the same name in an earlier block. |
| 164d4454d9 | A method promoted from an embedded generic type stays public where a type argument is another package's (lazygit). |
| 9e536278bb | An unnamed interface in `make`, `new` or `append`; an alias in a package named like a C# keyword; a folder named like a predeclared type. |
| 2b60f7f012 | A type parameter may be named like a C# keyword or a name of the runtime. |
| f8fded2a33 | A method is reached through an embedded struct that embeds a type of its own name. |
| e33a0eb1af | An array key of combined constants, and a pointer under a constraint that is an alias. |
| 25fb8ab4f2 | A type over another package's struct with arrays and no exported field builds; the Caddy web server serves as in Go. |
| 61937c67d5 | A struct without an array converts to and from a type parameter over struct types, as the Azure SDK does. |
| 1047c9dba0 | A struct that embeds `testing.TB` builds, as a test double or ginkgo has it (broken only between releases). |
| 9de62e9938 | A struct that embeds one struct of another package by two names, an alias and its own, builds. |
| 667d55e5e1 | A method of an interface embedded one struct down, called through a pointer, `p.Who()` with `struct{ E; n Namer }` and `type E struct{ Namer }`, builds beside an ordinary field of that interface. |
| dd456d534a | A deferred or spawned pointer method on a variable whose type is an alias, `type Buf = bytes.Buffer` with `defer b.Reset()`, builds. |

### Code that reads closer to Go

| Merge | Change |
|---|---|
| 29aa53015f | A function with `defer` opens its frame on the signature line, and each lowered `defer` carries the Go statement as a comment. |
| e35b87f835 | `var c, python, java bool` is one C# declaration. |
| fb2526882a, 356c633636 | `for v := range seq` over an iterator function is a direct call of the iterator with the loop body as its `yield`, as Go's compiler lowers it, where it ran the iterator on a second stack; a loop body that defers, parks, recovers or leaves by a non-local jump keeps the earlier form. |
| 8d1c616466 | golib's internal helpers are called as `builtin.<name>`, so a Go declaration with the same name (`tmpstring`, `len`) cannot capture the converter's own call. |

### cgo

| Merge | Change |
|---|---|
| 299d32d798 | C functions and variables a cgo preamble defines are compiled into a side-built library and called. A package's `#cgo` flags are held to the go command's allowed list, and on Windows the side library loads none of its dependents from the current directory. |
| ca3af91e62 | A package's own `.c` and `.s` files are compiled; warning `GO2CS2017` names the files the go command links and the conversion does not. |
| f72cb41c75 | On Windows, a bound C library's dependents are never loaded from the current directory or `PATH`. |
| 412d698677 | An `//export`ed Go function can be called back from C on the same thread. |
| ca855400f3 | `C.x` and `&C.x` read and write a C global variable in place. |
| ee5f90adc4, 6e69ce74ac | `-cgo` combines with `-tests` for one package; the new option `-cgo-removals-dry-run`; a Go struct viewed as a C struct crosses as an image. |
| cb868cba55, bddb992e0c, d229e5d09f, 1eb5b3e0cb, 15ae6a7535, 43bc309020 | More of C's memory crosses: a Go pointer as `void*`, `char**` out-parameters, values pinned with `runtime.Pinner`, arrays of C pointers, C structs holding pointer words, elements of Go slices of C structs, `void *` struct members. |
| f5862b0ac1, 92d334becb, 5c0f578b22 | github.com/mattn/go-sqlite3 converts and compiles, with an undefined C name refused at conversion on every target; `-tests` builds a cgo package's test host. |
| 9a48dbc8cb | A cgo package's NuGet pack includes `osx-arm64`. |

### Windows and Native AOT

| Merge | Change |
|---|---|
| 4385f03f0c | A windows/amd64 system call goes through Go's calling shape: a float result is returned, up to 42 arguments pass, a Native AOT program built with Control Flow Guard checks the target, and a call block that is not on the thread's stack is refused. |
| 23be375b13, 9a55ccbd4f | `syscall.NewCallback` binds callbacks of 0 to 16 arguments, also under Native AOT. |
| 787d62cafa | A program that handles `SIGTERM` gets Windows' grace period on console close, logoff or shutdown, and the signal is delivered. |
| 3d7aa8fbf1 | A Native AOT publish turns identical-method folding off by default: it publishes several times faster, and the executable is larger. `IlcFoldIdenticalMethodBodies=true` restores it. |
| d093136bab | A Native AOT publish writes no native debug symbols by default; `NativeDebugSymbols=true` restores them. |
| eb88fc75e0 | An assertion to a func type trims cleanly under Native AOT. |
| a226d2683b | `append` and reslicing take an in-place fast path. |
| 41835629f9 | Under Native AOT, converting a function to a defined func type no longer uses reflection, which made it many times slower. |
| 03d80f5e2c, 90907fc9d0, 5300057255, 31011ffc11, 3c00a851ac | Under Native AOT, decoding into maps of structs, `reflect.DeepEqual`, `reflect.SliceAt`, `reflect.FuncOf` and `reflect.MakeFunc` work or are refused by name. |
| 9a70570f70 | Under Native AOT, `reflect.ValueOf(f).Pointer()` is one number for one function. |
| fb8b477924 | A Native AOT publish turns concurrent garbage collection off by default; `ConcurrentGarbageCollection=true` restores it. |
| 826f66143c | A Native AOT publish in the folder of a `-recurse=nuget` program no longer stops on its libraries. |
| 47a0ac9e6d, 9efef28fd1 | On Windows, a program that uses its own I/O completion port, as fsnotify v1.10 does, runs. With fsnotify v1.9 or older, update it first ([why](../KnownIssues.md#on-windows-fsnotify-v19-or-older-stops-at-its-first-event)). |
| d0591b0e3f | Under Native AOT, `reflect.NewAt` and `Value.Convert` work for a pair of pointer types known only at run time. |
| 116a18f704 | A Native AOT program starts sooner: its start no longer searches a large package of go2cs' own for methods. |
| 0390b0fd59 | `errors.Is` and `reflect` work a type's kind out once. |

### Goroutines on a pool of threads (M:N, experimental)

| Merge | Change |
|---|---|
| 22884b0d6e | The opt-in (`GoTwinsFor`) ships in go.lib's build files, so it works for a program converted anywhere. |
| 05bf73402a | The standard-library packages are built with their twins. |
| 30e537ff41 | The scheduler adds threads for a wait it cannot see, up to a ceiling set with `debug.SetMaxThreads` or `GO2CS_MN_MAXTHREADS`; hand-written C# that blocks in native code says so with `GoNativeCall`. |
| 639adf1cda | Each carrier thread reserves 1 GiB of stack, or what `GO2CS_GOROUTINE_STACK` says. |

### Platforms and the go2cs tool

| Merge | Change |
|---|---|
| 794356390d, 195544727e, 00e05ac55a | On Apple silicon the packages carry the `darwin/arm64` standard library, `-platforms darwin/arm64` is a conversion target, and the validated macOS rows were read again on that build. |
| 68d912305a, d1ae0957bc | A `-recurse` output root and a single-package conversion record their target platform, so they build the right standard library on Linux and macOS. |
| 04f29bcb20 | A standard library built for one operating system and run on another prints its warning before the fatal error. |
| 3eeac4987d, f36e08fd2f | A root staged by `deploy-core`, and `-recurse` run inside one, build. |
| 8e0b1bab73 | A go2cs built from source between releases reports a development version of the next release, and its `-recurse=nuget` refuses by name. |
| 1da6aaf25d | A conversion of a package with several files no longer crashes at random with a concurrent map write. |
| 3be8222d62 | A process that converts many packages no longer grows without bound. |
| 7d8af59808, 4126d7073c, 6fbae1bc37, f5ff7330a3 | A `-tests` host refuses `dotnet test` by name and builds by hand or in an IDE; a module's test host finds its module root; a host launched through a Windows short path starts; a run warns when Go's side cannot write its input directory. |
| a82699d6e7 | `GO2CS_CHECK_STRING_WRITES` is an opt-in check that panics when a program writes into a string's bytes. |
| 3063d7e7cc | `unsafe` views of a string's or a slice's bytes convert, and a conversion to an alias of `unsafe.Pointer` keeps its storage alive. |
| f1046a6dc7 | go.lib ships a NOTICE for the parts derived from Go. |
| e007d7015d | The source generator reads a package once, so a large package compiles in a fraction of the time. The generated code is the same. |
| 45dfee8d53, aec4a1b01c, 8eef4ff71b, 2e02c033f1 | Taking the address of one slice element, or reading a number back as a pointer, costs the same however often it is done, and is safe from several threads. |
| f203f5e06a | A long conversion run no longer keeps every converted package in memory. |
| 046c01a3e0 | Reading and writing C memory through a Go pointer takes no table lookup. |
| d1bc96ab80, d77751307b, d614ca5695 | A file go2cs cannot write or read back fails its package, and `-stdlib` then exits 1. |
| e21a1a9920, 4e5acf0540 | `-tests -recurse` converts the tests of a module's packages and names every package it could not convert. |
| 9c75d15843, 548446bdfa, abf2fa022b | Converting the same source twice writes the same interface records. |
| 1ba13b8e38 | A damaged entry in the Go build cache no longer drops stack-append buffers without a message. |
| 5a07c4d8ed, 0cd86d2acf, 75e74ccee7, 01a0e68c08, 7623bf2686, 3148e3162a, b6d7912782 | A module's converted test projects reference everything their tests import, and tests inside a package reach its unexported methods and generic types. |
| 406053caa1 | A module that requires its own version of a `golang.org/x` package gets that version, not the copy inside the standard library. |
| 39eeeb1b76, e1e1c70955 | A conversion does not depend on the directory it is started from. |
| 23d3d6226a, fd4de4ad5f | `-test-optimize` runs a module's converted tests in an optimized build. |
| 40847a0541 | The project's behavioral test programs also run on Linux on ARM. |
| 4659d1523e | The socket options of `golang.org/x/net` work on Linux and macOS. |
| 0e25cbb8b2, 63cffbafbf | A refusal by name is a Go panic that `recover` catches, except in a package's initialization. |
| 420fce465c | Message headers and lists of buffers cross to the Linux kernel. |
| 356530b875 | A module's converted tests initialize the packages their files import before the test variables. |
| 71e6bd394c | Helpers of the runtime libraries that converted code alone uses are hidden from C# editors. |
| 4f2beb7e57 | A module's converted tests run a package's `init` that starts a goroutine and waits for it. |
| 2bd9290173 | A captured variable that nothing writes again needs no temporary in the converted code. |
| 47995ca819 | A single package converted outside the repository takes `GoTwinsFor` and the Native AOT defaults, as a module does. |
| 9ebf56a538, 050431475d | A type with thousands of methods, and a very large file, take the C# compiler minutes, where one package took about an hour. |
| f3a689ab09 | bbolt opens and writes a database: an element of an array too long for .NET is addressed in place, and writes through an array view of a byte slice are kept. `runtime.Version()` names the Go release. |

### Breaks

| Merge | Change |
|---|---|
| 58124df9a9, cb6def82a2 | A Go variadic parameter is `go.variadic<T>`, not `System.Span<T>`; `f(s...)` hands the callee the caller's slice, so its writes are kept. |
| *the 1.26.12.1 refresh* | The release ships as 1.26.12.1, built from Go 1.26.12, Go's December 2026 security release, so the break floor is 1.26.12.1. |
| d62a18c559 | A defined func type is a delegate of its own. |
| beec1e9f99 | A major-version package keeps its version in its namespace: `math/rand/v2` is `rand_package` in `go.math.rand.v2`. |
| fb2526882a | `net/http/httptest`'s `ResponseRecorder.Result` loses its `ref` form. |
| *C1's cast-store seat (claude/c1-unsafe-cast-store)* | `sync/atomic`'s `LoadPointer<T>(ж<ж<T>>)` returns `unsafe.Pointer`, where it returned `ж<T>`. |
| *P2's embed seat (claude/p2-promoted-field-depth-2)* | A promoted field Go hides behind a method has no accessor: `text/template`'s `Template` loses the property `Name`. Call `t.Name()`. |
| *SF1-NOTE1 (claude/g-sf1-note1-defgen)* | A promoted method Go hides behind a field of the same name is no longer generated: `internal/abi`'s `ArrayType`, `ChanType`, `MapType`, `PtrType` and `SliceType` lose `Elem`, `Len` and `Key`. Call through the embed (`x.Type.Elem()`). |
| 9b71871b51 | A converted Go `internal` or vendored package's assembly records its root, and warning `GO2CS0022` names hand-written C# that uses one of its types from outside it. |
| 11f0a5dde1, c7cba87148, 528c057cfa, 067cccd25e, b297ccaa5e, 93ba8fd1a3, b84fd81611 | The named-wrapper members, `Δrecord`, the `Δ` names, the numeric caster, `@new<T>()`, `text/template`'s accessors and the registry `Key`, each described in *Upgrading* above. |
| 99bd3edce4 | Interface adapters are internal to the converted package that needs them. |
| 284956fc34 | Two major versions of one module can be referenced by one program. |
| c95e42b923 | A defined pointer type, `type P *T`, is a struct, where it was a class. |
| 9549cf9361 | In C#, `new slice<T>(length, capacity)` and `make<slice<T>>(length, capacity)` panic for a capacity below the length. |
| 9931fb811c | In C#, `make<T>()` of a defined map or slice type returns a made value, where it returned nil. |
| 931429937b | An assertion to an anonymous struct type needs identical field types. |
| ae26735965 | `GO2CS2015` also refuses a Go type named `TΔshapeOf` or `TΔshapeDyn` beside a type `T`. |
| c732a36a82 | A hand-written `GoType` interface, or a struct with fields, outside a `*_package` class is error `GO2CS0023`. |
