# Multi-Assignment and Evaluation Order
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#multi-assignment-and-evaluation-order)
All right-hand operands in assignment expressions in Go are evaluated before assignment to the left-hand operands. C# can operate equivalently using tuple deconstruction (_thanks to Eugene Bekker for the [suggestion](https://github.com/ritchiecarroll/go2cs/issues/6)_). For the following Go code:

```go
x, y = y, x+y
```
the equivalent C# code operates as follows:
<!-- source: src/tests/Behavioral/SelectStatement/SelectStatement.cs:34 -->
```csharp
(x, y) = (y, x + y);
```

The simultaneous deconstruction is **mandatory** whenever the targets alias — a swap `s[i], s[j] = s[j], s[i]` shattered into `s[i] = s[j]; s[j] = s[i];` loses the first target's original value (the second read sees the already-overwritten slot). The converter routes a multi-target assignment to the deconstruction form when every target is a *reassignment to existing storage*, counted per element; an index, star-deref, or selector LHS is always such a write. This recognition keyed off `getIdentifier`, which resolves a target's root identifier by unwrapping index/star/selector/chan/array/map nodes but **not** `ParenExpr` — so an index whose base is a *parenthesized* pointer deref, `(*p)[i]` (the shape a pointer-receiver method uses to write its own named-slice element, e.g. a heap's `func (h *myHeap) Swap(i, j int) { (*h)[i], (*h)[j] = (*h)[j], (*h)[i] }`), resolved to a nil root and was **not** counted as a reassignment. The parallel assignment then fell through to sequential statements and the swap silently corrupted the slice — one element lost, the other duplicated:

```go
func (h *myHeap) Swap(i, j int) { (*h)[i], (*h)[j] = (*h)[j], (*h)[i] }
```
<!-- illustration: not converter output -->
```csharp
// before: two sequential stores drop the temporary — (h)[i] and (h)[j] both end up as the old (h)[j]
internal static void Swap(this ref myHeap h, nint i, nint j) {
    ((h)[i], (h)[j]) = ((h)[j], (h)[i]);   // simultaneous deconstruction, correct swap
}
```

Such a paren-deref index LHS is counted as a reassignment directly (a single-element `(*h)[i] = v` write emits identically on either path, so nothing else drifts). The bug was invisible to compilation — the broken form compiled cleanly — and only surfaced when a converted test *ran*: it silently miscompiled `container/heap`'s test heap and the old-trace parser's order heap (`internal/trace/internal/oldtrace`, now `tracev1`). (Guarded by the `PointerReceiverSliceSwap` behavioral test — a pointer-receiver `swap` and a full slice reversal by repeated swaps, output-compared vs `go run`; the pre-fix converter loses elements and diverges. It is also what makes `container/heap`'s Go test suite validate — see [Phase 4](../RoadmapHistory.md#phase-4--convert-and-run-go-package-tests).)

The swap recognition above routes a *pure*-reassignment parallel assignment (every target already exists) to the deconstruction form. A **mixed** parallel `:=` — some targets reassigned, some newly declared, with `rhsLen == lhsLen` — was not covered: it satisfies neither `lhsLen == reassignedCount` nor the all-declared arm, and (unlike the call-deconstruction mixed cases below) has no single-call RHS to trigger `tupleResult`, so it fell through to **sequential** statements. When a reassigned target is *read by a later right-hand expression*, that read must see the target's ORIGINAL value (Go evaluates every RHS before any store); sequential emission reads the already-updated value. strconv's Ryū shortest-float rounding (`ftoaryu.go`, through Go 1.25) did exactly this — `dc, fracc := dc>>extra, dc&extraMask`, where `fracc` must read the pre-shift `dc`:

<!-- source: src/tests/Behavioral/ParallelAssignmentHazard/main.go:14 -->
```go
	x, frac := x>>3, x&7
```
<!-- source: src/tests/Behavioral/ParallelAssignmentHazard/main.cs.target:9 -->
```csharp
    (x, var frac) = (x >> 3, x & 7);
```

`frac` reads the ORIGINAL `x`: C# evaluates the whole right-hand tuple, then deconstructs it.
<!-- The strconv shape this replaced (Go 1.25's ftoaryu.go:289, `dc, fracc := dc>>extra, dc&extraMask`)
     emitted `(dc, var fracc) = (dc.Rsh(extra), (uint64)(dc & extraMask));`; at Go 1.26.10 strconv's
     Ryu code no longer has the shape, so the sample is the guard's own. -->

The converter detects this read-after-write **hazard** (`lhsReusedInLaterRhs`: a written target's `types.Object` appears in a strictly *later* RHS element) and routes the mixed assignment through the same deconstruction path, where C# evaluates the entire right-hand tuple before deconstructing. It is scoped to the actual hazard, so a hazard-free mixed `:=` (`m, n := m+1, 100`) keeps its minimal sequential form. A newly-declared **int/uint** element takes its *explicit* type rather than `var` — `(a, b, nint c) = (b, a, a + b)` — because `var` would infer C# 32-bit `int` from a literal/int32 RHS instead of the Go-`int`-target `nint`; a `string`, an `unsafe.Pointer` and a function value take theirs for the same reason. Like the swap bug this was invisible to compilation and surfaced only at runtime: it made strconv's shortest-float formatting round down, failing `math`'s `TestFloatMinMax` (`4e-324` vs Go's `5e-324`). (Guarded by the `ParallelAssignmentHazard` behavioral test — reassigned + newly-declared parallel forms whose later RHS re-reads a written target, output-compared vs `go run`; the pre-fix converter diverges. It is also what makes `math`'s Go test suite validate — see [Phase 4](../RoadmapHistory.md#phase-4--convert-and-run-go-package-tests).)

A later right-hand side can also reach a written target without naming it. In `x, y := next(), next()`, where `next` is a closure over the reused `x`, storing `x` before the second call loses the first result: Go prints `1 2`, and one statement per target printed `2 2`. So the same deconstruction is written when a later right-hand side holds a call or a receive, or can panic, and other code can reach the target: a function literal captures it, its address is taken, or it is a named result (`defineStoresEarly`, `assignStoreOrder.go`). In `n, v := 2, x[k]` with a named result `n`, an index out of range leaves `n` as it was, `(n, nint v) = (2, x[k]);`. In a clause of a `for`, targets that are stored apart are separated by commas: `for (n = 2, _ = k; n < 4; n++)`. (Guarded by `LaterValuePanics`.) The same holds with no call at all when the later right-hand side reads through a pointer or a slice and one can lead to the target: `x, a := 2, *p`, where `p` is `&x`, gives `a` the old `x`. The pointer or the slice can also lead to a part of the target, a field or an array element (`p := &n.val`, `s := n.arr[:]`). An `append` and a `copy` count as such a read, and as a write: `append(s[:1], v)` stores in the array that `s` views. In a generic function, a type parameter counts as a slice or as a pointer to an array when a type of its constraint is one (`S ~[]byte`).

<!-- source: src/tests/Behavioral/AssignmentStoreOrder/main.go:22 -->
```go
	x, y := next(), next()
```
<!-- source: src/tests/Behavioral/AssignmentStoreOrder/main.cs.target:35 -->
```csharp
    (x, nint y) = (next(), next());
```

An **assignment with a blank target** beside another is always one deconstruction, as it is without the blank. Go runs the
calls of the targets first, then the values, then the stores; one statement per target finished each before the next, so
`right` ran before `left` here:

<!-- source: src/tests/Behavioral/AssignmentStoreOrder/blank.go:52 -->
```go
	_, a[say("left", 1)] = say("right", 5), 1
```
<!-- source: src/tests/Behavioral/AssignmentStoreOrder/blank.cs.target:84 -->
```csharp
    (_, a[say("left", 1)]) = (say("right", 5), 1);
```

A func value that the blank drops is cast to its delegate type, since C# infers none for a discard. An assignment whose
targets are all blank stays one statement per value. (Guarded by `AssignmentStoreOrder`, blank.go.)

Go's **partial redeclaration** — `a, b := f()` where `a` already exists in the same scope — reuses `a` (assigns it) and declares only the new names. A blanket `var (a, b)` would re-declare the reused variable, so the converter emits `var` per *newly-declared* element only:

```go
frac, e := normalize(frac)   // frac is the existing parameter; e is new
```
<!-- source: src/core/math/ldexp.cs:32 -->
```csharp
(frac, var e) = normalize(frac);
```

The same per-element mechanism handles a destructured element whose **address is taken** (`list, delta := netpoll(0); injectglist(&list)`). Such a local must be heap-boxed so its `Ꮡlist` companion exists, but the combined `var (list, delta) = …` deconstruction cannot declare it as a `ref var … = ref heap(…)`. The converter emits the escaping element's heap declaration first, then a mixed deconstruction-assignment in which the escaping element is the pre-declared box ref-local and the rest declare with `var`:

```go
list, delta := netpoll(0)
injectglist(&list)
```
<!-- illustration: not converter output -->
```csharp
ref var list = ref heap<gList>(out var Ꮡlist);
(list, var delta) = netpoll(0);     // list is the box ref-local; delta is newly declared
injectglist(Ꮡlist);                 // Ꮡlist now exists
```

Without this, `&list` emits `Ꮡlist` with no box (CS0103), and the `Ꮡ(value)` copy fallback would silently lose writes made through the pointer. (Guarded by the `TupleDestructureEscapingLocal` behavioral test — a mutate-through-pointer proves the real local is updated; runtime exercises it in the `netpoll` poll loops.)

A subtler case: a newly-declared tuple element can be flagged *escaping* by analysis yet need **no** heap box — typically an already-pointer local that is merely returned (`pp, now := pidleget(now)`, where `pp` is a `*p` that the function returns). The heap-decl path above only owns elements that produce an actual `ref var … = ref heap(…)`; an escaping element with no such declaration must still be counted as newly-declared so it receives its `var`, or the deconstruction emits `(pp, now) = …` with `pp` declared nowhere (CS0103). Both the mixed (`(var pp, now) = …`, reusing the value parameter `now`) and the all-shadowing (`var (ppΔ1, gpΔ1) = …`) forms are handled. (Guarded by the `TupleMixedDeclareReassign` behavioral test; runtime hits it in `pidlegetSpinning` and `findRunnable`.)

**A tuple deconstruction into INTERFACE variables hoists the call when a component needs converting.** Reassigning a multi-value call into pre-declared interface locals (`c, err = sd.dialTCP(…)` with `var c Conn`) can require a per-component interface conversion C#'s tuple assignment cannot perform implicitly — a `ж<TCPConn>` component satisfies `Conn` only through its generated pointer adapter, an *explicit* conversion (CS0266 ×11 in net's dial.go). Mirroring the return-statement tuple arm, the call is hoisted into temp markers and each component converts in a tuple literal:

<!-- source: src/core/net/darwin/dial.cs:876-877 -->
```csharp
var (ᴛ7, ᴛ8) = Ꮡsd.dialTCP(ctx, laΔ1, raΔ1);
(c, err) = (new TCPConnжConn(ᴛ7), ᴛ8);
```

The arm fires only for a statement-position deconstruction (one call RHS, several LHS) where some non-empty-interface target's tuple component is a non-identical, non-interface type; all other deconstructions keep the direct form. (Guarded by the `InterfaceCasting` extension `makeCounter` — a `(*Counter, error)` call deconstructed into an `Incrementer` — runtime-verified against Go.)

**A comma-ok right side reaches the same arm and keeps its two-value form.** `st, okS = mS["a"]`, with
`var st fmt.Stringer` and a `map[string]str`, converts its value component, so it hoists too. A map index and a
receive yield two values only in their two-value forms, `m[k, ꟷ]` and `ᐸꟷ(ch, ꟷ)`, so the hoist renders those, read
through any parentheses; a type assertion keeps its `x._<T>(ᐧ)` form. The temps are numbered per file, as a tuple
spread's are, so a second such statement, or a spread, in the same scope declares names of its own:

<!-- source: src/tests/Behavioral/ParenSelectRecvIfaceCommaOk/main.go:61-69 -->
```go
	mS := map[string]str{"a": "x"}
	var st fmt.Stringer
	var okS bool
	st, okS = mS["a"]
	fmt.Println("I1", st, okS)
	st, okS = (mS["zz"])
	fmt.Println("I2", st == nil, okS)
	fmt.Println(g())
```

<!-- source: src/tests/Behavioral/ParenSelectRecvIfaceCommaOk/main.cs.target:67-78 -->
```csharp
    var mS = new map<@string, str>{["a"] = (@string)"x"};
    fmt.Stringer st = default;
    bool okS = default;
    var (ᴛ1, ᴛ2) = mS["a", ꟷ];
    (st, okS) = (ᴛ1, ᴛ2);
    fmt.Println("I1", st, okS);
    var (ᴛ3, ᴛ4) = (mS["zz", ꟷ]);
    (st, okS) = (ᴛ3, ᴛ4);
    fmt.Println("I2", st == nil, okS);
    var (ᴛ5, ᴛ6) = g();
    fmt.Println(ᴛ5, ᴛ6);
```

Here `str` is a defined `string` type with a `String` method, and `g` returns `(int, string)`. Without the two-value
form the hoist deconstructed the map's value (it did not compile), and with fixed names every such statement in one
scope declared `ᴛ1, ᴛ2` again. (Guarded by `ParenSelectRecvIfaceCommaOk`, compared with Go: a map index, a receive and
a type assertion, each with and without parentheses, a mixed define `st, okN := mS["a"]`, and an interface-valued map
that needs no conversion as the control.)
<!-- 2026-12-10, P6 PAREN-COMMAOK-FOLLOWON (COORD 20261210T064928Z, P3's FOUND 5, probe p6sshq): visitAssignStmt's
     tuple-conversion arm passed only a lambda context, and named its temps from 1 each time (CS8129 and CS0128). -->

## Every statement temp is numbered past the pattern temps its function declares

A statement temp is one the converter declares ahead of a statement: a tuple hoist like the ones above, a multi-value
call's results spread into a call, a `return`'s converted components, and a ref-lowered operand. All of them take one
counter that runs through the file, and each number starts past the pattern temps of the enclosing function, which
in a package-level initializer is the outermost func literal. A
binding-less interface label in a type switch declares its own temp of the same spelling,
`case {} ᴛ1 when ᴛ1._<error>(out var _):`, numbered by its position among the labels of the enclosing clauses, and
that temp is in scope for the whole section. A pattern switch nested `d` deep in another's clause binds its tag as
`ᴛ<L+d>`, `L` being the function's number of type-switch labels
([Expression Switch](expression-switch.md#a-nested-pattern-switch-tag-is-numbered-past-the-functions-type-switch-labels)).
So a statement temp starts past `L`, or past `L + D` when the function's pattern switches nest `D` deep (two or
more), and takes names no pattern of the function can take:

<!-- source: src/tests/Behavioral/ParenSelectRecvIfaceCommaOk/switch.go:11-20 -->
```go
func firstInFile(x any) {
	var st fmt.Stringer
	var ok bool

	switch x.(type) {
	case fmt.Stringer, error:
		st, ok = mkStr()
		fmt.Println("T0", st, ok)
	}
}
```

<!-- source: src/tests/Behavioral/ParenSelectRecvIfaceCommaOk/switch.cs.target:12-25 -->
```csharp
internal static void firstInFile(any x) {
    fmt.Stringer st = default;
    bool ok = default;

    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _):
    case {} ᴛ1 when ᴛ1._<error>(out var _): {
        var (ᴛ3, ᴛ4) = mkStr();
        (st, ok) = (new strжStringer(ᴛ3), ᴛ4);
        fmt.Println("T0", st, ok);
        break;
    }}

}
```

Here `mkStr` returns `(*str, bool)`, and the section's labels declare `ᴛ0` and `ᴛ1`, so the hoist starts past the
function's two labels, at `ᴛ3`. Numbered from 1, the hoist took `ᴛ1, ᴛ2` and declared `ᴛ1` a second time (it did not
compile). (Guarded by `ParenSelectRecvIfaceCommaOk`'s `switch.go`, compared with Go: the file's first hoist in a
multi-label section, a hoist inside a nested section, and one at function level before a nested section.)

A spread and a `return` follow the same rule. In `f1` the spread comes before the section and its labels reach `ᴛ2`;
in `f2` the `return` converts `mkStr`'s `*str` result to `fmt.Stringer` inside a section:

<!-- source: src/tests/Behavioral/TempNameFamilies/main.go:14-29 -->
```go
func f1(x any) {
	fmt.Println(g())
	switch x.(type) {
	case error, fmt.Stringer, fmt.Formatter:
		fmt.Println("F1")
	}
}

// F2: a return converting a tuple inside a section whose label temps are ᴛ0, ᴛ1.
func f2(x any) (fmt.Stringer, bool) {
	switch x.(type) {
	case fmt.Stringer, error:
		return mkStr()
	}
	return nil, false
}
```

<!-- source: src/tests/Behavioral/TempNameFamilies/main.cs.target:18-40 -->
```csharp
internal static void f1(any x) {
    var (ᴛ4, ᴛ5) = g();
    fmt.Println(ᴛ4, ᴛ5);
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<error>(out var _):
    case {} ᴛ1 when ᴛ1._<fmt.Stringer>(out var _):
    case {} ᴛ2 when ᴛ2._<fmt.Formatter>(out var _): {
        fmt.Println("F1");
        break;
    }}

}

internal static (fmt.Stringer, bool) f2(any x) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _):
    case {} ᴛ1 when ᴛ1._<error>(out var _): {
        var (ᴛ6, ᴛ7) = mkStr();
        return (new strжStringer(ᴛ6), ᴛ7);
    }}

    return (default, false);
}
```

Here `g` returns `(int, string)`. The spread starts past `f1`'s three labels, at `ᴛ4`; numbered from the file's
counter alone it took `ᴛ1, ᴛ2` and the section declared both again. The `return` used to number from 1 in every
function, so in `f2` it took `ᴛ1, ᴛ2` beside the label `ᴛ1`; it now takes the file's counter like the others. A
func literal's parameters are exempt: a `defer` or `go` thunk's `ᴛ1` is a lambda parameter, which C# lets shadow an
enclosing `ᴛ1`. (Guarded by `TempNameFamilies`, compared with Go: a spread, a `return` and a tuple hoist each beside
type-switch labels, nested pattern-switch tags, a hoist in a package-level func literal's section, two converting
`return`s in one function with the first nested in an `if`, and a thunk parameter beside a statement temp.)
<!-- 2026-12-11, N1 TUPLE-TEMP-NESTED-SCOPE (COORD FLEET 20261211T135225Z; i9 batch 6b at the T33 union):
     k8s.io/apimachinery@v0.37.0 pkg/api/resource Quantity.AsScale emitted `var (ᴛ1, ᴛ2)` inside its `if` and again after
     it (CS0136). The rule above already numbers both returns from one counter; TempNameFamilies second.go f10 pins the
     shape (master 85f14bbaf4's emission: CS0136 at second.cs(37,14) and (37,18)). -->
<!-- 2026-12-10, P6-TEMP-FAMILY-UNIFY (T34; COORD 20261210T123944Z, census posted 20261210T124145Z): every ᴛ<n>
     statement-temp emitter (convExprList short-circuit and spread, refLowering, visitReturnStmt x2, visitAssignStmt's
     tuple-conversion arm) now takes its numbers from reserveStatementTemps in tempNumbering.go, and visitSwitchStmt's
     nested tag from switchTagTempName. Base 532778f87f: CS0136 at main.cs(23,13), (24,13), (35,14) and
     second.cs(22,22). Thunk parameters and linkname bridge bodies are exempt by construction. Folded per COORD 20261210T135054Z
     (P3 SHOULD-FIX 1): a package-level func literal has no FuncDecl, so it counts its own body (pkglit.cs(14,14) CS0136
     at 5d3ba9afd5). -->

A hoist inside a func literal in a loop condition still counts as a spill of that condition, so the loop takes the
form a spilling condition takes, `for (;;) { if (!(…)) break; … }`, rather than `while (…)`. The hoist itself stays
inside the literal's body, and the loop behaves the same in either form.
<!-- 2026-12-10, P6 PAREN-COMMAOK-FOLLOWON fold (FINDING 20261210T094848Z; COORD 20261210T101828Z): numbering from the
     per-file counter let the hoist land on a type switch's pattern temp, in both directions (CS0136); fixed `ᴛ1..ᴛn`
     collided too when the section's labels reached ᴛ1 (P3's FOUND 2, CS0136 at f4eba507fd and ce45cd1a1b). The arm
     now starts at max(tupleTempIndex, the function's type-switch label count). The tuple spread, return and
     ref-lowering temps shared the exposure; P6-TEMP-FAMILY-UNIFY (T34) moved all of them to one rule, below. P3 NIT 1: the arm advances
     tupleTempIndex, which visitForStmt reads as a condition spill even when the temps go to a func literal's own
     hoist; no instance in the std footprint at three targets, taken as documented. -->

## A parallel `:=` of FUNCTION VALUES declares each target on its own

An all-new parallel define normally takes the tuple form, `var (a, b) = (x, y);`, but not when a right-hand side is a
function value — a func literal, a method group, a method value, a method expression or a generic func instantiation.
Those render as a C# lambda or method group, and a lambda has no type inside a tuple literal, so the tuple form is
CS8130 even when the lambda states its return type. Such a define takes the split form the int and string exclusions
already take, one declaration per target, where C# types each lambda on its own:

```go
small, even := func(v int) bool { return v < n }, func(v int) bool { return v%2 == 0 }
d, t := double, triple
```

<!-- source: src/tests/Behavioral/MultiValueFuncLiteralDefine/MultiValueFuncLiteralDefine.cs:30-31, 34-35 -->
```csharp
var small = [GoFunc("main.func1")] (nint v) => v < n;
var even = [GoFunc("main.func2")] (nint v) => v % 2 == 0;
…
var d = @double;
var t = triple;
```

The split loses nothing: an all-new target is not in scope on the right-hand side in Go, so no later right-hand
expression can read an earlier target, and the right-hand sides still evaluate left to right. A tuple-returning call
(`f, one := pair()`) and a parallel define of ordinary values keep the tuple. No standard-library or behavioral site had
this shape<!-- a type-aware census over Go 1.24.13's std, its tests, and the behavioral corpus read 0 -->; the hashset
module's tests were the first. (Guarded by `MultiValueFuncLiteralDefine` — func literals, method groups, method
values through a pointer receiver, a func literal beside a pointer, and generic instantiations, output vs Go — and by
`multiValueFuncDefine_test.go`.)

## A pointer parameter copied in a for-init tuple declaration passes its box

A pointer parameter copied into a new variable is a Go pointer copy: writes through the copy land in the
caller's object. Every declaring form passes the parameter's box for it (`q := p` emits `var q = Ꮡp;`),
and so does a for-init clause that declares two or more variables at once, which takes the tuple form:

<!-- source: src/tests/Behavioral/ForInitTupleCopiesPointerParam/main.go:33 -->
```go
	for k, p := 1, path; p != nil; k, p = k+1, p.parent {
```

<!-- source: src/tests/Behavioral/ForInitTupleCopiesPointerParam/main.cs.target:34-37 -->
```csharp
internal static nint bump(ж<node> Ꮡpath) {
    ref var path = ref Ꮡpath.DerefOrNull();

    for ((nint k, var p) = (1, Ꮡpath); p != nil; (k, p) = (k + 1, p.parent)) {
```

The tuple arm alone converted the right-hand side without the pointer-copy context, so it emitted the
dereferenced value `path`, which the element typed `ж<node>` does not take (CS0029; ugorji/go/codec's
`rget`, `for k, p := len(si.parents)-1, path; k >= 0; k--`, reached through gin). No standard-library
or behavioral site had this shape<!-- a type-aware census over Go 1.26.12's std on windows, linux and darwin
(production and tests) and all 1359 behavioral modules read 0; the codec's helper.go:2434 and the row are the only
sites -->. The same holds when the parameter's type is a type parameter whose core type is the pointer
(`[P interface{ *node }]`), which renders as `ж<node>` and takes the same box. (Guarded by the
`ForInitTupleCopiesPointerParam` behavioral test: one loop that walks a parent chain through the copy, one that
writes through it, and the type-parameter form of the write, output-compared vs Go.)

## A multi-value RETURN reads its plain operands AFTER its calls

The read-after-write hazard above has a **return-statement** sibling, and it arrives from the opposite direction: there Go's ordering is fixed and C#'s sequential emission breaks it; here Go's ordering is *free* and C#'s tuple literal fixes it the other way.

Go's spec orders only a return statement's **calls** — "all function calls, method calls, receive operations, and binary logical operations are evaluated in lexical left-to-right order" — and leaves its plain operands deliberately unordered against them. gc resolves that freedom the same way every time, because its order pass rewrites the statement: each call is spilled to a temporary **first**, and the result list is then assembled from those temporaries and whatever plain operands remain. So under gc every plain operand is read *after* every call. A C# tuple literal has no such freedom — it evaluates strictly left to right — so a plain operand written before a mutating call is copied **before** the mutation:

```go
func ParseOID(oid string) (OID, error) {
    var o OID
    return o, o.unmarshalOIDText(oid)   // gc: the call runs, THEN o is read
}
```
<!-- source: src/core/crypto/x509/oid.cs:27-31 -->
```csharp
public static (OID, error) ParseOID(@string oid) {
    OID o = default;
    var evalᴛ1 = o.unmarshalOIDText(oid);
    return (o, evalᴛ1);
}
```

(`evalᴛ1 = o.unmarshalOIDText(oid)` is gc's own rewrite, emitted; the type renders as `ΔOID`, the converter's `Δ` collision rename of Go's `OID`.)

Without the spill this emits `return (o, o.unmarshalOIDText(oid));`, which copies the **empty** `o` and only then fills the original — so `crypto/x509`'s `ParseOID` returned a zero-length OID beside a nil error, and every parse "succeeded" with no bytes. Nothing about it is visible at compile time: both sides compile, both return two values, and only the *content* of the first differs.

The spill fires only where the ordering is **observable** — where a later operand's call receives an earlier operand's storage *by address*, the only way it can write what that operand reads. Three shapes hand a call that address:

| Shape | Example | Storage the call can write |
|---|---|---|
| pointer-receiver method on a value | `return o, o.fill()` | `o` itself — the call takes `&o` |
| explicit address argument | `return n, raise(&n)` | `n` itself |
| a pointer operand handed over | `return c.n, c.bump()`, `c` a `*counter` | `*c`, so a read *through* `c` observes it |

Whether the read and the write actually *meet* is decided by comparing **access paths** — a root variable (`types.Object`, exactly as in `lhsReusedInLaterRhs`, so a same-named but distinct variable is never a false positive) plus the hops from it to the storage in question, where a field or element hop stays *inside* the previous location and a deref *leaves* it. Two locations conflict when they share a root, agree on every hop they both have, and the longer path's extra hops contain no deref.

A root plus a single "indirect" flag is not enough, and the corpus says so. `net/http`'s `return n.handler, n.pattern.String(), n.pattern, matches` reads storage inside `*n` while the call writes `*(n.pattern)`; the flag model reads both as one location — "something behind `n`" — and spills a call that provably cannot touch what the first operand reads. The paths diverge at `.handler` versus `.pattern`, so they do not conflict and this return-only rule spills nothing. The statement-wide rule in the next section runs first and spills that call anyway (net/http now emits `return (n.handler, evalᴛ1, n.pattern, matches);`): it orders every call after a read through a pointer without asking whether the paths meet, which is gc's order either way and changes no value here. The model holds the case one hop over just as firmly: `return nd.pat.n, nd.pat.bump()` reads *through* the very pointer the call writes through, the write path is a prefix of the read path with no deref between them, and it spills. Where a hop cannot be spelled exactly — a field promoted through embedding — the path is **truncated** rather than abandoned, naming the larger enclosing location, so imprecision can only ever over-report a conflict and never miss one.

Every call-bearing operand at or **below** the hazardous index spills, not merely the hazardous one: the spec *does* fix the calls' order among themselves, so spilling `b.bump()` out of `return b.n, side(), b.bump()` while leaving `side()` in the tuple would run bump first. A channel **receive** spills with them, since the spec's sentence orders receives alongside calls. A type conversion and a pure builtin (`len(o.der)`) do not: both are calls syntactically and reads semantically, gc spills neither, and leaving them in the tuple is what puts their reads after the spilled calls — which is exactly where gc puts them. The temporaries are named `evalᴛ` and a number unique in the function, the names the statement-wide rule below gives its own spills, so two spills in one scope cannot collide.<!-- Before the statement-wide rule: numbered from the file-monotonic `tupleTempIndex` the converter's other multi-value expansions share. -->

The scope is as much of the rule as the spill is: a rule that spilled every call-bearing operand would also be correct, and would rewrite most of the corpus for no correctness gain. Three controls therefore keep the call *in* the tuple — an operand that **is** the pointer (`return c, c.bump()`; both orders yield the same pointer, and the emitted pointer is the box rather than a copy), a call on unrelated storage (`return a.n, b.bump()`), and a **value**-receiver method (`return c.n, c.peek()`; the receiver is a copy, so the caller can observe nothing). The net/http pointer-field shape above is not a control: the statement-wide rule spills it.<!-- It was the fourth control of this rule before the statement-wide operand-order rule (2026-11-24). --> Deliberately *not* covered, each because deciding it needs more than the statement itself: an operand that contains a call of its own (`return o.f + g(), o.mutate()` — gc spills `g()` too and reads `o.f` last, so spilling the whole operand would re-create the problem rather than fix it; no corpus site), a pointer whose **pointee no path can name** (`f(getPtr())` — the interprocedural question one step removed), aliasing through a slice or map's **backing store** (`return s[0], fill(s)`, where no address is taken at the call site at all), and a call that reaches the operand through a package-level or captured variable, which is interprocedural outright.

**Corpus footprint** (measured when the spill was added, by an A/B of two seeded whole-stdlib reconverts)<!-- 2 production files; 10,260 files emitted per side --> — `crypto/x509/oid.cs`, where the spill is the bug fix, and `runtime/symtabinl.cs`'s `return u, u.resolveInternal(pc)`, where it is emission-only (the method reads its receiver and writes nothing, so gc's order and C#'s agree on the value; the spill simply stops relying on that). Their two `package_info.cs` position maps move with them, and nothing else in the corpus did. The statement-wide rule in the next section spills far more widely.

(Guarded by the `MultiValueReturnOrder` behavioral test — all five hazard shapes, a three-operand call-order case, and the controls, output-compared vs `go run`; before the fix every hazard reports the pre-mutation value. `returnOperandOrder.go` owns the analysis and `returnOperandOrder_test.go` pins the emission against three neuters: the rule forced off, the rule forced on everywhere, and `pathsConflict` reduced to the root-plus-indirect model — the last reporting exactly the two controls the access path exists to separate. The test carries `pointerFieldUnrelated` as a hazard, because the statement-wide rule spills it.)<!-- The three neuters were read when the controls were four (2026-11-24). -->

## A call runs before the plain operands of its statement

Go's specification orders a statement's calls and receives, left to right, and leaves the statement's other operands unordered against them. gc settles that the same way every time: it runs every call first and reads the plain operands (a variable, a field, a dereference, an element) after them. C# reads every operand left to right, so where a call writes something an operand to its left reads, C# reads the old value. The converter moves each call, up to the last one that follows such a read, into a prelude of `var evalᴛN` temps ahead of the statement, in the calls' own order, and leaves the reads where they are:

<!-- source: src/tests/Behavioral/OperandOrderCallArgs/main.go:22-24 -->
```go
g = 1
setG := func() int { g = 10; return 2 }
fmt.Println("global:", pair(g, setG()))
```
<!-- source: src/tests/Behavioral/OperandOrderCallArgs/main.cs.target:30-31 -->
```csharp
var evalᴛ2 = setG();
fmt.Println("global:", pair(g, evalᴛ2));
```

Go prints `global: 10 2`: `setG` runs, then `g` is read. (The temps are numbered per function; an earlier statement in the same function took `evalᴛ1`.)

**Only a read a call can write counts.** That is a package variable; a local whose address is taken (`&x`, a pointer-method call or method value on it, or slicing it when it is an array), or that a func literal captures and something writes after its declaration, in the literal or outside it (a captured variable that is only read needs no temp: `priv.ECDH(pub.Public())` in a closure stays as written); a dereference; a field through a pointer; an element of a slice or map; and a field, element or slice of an operand that is itself one of these. A plain local is never such a read: only the statement's own assignments can change it, and they run after its operands, so the two orders agree. `x := f(a, g(b))` over plain locals emits as it always has. A read inside an earlier call is evaluated when that call runs, so it does not count either: `two(f(g), mut())` is left alone. Under `&`, a composite literal's elements count like any other operands, and any other `&x` evaluates only what locates `x` (an index, a pointer), as an assignment's left side does. A statement holding a call in a form the converter does not track keeps C#'s order, so no call is ever moved ahead of an earlier one.

**gc also runs some forms at their place among the calls.** These EARLY forms read their own operands when they run: the builtins `len`, `cap`, `append`, `min`, `max`, `make`, `real`, `imag`, `complex` and `copy`, and `new(x)` of a value; a conversion from a string to `[]byte` or `[]rune`; a type assertion to a type that is not one pointer wide; a slice expression, and each of its bounds that a call of the slice expression follows, except a bare variable (`s.text[s.pos-1 : s.scan()]` reads `s.pos` before the scan and `s.text` after it); an `&&` or `||`; a map literal that holds a call or reads such an operand, whose elements gc evaluates in place, so the literal moves whole (an entry whose own call follows a read, `map[int]int{g: f()}`, reads `g` after `f`, as `m[g] = f()` does); a map index keyed by `string(b)`, and the key alone of a map index where gc passes the key by address (`m[pt{g, g}]`); each side of a struct or array comparison that is not addressable, read once both sides have run their calls (`m[k] == f()` reads `m[k]` after `f`); and a value boxed to an interface that is not addressable and is a `bool`, a one-byte integer, a complex number, a pointer, a struct or an array (`append([]any{}, s[0], set())` keeps the byte from before `set`, and so does a func literal's `return s[0], set()` where the literal's results are `any`). The behavioral rows `OperandOrderEarly`, `OperandOrderSliceBound`, `OperandOrderCopies`, `OperandOrderEntries` and `OperandOrderAppendLiteral` hold these rules. <!-- the full rules: docs/DESIGN-operand-order.md, "The early forms" --> An early form never makes a call move, but when a call moves past it, it moves too, as its own temp:

<!-- source: src/tests/Behavioral/OperandOrderEarly/main.go:54 -->
```go
fmt.Println("len:", ints(g, len(s), mut()))
```
<!-- source: src/tests/Behavioral/OperandOrderEarly/main.cs.target:53-55 -->
```csharp
var evalᴛ1 = len(s);
var evalᴛ2 = mut();
fmt.Println("len:", ints(g, evalᴛ1, evalᴛ2));
```

Go prints `len: 2 1 0`: `len(s)` runs before `mut`, and `g` is read after both.

A comparison passed to a `...any` parameter is boxed early, so the common formatting shape keeps C#'s order and moves nothing:

<!-- source: src/tests/Behavioral/OperandOrderEarly/main.go:98 -->
```go
fmt.Println("printf comparison:", fmt.Sprintf("%v %d", h.got == 1, mut()))
```
<!-- source: src/tests/Behavioral/OperandOrderEarly/main.cs.target:140 -->
```csharp
fmt.Println("printf comparison:", fmt.Sprintf("%v %d"u8, h.got == 1, mut()));
```

An `&&` or `||` that holds a call moves whole or not at all, so its short circuit stands. Its first operand always runs, so a call in it runs ahead of what that operand reads, in the prelude where the `&&` or `||` is all the statement has:

<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/first.go:30-32 -->
```go
if b.v == b.up() && b.ok {
	r += "a"
}
```
<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/first.cs.target:61-64 -->
```csharp
var evalᴛ1 = b.up();
if (b.v == evalᴛ1 && b.ok) {
    r += "a"u8;
}
```

Elsewhere the call is named inside the operand:

<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/first.go:76 -->
```go
func rets2(b *node) (bool, int) { return b.v == b.up() && b.ok, b.v }
```
<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/first.cs.target:136 -->
```csharp
return (((b.up()) is var evalᴛ1 && b.v == evalᴛ1) && b.ok, b.v);
```

A constant never moves. The receiver of a method call counts as a read where finding it can panic, as in `w.part.m(f())` with `w` a pointer that may be nil: Go runs `f` and then panics, so `f` is named ahead. Where the function shows that `w` is not nil, because it holds `&T{...}` or a statement before went through it, the call stays as it is written.

**Where the prelude goes.** Before an expression statement, a send, a `return`, an assignment and a local `var` declaration; before an `if`, in the block form an init statement uses; for an `else if`, inside a braced `else`; for a loop condition or post, into the body, where the converter already spills them, so it runs on every pass; before a `range` loop and a `switch` tag (a tag holding a multi-value spread, `switch f(g())`, is evaluated there once into a temp, the spread's results just ahead of it, and the switch reads the temp); and for `go` and `defer`, into the capture block that holds the arguments until the call runs (only the calls among the function value and the arguments move, never the deferred call). A label stays first, so it lands on the first prelude line and a `goto` runs the prelude again:

<!-- source: src/tests/Behavioral/OperandOrderLabels/main.go:19-28 -->
```go
func gotoCase() {
	n := 0
again:
	fmt.Println("goto target:", g, bump())
	n++

	if n < 2 {
		goto again
	}
}
```
<!-- source: src/tests/Behavioral/OperandOrderLabels/main.cs.target:21-31 -->
```csharp
internal static void gotoCase() {
    nint n = 0;
again:
    var evalᴛ1 = bump();
    fmt.Println("goto target:", g, evalᴛ1);
    n++;

    if (n < 2) {
        goto again;
    }
}
```

**The left side of an assignment from a multi-value call is read after the call too.** In `cells[row], cells[2] = moves(1)` the call replaces both `cells` and `row`, and Go stores into the new slice at the new index. A C# tuple assignment reads its targets' operands first, so where the call can write one of them, its results go into temporaries and the assignment follows:

<!-- source: src/tests/Behavioral/TupleTargetOrder/calls.go:43 -->
```go
cells[row], cells[2] = moves(1)
```
<!-- source: src/tests/Behavioral/TupleTargetOrder/calls.cs.target:55-56 -->
```csharp
var (ᴛ1, ᴛ2) = moves(1);
(cells[row], cells[2]) = (ᴛ1, ᴛ2);
```

A target that stores in place, an array or a value of a type parameter, has its location taken as a `ref` local. It follows the call for the same reason: here the call replaces `p`.

<!-- source: src/tests/Behavioral/GenericArrayStores/main.go:159 -->
```go
p.K, p.N = f()
```
<!-- source: src/tests/Behavioral/GenericArrayStores/main.cs.target:224-227 -->
```csharp
var (ᴛ5, ᴛ6) = f();
ref var pᴛ1 = ref p.K;
(var pᴛ2, p.N) = (ᴛ5, ᴛ6);
pᴛ1.Assign(pᴛ2);
```

A target that calls something itself runs that call before the right side, as in Go, so it moves ahead as an `evalᴛN` temp: `n, cells[mark("at", row)] = moves(40)` runs `mark`, then `moves`, then reads `cells`. A statement whose targets read nothing the call can write, such as `x, a[i] = f()` over plain locals, stays a C# tuple assignment. (Guarded by `TupleTargetOrder`.)

The temps are numbered per function, never from the file's tuple counter, so a hoist renumbers no other temp; a func literal shares its enclosing function's counter. The multi-value return spill above is the narrower case of this rule and composes with it: a call this rule moved renders as its temp, so the return spill sees an operand with no call in it.

<!-- Corpus footprint, an A/B of two seeded whole-stdlib reconverts per target, measured 2026-11-24, master converter against the cut: windows/amd64 1,515 hoist lines, 131 packages, 330 .cs; linux/amd64 1,500, 130, 328; darwin/amd64 1,495, 129, 326; linux/arm64 1,496, 129, 327. Predicted 700-1,800 hoists in 90-150 packages. Outside the predicted kinds: a lambda or expression-bodied method that gains a prelude becomes a block body. -->

**A `case` expression, the right side of `&&` or `||`, and a package variable's initializer have no statement to put a prelude before.** A package variable's calls become fields of their own, declared just before it, since C# runs a class's static initializers in the order they are written:

<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.go:31 -->
```go
var inCall = pick(g, bump())
```
<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.cs.target:56-57 -->
```csharp
internal static nint evalᴛ1ʗ = bump();
internal static nint inCall = pick(g, evalᴛ1ʗ);
```

In the other two places, which may not run at all, a pattern gives the call its name inside the condition, and so it does for the first operand of an `&&` or `||` that is part of a larger expression:

<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.go:64 -->
```go
case pick(g, bump()):
```
<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.cs.target:129 -->
```csharp
case var ᴛ when ((bump()) is var evalᴛ1 && ᴛ == pick(g, evalᴛ1)): {
```

**An operation that can panic counts as a read**, because gc runs it after the statement's calls: an integer `/` or `%`, a shift whose count is a signed variable, and an array or string at a run-time index. So `x/y + bump()` with `y` zero runs `bump` and then panics.

**Limits**, which keep C#'s left-to-right order: a comparison of two interface values (`f(a == b, bump())`) and a conversion of a slice to an array, which can panic too but stay in place, and a statement whose calls the converter cannot fully order. [Known issues](../KnownIssues.md#operand-order-limits) lists them for users; `docs/DESIGN-operand-order.md` has the design.

(Guarded by the behavioral tests `OperandOrderCallArgs`, `OperandOrderAssign`, `OperandOrderReturn`, `OperandOrderIf`, `OperandOrderSend`, `OperandOrderCompositeLit`, `OperandOrderMultiAssign`, `OperandOrderBinary`, `OperandOrderStmtForms`, `OperandOrderEarly`, `OperandOrderSliceBound`, `OperandOrderCopies`, `OperandOrderEntries`, `OperandOrderAppendLiteral`, `OperandOrderMultiValue`, `OperandOrderLabels`, `CaseAndPackageOperandOrder` and `TupleTargetOrder`, each output-compared against `go run`, and the control `OperandOrderInPlace`, which must keep matching. `operandOrder.go` owns the rule.)

## A spread call's callee or receiver runs before the spread

Go evaluates a call's function value, and a method call's receiver, before its arguments. When the one argument is a multi-value call spread into the parameters, its results go into tuple temps ahead of the statement, so a callee or receiver that is itself a call is hoisted into the same prelude first:

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/main.go:110-113 -->
```go
fmt.Println(pick()(g()))
flush("callee call")

fmt.Println(mk().add(g()))
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/main.cs.target:122-129 -->
```csharp
var evalᴛ1 = pick();
var (ᴛ1, ᴛ2) = g();
fmt.Println(evalᴛ1(ᴛ1, ᴛ2));
flush("callee call");

var evalᴛ2 = mk();
var (ᴛ3, ᴛ4) = g();
fmt.Println(evalᴛ2.add(ᴛ3, ᴛ4));
```

Go runs `pick`, then `g`, and `mk`, then `g`. Before the hoist the callee stayed inline, after the spread's temps, and ran second. A function name, a func variable, a plain receiver, a one-value argument and an ellipsis call (`f()(xs...)`) evaluate nothing to order and keep their form. A package-level initializer keeps the order too: `var x = pick()(g())` makes the callee a hidden static field written ahead of the hidden tuple field, `internal static Func<nint, nint, nint> evalᴛ1ʗ = ppick();` then `internal static (nint, nint) tupleᴛ1ʗ = pg();`, since static field initializers run in textual order, and a var whose initializer runs in its init method hoists the callee as a statement there.

A callee that only contains a call follows gc in two ways. A func value or an interface receiver is read whole at its place, before the arguments, so a call among the arguments that replaces it changes nothing. For any other receiver only the calls in it run first, and the rest is read after the arguments:

<!-- source: src/tests/Behavioral/CalleeValueOrder/main.go:66-75 -->
```go
func() { get().run(two()) },
…
func() { get().ptr.show(two()) },
```
<!-- source: src/tests/Behavioral/CalleeValueOrder/main.cs.target:141-181 -->
```csharp
var evalᴛ7 = get().run;
var (ᴛ9, ᴛ10) = two();
evalᴛ7(ᴛ9, ᴛ10);
…
var evalᴛ13 = get();
var (ᴛ19, ᴛ20) = two();
evalᴛ13.ptr.show(ᴛ19, ᴛ20);
```

The same rule orders a call with no spread, `runs()[0](one(), 2)`: the callee keeps its place among the calls the statement orders (`earlyCallee`). (Guarded by `CalleeValueOrder`, output compared with Go. Known issue: [A func variable called with arguments that replace it](../KnownIssues.md#a-func-value-replaced-by-its-own-arguments).)

A declaration of several names takes the same hoists, so a spread inside its call goes ahead of it: temps in a function, hidden fields at package level, statements in the init method.

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/pkglevel.go:49 -->
```go
var pkgPair1, pkgPair2 = pswap(pswap(pg()))
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/pkglevel.cs.target:50-54 -->
```csharp
internal static (nint, nint) tupleᴛ3ʗ = pg();
internal static (nint, nint) tupleᴛ4ʗ = pswap(tupleᴛ3ʗ.Item1, tupleᴛ3ʗ.Item2);
internal static (nint, nint) tupleᴛ5ʗ = pswap(tupleᴛ4ʗ.Item1, tupleᴛ4ʗ.Item2);
internal static nint pkgPair1 = tupleᴛ5ʗ.Item1;
internal static nint pkgPair2 = tupleᴛ5ʗ.Item2;
```

A `go` or `defer` statement whose own call is the spread evaluates its callee at the statement too. The thunk takes the tuple as its one argument and spreads it when it runs, so the callee goes into the statement's prelude, and the thunk reads it:

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/main.go:170 -->
```go
defer pickNote()(g())
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/main.cs.target:211-212 -->
```csharp
var evalᴛ13 = pickNote();
defer(ᴛ1 => evalᴛ13(ᴛ1.Item1, ᴛ1.Item2), g(), ref ᒐ);
```

Without it, `pickNote()` sat inside the thunk and ran at unwind. (Guarded by the behavioral test `SpreadCalleeOrder`, output-compared against `go run`, and `TestSpreadEvaluatesACalleeOrReceiverThatCallsFirst`; `hoistSpreadCallee` and `beginSpreadCalleeOrder` in `operandOrder.go` own the rule.)
<!-- S4, 2026-11-30 (C2): 14 of SpreadCalleeOrder's 31 lines differed from go at master 4e3850f0b8, 0 on the seat.
     Population at go1.26.11: 0 production sites in std on windows, linux and darwin; 172 test sites, all in
     internal/sync's hashtriemap_test.go. -->

A receiver or func value that is not a call is evaluated at the statement as well. Where the thunk would read it when it runs (a package-level variable, an element, a field), it becomes the thunk's first argument:

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/spreadthunk.go:37 -->
```go
defer tgv.m(tg())
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/spreadthunk.cs.target:45-46 -->
```csharp
var evalᴛ1 = tg();
defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), tgv, evalᴛ1, ref ᒐ);
```

A later `tgv = tval{9}` no longer reaches the deferred call, and `defer arr[tidx()].m(tg())` runs `tidx` at the statement, ahead of `tg`. A local variable is copied by the capture hoist already and keeps its form. A spread nested inside an argument, `defer use(h() == f(g()), k())`, spills its tuple into the same prelude, so the eager argument reads the temps. (Guarded by `SpreadCalleeOrder`'s thunk rows, `TestSpreadThunkSnapshotsItsReceiverAndFuncValue` and `TestSpreadInADeferArgumentSpillsAtTheStatement`; `spreadLateOperand` and `thunkCallArgs` in `visitDeferStmt.go` own the rule, for `go` too.)
<!-- Item 3, 2026-11-30 (C2; P3's find on 368e8ef81b): at 8943ac9895 the rows printed m9, m2, pm9, gf2, fn1, h2, idx at
     unwind, and gom9 for the go statement; 0 after. Population at go1.26.11: 0 production spread go/defer in std. -->

The right operand of `&&` or `||` runs only when the left one lets it, and a `case` expression only when the cases before it did not match, so a spread there cannot move ahead of the statement. The operand is a bool, so the spread sequences inside it, with var patterns that always match:

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/shortcircuit.go:79-81 -->
```go
if ok && spick()(sg()) {
	snote("then")
}
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/shortcircuit.cs.target:85-87 -->
```csharp
if (ok && ((spick()) is var evalᴛ2 && sg() is var (ᴛ9, ᴛ10) && evalᴛ2(ᴛ9, ᴛ10))) {
    snote("then");
}
```

With `ok` false Go runs neither `spick` nor `sg`, and neither does the converted program. Before this form, `sg()` was hoisted ahead of the `if`, and so was `spick()`. A loop condition keeps its header, and a `case` takes the same form in its `when` clause. A spread in a left operand runs either way and keeps the statement's prelude. (Guarded by `SpreadCalleeOrder`'s short-circuit rows, output-compared against `go run`, and `TestShortCircuitSpreadStaysInsideItsOperand`; `convShortCircuitOperand` in `operandOrder.go` owns the rule.)
<!-- S4 short-circuit, 2026-11-30 (C2): at master 4e3850f0b8 the probe for these shapes differed from go on 14 of 27
     lines, and the case and defer-argument forms did not compile (CS7036); SpreadCalleeOrder 62 of 62 equal after.
     Population: 0 such spreads in std or the behavioral corpus. -->

Go runs a statement's calls in lexical order, so a call written to the left of a spread runs before the spread's argument call. The spread's results are evaluated ahead of the expression that holds them, so whatever Go runs before the spread moves ahead of it too, in order, as the operand order's own hoists (`evalᴛN`):

<!-- source: src/tests/Behavioral/SpreadCalleeOrder/spreadleft.go:105 -->
```go
x := lh() == lf(lg())
```
<!-- source: src/tests/Behavioral/SpreadCalleeOrder/spreadleft.cs.target:194-196 -->
```csharp
var evalᴛ1 = lh();
var (ᴛ15, ᴛ16) = lg();
var x = evalᴛ1 == lf(ᴛ15, ᴛ16);
```

Go runs `lh`, `lg`, `lf`; before this the converted program ran `lg` first. A call that runs before the spread moves as one unit, so `k(h()) + f(g())` hoists `k(h())` whole, and a call to the right of the spread (`k(f(g()), h())`) stays where it is. A receive or an early form (`len(s)`, a conversion that copies) to the left moves the same way, since gc orders them among the calls. In an `&&` or `||` operand or a `case` the moved call leads the sequencing prefix, `ok && ((lh()) is var evalᴛ12 && lg() is var (ᴛ31, ᴛ32) && evalᴛ12 == lf(ᴛ31, ᴛ32))`, parenthesized because C#'s `is` binds tighter than `==`, `&&` and `||`, and in a package-level initializer it becomes a hidden static field ahead of the tuple field, as a callee does. A call inside the spread itself, such as the receiver in `template.Must(template.New(n).Parse(t))`, runs as part of the spread and stays. A spread in the left operand of `&&` or `||`, or in a map literal, runs whenever they do, so the calls before it move the same way: `return lh() == lf(lg()) && p` hoists `lh()` and the spread ahead of the return, while the right operand stays where it is. A statement that also reads an operand a call in it can write, where the operand order already moves a call past the spread (`s[idx()] + f(g())`), takes the spread into those moves: `idx()` and `f(…)` become temps and `g()`'s results spill just ahead of `f`, so the element is read after every call, as in Go. With a second spread further on, the operand that holds the first one moves ahead of the second whole, and what it holds to the left of its own spread moves first: `fmt.Println(wk(wh(1), wf(wg(2))), wf(wg(3)))` runs `wh`, `wg`, `wf`, `wk`, then the second pair. That holds for a call, `append`, `min`, a slice expression, a conversion, an assertion, an `&&` or `||` with its right operand, a map literal beside another value, and a spread inside a spread's own argument. (Guarded by `SpreadCalleeOrder`'s left-call rows, output-compared against `go run`, `TestSpreadMovesTheCallsToItsLeftAheadOfIt`, `TestSpreadPrefixParenthesizesTheMovedUnit`, `TestSpreadKeepsACallInsideTheSpread`, `TestSpreadOpensALeftOperandAndAMapLiteral`, `TestSpreadJoinsTheReadTriggersHoists` and `TestSpreadBeforeALaterSpreadKeepsWhatIsLeftOfIt`; `operandOrderPlan` in `operandOrder.go` owns the rule.)
<!-- Left calls, 2026-11-30 (C2, COORD's GO 18:50Z): at base 39d1e8e13d the probe for these shapes differed from go on
     24 of 30 lines and SpreadCalleeOrder's new rows on 23 of 90; 0 after. Population at go1.26.11: 0 production sites
     in std on windows, linux and darwin; 2 test sites (html/template, text/template exec_test.go tVal); 5 behavioral
     sites in PlainSendOperandOrder and SelectSendTupleSpread, already in Go's order through the send's channel pin. -->

## A SELECTOR left-hand side counts as a reassignment — a field swap must stay simultaneous

The paren-deref fix above closed the *index* form of the target-classification gap; the **selector** form (`x.f, y.g = …`) had the same hole. The classifier deliberately drops a selector LHS's root identifier (`getIdentifier` would return the *base* — a package name, or a struct local — which, not itself being reassigned, would wrongly be counted as a new declaration and take a `var` prefix), and then counted it as **neither** reassigned nor declared. A parallel assignment whose targets are *all* selectors therefore satisfied no tuple-path gate — not `lhsLen == reassignedCount`, not `lhsLen == declaredCount`, and (with no single-call RHS) not `tupleResult` — and shattered into sequential stores, losing the swap's implicit temporary:

```go
// regexp/onepass.go — makeOnePass: put the empty-match leg in inst.Out
inst.Out, inst.Arg = inst.Arg, inst.Out
```
<!-- illustration: not converter output -->
```csharp
// before — both fields end up holding the ORIGINAL Arg
inst.Value.Out = inst.Value.Arg;
inst.Value.Arg = inst.Value.Out;

// after — the simultaneous deconstruction C# gives for free
(inst.Value.Out, inst.Value.Arg) = (inst.Value.Arg, inst.Value.Out);
```

Note the tell in the "before": the very next statement of the same Go function swaps two plain *locals* (`matchOut, matchArg = matchArg, matchOut`) and was already emitted correctly as `(matchOut, matchArg) = (matchArg, matchOut);` — the divergence was purely the target *shape*. The consequence was silent: every `InstAlt` whose empty-match leg needed swapping got a corrupted dispatch, so `regexp` quietly lost its one-pass engine for `^[a-c]*$`, `^(?:a*)$`, `^.bc(d|e)*$` and friends, and `^[a-c]+$` stopped matching `"abc"` at all. A field write is a write to existing storage exactly as the index and star-deref forms are, so it is counted as reassigned like them — which also aligns single-selector assignments (`h.flags &= ^writing`) with the narrowing-cast rendering a plain-ident target already got. (Guarded by the `ParallelAssignmentHazard` extension — a pointer-receiver field swap, a cross-struct rotate reading pre-assignment values, and a package-var swap; and by the `RangeVarReassign` / `AndNotAssignNarrow` goldens, whose re-baselines are this routing change.)

## A target in PARENTHESES is the target inside them

Go reads the parentheses of `(*p), y = y, (*p)` as grouping alone. The converter decides from a target's syntax whether it is a variable, an element, a field or a dereference, and with that whether the statement is one deconstruction, so `parenTargets.go` removes a target's parentheses from the loaded syntax before any function body is read. That holds for the targets of `=`, `op=`, `++` and `--`, of a range clause and of a select case's receive, and for a plain name, field or element that the target reaches through (`(a)[i]`, `(s).f`). `(*p).f` keeps its parentheses, which bind the dereference, and an operand on the right keeps its own.

<!-- source: src/tests/Behavioral/ParenthesizedTargets/main.go:36 -->
```go
	(*p), y = y, (*p)
```
<!-- source: src/tests/Behavioral/ParenthesizedTargets/main.cs.target:37 -->
```csharp
    (p.Value, y) = (y, (p.Value));
```

Before that, each decision saw the parentheses and none matched, so the statement was written as `(p.Value) = y; y = (p.Value);`, which loses a value, and a right side that panics left the first target stored. (Guarded by the `ParenthesizedTargets` behavioral test, and by `TestAParenthesizedTargetEmitsAsThePlainOne`, which converts one program with and without the parentheses and compares the text.)

## A target within one that is stored after the statement is stored after it too

A C# array or struct that a pointer may refer to is stored in place, `a.Assign(aᴛ1)`, after the tuple assignment. Go stores the targets from left to right, so a later target that lies within that array or struct has to follow it: it gets a temporary of its own type, and its store comes after the whole value's.

<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.go:77 -->
```go
	a, a[0], a[1] = d, 10, 11
```
<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.cs.target:132-135 -->
```csharp
    (var aᴛ4, nint aᴛ5, nint aᴛ6) = (d.Clone(), 10, 11);
    a.Assign(aᴛ4);
    a[0] = aᴛ5;
    a[1] = aᴛ6;
```

Go takes a target's index and pointer operands before it stores anything. Where one of the statement's own stores can change them, the location is taken ahead of the tuple assignment, as a `ref` local:

<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.go:84 -->
```go
	a, i, a[i] = d, 2, 10
```
<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.cs.target:146-149 -->
```csharp
    ref var aᴛ12 = ref a[i];
    (var aᴛ11, i, nint aᴛ13) = (d.Clone(), 2, 10);
    a.Assign(aᴛ11);
    aᴛ12 = aᴛ13;
```

A map element is no location, and C# reads the map of `m["k"]` when it stores the element, after the targets ahead of it. Where one of those can store the map itself, the map is taken first, so the entry goes into the map that was there before, as in Go:

<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.go:245 -->
```go
	m, m["k"] = fresh(), 10
```
<!-- source: src/tests/Behavioral/WholeValueAndItsParts/main.cs.target:447-449 -->
```csharp
    var evalᴛ1 = fresh();
    var mᴛ1 = m;
    (m, mᴛ1["k"]) = (evalᴛ1, 10);
```

`tupleTargetOverlap.go` decides which targets can overlap. Each target is read as a variable and the steps from it: a field, an index, a pointer. Two targets are apart when their steps name different fields or different constant indexes, or when neither type can hold the other; everything else counts as overlapping. A target that is apart from every earlier in-place one stays in the tuple, so `h.a, h.n = d, 10` keeps its form. In `rows[idx], n = f()`, whose results go through temporaries, the location is taken after the call, since `f` can change `idx`.

Go evaluates the targets from left to right. Where the place of a later target is taken ahead of the statement, the calls of the targets before it are taken ahead as well, so they still run first:

<!-- source: src/tests/Behavioral/OperandOrderMultiAssign/targets.go:51 -->
```go
	mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 1)] = mark("v", 5), mark("w", a)
```
<!-- source: src/tests/Behavioral/OperandOrderMultiAssign/targets.cs.target:67-71 -->
```csharp
    var evalᴛ1 = mark("n", n);
    var evalᴛ2 = mark<nint>("i", 1);
    ref var valᴛ1 = ref mark("s", x.s)[mark<nint>("j", 1)];
    (evalᴛ1[evalᴛ2], var valᴛ2) = (mark<nint>("v", 5), mark("w", a));
    valᴛ1.Assign(valᴛ2);
```

The values on the right run after all of them, and the first target stays in the tuple, since nothing but its calls has to move. A range clause that assigns follows the same rule at the top of its body. (Guarded by `OperandOrderMultiAssign`'s `targets.go`, output-compared against `go run`; `lastTargetTakenAhead` in `assignStoreOrder.go` owns the rule.)

A target that panics still stores nothing before it ([Known issues](../KnownIssues.md#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go)). (Guarded by the `WholeValueAndItsParts` behavioral test and by `TestTargetsThatOverlapAreStoredInOrder`.)

## A STAR-DEREF of a CALL result counts as a reassignment — the last shape of the classification gap

The paren-deref *index* form and the *selector* form above each closed one hole in the target
classifier. The third and last is a **star-deref whose operand has no ident root at all**: `getIdentifier`
unwraps index/star/selector/chan/array/map nodes but has no `CallExpr` arm, so `*l.Ptr(i)` — the deref of
a method that returns a pointer *into* a backing store — resolved to a nil root. It then reached neither
the selector arm nor the index arm of the `ident == nil` branch, and the plain-ident star arm
(`*v = …`) lives in the `ident != nil` branch it never entered. The target was counted as **neither**
reassigned nor declared, no tuple-path gate was satisfied, and the parallel assignment shattered:

```go
// internal/trace/internal/tracev1/parser.go (oldtrace before Go 1.26) — Events.Swap, the only mutator sort.Stable calls
func (l *Events) Swap(i, j int) { *l.Ptr(i), *l.Ptr(j) = *l.Ptr(j), *l.Ptr(i) }
```
<!-- illustration: not converter output -->
```csharp
// before — the second store re-reads the slot the first just overwrote, so the
// swap is a NO-OP that duplicates element j over element i
l.Ptr(i).Value = l.Ptr(j).Value.ΔClone();
l.Ptr(j).Value = l.Ptr(i).Value.ΔClone();

// after — the simultaneous deconstruction
(l.Ptr(i).Value, l.Ptr(j).Value) = (l.Ptr(j).Value.ΔClone(), l.Ptr(i).Value.ΔClone());
```

This is the same package the paren-deref fix repaired one layer down (that one fixed the oldtrace *order*
heap; this is the event list the parser sorts at the end of `parse`), and it was the last converted-code
divergence in `internal/trace`. The failure mode is worth noting because it is **not** a sorting complaint:
a corrupted `Swap` makes `sort.Stable` duplicate and lose events, and the damage is reported much later by
the old-trace parser's own post-pass consistency checks — `p 3 is running before start`, `previous sweeping
is not ended before a new one` — which read like trace-semantics bugs and point nowhere near the assignment.
It is also why the divergence hid for so long: `sort.Stable` performs no swaps on an already-ordered input,
and the event stream only acquires inversions from the `EvGoSysExit` timestamp rewrite that runs immediately
before the sort. Only traces with enough syscall traffic to reorder anything ever exercised the broken
`Swap`, so 10 of the 12 old-trace fixtures passed and the two `stress` fixtures failed.

Counting such a deref as a reassignment is scoped to **multi-target** assignments: simultaneity is the only
property at stake, and a single-element `*(*T)(p) = v` has no hazard to fix. That single-element form is also
the overwhelmingly common one — nearly all the `*(*T)(p) = v` unsafe-write idiom, much of it in `reflect/value.go`<!--
213 sites in the converted corpus at Go 1.23.12, 60 in reflect/value.go alone --> — so leaving them on their existing
path holds the
change's emission footprint to the one site in the Go tree that is genuinely a parallel deref assignment.
(The single-element form was measured to emit identically on either path, so the scoping buys footprint,
not correctness.)
(Guarded by the `PointerReceiverSliceSwap` extension — a `cell`/`cells` pair mirroring oldtrace's
`Event`/`Events`, exercised by disjoint swaps, a full reversal, and a selection sort driven entirely by the
call-deref swap, output-compared vs `go run`; the pre-fix converter leaves all three visibly uncorrected.)

## A dereferenced pointer CONVERSION as a tuple target writes through `.Value`
A single assignment to `*(*T)(p)` writes through the converted box, `(@unsafe.Pointer.To<T>(p)).Value = v`. The tuple
target was rendered as a read instead, with the prefix `~` dereference, which is a value and not a variable,
so a parallel assignment through two such targets did not compile (CS0131). modernc.org/libc's `qsort.go`
swaps elements this way:<!-- sqlite-cs row S14 -->

```go
*(*uint64)(unsafe.Pointer(p)), *(*uint64)(unsafe.Pointer(q)) = *(*uint64)(unsafe.Pointer(q)), *(*uint64)(unsafe.Pointer(p))
```

Each tuple target now takes the single assignment's `.Value` spelling, and the right-hand reads keep `~`, so the
statement stays one simultaneous deconstruction, like the Go line: `((@unsafe.Pointer.To<uint64>((@unsafe.Pointer)p)).Value,
(@unsafe.Pointer.To<uint64>((@unsafe.Pointer)q)).Value) = (~@unsafe.Pointer.To<uint64>((@unsafe.Pointer)q), ~@unsafe.Pointer.To<uint64>((@unsafe.Pointer)p));`.
Every such target was a compile error before, so no compiled corpus file changes. (Guarded by
`ParallelDerefCastAssign`: a swap through `uintptr` addresses, a three-way rotate through `unsafe.Pointer`, and a
swap of an address with itself, output-compared vs Go.)

## An address-taken reference-typed local heap-boxes too — `Ꮡ(value)` copies are only for reads
An INHERENTLY heap-allocated local (interface/pointer/slice/map/chan/func) is already a
reference, so escape analysis blanket-marks it, and without a box `&local` would take the
`Ꮡ(value)` **copy** constructor. That is only sound when nothing
writes through the pointer: dwarf's `zeroArray(&typ)` (with `typ Type`, an interface local)
writes `*t = &tt` in the callee, and the copy-box silently dropped the write (C# printed the
un-replaced value — a behavioral divergence, not a compile error). The box predicate
(`identHasHeapBox`) boxes such a local when its address is **genuinely taken** — by a
capturing closure (the pre-existing box-ref-var case) or anywhere in the current function
(memoized `&ident` scan) — so `&swapped` references a real aliasing box:

```go
var swapped Animal = Dog{}
replaceAnimal(&swapped)      // callee: *a = &Cat{}
```
<!-- source: src/tests/Behavioral/InterfaceCasting/InterfaceCasting.cs.target:163-166 -->
```csharp
ref var swapped = ref heap<Animal>(out var Ꮡswapped);

swapped = new Dog();
replaceAnimal(ref swapped);
```

The callee writes through the SAME storage ("Meow!"). Here `replaceAnimal`'s pointer parameter is
ref-lowered (`ref Animal a`), so the call passes the box's slot by `ref`; a callee that keeps a
`ж<Animal>` parameter receives `Ꮡswapped` itself.

Details: the box declaration always uses the parameterless `heap<T>(out …)` form for these
(`new Animal()` on an interface is CS0144, and the reference-like zero value is exactly what
the box provides); a `[]T` slice local routes to `heap<slice<T>>` (the array-branch prefix
test mistook `[]` for an array and emitted a mismatching `heap<array<T>>`); and the
pointer-form ident render in convIdent deliberately keeps the PLAIN value render for these
locals (`new Middle(Inner: inner)` wants the held pointer; only an explicit `&inner` wants
the `ж<ж<T>>` box, via convUnaryExpr). Non-escaping and never-addressed reference locals are
unchanged (no churn). (Guarded by `InterfaceCasting`'s `replaceAnimal` — the swap is visible
through the original variable; the churned goldens `PointerToPointer`,
`UnsafePointerReinterpret`, `DerefPointerToField`, `PointerCastSliceRange`,
`EscapedLoopVarSiblingIndex` all re-verified against Go.)

## An address-taken NAMED RESULT heap-boxes too
A named result is declared in the function signature, not by any body statement, so the escape
analysis' define-walk never reached it — it was analyzed only when it also happened to sit on a
`:=` LHS somewhere. A named result whose address is taken but which is never `:=`-reassigned
(text/tabwriter's `func (b *Writer) flush() (err error) { defer b.handlePanic(&err, "Flush"); … }`,
where the deferred handler writes `*err = nerr.err`) was therefore left unboxed: `&err` fell back to
the `Ꮡ(err)` **copy** box, so the handler wrote a copy while `return err` read the original —
silently dropping the error (Go promotes an address-taken named result to the heap). The escape
analysis walks every named result and marks it escaping when its address is genuinely taken
(`&err`, `&err.field`, `&err[i]`), so the existing heap-box machinery boxes it at entry — the box
`Ꮡerr`, the deferred handler's write through the pointer, and the final `return err` all reference
one slot:
```go
func (b *Writer) flush() (err error) { defer b.handlePanic(&err, "Flush"); … }   // handlePanic: *err = e
```
<!-- source: src/core/text/tabwriter/tabwriter.cs:513-514, 518-525 -->
```csharp
private static ref readonly @string flushˢ => ref flushˢᵇ;
private static readonly @string flushˢᵇ = "Flush"u8;
…
internal static error /*err*/ flush⁔(/*this*/ ж<Writer> Ꮡb) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var b = ref Ꮡb.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    defer(Ꮡb.handlePanic, Ꮡerr, flushˢ, ref ᒐ, recovers: true);
    b.flushNoDefers();
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡerr.ValueSlot; }
```
The box `Ꮡerr` is declared before the `try`, and `err` is an alias of its slot inside it. The deferred
handler is given the box itself, not a box of a copy, and the final `return` reads the slot the handler
wrote. `flushˢ` is the hoisted `"Flush"` literal, and `flush⁔` is the method's body (a `⁔` name; the
Go-named `flush` forwards to it).

The trigger is address-taken **specifically** — a named result merely referenced or written inside a
closure is not boxed (a C# closure already captures the outer local by reference), so a common
`defer func(){ err = wrap(err) }()` result keeps its plain declaration (no churn). The verdict is
only ever SET true, so a result whose address is never taken is byte-unchanged. Function literals
take the same treatment. (Guarded by `NamedResultAddressEscape` — an error result written through
`&err` by a deferred handler and a value `int` result mutated through `&n`, output-compared vs Go;
`PointerToInterfaceParamDeref` re-baselined to the box form, its output unchanged since its handler
only *reads* `*err`.)

Go also takes `&r` **implicitly** for a named result, in the same two forms the value parameter and
value receiver arms below already handle: a call of a capture-mode (direct-ж) pointer method on the
result or on a value-field chain rooted at it, and a pointer-method value of it. A direct-ж method's
only emitted receiver is the box `ж<T>`, so before the named-result arm took the call form an unboxed
result failed to compile (CS1929), and the chain form `Ꮡ(h).Ꮡinner.Add(…)` compiled through a **copy**
box and dropped the method's writes. The shape is modernc.org/mathutil's `NewInt128FromFloat32`
calling `r.SetBigInt(bi)` on its named result, where `SetBigInt` uses its receiver pointer as a value
(`fmt.Errorf("%T…", x)`):
```go
func fromInt(v int64) (r Int128) {
	r.SetBig(v)
	return r
}
```
<!-- source: src/tests/Behavioral/NamedResultCaptureModeReceiver/main.cs:22-27 -->
```csharp
internal static Int128 /*r*/ fromInt(int64 v) {
    ref var r = ref heap(new Int128(), out var Ꮡr);

    Ꮡr.SetBig(v);
    return r;
}
```
A named slice, map or chan result is a reference already and boxes only for this recorded reason, as
the parameter arm does. (Guarded by `NamedResultCaptureModeReceiver` — struct results with a body write
before the call and a bare return, the value-field chain form, and a named slice result whose method
appends through its receiver, output-compared vs Go.)

## An address-taken VALUE PARAMETER heap-boxes too
A value parameter, like a named result, is declared in the **signature** — not by any body statement —
so the escape analysis' define-walk never reached it either. Parameters were additionally kept out of
the full escape analysis on purpose, which left exactly **one** parameter trigger in the pass: the
capture-mode-method check (`markCaptureModeBoxedParams`; see *A capture-mode method called on a value
PARAMETER* under [Capture-mode methods called through a value field of the receiver](pointers.md#capture-mode-methods-called-through-a-value-field-of-the-receiver)). A plain `&param` was not a trigger, so `&r` fell back to the call-site `Ꮡ(r)`
**copy** box — it compiles, and silently drops every write the callee makes through the pointer:

```go
func DrawMask(dst Image, r image.Rectangle, src Image, sp image.Point, …) {   // image/draw
	clip(dst, &r, src, &sp, mask, &mp)   // clip narrows r (and sp/mp) IN PLACE
	if r.Empty() { return }              // …but the narrowed r was never seen
```

The escape pass marks a value parameter whose address is genuinely taken — `&r`, `&r.field…`
(a value-field chain rooted at the parameter), or `&r[i]` — via **`objectAddressTaken`**, the same
generic per-object scan the named-result arm above uses. <!-- history: renamed from
namedResultAddressTaken when it came to serve both signature-declared categories. --> The existing entry-time box
machinery then boxes
the parameter at entry, exactly as the capture-mode trigger does:

```go
func readOnlyParam(r Rect) (int, int) {
	p := &r
	return p.Min, p.Max
}
```
<!-- source: src/tests/Behavioral/AddressOfParamWrite/main.cs.target:50-55 -->
```csharp
internal static (nint, nint) readOnlyParam(Rect rʗp) {
    ref var r = ref heap(rʗp, out var Ꮡr);

    var p = Ꮡr;
    return (p.Min, p.Max);
}
```

The box is an ENTRY-time box, never a call-site copy. When every address-connected use of the
parameter instead feeds a callee whose pointer parameter is ref-lowered, the parameter needs no box
at all and the call passes it by `ref`: `func clipParam(r Rect) Rect { clip(&r, 5, 5); return r }`
emits `clip(ref r, 5, 5);` over a plain `Rect r` parameter, and the callee still writes the storage
the body reads back.

Entry-time boxing is what preserves Go's semantics on both sides: the callee's writes are visible to
the rest of the body, and the **caller's** argument stays untouched (the parameter is still by-value —
the box is initialized from the incoming `ʗp` copy). The `&param.field` form renders through the box
accessor (`Ꮡb.of(Box.ᏑR).of(Rect.ᏑMin)`) and `&param[i]` through `Ꮡa.at<E>(i)` — the latter
superseding, at its parameter sites, the array-parameter fallback that copy-boxed the `array<T>`
*wrapper* (`Ꮡ(value).at<byte>(0)`, kept for any array base that still owns no box) and was correct
only because the wrapper shares its `T[]`. An ARRAY param folds its Go by-value clone into the box
init: `ref var a = ref heap(aʗp.Clone(), out var Ꮡa);`.

**An INHERENTLY-HEAP parameter takes only the BARE `&p` form** (`paramAddressTakenNeedsBox`). A
slice/map/chan/interface/func — and a type parameter, whose underlying is its constraint interface —
is already a reference, so only the address of the reference *variable itself* needs a box; `&p[i]`
addresses the **shared backing array**, which the emitted element form `Ꮡ(p, i)` already aliases
correctly, and Go likewise does not heap-promote a slice header for an element address. This mirrors
`identHasHeapBox`'s own box gate, which is what makes the restriction load-bearing rather than an
optimization: marking a verdict that gate then refuses would leave `identEscapesHeap` set with **no**
box, and that map is read raw by the capture analysis and several emitters. Measured on the first cut
(which did not restrict), about a third of the newly-boxed parameters were `&s[i]`-only slices<!-- 48 of 149 --> —
including
`unicode.is16`/`is32`, `slices.Equal`/`Index`, `subtle.XORBytes`, `crypto/internal/alias`, and the
Windows syscall buffer paths — every one allocating a box per call for no semantic gain.

**The analysis trigger and the emission gate must move together.** `markCaptureModeBoxedParams`
records the reason and `paramBoxReasonHolds` (read by visitFuncDecl's parameter preamble, its
`processPotentialCapture` box-ref arm, and convFuncLit's literal prologue) re-verifies it against the
declaring ident; a reason recorded by analysis but missing from the gate leaves body uses referencing
a box that was never declared (CS0103), and the reverse declares a box nothing references. Both gained
the address-taken trigger in the same change. The gate stays *narrow* in the other direction: a param
that leaks into `identEscapesHeap` some other way — a mixed `data, pc, line := …` define re-uses the
param object, so the define walker escape-analyzes it (debug/gosym's `slice`) — still keeps its
historical unboxed emission. Function-literal params take the identical treatment
(`funcLitHeapBoxParamIdents`), and a boxed param referenced from a nested closure is box-ref'd rather
than snapshot-copied (the `CaptureModeParamClosure` case under [Capture-mode methods called through a value field of the receiver](pointers.md#capture-mode-methods-called-through-a-value-field-of-the-receiver)), so the closure, the body, and the callee
all share the one parameter variable Go gives them.

This was the **fifth** path in the `Ꮡ(value)` copy-box family, after the pointer-to-array element,
the slice/array field of a receiver, the field-addressed value local, and the named result — and the
**value RECEIVER**, below, is the sixth and last. The corpus consumers the parameter arm corrects are
all silent-wrong-answer bugs, not compile errors:

| Package | Site | Before → after |
|---|---|---|
| `crypto/x509` `parser.cs` | `parseValidity(der cryptobyte.String)` calls `parseTime(&der)` **twice** | two independent `Ꮡ(der)` copies → one `Ꮡder`: the DER cursor now advances, so `notAfter` is parsed from the bytes after `notBefore` instead of re-parsing the same ones. `parseName`, `forEachSAN`, `parseBasicConstraintsExtension`, `parseExtKeyUsageExtension` and `parseCertificatePoliciesExtension` have the same non-advancing-cursor shape (`der.ReadASN1(&der, …)`). |
| `crypto/x509` `verify.cs` | `Verify(opts VerifyOptions)` → `systemVerify(&opts)`, `isValid(…, &opts)`, `buildChains(…, &opts)` | three separate copies → one shared `Ꮡopts`. |
| `net/http` `server.cs` | `Serve(l net.Listener)` registers `trackListener(&l, true)` and defers `trackListener(&l, false)` | the register and deregister boxed **different** copies, so the deregister's `delete(srv.listeners, ln)` could never match the registered key — every served listener leaked. Now both pass `Ꮡl`. |
| `database/sql` `sql.cs` | `(*Rows).close(err error)` → `fn(rs, &err)` plus a `withLock` closure that assigns `err` | the hook's `*err = …` wrote a copy while `return err` read the original. Now the closure (`Ꮡerr.ValueSlot = …`), the hook, and the return share one slot. |
| `testing/slogtest` `slogtest.cs` | `wrapper.Handle(…, r slog.Record)` → `h.mod(&r)` then `h.Handler.Handle(ctx, r)` | `mod` mutated a copy, so the wrapped handler received the **unmodified** record — the whole wrapper mechanism was a no-op. |

(Guarded by the `AddressOfParamWrite` behavioral test — a value parameter clipped in place through
`&r` by a callee that writes, a `&param.field` bump, an `&param[i]` bump on an array parameter, and
three controls that must not change: a read-only `&param`, an address-taken *local*, and a parameter
whose address is never taken; the caller's own argument is printed after the call to prove it stayed
untouched. Output-compared vs `go run` — under the pre-fix emission the three write cases all printed
the unmodified input.)

**The value RECEIVER is the same category — and it closes the family.** A method's receiver is the
*third* thing declared in a signature rather than by a body statement, so it failed for exactly the
reason the named result and the value parameter did: it arrives on `funcDecl.Recv`, which neither the
define-walk nor `markCaptureModeBoxedParams` (which walks `funcType.Params`) ever reaches. Two
distinct symptoms, both closed by **`markAddressTakenBoxedReceiver`**:

| Go (receiver starts `Box{Rect{0,16}, 6}` / `Trio{7,8,9}`) | Pre-fix C# | Go says | Pre-fix C# said |
|---|---|---|---|
| `func (b Box) Bumped() int { bumpBox(&b); return b.Tag }` | `bumpBox(Ꮡ(b));` | `16` | `6` |
| `func (b Box) Clipped() … { clip(&b.R, 5, 5) … }` | `clip(Ꮡ(b).of(Box.ᏑR), 5, 5);` | `5 5` | `0 16` |
| `func (a Trio) Elem() … { bump(&a[1]) … }` (array receiver) | `bump(Ꮡa.at<nint>(1));` | `7 18 9` | **CS0103** — `Ꮡa` never declared |

The array-receiver row is not a silent wrong answer but a **hard compile error**: `convUnaryExpr`'s
array-base copy-box fallback (`Ꮡ(value).at<E>(i)`, kept for an array base that owns no box) is keyed on
`identIsParameter`, and the receiver is deliberately *not* a parameter in that model — so the naive
identity-box form was emitted for a box nothing declared. Giving the receiver a real box fixes both
symptoms with one mechanism.

The convention is the parameter's, reused verbatim rather than invented: the incoming value takes the
`ʗp` name and the entry preamble re-declares the Go name as the boxed ref alias, with an ARRAY
receiver folding its Go by-value clone into the box init exactly as an array parameter does.

```go
func (b Box) BumpedRecv() int { bumpBox(&b); return b.Tag }
func (b Box) ReadOnlyRecv() (int, int) { p := &b; return p.R.Min, p.Tag }
```
<!-- source: src/tests/Behavioral/AddressOfParamWrite/main.cs.target:71-74, 93-98 -->
```csharp
public static nint BumpedRecv(this Box b) {
    bumpBox(ref b);
    return b.Tag;
}
…
public static (nint, nint) ReadOnlyRecv(this Box bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var p = Ꮡb;
    return (p.R.Min, p.Tag);
}
```

`ReadOnlyRecv` keeps a real pointer, so its receiver takes the `ʗp` name and the boxed alias.
`bumpBox` takes a ref-lowered pointer parameter, so every address-connected use of `b` in `BumpedRecv`
feeds a `ref` position and the receiver needs no box at all: the call passes `ref b` over the plain
receiver. An array receiver whose address only feeds ref-lowered calls likewise keeps its by-value clone
as a plain `a = a.Clone();` and passes `ref a[1]` (`BumpedElemRecv`, the same golden).

**The public surface is unchanged**, which is what makes the rename safe: only the receiver's *name*
moves, never its C# type, so the method stays the value-receiver extension Go's method set requires —
still callable on a value, still callable through a pointer (which copies into the receiver, so the
caller's own variable is untouched, matching Go), and still satisfying an interface it implements by
value. `RecvGenerator` is unaffected because it is gated on `IsRefRecv` (`this ref T`), and a value
receiver never carries `ref`. The box
is an implementation detail of the body, exactly as the parameter `ʗp` + heap preamble is.

Analysis and emission move together here too — `markAddressTakenBoxedReceiver` records and
**`recvBoxReasonHolds`** (read by `paramNeedsHeapBox`, which consults `funcDecl.Recv` before the
params walk) re-verifies. The receiver's reason set is deliberately **narrower** than a parameter's:
just the address-taken predicate. A capture-mode (direct-ж) receiver is already served by
`packageDirectBoxReceiverMethods`, which emits the box *as* the receiver instead of renaming it, and a
receiver the capture analysis routed to box-ref storage must never take the `ʗp` form at all — so
neither `bodyCallsCaptureModeMethodOn` nor `isLambdaBoxRefVar` joins the receiver gate.

The receiver reuses `paramAddressTakenNeedsBox`, so an inherently-heap receiver still boxes only for
the bare `&r`. **That restriction rejects no site in the converted standard library**, unlike the parameter
arm's, and the reason is worth recording: the parameter over-boxings came from the first
cut *also* recording `packageCaptureModeBoxIdents`, which forces `identHasHeapBox` to grant a box. The
receiver arm never records it, so for a `&r[i]`-only slice receiver `identHasHeapBox`'s own gate
refuses the box independently and the emission is byte-identical either way. The restriction is kept
because it keeps the analysis verdict and that gate in **agreement**: marking a verdict the gate then
refuses leaves `identEscapesHeap` set with no box, and that map is read raw by the capture analysis and
several emitters.

<!-- Corpus footprint of the fix, from a two-seeded-root A/B (master converter vs fixed, both reconverting
every project into their own temp root)(305 projects; 3 receiver sites across 2 files): the receiver sites
`encoding/base64`'s
`WithPadding` and `Strict` and `encoding/base32`'s `WithPadding`, each `func (enc Encoding) … *Encoding`
returning `&enc`. All three are *correct-by-luck* under the old emission: `&enc` is the last operation,
after every mutation, so the `Ꮡ(enc)` copy carried the mutated value out. They are now one storage
identity rather than two, at the same single allocation. That there is no live victim is the point —
this path was closed at its root rather than after a sixth package was found broken by it. -->

**The receiver decision is MODE-STABLE, structurally** — `-stdlib` and `-tests` cannot disagree about
it, and that is worth stating because the sibling category *can*. A package-level var's address may be
taken by the package's own `_test.go`, which a production `go/packages` load never sees, so the storage
shape has to be reconciled deliberately (see
[A global addressed only by the package's own `_test.go` is still heap-boxed](struct-types.md#a-global-addressed-only-by-the-packages-own-_testgo-is-still-heap-boxed)).
A **receiver is function-scoped**: its address can only be taken inside its own method body, and a production
method's body is production source that no `_test.go` can add a
statement to. `markAddressTakenBoxedReceiver` reads `funcDecl.Recv` against `funcDecl.Body` and nothing
else, so admitting test files to the analysis universe cannot change its answer. Measured against the
claim rather than assumed: a whole-stdlib `-stdlib` reconvert and the `-tests` pipeline's regenerated
production `.cs` for `encoding/base32` and `encoding/base64` are byte-identical. <!-- A board row read the
opposite from a go2cs.exe built before this fix, and filed the resulting sweep drift as an open
mode-instability that must never be banked; the retraction, and the bank, are in
docs/phase4/BOARD-next-validation-candidates.md. -->

(Guarded by the same `AddressOfParamWrite` behavioral test, extended: a value receiver bumped in place
through `&b`, a `&recv.field` clip, a `&recv[i]` bump on an ARRAY receiver, and four controls that must
not change — a `&recv[i]` on an inherently-heap **slice** receiver, a read-only `&recv`, a pointer
receiver, and a receiver whose address is never taken — plus the two public-surface cases, the boxed
value-receiver method called through a pointer and through an interface. Output-compared vs `go run`.)

## A field-addressed value local heap-boxes — `Ꮡ(x).of(…)` copy-boxes orphan writes
Escape analysis's address-of walk marks `&x` (direct), `&x[k]` (element) and a value-field selector:
without the selector arm a value-struct local whose FIELD address is taken in plain assignment
(or composite-literal / return) position would stay unboxed, and convUnaryExpr would fall back to the
`Ꮡ(x).of(T.Ꮡval)` **copy**-box — writes through the pointer would land in the copy and be
silently lost (Go reads the write back through `x`; C# would print the original value — a
behavioral divergence, not a compile error). The walk peels a value-field selector
chain (`x.f1.…fn`, every hop a direct `FieldVal` selection with no pointer indirection) to
its root ident and marks the root escaping, so the emission routes through the identity box:

```go
x := Thing{val: 7}
p := &x.val
*p = 99
return x.val                       // Go: 99
```
<!-- source: src/tests/Behavioral/LocalStructFieldAddr/main.cs:17-20 -->
```csharp
ref var x = ref heap<Thing>(new Thing(val: 7), out var Ꮡx);
var p = Ꮡx.Ꮡval;
p.Value = 99;
return x.val;
```

It returns 99: the pointer aliases `x`'s box.

Multi-hop chains chain the address properties (`&w.inner.val` → `Ꮡw.Ꮡinner.Ꮡval`),
and a field promoted through a VALUE embed roots at the local too (`&o.ev` →
`Ꮡo.of(Outer.Ꮡev)`). A hop that crosses a POINTER — an explicit `w.ptr.val` deref or a field
promoted through an embedded pointer (both are `Selection.Indirect()`) — aliases the
POINTEE's storage instead, so the root deliberately stays unboxed: `w.ptr.Ꮡval`
already writes through the held box. (Guarded by `LocalStructFieldAddr` — plain, nested,
method-body, value-embed-promoted, composite-literal, and return positions plus the
pointer-hop negative control, all output-compared vs Go; the one churned golden
`UnsafePointerParamPin` — `&h.v` under `unsafe.Pointer` — re-verified.)

## A capture-mode method called on a FIELD CHAIN of a local is an address-of too
The selector arm above sees the explicit `&x.field`; Go also takes that address **implicitly**
when a pointer-receiver method is called on the field — `x.i.Add(delta)` is `(&x.i).Add(delta)`.
For a method whose receiver binds `this ref T` the emission needs nothing: C# binds the extension
on `x.i` itself, a genuine ref into the local. A **capture-mode** (direct-ж) method takes `ж<T>`
instead, so the call site must materialize a real pointer — and the escape trigger that boxes the
local recognized only the method called on the var ITSELF (`i.Store(10)`), never on a field chain
rooted at it. Unboxed, emission fell to the `Ꮡ(x).of(…)` copy-box: every atomic write landed in a
fresh copy per occurrence, and every read minted another (in sync/atomic's own tests<!-- the package's
entire 43-divergence Phase-4 residual -->, `x.i.Add(delta)` returned the right value while `x.i` read back zero).
`bodyCallsCaptureModeMethodOnObject` accepts a value-field chain rooted at the target
(`storageChainRootsAtIdent`, the same root walk the explicit-`&` arm uses, whose
`Selection.Indirect()` gate keeps a pointer-crossing chain excluded), so the local heap-boxes and
the call routes through its identity box:

<!-- source: src/tests/Behavioral/CaptureModeFieldAddress/main.go:57-61 -->
```go
	var x struct {
		i atomic.Int32
	}
	x.i.Store(7)
	fmt.Println("anon:", x.i.Add(1))
```
<!-- source: src/tests/Behavioral/CaptureModeFieldAddress/main.cs.target:57-59 -->
```csharp
    ref var x = ref heap(new anonStruct_x(), out var Ꮡx);
    Ꮡx.of(anonStruct_x.Ꮡi).Store(7);
    fmt.Println("anon:", Ꮡx.of(anonStruct_x.Ꮡi).Add(1));
```

Each call aliases `x`'s box, so `x.i` reads the write back.

The analysis trigger and the emission-side re-verification (`paramBoxReasonHolds`) read the SAME
predicate, so value parameters take the widening in the same motion (`func f(x holder)` calling
`x.i.Store(3)` boxes `x` at entry, `ref var x = ref heap(xʗp, out var Ꮡx)`). A pointer-receiver
method that is NOT capture-mode stays untouched — `w.c.inc()` binds `ref w.c` in place, and
promoting for it would heap-box every local that calls any pointer-receiver method. (Guarded by
`CaptureModeFieldAddress` — local, value parameter, type-switch binding and lifted anonymous
struct, plus the non-capture-mode control, all output-compared vs Go.)

## The same chain one level up: `&recv.f1.f2` on a POINTER RECEIVER
The two sections above cover the LOCAL. The identical shape rooted at a **pointer receiver** is the
more dangerous of the two, because the receiver is already a pointer in Go, so the address is
unambiguously real and a lost write is unambiguously a bug. <!-- history: fixed 2026-08-23. -->

The converter recognised only the ONE-hop form `&recv.field`, which emits the field box
`Ꮡrecv.of(T.Ꮡfield)` and marks the method direct-ж so that box exists. A DEEPER chain matched no arm
and fell through to `Ꮡ(recv.f1).of(T.Ꮡf2)` — the `Ꮡ(value)` **copy**-box — so every write through the
returned pointer went into a temporary. It compiled, it ran, and it printed wrong numbers.

```go
func (b *Builder) incrementSectionCount() error {          // vendor/golang.org/x/net/dns/dnsmessage
	var count *uint16
	switch b.section {
	case sectionQuestions:
		count = &b.header.questions                        // header is a VALUE struct field
	...
	}
	*count++                                               // ... and this increment was LOST
}
```

<!-- illustration: not converter output -->
```csharp
// before — count points into a heap copy of b.header; b.header.questions never moves
count = Ꮡ(b.header).of(dnsmessage_package.Δheader.Ꮡquestions);

// after — chained from the receiver box, so the write lands in the real field
count = Ꮡb.of(Builder.Ꮡheader).of(dnsmessage_package.Δheader.Ꮡquestions);
```

Consequence in the corpus: the DNS message Builder's header counts stayed at zero, so every message
it produced carried a question section with `QDCOUNT=0`. Any conformant parser answers
`ErrSectionDone` to that, which is why the symptom surfaced three levels away as an unexplained
resolver timeout rather than as anything resembling a lost write. The census over every
address-of site found the hazard only at write-context sites in that one function.<!-- 5,565 address-of sites; four
write-context sites -->

Both halves moved together, and that is the part worth remembering:

- `convUnaryExpr`'s receiver arm walks the chain (`receiverValueFieldChain`) and folds one `.of(…)`
  per hop. A single-hop chain reproduces the previous string byte for byte, so no existing site moved.
- `bodyTakesReceiverFieldAddress` — the scan that MARKS a method direct-ж — walks the same chain, so
  the box the emission reaches for actually exists.

**Every intermediate hop must be a VALUE struct field**, and the walk is type-aware to enforce it. A
pointer-typed hop is already its own box and the pointer-variable arm field-refs through it
correctly (`o.ptr.of(inner.Ꮡb)`); routing it through the receiver would address the pointer's own
storage instead of the pointee's field — the mirror-image defect.

**A deep chain additionally requires the enclosing method to actually BE direct-ж, and skipping that
test is a compile error waiting to happen.** Marking is driven by scanning for an *explicit*
`&recv.f1.f2`; an **implicit** address is invisible to that scan, because there is no `ast.UnaryExpr`
in the tree at all:

```go
func (h *MAC) Sum(b []byte) []byte {   // vendor/golang.org/x/crypto/internal/poly1305
	h.mac.Sum(&mac)                    // Sum is promoted from an embedded field:
}                                      // Go takes &h.mac.macGeneric implicitly
```

Emitting the box form there names a receiver the method does not have — `CS0103: The name 'Ꮡh' does
not exist in the current context`, measured on the full-corpus build. Those sites decline and keep
their value-chain form, which is already correct for them: the receiver binds `this ref T`, so
`h.mac.macGeneric` reaches the real storage and the write lands. Guarded by
`ReceiverNestedFieldAddress` (one hop, two hops, switch-selected pointer written after the switch,
read-back, and the pointer-hop negative control, all output-compared vs Go). Against the un-fixed
converter that guard compiles clean and prints `0` for every value-chain write while the pointer-hop
control still prints `3` — the defect's exact scope, and the reason a guard here had to be behavioral
rather than a golden.


## `Ꮡx.of(T.Ꮡf)` returns ONE view per (box, field) — the field-view cache

Every `recv.field.Method()` whose callee takes a `ж<FieldT>` receiver is emitted as
`Ꮡrecv.of(T.Ꮡfield).Method()`. A fresh `FieldRefBox` per call would cost one counted object per call,
plus the accessor-wrapper weak-table lookup the typed overload pays, at receiver-base and
parameter-base call sites across many stdlib packages. <!-- history: until 2026-09-05 of() minted a
fresh FieldRefBox on EVERY call, 64 B per call (platform not recorded); os's want-zero allocation row
carried exactly one per op. --><!-- The seg-3 sizing censused 965 receiver-base and 218
parameter-base call sites in 52 stdlib packages paying that box after the ref-primary machinery had freed 1,023 of the
2,036 shape sites. -->

With the field-view cache (`golib/ж.Views.cs`)<!-- design: docs/phase4/DESIGN-field-view-cache.md (internal record) -->,
`of()` returns the SAME `FieldRefBox` for the same (box, accessor token) for the box's life — minted
on the first call, reused afterwards. Nothing in the emission changes; what changes is the identity
contract at run time, and it changes in the STRONGER direction: `FieldRefBox.Equals` was already
(source, token) — `&x.f == &x.f` is Go pointer identity, and the address-keyed semaphores in the
hand-owned `sync` / `internal/poll` implementations depend on it — and two calls return the same
object rather than two equal ones. A chain (`Ꮡc.of(Conn.Ꮡin).of(halfConn.ᏑMutex)`) caches its inner hop
on the outer view. The nil box never caches (it is a shared static per `T` with no field to alias).

Where the cache lives is a type gate: a `SlottedStandardBox<T>` carrying one slot (+8 B) is minted by
`Ꮡ<T>()` / `@new<T>()` once `BoxShape<T>.Slotted` is set — by a `[GoBoxViews]` attribute on `T`, or
flipped lazily by the first `of()` asked of any `ж<T>` — and every other box kind (a `StandardBox`
minted before its type flipped, `ElemRefBox`, `NativeBox`) falls back to a per-`T`
`ConditionalWeakTable`. The lazy flip's non-determinism is deliberate and named at the site:
correctness is identical on both paths (the same view comes back), only the COST placement varies
across a process's early life. Guarded by `GolibTests/FieldViewCacheTests.cs` (identity, the byte split
by type, the chain hop, the fallback, the nil box, the negative arm, and concurrent first calls).
<!-- The concurrent-first-calls arm caught a publish race before the cut was announced. -->

The emitted spelling is the field's address property,<!-- since parity seat #32 --> `Ꮡrecv.Ꮡfield.Method()` (`&x.f` is
`Ꮡx.Ꮡf`; [the rule](pointers.md)), and the property hands `of()` the struct's ONE accessor token for the field,
`T.Ꮡf‿`, a `static readonly FieldRefFunc<T, F>` on `T` in `T`'s own assembly. Before it, each `&x.f` site
converted the accessor method group to its own delegate, so one field reached a box as several delegate objects and
the cache matched them by their method: under Native AOT that is `Delegate.Equals` on every lookup that misses the
reference compare. With the token every site passes the same object, and the lookup's first compare,
`ReferenceEquals`, answers it. A site that still passes the accessor (an assembly built before the token, or a
field the property does not serve) reaches the same view by its method, as before; `FieldViewCacheTests` guards
the two meeting under both forms of the match.

## A TYPE-SWITCH BINDING is escape-analyzed like any other local
Every rule above reached a variable through `info.Defs` — and a type-switch guard has no object
there (go/types: *"symbolic variables t in t := x.(type) … the corresponding objects are nil"*;
the real binding is one implicit `*types.Var` PER CASE CLAUSE, in `info.Implicits`). So no
address form on a type-switch binding was ever seen: `d.translate(&t1.Name, true)` handed a
ж<Name> **method** parameter (a method's pointer parameter is never
[ref-lowered](pointers.md#a-pointer-parameter-whose-every-use-is-a-dereference-is-a-ref-parameter--the-ж-box-ref-lowering))<!-- see §10.1 of phase4/DESIGN-zh-box-reduction.md (internal record) --> the `Ꮡ(t1).of(StartElement.ᏑName)` copy-box, and
encoding/xml's Token() namespace translation wrote into a heap copy that `t = t1` then discarded
— a shipped lost write, invisible to every compile gate because the copy READS correctly.

The per-case objects join both analyses: `performEscapeAnalysisForObject` runs the standard
walk for each case clause's implicit var (body uses resolve to it through `info.Uses`, so every
arm matches by object identity), and the ref-lowering locals census tracks the same category, so
a binding whose every address-connected use feeds a lowered position still REVERTS to a plain
stack local — the fixture shapes that already aliased correctly through a lowered `ref Name`
parameter emit byte-identically. A binding of an inherently-heap type (slice, map, pointer, chan,
func, interface, type parameter; a multi-type, `default` or `nil` arm binds at the guard's
interface type) takes the analysis only when its address is needed: a bare `&v`, a pointer-method
value, or a capture-mode pointer-method call. Any other such binding keeps the no-entry state the
capture analysis reads.

On the emission side a C# pattern variable cannot be a ref local, so an escaping binding binds
the pattern to a uniquely-numbered temp and opens the clause with the entry-time box pattern
proven by the escaping-parameter preamble and the select comm-clause binding:

```go
switch t1 := tok.(type) {
case StartElement:
    d.translate(&t1.Name, true)    // write must land in t1
    t = t1                          // …because Go reads it back out
```
<!-- source: src/core/encoding/xml/xml.cs:306-331 -->
```csharp
case StartElement t1ᴛ1: {
    ref var t1 = ref heap(t1ᴛ1, out var Ꮡt1);
    …
    d.translate(Ꮡt1.ᏑName, true);
    …
    t = t1;
```

The gate is `identHasHeapBox` — the exact predicate the body's `&name` emission consults — so the
box is declared iff it is referenced, and a binding with no escaping use keeps the direct
pattern binding byte for byte. (Guarded by `TypeSwitchBindingAddress` — the xml shape through a
ж-parameter method, a held `p := &t1.n` pointer, the direct `&t1` form, and the already-correct
slice-element control `&t1.attr[i]`, all output-compared vs Go.)

**The same box serves a reference-shaped binding and a re-bind arm.** `&v` of a slice, map, pointer,
chan, func, interface or type-parameter binding, and a pointer-method value on it, alias the binding
itself, closure capture or not; so does `&v` in a multi-type, `default` or `nil` arm, whose re-bind
is declared as the box:

<!-- source: src/tests/Behavioral/TypeSwitchBindingAddress/main.go:74-81 -->
```go
case NS:
	show := func() { fmt.Println("slice closure", v) }
	p := &v
	*p = append(*p, 7)
	push := v.Push
	push(8)
	show()
	fmt.Println("slice body", v)
```
<!-- source: src/tests/Behavioral/TypeSwitchBindingAddress/main.cs.target:71-80 -->
```csharp
case NS vᴛ1: {
    ref var v = ref heap(vᴛ1, out var Ꮡv);
    [GoFunc("sliceArm.func1")] void show() {
        fmt.Println("slice closure", Ꮡv.ValueSlot);
    }
    var p = Ꮡv;
    p.ValueSlot = append(p.ValueSlot, (nint)7);
    var push = Ꮡv.Push;
    push(8);
    show();
```
<!-- source: src/tests/Behavioral/TypeSwitchBindingAddress/main.cs.target:169-173 -->
```csharp
default: {
    ref var v = ref heap(x, out var Ꮡv);
    var p = Ꮡv;
    p.ValueSlot = (nint)7;
    fmt.Println("default", v);
```

A captured binding of such a type whose address is never taken keeps its direct pattern binding.
(Guarded by `TypeSwitchBindingAddress`, output-compared vs Go.)
<!-- 2026-12-01, H (COORD 125748Z): G's closure hunt R7 (222 cells, claude/g-hunt-programs e84dfbf67f) and P3's
re-bind FOUND (114131Z item 1). Before the cure each `&v` here was `var p = Ꮡ(v);`, a box of a copy, and the write
was lost: Go printed `slice closure [1 7 8]`, `default 7`, C# `[1]`, `1.5` (RED 8a7e9e0974). Census before the cure,
std production and tests on four flavours: one site, runtime/panic.go:710 (`efaceOf(&r)` in a default arm). -->

## A PACKAGE-LEVEL function literal's own locals are analyzed too
Every heap-box rule above is decided by the escape-analysis pass, and that pass reached a variable
only through its declaring **function declaration**: the driver walked `*ast.FuncDecl` bodies and ran
the define-walk (`:=`, `var`, range/for/if/switch/type-switch init defines) against each body. A
function literal that is not inside any declaration — a **package-level `var` initializer** — hit a
separate arm that marked its parameters and named results but never ran that walk, so **none of its
own locals were ever analyzed** and every one of them stayed unboxed, whatever the body did with it.

That is the shape of every Go test table (`var tests = []struct{ name string; f func() }{{"…",
func(){ … }}}`) and of the `sync.OnceFunc`/`OnceValue` package-level initializers, and it produced
both failure modes at once:

```go
var InitWSA = sync.OnceFunc(func() {          // internal/poll fd_windows.go
    var d syscall.WSAData
    e := syscall.WSAStartup(uint32(0x202), &d)   // fills d
    …
})
```
<!-- illustration: not converter output -->
```csharp
// before — Ꮡ(d) COPY-boxes: WSAStartup filled a copy and the Winsock data was lost (silent)
Δsyscall.WSAData d = new();
var e = Δsyscall.WSAStartup((uint32)0x202, Ꮡ(d));
// after — the identity box, exactly as an in-declaration local has always emitted
ref var d = ref heap(new Δsyscall.WSAData(), out var Ꮡd);
var e = Δsyscall.WSAStartup((uint32)0x202, Ꮡd);
```

The compile-visible half is a capture-mode receiver: sync `mutex_test.go`'s `misuseTests` table does
`var mu sync.Mutex; mu.Unlock()` inside such a literal, and an unboxed `mu` emits the VALUE receiver
form, which binds no `ж<Mutex>` extension overload at all (CS1929 ×16). The define-walk is a
shared helper both arms call, so a package-level literal gets byte-identical treatment to a
declaration body. Literals **nested inside** a declaration were already walked against the enclosing
body (a superset), and the analysis short-circuits per object, so the overlap is a no-op — the
behavioral corpus is byte-identical and the full-stdlib footprint is exactly the three package-level
initializers that needed it (`internal/poll`, `internal/syscall/windows`, `internal/sysinfo`).
(Guarded by `PkgLevelFuncLitLocals` — every declaration form inside a package-level literal (`var`,
`:=`, for/if/switch init, range value, a nested closure) plus a standalone package-level literal and
an in-declaration control, output-compared vs Go.)

## A pointer-receiver METHOD VALUE heap-boxes its receiver — the implicit `(&x).M`
Go's spec makes `c.split` shorthand for `(&c).split` when `c` is addressable and `split` has a
pointer receiver: the method **value** binds a pointer into `c`'s own storage, so every write it
makes through its receiver is visible in `c` afterwards. That is the same escape condition as an
explicit `&c` — just written without the `&`, which is precisely why the address-of walk above could
not see it. The local stayed unpromoted and emission fell back to the copy box `Ꮡ(c).split`: it
compiled and ran, but the method mutated a **copy** and the caller's writes were silently dropped.
bufio's `s.Split(c.split)` is the real site — the scan counter never decremented, so the reader
"stopped with 10000 left to process".

Escape analysis recognizes a method value that selects a pointer-receiver method on the local's
own storage — the bare ident, or a non-indirect value-field chain rooted at it, reusing the same
root walk the explicit-`&` arm uses — and marks it escaping, so the emission becomes the aliasing
box:

```go
c := counter{n: 100}
sum := applyInt(c.dec, 5, 7)       // (&c).dec — Go: c.n is 88 afterwards
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
ref var c = ref heap<counter>(new counter(n: 100), out var Ꮡc);
nint sum = applyInt(Ꮡc.dec, 5, 7);   // Ꮡc aliases c — was Ꮡ(c), a copy
```

The rule is position-general (argument, assignment, composite element, return) and covers value
**parameters** and named **results** as well as locals: a parameter takes the entry-time box
(`ref var c = ref heap(cʗp, out var Ꮡc);`) rather than a call-site copy, exactly as the capture-mode
call form already did — the three emitters that materialize a parameter box share one predicate
(`paramBoxReasonHolds`), so an analysis reason can no longer be recorded without its box being
declared (CS0103). An **inherently-heap** named slice/map/chan receiver takes the box too (`Ꮡ(l)`
would clone the slice header, orphaning `*l = append(*l, v)`).

Three boundaries stay deliberately outside the rule. A direct **call** `c.dec()` is not a method
value: it binds C#'s `this ref counter c` extension receiver against the variable and is already
correct, and promoting for it would heap-box every local that calls a pointer-receiver method. A
**pointer-typed base** (`p.M` where `p` is `*counter`) passes the pointer value and takes no address
of `p`. A **value-receiver** method value (`c.peek`) copies the receiver at evaluation time in Go —
which is what the existing lambda-snapshot emission (`var cʗ1 = c; … cʗ1.peek()`) already does.
(Guarded by `MethodValueReceiverEscape` — local, value parameter, named result, value-field chain,
named-slice, and closure-formed method values, plus all three negative controls, output-compared vs
Go.) A method value bound to a *variable* — `f := c.dec`, `var g func(int, int) int = c.dec`, or
`h = c.dec` — binds the same box (`var f = Ꮡc.dec;`), so a call through the variable writes `c`; no
behavioral test guards that form.

A **blank-identifier element** in a split multi-assign is a C# discard, never a declaration. Go's `_, _, _, _ = a, b, c, d` (a common "mark these used" idiom) is emitted as one bare discard per element with **no** `var` — the per-element discard test keys off each LHS ident, not just the single-LHS case, so every blank stays a discard:

```go
_, _, _, _ = fi, fn, gi, gn
```
<!-- illustration: not converter output -->
```csharp
_ = fi;
_ = fn;
_ = gi;
_ = gn;
```
A blanket `var _` on each would declare `_` once and then collide on every later element (CS0128 "a local named `_` is already defined"). (Guarded by the `BlankIdentifierCollision` behavioral test; runtime hits it in `softfloat64`'s `fdiv64`.)

---

[← Empty Interface (`any`)](empty-interface.md) · [Index](README.md) · [Short Variable Redeclaration (Shadowing) →](shadowing.md)
<!-- {% endraw %} -->
