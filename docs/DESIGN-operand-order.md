# Design: plain-path operand order

Go's specification orders only the calls, method calls, receive operations and binary logical operations of a
statement: they run in lexical left-to-right order. It leaves the order of the statement's other operands against
those calls unspecified. gc settles it the same way every time. Its order pass spills every call and receive of the
statement to a temporary first, in lexical order, and then evaluates the statement from those temporaries and the
remaining operands. Under gc every plain operand is read after every call of its statement. gc's ordered set is
wider than calls and receives: a set of EARLY forms (below) also runs at its lexical place among the calls.

C# evaluates operands strictly left to right. Where a call writes something an operand to its left reads, the
converted program reads the old value and gc's program reads the new one:

```go
fmt.Println("param-later-arg", readWith(pp, <-kc))   // a goroutine sets pp before it sends on kc
```

gc prints `param-later-arg 1405`: the receive runs, then `pp` is read and holds the goroutine's value. Read left to
right, `pp` is read before the receive, which prints `1505`, and on the plain arm it is also a data race. Users see
gc's order, so the converter matches it.

## The rule

In one statement, every call or receive up to the LAST one that follows a mutable read moves, in lexical order, into
a statement prelude, and so does every early form before that call. The reads stay where they are:

```csharp
var evalᴛ1 = ᐸꟷ(kc);
fmt.Println("param-later-arg"u8, readWith(ref (pp).DerefOrNull(), evalᴛ1));
```

Moving every call up to the last one that matters, not just that one, keeps the calls' own order, which the
specification does fix. A statement where no mutable read precedes a call emits exactly as before.

A read that sits inside an earlier call or early form does not count: it is evaluated when that unit runs, which is
before the later call in both orders. `two(f(g), mut())` is left alone, and so is `fmt.Sprintf("%v %d", h.got == 1,
next())`, whose comparison is boxed early.

## The early forms

Measured at go1.26.11 with `go run`, one row per form, each in a typed and a boxed context. These run at their lexical
place among the calls, reading their own operands then:

- the builtins `len`, `cap`, `append`, `min`, `max`, `make`, `real`, `imag`, `complex` and `copy`, and `new(x)` of a value;
- a conversion from a string to `[]byte` or `[]rune`;
- a type assertion `x.(T)`, unless `T` is one pointer wide (a pointer, a map, a channel, a func): `x.(*T)` is read after;
- a slice expression `s[i:j]`, and each of its bounds except a bare variable: in `s.text[s.pos-1 : s.scan()]` Go reads
  `s.pos` before the scan and `s.text` after it. A bound that no call of the slice expression follows takes no temp;
- an `&&` or `||`, as one unit, whether it holds a call or not;
- a map literal: gc evaluates its elements in place, at the literal's own position among the calls, so the literal
  is one unit. One that holds a call is an ordered call, as an `&&` that holds one is; one that reads a mutable operand
  is an early form. `fmt.Println(g, map[string]int{"k": g}["k"], mut())` prints the new `g`, then the old one. Inside
  a literal that holds a call each entry is the statement `m[k] = v`, in order: `map[int]int{g: mut()}` stores under the
  new `g`. Where an entry reads an operand ahead of its own call, the walk opens the literal (`walkMapEntries`);
- the key of a map index, read or stored, by the map's type and the key's form: `m[pt{g, g}]`, `m[g+1]` with an `any` or
  float key or an element over 128 bytes, and any one-word struct or array key are copied; `m[s]` and `m[g]` with a
  string or integer key are not. The map itself is read after the calls. A map index whose key is `string(b)` for a
  byte slice, alone or in a literal, runs whole at its place. That is for a lookup: the element that `m[string(b)] += f()`
  updates is read after the calls as any other, and is the statement's target, so it never moves (`walkUpdated`; OperandOrderAssign,
  `updatebytes.go`);
- an operand of `==` or `!=` over structs or arrays that is not addressable (`pt{g, g} == p`, `m[k] == p`). gc
  runs both sides first, their calls included, and then copies: `m[k] == f()` reads `m[k]` after `f`, and before a call
  that follows the comparison;
- a value boxed to an interface that is not addressable and that gc boxes by address: a `bool`, a one-byte integer, a
  complex number, a pointer, a struct or an array. A call's argument, `append`'s too, a literal's element, an assignment,
  a result, a sent value, `any(x)` and the concrete side of `i == x` all box. `append` converts to the slice's element, and
  not at all with a spread; a `return` in a func literal converts to the literal's results, not the enclosing function's. `fmt.Println(g, g > 1, mut())` prints the old
  comparison and the new `g`. An `int`, a `float64`, a string and a slice go to the runtime by value and are read after
  the calls, and so is an addressable value of any type; a map element and a string's byte are not addressable.

The list follows `cmd/compile/internal/walk/order.go` at go1.26.12 case by case (`operandCopies.go` names each case).

An early form never makes a call move. When a call moves ahead of it, it moves too, in order, as its own temp, which
holds the value before boxing (`var evalᴛ1 = g > 1;`). Every other conversion, builtin and boxed value is transparent:
its operands are read after the calls. A constant reads nothing and never moves.

## What counts as a mutable read

A read is mutable when a call of the same statement can write what it reads (`operandIsMutable` in
`src/go2cs/operandOrder.go`):

- a package-level variable;
- a local variable, parameter or result whose address is taken: `&x`, a pointer-method call or method value on a value
  `x`, or slicing an array `x`. The converter's heap-escape set is not consulted: it also holds locals boxed for
  reasons no call can observe;
- a local variable or parameter that a func literal captures and something writes after its declaration, in the literal
  or outside it (`go func() { use(x, <-done) }(); x = b; done <- 1` reads `b`): `=`, `op=`, `++`, `--`, a `:=` that
  reuses it, a `range` or `select` clause that assigns it, a store to a field or an array element of it, or the next
  pass of a `range` in a file of Go before 1.22. A captured named result counts, since `return` writes it;
- a dereference `*p`;
- a field reached through a pointer, or a field of an operand that is itself mutable;
- an element of a slice or a map, or of an array behind a pointer;
- an array or string element whose base or index is mutable, and a slice expression with a mutable part.

An element of a composite literal is not a mutable read, since no call can write a value that does not exist yet;
only its index can be one.

**A plain local is never a mutable read**, and the reason matters. It is not that a call cannot reach it. It is that
no call can WRITE it: a local that is neither captured nor address-taken can be changed only by the statement's own
assignments, which run after its operands are evaluated, and a captured one that nothing writes never changes at all. Its read is therefore the same in either order, and the
difference is unobservable. That is the owner's rule for this class (2026-10-16): leave alone what no program can
observe. It is also what keeps the footprint narrow. The common statement `x := f(a, g(b))` over plain locals is
untouched.

**A receiver that can panic counts as a read too**, though no call writes it. gc finds the receiver of `w.part.m(f())`,
the address in `use(&w.part, f())` and the receiver of the method value in `use(w.part.m, f())` after the statement's
calls, and panics there where `w` is nil or an index is out of range. So `f` moves ahead (`receiverPathCanPanic`,
`addressCanPanic`, `methodValueBindsLate` in `src/go2cs/nilReceiverOrder.go`). It does not move where
the pointer cannot be nil: nothing assigns the variable after its declaration, and it was declared as `&T{...}` or
`new(T)`, or a statement that always runs before this one went through it (`pointerCanBeNil`). A receiver that is itself a
call, an assertion or a literal runs at its place, ahead of the arguments. The func value `w.f` of a call `w.f(g())` is not
a receiver: it stays ahead of its arguments.

**A method value that becomes an interface value is an early form**, as `&w.part` is. gc converts it at its place (`OCONVIFACE`
in order.go copies a value that is not addressable and boxes by address), so in `variadic(w.part.m, f())` a nil `w` panics
before `f` runs, and `[]any{c.v, c.Inc()}` holds the `c` from before `Inc` (`walkBoxedMethodValue` in
`src/go2cs/operandCopies.go`). Where another read moves the later call ahead, the method value moves with it, in its turn
(`hoistBoxedCopies`).

## What is never moved

- The right operand of `&&` or `||` on its own: it runs only after the left one. An `&&` or `||` that holds a
  call moves whole or not at all, so its short circuit stands. The operand that runs first is the exception: it always
  runs, so where the `&&` is all the statement has, its calls move as they would without the `&&`
  (`if c.n == c.next() && ok`, `leftmostOrderHoists`), and elsewhere they are named inside the operand
  (`convShortCircuitLeft`).
- A func literal's body, which is another function.
- A multi-value call. The calls in its arguments move (`a, b = f(x, g())` runs `g`, then reads `x`), and so do those in
  a comma-ok form's operands (`v, ok := m[k+g()]`); the call that is the whole right side stays (`operandOrderRoot`). A
  statement with a multi-value call among its hoists keeps C#'s order. Where a target of the assignment reads something
  the call can write (`p.a, p.b = f()`), the call's results go into tuple temps first and the targets' own calls move
  ahead of it (`tupleResultsComeFirst`).

One shape meets the multi-value spread instead: a call whose one argument is a multi-value call, `pick()(g())` or
`mk().add(g())`. The spread hoists `g()`'s results into tuple temps ahead of the statement, so a callee or a receiver
that is itself a call is hoisted into the same prelude first, as `evalᴛN` (`hoistSpreadCallee`), and Go's order holds:
the function value and the receiver, then the arguments. A callee that contains a call moves too: a func value or an
interface receiver whole, `runs()[0](g())`, since gc reads it at its place, and otherwise the calls in the receiver,
`hp().p.Set(g())` (`spreadCalleeHoists`). Without a spread the same func value or interface receiver is an early form
(`earlyCallee`). A function name, a func variable and a plain receiver run nothing and stay where they are. A package-level initializer has no statement
prelude, but the spread spills there too: into a hidden static tuple field written ahead of the var, or, for a var
whose initializer runs in its init method, into a statement of that method. The callee follows it: a hidden static
field of its own, `evalᴛNʗ`, written ahead of the tuple field (static field initializers run in textual order), or a
statement ahead of the spread's in the init method.

A spread that Go may never reach cannot spill at all: the right operand of `&&` or `||` runs only when the left one
lets it, and a `case` expression only when the cases before it did not match. Hoisting there ran `g()`, and the
callee, whatever the left operand was. Such an operand is a bool, so the spread sequences inside it with var
patterns, which always match (`convShortCircuitOperand`):
`ok && (pick() is var evalᴛ1 && g() is var (ᴛ1, ᴛ2) && evalᴛ1(ᴛ1, ᴛ2))`. The prefix goes at the head of the whole
right operand, or of the case's comparison, so it runs before anything else in it; a nested `&&` or `||` opens its own
for its own right operand. It needs no statement, so a loop condition keeps its header, and a return, an argument, a
case and a package-level initializer take the same form. A spread in a left operand runs either way and keeps the
statement's prelude.
<!-- S4 short-circuit, 2026-11-30 (C2; P3's CHANGES 114135Z, COORD's ruling 120109Z): at master 4e3850f0b8 `if ok &&
     f(g())` ran g() ahead of the if, and the first S4 cut also hoisted the callee there, so `ok && pick()(g())` ran
     pick with ok false. `case pick()(g()):` and a defer argument `ok && f(g())` did not compile (CS7036). The
     census of spreads under && / || or in a case label found 0 in std (production and tests, windows, linux and
     darwin) and 0 in the behavioral corpus; the probe it was controlled on held 21. -->

The spread is also a trigger of the walk. Its results are evaluated ahead of the expression that holds them, so every
call, receive and early form the walk records before the spread moves ahead of it, in order (`operandOrderPlan`): into
the statement's prelude through `beginOperandOrder`, into an operand's or a case label's sequencing prefix as a var
pattern of its own (`beginPrefixSpreadOrder`, `(h()) is var evalᴛ1 && g() is var (ᴛ1, ᴛ2) && evalᴛ1 == f(ᴛ1, ᴛ2)`),
or into a package-level holder (`beginPackageSpreadOrder`), where only the spread moves anything. The moved unit is
parenthesized in a prefix, since C#'s `is` binds tighter than `==`, `&&` and `||`. What moves only for a spread moves
as whole units, so `newHolder().get()` stays one temp, and nothing inside the spread itself moves: the receiver of
`template.Must(template.New(n).Parse(t))` runs as part of the spread. The spread itself stays where `convExprList` puts
it, and an earlier spread among the moved units writes its results into the prelude as its unit renders, ahead of it.
The walk keeps an `&&` or `||` that holds a call, and a map literal that holds one, as one closed unit; a spread in the
left operand of the first, or anywhere in the second, still runs whenever the unit does, so with no read trigger the
plan walks again with those units opened (`spreadOrderPlan`): `h() == f(g()) && p` runs h, g, f. The right operand of
an opened `&&` or `||` stays one conditional unit, and a plan that would move it alone keeps the units closed.

A moved unit can hold a spread of its own: `k(h(), f(g()))` ahead of a second spread, a spread in another's argument,
`f(g(k(h(), f(g2()))))`, or, where a read moves it, a map literal or an `&&`. Rendered as a temp it writes its spread's
results just ahead of itself, so what it holds to the left of that spread does not run with it: those events move on
their own, ahead of the unit (`runsWithUnit`), and everything after the spread still runs with it. An `&&` or `||` with
another spread after it stays one unit for that, its right operand inside. In a statement that a read orders, the units
that hold a spread stay units too and show their events (`walkWhole`), without their reads: gc evaluates such a unit in
its place, so what it reads orders nothing else. A spread after the last call that a read moves keeps ordering what
stands before it. Where that last call is itself a spread, the call that takes its results moves with it, unless it is
the statement's own, which stays and writes the spread ahead of itself.
<!-- 2026-12-24 (C4, January): random statements of nested calls that print their order, beside go1.26.12 on linux/amd64,
     ten programs. Calls alone: 229 of 1,934 statements wrong at 464c3f097c, 0 after. With calls that write what the
     statement reads: 217 of 1,953 before, 21 after; no statement was right before and wrong after. The ones left read a
     variable beside a call inside a case label or an && operand. -->

A callee or receiver already moved this way is not hoisted again (`reusePlannedCallee` keys `(pick())` to its call's
temp), and a send's channel operand that moved needs no `chanᴛN` or `selᴛN` pin. A statement whose read trigger moves a
call past a spread (`s[idx()] + f(g())`) takes the spread into its hoists: the spread's own hoist is dropped when its
holder is hoisted too (`dropHeldSpreads`), and rendering the holder's hoist spills the spread just ahead of it, so idx,
g, f keep Go's order; any other multi-value call among the hoists keeps C#'s order. A comma-ok form whose operands hold
a spread (`v, ok := m[idx()+f(g())]`, a receive, an assertion, with `:=` or `=`) orders those operands the same way
(`commaOkOperands`), with an assignment's left side among its stores; the two-value expression itself renders once.
A spread in a switch tag has no prelude
sink live while the tag renders, and the tag renders in more than one place, so the whole tag is evaluated once into a
temp in a prelude written before the switch, the spread's results just ahead of it (`hoistSpreadTag`). A type switch's
guard operand (`switch v := wrap(g()).(type)`) takes the same hoist, and its re-binding arms read the temp. A case label
holding a spread is never a constant pattern (`f(g()) is 4` passes g's results to f as one argument): it keeps the `==`
form, which sequences the spread inside the condition (`convShortCircuitOperand`).
<!-- Left calls, 2026-11-30 (C2, COORD's GO 18:50Z): at base 39d1e8e13d `x := h() == f(g())` ran g, h, f. Census at
     go1.26.11 (calls, receives and early forms left of a spread, within the innermost && / || operand): 0 production
     sites in std on windows, linux and darwin; 2 test sites (html/template and text/template exec_test.go, tVal); 5
     behavioral sites (PlainSendOperandOrder 4, SelectSendTupleSpread 1). The read-plus-spread limit is uncensused: its
     predicate needs operandIsMutable, so its population is unmeasured.
     Switch tag, 2026-12-01 (C2; COORD 9e79cfec66 pull-in 2): `switch f(g())` and `switch h() == f(g())` failed CS7036
     at master 4e3850f0b8 and on the seat; cured by hoistSpreadTag. 0 such tags in std; SpreadCalleeOrder rows and
     TestSpreadInASwitchTagEvaluatesOnceAheadOfIt.
     Type-switch guard and tagless pattern label, 2026-12-01 (C2; P3 023347Z, COORD 024934Z): `switch v :=
     wrap(g()).(type)`, `switch wrap(g()).(type)` and `switch { case f(g()) == 4: }` failed CS7036 at 8e4d84c7cf (4 sites
     in the SpreadCalleeOrder rows); cured by the same hoist and by canUsePatternMatch refusing a label that holds a
     spread. Std population predicted 0 (each shape was a compile error) and measured by the hosted
     reconvert-footprint on three targets.
     P3 on 368e8ef81b (2026-11-30): the unparenthesized prefix unit was a silent regression (`ok && (p() && q()) ==
     fb(g())` tested only q(); `ok && cnt([]any{a == b, f(g())}) > 0` failed CS0019); the walk moved a spread's own
     receiver call (stdlib footprint 6-7 files per target, order unchanged); and a spread in an && / || left operand
     or a map literal still ran ahead of the calls to its left. All three cured on the seat, each with a row.
     Comma-ok, 2026-12-01 (C2; P3 021312Z and 045501Z, COORD 024934Z/050933Z): `v, ok := m[idx()+f(g())]`, the receive
     and the assertion (and the `=` form) ran g, idx, f at 769bb7ecd3 (Go idx, g, f); cured by commaOkOperands, four
     SpreadCalleeOrder rows and TestSpreadInACommaOkFormOrdersItsOperand. The select receive case was found beside them
     and is pinned as it is in the same test. -->

A `go` or `defer` statement whose own call is the spread (`defer pick()(g())`) takes the temp-parameter form: the tuple
is the thunk's one argument, evaluated at the statement, and the thunk spreads it when it runs. Its callee or receiver
call goes into the statement's prelude with the operand hoists (`beginSpreadCalleeOrder`), so it runs at the
statement, ahead of `g()`, as Go runs it, and not when the thunk runs. A receiver or func value that is not a call
is evaluated at the statement as well: one the thunk would read when it runs (a package-level variable, an element, a
field, a dereference) becomes the thunk's `ᴛ0` argument, `defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), gv, g(), ref ᒐ)`
(`spreadLateOperand`, `thunkCallArgs`, visitDeferStmt.go; the same in visitGoStmt.go). A local variable is copied by
the capture hoist already and keeps its form. A spread nested inside an argument (`defer use(h() == f(g()), k())`)
spills into the same prelude while the call renders, so the eager argument reads its tuple temps. The calls in the
receiver run ahead of it, whatever the receiver is (`defer mk().show(f(g()))`): the statement's own callee is no method
value, whose receiver would be copied apart (`operandOrderPlan`). A receiver or func value that a call can write is read
after the statement's calls, so the statement's own spread becomes a temp as well, `var evalᴛ1 = g();`: the thunk takes the
tuple as one value. A pointer method on an element, `defer s[i].inc(g())`, still finds the element before `g` runs.
<!-- 2026-12-24 (C4, claude/c4-day-defer-receiver-order): at 78dd6a0cd4, 19 of 182 lines of SpreadCalleeOrder (deferreceiver.go) differed
     from Go; 3,200 random functions with such receivers, spreads and stores equal Go after (before, 308 of 800 functions in two of the
     programs differed, and a third did not build). In the library, its tests and its tools: 0 such receivers and 4 own spreads, none moved. -->
<!-- Item 3, 2026-11-30 (C2; P3's pre-existing find on 368e8ef81b, COORD 214251Z): the receiver snapshot split the
     rendered call on `(ᴛ1, …)`, which a spread never renders, and the capture hoist copies locals only, so
     `defer gt.m(g()); gt = T{9}` ran m on T{9}, `defer arr[idx()].m(g())` ran idx at unwind, and `go tgo.gom(tg())`
     read tgo on the new goroutine. Census at go1.26.11: 0 production spread go/defer in std at all; 4 in tests, none
     of this shape. Guards: SpreadCalleeOrder's spreadthunk.go rows and TestSpreadThunkSnapshotsItsReceiverAndFuncValue.
     Nested argument, 2026-12-01 (P3's FOUND on 8943ac9895, COORD 232749Z): the call rendered after visitDeferStmt had
     restored v.hoistedDecls, so a spread under a binary had no sink and passed whole (CS7036 x3 in the rows); a map
     literal argument worked through its key/value context. 0 such spreads in std; TestSpreadInADeferArgumentSpillsAtTheStatement. -->
<!-- S4, 2026-11-30 (C2, COORD's GO NOW 20261130T074538Z): master 4e3850f0b8 printed g before pick and g before mk,
     and for `defer pickNote()(g())` it ran pickNote at unwind (`defer(ᴛ1 => pickNote()(ᴛ1.Item1, ᴛ1.Item2), g(), ref
     ᒐ)`); `go sendTo(ch)(g())` ran sendTo on the new goroutine. A deferred call with plain arguments was already
     right (`defer(pickNote(), one(), 2, ref ᒐ)`). Guards: TestSpreadEvaluatesACalleeOrReceiverThatCallsFirst
     (src/go2cs/spreadCalleeOrder_test.go) and the behavioral project SpreadCalleeOrder (14 of 31 lines differed from
     go at 4e3850f0b8; 31 of 31 equal after). Population at go1.26.11: 0 production sites in std on windows, linux and
     darwin; 172 test sites, all callee shapes, all in internal/sync's hashtriemap_test.go; 0 receiver shapes
     anywhere in std. Ports f882d4c6ab (claude/c2-eval-order, READY 11-13, never seated) onto this machinery's
     evalᴛN temps instead of tuple numbers. -->

What gc does where the spec leaves the order open is not always what this walk does. gc reads a few operands at their
place, before a later call of the same statement writes them, where this walk reads every plain operand after the
calls. Measured, and left as they are: a local struct, `bool`, one-byte integer, complex number, pointer or map boxed to
`any` beside a closure call that writes it (`fmt.Println(s, set())`), a side of a struct comparison (`k == o` before
`setK()`), and a captured struct map key a closure writes (`m[k] + setK()`). Both orders are valid Go, and gc gives both.
Where it needs an address, `addrTemp` in `cmd/compile/internal/walk/order.go` copies a local that stays in registers at
its place. A captured variable that something writes has its address taken by the closure, so it stays there only when gc
inlined the closure away. With inlining off (`-gcflags=-l`) gc reads it after the calls, as this walk does. A rule that
followed the inliner would change with the inliner's budget, so there is none. Limitations.md names the forms for users.
A map key built from a struct field (`m[key{s.g, "a"}] + s.poke()`) was on this list and now prints Go's answer.
<!-- Measured by COORD at master 4e3850f0b8 on the i7 (2026-11-30), from StatementCallOrder's inplace arms on
     claude/c2-eval-order: go printed 11 / {1 1} 1 / 11 where go2cs printed 91 / {9 1} 1 / 91. -->

## Address-of

`&T{...}` evaluates the literal's elements like any other operands: a call in it is ordered among the statement's
calls and a mutable read in it is read after them, so `h(g, &T{x: g}, mut())` passes the new `g` twice. Any other
`&x` evaluates only what locates `x`, the index and pointer operands an assignment's left side evaluates
(`walkStore`): `&a[f()]` runs `f` among the calls and `&p.q[i]` reads `p.q`, and the address itself reads no value.

## The fail-safe

The walk records a call only where it knows the expression form that holds it. Behind it, `operandOrderCovers` reads
every call, receive and early form of the statement with one `ast.Inspect`, skipping func literals and, as the walk does, constants (`len("abc")`, the length of an array, `unsafe.Sizeof`), which run nothing. If one that comes
before the statement's last hoist is neither an event of the walk nor inside a hoisted unit, the statement keeps C#'s
order. A form the walk does not know can therefore cost a statement its hoists, and can never move a later call ahead
of an earlier one.

## Statements and headers

| Statement | Treatment |
|---|---|
| expression statement, send, `return`, assignment with matching sides | the prelude goes before the statement |
| assignment | the left side's index and pointer operands are walked as reads, per the specification's two-phase rule; `x op= f()` also reads `x` |
| `select` send case | the prelude goes before the case's channel and value temps |
| `if`, and `if` with an init | the prelude goes before the `if`, in the block form an init statement already uses |
| `else if` with no init | a non-empty prelude makes it `} else {`, the prelude indented one level, then `if (…)`; a prelude written straight after `else` would not compile |
| loop condition | the condition leaves the header and opens the body as `<prelude> if (!(cond)) break;`, the converter's existing spill, so it runs before every pass |
| loop post | the post leaves the header and closes the body, the existing post spill |
| `range` operand | the prelude goes before the loop; Go evaluates the operand once too |
| local `var` declaration with one value per name | the prelude goes before the declaration |
| `switch` tag | the prelude goes before the tag's own temp, after any init statement |
| `go` and `defer` arguments | the prelude goes into the statement's capture block, beside the temps that hold the arguments until the call runs; only the calls among the function value and the arguments move, never the deferred call |
| a labeled statement | the label stays first, so it lands on the first prelude line (`again: var evalᴛ1 = bump();`) and a `goto` re-runs the prelude |
| `else if` with an init | the init's prelude, the init, then the condition's prelude, in the one braced `else` |

**Limits, which keep C#'s order:**

- a boxed value in a map literal beside a call that gc inlines: `map[string]any{"x": x, "b": b()}` holds the `x` from
  before `b` in the converted program, as it does in Go with inlining off (`-gcflags=-l`) or when `b` is not inlined. The same
  holds for a method value, `map[string]any{"m": i.m, "b": b()}`.
- a comparison of two interface values and a conversion of a slice to an array, which can panic: gc runs the statement's
  calls before them, and C# panics at its place. A comparison of interfaces is common and seldom panics, so making it a
  read would move calls out of many statements for a program that stops either way.
- a call inside a pointer argument, `uintptr(unsafe.Pointer(ptr(2)))`, of a function marked `//go:uintptrescapes`: gc keeps
  the pointer in a temporary that it fills before the statement's other calls, so `ptr` runs first. The language orders calls from left to right, and gc does so too under `defer`; the converted program does in both.

A `case` expression, the right side of `&&` and `||`, and a package variable's initializer left this list in the release
after 1.26.12.1. The first two run only when Go reaches them, so their calls are named inside the condition,
`(bump() is var evalᴛ1 && ᴛ == pick(g, evalᴛ1))`; a package variable's calls become fields declared before it
(`spreadOrderHoists`, `packageOrderHoists`). An integer division, a shift by a signed variable and an array or string at
a run-time index left it too: `arithmeticCanPanic` and `indexCanPanic` record each as a read.

A `defer` that the converter lowers into the function's `finally` is not a limit: lowering admits only calls with no
arguments, so nothing in it can read a value a call changes.

Each limit is a place where C#'s order still differs from gc's when a mutable read precedes a call. [Known issues](KnownIssues.md#operand-order-limits) lists them for users.

## Emission

A hoist is `var evalᴛN = <call>;`, numbered per function. A func literal shares its enclosing function's counter, so
a literal's hoist inside a statement that has one of its own takes the next number and never shadows it (CS0136). It does not take the converter's per-file tuple counter
(`tupleTempIndex`): a hoist numbered there would renumber every later tuple temp in the file, and the change would
reach lines it does not touch. A loop header learns that its condition spilled from `operandHoistCount`, as it learns
of a tuple spread from `spilledTupleTemps`, which leaves out the tuple temps a short-circuit operand kept.

A hoist renders with no expression context (`convExpr(hoist, nil)`). That cannot change its text: a hoist is a call,
a receive or an early form. A call's context carries only the lambda context; its other fields (the argument and
parameter forms of a `go` or `defer` target, the deferred call itself) apply to the go or defer target, which is never
hoisted. A pointer cast `(*T)(x)` is the one place a cast takes a context, and a conversion is transparent and never
hoisted. A receive's context marks the comma-ok form, which is excluded. A capture declaration a hoist needs falls
back to `v.hoistedDecls`, the same prelude the hoist is written to, so it still precedes the `var evalᴛN` line.

The return statement's existing spill (`returnOperandOrder.go`, see
[Multi-Assignment and Evaluation Order](ConversionStrategies-Reference/multi-assignment.md#a-multi-value-return-reads-its-plain-operands-after-its-calls))
is the narrower special case of this rule for multi-value returns. The two compose: a call this rule hoists renders as
its temp, so the return spill sees an operand with no call in it.

## Evidence

The red set is nine behavioral projects: OperandOrderCallArgs, Assign, Return, If, Send, CompositeLit, MultiAssign,
Binary, and the control OperandOrderInPlace. Each prints one line per shape and is compared with `go run`. At the
base converter, eight of them differ from Go on 31 lines. The in-place control matches, and it must keep matching.
With the change, all nine match. A tenth project, OperandOrderStmtForms, covers the forms added after the
design review: a local `var` declaration, `defer` and `go` arguments, and a switch tag. OperandOrderEarly has one row
per early form; at the base it reads 22 lines away from Go, and at the cut before the early forms were added it read
23 lines away (it moved calls past early forms and the `&&` unit). OperandOrderSliceBound has one row per kind of bound; it was added when gojq's lexer lost every
field name, and its first line already differed from Go. OperandOrderEntries holds map literals' entries, slice conversions, a switch over an array and comparisons, OperandOrderMultiValue
the operands of multi-value calls and comma-ok forms. OperandOrderCopies holds the forms above and their neighbours; 40 of its first
137 lines differed from Go when the list was compared with `order.go`. OperandOrderAppendLiteral holds `append`'s
arguments and the returns of func literals; 36 of its 59 lines differed before each had its type. OperandOrderLabels covers a `goto` to a labeled
prelude, a labeled range with `continue`, a labeled `if`, an `else if` with an init, a func literal's prelude and a loop condition whose call moves into the body. OperandOrderAddrMap covers calls and reads under `&` and inside map and slice literals: at the cut before the walk reached them it read seven rows away from Go, four of them with two calls run in the opposite order, and its two controls and its slice-literal row matched. MnLaterArg (`src/tools/mnspike2`) reads 1405 under all four arms: the plain and
twinned builds, each with M:N on and off.
