# DESIGN: range-over-func as a direct call (the loop body becomes `seq`'s `yield`)

> **STATUS: OPEN (G), 2026-11-29. A design note with a sizing; no cut. P3 reads after .5 seats.**
> Asked by COORD 2026-11-29 from i9's JIT frames. Source read at master `ca3af91e62`; Go read at 1.26.11. The
> measurements are i9's (traces and the hand-lowered A/B kept by i9); nothing here is re-measured.
>
> **AMENDED 2026-11-30 (G, P3's records-seat NIT): implemented for the shapes P4 lowers.** Train 21 carries the cut:
> claude/p4-rangefunc-direct (the lowering, read at `7906bd9696`) and claude/p4-rangefunc-s3 (its stage 3: a `goto`
> or a labeled `break`/`continue` out of the body, at `76cd64318c`). It lowers `for k, v := range seq { body }` to
> `seq(func(k, v) bool { body })` on the syntax tree before the analyses, as section 2 designs, in
> `src/go2cs/rangeFuncLowering.go`. Section 1's foreach form is what master emitted before that cut. It stays the
> emission for every loop the pass keeps, and that is what remains open here: a `defer` in the body; a body that
> can park; a `recover()` in the body; a `return` with results in a function whose results are named in part by a
> blank, such as `(n int, _ error)`; and a range expression that is a function literal or whose type is a type
> parameter. The pass's `eligible` is the authority. Its binding checks, such as one for a `:=` key that is not a
> new name, are defensive: Go does not compile those shapes. Against section 4: a parking body is kept in EVERY
> build, not only a twinned one (the pass decides once, so one emission serves both); recover, results named in part
> and the literal or type-parameter range are kept beyond its two cases; and rule 4 holds as designed (the pass runs
> before the analyses, so a body that captures a `ref` receiver or `ref` local takes a Go closure's capture forms).
> The "OPEN ... no cut" line above is the text as written on 2026-11-29.

## 1. The finding

`for v := range seq { body }` converts to `foreach (var v in range(seq))`. golib's `YieldFunctionEnumerator` runs
`seq` on a second goroutine (a `Coro`) and hands every element across with two `SemaphoreSlim` switches between OS
threads. i9's frames on PerfAotIter under the JIT: `Coro.Switch` 87.5%, `SemaphoreSlim.WaitCore` 71.7%, plus one
`Coro.Start` per loop; 336x Go. i9's hand-lowered A/B, which calls `seq` on the ranging goroutine with the body as
its `yield` and `break` as `return false` (what Go's compiler does), ran 23,229 ms to 106 ms (about 219x; 1.8x Go)
with the same checksum. The enumerator's own remarks already name this lowering as what would close its residual
(a second goroutine identity, and `NumGoroutine` one higher while a loop is live).

## 2. Go's own lowering is the specification

`cmd/compile/internal/rangefunc/rewrite.go` (1,534 lines) rewrites every range-over-func loop before SSA, and its
header comment is the specification this note follows. Its test, `rangefunc_test.go` (2,206 lines), is the oracle:
it exercises every control-flow exit and every runtime check below, and it is what the seat ports as behavioral rows.

The emitted shape, for `for k, v := range seq { body }` inside `func f() (R, error)`:

```csharp
var ᴛrf = new RangeFuncState();                 // golib: Go's #state, one per loop
seq((k, v) => {
    ᴛrf.Enter();                                // panics as Go does if yield is called after it said false
    /* body, lowered (section 3) */
    return true;                                // falls off the end: continue
});
ᴛrf.Exit();                                     // Go's post-call checks
/* the after-call dispatch (section 3): a pending return, labeled break or continue, or goto */
```

## 3. The body's exits, lowered (rewrite.go's table)

| Go in the body | Emitted in the yield lambda | After `seq` returns |
|:--|:--|:--|
| `continue` (this loop) | `return true;` | |
| `break` (this loop) | `ᴛrf.Break(); return false;` | nothing |
| `return x, y` from `f` | store into captured result locals, set the pending exit, `return false;` | `return (r0, r1);` |
| `break L` / `continue L` (an outer loop) | set the pending exit to L, `return false;` | `break L;` / `continue L;` as C# |
| `goto L` (out of the body) | set the pending exit to L, `return false;` | `goto L;` |
| a nested range-over-func | the same table, one level in; an exit that crosses both loops propagates out | |
| a panic in the body | propagates through `seq` (its defers run); `ᴛrf` records it | Go's "recovered a loop body panic and did not resume panicking" if `seq` swallows it |

Go's four run-time checks (runtime/panic.go:371-374, same text, raised as Go raises them): "continued iteration
after function for loop body returned false", "after loop body panic", "after whole loop exit", and "recovered a loop
body panic and did not resume panicking". `RangeFuncState` holds Go's states (ready, done, panic, exhausted) in a
class instance the lambda captures.

## 4. Where the direct form cannot hold, and the fallback

The Coro path stays, chosen per loop by the converter, in exactly these cases:

1. **A `defer` in the body.** Go registers it on `f`'s frame (`runtime.deferrangefunc`). The converted frame is a
   `GoFrame` local that GO2CS0016 forbids capturing. Fallback, unless a later seat gives the frame a capturable handle.
   Rare in practice; the census (section 6) counts it.
2. **A body that can park, in a twinned build.** Under M:N twins the yield would have to be async, and `seq` is a
   func value whose twin is not known statically. Plain builds (the default) take the direct form; a twinned
   enclosing function whose body can park keeps the Coro path, which already parks with Go's accounting.
3. Nothing else, provided rule 4 holds.
4. **C# capture rules are met by modelling the body as a Go func literal in every analysis.** A lambda cannot capture
   a `ref` parameter, a `ref` local or a span. The converter already handles exactly this for Go func literals: a
   receiver captured by a closure takes the box form (`ж<T> Ꮡb`, not `ref T b`), and a `ref var x = ref Ꮡx.val`
   alias is re-derived inside the closure. So the lowering marks the body as a func literal for escape analysis,
   ref lowering (`refLoweringAnalysisOperations.go`), heap boxing and the goroutine-stack analysis. Consequence,
   stated: a pointer-receiver method whose range body uses the receiver moves from the `ref` form to the box form.
   That is a measured cost elsewhere (the ref form exists for speed), so the seat's A/B includes a method of that shape.

## 5. Readability (the owner's call)

The emission stops looking like a `for` loop. Go's own compiler makes the same trade, and the loop keeps its order
and its comments. The alternative, a golib helper that keeps a foreach-like spelling, still needs the lambda. The
owner rules if readability outweighs the 200x; G recommends the direct form, with the Go loop quoted in a comment
above the call.

## 6. Sizing

- **Census first** (an hour): every range-over-func loop in the stdlib corpus and typescript-go-cs, classified by
  section 4 (defer in body; can park; captures a `ref` receiver or `ref` local). The emitted corpus has at least 87
  named-seq sites (`range<…>(….Invoke)`); unnamed func-typed seqs add to that. The census predicts the footprint.
- **The seat: large, converter-owned (one lane, about 3-5 days).**
  - The `visitRangeStmt` arm and a body context that re-targets `break`, `continue`, `return`, labels and `goto`.
  - The func-literal modelling in the analyses.
  - golib's `RangeFuncState` (small, tier 2).
  - Behavioral rows ported from `rangefunc_test.go`, red first against today's Coro path where the
    semantics already agree (they guard the change), and against Go everywhere.
  - CNR, goldens re-baselined, and typescript-go-cs reconverted and run.
- **Not .5-sized.** It changes the emission of every range-over-func site in the corpus, adds a semantics surface
  (the exits and four checks) and touches the analyses, on the eve of a freeze. G recommends .6, census in .5.
- **No .5 stopgap is offered.** A cheaper handoff inside `Coro` might buy a small factor, but it is unmeasured, and
  the 200x is in not switching at all.

## 7. Gates

AOT and JIT: PerfAotIter (i9's) and every Perf row. Correctness: the ported `rangefunc_test.go` rows against
`go run`, the existing YieldFunction behavioral rows, `internal/synctest`'s TestIteratorPush (the goroutine-identity
residual closes), and `iter`'s and `maps`'/`slices`' validated rows.
