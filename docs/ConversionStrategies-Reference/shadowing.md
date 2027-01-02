# Short Variable Redeclaration (Shadowing)

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#short-variable-redeclaration-shadowing)

When using Go's short variable declaration syntax, e.g., `x := 2`, a variable can be redeclared in a lesser (nested) scope. The inner declaration "shadows" the outer one: the inner instance is manipulated while the outer value is preserved, and once the inner scope ends the outer variable still holds its original value.

C# forbids a local (or a lambda parameter) from shadowing an enclosing local of the same name (CS0136). So rather than saving and restoring the outer value, the converter **renames** the shadowing inner variable with a `Δ` disambiguation suffix (`x` → `xΔ1`, `xΔ2`, …) and rewrites all references within that scope to the renamed identifier. The outer variable is untouched, so its value is naturally preserved. For example:

<!-- source: src/tests/Behavioral/BuiltinShadowLocal/main.go:16-26 -->
```go
func sumWithLenLocal(buf []int) int {
	if len(buf) == 0 {
		return 0
	}
	len := len(buf) // local `len` initialized from the built-in `len`
	total := 0
	for i := 0; i < len; i++ {
		total += buf[i]
	}
	return total + len // `len` here is the local
}
```

converts to:

<!-- source: src/tests/Behavioral/BuiltinShadowLocal/main.cs:7-17 -->
```csharp
internal static nint sumWithLenLocal(slice<nint> buf) {
    if (len(buf) == 0) {
        return 0;
    }
    nint lenΔ1 = len(buf);
    nint total = 0;
    for (nint i = 0; i < lenΔ1; i++) {
        total += buf[i];
    }
    return total + lenΔ1;
}
```

The local is renamed `lenΔ1`, and the built-in call stays `len(...)`.

The same `Δ` mechanism handles a local shadowing a called built-in (as above), a nested-block variable shadowing a function-level one, an IIFE/closure parameter colliding with an outer local, and a type-switch guard (`switch x := x.(type)`) whose variable shadows an enclosing one — the guard is renamed within the switch (`case T xΔ1:`) while references after the switch still resolve to the enclosing variable, matching Go's scoping.

The nested-block detection holds across a **closed sibling block**: a declaration that *follows* a nested block inside the same enclosing block (runtime `procresize`'s second `trace := traceAcquire()` after an inner `if {…}` that declared its own `trace`) is still checked against enclosing scopes. The shadow tracker's processing flag is shared across the nesting levels of a block tracker, so an inner block's cleanup must *restore* it for the still-open enclosing block rather than clear it — clearing it would make the follow-on declaration skip the check and collide with the function-level local (both emitting `Δtrace`, CS0136). Composition with the collision rename is suffix-based: the function-level local keeps the base name (`Δtrace` after its collision prefix), the shadows number independently of the prefix (`traceΔ1`, `traceΔ2` — a shadow name does not collide, so it takes no `Δ` prefix). (Guarded by the `GlobalShadowedByLocal` extension `nestedBlockShadow` — the three bindings verified by value vs Go.)

A local shadowing a **same-named package function it calls in its own initializer** — `signame := signame(gp.sig)` (runtime `panic.go`) — renames the same way. Go starts the shadow *after* the initializer, so the call resolves to the function; C# scopes the local over its own initializer, so an unrenamed call would bind the (non-invocable) string local (CS0149). Detection is object-accurate: any identifier `go/types` resolves to the *function* while a same-named local exists means Go bound it where the local was not yet in scope (a position guard, "call before the declaration", would exclude exactly the own-initializer case). (Guarded by the `BuiltinShadowLocal` extension — a package `signame` shadowed in its own initializer, values vs Go.)

A **block-scoped `const`** that shadows an enclosing parameter or variable is renamed the same way. `func f(ns int64) { …; const ns = 10e6; use(ns) }` (runtime `notetsleep_internal`) is legal in Go but the inner `const ns` and the param `ns` both emit as `ns` in C# (CS0136). A const is tracked separately from variables — its `go/types` object is a `*types.Const`, not the `*types.Var` the scope stack records — so the shadow-rename pass records a shadowing const separately (detected by the same by-name enclosing-scope check) and rewrites its declaration and every use to `nsΔ1`, leaving the enclosing `ns` untouched. Only a *shadowing* const is renamed (a plain block const keeps its name, no churn). (Guarded by the `ConstShadowsParam` behavioral test — the inner uses bind the const value, the outer uses bind the param.)

Renaming depends on correctly identifying which declarations are *function-level* — the set a nested variable of the same name must avoid (C# forbids the nested one even when the function-level one is declared *later*). A `for init; …` loop's `:=` variable, and a range `:=` key/value, are scoped to their own statement, **not** the function body, so they are deliberately excluded from that set. Recording a for-loop variable as function-level (it is encountered first, in source order) would mask the real function-level variable of the same name declared afterward — `for b := …{} for b := …{} … b := newBucket(…)` — leaving *all three* emitted as `b` and colliding (CS0136). With the for-loop variables correctly treated as inner scopes, they are renamed `bΔ1`/`bΔ2` while the function-level `b` keeps its name. (Guarded by the `ForVarMasksFuncLevel` behavioral test; runtime hit this in `stkbucket`.)

The same forward-collision rule applies at **every block level, not just the function body**. C# CS0136 fires whenever a name is declared in two scopes where one encloses the other, *regardless of declaration order* — so a nested variable must be renamed if the same name is declared anywhere in an enclosing block, whether that declaration appears before or after it in source. The scope-stack walk only records declarations already seen (backward), and the function-level forward set covers only the function body; a variable declared **later in an intermediate enclosing block** would otherwise be missed. To close that gap, each block scope (function body, `if`/`for`/`range`/`switch`/`select` bodies, bare blocks, and `case`/comm-clause bodies) is pre-scanned for its directly-declared names (`:=` and `var`, excluding a control statement's own init `:=`, which is scoped to that statement) when the scope is pushed, so forward declarations are visible to the shadow check. For example, the runtime's `runGCProg` has two `for off := …` loops followed by `off := n - nbits` *in the same enclosing `for {}` body* — the block-level `off` encloses both loops, so the loop variables are renamed `offΔ1`/`offΔ2` while the block-level `off` keeps its name. (Guarded by the `ForVarMasksBlockLevel` behavioral test — distinct from `ForVarMasksFuncLevel`, where the later same-named variable is function-level; runtime's `runGCProg`/`mprof`/`runtime1`/`time` have the shape.)

A **label opens no scope**: a declaration it stands on (`retry: err := open()`, `again: var s string`) is the enclosing
block's own, at function level and below, and the same name in a block ahead of it is renamed. The pre-scans read the
statement below the labels.<!-- gofrs/flock's try, CS0136 before (h4), 2026-12-24 --> (Guarded by `GotoLoopVariables`, scope.go.)

The mirror image — a local shadowing a package-level **GLOBAL** — is resolved the other way: the *global reference* is qualified rather than the local renamed. C# locals are function-scoped, so a local `trace := traceAcquire()` shadows a same-named global `var trace` throughout the function, and an *earlier* read of the global binds to the not-yet-declared local (CS0841; the wrong variable regardless). Renaming the local is the fragile, entangled path (it interacts with collision renames and the shadow-rename counter); instead a use whose ident resolves to a package-level var **of this package** — while a same-named function-level local is declared — is emitted qualified with the package static class: `runtime_package.Δtrace.minPageHeapAddr`, which a local can never shadow. This is the same package-class qualifier the box-field accessor uses for a shadowed owning type (below). Runtime's `traceallocfree.traceSnapshotMemory` reads the global `trace.minPageHeapAddr` before its local `trace := traceAcquire()` (both collision-renamed `Δtrace`); the qualifier is gated so an ordinary global (no shadowing local) keeps its bare, Go-like form. The variable analysis also shadow-renames a local whose name matches a package-level var the same function references (`usedPackageVarNames`, applied when the local is declared), so the guard's emission carries both halves: `nint a = main_package.Δtrace.addr;` and then `nint traceΔ1 = 7;`. (Guarded by the `GlobalShadowedByLocal` behavioral test — a collision-renamed global and a plain global each read before a same-named local.)

**That qualifier names the class that DECLARES the global, which under the white-box test model is not always the production one.** In a `whitebox-reference` internal variant, the emission unit is the bridge class (`md5_internal_test_package`), and a package-level declaration contributed by an internal `_test.go` lives *there* — the production class holds only the production declarations. Qualifying unconditionally with `<pkg>_package` therefore names nothing whenever the shadowed global comes from a test file (`CS0117`): `crypto/md5`'s `benchmarkSize` opens with the idiomatic `buf := buf`, whose package-level `buf` is declared in `md5_test.go`, so `md5_package.buf` would name nothing. The qualifier is therefore chosen by where the object is declared — the bridge class for a `_test.go` declaration, the production class otherwise — so both halves of a white-box compilation stay addressable from the same function. Production emission is untouched (the override is empty outside the test variant); `crypto/md5`'s validated test suite exercises the rule.

**A package-level CONST is shadowed the same way.** `q := big.NewInt(q)` — `crypto/internal/fips140/mlkem`'s `TestZetas`/`TestGammas` (`field_test.go`) over `const q = 3329` — is legal Go because a short variable declaration's scope begins *after* its own ValueSpec, so the initializer still reads the constant; C# scopes the local to the whole block and the initializer binds to the local it is declaring (CS0841 with an inferred `var`, CS0165 "use of unassigned local variable" when the declaration states its type). The local-rename half above cannot reach it: the pre-scan that drives it records only objects that are `*types.Var` and live in the package's global **var** map, so a const-shadowing local is never renamed. The const arm therefore qualifies, exactly as the global-var arm does — but it consults the WIDER local set. `funcLevelDecls` holds only declarations made directly in the function body, while the same shape inside an `if`/`for` init is not function-level; the const arm asks instead whether the name is declared *anywhere* in the function (`funcScopeVarNames` — nested blocks and func literals included), so both depths are covered. Qualifying a reference that no local actually shadows costs verbosity and never changes meaning, which is what makes the wider set the safe side to err on; a function that merely reads the const, declaring no such local, keeps the bare `q`.<!-- history: at the fix the package was crypto/internal/mlkem768 (Go 1.23/1.24), and two CS0841 were all that stood between its converted suite and a build. --> (Guarded by extensions to the same `GlobalShadowedByLocal` behavioral test — a self-referencing initializer at function level, the same shape in an `if` init, the `var`-inferred form that reproduces the exact CS0841, and an unshadowed control that must keep the bare name.)

Two subtleties complete this for loops whose variable's box hoists before the loop. **A hoisted loop-variable box is block-scoped in C#, one per name per container.** A loop variable that escapes to the heap *and whose box is emitted before the loop* — that is a string/int/chan/func **range** variable, or the fallback of a `for i := …` clause variable referenced by a *clause* func literal; every other case boxes per-iteration inside the body (slice/array/map ranges via the deferred range-var box, and `for` clause variables via the per-iteration carrier rewrite — Go 1.22 semantics, see [Labeled Control Flow and Loop Variables](labels-and-loop-variables.md#labeled-control-flow-and-loop-variables)) — is emitted as a `ref var i = ref heap<…>(out var Ꮡi)` declaration hoisted into the *enclosing container* (function body, block, or switch/select clause) — see [Pointers](pointers.md#pointers) — so other loops in that container that reuse `i` genuinely collide with it, unlike the ordinary all-loop-scoped case above. Loop variables are therefore grouped **per container and name**: the first whose box *actually claims a container-level name* is the keeper and keeps its name; every other direct-child loop variable with that name in the same container is force-shadow-renamed. The claim test mirrors the emission exactly — the var escapes AND is not inherently heap-allocated (a pointer/slice/map/chan/interface/func var is already a reference and gets no box) AND the box actually hoists (per the split above). A group with no claiming var is untouched, so ordinary same-named sibling loops keep their Go names — a claiming sibling would otherwise emit a *duplicate hoisted box* in the same scope (CS0128), and a non-claiming sibling's loop-scoped variable (or deferred in-body box) nests inside the block that owns the box name (CS0136). (Runtime `typesEqual`'s `for i := 0` pair inside one switch case and `runqputslow`'s three `for i := …` loops box per-iteration inside their bodies and claim no container names; `EscapedLoopVarSiblingIndex` guards the sibling grouping.)<!-- history: those runtime loops were the motivating cases before the per-iteration rewrite; EscapedLoopVarSiblingIndex was re-baselined to the per-iteration shape. --> A function-body-level keeper is additionally recorded as function-level (so non-loop uses elsewhere shadow-rename as before), but never masks a real function-level declaration — preserving the `ForVarMasks…` invariant above. A name group with no escaped variable is untouched (loop-scoped in C# too — no churn).

**Escape analysis marks only the arg's storage ROOT, not every identifier in a pointer argument.** Passing an expression to a pointer parameter escapes the storage the pointer refers to — the *peeled root* of a literal `&expr` (through parens, field selectors, index expressions, and derefs), or the bare identifier itself. An identifier appearing merely in a *subexpression* of the argument contributes a value, not its own address: in `xs[i].link(&xs[i+1])` or `typesEqual(tin[i], vin[i], seen)` the container (`xs`/`tin`'s elements) escapes but the index `i` does not. A contains-anywhere check would heap-box every such loop index — a spurious allocation on a hot path (Go keeps these in registers), gratuitous `Ꮡi` machinery in the emitted code, and the very duplicate-hoist collisions the grouping above would then have to resolve (`typesEqual`'s pair emits two plain `for (nint i = 0; …)` loops, no boxes, no renames). A direct `&i` anywhere — including nested inside a larger argument — is still caught independently by the address-of analysis. **And a renamed variable used as an LHS index/map key is rewritten there too.** An assignment `a[i] = …` / `m[ns] = …` / `p.f[k] = …` reassigns the *root* (`a`/`m`/`p`); the index/key expression is a separate value, so a shadow-renamed variable used there (`a[iΔ1]`, `m[nsΔ1]`) must be rewritten by descending the target's index/selector/deref chain and renaming each index. Missing this would be a *silent* bug — the LHS key would keep the enclosing variable's name, so `m[ns] = nsΔ1*100` would write to the wrong key with no compile error — as well as a CS0136/CS0165 once the loop variable itself is renamed. (Both guarded by the `EscapedLoopVarSiblingIndex` behavioral test — the array case would not compile and the map case would silently return the wrong value without the pair, its `boxedSiblings` extension covers two genuinely-escaping siblings in one switch case (both take `&i`; first keeps the name, second renames), and its `caseSiblings` extension proves the index-only pair stays UNBOXED.) The target-chain descent also visits a **method-call receiver** in the chain — `x.ptr().Value.next = …` (runtime `stackpoolalloc`, where the loop `x` is renamed `xΔ1` because a func-body `x` is declared after the loop). The `x` is buried inside the `x.ptr()` call, past the selector/index steps, so without visiting the call the use would keep the raw `x` — read before its (later) declaration → CS0841, or a silent wrong bind. Visiting the whole call renames its receiver and argument identifiers (the call's result is the navigated base, so the descent stops there). (Guarded by the `ShadowedVarMethodCallLHS` behavioral test — write-through through the method verified vs Go.) **A TYPE ASSERTION in that chain is a navigation step too.** `n.Values[0].(*ast.CompositeLit).Type.(*ast.ArrayType).Len = nil` — `go/types`' `generate_test.go`, inside `ast.Inspect(f, func(n ast.Node) bool { switch n := n.(type) { case *ast.ValueSpec: … } })`, where the case variable shadows the literal's `n` parameter and is renamed `nΔ1`. Without an assertion arm in the descent switch, *everything* below it would go unvisited: the chain's root ident would keep its raw name and bind the enclosing `ast.Node` parameter, emitting `(~n).Values[0]…` — `~` applied to an interface, CS0023 — while the `if` condition one line above, an ordinary expression, renames correctly. `getIdentifier` does not see through an assertion either, so unlike a paren-rooted target there is no `reassignVar` fallback to catch the root. The descent visits the assertion's **operand subtree** whole (the treatment the method-call arm uses): it carries every ident that needs the rename — the root and any index below it — while the asserted *type* carries none. Where the raw name still type-checks this would be a silent wrong bind rather than a compile error, which is why the guard compares values against Go rather than merely compiling. (Guarded by the `AssignThroughTypeAssert` behavioral test — the `go/types` witness, a renamed loop index *below* the assertion in the same chain, the compound-assign form, an assertion at the very root of the target in a `default` arm, and a chain-read control; without the arm five emission sites regress, four of them CS0023.)

The reverse collision — a package **method named like a built-in** — needs the opposite treatment. In Go a method `func (b *pageBits) clear()` and the universe `clear` built-in coexist: the method is only ever reached as `b.clear()`, while a free `clear(s)` is always the built-in. But the method is emitted as a `clear(this ref pageBits)` extension on the package's static class, and C# member lookup binds that same-class member for an *unqualified* free `clear(s)` call — shadowing the using-static `go.builtin.clear` and failing (`CS1620`/`CS1503`). So a built-in call whose name the package also declares as a method/function is emitted **qualified** — `builtin.clear(s)` — which resolves to the golib built-in regardless of the same-class shadow; the method call stays `b.clear()`. (golib carries the Go 1.21 `clear` built-in itself, in slice/span/map forms — plus an `IMap<TKey, TValue>` overload for a **named map type's value**: the generated wrapper implements `IMap<K,V>` and forwards to the shared underlying map, so `clear(h)` on an `http.Header`-style named map empties the caller's storage, and a nil named map stays a no-op (net/http/httputil's `clear(h)`, CS0411 without it). Guarded by the `ClearBuiltinShadow` behavioral test — including a named-map value cleared through an alias and a nil named map; runtime has the shadowing shape on `pageBits.clear`/`sweepClass.clear`.)

For a **function-literal parameter** that shadows an enclosing local, the rename must reach the parameter *declaration* itself, not just the body: `run(func(n int){ … n … })` where an outer `n` is in scope emits `run((nint nΔ1) => { … nΔ1 … })`. The body's uses already resolve to `nΔ1`; if the signature still declared the bare `n` (the raw name), the body's `nΔ1` would be undeclared (CS0103). The parameter name in the emitted lambda signature therefore comes from the same shadow-aware identifier mapping as the body (the raw name when nothing is shadowed, so plain function types and non-shadowing parameters are unchanged). (Guarded by the `ClosureParamShadow` behavioral test; the runtime hit this pervasively on `mcall`/`systemstack(func(gp *g){…})` where the closure's `gp` shadows an outer `gp`.)

Conversely, a **local that shadows a *pointer parameter*** must not inherit the parameter's special emission. A deref-aliased pointer parameter is `ж<T> Ꮡp` with `ref var p = ref Ꮡp.DerefOrNull()`, so passing it whole to a `*T`-expecting function emits its box `Ꮡp`. But a *local* `t` shadowing a `t *T` parameter (`func mapKeyError2(t *_type, …){ … var t *_type; … }`) is a plain pointer local — passing it should stay `use(tΔ2)`, not `use(ᏑtΔ2)` (the spurious `&` references an undefined `ᏑtΔ2` box → CS0103). The "is this a parameter?" check therefore verifies the resolved object is genuinely one of the function's parameter objects; a match by *name* would misclassify the shadowing local. (Guarded by the `ShadowedPointerParam` behavioral test; runtime has the shape in `mapKeyError2`/`interhash`'s inner `var t *_type`.)

## An assignment names the variable Go assigns, in the initializer of a shadow too

In Go a new variable is in scope only after the statement that declares it. A function literal inside that statement
still sees the outer variable, so an assignment there writes the outer one:

<!-- source: src/tests/Behavioral/ShadowInitializerAssign/main.go:19-24 -->
```go
	x := 1
	{
		x := func() int { x = 5; return 7 }()
		fmt.Println("call:", x)
	}
	fmt.Println("call, outer:", x)
```

converts to:

<!-- source: src/tests/Behavioral/ShadowInitializerAssign/main.cs.target:17-25 -->
```csharp
    nint x = 1;
    {
        nint xΔ1 = func([GoFunc("forms.func1")] nint () => {
            x = 5;
            return 7;
        })();
        fmt.Println("call:", xΔ1);
    }
    fmt.Println("call, outer:", x);
```

C# lets a lambda assign the local it initializes, so `xΔ1 = 5` in the literal would build and lose the write to `x`. The
converter therefore takes the name of an assignment target from the variable `go/types` resolved, as it does for a read,
and never from the variables declared so far. The same rule covers a `select` clause that assigns an outer variable a
sibling clause shadows (`case s := <-ch: … default: s = "v"`).

Every part of a statement's header is walked for it: the init of an `if`, `for`, `switch` or type switch, whatever
statement it is, with the target of an assignment there (`if s[i] = 5; …`), and the operand of a type switch.

(Guarded by the `ShadowInitializerAssign` behavioral test: each form with an outer variable that is boxed and with one
that is not.)
<!-- 2026-12-22, C2 (claude/c2-shadow-literal-assign; the A reviewer's random statement programs, COORD). The lookup by
     spelling was reassignVar's, in variableAnalysisOperations.go. Its one exception, for the references that the
     range-over-func lowering writes, was this rule for one caller and is gone with it. -->

## An init statement keeps its block only where moving its names could change what they mean

Go scopes an `if`, `switch` or type-switch init statement to its statement. C# has no init clause, so the
init either becomes a statement of the enclosing block, folds into the condition, or keeps a block of its
own. Moving a declaration into the enclosing block is invisible to the program unless a name it declares
collides with, or rebinds, another use there; the converter therefore decides each init from the final
C# names, after every `Δ` rename above.

### The init becomes a statement of the enclosing block when its names occur nowhere else there

The init moves out, in Go's own token order, when two things hold. First, no identifier spelling a name the
init declares occurs anywhere else in the enclosing block, at any depth, before the statement or after it:
not a declaration, a use, a parameter or a type name. The enclosing block is the nearest Go block; for a
`case` body it is the whole switch body, C#'s one switch block. A member name after a `.`, a struct field
key and a label bind no local, so they do not count. Second, the statement holds nothing the emitter turns
into a lambda over its variables: a func literal, a `go` or `defer` call, a `select`, a range over a func
iterator, or a method value.

<!-- source: src/tests/Behavioral/InitStatementScope/main.go:35-46 -->
```go
func dropped(n int) string {
	if m := next(n); m > 3 {
		return fmt.Sprint("big ", m)
	} else if m > 1 {
		return fmt.Sprint("mid ", m)
	}
	switch k := n * 3; k {
	case 3:
		return "three"
	}
	return "small"
}
```

<!-- source: src/tests/Behavioral/InitStatementScope/main.cs.target:36-49 -->
```csharp
internal static @string dropped(nint n) {
    nint m = next(n); if (m > 3) {
        return fmt.Sprint("big ", m);
    } else if (m > 1) {
        return fmt.Sprint("mid ", m);
    }
    nint k = n * 3;
    switch (k) {
    case 3: {
        return "three";
    }}

    return "small";
}
```

Why both conditions: either failure would compile and run differently, so neither may be left to the
compiler. A later use of a moved name that bound to a package member or an outer name would bind to the
moved local instead, and a closure over a moved variable would share one variable across what were
separate passes of a backward `goto` loop. A collision the compiler does report (a second declaration of
the name in the block, or a use before it) is refused by the same first condition.

A moved init starts on the C# line the `if` itself maps, and it keeps its own record of the calls it makes on
later Go lines, so a frame inside such a call reports the call's line, as Go does, not the statement's first
line. The `if`'s own position record carries no calls, so the init's record joins it on that line. Pinned by
`CallerLineMultiLine` S9 (Release) and S10 (`CallerLineMultiLineDebugTests`).<!-- 2026-11-08, H: batch 204
moved the init onto the if's line and the extractor kept only the line's first record, the if's, so the
init's per-call record was lost (R's .3 -tests regen census, DATA-dot3-tests-regen.md section 5: fips140test
entropy_test.go:84-86, net/http serve_test.go:6467-6468, production internal/coverage/cformat format.go). -->

### A head `if` refused only because a sibling declares the same `ok` folds its init into the condition

A comma-ok init whose only collision is its own `ok` folds into the condition, which declares no `ok`.
An assertion uses golib's out-parameter overload, `x._<T>(out var v)`, which assigns `v` in both branches
(the zero value when the assertion fails, as the tuple form does); `!ok` reads `!x._<T>(out var v)`. A
map lookup becomes a positional pattern on the comma-ok tuple: `m[k, ꟷ] is (var v, true)` when the value
is not read in the else branch, and `is not (var v, true)` for `!ok` when it is not read in the body,
since the pattern variable is assigned only where the pattern holds (or, under `not`, where it fails).
The value's name must still pass the first condition above, since a condition's variables belong to the
enclosing block. Siblings that refuse each other only by `ok` fold together, and a fold frees a sibling
refused only by the `ok` it gave up.

<!-- source: src/tests/Behavioral/InitStatementScope/main.go:59-70 -->
```go
func classify(x any) string {
	if s, ok := x.(Shape); ok {
		return fmt.Sprint("area ", s.Area())
	}
	if l, ok := x.(Named); ok {
		return "name " + l.Name()
	}
	if _, ok := x.(error); !ok {
		return "not an error"
	}
	return "error"
}
```

<!-- source: src/tests/Behavioral/InitStatementScope/main.cs.target:63-87 -->
```csharp
internal static partial @string classify(any x) {
    if (x._<Shape>(out var s)) {
        return fmt.Sprint("area ", s.Area());
    }
    if (x._<Named>(out var l)) {
        return "name "u8 + l.Name();
    }
    if (!x._<error>(out _)) {
        return "not an error";
    }
    return "error";
}

internal static nint lookup(map<@string, nint> m, @string k) {
    if (m[k, ꟷ] is (var v, true)) {
        return v;
    }
    if (m[k + k, ꟷ] is (var w, true)) {
        return -w;
    }
    if (m["zero", ꟷ] is not (_, true)) {
        return 0;
    }
    return 100;
}
```

### An else-if's own init folds into its condition

An else-if's init block is its `else`'s own block, so it cannot simply go. It folds instead: an assertion
into the out-parameter overload, a comma-ok lookup into its pattern, and any other `var` declaration into a
`var` pattern, `f() is var (n, err) && cond`. A `var` pattern always matches and assigns every name in both
branches, so the names stay readable in the later else branches, as in Go. A condition's variables in an
else-if stay in the else's nested scope, so these folds need no check against the enclosing block. A typed
declaration (`nint k = h();`) and an init that assigns rather than declares keep today's `else` block: a
type pattern would test the run-time type, which is not what a typed declaration means.

<!-- source: src/tests/Behavioral/InitStatementScope/main.go:87-100 -->
```go
func chain(x any, m map[string]int, n int) string {
	if x == nil {
		return "nil"
	} else if s, ok := x.(Shape); ok {
		return fmt.Sprint("shape ", s.Area())
	} else if v, ok := m["k"]; !ok {
		return "no k"
	} else if d, err := pair(n - v); err != nil || d > 10 {
		return fmt.Sprint("pair ", d, " ", err)
	} else if e := errors.New("fallback"); e != nil {
		return e.Error()
	}
	return "end"
}
```

<!-- source: src/tests/Behavioral/InitStatementScope/main.cs.target:89-102 -->
```csharp
internal static partial @string chain(any x, map<@string, nint> m, nint n) {
    if (x == nil) {
        return "nil";
    } else if (x._<Shape>(out var s)) {
        return fmt.Sprint("shape ", s.Area());
    } else if (m["k", ꟷ] is not (var v, true)) {
        return "no k";
    } else if (pair(n - v) is var (d, err) && (err != nil || d > 10)) {
        return fmt.Sprint("pair ", d, " ", err);
    } else if (errors.New("fallback") is var e && e != nil) {
        return e.Error();
    }
    return "end";
}
```

A fold works from the init's own emitted text, so whatever its emission decided (a `Δ` name, a typed or
heap-boxed declaration) is folded or refused as it stands: only one plain `var` declaration folds. The
value operand of `is` is parenthesized unless it is one primary expression, and a condition holding `||`
is parenthesized under the `&&`.

### Everything else keeps its block

A name that occurs elsewhere in the enclosing block keeps the block, and so does any closure in the
statement. The rebinding case: the later `limit` is the package constant, so moving the local `limit` out
would capture it.

<!-- source: src/tests/Behavioral/InitStatementScope/main.go:103-108 -->
```go
func rebinding() int {
	if limit := next(0); limit > 0 {
		fmt.Println("inner limit", limit)
	}
	return limit
}
```

<!-- source: src/tests/Behavioral/InitStatementScope/main.cs.target:104-111 -->
```csharp
internal static nint rebinding() {
    {
        nint limit = next(0); if (limit > 0) {
            fmt.Println("inner limit", limit);
        }
    }
    return main_package.limit;
}
```

The closure case: each pass of the backward `goto` loop captures its own `x` because the block is a fresh
scope each time it is entered. Siblings declaring the same name keep their blocks too, rather than
renaming one of them.

<!-- source: src/tests/Behavioral/InitStatementScope/main.cs.target:113-143 -->
```csharp
internal static partial slice<nint> captures() {
    slice<Func<nint>> fns = default;
    nint i = 0;
loop:
    {
        nint x = i; if (x < 3) {
            fns = append(fns, [GoFunc("captures.func1")] () => x);
            i++;
            goto loop;
        }
    }
    slice<nint> @out = default;
    foreach (var (_, f) in range(fns)) {
        @out = append(@out, f());
    }
    return @out;
}

internal static error siblings(nint n) {
    {
        var (_, err) = pair(n); if (err != nil) {
            return err;
        }
    }
    {
        var (_, err) = pair(n - 10); if (err != nil) {
            return fmt.Errorf("second: %w"u8, err);
        }
    }
    return default;
}
```

Guarded by: the converter tests `TestInitScopeDropsTheBlockWhenNoNameCollides`,
`TestInitScopeFoldsAHeadIfRefusedOnlyForOk`, `TestInitScopeFoldsAnElseIfsOwnInit`,
`TestInitScopeKeepsTheBlockForEachRefusal`, `TestInitFoldPartsReadsOnlyAPlainVarDeclaration` and
`TestInitFoldOperandParenthesizesAllButAPrimary`, and the `InitStatementScope` behavioral test, whose
output matches Go for every shape and for the rebinding and closure cases.
<!-- Ruled 2026-11-05 (docs/PLAN-init-statement-scope.md, section 5: "Yes, no rename"). The C# rules each
     shape depends on (R1-R16) are measured in that plan; the predicate and the folds are
     src/go2cs/initScopeOperations.go. -->

## Type-vs-Method Name Collisions

Go keeps types and methods in separate namespaces, so a package may legally declare both a type `foo` and a method `foo` on some receiver. In C# the type is a member of the package class. A method of a type with a **method holder** (a library type, and a type of `main` with a method named like something the package reads bare) has its body in the package class too, named `foo⁔`, and its Go name belongs to a one-line forwarder in the holder, one static class per receiver type declared in `package_info.cs` (`mainᴛbuilder` holds the forwarders of `builder`; see [Functions and Methods](../ConversionStrategies.md#functions-and-methods)). No Go identifier can spell the body's suffix, and the forwarder never shares a class with the type, so neither is renamed. A golib reserved word (`slice`, `array`, `channel`, `map`, …) takes its one reserved spelling, `Δslice`, on the type and on the method alike:

<!-- source: src/tests/Behavioral/ReservedTypeMethodCollision/main.cs.target:7-9, 13-19 -->
```csharp
partial struct Δslice {
    internal nint lo, hi;
}
…
partial struct builder {
    internal nint @base;
}

internal static Δslice Δslice⁔(/*this*/ ref builder b, nint n) {
    return new Δslice(lo: b.@base, hi: b.@base + n);
}
```
<!-- source: src/tests/Behavioral/ReservedTypeMethodCollision/package_info.cs:108-110 -->
```csharp
partial class mainᴛbuilder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Δslice Δslice(this ref builder b, nint n) => main_package.Δslice⁔(ref b, n);
}
```

The body `Δslice⁔` stands beside the type `Δslice`, under a different name, so every spelling of `Δslice` in the package class binds the type with no qualifier. Only the forwarder is named `Δslice`, and in its holder C# reads only types in a type position (the return type), so that spelling binds the type too. A body reads every name of its package bare, as Go does: a call of a Go built-in, a reference through an import, a package function or value, and a box accessor's owner type (below) each keep their plain spelling, whatever the type's methods are named. The bodies of `words`'s methods `cap`, `bits` and `Sort`, and a method of `gauge`, which has no holder and stays a plain extension method in the package class:

<!-- source: src/tests/Behavioral/MethodHolderNames/others.cs.target:16-19, 27 -->
```csharp
internal static nint cap⁔(/*this*/ words w) { return cap(w) + 1; }
internal static nint bits⁔(/*this*/ words w) { return bits.Len64(w[0]); }

internal static void Sort⁔(/*this*/ words w) { Sort(w); }
…
internal static nint size(this gauge g, words w) { return cap(w) + bits.Len64((uint64)g.n); }
```
<!-- Before the ⁔ form (2026-11-11 to the regen of 2026-11-21) a holder held the method bodies, and in an expression position the holder's method group bound first, so inside the holder that declared a method of the name the converter qualified a package member: a Go built-in as `builtin.<name>(…)`, an import named like the method through the import's package class (`math.bits_package.Len64`), a package function or value through the package's own alias (`main.Sort(w)`) or `<pkg>_package`, and a box accessor's owner type through the package class. MethodHolderNames/others.cs.target read `internal static nint cap(this words w) { return builtin.cap(w) + 1; }` in `} partial class mainᴛwords {` at 14a291591f~1. -->

A defined type's Go method set entries count as its methods. `type elemDefined elemBase` takes an entry for each method `elemBase` promotes ([A defined type over a struct takes the methods the struct PROMOTES](struct-embedding.md#a-defined-type-over-a-struct-takes-the-methods-the-struct-promotes)), and the converter writes it beside the type as it writes a declared method, so an entry named like something the package reads bare gives the type a holder: the entry's body takes the suffix form, and its Go-named forwarder stands in the holder, where go2cs-gen writes its receiver overload too. Here the package declares a type `Elem`, and `elemBase`'s embed promotes a method `Elem`:

<!-- source: src/tests/Behavioral/DefinedTypePromotedShadow/elem.cs.target:24-25 -->
```csharp
// Go method set entry for 'elemDefined.Elem()', which elemBase promotes from an embedded field; elemDefined is defined over it.
internal static Elem Elem⁔(/*this*/ elemDefined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<elemDefined, elemBase>(ref recvᴛ).elemInner.Elem();
```

Before, a type of `main` with no clashing method of its own kept its entries in the package class, and the entry `Elem` stood beside the type `Elem`: CS0102 in the converted file and in go2cs-gen's receiver overload. (Guarded by `DefinedTypePromotedShadow`'s `elem.go`, which calls the entry directly, as a method value, through an interface and as a method expression, all compared with Go.)

(Guarded by the `MethodHolderNames` behavioral test, output-compared against `go run`, and by the `GO2CS0013` analyzer, which reports a name in a holder that binds another member than the package's ([Diagnostic Codes](../DiagnosticCodes.md)).)

A forwarder passes its body one argument per parameter, each under its declared name with the `ref`, `in` or `out`
its declaration carries. A parameter whose type spells a channel's direction in a comment (`channel/*<-*/<T>` for
`chan<- T`, `/*<-*/channel<T>` for `<-chan T`) is one argument like any other, wherever it stands in the list:

<!-- source: src/tests/Behavioral/ForwarderDirectionalChannel/package_info.cs:101-106 -->
```csharp
// <MethodForwarders>
partial class mainᴛPool {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Drain(this ref Pool p, /*<-*/channel<EmptyStruct> done, nint deadline) => main_package.Drain⁔(ref p, done, deadline);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Notify(this ref Pool p, channel/*<-*/<@string> c, nint timeout) => main_package.Notify⁔(ref p, c, timeout);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Merge(this Pool p, map<@string, channel/*<-*/<nint>> m, nint n) => main_package.Merge⁔(p, m, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Last(this Pool p, nint n, channel/*<-*/<nint> c) => main_package.Last⁔(p, n, c);
```

The arguments are read from the parameter list the converter wrote, and their count is held to the count of
parameters the method declares, its receiver included: a list that reads as another count stops the conversion and
names the method, rather than calling the body with an argument dropped.
(Guarded by the `ForwarderDirectionalChannel` behavioral test, output-compared against `go run`, and by the converter
tests `TestForwarderArgumentsReadPastAChannelDirectionComment`,
`TestForwarderArgumentsRefuseACountTheSignatureDoesNotDeclare` and
`TestForwarderPassesTheParameterAfterADirectionalChannel`.)
<!-- 2026-12-05, i9 (claude/i9-forwarder-chan-arg): the parameter-list splitter read the `<` inside the direction
     comment as a bracket, so the parameter after a directional channel was swallowed and the forwarder called the
     body one argument short: CS7036 in github.com/redis/go-redis/v9/internal/pool (waitForDrainer, `done <-chan
     struct{}` before `poolDeadline`) and github.com/moby/spdystream (NotifyClose, `c chan<- *Stream` before
     `timeout`). The splitter now skips a comment. The names are still read from the text, not from the signature,
     because the C# names differ from the Go names (heap-box, shadow, blank, variadic and func-literal-proxy
     renames, applied in four builders); the count guard holds the reading to the signature instead. -->

The package-level rename that remains (`nameCollisions`) covers a type named as the emitter spells one of its own (`any`, `rune`, `nint`, `nuint`) and a type named after a C# 15 reserved type-position keyword (`closed`, `union`) or after `record`, which C# reads as a record declaration at the start of a member, with every package-level declaration that shares such a name. The rules below that speak of a "colliding" or "collision-renamed" name are about those renames.
<!-- Until 2026-11-11 (OQ2, the method holders) every method was a member of the package class, beside the package's types, constants and variables. A type and a same-named method could not share that class (CS0102), so the converter Δ-prefixed the TYPE (`Δfoo`) and kept the method's name; the generators read the type name from the emitted syntax, so renaming the type kept them in agreement. For a golib reserved word, already Δ-prefixed on both sides, the converter appended the type marker to the type only: Go `type slice struct{…}` became `partial struct Δsliceᴛ` beside `internal static Δsliceᴛ Δslice(this ref builder b, …)`, the Go runtime's GC slice header beside `func (*userArena) slice(…)`. The rename is gone: src/go2cs/nameCollisionAnalysisOperations.go no longer records a name for a method, and getCollisionAvoidanceIdentifier's marker branch is reached only by a remaining rename. -->

A **struct field** named like a renamed package-level identifier is *not* renamed: a field is struct-scoped (a field `any` does not collide with a package type `any` in C#), so the field declaration keeps its core-sanitized name (`trace`). The box-field accessor static the `TypeGenerator` emits for it is therefore `g.Ꮡtrace` (the `Ꮡ`-prefixed declared member name). The converter's `&g.field` address form (`Ꮡg.of(g.Ꮡtrace)`) must use that **declared** field name — it derives the accessor member from `getCoreSanitizedIdentifier` plus the type-colliding rename, *not* from the general identifier path that applies the package-level collision `Δ`-rename. Using the latter would emit `g.ᏑΔtrace`, which has no matching generated static (CS0117). Reserved-word fields keep their `Δ` (the field really is declared `Δarray` for a field named `array`), so the accessor is `Ꮡ`+the declared name in every case. (Guarded by the `CollisionFieldBoxAccessor` behavioral test. Its field `mark` shared its name with a renamed type until 2026-11-11, when the type-vs-method rename ended; the test now pins the plain `mark` accessor beside a type `mark` and a method `mark`. Runtime's `g`/`m`/`p` fields `trace`/`stack`/`p` had the shape for the same reason.) The generated accessor's **accessibility** matches the *field's* (its exportedness), not the field type's name — an exported field `Fun [1]uintptr` (C# `array<nuint> Fun`) yields a **public** `ᏑFun`, so another package's `other.of(ITab.ᏑFun)` can reach it; deriving the scope from the type's simple name (`array` → lowercase → `internal`) would make the cross-package accessor unreachable (CS0117 in runtime's `iface.go` walking `abi.ITab.Fun`).

One case *does* rename the field: when its name equals its **enclosing type's** name. C# forbids a member that shares its type's name (CS0542), so the field takes one `Δ`. internal/trace's `type Label struct{ Label string }` sits alongside `func (e Event) Label() Label`; the method's body is `Label⁔` and its forwarder stands in `Event`'s holder, the type keeps its name `Label`, and the field becomes `ΔLabel`. When the enclosing type is itself `Δ`-renamed (a remaining package-level rename, `type union struct{ union int }`, or the keyword family, whose type is `Δ`-renamed too), a single `Δ` would make the field *equal* to the type, so `typeCollidingFieldName` **doubles** the marker (`ΔΔunion`). Deterministic from the name, so the field declaration, the keyed composite-literal key, and every access site all agree:

Each hop of a promoted call asks this of its own struct, not of the type the call starts from (`embedHopName`). With
`type Header struct{ in.Header }` in package mid, `type Inline struct{ mid.Header }` reaches in's method through
`Ꮡh.of(Inline.ᏑHeader).of(mid.Header.ᏑΔHeader).Set(…)`. (Guarded by `EmbedNamedAsType`.)

Go's `type Label struct{ Label string }` keeps its field under one marker, which the composite
literal's key and each access then use:

<!-- source: src/tests/Behavioral/FieldNameTypeMethodCollision/FieldNameTypeMethodCollision.cs.target:12-13, 16-17, 19, 22 -->
```csharp
internal static Label Label⁔(/*this*/ @event e) {
    return new Label(ΔLabel: e.label, Resource: e.kind);
…
partial struct Label {
    public @string ΔLabel;
…
}
…
    return fmt.Sprintf("%s@%d"u8, l.ΔLabel, l.Resource);
```
(Guarded by `FieldNameTypeMethodCollision` — a `Label` field in a `Label` struct beside a `Label()` method, read/written through a value, the method result, and a composite literal.)
<!-- Until 2026-11-11 the type-vs-method rename made the type `ΔLabel`, so this field doubled to `ΔΔLabel`; read at master 4efe149858. -->

A field of a GENERIC struct named like one of the struct's own **type parameters** takes the same `Δ`. Go keeps a
type parameter and a field apart, but C# declares a type parameter in the type's member space, so
`type Pair[K comparable, V any] struct{ K K; V V }` would declare `K` twice (CS0102). The type parameter keeps its
Go name, because it is spelled at every use of it, while the field is spelled only at its own declaration and
accesses. The same rule (`fieldCollidesWithTypeParam`, read beside the type-name rule) serves the declaration,
each access, a promoted access through an embedding struct, the keyed composite-literal key and the value-clone
stamp, and reflection still reports the field as `K`:

```go
type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[K, V]) String() string { return fmt.Sprint(p.K, "=", p.V) }
…
	p := Pair[string, int]{K: "a", V: 1}
	fmt.Println(p.K, p.V)
…
	o.K = "b"
```

<!-- source: src/tests/Behavioral/GenericFieldNamedLikeTypeParam/main.cs.target:8-43 -->
```csharp
partial struct Pair<K, V> {
    public K ΔK;
    public V ΔV;
}
…
public static @string String<K, V>(this Pair<K, V> p) {
    p = p.ΔClone();

    return fmt.Sprint((p.ΔK.ΔCopy()).OrTypedNilOf(), "=", (p.ΔV.ΔCopy()).OrTypedNilOf());
}
…
    var p = new Pair<@string, nint>(ΔK: "a", ΔV: 1);
    fmt.Println(p.ΔK, p.ΔV);
…
    o.ΔK = "b";
```
A LIFTED struct takes the same rule against the parameters its declaration binds: an anonymous
`struct{ K K; V V }` in `func entries[K comparable, V any]` lifts to `entries_R0<K, V>` and declares
`ΔK` and `ΔV`, and a read through an instantiated copy of it (`kv.K` in a caller, where the struct is
`entries_R0<@string, nint>`) takes the renamed field too, since the rule reads each field's declaration
(its origin), not the copy. A field named like ANOTHER type's parameter is not renamed. (Guarded by
`GenericLiftAndDeepEmbed` for the lifted form, and by `GenericFieldNamedLikeTypeParam` —
keyed and positional literals, a promoted access, reflection's field names, an array field's value clone, a map
key and a pointer, output-compared against `go run`.)
<!-- 2026-11-30, P2 hunt 3a: the field declaration was CS0102 at every such struct. -->

An **interface** is the other way round: a METHOD named like a parameter keeps its name, and the parameter takes the marker.
A method is spelled at every call and in every type that has it, a parameter only inside the declaration that binds it:
```go
type source[T any] interface{ T() T }
```
<!-- source: src/tests/Behavioral/MethodNamedLikeTypeParameter/main.cs.target:7-9 -->
```csharp
partial interface source<ΔT> {
    ΔT T();
}
```
The same holds for a method that comes from an embedded interface, for the interface lifted from `x.(interface{ T() T })`, and for
the witnesses a constraint has in `package_info.cs`, each of which declares the methods again. A parameter that no method is named
like keeps its name. (`typeParamsNamedLikeMethods` and `renameTypeParams` in `src/go2cs/typeParamNamedLikeMethod.go`. Guarded by
`MethodNamedLikeTypeParameter`.)
<!-- 2027-01-01, J657: CS0102 in the declaration and in every shell go2cs-gen wrote for it. -->

A **promoted** field takes the rename from the struct that promotes it. `type Text struct{ T string }` keeps its field `T`,
and in `type Pair[T any] struct{ Held T; Text }` the promoted one is `ΔT`, in every selection and address the converter
writes and in the accessors go2cs-gen declares (`PromotedName`). A struct that embeds `Pair[int]` has no such parameter, so
there it is `T` again, and its accessor goes through `Pair`'s `ΔT` (`NameInEmbed`). The same holds for a promoted field with
the struct's own name:

<!-- source: src/tests/Behavioral/PromotedFieldTypeParameter/main.cs.target:17-20, 46 -->
```csharp
partial struct Pair<T> {
    public T Held;
    /*embed*/ public Text Text;
}
…
internal static ж<@string> addr<T>(ж<Pair<T>> p) { return p.of(Pair<T>.ᏑΔT); }
```

golib finds a field's place by its accessor's name, for pointer equality and for a `uintptr`. It reads `ᏑΔT` as Go's `T`
where the struct has no field that Go itself names `ΔT` (`IndexOfAccessorField`). (Guarded by `PromotedFieldTypeParameter`,
output-compared against `go run`, and by `FieldPointerEqualityTests`.)

A field whose name equals its type's is spelled the same way **across packages**: a consumer reads the single-marker field (`mk.ΔMarker`) that the producer declares. Both sides derive it from the name and the field's own struct, and since the type is no longer renamed for a method there is no second marker for a consumer to learn from the producer's package. (Guarded by the `CrossPkgUser`/`CrossPkgLib` extension — `CrossPkgLib.Marker`, a `Marker` field in a `Marker` struct alongside a `Sensor.Marker()` method, its field read across the assembly boundary through an inferred-type value; vs Go.)
<!-- Until 2026-11-11 the type was Δ-renamed (`ΔMarker`) and the field doubled (`ΔΔMarker`). typeCollidingFieldName keyed the double on the current package's nameCollisions map, so a cross-package access would have emitted the single marker (CS1061); the access site asked the field's own package (fieldTypeIsRenamed, packageHasMethodNamed: a cached per-package scan of every func/method name) and convIdent upgraded the marker. Both helpers are gone with the rename. The type-reference half (getCSharpTypeName / getScopeCheckedTypeName, the imported-type alias for a foreign renamed type) still serves Go type aliases and the remaining renames: golib-namespace.md. Original paragraph read at master 4efe149858. At that fix: CNR byte-identical; the pattern is absent from the single-package corpus except the guard. History: once mis-diagnosed as a still-open root off a stale overlay whose importedTypeAliases were not populated. -->

The same struct-scoped rule applies to a **keyed composite-literal field name**. A field named like a renamed package-level type is declared unrenamed, so `T{any: v}` must emit the C# initializer key `any:` — the package-level `Δ`-rename that `convExpr` would apply yields `Δany:`, which is not a parameter name of the generated constructor (CS1739). `convKeyValueExpr` therefore emits a struct-field key whose name collides at package level via `getCoreSanitizedIdentifier` (the declared name), not the general identifier path. (Runtime hit this on `Frame{funcInfo: …}` in `symtab` while the type `funcInfo` was renamed for the method `(*Func).funcInfo`, before 2026-11-11; `CollisionFieldBoxAccessor` pinned it then and no behavioral test reaches the rename now.)

The *type* half of the same accessor (`receiver.of(Type.Ꮡfield)`) needs care too. Go code routinely names a local after its own type — `m := getg().m`, where `m` is a `*m` — so taking the address of one of its fields (`&m.park`) emits `m.of(m.Ꮡpark)`, in which the bare type reference `m` binds to the **variable** `m` (a `ж<m>`, which has no `Ꮡpark`) instead of the type (CS1061). Because a converted struct is nested in its package's static class, the converter qualifies the type with that class — `m.of(runtime_package.m.Ꮡpark)` — which a same-named local cannot shadow. A bare `m` (binds the variable) and a `go.m` (the struct is not a direct member of the `go` namespace) both fail; the package-class qualifier is the correct form. This is applied **only on a collision** (the `.of()` receiver variable's name equals the type's simple name), so every other box accessor keeps its un-namespaced, Go-like form — no golden churn. (Guarded by the `VarNamedAsType` behavioral test; runtime has the shape on `m`/`Δp` locals taking field addresses.)

The same collision fires when the receiver is that variable's **lambda capture**. Inside a closure the captured variable renames to its capture copy (`mʗ1`), so the receiver-equality check alone misses it — but the *enclosing* local `m` is still visible to the C# lambda, so the accessor's bare owning-type reference binds to it all the same: runtime `rwmutex.lockSlow`'s `systemstack(func() { …; notesleep(&m.park) })` would emit `mʗ1.of(m.Ꮡpark)` → CS1061. `boxAccessorType` therefore also qualifies when the receiver is the type name plus the capture marker (`typeName + ʗ…`), yielding `mʗ1.of(runtime_package.m.Ꮡpark)`. (Guarded by a further extension to `CollisionFieldBoxAccessor` — `capturedLocalNamedAfterType`, a type-named local field-addressed inside a capturing closure, write-through verified vs Go.)

A **method named like the accessor's owning type** needs no qualifier. With `type Tag` beside `func (c *Chest) Tag() Tag`, the method's body is `Tag⁔`, so in the package class `Tag` names only the type. The accessor in a body of `Chest`'s methods names the type bare in expression position, as every other spelling of `Tag` there does:

<!-- source: src/tests/Behavioral/MethodHolderNames/forms.cs.target:22, 26, 29-30, 41 -->
```csharp
internal static Tag Tag⁔(/*this*/ ref Chest c) { return c.tag; }
…
internal static @string Forms⁔(/*this*/ ж<Chest> Ꮡc, any v) {
…
    var lit = new Tag(id: 1, Value: 2);
    var ptr = Ꮡ(new Tag(id: 3));
…
    var valueAddr = ptr.of(Tag.ᏑValue);
```
(Guarded by the `MethodHolderNames` behavioral test, whose `Chest.Forms` writes `Tag` in each position Go allows.)
<!-- Before the ⁔ form (2026-11-11 to the regen of 2026-11-21) the bodies stood in the holder, where the holder's `Tag` method group bound first in expression position (CS0119), so boxAccessorType qualified the owner type with its package class there (holderDeclaresTypeName): forms.cs.target read `var valueAddr = ptr.of(main_package.Tag.ᏑValue);` at 14a291591f~1. -->
<!-- Until 2026-11-11 the type itself was renamed (`type funcInfo` versus `func (f *Func) funcInfo()`, declared `ΔfuncInfo`), and boxAccessorType applied the Δ-rename to a bare same-package collision name before its receiver-shadow check, emitting `Ꮡ(f).of(ΔfuncInfo.Ꮡnfuncdata)`; a bare `funcInfo.Ꮡnfuncdata` bound the package's static `funcInfo` method group (CS0119). Guarded then by an extension to CollisionFieldBoxAccessor (a global whose type is the collision type); runtime hit it in symtab's pcdatastart/funcdata. Read at master 4efe149858. -->

A **collision-renamed owning type is qualified unconditionally**, not just when it equals the `.of()` receiver — because a Go local named after its type is renamed to the *same* `Δ`-name, so such a local **anywhere in the function** shadows a bare `Δp.Ꮡfield` (C# locals are function-scoped). Runtime's malloc `persistentalloc1` does `persistent = &mp.p.ptr().palloc` and then declares a local `p` further down (renamed `Δp`); a bare accessor `(~mp).p.ptr().of(Δp.Ꮡpalloc)` would bind its `Δp` to that later local — CS0841 (use-before-declaration), and CS1061 regardless (the local's type has no `Ꮡpalloc`). The receiver (`(~mp).p.ptr()`) is not the colliding local, so the receiver-name check cannot catch it, and `boxAccessorType` qualifies whenever the type name is `Δ`-prefixed (a type is never shadow-renamed — types are package-level — so a `Δ`-prefixed accessor type is always a collision rename), emitting `(~mp).p.ptr().of(runtime_package.Δp.Ꮡpalloc)`. Qualifying is value-identical to the bare form when nothing shadows, so it is safe to apply to every collision-type accessor. (Guarded by a further extension to `CollisionFieldBoxAccessor` — `localShadowsCollisionType`, a local named after the collision type declared after the accessor; runtime's malloc and mheap (`Δp.Ꮡgcw`) had the shape.) Since 2026-11-11 the type-vs-method rename is gone, so runtime's `p` keeps its name and those sites are qualified by the general rule below, a variable of the type's name declared in the function (`p.of(runtime_package.p.Ꮡgcw)` in `mgc.cs`); `localShadowsCollisionType` no longer emits an accessor, and the Δ-prefix arm is reached only by the remaining renames.

The three receiver-shadow arms above (`.of()` receiver equals the type, its capture, its box) and the collision-rename arm are all **special cases of one general rule**: a box accessor's bare owning-type spelling `Type.Ꮡfield` binds to **any** same-named variable that C# has in scope, and C# scopes a local to its whole enclosing block regardless of where it is declared or whether it participates in this accessor at all. So `boxAccessorType` also qualifies whenever a variable of the type's name is declared **anywhere in the current function** — receiver, parameters, results, or a local at any nesting depth (func literals included), collected into `funcScopeVarNames` during variable analysis. The general case, unrelated to any type-vs-method collision, is vendored poly1305 under `-tags purego`: `mac_noasm.go` declares `type mac struct{ macGeneric }`, and `func (h *MAC) Sum(b []byte)` declares `var mac [TagSize]byte`, so reaching the promoted-embed method `h.mac.Sum(&mac)` bare would spell `Ꮡ(h.mac).of(mac.ᏑmacGeneric)`, in which `mac` binds to the `array<byte>` local (CS1061) — in `Sum`/`Verify`, which declare that local, and **not** in `Write`, which does not. Qualifying is always value-correct: Go guarantees the reference is unambiguous, and inside a scope that shadows the type the type is simply unreachable by that bare name, so every bare occurrence the emitter produces is meant as the type. Emitted forms (from the `LocalShadowsEmbedHopType` guard; a method whose receiver is a `ref` reaches the promoted method through the plain field path, `h.acc.inner.Store(Ꮡacc)`, and needs no accessor, so the accessor appears where the receiver is a pointer):

<!-- source: src/tests/Behavioral/LocalShadowsEmbedHopType/LocalShadowsEmbedHopType.cs.target:85, 105 -->
```csharp
    t.of(TwinHash.Ꮡacc).of(main_package.acc.Ꮡinner).Store(Ꮡacc);
    …
    t.of(TwinHash.Ꮡacc).of(acc.Ꮡinner).Add(slice<byte>("go"u8));
```

The first is `twinVia`, whose `var acc [4]byte` shadows the type `acc`, so the second hop's owner is qualified; the second is `main`, which declares no local named `acc`, so the hop stays bare. Both keep two hops because `TwinHash` embeds `acc` and `side`, and `side` declares a field named `inner`: Go selects neither as `TwinHash`'s `inner`, so the call cannot take the single view a promoted call otherwise takes through the outer type's accessor for the field holding the method's receiver — `resetVia`'s `p.Ꮡdeep.of(deep.Ꮡinner).Store(Ꮡacc)`, with no second hop left to qualify (TS perf item 1b).

The standard-library conversion's `-tags purego` is what reaches the poly1305 code with this shape, and poly1305's dependents (`chacha20poly1305` → `crypto/tls` → `net/http`, `net/rpc`, `net/smtp`, `expvar`) build on it. (Guarded by `LocalShadowsEmbedHopType`, whose `twinVia` and `main` discriminate qualified-vs-bare by whether the function declares the shadowing local; `CollisionFieldBoxAccessor`'s `boxRefCapturedValueNamedAfterType` qualifies uniformly like every other shadowed accessor; a bare `Ꮡw.of(w.Ꮡpark)` would compile there only because C#'s identical-simple-name rule happens to bind the type.)

A related case is the **box name of a shadow-renamed receiver/parameter**. A deref-aliased pointer (a receiver or a `*T` parameter) is emitted as `ref var <name> = ref Ꮡ<raw>.DerefOrNull()` — the `Ꮡ` companion always keeps the **raw** Go name, even when the value alias is shadow-renamed for a collision (`func (p *cpuProfile) add()` where `p` collides with the type `p` → `ref var Δp = ref Ꮡp.DerefOrNull()`). When a pointer-receiver (capture-mode) method is then called on that receiver/parameter, the call routes through the box, and that box reference must use the raw name `Ꮡp` — the value alias `Δp` would yield `ᏑΔp`, which is not in scope (CS0103). The converter builds the box from the raw identifier name (not the shadow-renamed value form), but only when they differ — so non-renamed receivers are unaffected (no churn). Since 2026-11-11 a receiver or local is collision-renamed only when it is named like a type of a remaining package-level rename (`any`, `rune`, `nint`, `nuint`, `closed`, `union`); the `p` examples here and below date from the type-vs-method rename, and their guards now emit `p` unrenamed.

The same raw-box-name rule applies when such a shadow-renamed pointer is **captured by a closure** (where the value alias is referenced through its box, since the `ref`-local can't be captured — see the *box-ref* section below). A value use inside the closure becomes `Ꮡp.Value.n` and a field-address use `Ꮡp.of(T.Ꮡn)` — both rooted at the raw box name `Ꮡp`, never the renamed `ᏑΔp`. The field-address form (`&p.field`) routes through the box-ref address path rather than the generic pointer-variable path: that generic path would prepend `Ꮡ` onto the closure's box-deref read (`Ꮡp.Value`), yielding a double-boxed `ᏑᏑp.Value` (CS0103). Because the captured pointer's box `Ꮡp` *is* the `ж<T>`, the field address is simply `Ꮡp.of(T.Ꮡfield)` — the same form as a captured value struct. (Guarded by the `RenamedReceiverBox` behavioral test, which exercises a shadow-renamed receiver calling a capture-mode method, plus a shadow-renamed pointer parameter both read through and field-addressed inside a closure; runtime has the shape on `p`/`Δp` receivers calling methods like `p.addExtra()` and on closures capturing such pointers.)

A closure that captures an outer variable is emitted with a snapshot copy declared before the lambda — `var sʗ1 = s;` — and uses of the captured variable inside the lambda are rewritten to that capture name `sʗ1`. The capture-name mapping is keyed by **name**, which breaks on a **self-shadowing initializer inside the closure**: runtime `mgcsweep`'s `systemstack(func() { s := spanOf(uintptr(unsafe.Pointer(s.largeType))); … })` declares an inner `s` whose initializer reads the *outer* captured `s`. Mapping both the captured use (the RHS `s.largeType`) and the distinct inner binding to the same `sʗ3` would emit `var sʗ3 = …(~sʗ3)…` — its RHS binding to the not-yet-initialized inner variable (CS0841). The capture map therefore records the captured **object** alongside the name, and applies the capture name only when an ident resolves to that exact outer object; the inner binding falls through to its own (shadow-renamed) name. The emission is `var sΔ1 = spanOf(…(~sʗ3)…)` — the inner `s` shadow-renamed to `sΔ1` (distinct from the capture `sʗ3`), its RHS correctly reading the captured `sʗ3`, and later uses of the inner `s` using `sΔ1`. Because the object check passes for every non-shadowing capture (the ident *is* the captured variable), it changes nothing outside this self-shadow case. (Guarded by the `ClosureSelfShadowCapture` behavioral test — a captured pointer with an inner `s := f(s)` in a `systemstack`-shaped call-argument closure, output verified vs Go.)

The same rule applies to an **escaping local** whose address is taken — `var p _panic; … preprintpanics(&p)` in runtime's `gopanic`, where `p` collides with the type `p`. The heap allocation is `ref var Δp = ref heap(new _panic(), out var Ꮡp)`, so the box is `Ꮡp` (raw) and `&p` must emit `Ꮡp`, not `ᏑΔp`. **Crucially, the box-name rule is keyed to the rename *kind*, because the two kinds name their boxes differently:** a type-**collision** rename prepends the marker (`p` → `Δp`) but keeps the raw box (`Ꮡp`), whereas a nested-scope **shadow** rename appends the marker plus a counter (`i` → `iΔ1`, `iΔ2`) and keeps the *shadow* box (`ref var iΔ1 = ref heap<nint>(out var ᏑiΔ1)`, so `&i` correctly emits `ᏑiΔ1`). The converter therefore rewrites to the raw name *only* when the alias is exactly `Δ`+rawname (the collision form); a shadow-renamed or non-renamed var keeps its existing box name. (Guarded by the `CollisionRenamedLocalBox` behavioral test, with `ForVariants`/`NestedVarShadow` covering the shadow-rename form left unchanged. Since 2026-11-11 `CollisionRenamedLocalBox` declares the type `p` and its locals unrenamed, `ref var p = ref heap<box>(new box(n: 0), out var Ꮡp)`, so it pins the plain form and no behavioral test reaches the collision form.)

### A generic type's holder is named by the type alone

A method holder's name is the package's class name, the marker and the receiver type's identifier, and for a
generic type that identifier carries no type parameters and no constraints. In a library package `iterators`,
`Iterator[T text.Text]` and `Window[K comparable, T text.Text]`, both constrained by a type of a package whose
import path has a slash, take the holders `iteratorsᴛIterator` and `iteratorsᴛWindow`, each declared once with
its open generic type (`[GoMethodHost(typeof(iterators_package.Iterator<>))]`,
`typeof(iterators_package.Window<,>)`):

<!-- source: src/tests/Behavioral/GenericHolderForeignConstraint/iterators/package_info.cs:109-124 -->
```csharp
[GoMethodHost(typeof(iterators_package.Iterator<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class iteratorsᴛIterator;
[GoMethodHost(typeof(iterators_package.Window<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class iteratorsᴛWindow;
…
partial class iteratorsᴛIterator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetText<T>(this ref Iterator<T> it, T data) where T : /* text.Text */ IByteSeq<T, byte>, new() => iterators_package.SetText⁔<T>(ref it, data);
…
partial class iteratorsᴛWindow {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<K, T>(this Window<K, T> w) where T : /* text.Text */ IByteSeq<T, byte>, new() => iterators_package.Len⁔<K, T>(w);
```
The methods' bodies, `SetText⁔<T>` and `Len⁔<K, T>`, stand in `iterators_package` beside their types.
Package `main` writes a holder only when a method name clashes (see
[Functions and Methods](../ConversionStrategies.md#functions-and-methods)); otherwise its generic types' methods
stay in `main_package` and no holder is named at all.
(Guarded by the `GenericHolderForeignConstraint` behavioral test, whose `iterators` sub-package holds these types,
output-compared against `go run`, and by the converter test `TestGenericHolderIsNamedByTheTypeWhateverItsConstraint`.)
<!-- Until 2026-11-19 the holder's name was cut from the type's generic ORIGIN as rendered through
     getCSharpTypeName, whose string form carries each type parameter with its constraint. For a constraint
     from a slash-path package the string path's last-slash strip ate the type's own name, so
     `Iterator[T stringish.Interface]` gave `partial class iteratorsᴛInterface>` and
     `typeof(iterators_package.Interface><>)` (CS1022/CS1513/CS1525), and every such type of a package
     shared that one broken holder. Found in github.com/clipperhouse/uax29/v2 internal/iterators, a dependency
     of gojq's cli through go-runewidth, by the 1.26.11.1 nugetgo dry run (P2, COORD 100212Z). The same-package
     instantiated-generic arm of getAliasQualifiedTypeName already spelled the name getSanitizedIdentifier(name);
     src/go2cs/methodHolder.go holderTypeName now takes that spelling for every generic type. -->

### A method that names a type through its class still records the type bare

A forwarder stands outside the package class, so a type of the package that a namespace in view hides there is
named through its class in the method's signature and body. The type `next` below shares its name with the parent
directory of package `next/stats`:

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/wrap/hidden.cs:15-16 -->
```csharp
internal static stepper Step⁔(/*this*/ ref wrap_package.next p) {
    var q = Ꮡ(new wrap_package.next(p.n + 1));
```

The records the method adds to `package_info.cs` are assembly attributes, outside every namespace, where
`wrap_package` names nothing for a package of a nested namespace. There the type is written bare, as every other
method records it, so one pair of types stays one record:

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/wrap/package_info.cs:46, 59 -->
```csharp
[assembly: GoImplement<next, stepper>(Pointer = true)]
…
[assembly: GoFieldAccess(typeof(next))]
```

A type named like one of golib's namespace keeps its class, because `using go;` makes the bare name ambiguous in
the record. (`respellHolderRecords` in `methodHolder.go`; guarded by the behavioral project
`TransitiveImportNameCollision`, file `wrap/hidden.go`.)

A name that C# reserves is looked up without its `@`: a type `internal` is `main_package.@internal` there, beside the
standard library's namespace `go.@internal`. Row: `ReservedNameShadows`, file `renamedtypes.go`.

A forwarder of a method the type gets from an embedded field names the type the same way (`enterForwarderHolder`).
go2cs-gen reads `store_package.store` and `store` as one type when it collects the methods a struct declares, which hide
the promoted methods of the same name (`ReceiverIs`). A type of the same name in another package class stays another
type: a test assembly holds both `gob_package.Point` and `gob_test_package.Point`. The common case is a type with its
package's own name, in a package that imports a subpackage of its own: package `store` with
`type store struct{ kinds.Store }`. (Guarded by the behavioral project `MethodHolderNames`, file `embeds.go`, and by
GenTests `ReceiverThroughPackageClassTests`.)

### `package_info.cs` names its System attributes through usings, unless the package declares one of their names

A method holder's declaration carries `EditorBrowsable(EditorBrowsableState.Never)`, and each forwarder in the
`<MethodForwarders>` section carries `MethodImpl(MethodImplOptions.AggressiveInlining)`, `StackTraceHidden` and
`DebuggerStepThrough`. `package_info.cs` spells them short and reads them through `using` directives it adds to its
own compilation-unit directives, after `using go;` and `using static <ns>.<pkg>_package;`: `using System.ComponentModel;`
when the file declares a holder, `using System.Diagnostics;` and `using System.Runtime.CompilerServices;` when it
writes a forwarder.

<!-- illustration: the short spelling of a package with no clashing name; no committed package_info.cs carries it until the corpus is regenerated -->
```csharp
using go;
using static go.example.com.app_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;
…
[GoMethodHost(typeof(app_package.Box)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class appᴛBox;
…
partial class appᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Get(this Box b) => app_package.Get⁔(b);
}
```

A forwarder repeats its body's spelling (`this Box b`), which in the package class finds the package's nested type
first. At the compilation unit's level of `package_info.cs` the project's `using System;` would make a package's
`Buffer` or `Type` ambiguous with System's (CS0104), so the file repeats its `using static <pkg>_package;` right after
its namespace declaration, as each converted file declares it, where a declaration's own usings are searched before
the enclosing levels'; the aliases the forwarders name follow it (a variadic parameter's `ꓸꓸꓸT`). The interface
records above the namespace declaration still read the package's types through the compilation unit's
`using static`: `[assembly: GoImplement<StackTrace, …>]`. `using static <pkg>_package;` and a namespace `using` are searched at
the same stage, so a package-scope type named like a type of one of those three namespaces would be ambiguous there,
and a type named like an attribute's short name counts too, since `[MethodImpl]` looks up `MethodImpl` as well as
`MethodImplAttribute`. A package that declares such a type keeps
the `global::` spelling for the whole file and adds none of the usings, and the converter names the clashing names on
stderr. The two enums the attribute arguments read count even when the package declares them as something other than
a type, and so does a method of either name, because its forwarder is a member of the holder whose attributes read
the enum. The names are those of .NET 10's reference assemblies (`src/go2cs/glyphSystemNames.go`, each attribute
under both of its names); an external test package's file also counts the names of the package it tests, whose
class it reads through `using static` as well. A merging write (`-tests`) respells every holder and forwarder line in
whichever direction the decision takes, so a file is never left with both spellings.

<!-- source: src/tests/Behavioral/PackageInfoUsingsClash/clashlib/package_info.cs:94-97 -->
```csharp
// <MethodHolders>
[GoMethodHost(typeof(clashlib_package.MethodImpl)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class clashlibᴛMethodImpl;
[GoMethodHost(typeof(clashlib_package.StackTrace)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class clashlibᴛStackTrace;
// </MethodHolders>
```

<!-- source: src/tests/Behavioral/PackageInfoUsingsClash/clashlib/package_info.cs:103-107 -->
```csharp
// <MethodForwarders>
partial class clashlibᴛMethodImpl {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] public static nint Get(this MethodImpl m) => clashlib_package.Get⁔(m);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] public static void Bump(this ref MethodImpl m, nint by) => clashlib_package.Bump⁔(ref m, by);
}
```

The library above declares `MethodImpl` and `StackTrace`, so its file keeps `global::`; a package with no such name
takes the usings. (Guarded by the `PackageInfoUsingsClash` behavioral test, whose `clashlib` sub-package declares
both types with value and pointer methods, converts `StackTrace` to `fmt.Stringer` (an interface record naming it
bare), and is called from `main`, output-compared against `go run`, and by the
converter tests `TestAPackageDeclaringASystemTypeNameKeepsTheGlobalSpelling`,
`TestSystemUsingClashesCountTheAttributeArgumentsEnumsAsAnyMember` and
`TestMergingWriteRespellsSystemAttributesInBothDirections`.)

### A nested closure must not clobber the enclosing closure's capture state
The per-lambda conversion state — `conversionInLambda` (are we inside a closure body?) plus the capture-name maps (`currentLambdaVars`/`currentLambdaVarObjs`) — is what makes closure-body emission rewrite captured references to their box/copy forms: a captured local `s` reads as `sʗ1`, and the current method's **direct-ж receiver** (`func (s *Stmt) …` emitted `this ж<Stmt> Ꮡs`, whose body alias `ref var s = ref Ꮡs.DerefOrNull()` is a `ref`-local that **cannot** be captured by a C# closure) reads through its box as `Ꮡs.Value`. `enterLambdaConversion`/`exitLambdaConversion` are a **LIFO save/restore stack** (`conversionStack`): entering pushes the current state and installs fresh state; exiting **restores the enclosing closure's** state rather than resetting it. Reset on exit, a closure containing an **inner** closure would lose its state the moment the inner one finished, and every reference in the *outer* body **after** it would fall back to the bare, un-rewritten name: `database/sql (*Stmt).QueryContext`'s `s.db.retry(func(){ …; rows.releaseConn = func(err){…}; if s.cg != nil { … } })`, where `s.cg` sits after the inner `releaseConn` closure, would emit `s.cg` (CS8175, "cannot use ref local `s` inside an anonymous method/lambda"), and a captured local would silently split between its bare form and its `ʗ1` copy. A closure at top level restores to `false`/empty, so the stack matters only where a closure body continues after a nested closure — there the receiver box-read (`Ꮡs.Value.cg`, `Ꮡs.Value.cg.txCtx()`) and the captured-local copy name apply consistently across the whole body. (Guarded by the `NestedLambdaReceiverField` behavioral test — a direct-ж receiver method whose closure holds a nested closure followed by a non-call receiver field read, a field-method call, and another field read, all verified to render `Ꮡs.Value.<field>` and output-compared vs Go; `DeferValueFieldPtrReceiver`'s defer-then-body sequence exercises the same restore.)

### The capture snapshot is a STATEMENT, so every position that can hold a func literal owes it a hoist target
`var sʗ1 = s;` is a declaration statement, and C# has no statement slot inside an argument list — so a
capturing literal in expression position must send its snapshot to a **hoist sink** the enclosing
statement flushes ahead of itself. `convFuncLit` consults two, in order: the explicit
`LambdaContext.deferredDecls` builder that `go`/`defer`/`return` thread through the expression
contexts, then the ambient `v.hoistedDecls` that the assignment, expression-statement, `if`, `for`,
`range` and var-spec forms install. With neither, the decls emit **inline** and the file stops
parsing — `CS1003 ',' expected` + `CS1026 ')' expected` + `CS1002 ';' expected` + `CS1513 '}' expected`,
per site, the first of which reads as a defect in whatever token happens to follow.

Two positions need a sink of their own:<!-- at the fix: between them they were the entire parse wall in front of
net/http's 1,352-verdict suite (28 diagnostics, 7 clusters, 2 of 35 converted test files). -->

- **A CONVERSION is transparent to the hoist.** `HandlerFunc(func(rw, req){ … conn … })` handed to
  `go Serve(ls, …)` (serve_test) is a *type conversion* whose operand is the literal. Rendered with
  **no expression contexts at all**, the conversion operand would hide the literal from the sink the
  `go` statement provides, and the snapshot would land inside the delegate-creation argument list
  `new Δhttp.HandlerFunc(var connʗ1 = conn; …)`. The conversion operand therefore adopts the ambient
  target exactly as the `&composite` and composite-literal arms of `convExpr` do — gated on a non-nil
  sink, so every other conversion renders with nil contexts. It matters only where a statement
  supplies the *explicit* builder and no ambient one, i.e. the `go`, `defer` and `return` forms; the
  statement forms that install `v.hoistedDecls` are served by the second lookup.
- **A channel SEND supplied no sink of either kind.** `handlerc <- HandlerFunc(func(w, r){ … ts … })`
  (client_test) has the same need with the wrapper, and a **bare** capturing literal sent to a
  channel has it without one, so `visitSendStmt` installs `v.hoistedDecls` and writes it before the
  send, the same shape `visitExprStmt` uses — under the same `useNewLine` test, because a `SendStmt`
  is a `SimpleStmt` and can also be a `for`/`if` init-or-post clause, where there is no statement slot
  to hoist into and the enclosing statement's own sink must stand.

The general rule the two share: **a conversion, an adapter wrap, or any other expression wrapper must
not be able to hide a func literal from the enclosing statement's hoist.** (Guarded by the
`CaptureHoistThroughConversion` behavioral test — ten shapes covering `go`, `defer`, channel send,
interface-element send, plain call, return and assignment positions, wrapped and bare, all
output-compared against `go run`; seven of the shapes reproduce the CS1003/CS1026/CS1002
cluster with the rule reverted.)

## Test-variant names: a test file's method needs no rename

The `-tests` pipeline re-analyzes the package over the **whole variant universe** (production files + `_test.go` files) but only **emits** the test files — the production `.cs` on disk were converted from the production-only universe and recompile into the test assembly as-is. Production symbol names are therefore **immutable** in a test-variant analysis. A method a `_test.go` file declares on a production type stands in that type's second, test holder (`pinnedᴛReplacerᴛtest`), and a method on a test-declared type stands in that type's holder, so a test method shares no class with a production element and no name on either side changes:

- **A test-file METHOD named like a production element.** strings' export_test.go declares `func (r *Replacer) Replacer() any`. The method is a member of the test holder for `Replacer`, the type stays a member of `strings_package`, and both keep the name `Replacer`; internal- and EXTERNAL-variant call sites are ordinary method calls (`r.Replacer()`).
- **A test-file METHOD named like a dot-imported function the variant calls unqualified.** sort_test's example_keys_test.go declares `By.Sort` beside a dot-imported `Sort(data)`. The holder's method group reaches only the holder's own bodies: inside `By`'s holder the dot-imported call is written through the production package class (`example.value_package.Sort(by)` in the guard), and everywhere else it stays bare, bound through `using static`.
- **A test-file FREE FUNCTION whose emitted signature matches a production METHOD's.** A method emits as a C# extension method whose receiver is the leading `this` parameter, and `this` does not count in C# signature identity, so math/big's `func (z nat) norm() nat` (nat.go) and `func norm(x nat) nat` (int_test.go) emit the same `norm(nat)` signature. The method stands in `nat`'s holder and the function in the package class, so the two signatures never meet in one class.

Production conversions have no `_test.go` files in their universe, so none of this reaches them. (Guarded by `TestTestVariantPinsProductionTypeAgainstTestMethodCollision`, `TestTestVariantRenamesTestMethodShadowingDotImportedFunction` and `TestTestVariantRenamesTestFuncCollidingWithProductionMethodReceiver`, which keep the names the records cite and state that nothing is renamed.)
<!-- Until 2026-11-11 (OQ2, the method holders) every method was a member of the package class, and this section's title was "Test-variant name coherence: production names are pinned, test-side method declarators Δ-rename". performNameCollisionAnalysis pinned the production element and Δ-renamed the TEST-side declarator in each of the three shapes above (strings' `ΔReplacer`, CS0102 + CS0246 otherwise; sort's `ΔSort`, CS1501 with method-group CS1503s otherwise; math/big's free `Δnorm`, CS0111 otherwise, resolveReceiverParameterCollisions comparing emitted parameter lists, the FREE function renamed when both sides were test-declared). The rename registry was object-keyed (testMethodRenames map[types.Object]bool) and session-scoped across both variant passes. At landing the behavioral regression check was byte-identical (×402). The full text is at master 4efe149858. -->

## A production free function and a same-named method keep their names

A package that declares `func (t *Type) IsTupleType() bool` and `func IsTupleType(t *Type) bool`.
The method's Go-named forwarder and the function both have the signature `IsTupleType(ж<Type>)`, because a
method's receiver is the extension method's leading `this` parameter, which does not count in C# signature
identity. The method's body is `IsTupleType⁔`, beside the function in
the package class, and its Go-named forwarder stands in `Type`'s holder in `package_info.cs`. The body's
suffix keeps it apart from the function, and the forwarder never meets the function in one class, so both
keep the Go name:

<!-- source: src/tests/Behavioral/FuncMethodSameNameCollision/shapes/shapes.cs:11-13 -->
```csharp
internal static bool IsTupleType⁔(/*this*/ ж<Type> Ꮡt) { return isTupleType(ref (Ꮡt).DerefOrNull()); }

public static bool IsTupleType(ж<Type> t) { return isTupleType(ref (t).DerefOrNull()); }
```
<!-- source: src/tests/Behavioral/FuncMethodSameNameCollision/shapes/package_info.cs:100-101 -->
```csharp
partial class shapesᴛType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsTupleType(this ж<Type> Ꮡt) => shapes_package.IsTupleType⁔(Ꮡt);
```

A package that calls either reaches it the way Go does: a method call binds the extension, and a qualified
call or a function value names the package class's function:

<!-- source: src/tests/Behavioral/FuncMethodSameNameCollision/main.cs.target:29, 33 -->
```csharp
    fmt.Println("foreign", t.IsTupleType(), shapes.IsTupleType(t), shapes.IsTupleType(Ꮡ(new shapes.Type())));
…
    var isTuple = shapes.IsTupleType;
```

(Guarded by the `FuncMethodSameNameCollision` behavioral test — a local pair, a function value, a cross-package
pair called and taken as a value, a pair with a further parameter, and a non-colliding control,
output-compared against `go run`.)
<!-- Until 2026-11-11 this section was "A production free function and a same-named method: the function Δ-renames". Both declarations were members of the package class (CS0111), so funcRenamedForMethodCollision Δ-prefixed the free function (`ΔIsTupleType`), deciding from go/types alone (emittedSignaturesCollide) so every importer reached the same answer with no metadata between packages. It was decided at the Go level and over-approximated: a pointer-receiver method emitted as `this ref T` was renamed without needing it (the guard's Deep and Combine). Only production declarations counted; a whole-file hand-own kept its spelling (std's one production pair, testing.checkParallel, lives in testing.cs, which -stdlib does not emit; its only external caller, testing/cryptotest's go:linkname push, composes the target from the directive's text). Guarded then also by TestProductionFuncMethodCollisionRename. The full text is at master 4efe149858. -->

## A NESTED package's production `GoImplement` record anchors to the production metadata file

An EXTERNAL test variant's collected `GoImplement` records are split across **two** anchor files, because the go2cs-gen `ImplementGenerator` hosts its output in the **first class** of the attribute-bearing file: a record whose generated adapter must be a member of the test package class goes to `package_info_external_test.cs` (whose first class is `<pkg>_test_package`), while a record that generates a partial/adapter on the **production** class stays with the production-anchored `package_test_info.cs`. `isTestAnchoredImplementRecord` decides which, by testing the implementer name against the production class's qualifier.

The anchor is a **file-level** property — `GetFirstClassName` reads the first `ClassDeclarationSyntax` in the compilation unit — so two required anchors mean two files; this is a workaround for the generator's positional contract, not an intrinsic need. The external unit is written only when the variant actually records test-anchored attributes, so utf8-class packages keep their single-file shape. It carries **no** `[GoPackage]` (the attribute-bearing partial stays in `package_test_info.cs`, CS0579) and **no** `global using` aliases (they must be declared once per compilation, CS1537).

⚠ **The `_test.cs` suffix on `package_info_external_test.cs` is load-bearing.** It is what excludes the file from the *production* project, via the shared `csproj-template.xml` `<Compile Remove="*_test.cs;…">` glob and `productionCSFiles`. `package_test_info.cs` does *not* match that glob, which is why it has its own explicit entry in the template. ("External test package" is Go's own term for `package <name>_test`.)<!-- history: the external unit was first named package_info_test.cs (2026-07-18) to ride the glob, a near-anagram of package_test_info.cs; it was renamed package_info_external_test.cs on 2026-07-21. --> Any future rename must keep the `_test.cs` suffix, or add an entry to the shared template — which re-emits, and so churns, every behavioral `.csproj`.

The live records qualify the implementer **namespace-relative — WITHOUT the `go.` root**: math/rand's external `rand_test` casting `*rand.Rand` to `io.Reader` records `ж<math.rand_package.Rand>`. `isTestAnchoredImplementRecord` therefore recognizes the relative qualifier alongside the BARE (`rand_package.`) and fully-rooted (`go.math.rand_package.`) forms. Comparing only those two, a **top-level** package would match by accident — its relative qualifier *is* the bare form (`sort_package.IntSlice`) — while every **nested** package (`math/*`, `text/*`, `net/*`, `encoding/*`, `container/*`, `hash/*`, `crypto/*`) would mis-anchor to the test file, and the generator would emit a SHORT `StructName` inside `rand_test_package`, producing `ж<Rand>` where no `Rand` is in scope, against the converter's cast site, which assumes production anchoring (`new rand.RandжReader(r)` against `using rand = go.math.rand_package;`): two CS0246s in the generated `.g.cs`.

⚠ **`package_info_external_test.cs` and `package_test_info.cs` are MERGE-PRESERVING.** After any change to this routing, DELETE both files *and* the package's `Generated/` directory before re-running the pipeline — otherwise a stale record persists in **both** anchors and masks the result.

## Test suites REFERENCE the production project instead of recompiling it

A `-tests` model that recompiles the production `.cs` into the test assembly duplicates the production types. That is harmless until another referenced assembly surfaces one of those types in its API: `strings.ToLowerSpecial(unicode.SpecialCase, …)` and `hash.Hash : io.Writer` name the type in the production assembly, while the test source binds a distinct recompiled copy. No compile-set adjustment repairs that identity split.

`-tests` therefore selects among **three test-project models** (`selectTestProjectModel`, recorded as `testProjectModel` in the manifest):

- **`reference`** — a black-box-only suite references the colocated production project and emits only the external test package into the test assembly.
- **`whitebox-reference`** — a suite with an internal variant still references production, but emits the internal `_test.go` declarations into a separate friend-assembly bridge. This keeps the production assembly as the sole identity while preserving access to Go-unexported members.
- **`recompile`** — the same-assembly shape, used only as the deterministic fallback when test-contributed metadata genuinely has to mutate a closed production type.

The fallback gives the suite a copy of the package's types. Where another package of the tests' closure imports the package under test, the two
meet: `ginkgo/v2`'s `internal_test` reads `internal.Labels` and `ginkgo.Labels`, an alias of it (CS0012). It also writes the class of a
conversion into the production class, where a test file does not see it (controller-runtime's `pkg/controller`, pgx's `pgxpool`, CS0246). A
module's black-box-only suite (`externalSuiteRecompiles`) therefore takes the fallback only where its records mutate a production type, by the
predicate that the white-box model uses: the generator writes every other adapter into the test's own class. A standard library package keeps the
model its row was validated with. In the module's suite the package's types are another package's for the constraint of a generic as well: a
helper of the tests, `func join[T str](ts ...T)`, takes a value type of the package through the constraint's witness, as in any importer
(`suiteRefersToModule`), since no record of the test assembly can add the interface to a closed type (CS0315). The external half of a module's
mixed suite follows the same rule, and in its internal half a value of the package goes to another package's generic so
(`productionValueIsForeign`). Guards: `TestAnExternalSuiteOfAModuleRefersToItsPackage`, `TestAModulesMixedSuiteTakesAValueThroughAWitness`.

Both reference models bind the package under test as an ordinary imported package: exported aliases and implementation metadata load from the colocated `package_info.cs`, its types render package-qualified, and `isSameAssemblyPkg` is false. Their `package_test_info.cs` is a **test-class-only metadata anchor**; it never declares a local production partial.

The white-box extension has five coupled parts:

1. The normal production scan already reads build-selected same-package `_test.go` files to stabilize alias-shadow spelling. That same cheap scan also reports whether an internal test file exists. Only then does the production `.csproj` emit `<InternalsVisibleTo Include="$(AssemblyName).tests" />`; packages with no internal tests remain byte-stable.
2. Internal test files emit into `<name>_internal_test_package`, with `using static <namespace>.<name>_package`. Production declarations remain untouched. Test-host registrations retain the Go package name in the manifest but target this bridge class.
3. `go/packages` loads production, internal and external test variants together. An external test reference is routed to the bridge only when its `go/types.Object` belongs to the production import path **and** its declaration position is in `_test.go`; production objects and same-spelled unrelated declarations keep their ordinary route. This is how `io_test` reaches `ErrInvalidWrite` from `export_test.go` without source rewriting or a generated alias contract.
4. Test-contributed implementation adapters are owned by test metadata anchors — a MIXED suite has **two**. The generators host output in the FIRST class of the attribute-bearing file, and a mixed white-box assembly has two classes generated code must merge into, so the two-file split of [A NESTED package's production `GoImplement` record](#a-nested-packages-production-goimplement-record-anchors-to-the-production-metadata-file) returns in mirror image: records whose generated partial must merge with a **bridge-declared** type (a BARE record name in the internal variant's declared-name set — `splitWhiteboxVariantRecords`) anchor in **`package_info_internal_test.cs`**, whose first — and only — class is the bridge (also the bridge's single `static` declaration and its `[GoPackage]` carrier); every other record — production-qualified, foreign, or external-declared — stays in `package_test_info.cs` under the external test class. Anchoring a bridge implementer in the external class would generate a phantom empty type there instead of merging with the real declaration. Deferred adapter markers are redirected only when the exact `(struct, interface)` pair appears in a test anchor (`emittedAdapterPair`); the anchored reference is composed `<anchor>.<member>` where the member comes from the **record's** spelling (`anchoredAdapterMemberName` — `adapterStructKey` normalizes a qualified production struct to the generator's foreign `<pkg>_<Simple>` form and leaves a variant-local name bare, exactly the generator's local-vs-foreign naming split; composing from the cast site's spelling instead would emit `ParseErrorжerror` where the generator writes `csv_ParseErrorжerror`), and each pair remembers **which** anchor file recorded it. Imported production adapters keep pointing to their defining assembly. The generator also recognizes a collision-renamed embedded value property (`ΔBuffer` for embedded `bytes.Buffer`) as the same promotion hop, and scans the current compilation for friend-bridge box-receiver extensions by **simple name** when — and only when — the struct has no local declaration (the bridge spells its box parameter through the imported alias, `this ж<Replacer>`, and the metadata-only case is precisely the one whose discovery compilation is null).
5. The metadata seed imports the production, bridge and external-test classes as needed, but its first and only declaration remains the selected test anchor. An internal-only suite's bridge is both the test class and the bridge, so the seed imports it exactly once (a second, global import of the same class is CS8933). This keeps go2cs-gen's positional anchor contract deterministic for mixed and internal-only suites.
   **A MIXED suite's `package_info_internal_test.cs` is therefore written UNCONDITIONALLY, records or not.** The file is not only a metadata anchor: it is the bridge class's ONLY `public static partial` declaration. Every converted SOURCE file opens its package class bare — `partial class registry_internal_test_package {` — exactly as production and external-test sources do, with the modifier living in the metadata file; see [`package_info.cs`'s `TypeAccessibility` section](source-generators.md#package_infocss-typeaccessibility-section-pins-each-types-accessibility-in-source) for the same division of labour applied to types. Writing the unit only when the variant contributed bridge-anchored `GoImplement`/`GoImplicitConv` records would leave a record-less bridge with no `static` declaration anywhere, and an internal test file declaring a method on a production type — which converts to an EXTENSION method — would then be **CS1106**. `internal/syscall/windows/registry` has one such line, `func (k Key) SetValue(name string, valtype uint32, data []byte) error` in its `export_test.go`. Mixed suites that appear to escape it do so *incidentally*: `sort`, `bytes` and `strings` each happen to have a go2cs-gen `RecvGenerator` file that re-declares the class `public static partial` — a generator supplying a modifier the emitter owes. A record-less bridge writes an anchor whose sections are all empty, which is what the production and external-test seeds do in the same situation. Guarded by `TestWhiteboxBridgeUnitIsWrittenWithoutBridgeRecords`.<!-- measured at the fix (2026-08-14): registry moved from build-blocked to 4 of 6 (residuals TestValues, a raw-address array reinterpret materializing a zero-length array<T>, and TestGetMUIStringValue). -->
6. The friend grant is **inserted after template rendering**, never as a template verb: a user-supplied `-csproj` template keeps its verb count and renders unchanged (`insertFriendAssemblyAccess`, anchored on the first closing `PropertyGroup`). And the reference models' anchored metadata writes treat the anchor class as the local type scope (`metadataAnchorLocalTypes`), while the recompile model's anchored writes keep the production-local qualification — there the production class genuinely is local to the assembly.

**A production ALIAS whose right-hand side is ANONYMOUS is carried across with its `global using`.** Go's `type CorpusEntry = struct{Parent string; Path string; Data []byte; …}` (internal/fuzz's `fuzz.go`) has no C# spelling of its own, so the production conversion LIFTS the anonymous struct to a real nested type and reaches it through a compilation-scoped alias — `global using CorpusEntry = go.@internal.fuzz_package.CorpusEntryᴛ1;` at the top of `fuzz.cs`. `global using` is scoped to ONE compilation, and a reference-model test project is a second one that does not recompile the production sources, so without seeding neither half crosses: nothing visits the declaration, nothing claims the lift, and every test-side reference would fall through to `t.String()` and emit **raw Go syntax into a C# file** —

<!-- illustration: not converter output -->
```csharp
internal Func<struct{Parent string; Path string; Data []byte; Values []any; Generation int; IsSeed bool}, error> fn;
```

— CS1031/CS1525/CS1003 cascades in `minimize_test.cs` and `worker_test.cs`. `seedProductionAliasLifts` therefore reads the production package's own `package_info.cs` (which the test conversion already opens for its `GoImplement` pairs) and seeds **both halves together**: the alias into `importedTypeAliases`, so the test metadata file re-emits the `global using`, and the anonymous TYPE into `productionAliasLiftedTypes`, so every renderer spells `CorpusEntry` (`liftedNameFor`, consulted wherever `liftedTypeMap` is). Keying by go/types identity is exact here — production and test variants are type-checked in one `go/packages` load, so the alias's right-hand side and every test-side reference are the same `*types.Struct`.

Narrow on both axes, deliberately — but on the SECOND axis only. Publication is the standing precondition: only an alias the production `package_info.cs` **publishes** is seeded, so a type is never rendered under a name the test compilation cannot resolve, and an unexported alias to an anonymous struct publishes nothing and keeps the ordinary route.

**A NAMED right-hand side is carried too.** "A named RHS already renders through its own qualified name" does not hold wherever the production conversion declares the alias as a compilation-scoped `global using` in the FILE that declares it, because the renderer then spells the BARE alias name in production and test alike. `html/template`'s `type FuncMap = template.FuncMap` is exactly that shape:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
// template.cs, line 4 — the production conversion's own declaration
global using FuncMap = go.text.template_package.FuncMap;
```

A reference-model test project compiles `*_test.cs` ONLY, so `template.cs` is not in that compilation and the bare name resolves nowhere — `new FuncMap(new map<@string, any>{…})` in `clone_test.cs`, `escape_test.cs` and `exec_test.cs` would be **CS0246**. The test metadata file does declare the CROSS-package two-hop spelling (`global using templateꓸFuncMap = go.text.template_package.FuncMap;`), which is what makes this a name-resolution gap rather than a missing import.

So a NAMED right-hand side is seeded too — and only the **name** half of it. The type half stays anonymous-RHS-only, because a named RHS has its own qualified spelling and is already rendered through it, so recording it in `productionAliasLiftedTypes` would re-spell references that already compile. The two kinds therefore need different halves of "reachable", and `recordType` in `seedProductionAliasLifts` is that distinction. The set this widens to is small: in Go 1.26.10's standard library an EXPORTED `type X = <named>` occurs in `html/template` (`FuncMap`), `os` (`DirEntry`/`PathError`/`FileInfo`/`FileMode`), `internal/reflectlite` (`Kind`), `debug/buildinfo` (`BuildInfo`), `encoding/json` and its v2/jsontext forms, `internal/pkgbits`, and a few platform files of `syscall` and `internal/syscall/windows` — and a `_test.go` cannot redeclare such a name in the package's own scope.<!-- history: at the fix (2026-08-19) this replaced an anonymous-RHS-only restriction, measured on Go 1.23's corpus (html/template, os, internal/reflectlite, debug/buildinfo only); the Go 1.26.10 list is from a go/parser scan of GOROOT/src production files on 2026-10-25. --> Guarded by `TestSeedProductionAliasLiftsCarriesLiftAndAliasTogether`, which pins BOTH halves of the named case (the alias seeded, the type not) alongside the anonymous case and the unpublished-alias control.

A converted `TestMain` that calls `flag.Parse()` (internal/fuzz's `worker_test.go`) meets one more layer: unless the converted `flag.CommandLine` knows the host's own `--json` / `--result` / `--junit` / `-timeout` arguments, the run dies with `flag provided but not defined: -json` before any test executes. In Go, `testing.M` registers those flags on `flag.CommandLine` before `TestMain` runs, which is what makes the same `flag.Parse()` legal there.
<!-- history: internal/fuzz built clean after the alias seeding and then stopped here; this also corrected the board's
attribution of the identical symptom on go/internal/srcimporter (the process IS the host; it lacked the flag
registration). -->

**The host registers its own flags first (`src/core/testing/TestFlagBridge.cs`).** The host declares its OWN command line on the converted `flag.CommandLine` immediately before it invokes a converted `TestMain`, which is exactly what `testing.Init()` does for `-test.*` in Go: nothing is consumed or hidden from the parse, the names are simply *defined*, so `flag.Parse()` recognizes them. The full `-test.*` set is registered — with this run's real values for `test.run`/`test.parallel`/`test.v`/`test.short`/`test.count`/`test.timeout`/`test.shuffle` — rather than only the spellings the host was handed, because converted tests READ those flags back (`os/exec` gates on `flag.Lookup("test.run").Value.String()`, `runtime` on `flag.Lookup("test.parallel").Value.(flag.Getter).Get().(int)`); registering less would trade a parse error for a nil dereference, and it is why the typed registrars are used and not `flag.Func`, whose `funcValue` has an empty `String()` and is no `Getter`. The `flag` package is bound **late, by name**, not by project reference: Go's `testing` imports `flag`, but the generated test csproj sets `DisableTransitiveProjectReferences=true` (load-bearing against CS0576), so a `testing` → `flag` reference does not deploy `go.flag.dll` beside the many test hosts whose package does not import `flag` — measured, along with a build cost on every test project — and it is not needed, because the converted `flag` package is present in a test compilation **iff** that package imports it, which is precisely when `flag.CommandLine` is observable at all. A name the test package already defined is skipped, since the converted `FlagSet.Var` panics on redefinition. The host's eleven BARE spellings (`json`, `result`, `junit`, `v`, `short`, `run`, `skip`, `count`, `parallel`, `shuffle`, `timeout`) are defined only when the host's own parse read one of them as a flag (`TestOptions.BareSpellings`: a flag's value is never a spelling, and a value of `--` does not end the flags, as in Go's `parseOne`), because Go's `testing` defines no bare name and a test may define one while it RUNS, where that skip cannot see it: klog's `klogr/calldepth-test` calls `klog.InitFlags(nil)` inside `TestCallDepth`, which defines `v`, and a host that defined every bare spelling at start made that `flag redefined: v`. The pipeline starts a host with `-test.*` spellings alone, so there none is defined; a host started with a bare `-v` still defines `v`, so running that klog test by hand with `-v` still dies with `flag redefined: v`, which no host can avoid while it honours the spelling. The order of the arguments matters: the host's parse stops at the first flag it does not own, so a bare spelling written after a package flag (`-update -v`) is not one it read, is not defined, and the package's own parse then exits 2 with `flag provided but not defined: -v`; written before it (`-v -update`), it is defined. (Guarded by `GolibTests.HostBareSpellingTests`.) Go's `M.Run` also parses when `flag.Parsed()` is false; that is deliberately NOT mirrored, because no member of the class needs it and an unconditional parse would reach `ExitOnError` for packages that merely reference `flag`.
<!-- measured at landing (2026-08-14, platform not recorded): 124 of 141 test hosts did not import `flag`; a `testing` -> `flag` reference cost +33% build time on every test project. -->

**The host STOPS parsing at the first non-flag argument, which is Go's rule (`src/core/testing/TestOptions.cs`).** The bridge above made a converted `flag.Parse()` *recognize* the host's arguments; this makes the host recognize the PROGRAM's. `flag.(*FlagSet).parseOne` stops at the first token that is not at least two characters long and starting with `-`, leaving it and everything after it for the program — and a Go test binary is a program: its `TestMain` may take arguments, and `os/exec` drives its entire helper protocol that way, re-executing the test binary as `exec.Command(exePath(t), "cat")` and dispatching on `flag.Args()[0]`. Without a stopping rule an unknown token such as `cat` would be rejected, every helper child would die at startup with exit 2 before `TestMain` was entered, and the PARENT would report the downstream symptom (`echo: want "foo bar baz\n", got ""`, `ExitCode got 2, want 42`) — one host defect reading as many unrelated failures. Nothing else is needed: the converted `os` package fills `os.Args` from the real command line independently of this parser (on Windows through `syscall.GetCommandLine` + `commandLineToArgv`, on unix through `runtime.argslice`/`goargs_impl.cs`), so the host's whole obligation is to stop, and to leave the trailing tokens untouched on the way past. **Stopping is not ignoring**, and the difference is load-bearing in both directions: `exe cat -n` must leave `-n` to the child rather than parse it as a host flag, while an unrecognized `-flag` appearing BEFORE any non-flag is the host's own command line being wrong — Go errors there too, so it still exits 2 (with Go's own wording, `flag provided but not defined: -x`, since this host stands in for a Go test binary and its stderr is read beside one). The rest of `parseOne` is mirrored for the same reason: a lone `-` is a non-flag by the length test, `--` terminates the flags and is itself consumed, `---x`/`-=x` are `bad flag syntax`, a non-boolean flag takes the NEXT token as its value even when that token looks like a flag (`-run -v` filters on `-v`), and one or two leading dashes name the same flag — the `--json` ≡ `-json` equivalence `TestFlagBridge` already assumed when it republishes these options under their undashed names. (Guarded by `TestingRuntimeTests.FlagParsingStopsAtTheFirstNonFlagAndLeavesTheRestToTheProgram`, which pins all of it through the host's public surface: recognized flags in both dash spellings, the stop, a trailing `-v` that must neither be consumed nor rejected, `-`/`--`, and the unknown-flag and bad-syntax errors before a stop.) <!-- history (2026-08-14, lane claude/host-argv-stop): os/exec's root A closed by this, 23 of 26 rows joining the agreeing set; the package did not bank (27 rows on the relocatable single-file host limit, 3 TestWaitInterrupt rows behind os/signal stubs). -->

**The package's OWN flags participate, because the package is initialized before the host decides (`src/core/testing/TestOptions.cs`, `TestHost.cs`, `TestFlagBridge.cs`).** An unrecognized `-flag` appearing BEFORE any non-flag is the host's own command line being wrong only when nobody else could own the name, and there is a whole class where somebody does: a package that declares its own `flag.Bool`/`flag.String` at package level. `crypto/tls` is the corpus's example — BoGo re-executes the test binary as its TLS shim (`-shim-path=os.Args[0] -shim-extra-flags=-bogo-mode`), `-bogo-mode` is a `flag.Bool` in `handshake_test.go`, so a host that rejected it would kill every BoGo case at startup on `flag provided but not defined: -bogo-mode` before `TestMain` ran.<!-- at the fix: all 3,242 BoGo cases died that way. --> **The mechanism is ORDER, not tolerance.** Go's test binary reaches exactly ONE `flag.Parse()`, and by then `testing.Init()` has defined the `-test.*` set *and* the package's own package-level variable initializers have run, so both vocabularies live in a single flag set — an unknown name is still an error there, just a later and better-informed one. The converted host's parse necessarily runs earlier than the package's initialization, so on its own it would answer a question it cannot yet answer. Three rules restore Go's order: (1) `TestOptions.Parse`'s `default:` arm records the name in `UnrecognizedFlag` and STOPS, exactly as a non-flag token stops it — stopping rather than skipping is forced, because nothing at that point knows a foreign flag's ARITY and `-port 5000`'s value is indistinguishable from a program argument, so everything from the unrecognized name onward is the program's (which does mean a HOST flag placed after a package flag is left to `flag.Parse()` rather than read here; the pipeline places the host's own flags first, and Go's single parse makes the ordering irrelevant on its side); (2) `TestHost.Run` runs the package's own initialization the way Go runs it before main — `RuntimeHelpers.RunClassConstructor` over the declaring types of the registry's delegates, which ARE the converted package's classes — but only when the parse actually met an unrecognized name, so every other run keeps initialization where it is; (3) the verdict is then taken against the converted `flag.CommandLine` (`TestFlagBridge.IsDefined`), after the package's flags and the host's bridged flags are both declared, and an undefined name is still `flag provided but not defined: -x` with flag's own `ExitOnError` code. **The rejection is later, not gone** — and for a test project whose package does not import `flag`, `IsDefined` answers false because no flag can exist rather than as a fallback. Ordering the package's initialization BEFORE `TestFlagBridge.Register` also makes that registrar's redefinition guard effective (it skips a name the package already defined). ⚠ **Creating a delegate over a static method does NOT run its declaring type's static constructor** — `ldftn`+`newobj` is neither a static-field access nor an invocation — so the generated host's `registry.Add("TestX", pkg_test_package.TestX, …)` lines leave the package uninitialized until the first test BODY runs; that measured fact is what makes step (2) load-bearing rather than defensive. Still deliberately NOT mirrored: `M.Run`'s `if !flag.Parsed() { flag.Parse() }`, for the reason the second layer already gives. (Guarded by `TestingRuntimeTests.APackageRegisteredFlagParticipatesAndAnUndefinedOneIsStillRejected`, which stands a class whose *static constructor* declares a flag in for the package under test — written with an explicit static ctor so the CLR's precise non-`beforefieldinit` rules apply — and pins all four claims: the package's flag participates, a flag before it is still the host's, a flag after it belongs to the program, and an undefined name is still exit 2. It is the one test needing the converted `flag` package present, so `BehavioralTests.csproj` references it; `testing.csproj` still must not, and does not.) The payoff is measured at value level: the converted host answers `-bogo-mode -is-handshaker-supported` with `No` byte-identically to Go's test binary, and a filtered BoGo case (`-bogo-filter Client-Verify-ECDSA-TLS1`) **passes** — the converted TLS stack completing a handshake against BoringSSL's own runner.<!-- history (2026-08-17, lane claude/tls-finish): this corrected one sentence of the argv-stop layer; see the BOARD for why crypto/tls did not bank then. -->

**Fallback is based on mutation, not merely on a production-qualified record.** Pointer/value adapters and the shared `T → ж<T>` boxing route are relocatable. A structural conversion involving a production type, or a numeric conversion whose two operands are both production types, would require an operator on a closed referenced type; `recordsRequireProductionMutation` returns `errProductionAnchoredRecords`, and the already-loaded variants are re-emitted once under `recompile`. The black-box `recordsRequireProductionAnchor` gate stays conservative for the ordinary reference model.

The model is abstract, not an `io` patch. `io` is a mixed-suite example: its project builds with one `io_package.Writer` identity, `export_test.go` lives in `io_internal_test_package`, external references bind the bridge by Go object identity, and test-owned adapters coexist with imported `io` adapters. Focused guards cover model selection, conditional internal-test detection, host targeting, mutation fallback, emitted-pair adapter ownership, alias-shadow stability, and collision-renamed embedded-value promotion.
**What the bridge owes the compiler once production is a REFERENCE.** Five rules share one cause: the bridge is the same GO package as production, so every same-package test in the converter reads a production declaration as LOCAL — while its C# lives in a closed referenced assembly. Each lives at the layer that would otherwise make the wrong assumption.

- **A bridge member HIDES the production `using static`.** The bridge binds production through `using static <pkg>_package`, and C# member lookup stops at the first enclosing type carrying the name — so any member the bridge declares hides *every* same-named production member, overload resolution included. container/heap's `func (h *myHeap) Pop() any` hides `heap_package.Pop(Interface)`, and the suite's own `Pop(h)`/`Push(h, i)` would bind the extension by value (CS1620). Such a reference is emitted production-class-qualified (`go.container.heap_package.Pop(…)`), the remedy `packageBuiltinShadows` already applies to a shadowed `using static go.builtin`. The shadow set is the internal variant's package-level declarations **plus its methods** — those emit as static extension members of the same class — keyed on raw Go names, and consulted only for a production-declared package-level object.
- **A production type is FOREIGN for a VALUE implement.** "Local" is what selects go2cs-gen's partial-struct realization, which folds the interface into the type's own declaration; a closed referenced type instead gets a per-interface `ᴠ` VALUE ADAPTER. Both consequences matter and only together: the cast site must CONSTRUCT the adapter, and the record must be EXEMPT from the interface-inheritance prune (sound only for the one-type-one-interface-list partial shape). encoding/binary's `TestByteOrder` casts `BigEndian` to a function-local `byteOrder` that EMBEDS the production `ByteOrder`, so the subsumed `bigEndian → ByteOrder` pair would be pruned as covered — true while a merged partial carries it, false against a referenced assembly, and every `Read(r, BigEndian, data)` would be CS1503. The arm mirrors the existing both-foreign one, `importedValueImplements` check included, so a pair production already records stays a bare implicit conversion.
- **A value adapter must name the anchor its record lands in.** A mixed white-box suite has two metadata anchors, and the value-adapter reference qualified through the external test class unconditionally — right for a production↔production pair, wrong for one whose BRIDGE-declared interface anchors it at the bridge (CS0426). The reference therefore applies `splitWhiteboxVariantRecords`' own bridge-declared-name predicate to the record's two participants, folding in the live LIFTED claims while the bridge is the variant under conversion. (The pointer form already reached the same answer through its deferred marker's `emittedAdapterPairAnchors`; a value adapter's name is composed inline and has no marker to resolve.)
- **A bridge-declared LIFTED name must reach the record split.** That split keys on the record's EMITTED name against a set built from go/types `TypeName` defs, which carry the GO-SOURCE name — so encoding/hex's `type r struct{ io.Reader }` inside `TestEncoderDecoder` would be collected as `r` while its record names `TestEncoderDecoder_r`, the record would anchor in the external class, and the generator would declare a PHANTOM empty type there; every symptom follows from that one type being empty (CS0103 on the promoted embed it does not declare, CS0034 because a phantom is not a converted type declaration and so has no TypeGenerator `(T,T)` `==` to bind exactly, CS1503 at the cast site). The internal variant's live lift claims are unioned in right after it converts, while they still stand.
- **A BARE record name resolves in the variant that RECORDED it, never across variants.** The bridge's declared-name set is a set of SIMPLE names, and the two `-tests` variants are separate Go packages, free to declare the same one: encoding/gob declares `Point` in `codec_test.go` (`package gob`) and again in `example_interface_test.go` (`package gob_test` — the one whose `Hypotenuse` implements `Pythagoras`). Each variant's records are split as that variant converts, and every cross-variant reference is routed by `go/types.Object` identity to a CLASS-QUALIFIED spelling — `whiteboxBridgeNamedType` renders an internal-test type the external suite names as `global::<ns>.<pkg>_internal_test_package.T`, and `whiteboxProductionObject` does the mirror while the bridge converts — so a bare name recorded by the external suite is external-declared *by construction*, whatever the bridge spells the same way. Matching it against the bridge's set regardless would anchor the EXTERNAL pair `Point → Pythagoras` in `package_info_internal_test.cs`, where `Pythagoras` is not in scope: `CS0246`, no test host, and every gob verdict empty — a missing host masquerading as mass runtime failure. The set is therefore consulted only while splitting the BRIDGE variant's own records (`splitWhiteboxVariantRecords`' `bridgeVariant`), and the emission mirror that names an adapter through the anchor its record will land in carries the identical gate (`whiteboxBridgeDeclaredType`), so the two cannot disagree about a pair. Write-time qualification is not a substitute: `qualifyAmbiguousTestTypeRefs` roots an ambiguous bare name at the file it is ALREADY being written into, so a mis-anchored record comes out merely qualified to the wrong variant's class (`gob_internal_test_package.Point`). Guarded by `TestSplitWhiteboxVariantRecordsResolvesBareNamesInTheRecordingVariant`, over a fixture module that declares `Point` in both variants and asserts the collision itself through the real `go/types` scan (`collectWhiteboxBridgeTypeNames`) before exercising either split.
- **The friend bridge's box receivers survive into the pointer adapter.** sync's `export_test.go` declares `PushHead`/`PopTail` on the production `*poolDequeue`/`*poolChain`; the converter emits them as direct-ж primaries, so `poolDequeueжPoolDequeue` must forward `m_box.PushHead(val)`. Two generator rules carry it: the bridge scan matches on the ж argument's last dotted segment (well-defined because it runs only where the struct has no local declaration), since the bridge qualifies the receiver however its own file needs — `this ж<global::go.sync_package.poolChain>` once a `go/*` package in the closure shadows the root namespace — so no one composed spelling (`ж<poolDequeue>`) can match it; and a bridge-bound member is left alone rather than re-derived from the referenced assembly's METADATA, where a bridge-contributed method does not exist (re-deriving it binds `m_box.Value`, CS1929).

A sixth lives in `golib`: **`reflect` reads a package class's `[GoPackage]` stamp, not its NAME.** Reconstructing a type's Go package by trimming `_package` off the declaring class name is a heuristic the bridge breaks by design, since `binary_internal_test_package` hosts declarations Go-declared in `package binary`, so both of `GoReflect`'s readers (`GoTypeName`'s qualifier and `PkgPath`) prefer the stamp, with the name-trim kept only for a hand-written class carrying none; the two agree for every ordinary converted package. encoding/binary would catch the name-trim through Go's own asserts twice: `TestNoFixedSize` compares the error text `… not fixed-sized in type *binary.Person`, and `TestSizeAllocs` NAMES its subtests from `reflect.TypeOf(v)`, so a whole subtest set would appear under invented names with no Go counterpart.

**Reference closure (the declaration-edge rule).** The test project's references are the direct-import set, plus the alias scan, plus — because binding *any* referenced type in C# requires the assemblies that type's **own declaration** names — the **declaration closure** of that set (`declarationClosureImports`, both project models). Two declaration edges carry it: an interface's **base interfaces**, and a struct's **field types**. *Interface bases:* Go interfaces satisfy structurally *and* compose by embedding; C# interfaces are nominal, so the converter carries both shapes as C# inheritance at each interface declaration (`getStructuralInterfaceBases`): `hash.Hash` **embeds** io.Writer, io/fs's `fs.File` lists `Read`/`Close` explicitly and does *not* embed io, and both emit a converted declaration that NAMES an io base. Such a base edge belongs to the **declaring package's** import graph, so it appears in no test import and no alias `using`; `DisableTransitiveProjectReferences` then hides the declaring assembly's own io reference, and every site that names the interface fails CS0012:

- the emitted **conversion record** — hash/maphash's `[assembly: GoImplement<Hash, hash_package.Hash64>(Pointer = true)]` and crypto/hmac's `GoImplement<hmac, hash_package.Hash>`, whose closures reach `hash` but never `io` (`'io_package.Writer' is defined in an assembly that is not referenced`);
- the **go2cs-gen adapter** realizing that record, whose class declaration lists the interface; and
- every converted production/test **source** that names it (`(fs.File, error) Open(...)`, hmac's `justHash`).

*Struct fields at a composite literal:* the converter renders a Go composite literal as `new T(Field: …)` — a call to the **fieldwise constructor** go2cs-gen generates for a converted struct, whose parameter list spells out **every** field's type — so binding that call needs every field type's assembly. `testing/quick`'s `Config` holds a `Rand *rand.Rand`, so `image/draw`'s `quick.CheckEqual(orig, sqDiff, &quick.Config{MaxCountScale: 10})` fails `CS0012: The type 'rand_package.Rand' is defined in an assembly that is not referenced` *at the `new quick.Config(…)` expression*, with `math/rand` in no import list on either side. No interface closure can ever reach it — `Rand` is a **struct**, so the shape is invisible to a base-interface walk; it is the same missing-declaration-edge defect one type-kind over.

The alias scan cannot reach either class: the named type *does* bind by name — its own package **is** referenced — and what is missing is a package named inside that type's own C# declaration. Three gates keep the closure minimal, because over-inclusion is its own defect — every extra reference is churn across the validated corpus plus a chance at a duplicate-type conflict:

- **Seed only from the files the test assembly COMPILES** (`referencedTypeSeeds` walks the retained syntax rather than iterating the `TypesInfo` maps, which also makes seed order deterministic). A compile-excluded Example/Benchmark-only file ([below](#an-examplebenchmark-only-test-file-is-dropped-from-the-compile-set)) is analyzed — so its declarations still reach the manifest — but no C# is emitted for it, so it names nothing the compilation must bind. Seeding from one would hand `compress/gzip` five references (`context`, `crypto/tls`, `mime/multipart`, `net/http`, `net/url`) reached through `http.Request`'s fields, from an `example_test.go` that is not compiled at all, and `go/token` a `go/ast` reference the same way.
- **Start the interface walk from named types, never from whole packages,** and follow bases **transitively** (`b.B : a.A : io.Writer` needs both `a` and `io`, because a base's own declaration must bind in turn). C# needs a base's assembly only when the derived interface is BOUND, and walking every exported interface of every referenced package would hand `io` to nearly the whole corpus through `fmt.State`'s structural io.Writer base — a reference no project that merely calls `fmt.Sprintf` requires.
- **Fire the struct-field edge only where a composite literal CONSTRUCTS the struct** — that, not mere value use, is what demands the field types, and one level suffices (the generated constructor's parameters default unless supplied, and a *nested* literal is itself a seed). Measured against the corpus: validated packages hold `sync.Once`, `sync.Map` and `reflect.Value` **values** (strconv's package-level `atofOnce`, encoding/binary's `reflect.ValueOf`) and compile clean with no reference to `sync/atomic` or `internal/abi` — so a "named by value" rule would add references that nothing needs. `os.File`'s single `*file` field likewise never drags internal/poll, syscall and the rest of os's private graph in. An **EMPTY** literal carries the edge only for a struct declared in a **ROOT** package, and the boundary is ACCESSIBILITY rather than a package list: `T{}` renders `new T(nil)` — go2cs-gen's dedicated nil constructor, which names no field — but the FIELDWISE overload stays a resolution candidate wherever it is visible, and binding a candidate means binding its parameter types. That constructor is `internal` for any struct with an unexported field, so outside its assembly and friends it is not a candidate at all (which is exactly why mime's `once = sync.Once{}` and testing/quick's `return reflect.Value{}, false` need nothing), while a root package's struct IS visible that way — recompiled into the test assembly, or reached through the white-box `InternalsVisibleTo` grant. math/rand/v2's `*p = ChaCha8{}` would fail `CS0012 … 'chacha8rand_package.State' … assembly that is not referenced` at the `new ChaCha8(nil)` expression, with internal/chacha8rand named in no import list on either side.

A **root's own package is never an addition**, and the external variant makes that load-bearing rather than theoretical: `go/packages` names it `<pkg>_test`, which resolves to no importable package at all, so a `bytes_test` struct literal whose field type is declared beside it fails the whole conversion with the loud `resolve test project dependency "bytes_test": package bytes_test is not in std`. Every root's `PkgPath` therefore seeds the already-referenced set (its types compile into the test assembly, or bind through the production project reference the template already carries).

`testing` is skipped as a walk **source** (`closureWalkable`): it binds to the hand-owned `core/testing` shim, whose C# declarations are authored by hand and share only *names* with Go's — Go's `testing.T` embeds a `common` holding `io.Writer`, `time.Time`, `sync.RWMutex` and a dozen more, none of which the shim's two-field `T` declares, so inferring C# edges from the Go declaration there is simply invalid. Every `-tests` compilation names `testing.T`, making this the widest over-inclusion the struct rule could possibly cause; nothing is lost, since the shim's reference is fixed in the project template.

Each interface step runs the same `types.Implements` candidate match the converter uses at the declaration site (identical exported / non-alias / non-generic / method-set / strictly-fewer-methods gates) — deliberately taken *before* that function's covered-by-embed skip and minimal-covering-set prune, so the result is a superset of the emitted base list and no emitted base's assembly can be missing. Only the declaring package's own imports are scanned, so a same-package base needs no separate visit (an interface implements its base's bases too, so those candidates are found directly), and the output is a sorted set, so the map-ordered walk stays deterministic. It is a pure project-reference concern (the manifest dependency list stays import-derived), empty for a package whose named types carry no foreign declaration edge (unicode/utf8/path/cmp/itoa → unchanged), and `{io}` for io/fs, hash/maphash and crypto/hmac. **Measured minimality:** regenerating every validated package's `.tests.csproj` and diffing is the instrument, and it is what rejected each looser rule in turn — an un-file-scoped seed drifted `compress/gzip` (context, crypto/tls, mime/multipart, net/http, net/url) and `go/token` (go/ast); a "named by value" struct edge drifted more (encoding/binary, errors, hash/crc64, internal/fmtsort, math/rand, math/rand/v2, mime, os/signal, strconv, strings, testing/quick); an "any composite literal" edge — the empty form *unscoped* — still drifted encoding/binary, mime and testing/quick. Every one of those gates remains a **zero-drift** rule. The **root-scoped** empty-literal edge is measured the same way, and it is the one edge that is deliberately not zero: converting every package twice on one binary with that edge neutered and restored, it changed only `math/rand/v2`, by one line, `<ProjectReference Include="$(go2csPath)core/internal/chacha8rand/internal.chacha8rand.csproj" />`. That is the root set itself and nothing else: the three foreign-struct negatives (`mime`, `testing/quick`, `encoding/binary`) that rejected the unscoped form stay byte-identical, as does every other validated package. (Run that probe with the converter's exit status checked — every conversion must succeed on **both** sides: a conversion that *fails* writes no csproj, so an ignored failure reads exactly like "no drift", and that false-clean is how the `<pkg>_test` self-reference below first hid.) Guarded by the `TestSelectTestProjectModel`, `TestRecordsRequireProductionAnchorGatesReferenceModel`, `TestWriteTestProjectReferenceModelBindsProductionProject`, `TestReferenceModelSeedAnchorsTestClassOnly`, and `TestDeclarationClosureImportsSurfacesForeignDeclarationEdges` (foreign-package interface base, own-package structural base, transitive `b → a → io`, the `fmt.State` narrowing with its positive control, the empty-closure case, the `*rand.Rand` struct field at a composite literal **with its by-value-only negative**, a func-typed field's signature, the one-level field boundary, the compile-excluded-file negative with its own positive control, the external-variant self-reference negative, and the `testing`-is-never-walked negative) converter unit tests.<!-- history: unicode (28 tests, incl. TestSpecialCaseNoMapping and the testing.Benchmark-driven TestCalibrate) was the first package validated under the reference model, and crypto/hmac (172 tests) the first the foreign-package rule unblocked. io/fs compiled clean but did not yet validate then: TestCVE202230630's globWithLimit recursion overflowed .NET's fixed thread stack before Go's depth > 10000 guard; io/fs is a validated row at 3e3f18925a. -->

**The third closure edge — a MEMBER ACCESS.** The two edges above are edges of a named
TYPE's declaration; the third is the edge of an **access**: resolving `x.M` requires BINDING `x`'s type, and
when `x` is declared in another package that type is spelled nowhere in this compilation — not in an import,
not in an alias `using`. `unique` is the witness: `handle.go` declares `var cleanupMu sync.Mutex`, the
white-box suite calls `cleanupMu.Lock()`, and the test project referenced no `sync` — `handle_test.cs` failed
`CS0012 … 'sync_package.Mutex'` twice, no host linked, and the package's suite had never been measured. Adding
the production package's whole import list instead is the looser rule the reference model exists to avoid (it
would have added `internal/stringslite` and `unsafe` here, and far more elsewhere). The seed is every
`*ast.SelectorExpr`'s BASE type, `namedTypesIn`-expanded, then `reach()`ed and `enqueue()`d like a field edge;
a package-QUALIFIED selector (`sync.Mutex`, `lib.F`) is not this shape at all — its base is a `PkgName`, which
has no type — and the import that spells it already carries the reference.

**Measured minimality — two restrictions, each rejecting a looser form.** The probe is
the one this section prescribes (regenerate every validated package's `.tests.csproj` and diff, with the
converter's exit status checked on both sides: every conversion must succeed, since a failed conversion
writes no csproj and reads exactly like "no drift"). (1) *The receiver, not every named declaration.* "The
type of every var/const/func the compilation NAMES" is equally true of C#'s binding rules in the abstract, and
drifts many projects — `bufio` into compress/bzip2 and image/gif, `internal/abi` + `internal/reflectlite` into
errors, three references into hash/crc32 — all of which compile clean today with none of it. Naming a
declaration does not force its signature to be materialized; accessing a member of it forces the receiver's.
(2) *`_test.go` files only, scoped per FILE.* Under the reference model the production sources are not in this
compilation — they are in the referenced assembly, which carries its own references — and seeding from them
too still drifts several (crc32's `castagnoliOnce.Do`, math's `cpu.X86`, …). Per-file rather than per-package
because go/packages loads the INTERNAL test variant with the production files alongside its own, so a
package-level gate lets every production receiver back in. With both restrictions the roster is **zero-drift**:
unique's single `<ProjectReference Include="$(go2csPath)core/sync/sync.csproj" />` is the only line that
changes across the roster. <!-- at that roster: 73 packages; the looser forms drifted 23 and 13 of them. --> Under the
**recompile** model the edge is a no-op by construction — that model adds
`production.Imports` wholesale, so a production receiver can never be an addition. Guarded by
`TestDeclarationClosureImportsSurfacesMemberAccessEdges` (the unique shape through real test variants, plus
the named-but-not-accessed, production-source-only and package-qualified negatives). One more rule fell out
of the family's own `testing`-never-walked negative: `testing` must never be an ADDITION either, for the same
reason it is never a walk SOURCE — its reference is fixed in the project template, which is why the caller
strips `"testing"` from the import-derived set rather than passing it through as already-referenced, so
`reach()` honours `closureWalkable` too.

**The fourth and fifth closure edges — a ZERO-VALUE DECLARATION and a RECORDED INTERFACE BASE.**
`log` and `go/scanner` sat on the build-blocked list with one CS0012 family each, and each named a demand the
first three edges structurally cannot see.

*`log` — the zero-value declaration.* `TestNonNewLogger` writes `var l Logger`. There is no composite literal
anywhere in it, so the struct-field edge's `*ast.CompositeLit` seed never fires — but Go's zero value of a
struct is not `default(T)` in the emission. The converter renders the declaration as a **constructor call**:
`ref var l = ref heap(new Logger(), out var Ꮡl)` for the address-taken shape (`escapeAnalysisOperations`),
`new Logger()` otherwise (`visitValueSpec`). C# overload resolution must materialize every **accessible**
constructor's signature before it can choose one, and under the white-box `InternalsVisibleTo` grant the
package-under-test's `internal` fieldwise overload is accessible — so `log_test.cs` failed
`CS0012 … 'atomic_package.Pointer<>' … assembly 'sync.atomic'` at `new Logger()`, `Logger`'s three `atomic.*`
fields being spelled in no import list on either side. This is the **empty-literal edge's exact demand by
another route**, so it feeds the same seed (`constructedEmpty`) under the same ROOT/accessibility gate, scoped
to `_test.go` files for the member-access edge's reason. `math/rand/v2`'s `*p = ChaCha8{}` and log's
`var l Logger` are one rule.

*`go/scanner` — the recorded interface base.* A converted **concrete** type names no interface in its own
emitted declaration — `partial struct ErrorList /*[]ж<Error>*/;` names none at all. Its bases arrive
as the **VALUE-form `[assembly: GoImplement<T, I>]` records** its package emits, which the go2cs-gen
`ImplementGenerator` realizes as `partial struct ErrorList : global::go.sort_package.Interface` **inside the
declaring assembly**. The metadata type therefore *declares* that base, and binding **any** member on it makes
the compiler resolve the base list: `list.Sort()`, `len(list)`, `Ꮡlist.RemoveMultiples()` and the generated
`ErrorList`→`error` value adapter's own `m_value.Equals(…)` all failed
`CS0012 … 'sort_package.Interface'`, thirteen times across the suite, with `sort` in no test import and no
alias `using`. The edge hangs off the **member-access seed** the third edge already computes — it is what
binding that receiver additionally costs — and interfaces are excluded from it because the base walk covers
them already.

**Measured minimality — and here the instrument rejected the rule C#'s binding rules appear to justify.**
"The interfaces the receiver's type implements, taken from the declaring package's imports" is the natural
`go/types` statement of the edge, mirroring `interfaceBaseCandidates` one type-kind over. It drifts many of
the validated projects. The reason is that a `GoImplement` record exists only where the converter converted
a **cast**, so Go satisfaction wildly over-approximates the emitted base list: `os.File` satisfies
`syscall.Conn` and handed `syscall` to many projects (compress/{flate,gzip,lzw,zlib}, image and four
image codecs, io, math/rand/v2, regexp, strconv) — while `os` records `File` only against `io/fs.File` and
`io.Writer`, and both **POINTER-form**, which generates an adapter *class* (`FileжWriter`) rather than a base
on the type and so demands nothing of a member binding; `bytes.Buffer` satisfies most of `io` and handed `io`
to `sort` and `unicode/utf8` though `bytes` emits **no records at all**; `internal/buildcfg`'s `Stringer`
handed it `fmt` from an equally empty set. All of them compile clean with none of it. <!-- at that roster: 16 of 96
validated projects drifted, 13 of them through syscall. --> So the **records
are the gate** and satisfaction merely supplies the candidate universe: `packageImplementBases` parses the
package's own freshly-written `package_info.cs` (value form only — `parseExportedValueImplementLines` already
drops the pointer form), keys the interfaces by the implementing type, and the walk fires only where the
receiver's type *and* the candidate's package both match a record. Keyed **per type**, because os's one
genuine `syscall` record is for `rawConn`, not `File`. With that gate the roster is **zero-drift**: converting
every validated package on both binaries changes not one line of one `.tests.csproj`. The lookup is scoped to
the package under test, whose `package_info.cs` this run has just written; a foreign type's base list is its
own package's record set in its own `package_info.cs`, and no measured case has ever demanded one — widening
is the same lookup pointed at that file.

*`go/types` — the widening, measured.* That last sentence held until `go/types`' own suite, whose host build
produced exactly one error: `check_test.cs(78,66): CS0012 … 'sort_package.Interface'`, at `len(list)` in
`if list, _ := err.(scanner.ErrorList); len(list) > 0`. The type is `go/scanner`'s `ErrorList` — the very
type the same-package edge was built for, one package over. `go/scanner` **is** referenced (the suite imports
it) so `ErrorList` binds; what does not resolve is the base list `go/scanner`'s **own** record set realizes on
it, and `sort` sits in `go/types`' PRODUCTION project references (the package imports it) and in no test
import. So the records are read **per declaring package**: a root type's from the `package_info.cs` this
run just wrote, a foreign type's from that package's, resolved through the same `getImportPackageInfo` route
the `<ImportedTypeAliases>` block already reads a dependency's metadata by (layout L3's per-GOOS placement
included) and memoized per import path. An unreadable or absent file yields no edge, exactly as it does for
the package under test. The gate itself is untouched — same value-form records, same per-type key, same
candidate match — which is why the widening does not reopen the drift question: it points one lookup at a
different file.

*The other half: the member bindings that spell no selector.* The same measurement moved the edge's SEED as
well. `check_test.go` never writes `list.Sort()` — it binds `ErrorList` only through `len(list)` and
`range list` — so the member-access seed (`x.M`, the third edge's) never saw it. Each of those lowers to a
member on the value's type all the same: golib's generic `len`, the emitted enumeration, an indexer. The seed
therefore also carries the types a compiled `_test.go` binds a member on through a **builtin call, a range, or
an index/slice** (`memberBound`), and that set feeds the implemented-interface edge **only** — never
`reach`/`enqueue`, because the value is spelled by a package the suite already imports. The boundary the
member-access edge measured stays exactly where it was, and is pinned by the same negatives: a test that
merely NAMES a value of such a type, or PASSES IT ALONG to a function with an exact parameter type
(`var r Rows; Order(r)`), binds nothing on it and surfaces nothing. Seeding this edge from every named type
instead would cross that line — the existing negative fails immediately — which is why the shape is the
member binding rather than the mention. `go/types`' reference set gains exactly one line, `core/sort`, and the
host builds clean. (Guarded by `TestDeclarationClosureImportsSurfacesForeignImplementedBases` — the foreign
positive plus four negatives (no resolver, empty record set, a record keyed to another type, and the
name-and-pass boundary) and the range/index forms — and by
`TestForeignImplementBasesResolverReadsDeclaringPackageInfo`, which pins the value-form-only parse, the
memoization, and the silent-nothing on an absent file. Both fail without the rule, and each half
of it fails them independently.)

Guarded by the `TestDeclarationClosureImportsSurfacesZeroValueVarDeclarations` (the log shape through real
test variants, plus the foreign-struct accessibility negative and the production-source scoping negative) and
`TestDeclarationClosureImportsSurfacesImplementedInterfaceBases` (the scanner shape, plus the three negatives
that pin the gate: **no records ⇒ no edge** even where `types.Implements` says yes, a record keyed to another
type, and the receiver restriction) converter unit tests. `go/scanner` and `log` are packages whose test
projects need these edges.
<!-- history: at the fix go/scanner validated 11/11; log built and ran for the first time (seven of its nine test
functions agreeing with go test) but did not bank, behind runtime.Caller's getcallersp stub (TestAll) and
TestDiscard's allocation-count assert; the Caller root closed on 2026-08-07. Both are validated rows at 3e3f18925a. -->

**The PROMOTED-METHOD edge.** A struct a TEST source declares with an embedded struct compiles into the test
assembly together with the forwarders go2cs-gen emits there for every method that embed promotes (its "Promoted Struct
Receivers", read from the embed's metadata), and each forwarder's signature spells the method's parameter and result
types. go-cmp's `cmp/internal/function` suite declares `type myType struct{ bytes.Buffer }` and imports `bytes` but not
`io`; `bytes.Buffer`'s `ReadFrom`/`WriteTo` take an `io.Reader`/`io.Writer`, and the compile failed
`CS0234 … 'io_package' … namespace 'go'` ×4 in the generated `myType.g.cs`. The edge (`embedders` seeds, walked with
`embeddedStructs`) reaches every named type in the promoted methods' signatures, with the generator's own membership:
exported methods always, unexported ones only when the embed shares the embedding struct's package. It is
`_test.go`-scoped for the member-access edge's reason (a production struct's forwarders are generated in the production
assembly), and embedded INTERFACES are not walked. **Measured zero-drift** across the committed `.tests.csproj` files
(a census of every test-declared embed against each project's committed references: no additions), with the census made
to fire by deleting `io` from every reference set (hits in `go/types`, `io` and `net/http`, each a test type embedding
`bytes.Buffer` in a project that already references `io`). Guarded by
`TestDeclarationClosureImportsSurfacesPromotedMethodSignatures` (red before the edge) and
`TestDeclarationClosureImportsPromotedEdgeIsEmbedAndTestScoped` (a NAMED field and a PRODUCTION embed surface nothing).

**The PROMOTED-FIELD edge** is the same generator's other half. Besides a forwarder per promoted method, go2cs-gen
writes a ref accessor per promoted FIELD of the embed ("Promoted Struct Field Accessors") in the test assembly, and each
accessor spells the field's type. testify's suite tests embed `suite.Suite`, whose unexported `mu sync.RWMutex` is a
legal promoted field in the white-box variant (it is the same Go package); `sync` is imported only by the production
`suite.go`, so the accessors failed `CS0234 … 'sync_package'` in all 13 generated suite files. The edge walks each
embed's direct fields with the same membership rule as the methods: exported fields always, unexported ones only when
the embed shares the embedding struct's package. A foreign embed's unexported fields add nothing, which is why go-cmp's
`myType{ bytes.Buffer }` still surfaces `io` alone. The test-declared embeds in the standard library that the edge
reaches are
`net`'s `lookupCustomResolver` needs `internal/singleflight`; `runtime`'s `GCController` and `TraceMap` need
`internal/cpu` for a padding field; each of those test projects already references the package through another
edge. Guarded by `TestDeclarationClosureImportsSurfacesPromotedFieldTypes`.

## Under the RECOMPILE model the test half CONTINUES the production emission (the `productionSeed`)

The `recompile` model is the only one where the converted `_test.go` files land in the **same C# class**
as production sources this run does not rewrite. Everything the converter numbers or claims per package
is therefore a shared, immutable name supply, and every counter that restarts for the test emission pass
re-mints a name already on disk. Two such supplies are lifted type names
(`productionLiftedTypeNames`) and hoisted big-constant ordinals (`productionHoistedConstOrdinals`) — and
three more need the same rule. All five travel in one `productionSeed` struct,
captured in `convertTestVariants` from the production run's live state (it ran moments earlier in the
same process) **before** the first variant's `resetPackageState`, and installed by `convertTestVariant`
for the **INTERNAL** variant under the recompile model alone:

| Supply | Emitted name | The collision |
|:--|:--|:--|
| lifted type names | `Δtypeᴛ1` | two lifts of differently-shaped anonymous structs (encoding/gob) |
| hoisted big-constant ordinals | `maskᶜ1` | two `const mask = <big>` hoists |
| import force hooks | `initᴛᴛimportꓸcryptoꓸsha256` | production and test files repeating one import |
| the blank-identifier counter | `_ᴛ1ʗ` | a blank package-level `_` in each half |
| `func init()` ordinals | `init` / `initΔ1` | production and test files each declaring `func init()` |

The last three are `crypto/x509`'s, and they are ordinary Go, not exotica. `x509.go` and `x509_test.go`
both `import _ "crypto/sha256"` and `_ "crypto/sha512"` — a test repeating a production blank import is
what a test that exercises those registrations does — and each half emitted the same
`[GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256()` into `x509_package`: CS0111. The
`x509_package` class likewise already held `_ᴛ1ʗ` for `pem_decrypt.go`'s blank const heading an iota
block when `oid_test.go`'s `var _ encoding.BinaryMarshaler = OID{}` re-minted it (CS0102), and
`root_windows.go`'s `func init()` when `x509_test.go`'s own `init` claimed the bare name again (CS0111).

The import hook is the one whose OWNERSHIP is worth stating rather than merely its uniqueness:
exactly one hook per (assembly, imported package) — Go initializes an imported package once per program
and a .NET module constructor runs once per assembly — and the **production** half owns it whenever its
file is in the compilation, because that file is the one a `-tests` run cannot rewrite. The seed is
skipped for the EXTERNAL variant and for both reference models for one reason, stated once: there the
names land in a different class (`<pkg>_test_package`, the friend bridge) or a different assembly
(production, referenced), so they may be reused freely and seeding would only churn validated emissions.

Guarded by `TestTestVariantPinsProductionBlankImportForces`,
`TestTestVariantContinuesProductionBlankIdentifierCounter` and
`TestTestVariantContinuesProductionInitOrdinals`, each pinning both directions — unseeded the test half
legitimately takes the first name, seeded it must step past the production one.

## A recompile-model test project compiles the production sources — so it owes their references and their per-GOOS half

Two more `crypto/x509` roots, both of the same shape: the recompile model makes the production `.cs`
compile items of the test project (`writeTestProject`), and two places that enumerate or probe those
files did not describe what actually compiles.

**The alias scan reads every file the test project compiles.** The tests csproj sets
`DisableTransitiveProjectReferences`, so every assembly the compilation names must be a DIRECT reference,
and the alias scan is what finds the ones no import list mentions (see the reference-closure rule above).
Under the recompile model a production file's `using` aliases are references the TEST project owns, so they
are scanned too. Skipping them would hide in the ordinary case, because a production file's aliases are
usually its own package's direct imports, which the import-derived set already carries; it bites where the
alias names a package reached only transitively. `x509.cs` and `pem_decrypt.cs` emit
`using hash = hash_package;` because `crypto.Hash.New()` RETURNS `hash.Hash` — `hash` is in no import list
of `crypto/x509` and in no reference of its own production csproj, which compiles anyway precisely because
it does *not* disable transitive references; skipping them, the test build fails **CS0246 inside the production
files**. `testProjectAliasScanFiles` names the scan set as "what the test project compiles", with the
production half included under the recompile model and excluded under the reference models (there those
sources compile in their own project and their aliases are that project's concern). Guarded by
`TestAliasScanCoversRecompiledProductionSources`, which pins the model gate as well as the find.

**The enumeration and the static-ctor probe were both flat-only, and layout L3 is not flat.** An L3
package keeps its platform-varying sources in `<goos>/` and its production csproj compiles one folder via
`$(GoTargetOS)/*.cs`; a test project lists compile items explicitly, so the same selection has to be made
when enumerating them (`productionCSFiles`) and when asking whether a production `package_init.cs` exists
(`platformLayoutPath`, the probe that decides whether the test side implements the erasable
`initᴛᴛtests()` hook or declares a static constructor of its own). `crypto/x509` is the corpus's only L3
package on the recompile model — every other L3 suite takes a reference model, where the production
ASSEMBLY carries its per-GOOS half — so neither gap had ever been exercised. Together they cost 187
errors reported against the TEST files rather than the missing folder (`Verify`, `VerifyOptions`' fields,
`loadSystemRoots`, `domainToReverseLabels`, every error type's `Error()`), plus a second
`static x509_package()` beside the real one. Guarded by
`TestProductionCSFilesTakeTheTargetPlatformFolder` (target folder taken, non-target folder not, per-GOOS
`package_init.cs` included, flat package unchanged) and `TestProductionInitProbeFollowsPlatformLayout`.

<a id="an-examplebenchmark-only-test-file-is-dropped-from-the-compile-set-phase-4d-file-exclusion"></a>
## An Example/Benchmark-ONLY test file is dropped from the compile set

go2cs does not run `Example` and `Benchmark` declarations under `-tests`: `discoverTestDeclarations` records them in the manifest with status `unsupported` (its message says their execution is deferred) and the differential oracle filters them from both sides (`eligibleTerminalTestResults` admits only `included` `test`-kind declarations). The same deferral applies to a whole *file*: a `_test.go` file is dropped from the `-tests` conversion/compile set (`selectCompileExcludedTestFiles`) iff **both**
<!-- history: the file-level extension was the "option-a ruling" of 2026-07-24; the deferral is the Phase-4D one the
manifest message names. -->

1. **every RUNNABLE declaration it contributes is a deferred `func Example*`/`func Benchmark*`** — imports do not count as declarations, and neither do pure `type` declarations and methods; any top-level `var`/`const`, or any other plain func (a `Test`/`TestMain`/`Fuzz` func, an `init`, or a *mis-signatured* Example/Benchmark), disqualifies the whole file (conservative by design; `TestMain`/`Fuzz` are deliberately out of scope). The Example/Benchmark classification is the **exact** `isPhase4DExcludedTestFunc` predicate `discoverTestDeclarations` uses (no receiver, no results, no type params, and either a zero-parameter `Example*` or a single-`*testing.B`-parameter `Benchmark*`), so a file qualifies only when it truly contributes nothing to the run registry; **and**
2. **no RETAINED test file references any object the file declares**, resolved by go/types **object identity** across the loaded variant set (never filename or text) — a promotion **fixpoint** over both variants, so an Example a retained test takes by value (`[]func(){ExampleWired}`) keeps its file compiled, and a candidate promoted back to retained can in turn pull further candidates in.

The predicate is pure `go/ast`+`go/types`: go/token's `example_test.go` declares **only** `func Example_retrievePositionInfo()` at top level (its `type p = token.Pos` / `const bad` / `func ok` live inside a raw-string literal fed to `parser.ParseFile`), so a text scan would wrongly disqualify it while the AST predicate correctly qualifies it. go/token is the **demonstrated consumer**: that external `package token_test` file, recompiled into go/token's mixed whitebox+blackbox test assembly, names `token.FileSet`/`ΔPos`/`Token` — types the referenced `go.parser`/`go.ast` assemblies surface from the *production* `go.token` assembly while the recompile makes a *second*, local copy — CS0012 if compiled. With the file excluded, go/token compiles.

**Metadata representation — discovery stays intact; only emission + compile-membership are dropped.** The excluded file's Example/Benchmark declarations still appear in the manifest under their existing disclosed-unsupported status, and its source is listed in `testSources` with a distinct `example-benchmark-only` status. This is *required* for oracle exactness, not cosmetic: `go test` **runs** an Example that carries an `// Output:` comment (go/token's does), so it appears in the raw `go test -json` stream, and the census gate (`manifestCensusGaps`, computed over the *unfiltered* Go results) fails the comparison for any run declaration the manifest does not account for. Dropping the declaration would trip the census; keeping discovery — and dropping only the file's `.cs` emission and its `.tests.csproj` compile item — keeps every already-filtered Example filtered and the differential oracle exact. The predicate lives in `convertTestVariants` (both project models honor it): discovery runs over every test file, emission over the non-excluded subset.

**What an excluded file takes with it.** A package with a qualifying file compiles without the excluded `*_test.cs`, its `.tests.csproj` compile item, the project references + `using` aliases the excluded file **exclusively** pulls in (e.g. math/cmplx's fmt, encoding/hex's os/io.fs/log), and — where the excluded external file is the sole contributor to the external anchor — `package_info_external_test.cs`. One subtlety: the metadata writer **merges** with the committed anchor, so a `GoImplement`/`GoImplicitConv` record contributed *only* by the excluded file (math/rand's `GoImplement<text.tabwriter.Writer, io.Writer>`, from an Example that casts a `*tabwriter.Writer`) survives the merge as a stale record referencing an unreferenced assembly (CS0234); regenerating the anchor from a clean state (as a whole-corpus reconvert does) drops it. <!-- at landing: a GOROOT scan of every committed test suite (go/token the positive control) found 18 validated packages with a qualifying file, each re-validated with identical Test counts, and 17 without, which stayed byte-identical. -->

**Condition (1) admits pure TYPE declarations and METHODS.** go/token's `example_test.go` declares nothing but an Example, and `crypto/tls`'s is the same file in every way that matters: the package's ONLY black-box file, every runnable thing in it an Example. It differs in one respect — its Examples need an `io.Reader` to hand `Config.Rand`, so it declares `type zeroSource struct{}` and one `Read` method — and if that single helper kept the whole file compiled, it would produce precisely the failure the exclusion exists to prevent:<!-- history: admitted 2026-08-15 for crypto/tls; the original condition (1) required every top-level declaration to be an Example/Benchmark. --> `http.Transport`'s `TLSClientConfig` field names `tls_package.Config` in the PRODUCTION assembly while the recompile makes a second local copy, so the field is unnameable — **CS0012**.<!-- at the fix: CS0012 x3 at example_test.cs 88/99/198, three of crypto/tls's four build errors. --> Adding the production reference cannot fix that (the two `Config`s stay distinct types and CS0012 merely becomes CS0029); the file must not be compiled. A type declaration and its methods are admissible because they have no RUN-TIME behavior of their own — nothing executes at package init — and any use by a retained file is a reference condition (2) already resolves. That last clause is load-bearing and is why the type and method objects are recorded in `declared`: admitting them under condition (1) without it would silently disarm condition (2) for exactly those declarations. Everything else stays disqualifying, deliberately: a `var`/`const` initializer can carry side effects and a plain helper func can be `init()`, neither of which any reference edge would reveal.

Guarded by the `TestSelectCompileExcludedTestFilesDropsExampleAndBenchmarkOnly` (positive: external Example-only + internal Benchmark-only), `TestSelectCompileExcludedTestFilesDropsExampleWithHelperType` (the crypto/tls widened-arm positive), `TestSelectCompileExcludedTestFilesKeepsHelperTypeUsedByRetainedTest` (condition 2 over the widened arm — the disarm the rule must avoid), `TestSelectCompileExcludedTestFilesKeepsExampleWithTopLevelVar` (condition 1 negative), `TestSelectCompileExcludedTestFilesKeepsReferencedExample` (condition 2 fixpoint), and `TestSelectCompileExcludedTestFilesKeepsTestMainAndFuzzOnly` converter unit tests.

## A package-qualifier `using` in a converted TEST SOURCE contributes a project reference

Test projects set `DisableTransitiveProjectReferences=true`, so an assembly the package reaches only *transitively* is invisible to the test compile (CS0234). `aliasReferenceImports` covers this by scanning `using` ALIASES for namespace tokens of packages in the transitive import closure and adding a direct project reference for each. It scans the two **metadata** files and the converted `*_test.cs` **outputs**, since its contract covers a file-local package-qualifier `using`.

The shape the output scan catches has no textual import at all: math/rand's `default_test.go` does not import `os/exec`, but `testenv.Command(…)` **returns** `*exec.Cmd`, so the emitted `default_test.cs` binds `cmd.Value.Env` and `cmd.CombinedOutput()` through the os/exec assembly while `exec.` never appears in any import list. Scanning the emitted source finds the qualifier `using` and emits `$(go2csPath)core/os/exec/os.exec.csproj`. The manifest's dependency list stays import-derived — alias targets are purely a project-reference concern — and the scan is additive, so a package whose sources introduce no new qualifier is unchanged.

## Shadowing the names go2cs itself spells (`nil`, golib names, emitter-spelled type names, C# keywords)

Every non-function predeclared Go identifier, the golib public top-level type surface, and the C# keyword list are checked against the three name-protection mechanisms (`keywords` `@`-escape, `reserved` `Δ`-rename, and the shadow analyses). The shapes below need a rule, the others guarded by the `ReservedNameShadows` behavioral test:<!-- census of 2026-07-16, with a minimal transpile-and-run repro per candidate. -->

- **A local named `nil`** (`nil := 5`, legal Go) must not take the nil-literal rendering — `nint default = 5;`, a syntax error — so the ident conversion checks the resolved object, not the *name* (mirroring the `true`/`false` handling): only a use resolving to the universe `*types.Nil` renders as the literal (`default`, or golib `nil` in pointer contexts); a shadowing object falls through to normal rendering (`nint nil = 5;` — `nil` is not a C# keyword, and Go's own scoping guarantees no nil-literal use while shadowed).
- **User types named `builtin` or `sstring`** would shadow golib names the emitter references even when the Go source never spells them — the qualified `builtin.len(…)` calls (emitted when a package method shadows a built-in) would bind the nested user struct (CS1501), and the string([]byte) elision's `sstring` views would bind the user type (CS0030). Both names are in the `reserved` set: the user types decline to `Δbuiltin`/`Δsstring`.
- **User types named `any`, `rune`, `nint`, or `nuint`** shadow spellings the *emitter itself* produces: `interface{}` renders `any` (`slice<any>` bound the user struct, CS0029), an untyped rune-constant default spells `rune` (`c := 'x'` emits `rune c = 'x';`, CS0030), and Go `int`/`uint` map to the C# native-int contextual keywords (`partial struct nint { internal nint d; }` is a CS0523 layout cycle, and `@` cannot fix a name-identity problem). These names must **never** enter the string-based `reserved` set — legitimate emissions re-enter the same sanitizers, so corpus-wide `slice<rune>(…)` would corrupt to `slice<Δrune>` and re-fed delegate compositions corrupt `Func<…, nint, nint>` to `Δnint`. Instead `performNameCollisionAnalysis` registers a package-level TYPE bearing one of these names (`emitterSpelledTypeNames`) in the package-scoped `nameCollisions` map: every ident with that name *in that package* is `Δ`-renamed — exactly mirroring Go's package-scoped shadowing — with zero effect on any other package (the behavioral regression check is byte-identical<!-- [CNR](../Glossary.md#cnr) -->).
- **User types and aliases with one of the other predeclared type names** (`string`, `error`, `bool`, `byte`, `uintptr`, `int`, `uint`, the sized number types: `predeclaredTypeNames`) take the same package-scoped `Δ` rename. Under Go's name the package's `type string []byte` and the `@string` of a literal were one spelling (CS0030, CS0539), `error` in `package_info.cs` was both (CS0104), and `type int64 = int8` was a second `global using int64` (CS1537). The converter renders a type from its text, in which a bare `error` is Go's own, so the package's type is written `Δerror` from its `go/types` object (`predeclaredNamedType`), and another package's from the qualifier in front of it (`foreignPredeclaredTypeName`): every package that declares such a name renames it. An embedded one keeps Go's field name (`internal Δstring @string;`). The descriptor carrier of `type error interface{}` has the renamed name as well (`Δerrorᴅ`), and a use in another package asks the declaring package for it (`foreignNameCollides`). Row: `PredeclaredTypeNames`.
- **An alias named like a C# namespace**, `type io = struct{ n int }` or `type math interface{}`, is a `global using` of that name, and C# finds the namespace first: `System` and `Microsoft` at the root (CS0576), `go.io` and `go.math` inside `go` (CS0118). Such a name takes the same `Δ` rename (`namespaceHidesAlias`). A defined type that is a member of the package's class keeps its name. Row: `PredeclaredTypeNames`, package `over`.
- **`required` and `scoped`** are C# 11 contextual keywords banned as *type* names (CS9029/CS9062, surfacing in both the converted declaration and the TypeGenerator's output). Both are in the `keywords` `@`-escape set like `file` (`partial struct @required`; the `@` escape is valid in every position). go2cs-gen reads a type's name back from its SYMBOL, which carries the bare name, so each DECLARATION it writes from that name (the value-receiver interface partial, an implicit-conversion host, a value adapter's field type) goes through `EscapeCsRefusedTypeName`, which escapes a reserved word and the contextual keywords C# refuses as a type name (`RefusedContextualTypeNames`: `file`, `required`, `scoped`, `extension`), where the reserved-word escape `EscapeCsKeyword` leaves them bare. A LOOKUP by name compares without the `@` on both sides, since a symbol displays `@fixed` and `file`: `type File file` found no struct behind `@file` and had none of its fields (CS1061, charmbracelet/x's `iterm2`). Every other contextual keyword stays bare (`partial struct value`, internal/godebug), as before.<!-- 2026-12-15, COORD ruling on P3's NOTE1: the first cut used `EscapeCsTypeName`, which escapes EVERY contextual keyword for a member-start position (the value clone); legal, but it moved the generated text of std types named `value` and `field` for no defect. --> Guarded by the `ContextualKeywordTypeNames` behavioral test and GenTests' `ContextualKeywordTypeNameTests`, which derives the refused set from the compiler it runs.<!-- 2026-12-15, P5 gen seat (COORD 104055Z item 2). Until then this line said the generator carried the `@` through. It did for a TypeGenerator declaration and a qualified reference, and not for ImplementGenerator's value-receiver partial (`partial struct file : sizer`, CS9056; `required` CS9029; `scoped` CS9062) or ImplicitConvGenerator's host (`partial struct scoped`, CS9062), measured on the row's red build at 2fee9c02ae. embed's `@file` compiled because its only record is Pointer=true. --> `partial` and the other contextual keywords compile clean as type names on C# 13/net9 (verified empirically) and stay unescaped. `record` does not: it is legal as a name, but at the START of a member declaration C# reads it as a record declaration, so a return type `static record M()` or `static record.Entry M()` fails CS1519/CS1001. It sits in `csReservedTypeNames` beside `closed`, `union` and `extension`: a declared type named `record` is renamed package-wide to `Δrecord` (net/http/fcgi's `type record struct`), an import alias or package qualifier named `record` is written `@record`, and a local named `record` stays bare unless its own package declares the type (there every identifier of that name takes `Δrecord`, the package-wide rule above: `ReservedNameShadows`' local `record := 1` becomes `nint Δrecord = 1;`). The type takes `Δ` rather than `@` although, for `record`, the `@` does survive go2cs-gen: one list and one marker serve every member-start keyword, where `@` would need a second, type-position-only escape path. Guarded by the `ReservedNameShadows` and `AliasKeywordPackage` behavioral tests.<!-- 2026-11-25, owner ruling via COORD ("Δrecord (as ruled)"). Until then this line said `record` compiled clean as a type name and stayed unescaped: true as a NAME, false at member start, which no corpus use had reached (P3's alias-escape review row, measured on claude/i9-alias-keyword-escape). Why Δ and not @ -- the @record probe (i9, 2026-11-24, outside the repo): the seat's converter with `record` moved into `keywords`, so a declared type emits `@record`; one Go package declaring `type record struct{ n int; name string }` with a pointer method, value methods (one of them `Clone() record`), interfaces implemented through the value and the pointer adapter (one with a member returning `record`), fmt.Stringer, and `type holder struct{ rec record; n int }`; Debug, windows. Build rc 0, stdout byte-equal to `go run .`. Every member-start spelling go2cs-gen wrote (TypeGenerator's declaration, RecvGenerator's pointer overloads, ImplementGenerator's adapters, the holder constructor) was the qualified `global::go.main_package.@record`; the bare `record` it also wrote sits only in legal positions. So for `record` the `@` survives the generator, unlike S2's finding for `closed`/`union`. The probe did not settle locals: `keywords` would also put `@record` on std locals (crypto/tls, archive/tar and others), and keeping them bare needed a new type-position-only path. The owner chose the existing list. -->
- **The `@` stands in front of a whole name only.** A name that is put together from others takes each part without it: the witness parameter of `P object[T]` is `PΔobject`, the pair `@paramsжobjectΔshape` (`shapeWitnessNamePart`), a field's box `Ꮡstatic`. And a name is looked up as Go spells it where the list has Go's names: `boxAccessorType` finds a local variable `do` that hides the type `@do`, and writes `main_package.@do.Ꮡbase`. A member access keeps the `@` (`x.@static`), so what compares with an emitted selector compares with `structFieldMemberName`, not with the box's name (`zeroSizeFieldStoreTarget`). Guarded by the `KeywordNamedTypes` behavioral test, `composed.go`.
- **`await`** is a keyword only inside an `async` method, where a name so spelled is refused (CS4003, CS1525). Go code converts to plain methods, but the twin go2cs-gen writes of a function that waits (`GoTwinsFor`) is `async` and copies its names, so `await` is in the same `@`-escape set: `@await(c)`, `nint @await = 10;`. Guarded by the behavioral test `AwaitName`, run with `--mn`.
- **`extension`** is a C# 14 contextual keyword banned as a type or alias name (CS9306), and is escaped only in those two positions. A Go package named `extension` reaches C# as an import alias, which is written `using @extension = …;` (the `@` is carried on the alias's type-position uses too, `@extension.Kind e = 1;`). A package that declares a type named `extension` renames that name package-wide to `Δextension`, the same rule as `closed` and `union`. A local or field named `extension` stays bare (`nint extension = 7;`): the name is legal there, and escaping it in every position would put `@` on ordinary std locals. The C# 15 names `closed`, `union` and `safe` get the same `@` at an import alias. Another package reads the renamed type under that name too, `lib.Δnot<nint>`, also where the type is unexported and comes through an exported alias, `type Not[T any] = not[T]`, or a result (guarded by `TypeParamKeywordNames`). The import alias and the type are guarded by `TestCSBannedTypeAndAliasNamesAreEscaped` and the `KeywordPackageAliases` behavioral test.<!-- 2026-11-20, board (qq): goldmark's `using extension = …` failed CS9306. The first cut put `extension` in the keywords set and its footprint moved 6 std files on windows/amd64 (`@extension` on locals in crypto/tls, crypto/x509, image/gif and mime), so the escape was narrowed to the alias and type positions. -->
- **A user type whose name is a spelling the converter maps to a builtin** (`type float struct{…}` in modernc.org/mathutil) is named by its go/types object, never by its spelling: a type-position identifier that resolves to a package-level or function-local `TypeName` (not the Universe) skips the basic-type spellings (`float` to `float64`, `int` to `nint`) and renders as declared, `new @float(n: n, fracBits: fracBits)`. Before this the composite literal emitted `new float64(n: n, …)` (CS1739). Where a type becomes C# from its text (an embedded field, an interface conversion's record) there is no object to ask, so the text must not be ambiguous: Go has no type `float`, and no rule reads that name as `float64`; a user's `int` or `uint` has its `Δ` there (the rule for predeclared names above). With the old reading, an embedded `float` was a `float64` field, and `%T`, reflection and a type switch saw the wrong type with no message. Guarded by the `DeclaredTypeNamedFloat` behavioral test, `embedded.go` for the embedded forms.
- **`__arglist`** is a real (undocumented) Roslyn keyword, so a Go local of that name is escaped: `nint @__arglist = 5;` (unescaped it fails to parse, CS1002).<!-- history: the keyword set once carried the typo __argslist, which covered nothing. -->

Census rows verified fine with **no action needed** (each proven by a transpile-run-compare repro): locals named any predeclared identifier (`nil`, `iota`, `error`, `any`, `comparable`, `rune`, the numeric type names — Go-consistent shadowing carries over); user types named `error` or a predeclared type name in the common self-consistent cases; embedded predeclared fields (`struct{ float64; rune; any; int; string }` — the color-color form `internal rune rune;` compiles, with keyword-mapped embeds escaping only the field NAME: `internal nint @int;`); the golib `Defer`/`Recover` delegates (never spelled in emitted code — the defer machinery's lambda parameters are inferred); and a local named `heap` alongside heap-boxing machinery (`heap<nint>(out var Ꮡx)` is a *generic* invocation, which a non-generic local simple name cannot shadow) — but only the generic form is immune: the ARGUMENT-CARRYING form `heap(new T(), out var Ꮡx)` carries no type argument and does collide (see [A declaration named `heap` qualifies the boxing intrinsic](#a-declaration-named-heap-qualifies-the-boxing-intrinsic)).<!-- history: corrected 2026-08-28; the census row's repro never reached the argument-carrying form. --> Known residuals, documented rather than fixed (unreachable under default flags in any constructed repro, or pathological): a user TYPE named a numeric alias name (`float64`, `int32`, `uintptr`, `complex64`, …) in a package where an emission would be *forced* to spell that predeclared name through inference; and `type string struct{}` (the golib `@string` spelling is escape-identical to the keyword-escaped user name).

## A Go type named like a framework type the converted code writes is told apart by qualification

A converted package writes a few framework types that its Go source never names: a func type becomes `Action` or `Func<…>`, and a function that defers catches `Exception`. A Go type of the same name is a member of the package class, so C# finds it first, and `Action before` meant the Go struct (CS1955, CS0029, CS0155). In a package that declares such a type, dot-imports one, has a type parameter of that name, or gives an import that name (`import Exception "errors"`), the framework type is written in full. The Go type keeps its name:

<!-- source: src/tests/Behavioral/SystemTypeNameShadows/main.cs.target:21 -->
```csharp
public static System.Action Perform(this ж<Action> Ꮡa, System.Action before) {
```
<!-- source: src/tests/Behavioral/SystemTypeNameShadows/main.cs.target:59 -->
```csharp
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }
```

C# tells `Func<T>` from `Func<A, B>`, so only the forms with the declared type's own number of type parameters are written in full: a Go `type Func[T any]` moves `System.Func<T>` and leaves `Func<nint, nint>` alone. A Go type named `System` hides the namespace as well, and the name is then rooted (`global::System.Action`). The same rule covers `Delegate` and the `System.Numerics` operator interfaces of a type-parameter constraint. A package with no such type is written exactly as before. What go2cs-gen writes is always rooted, because it cannot know every name around it. In `package_info.cs` C# finds a namespace before a type that a `using static` brings in, so the records there name a Go type called `System` or `Microsoft` in full, `go.main_package.Microsoft`. An alias, `type System = lib.System`, is written as a `global using`, and C# refuses one named like a namespace at the root (CS0576): an alias of either name takes the `Δ`, `ΔSystem`. (Guarded by the `SystemTypeNameShadows` and `TypeNamedSystem` behavioral tests, `TestHiddenSystemNames` and `TestQualifySystemCollidingLocalTypeRefs`.) <!-- 2026-12-21, COORD order 221645Z item 1 (P2, claude/p2-delegate-names). Census: hiddenSystemNames.go computes the set once per package from its scope, its dot imports and its type parameters. The generator's one bare name was StructTypeTemplate's `object ICloneable.Clone()` (CS0535/CS0538 beside a Go type ICloneable). -->

## A method of a func type named like a member of every delegate takes the `Δ`

A Go func type is a C# delegate and its methods are extension methods. C# looks at a type's own members before any extension method, so a method named `Invoke` was never called: `h.Invoke("a")` ran the func `h` itself, with no diagnostic. `Clone`, `DynamicInvoke`, `GetInvocationList`, `Method`, `Target` and the other public members of `System.Delegate` and `System.MulticastDelegate` had the same problem, or failed to compile. Such a method is renamed where it is declared and wherever it is used, as a method named `ToString` is on any type:

<!-- source: src/tests/Behavioral/DelegateNames/main.cs.target:15 -->
```csharp
public static partial @string ΔInvoke(this Handler h, @string s) { return "["u8 + h(s) + "]"u8; }
```
<!-- source: src/tests/Behavioral/DelegateNames/main.cs.target:90 -->
```csharp
    fmt.Println(m.ΔInvoke("h"), m.Handler.ΔInvoke("i"), (Ꮡm).ΔInvoke("j"));
```

Only a method declared on a func type is renamed. The same name on a struct, and an interface's own `Invoke`, keep their spelling, and the generated adapters forward the interface's `Invoke` to the func type's `ΔInvoke`, through an embedded field too. Reflection still reports the Go name, and so do `runtime.Caller`, `runtime.FuncForPC` and a traceback, for these and for any other function or type the converter renamed (`ΔToString`, `ΔMain`). (Guarded by the `DelegateNames` behavioral test. GenTests' `SystemDelegateMemberNamesTests` compares the list of names with the framework's own members, and `DelegateMethodForwardTests` covers the adapters.) <!-- 2026-12-21, COORD order 221645Z item 2 (P2, claude/p2-delegate-names): delegateMemberNames/getMethodName in identifierNaming.go, Common.IsDelegateMemberName in go2cs-gen. `ReferenceEquals`, the one member of System.Object the reserved list lacked, joined it in the same change. -->

## A method named like a member of golib's pointer type takes the `Δ`

A Go pointer is golib's `ж<T>`, which has public members of its own, and a Go method is an extension method. C# takes the member first, so `p.GoValue()` ran `ж<T>.GoValue` and never the Go method, with no diagnostic. The names of those members are reserved, for every Go declaration, as `ToString` is:

<!-- source: src/tests/Behavioral/ReservedNameShadows/pointermembers.cs.target:216 -->
```csharp
    fmt.Println("local:", p.ΔGoValue(), p.ΔIsPinnedAt(7), p.ΔIsOrderTokenAt(7), p.ΔReadPointerWord());
```

The converter reads the names from `golibPointerMembers` (`src/go2cs/golibNamespaceNames.go`), which GolibTests' `GolibNamespaceNamesTests` writes from golib's own assembly: the public instance methods without a type parameter, the properties of the type pointed to, and golib's own extension methods over a pointer to any type. The last are not taken before a Go method but after it, and converted code calls them itself: with a Go method `DerefOrNull`, the converted code's own `Ꮡt.DerefOrNull()` reached the Go method. A method with a type parameter of its own (`of`, `at`, `field`) is not listed, since no Go call gives C# that type, and C# goes on to the Go method.

`Value` is on the list and is not reserved, because it is a property, and C# passes over a property in a call unless its type is a delegate. Only a pointer to a func type therefore hides a method `Value`, and there `p.Value()` ran the func that `p` points to. Such a method is renamed where its receiver is the pointer. One declared on the func type itself is called on the func and keeps its name, as `expvar.Func`'s does. Where generated code holds the pointer (an interface over it, or a type argument), it calls such a method on `(~p)`, the func:

<!-- source: src/tests/Behavioral/ReservedNameShadows/pointermembers.cs.target:69 -->
```csharp
internal static partial @string Value(this plain p) { return "plain Value of "u8 + p(); }
```

(Guarded by the `ReservedNameShadows` behavioral test and `GolibNamespaceNamesTests`.) <!-- 2026-12-28, J509 (P5, on P3's finding). GoValue came with the value decode of 2026-11-15 (B2); a local pointer's call has been wrong since. -->

## A Go name spelled with a go2cs marker letter refuses its package

go2cs and go2cs-gen name what they generate with marker letters: `Ꮡx` (the address of `x`), `ᴛ1` (a temporary),
`seedˢ` (the literal `"seed"`, hoisted in the standard library and under `-hoist-literals`), `SжI` (an adapter), `Lockꞏtwin` (an M:N twin), and the rest of the glyph table.
Every one is a Unicode letter (Lu, Ll, Lm or Lo), and Go's identifier rule accepts any letter, so a Go name can contain
one and equal a generated name. A package that declares such a name is refused before any file is written, and the
diagnostic names each identifier and the letter:

```go
package main

import "fmt"

func main() {
	seedˢ := "x"
	var v any = "seed" // -hoist-literals moves the literal "seed" into a field named seedˢ
	fmt.Println(v, seedˢ)
}
```

```
main.go(6,2): error GO2CS2015: hoist.seedˢ contains ˢ (U+02E2), a letter go2cs writes into the names it generates (HoistedLiteralMarker); rename it
```

Without the refusal, under `-hoist-literals` that body converts to `@string seedˢ = "x"; any v = seedˢ;`, with the local bound where the
hoisted literal was meant: Go prints `seed x`, and the C# would print `x x`, with no compile error. A user method `func (S) ΔClone() S` would lose the same way to the
generated instance member of that name.

`Δ` is the exception, because numeric Go code uses it as a letter. A `Δ` name is refused only where go2cs or golib would
read it as theirs:
- **A struct field, method (interface methods included) or named type whose name starts with `Δ`.** golib drops one
  leading `Δ` when it projects a converted member's Go name, so `type P struct{ Δt float64 }` would reflect and
  json-encode its field as `t` (unexported, so `{}`) where Go writes `{"Δt":1}`, and `reflect.TypeOf(ΔMatrix{}).Name()`
  would read `Matrix`. Locals, parameters, package variables, constants and functions are never projected and convert.
- **A name equal to one go2cs generates in that package:**
  - the `Δ` rename of any name the package declares, in any scope: a local `slice` is renamed `Δslice`, and C# lets a
    local shadow a static member silently, so it would capture a package-level `Δslice`;
  - `ΔMain` beside a func `Main`;
  - a fixed generated member, such as `ΔCopy` or `ΔAssign`;
  - the shape witness of one of its types, `TΔshape`; its generic witness, `TΔshapeOf` (a generic Go type of that name
    would merge with the generated one into one partial struct); and its dynamic witness, `TΔshapeDyn`, which stage 2 of
    the shape witness will emit;
  - a generated local or parameter shape: `xΔ1` (a shadowed or repeated `x`, read against the base's sanitized spelling
    too, so a renamed local `array` gives `ΔarrayΔ1`), the temporary `Δt` a type switch binds `t` through, `ΔpN`, `xΔp`
    and `ΔeN`;
  - the `Δ` rename of an import's alias or of the package's own name (`using Δstrings = …`);
  - a shape-witnessed type parameter, `SΔScript` for a type parameter `S` constrained by `Script`.

A bare `Δ` is refused as a field or a type, whose projections strip it to an empty name, and converts as a method, whose
projections leave it alone.

`Δt` beside a plain local `t`, `Δx`, a bare `Δ`, a parameter `Δv`, and `Δ`-led package variables, constants and functions
convert unchanged.

A `-tests` conversion refuses a marker letter declared only in a test file before the production half is written (it
reads the test files' identifier tokens; a marker needs no types). A `Δ` rule a test-file name breaks needs type
information, which the test variants get only after the production half is written; the test output is restored on that
refusal.

The marker set is the union of the converter's markers and the generator's and golib's. Only `‿` and `⁔` (Pc,
connector punctuation) are names Go cannot spell.

Guarded by: `TestMarkerGlyphIdentifiersAreRefused` (one site per refused letter class and each `Δ` kind, plus the
must-convert `Δ` names), `TestMarkerGlyphInATestFileRefusesTheTestVariant` (a marker only in a test file: both test
variants refused, the production package not, and the pre-check naming each name once),
`TestMarkerGlyphsAreTheUnionOfEverySideThatWritesThem` (a non-ASCII letter in a converter literal or embedded template, a
go2cs-gen source or a golib identifier that is not listed fails, and a listed letter none of them writes fails),
`TestDeltaMintedMemberNamesAreEveryFixedDeltaLiteral` (a fixed `Δ` name the converter writes must be listed),
`TestRangeFuncTemporariesAreNotRefusedAsMarkers` (the temporaries the range-over-func lowering defines carry `ᴛ` and
are not refused, while the package's own `seqᴛ1` beside a lowered loop is, counted once), and the
behavioral `DeltaNameEdgeCases`, whose output is compared with Go's: every `Δ` shape the rule lets through runs, each
beside the generated name one spelling away (`xΔ1`, `Δw`, `Δunicode`, `TΔTexter`, `Δslice`, `Δarray`). A
`Δ`-led field, method or type converts: go2cs stamps it `[GoName]`, and golib and go2cs-gen read the stamp before
they drop a leading `Δ` (behavioral `DeltaNameProjection`).
<!-- src/go2cs/markerGlyphRefusal.go. The i9 name-collision census of 2026-11-21 (inbox/COORD/20261121T160231Z-i9.md)
     found these classes latent: names containing a marker in its corpora were one, a ts local spelled `Δ` alone. Its
     probes showed the silent ones: a local beats a same-named field (the seedˢ shape), and an instance member beats an
     extension (the ΔClone shape). Ruled R1 by COORD 174705Z, with P3's marker-union and Δ changes. -->

## A Go type named `Value` yields its wrapper's `Value` property to the door `Value‿`

Every named non-struct wrapper (slice, map, chan, array, numeric) exposes its underlying value through a generated
property named `Value`, and C# forbids a member that shares its enclosing type's name (CS0542). So a Go type NAMED
`Value` did not build. The shape is common: `type Value []byte` is go-json-experiment/json's `jsontext.Value`.

Such a wrapper declares the property as `Value‿` (`NamedWrapperValue` in `symbols.json`, projected to Go and C#).
This is the precedent `MapWrapperSet` set for a named map named `Set`, whose generated `Set` yields to `Set‿`.
U+203F is a connector punctuation character, legal in C# and illegal in Go, so no Go name can collide with the door.
Every other wrapper keeps the plain `Value`, byte for byte.

Four places read the property by name, and all four apply the one rule:

- the wrapper templates (InheritedTypeTemplate, IArrayTypeTemplate and the array-view template), through
  `Common.WrapperValueMember`;
- the implicit-conversion records, whose operator reads `src.Value‿` on a source named `Value`;
- the converter's unwrap sites, through `wrapperValueMember`. A named array's pointer receiver (or deref-aliased
  pointer parameter) that is indexed, ranged or sliced emits `v.Value‿[i]`, `range(v.Value‿)` and `v.Value‿[..2]`.

A `Value` type whose package also declares a method named `Value` keeps its name too: the method stands in its
receiver's holder, so the type is declared `Value` and takes `Value‿` like any other. The generator reads the
declared C# name, and the converter's rule (`wrapperValueMember`) asks `nameCollisions` for a renamed `Value`, which
no remaining rename produces.
<!-- Until 2026-11-11 such a type was collision-renamed to `ΔValue`, no longer clashed, and kept the plain property. -->

A defined type over a STRUCT takes the same door when the struct has a field named `Value`. Its wrapper forwards
each of the struct's fields under its Go name, as ref properties, and in Go `gt.Value` is that field, so the field
keeps the name and the underlying accessor reads `Value‿`. gorm's `clause` package is the shape: `type Gt Eq`, `Eq`
holding `Column` and `Value`, was CS0102. No reader names a struct wrapper's accessor: the template reads its
underlying through `m_value`, every `WrapperValueMember` reader above serves a non-struct wrapper, and golib reaches
a wrapper's underlying through its `m_value` field. A wrapper over a struct with no `Value` field keeps `Value`.
Guarded by the `StructWrapperValueField` behavioral test (three wrappers, two levels deep, read and written through
value and pointer receivers, conversions both ways, `%+v`, reflect and a map key, against Go) and GenTests
`StructWrapperValueFieldTests` (the emission, a compiling consumer, and the no-`Value` control).
<!-- 2026-12-05 (G), claude/g-struct-wrapper-value-name: red at b087c7ef4d, CS0102 x3 in the behavioral row. -->

Out of scope, and measured: a named POINTER type named `Value` (its `Value` is the ref accessor every dereference
emits), and the interface-member names the wrappers also declare. `type Wrap []int` (ISliceWrap's static `Wrap`) and
`type Length []byte` still fail CS0542. The slice wrapper declares 19 member names, the map 14 and the channel 15.
Map and channel wrappers already move an interface member to its explicit implementation when the Go type's own name
or a Go method claims it; the slice and array wrappers do not yet. That is the explicit-interface fix, after
1.26.10.3.

The private members of an array wrapper have the same mark, `view‿` and `materialize‿`, so that a Go type may have
these names. The field `m_value` of every wrapper keeps its name, and a Go name `m_value` becomes `Δm_value`. Guarded by the
`TypeNamedAsWrapperMember` behavioral test.

Guarded by the `NamedValueTypeClash` behavioral test (a byte-slice root, and numeric, array and map sub-packages),
output-compared against `go run`, and by GenTests `NamedWrapperValueMemberTests`. In that test each wrapper class
named `Value` compiles, and its generated text equals a control's with only the property renamed.

## A parameter that shadows an imported package is renamed at its declaration too
A function parameter whose name equals an imported package the function references — crypto/rsa's `func emsaPSSEncode(…, hash hash.Hash)`, where `hash` shadows the `hash` package named in the signature type `hash.Hash` — is shadow-renamed by the variable analysis (`hash` → `hashΔ1`) so it does not bind the `using hash = hash_package;` alias. Every **usage** renders the renamed name (convIdent reads `v.varNames`), and the parameter **declaration** resolves through the same `v.varNames` map, so it matches the usages; emitted from the raw `param.Name()`, the signature would keep `hash.Hash hash` while its uses are `hashΔ1` — CS0103 at every use:<!-- at the fix: 40 sites in crypto/rsa, 27 in testing/quick's rand. -->

```go
func emsaPSSEncode(mHash []byte, emBits int, salt []byte, hash hash.Hash) { … hash.Size() … }
```
<!-- illustration: not converter output -->
```csharp
internal static (…) emsaPSSEncode(slice<byte> mHash, nint emBits, slice<byte> salt, hash.Hash hashΔ1) { … hashΔ1.Size() … }
```

A non-shadowed parameter maps to its own raw name (no churn). (Guarded by the `PackageShadowParam` behavioral test.)

A shadow-renamed **pointer** parameter completes the same rule on two more paths. A `*T` parameter is deref-aliased as `ref var <value> = ref Ꮡ<raw>.DerefOrNull()`, so its box companion `Ꮡ<raw>` always keeps the **raw** Go name even when the value alias is shadow-renamed — `func decrypt(rand io.Reader, …)` where `rand` shadows the `math/rand`-style alias becomes `ref var randΔ1 = ref Ꮡrand.DerefOrNull()`. **(A)** An address-of or by-pointer pass of that parameter must therefore use the raw box name `Ꮡrand`, not `Ꮡ`+value-alias `ᏑrandΔ1` (which is not in scope, CS0103) — `boxBaseName` returns the raw name for a pointer *parameter* specifically (unlike an escaping shadow-renamed *local*, whose box *is* the shadow form `ᏑiΔ1`). **(B)** When a function has **both** a pointer parameter and a shadow-renamed value parameter, its signature is rebuilt through a separate `updatedSignature` path (not the `generateParametersSignature` path above), which resolves value-param names through `v.varNames` too, so `EncryptOAEP(hash.Hash hash, …)` matches its `hashΔ1` uses.<!-- at the fix: together these cleared 50 errors (crypto/rsa 23 + testing/quick 27). --> (Guarded by the `PackageShadowPointerParam` behavioral test.)

**(C)** Giving such a parameter another pointer stores it in the box and points the value alias at it, and that alias is the renamed
one too: graphql-go's `if source == nil { source = node.GetLoc().Source }`, with a parameter `source *source.Source`, is
`Ꮡsource = node.GetLoc().Source; sourceΔ1 = ref Ꮡsource.DerefOrNull();`. (Guarded by `PackageShadowPointerParam`'s `repoint`, and by
`RepointedParamNamedAsPackage`, with `:=`, a tuple, a `for` clause and a `select`.)

A variadic parameter arrives under a name of its own (`chunksʗp`), so it is the local made from it that takes the renamed one:
prometheus's `func (w *Writer) AddSeries(…, chunks ...chunks.Meta)` opens with `var chunksΔ1 = chunksʗp.slice();`. (Guarded by
`VariadicPackageName`, values vs Go.)

## A declaration shadowing a BUILT-IN makes the call an ordinary call
Go permits shadowing a universe built-in at any scope, after which a call through that name is an
ordinary call to the declaration, **not** the built-in — math/big's own tests declare
`make := func(z *Int) *Int { … }` as a function-local and then call `make(test.z)`. Keyed on the identifier's
**name**, the converter's
built-in handling would emit such a call with built-in
semantics, so every built-in arm is gated on the identifier actually resolving to the universe
built-in (`identIsUniverseBuiltin` — go/types records a genuine built-in as a `*types.Builtin`
object; anything else is a shadowing declaration), and a shadowed call falls through to the ordinary
call path:

```go
make := func(n int) int { return n * 2 }
fmt.Println(make(21))
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
nint make(nint n) => n * 2;
fmt.Println(make(21));            // was: fmt.Println(new nint()) — the argument dropped entirely
```

Seven built-ins had a name-keyed emission arm and so were affected: `make` (→ `new nint()`), `new`
(→ `@new<nint>()` — both drop the argument, CS1503/CS1929), `panic` (→ the *statement* `throw
panic(x)` in expression position, CS8115), `print`/`println` (a spurious variadic `interface{}`
cast), and `len`/`cap` **when the argument is a pointer-to-named-array** (a spurious `.Value` deref
from the auto-deref arm). `close`, `min`/`max` and `recover` already carried the `*types.Builtin`
check; `append`'s arm self-bails on a non-slice argument; the remaining built-ins (`copy`, `delete`,
`clear`, `complex`, `real`, `imag`) have no dedicated arm and already fell through. Two *analysis*
paths shared the hole and were closed the same way: `isTerminatingStmt` treated a shadowed
`panic(…)` as terminating (mis-deciding a switch case's `break`), and the capture-mode scan treated
a shadowed `recover(…)` as forcing the function's defer frame.

Note this is the **opposite** direction from a method named like a built-in (see
[Type-vs-Method Name Collisions](#type-vs-method-name-collisions)): there the call genuinely *is* the
built-in and the method shadows the C# `using static go.builtin` inside its own holder, so a call there
is emitted **qualified** as `builtin.<name>(…)`. Here the call is not a built-in at all. (Guarded by the `BuiltinShadowLocal` behavioral test.)

## A local named like a type parameter is renamed

Go lets a nested block, a func literal or a type switch declare a local that reuses a type parameter's name; the
local shadows the type parameter there. A C# local may not share a name with a type parameter of its method, so the
local takes the `Δ` rename (`TΔ1`) and the type parameter keeps its name. Every declaration form takes it: a block
local or constant, a range key or value, a loop variable, a comma-ok, a func literal's parameter or named result, a
boxed local, and a type switch binding, in every arm that declares it.

Go:
```go
func Kind[T any](x any, v T) string {
	switch T := x.(type) {
	case int:
		return fmt.Sprint("int ", T+1)
	case string, bool:
		return fmt.Sprint("string or bool ", T)
	case nil:
		return "nil"
	default:
		return fmt.Sprint("other ", T, v)
	}
}
```
C# emitted today:
<!-- source: src/tests/Behavioral/TypeParamLocalShadow/main.cs.target:59-78 -->
```csharp
public static @string Kind<T>(any x, T v) {
    v = v.ΔCopy();

    switch (x.type()) {
    case nint TΔ1: {
        return fmt.Sprint("int ", TΔ1 + 1);
    }
    case @string _:
    case bool _: {
        var TΔ1 = x;
        return fmt.Sprint("string or bool ", TΔ1);
    }
    case null: {
        return "nil";
    }
    default: {
        var TΔ1 = x;
        return fmt.Sprint("other ", TΔ1, (v).OrTypedNilOf());
    }}
}
```
<!-- 2026-12-01, P6 seat claude/p6-typeparam-local-rename; the type switch binding from P3's review 080527Z. Code:
     src/go2cs/variableAnalysisOperations.go (typeParamNames, used by declareVar, the block-const arm and the type
     switch guard). -->

Guarded by: `TypeParamLocalShadow` (a block local, a receiver's parameter, a const, a func literal's local, a type
switch binding in a single-type arm, a multi-type arm and default, a range key and value, a loop variable, a comma-ok,
a func literal's parameter and named result, and a boxed local; stdout compared against `go run`).

## A declaration named `heap` qualifies the boxing intrinsic

Every collision above is between two things the *Go source* names. This one the converter **invents**:
`heap` is not a Go built-in, it is go2cs's own boxing helper (`golib`'s
`heap(value, out var Ꮡname)` / `heap<T>(out var Ꮡname)`, in scope in every converted file through
`using static go.builtin`), so a Go program may legally name anything `heap` with nothing in its source
hinting at a conflict.

The failure is the same CS0149 a shadowed built-in produces — a C# local or parameter wins simple-name
lookup outright over a `using static` member — but it lands at a line the Go source did not write: the
boxing prologue the converter emits for an address-taken local. It therefore reads as an emitter defect
at the box site rather than as a name collision. `internal/trace`'s
`func heapDebugString(heap []*batchCursor) string`, whose `strings.Builder` local needs a box, was the
whole of that package's 92-verdict build wall:

<!-- illustration: not converter output -->
```csharp
ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);   // CS0149: Method name expected
```

The remedy is the **opposite** of the shadow-renames elsewhere in this section: `heap` is the name the
Go program chose and nothing about it is ambiguous in Go, so the identifier is preserved and the
INTRINSIC is qualified instead — `builtin.heap(…)` — and only where a `heap` declaration is actually in
scope, so the corpus stays byte-identical everywhere else. `heap` is one case of a general rule now
(`golibCall.go`): the Go builtins golib supplies (`len`, `append`, `make`, `copy`, `panic`, `recover`)
and `heap`, `quo` and `rem` keep the bare spelling and are qualified by one predicate,
`golibNameShadowed`, wherever a Go declaration of the name would bind first; it answers per function
declaration (every object the declaration defines, nested function literals and type-switch
bindings included) or per package-level function literal, plus the package scope and any name a
dot-import or the internal test class brings in through a second `using static`. The plumbing
intrinsics no Go program writes (`tmpstring`, `nonnil`, `trySelect`, `ConvertToType`, …) are spelled
`builtin.<name>` at every emission site instead, so no declaration can capture them; a package func
named `tmpstring` used to run in place of golib's (guarded by `GolibIntrinsicShadow`, and by a scan in
`golibCall_test.go` that fails on any of those names written bare in the converter or in `go2cs-gen`).

**What does and does not shadow is decided by C#'s invocable-member rule, and every boundary below was
measured rather than reasoned into place.** A simple name used as the target of an invocation ignores
type members that are not invocable, so only a genuine method group — or a nearer *local* declaration
space — can displace the `using static` import:

* **A local or parameter named `heap` DOES shadow.** Both argument-carrying shapes collide: an
  address-taken struct local, and an address-taken value parameter itself named `heap` (which adds
  `CS0841: cannot use local variable 'heap' before it is declared`). The invocable-member filter
  applies to type members, not to the local declaration space.
* **A type-argument-carrying call is immune.** `heap<nint>(out var Ꮡx)` is a generic invocation, and a
  simple name followed by a type-argument list considers only generic methods — a local is never a
  candidate. This is why the reserved-name census clears the case, and why a guard built on a *scalar*
  local (which takes exactly this form) proves nothing.
* **A package-level TYPE named `heap` does NOT shadow**, because it emits no invocable member:
  `GlobalCapturedInClosure` declares `type heap` at package level and compiles without the qualifier.
  The package-scope check therefore takes a func, a variable or a constant and never a type. A variable
  is kept because a func-typed one is an invocable delegate field and because `quo` and `rem` are also
  written in value forms (`MinIntDivideShadow` declares a variable `rem`); for a variable of another
  type the qualifier is redundant but harmless. The package-func case is reproduced in
  `golibCall_test.go`'s integration table.
* **An import ALIAS named `heap` does NOT shadow.** `import "container/heap"` renders as
  `using heap = go.container.heap_package;`, and a using-alias does not displace a `using static`
  method group in an invocation — proven by `container/heap`'s own validated `example_pq_test.cs`, which
  carries the alias and two heap-box emissions and compiles. `*types.PkgName` is excluded for that
  reason.

(Guarded from both directions: `BuiltinShadowLocal` carries the two colliding shapes plus a
non-shadowing function that must keep the bare `heap<arr>(…)`; `GlobalCapturedInClosure` carries the
package-level-type control that must keep the bare `heap(new heap(), …)`.)

## A local that shadows a PACKAGE name is not a package qualifier

Go lets a variable, parameter or receiver take the name of an imported package; from its declaration
onward the identifier denotes the variable, and the package is simply unreachable in that scope. The
standard library's own test code does this freely — `format_test.go` has both
`func checkTime(time Time, …)` and `time := Unix(0, 1233810057012345600)` inside `TestFormat`.

Passing every emission out of `convSelectorExpr` through `getAliasedTypeName`, the
QUALIFIED-NAME resolver, would be wrong. That function reads its argument as `<package>.<member>` and rewrites either
half — a collision-renamed foreign member (`time.Second` → `time.ΔSecond`), a Δ-shadowed import
qualifier (`color.RGBA` → `Δcolor.RGBA`), or a type alias (`color.RGBA` → `colorꓸRGBA`). Applied to a
rendered *expression*, it fires on any base that merely **shares a name** with an imported package, so
one function would produce three different wrong answers depending only on which rewrite matched the member.
The example is time's test code from before 2026-11-11, when `Month` and `Hour` were renamed because `Time`
methods shared their names; today only the import-alias and type-alias rewrites can fire there, and the gate is
the same:

```go
func checkTime(time Time, test *ParseTest, t *testing.T) {
    if time.Year() != 2010 { … }      // Year is not renamed
    if time.Month() != February { … } // Month is a renamed TYPE
    if time.Hour() != 21 { … }        // Hour is a renamed CONST
```

<!-- illustration: not converter output -->
```csharp
Δtime.Year()      // the import alias — the variable vanished
timeꓸMonth()      // the type alias — a type used as a method
time.ΔHour()      // the const rename applied to the METHOD name
```

The resolver is therefore gated on the selector's base actually **denoting a package**, asked through
`go/types` (`selectorBasePackageObj`, consulted by `aliasResolvedSelector`), so a shadowing binding is
excluded by construction rather than by name. A non-package base could never resolve through the alias
maps anyway — they are keyed `<package>.<member>` — so the gate states the property once instead of
per emission site.<!-- at the fix: cleared 33 errors across five codes (CS7036, CS1061, CS1955, CS8130, CS1501) in
time's converted test suite alone. --> (Guarded by the `PackageNameShadowing` behavioral test, whose
`describe(time time.Time)` calls all three member kinds on the shadowing parameter.)

## A collision-renamed member keeps the file's RENAMED qualifier

Since 2026-11-11 no constant or variable is renamed because a method shares its name: methods stand in their
receiver's holder. `time` now declares `Second`, `Nanosecond`, `UTC` and `Local` under their Go names, and the
examples in this section and the next show the shapes from before that date. The rules still hold for a member that
a remaining package-level rename reaches (one that shares a name with a type named `any`, `rune`, `nint`, `nuint`,
`closed`, `union` or `record`).

A package that collision-renames an exported const or var publishes it with the `const:` marker, which
tells a consumer to keep the reference **qualified through the package** (`time.ΔSecond`) rather than
alias it to a type. That arm carried the qualifier through verbatim — the raw Go package name — while
the file's actual `using` may be Δ-renamed because a same-named child namespace is visible (see
*importAliasOperations.go*). Both halves have to move together:

```go
import (
    "time"
    _ "time/tzdata"   // puts the `go.time` CHILD NAMESPACE in the assembly
)
… time.Nanosecond …
```

<!-- illustration: not converter output -->
```csharp
using Δtime = time_package;   // `time` alone would bind the go.time namespace
…
time.ΔNanosecond              // WRONG — CS0234, `go.time` has no ΔNanosecond
Δtime.ΔNanosecond             // emitted
```

The qualifier is run through `importQualifier` when — and only when — it is a single segment, so an
already `_package`- or `global::`-qualified spelling is untouched.

## A DOT-imported collision-renamed member has no selector to carry the rename

`import . "time"` makes every exported member a bare identifier, which is what `time`'s external test
files use. A foreign **type** still resolves correctly in that form, because `foreignAliasedTypeName`
works from `go/types` rather than from the source spelling. A **const or var** needs the same: `Second`,
`Minute`, `Hour`, `Nanosecond`, `UTC` and `Local` — every one Δ-renamed in `time` until 2026-11-11 because a
`Time` method shared its name — would otherwise have emitted raw and bound nothing (CS0103).<!-- at the fix: CS0103 x176 across five files. -->
`convIdent` resolves such a reference through the same recorded `GoTypeAlias` entries the qualified
path uses (`dotImportedRenamedMember`), and emits the renamed member **bare**: a dot import renders as
`using static <pkg>_package`, which exposes it under exactly that name. Only `const:`-marked entries are
honored — a type entry resolves to a `pkgꓸName` global-using alias, which is the type layer's business.

An assignment through a dot import (`Count = 5`, where `Count` is a variable of the imported package) stores in that
package's variable. It is never a declaration, although the assigning package holds no name of its own for the variable.
The address of such a variable, of a field or of an array element in it, and the receiver of a method call on it, go
through the box that the imported package declares: `&Count` is `ᏑCount`, as `&lib.Count` is `lib.ᏑCount`. A variable of
a pointer or an interface type has no such box, so its address is the address of a copy in both forms
([Limitations](../Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)).
(Guarded by the `DotImportVariableAssign` behavioral test.)

## A module hosted under `go.` shadows the root namespace the way a `go/*` import does

A package's C# namespace is its import path, so a module whose first host label is `go` — `go.yaml.in/yaml/v3`,
`go.uber.org/zap`, `go.opentelemetry.io/otel` — lands under `go.go`, exactly as the standard library's `go/ast`
and `go/types` do. Any compilation that references one has a `go.go` member in namespace `go`, and C# binds the
leading `go` of a using target inner-to-outer, so inside any `go.*` namespace a bare root-qualified alias binds to
it and fails (CS0234). The converter already roots those targets with `global::` when a `go/*` package sits in
the import closure, and a `go.`-hosted module in the closure raises the same flag:

```go
import (
	"runtime"
	"runtime/debug"
	"unicode"
	"unicode/utf8"

	"go.shadowlib.in/lib"
)
```
<!-- source: src/tests/Behavioral/GoHostModuleShadow/consumer/consumer.cs:1-10 -->
```csharp
namespace go.GoHostModuleShadow;

using runtime = runtime_package;
using debug = global::go.runtime.debug_package;
using unicode = unicode_package;
using utf8 = global::go.unicode.utf8_package;
using lib = global::go.go.shadowlib.@in.lib_package;
using global::go.go.shadowlib.@in;
using global::go.runtime;
using global::go.unicode;
```

The qualification is per package and only where it is needed: a package whose transitive import closure holds no
`go/*` package and no `go.`-hosted module emits its aliases exactly as before. The host is not renamed instead,
because a module's namespace is its import path, and a package already converted under that path would keep it.
This is what kept testify (which imports `go.yaml.in/yaml/v3`), and through it logrus and cobra's `doc` package,
from compiling. (Guarded by the `GoHostModuleShadow` behavioral project, a consumer package that imports a
`go.`-hosted module beside `runtime/debug` and `unicode/utf8`: four CS0234 before the change.)

## A file that reaches Go names through `using static` binds .NET types by alias, never by namespace

Two emissions need a .NET namespace on demand: a frame kept for `runtime.Callers` or a goroutine's
creator is marked `[MethodImpl(MethodImplOptions.NoInlining)]` (`System.Runtime.CompilerServices`), and a
struct with a zero-size field is laid out at Go's offsets with `[StructLayout]` / `[FieldOffset]`
(`System.Runtime.InteropServices`). Where a file reaches Go names bare through a `using static`, the
namespace is **not** imported; the file gets one alias directive per type the emission names instead:

<!-- source: src/core/go/types/api_test.cs:19, 21-22 -->
```csharp
using static global::go.go.types_package;
…
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
```

The attribute text the reader sees does not change. A file with no `using static` keeps the plain
`using System.Runtime.CompilerServices;`.

**Why.** A `using static` member and a namespace-imported type sit at one level of C# name lookup, so a Go
name the namespace also declares is ambiguous (CS0229): go/types' `stdlib_test.go` reaches go/types'
`Unsafe` through its dot-import, and broke the day `TestStdlib` took the attribute. An alias directive
outranks both, so it can never collide with a Go name.

**Which files.** Two triggers. A file with its own Go dot-import. And every file compiled into a test
project whose production is a referenced assembly: that project seeds a `global using static` of the
production class (and of the white-box bridge) at compilation-unit level, OUTSIDE the file's
file-scoped namespace — where a namespace import inside the file would not collide with a Go name, it
would silently **win**, binding the .NET type. That case has no compile error to catch it, which is why
the trigger is the project, not the file.

**Guards.** `usingStaticNamespaceAlias_test.go` pins each trigger (a dot-import first and behind an
ordinary import, a white-box and a plain reference-model test project). The behavioral project
`UsingStaticNamespaceAlias` compiles and runs both alias sets beside bare `Unsafe`, `Closure` and
`Marshal`.

## A dot-imported package's type is qualified by its class when another import has the package's name

A Go file can dot-import one package and import a second package with the same NAME. crypto/mlkem's
external test dot-imports `crypto/mlkem` and imports `crypto/internal/fips140/mlkem`. The dot-import emits
`using static <class>;`, and the named import binds the name (`using mlkem = …fips140.mlkem_package;`, or
its Δ rename). A TYPE reference to the dot-imported package rendered through the package's name would turn
`*DecapsulationKey768` into `ж<Δmlkem.DecapsulationKey768>`, fips140's type, CS1503 at every
use. When the name is bound to a different target, the type is therefore named through the dot-import's own
class, rooted in `global::`:

<!-- source: src/tests/Behavioral/DotImportNameCollision/main.cs:4-5, 19, 27 -->
```csharp
using static DotImportNameCollision.a.keys_package;
using keys = DotImportNameCollision.b.keys_package;
…
ж<global::go.DotImportNameCollision.a.keys_package.Key> k = NewKey("dot");
…
var other = keys.NewKey(7);
```

Calls and other members of the dot-imported package keep the bare `using static` spelling. A package
imported both dot and named (`path_test.go`'s `. "path"` beside `"path"`) binds the name to the same
class and keeps the short form. The rule lives in `dotImportCollisionQualifier`
(`typeNameResolution.go`), which both the generic and the non-generic arm of `getAliasQualifiedTypeName`
consult.

**Census (go1.26.9 GOROOT/src, imports only):** a dot-import whose name another import also binds is rare, and
most such files import the same path both ways. The distinct pairs are
crypto/mlkem's test, `go/types/instantiate.go` (which names only the dot-imported constants, so its emission
does not move), and `cmd/compile/internal/types2`. Guarded by the behavioral project
`DotImportNameCollision`, which covers fields, locals, a slice element, a map value, a generic type
argument and a generic type.
<!-- census figures: 6497 files, 292 with a dot-import, 12 whose name another import also binds, 10 of those importing the same path both ways. -->

## A type reached only through another package is qualified by its class when an import has its package's name

A file can name a type of a package it never imports: the type arrives through another package's
declaration. A fork named like the standard package it builds on is the common case.
`k8s.io/apimachinery/third_party/forked/golang/reflect` is `package reflect` and declares
`type Equalities map[reflect.Type]reflect.Value` over the standard reflect; an importer writes
`reflect.Equalities{}`, and the emission spells the map's key and value types. With no import of its own the
standard package has no alias in that file, so its types render through the package NAME, and that name is
the fork's `using reflect = …;`: `map<reflect.Type, reflect.Value>`, CS0426. The supplied-using step leaves
the name alone because a real import already holds it. When an import of the file binds the package's name
to a different target, the type is therefore named through the package's own class, rooted in `global::`,
exactly as the dot-import rule above does:

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/main.cs:6, 15, 18 -->
```csharp
using reflect = TransitiveImportNameCollision.forked.reflect_package;
…
var e = new reflect.Equalities(new map<global::go.reflect_package.Type, global::go.reflect_package.Value>{});
…
var s = new atomic.Slots(new map<@string, ж<global::go.sync.atomic_package.Pointer<nint>>>{});
```

A file that imports the package, under any name or as a dot-import, takes its own spelling first, and a
name no import binds keeps the short form the supplied using answers. A DOT import is the exception to the
second half: it binds no name, yet the package it brings in has the name, so the supplied using would be one
name for two reached packages and visitFile supplies neither. A file that dot-imports a package of the same
name therefore takes the rooted form too. An alias such as `os.FileMode` renders its target (`fs.FileMode`)
and never reaches the rule.

Two packages of one name can both be reached this way, with no import of either: grpc's `balancer.ClientConn`
has methods that name types of `grpc/stats` and of `grpc/experimental/stats`, and a struct that embeds it
declares both methods again. One using cannot name both, so the first the file names a type of takes the
supplied using and the other is rooted. `package_info.cs` is one file for the whole package, so there a
forwarder is rooted too when another file of the package imports a different package by that name:

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/wrap/both.cs:8, 19, 23 -->
```csharp
using stats = go.TransitiveImportNameCollision.old.stats_package;
…
internal static stats.Handler Handler⁔(/*this*/ wrapped recvᴛ) => recvᴛ.Conn.Handler();
…
internal static global::go.TransitiveImportNameCollision.next.stats_package.Recorder Recorder⁔(/*this*/ wrapped recvᴛ) => recvᴛ.Conn.Recorder();
```

The rooted qualifier names the declaring package's class, so the member is spelled as that package declares
it: a name C# reserves or keeps as a keyword takes its sanitized spelling (`Equals` is `ΔEquals`, since
object.Equals is reserved), on a generic type as well (`GetType[int]` is `ΔGetType<nint>`). A rename the
declaring package makes for a collision of its own is not known here, because a file that does not import the
package loads none of its metadata.

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/main.cs:24 -->
```csharp
var q = new reflect.Eqs(new map<global::go.TransitiveImportNameCollision.inner.reflect_package.ΔEquals, nint>{[1] = 2});
```

<!-- source: src/tests/Behavioral/TransitiveImportNameCollision/dot.cs:11 -->
```csharp
var e = new Equalities(new map<global::go.reflect_package.Type, global::go.reflect_package.Value>{});
```

The rule lives in `transitiveImportCollisionQualifier` (`typeNameResolution.go`), consulted by both arms of
`getAliasQualifiedTypeName` after the dot-import one. Guarded by the behavioral project
`TransitiveImportNameCollision`: a plain named type and a generic one through same-named forks, the alias
control, a file that also imports the standard package under another name, a member C# reserves on a plain
and on a generic type, a file that dot-imports the fork, and package `wrap`, whose promoted methods name
types of two packages called `stats`. `claimSuppliedAlias` decides which package takes the supplied using, and
`qualifierNamesOtherPackage` (`ambiguousQualifiers.go`) decides for `package_info.cs`.

## A method calls a package function of its own name bare

Go resolves `Sort(x)` to the package function `Sort(data Interface)` even when `x`'s type has a method
named `Sort`. In C# that method's body is `Sort⁔`, a member of the package class beside the function, and the
Go-named method is the extension `Sort(this StringSlice x)`, a one-line forwarder in `StringSlice`'s method
holder in `package_info.cs`. In the body a bare `Sort` names only the package function, so the call binds it as
Go does. sort's own convenience methods are exactly this shape:

```go
func (x StringSlice) Sort() { Sort(x) }
```
<!-- source: src/core/sort/sort.cs:159 -->
```csharp
internal static void Sort⁔(/*this*/ StringSlice x) { Sort(x); }
```
<!-- source: src/core/sort/package_info.cs:147, 152 -->
```csharp
partial class sortᴛStringSlice {
…
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Sort(this StringSlice x) => sort_package.Sort⁔(x);
```

The body writes the call as Go does (`Sort(x)`; `Sort(w)` in the guard), with no qualifier and no cast. A call
from another package, `sort.Sort(sort.StringSlice(v))`, names the package class as Go names the package. Before
methods moved to their holders, every `.Sort()` on `IntSlice`, `Float64Slice` or `StringSlice` overflowed the
stack, which is how pflag's flag sorting, and cobra through it, failed. (Guarded by the `SortMethodSelfCapture`
behavioral project: the three methods, the bare qualified call, and a user package's own `Sort` function beside a
`words.Sort()` method. It overflowed on the first arm before the first fix.)
<!-- This section was "A function called inside a holder with a method of its name is written through the package alias" until the regen of 2026-11-21 (the ⁔ form). From 2026-11-11 the method's body stood in the holder, where a bare `Sort` named the holder's method group first and the call would have bound the method and called itself, so the converter wrote the function through the package's own alias: src/core/sort/sort.cs read `public static void Sort(this StringSlice x) { sort.Sort(x); }` at 0bf1e9dabf~1, and the guard read `main.Sort(w)` at 14a291591f~1. -->
<!-- Until 2026-11-11 the method and the function were members of the same package class, and a bare `StringSlice` argument made the extension the better overload (an exact match beats the boxing conversion to `Interface`). The converter then cast the first argument to the function's interface parameter type wherever the argument's type, or a named type in the function's package whose underlying type it is, declared a method of the same name taking one fewer parameter (`Sort((Interface)(x))`); an argument emitted through an interface adapter, and a simple-name call reached through `using static`, were left alone. The cast is no longer written (kind j of the method-holder scout record, three sites, all in sort). Read at master 4efe149858. -->

---

[← Multi-Assignment and Evaluation Order](multi-assignment.md) · [Index](README.md) · [Multi-Result Values and Comma-Ok Forms →](multi-result-and-comma-ok.md)
