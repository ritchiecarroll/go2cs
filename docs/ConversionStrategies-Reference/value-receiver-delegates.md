# Delegates to Value Receiver Instances
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#delegates-to-value-receiver-instances)

**A Go METHOD EXPRESSION** — `(*timers).run`, the *unbound* method as a func value whose first parameter is the receiver (runtime `time.go`'s `abi.FuncPCABIInternal((*timers).run)`) — selects a method off a **type**. Emitting the selector naively would render the type in value position (`(ж<timers>).run` — CS0119 + CS1503). Go types the expression as the func signature with the receiver prepended, so the converter renders that signature as the concrete delegate type and casts the method's static form to it; Go 1.26's `func (ts *timers) run(now int64, bubble *synctestBubble) int64` gives `(Func<ж<timers>, int64, ж<synctestBubble>, int64>)(run)` (`src/core/runtime/time.cs`). For a `this ref` method the `RecvGenerator`'s ж-overload matches the delegate exactly; a value-receiver method expression (`counter.get`) casts to its value-typed delegate (`(Func<counter, nint>)(get)`); a direct-ж method's primary form matches directly. (Guarded by the `MethodExpression` behavioral test — pointer- and value-receiver method expressions assigned, passed inline, and *invoked*, with mutations accumulating through the receiver box, values vs Go.)

A method expression on a type **written in place** declares the type's lift first, then takes the form a named type
takes: `interface{ twice() int }.twice` is `((Func<interfaces_type, nint>)((p0) => builtin.wrapperRecv(p0).twice()))`.
A method of an embed goes through a lambda too, `struct{ num }.twice` as `((Func<structs_type, nint>)((p0) =>
p0.twice()))`. (Guarded by `MethodExprInPlaceType`: interfaces, also over a type parameter, structs with an embed of this
package or another, and pointers to them.)

A **value method taken off the pointer type**, `(*T).M`, goes through a lambda that reads the value the pointer holds,
`panicwrapRecv(p0, …).Value`, so a nil pointer raises Go's `value method main.T.M called using nil *T pointer`. Where T
is a func type the pointer may hold a nil func, and Go calls the method on it, so the lambda reads the slot with no nil
check, as `*p` does: `(*Counter).Or` is `(p0, p1) => main_package.Or(builtin.panicwrapRecv(p0, "…").ValueSlot, p1)`.
(Guarded by `FuncTypePointerMethod`.)

A method expression on a **FOREIGN type** — `(*http.Request).Write` (net/http/httputil persist.go), or `(*Reader).ReadBytes` in an EXTERNAL test (`package bufio_test`) that dot-imports `bufio` — must additionally **qualify** the method's static form: the `this ref`/extension static (and its `RecvGenerator` ж-overload) lives in the *defining* package's class, so the bare name is CS0103 (a `using static` imports an extension method only for `recv.M()` invocation, never as a bare method group — so `(Func<…>)(ReadBytes)` cannot bind it; a same-named local method would instead mis-bind, CS0123). The qualifier is derived from the method's OWN package via `go/types` (`importQualifier(obj.Pkg().Name())`, with the file's import-alias override) — identical to how `getAliasQualifiedTypeName` qualifies the receiver type inside the delegate (`bufio.Reader`) — rather than by peeling the Go source spelling: a **dot-imported** type is a BARE ident (`Reader`), not a `pkg.T` selector, so a source-peel would silently drop the qualifier and emit the bare name. The result is `(Func<ж<http.Request>, io.Writer, error>)(http.Write)` / `(Func<ж<bufio.Reader>, byte, (slice<byte>, error)>)(bufio.ReadBytes)`. A same-package method expression names its holder (`mainᴛwords.Len`), or the package class for a method of package `main` that stays there (`main_package.Size`). (Guarded by the `CrossPkgUser` extension — pointer-receiver `(*CrossPkgLib.Sensor).Calibrate` (write observed through the original receiver) plus value-receiver `Sensor.Hot` / `Celsius.Add` foreign method expressions, each invoked through its func value, output-compared vs Go — and by the `MethodExprDotImport` behavioral test, which dot-imports a sibling package and uses `(*Reader).Read` / `(*Reader).Peek` as func values; with the bare name it fails with `(Read)`/`(Peek)` — CS0103 — the shape of bufio's `TestUnreadByteOthers`.)

The **bound method value** — `d.compute = metricReader(read).compute` (runtime `metrics.go`), `types.MethodVal` used as a *value* — forwards through a lambda that carries the **method's own parameters**, explicitly typed, over the receiver evaluated once into a statement-level temp: `var recvʗ1 = (read is {} fnᴛ2 ? new metricReader(fnᴛ2) : null);` then `d.compute = (ж<statAggregate> p1, ж<metricValue> p2) => recvʗ1.compute(p1, p2);` (src/core/runtime/metrics.cs; `read` is a parameter, so the receiver takes the nil-safe delegate copy described below). A fixed arity-zero lambda (`() => x.m()`) would mismatch any non-nullary target delegate (CS1593). The receiver is evaluated when the method value is created, as Go binds it (see *The receiver EXPRESSION is evaluated exactly once* below).<!-- An earlier form evaluated the receiver expression inside the lambda, per call: `(ж<statAggregate> p1, ж<metricValue> p2) => ((metricReader)read).compute(p1, p2)`. --> (Guarded by the `MethodExpression` extension — a bound `c.add` invoked repeatedly, mutations accumulating through the bound receiver, values vs Go.)

An **INTERFACE-receiver** method value in assignment context is exempt from that lambda: an interface method is a genuine C# instance method, so a plain method **group** over the evaluated receiver expression both compiles and matches Go's bind-once semantics exactly — `f = conf.Sizes.Alignof` (go/types sizes.go, `conf` the `ref` receiver) emits `f = conf.Sizes.Alignof;`, evaluating `conf.Sizes` once at delegate creation. A synthesized lambda there would be doubly wrong: it would re-evaluate the receiver per call *and* capture `conf` — capturing a `ref` receiver is CS1628. This mirrors the value-context rule below, which leaves interface receivers on the plain emission.<!-- the whole-stdlib footprint of the change (go/types sizes.cs ×6, database/sql convert.cs, debug/buildinfo, net/http h2_bundle) was every hunk a lambda collapsing to its method group --> (Guarded by the `IfaceFieldMethodValueBind` behavioral test — a method value on an interface field of a pointer receiver with the field REBOUND after the value is taken, proving bind-once, output-compared vs Go.)

A **POINTER-receiver method value in a value context** — passed as a call argument rather than assigned: `s.nonDefaultOnce.Do(s.register)`, `registerMetric(…, s.nonDefault.Load)` (internal/godebug) — cannot use the bare selector: the `this ref` emission is an extension method whose first parameter is a **value type**, and C# cannot create a delegate from that (CS1113/CS1061). Go binds the receiver **address** once at method-value creation (`s.register` ≡ `(&s).register`), so the converter emits exactly that binding as a **box-bound method group** over the `RecvGenerator`'s ж-overload (class-typed, delegate-legal): `Ꮡs.register` for the receiver itself, `s.setting.of(setting.ᏑnonDefault).Load` for a receiver field chain (the `&x.field` machinery renders the real field box). Like the once-evaluated lambda above, this form matches Go's bind-once semantics exactly. A method whose body contains such a method value on its own receiver (or a value-field chain of it) is promoted to **direct-ж** by the capture-mode pre-pass (`bodyHasPointerMethodValueOnReceiver`) so the receiver box `Ꮡrecv` exists in scope. (Guarded by the `ReceiverFieldMethodCall` extension — method values on the receiver, on a receiver value field, and on a boxed local's field, passed as func values and invoked with mutations landing on the real storage, values vs Go.)

The **VALUE-receiver** analog captures rather than binds. When a value-receiver method value roots at the enclosing method's receiver — crypto/tls's `c.hash.New` (`cipherSuiteTLS13`'s `hash` field is a `crypto.Hash`, and `New` a value-receiver method) — the emitted method is an extension over a **value** receiver, which likewise has no C# delegate (CS1113), so the converter synthesizes a wrapping lambda carrying the method's own parameters. But that lambda **captures the receiver**, and a non-direct-ж pointer-receiver method renders `this ref cipherSuiteTLS13 c`, whose `ref` alias cannot be captured by a C# closure (**CS1628** — "cannot use ref/in/out parameter inside a lambda"). So a method whose body contains such a method value is promoted to **direct-ж** by the capture-mode pre-pass (`bodyCapturesReceiverInValueMethodValue`, the value-receiver sibling of `bodyHasPointerMethodValueOnReceiver`), giving it a receiver box `Ꮡc` in place of the uncapturable `ref` alias. The lambda itself captures a once-evaluated temp of the receiver expression (see *The receiver EXPRESSION is evaluated exactly once* below): `var recvʗ1 = c.hash;` then `() => recvʗ1.New()` (crypto/tls `key_schedule.cs`).<!-- An earlier form referenced the box inside the lambda, per call: `() => Ꮡkdf.Value.hash.New()`; the go1.24 instance was crypto/internal/hpke's hkdfKDF, whose hash field was a crypto.Hash (`kdf.hash.New`). --> Two supporting pieces make the receiver render through its box inside the *synthesized* lambda (which has no `*ast.FuncLit` node): the capture-analysis walk marks the **field-chain root** receiver box-ref, not only a bare-ident receiver (`c.hash.New` roots at `c`, not a bare ident); and the value-receiver synthesis renders the receiver expression in a lambda-conversion context (`conversionInLambda`) so `convIdent` emits the box form. The temp is Go's copy, bound once at creation. In crypto/tls's `key_schedule.cs`, `nextTrafficSecret`, `trafficKey` and `finishedHash` each pass `c.hash.New` to `tls13.ExpandLabel` (and `finishedHash` to `hmac.New`), so each is emitted direct-ж (`this ж<cipherSuiteTLS13> Ꮡc`) and its call sites read `Ꮡsuite.trafficKey(…)`. (Guarded by the `ReceiverCapturedInClosure` extension — a pointer-receiver method capturing its receiver through a value-receiver method value on a value field-chain (`w.id.render`) and on the bare receiver (`w.tag`), alongside the pre-existing func-literal capture, all invoked and output-compared vs Go.)<!-- whole-stdlib reconvert diff at the change (go1.24): exactly crypto/internal/hpke + the two crypto/tls files changed, nothing else -->

The **go-statement sibling** of the receiver-capture family: a `go` statement calling a **value-returning** method through the enclosing method's pointer receiver — `go q.conn.HandshakeContext(ctx)` inside `func (q *QUICConn) Start` (crypto/tls quic.go, CS1628) — is FORCED into the synthesized-lambda emission because `goǃ` has only void `Action` overloads (the x/net/nettest CS0407 form): `goǃ(ᴛ1 => q.conn.HandshakeContext(ᴛ1), ctx)`. Its receiver chain references the receiver exactly like the method-value cases above, but neither closure predicate sees it — there is no `*ast.FuncLit` and no method-VALUE expression, only a go-call whose lowering *will* synthesize one. The capture-mode pre-pass therefore also promotes on `bodyHasGoStmtLambdaCapturingReceiver`, which mirrors `visitGoStmt`'s lambda-form decision (a nullary call synthesizes a lambda only for a value-returning or named-func-type callee; a call with arguments does so when the callee returns a value or the arity mismatches — variadic never matches) and fires when the CALLEE expression references the receiver (arguments render outside the lambda, as `goǃ` call arguments). With the method direct-ж, the go-stmt capture analysis' existing box-ref marking of the receiver (`varIsDerefdPointerParam`) takes effect and the receiver chain renders through the box. The chain is evaluated at go-statement time, as Go evaluates a method value's receiver, and reaches the lambda as its first argument: `goǃ((ᴛ0, ᴛ1) => ᴛ0.HandshakeContext(ᴛ1), Ꮡq.Value.conn, ctx)` (see [A deferred or spawned call evaluates an element or field receiver at the statement](defer-panic-recover.md#a-deferred-or-spawned-call-evaluates-an-element-or-field-receiver-at-the-statement)). The method-group emissions are excluded and unchanged — a void matching-arity callee (os/exec's `go c.watchCtx(resultc)`) binds the receiver chain at delegate-creation time, outside any lambda; a `defer` sibling needs no equivalent because any function-level defer already promotes via `bodyWrappedInDeferContext`.<!-- history, until 2026-10-26 (P2, seat #4 of the 1.26.10.2 plan): the lambda rendered the chain inside its body, `goǃ(ᴛ1 => Ꮡq.Value.conn.HandshakeContext(ᴛ1), ctx)`, and the paragraph recorded it as a KNOWN DIVERGENCE (a Phase-4 item): the synthesized lambda read the receiver chain (`Ꮡq.Value.conn`) at goroutine-run time, whereas Go evaluates the method-value receiver at go-statement time, so `go q.conn.M(x); q.conn = other` deterministically calls the OLD conn in Go but raced toward the NEW one here (arguments were statement-time in both). The same lazy-chain window existed for every synthesized go-lambda over a non-receiver chain (the CS0407 discard form). The faithful fix named then, hoisting the receiver-chain prefix into a statement-time value, is what landed; the direct-ж promotion was kept (it was chosen under the compile-first milestone, reusing the existing receiver-capture machinery). --> (Guarded by `GoStmtReceiverLambda` — `go e.tally.bump(delta)` (argument arm) and `go e.tally.report()` (nullary arm), both value-returning through a pointer field of the receiver, with the goroutine's writes read back through the original receiver chain, output-compared vs Go.)

The **method-group** go statement needs the receiver box too. A void, non-variadic pointer-receiver callee called at its own arity on the enclosing method's receiver — `go t.loop()`, `go t.loopArg(9)` inside `func (t *tracker)` (gopkg.in/yaml.v3's tests), or `go t.in.send()` over a value field — binds the box group (`goǃ(Ꮡt.loop)`, `goǃ(Ꮡt.of(tracker.Ꮡin).send)`), exactly as a pointer-receiver method value does, and binds it at go-statement time as Go does. Unless something promotes the method, the receiver is the `ref T` alias and the emission would bind the `this ref` extension (`goǃ(t.loop)`, CS1113/CS1503) or name a box never declared (CS0103). The capture-mode pre-pass therefore also promotes on `bodyHasGoStmtBoxMethodGroupOnReceiver`, the method-group complement of `bodyHasGoStmtLambdaCapturingReceiver`; os/exec's `Start` and the other standard-library sites of this shape are promoted by another trigger as well. (Guarded by `GoStmtReceiverBoxGroup` — the receiver arm, the argument arm and the value-field arm, with a deferred call and a pointer-parameter go statement as unchanged controls, output-compared vs Go.)

A conversion to a **named func type** — `metricReader(read)` where `type metricReader func() uint64` — targets a C# **delegate declaration** (`internal delegate uint64 metricReader();`). Distinct delegate types have no cast conversion (a `(metricReader)read` from `Func<ulong>` is CS0030); C# converts via **delegate creation**: `new metricReader(read)`, which accepts a compatible delegate or method group. The general conversion branch special-cases a named target whose underlying is a `*types.Signature`. Delegate creation is used where the operand cannot be nil: a function literal, a package-level function, a method value or a method expression (`Mapper(b.visit)` becomes `new Mapper(b.visit)`). Any other operand (a func-typed parameter or variable, which can be nil at run time) takes the nil-safe delegate copy `(x is {} fnᴛ1 ? new T(fnᴛ1) : null)`: `x` is evaluated once, a nil source converts to nil as in Go instead of throwing in the delegate constructor, and a non-nil source becomes a delegate over the same function. `T(nil)` emits `default(T)!`. With `type Mapper func(int) int`, `wrap` converts its parameter:

<!-- source: src/tests/Behavioral/DefinedFuncTypeCopy/main.go:37 -->
```go
func wrap(f func(int) int) Mapper { return Mapper(f) }
```

<!-- source: src/tests/Behavioral/DefinedFuncTypeCopy/main.cs.target:26 -->
```csharp
internal static Mapper wrap(Func<nint, nint> f) { return f is {} fnᴛ1 ? new Mapper(fnᴛ1) : null; }
```

Composed with the bound-value lambda this renders the full runtime `metrics.go` registration, where `read` is a parameter (guarded by the `MethodExpression` extension, a named-func-type conversion with a bound method invoked through a func field, values vs Go, and by the `DefinedFuncTypeCopy` behavioral test, every site with nil and non-nil values, vs Go):

<!-- source: src/core/runtime/metrics.cs:566-567 -->
```csharp
    var recvʗ1 = (read is {} fnᴛ2 ? new metricReader(fnᴛ2) : null);
    d.compute = [GoWrapper("metricReader.compute-fm")] (ж<statAggregate> p1, ж<metricValue> p2) => recvʗ1.compute(p1, p2);
```

A **GENERIC defined function type** — Go 1.23 `iter`'s `type Seq2[K, V any] func(yield func(K, V) bool)` — emits a **generic delegate**: `public delegate void Seq2<K, V>(Func<K, V, bool> yield);`. Two converter details make this work: the type parameters live on the NAMED type, not the `*ast.FuncType`'s signature, so the delegate declaration derives its generic definition from the TypeSpec's defined type (as the struct/array paths do — deriving from the signature would emit a non-generic `Seq2` whose `K`/`V` are undefined, CS0246/CS0308); and a **conversion to a generic instantiation** (`Seq2Like[string, int](fn)`) peels `IndexListExpr` (multi-parameter — the single-parameter `IndexExpr` already peeled) and resolves the *instantiated* target from the Fun expression's type (the TypeName resolves to the uninstantiated generic, against which convertibility fails), then routes through the same delegate-creation form: `new Seq2Like<@string, nint>((@string k, nint v) => …)`. The instantiated-target override is gated to uninstantiated-generic named targets so pointer conversions (`(*uint64)(p)`, whose Fun type is the full `*T` with the `*` re-applied separately) are untouched. (Guarded by the `GenericTypeInstantiation` extension — a generic defined func type declared, instantiated with two type arguments, and invoked both through a generic function and directly, values vs Go.)<!-- cleared the iter package's five wave-1 errors at the time -->

In Go a function is a value; a value-receiver method can be assigned to a variable, and the variable captures **its own copy** of the receiver value at the moment of assignment. This surprises many non-Go programmers:

```go
package main

import "fmt"

type data struct {
    name string
}

func (d data) printName() {
    fmt.Println("Name =", d.name)
}

func main() {
    d := data{name: "James"}
    f1 := d.printName
    f1()
    d.name = "Gretchen"
    f1()
}
```
This prints `Name = James` twice ([run it](https://play.golang.org/p/d-A5re1dfs8)) — `f1` bound a copy of `d`, so the later mutation is not observed. To preserve this semantic, the converter copies the receiver value into the delegate's capture rather than capturing the variable by reference, so the delegate executes against the snapshot taken at assignment time.

## A method value reassigned via `=` hoists its receiver capture
The receiver-snapshot decl above is emitted as a full statement (`var dʗ1 = d;`) before the lambda. In a `:=` **declaration** this hoists naturally, but a plain `=` **reassignment** to a pre-declared variable — database/sql's `checker = nvc.CheckNamedValue` — has already written the LHS and `=` operator by the time the snapshot is generated, so writing it inline would split the assignment into three token-broken pieces (CS1002). The converter routes the snapshot to the statement hoist buffer so it precedes the whole statement:

```go
var checker func(*driver.NamedValue) error
checker = nvc.CheckNamedValue   // reassign a method value
```
<!-- source: src/core/database/sql/convert.cs:182-183 -->
```csharp
var nvcʗ1 = nvc;
            checker = nvcʗ1.CheckNamedValue;
```

This matches the `:=`-define path (which hoists too) and also covers a reassignment inside a tagless `switch` case. (Guarded by the `MethodValueReassignCapture` behavioral test.) `CheckNamedValue` here is an *interface* method, so the assignment binds a plain method group over the hoisted snapshot (see the interface-receiver rule above); a concrete-receiver method value keeps the param-carrying lambda form, referencing the snapshot the same way.

## A POINTER-receiver method value binds the ADDRESS in assignment context too
Go's `sw.Closesocket`, where `Closesocket` has a `*Switch` receiver and `sw` is addressable, **is**
`(&sw).Closesocket` — the address is taken once, at method-value creation (the same spec rule the
heap-box arm above rests on). The VALUE-context arm — a method value passed as a call *argument* —
synthesizes that `&` and binds the method group over the box, and the **assignment**-context arm does the
same. Rendering the receiver expression plainly and forwarding through the param-carrying lambda would call
the `this ref` `ж<T>` extension with a struct **value** receiver: net's six socket-hook installs in
`main_windows_test.go` would be five CS1929 plus one CS1501, the latter because the value receiver makes a
*different*, differently-arity'd overload the compiler's best candidate:

```go
poll.CloseFunc = sw.Closesocket      // sw is a package-level socktest.Switch
listenFunc     = sw.Listen
```
<!-- illustration: not converter output -->
```csharp
poll.CloseFunc = Ꮡsw.Closesocket;    // not (syscallꓸHandle p1) => sw.Closesocket(p1)
listenFunc     = Ꮡsw.Listen;
```

The arm takes the value-context emission **wholesale** — a method GROUP over the box — rather than
only re-pointing the forwarding lambda's receiver, because two things would be wrong, not one:

- The **lambda** is unnecessary here. A pointer-receiver method value binds once and aliases, so the
  group is both simpler and strictly more faithful than the lambda's documented per-call receiver
  re-evaluation. (The lambda remains right for a *value* receiver, where C# cannot build a delegate
  over a value-type extension at all.)
- The receiver **snapshot** is the deeper error, and only a local receiver exposes it. The snapshot
  exists to preserve a value receiver's bind-a-COPY semantics, which a pointer receiver does not
  have — the escape analysis has already ruled the other way by heap-boxing the local (the rule
  *A pointer-receiver METHOD VALUE heap-boxes its receiver* above) — and it *renames* the receiver, so
  the synthesized `&` would produce `Ꮡcʗ1`, a box nothing declares (**CS0103**). `visitAssignStmt`
  skips the snapshot for this shape at both of its method-value sites
  (`methodValueBindsReceiverAddress`).

net's own sites never show the second half: `sw` is package-level, so no capture snapshot is taken.
A receiver expression that is *already* a pointer
keeps both its existing pointer-context rendering and its snapshot: Go copies the pointer there, which
is exactly what the snapshot models. (Guarded by `MethodValueReassignCapture`'s `counter.bump` arm — a
pointer-receiver method value assigned to a pre-declared func var, with the mutation read back through
the original local, output-compared vs Go.)

**Limitation: a package variable of ANOTHER package binds a copy.** A same-package variable whose method
value is taken is backed by a heap box (`public static ж<counter> ᏑC`), so `f := C.bump` emits
`var f = ᏑC.bump;` and the method's writes reach `C`. An imported package's variable has no box the
importer can name: `g := lib.V.Bump`, with `Bump` a pointer-receiver method of `lib.Counter`, emits
`var g = Ꮡ(lib.V).Bump;`, and `Ꮡ(value)` boxes a **copy** of `lib.V`, so `g()` does not change `lib.V`
where Go's `(&lib.V).Bump` does. The same holds when the method value is passed as an argument.

**The receiver written as `(*p)` is the same receiver.** Inside a pointer method, `f := (*p).Set` and `(*p).Keep(v)`, with a
`Keep` that stores its receiver, ask for the box of `p` as `p.Set` and `p.Keep(v)` do, so the enclosing method takes the box
form for them too (`receiverOperand` in `captureModeOperations.go`, which reads `p`, `(p)`, `(*p)` and `(&(*p))` alike):

<!-- source: src/tests/Behavioral/MethodValueDerefReceiver/main.cs.target:50-54, 68 -->
```csharp
internal static partial Action<nint> value(this ж<plain> Ꮡp, nint v) {
    var f = Ꮡp.nilcheck().Set;
    f(v);
    return f;
}
…
internal static void keep(this ж<plain> Ꮡp, nint v) { Ꮡp.nilcheck().Keep(v); }
```

Read for the bare `p` alone, the method took `this ref plain p`, and `p.nilcheck()` bound nothing on it (CS0411). (Guarded by
`MethodValueDerefReceiver`, output-compared against `go run`, and by `TestDerefReceiverTakesTheBoxForm`.)

## A VALUE-receiver method value snapshots its receiver in EVERY position
The receiver snapshot above exists because Go binds a value receiver by **copy at evaluation** — `x.M`
saves the receiver when the method value is created, not when the resulting func is called. The two
`visitAssignStmt` sites do that for assignment contexts, and every *other* position — a composite-literal
element, a call argument — reaches `convSelectorExpr`'s param-carrying lambda, which must not render
the receiver **live** and so re-read it per call. That would be observable, and it presents as three
unrelated-looking symptoms depending only on how the enclosing slot happens to render the variable:

```go
x := frame{Name: "a"}
parts := []func() string{ x.label, func() string { return x.Name } }
x.Name = "b"
fmt.Println(parts[0](), parts[1]())   // Go: a b
```
<!-- illustration: not converter output -->
```csharp
// a live receiver — read from the box at CALL time, printing "b b"
var parts = new Func<@string>[]{ () => Ꮡx.Value.label(), () => Ꮡx.Value.Name }.slice();

// emitted — the method value binds its own copy; the closure still sees the variable
var xʗ1 = x;
var parts = new Func<@string>[]{ [GoWrapper("frame.label-fm")] () => xʗ1.label(), () => Ꮡx.Value.Name }.slice();
```

The lambda of a method value also carries the name of Go's wrapper, `[GoWrapper("frame.label-fm")]`; the sketches on this
page leave it out where it says nothing about the receiver ([the names](#a-method-value-is-named-as-gos--fm-wrapper-a-method-expression-by-its-receiver-type)).

Spelling the same shape `[]any{…}` would render a live receiver as the bare ref-local alias instead
(`() => x.label()`), which a lambda cannot capture at all — **CS8175**, the loud member of the family
(a `runtime -tests` conversion has it). Both close with the one snapshot; a fix that
instead routes the receiver through the box closes the loud member by converting it into the silent
one.

Three properties make the snapshot correct rather than merely compiling:

- **It is per-EVALUATION, never shared.** Two method values over one variable in different statements
  bind different receivers (`p`, then `q` after a write), so each mints its own snapshot. Converging
  every capture of one variable onto a single name — the shape a persistent capture-name registry
  would impose — would print `p p`.
- **It diverges from a sibling closure over the same variable, deliberately.** In the example above the
  method value must report the pre-write receiver and the closure the post-write one, from one
  statement. The snapshot's initializer is therefore rendered *outside* lambda context while the
  wrapper body binds the snapshot name, which also bypasses `convIdent`'s box rewrite — renaming
  inside it yields `Ꮡxʗ1.Value`, a box nothing declares (**CS0103**).
- **It is gated on a statement-level sink existing.** The declaration goes to `v.hoistedDecls`, the
  same buffer `convFuncLit` drains into for a func literal "on the RHS or inside a composite-literal
  element of it", which is what gives a nested element a valid declaration position. Where no sink
  exists the lambda renders as before the snapshot rule: never apply a rename you cannot also declare.

The **assignment** position needed the same treatment for a different immediate reason. There the
snapshot is asked of the capture machinery, and it is delivered — until something heap-boxes the
variable, at which point `processPotentialCapture` returns early on `boxRefVars` ("must NOT be
snapshot-captured"). That early return is correct for a CLOSURE, which has to observe later writes
through the shared box, and wrong for a value-receiver method value, which must not:

```go
x := frame{Name: "a"}
f := func() string { return x.Name }   // heap-boxes x
m := x.label
x.Name = "b"
fmt.Println(m(), f())                  // Go: a b   —   without its own temp: b b
```

So that site mints its own temp too, gated on the variable actually *being* box-ref, so the ordinary
path keeps producing the one snapshot it produces correctly — two would be a second copy of a
single evaluation. It is gated on a value, non-interface receiver besides: a pointer receiver binds the
ADDRESS and must not be copied, and marking one for snapshot is what turns this fix into CS1003/CS1002
across production files. In the standard library and its tests no assignment-context method value binds a value receiver over a
variable that is address-taken or captured, the condition a box-ref receiver needs, so this arm fires
nowhere there and its emission is byte-identical.<!-- Re-measured 2026-11-16 at go1.26.11 (docs audit seat 5) with a go/types census over std with tests, -tags=purego,math_big_pure_go: assignment-context method values 93 (windows/amd64), 102 (linux/amd64), 104 (darwin/amd64), 102 (linux/arm64); 11 on each bind a value receiver over a value; 0 on each over an address-taken or closure-captured variable (a superset of box-ref). Positive control: a fixture with a captured `m = x.label` reads 1 and names that line, with a non-captured value-receiver site and a pointer-receiver site excluded. --><!-- measured at the time: 54 assignment-context sites, 8 box-ref, all 8 pointer-receiver
(database/sql, go/parser ×4, go/types ×2, net) --> Both silent members are reachable and neither is currently reached:
they close a
shape one refactor away, not an observed wrong answer.

## The receiver EXPRESSION is evaluated exactly once, for every kind and every shape
The rule above is about the receiver's *value*; this one is about the *expression*. Go saves the
receiver when the method value is created, so `f().M` calls `f` exactly once and `a.b.M` reads the path
exactly once. A wrapper lambda that defers that expression into its body re-does it on each invocation.
**Two independent mechanisms** do that, and the second is invisible if you only look for the
first:

- **M1 — the expression is deferred.** Re-executes calls and re-reads paths per invocation. It is
  **kind-independent**: red on a value receiver (`makeFrame().label`: Go calls it once, a deferred
  expression per invocation) *and* on a pointer receiver (`makePtr().bump`, likewise). The
  pointer case is reachable in exactly one shape — a call *returning a pointer*, since a value result
  is not addressable — which is why "pointer receivers emit method groups, so they already evaluate
  once" is true of every shape but that one, and false overall.
- **M2 — the root-ident snapshot aliases.** The capture machinery snapshots the root ident of the
  receiver expression, which is sufficient for a base with VALUE semantics (a struct, a slice header)
  and useless for one with REFERENCE semantics: copying a pointer or a map header still reads the same
  object. `p15.f.label` and `m13["k"].label` both re-read live state through the copy.

So a field chain is correct over a struct and broken over a pointer, with identical syntax — the
discriminator is the base's storage, not the shape.

The converter hoists the receiver into a statement-level temp and binds the temp. The temp is kind-correct
**by construction**: whatever the arm already rendered is exactly what Go saves — a value copy, the
bound `Ꮡ` address, or the interface value — so nothing derives the temp's content from the kind, which
is where a shape-first version would snapshot a value and bind *its* address. The initializer is
re-rendered in the ENCLOSING context, not reused from the caller: the caller's string is produced
in-lambda, so a captured base reads as the capture machinery's snapshot name, and that snapshot is
declared into the same hoist buffer *after* this temp — emitting `var recvʗ1 = h6ʗ1.f;` above
`var h6ʗ1 = h6;` would be **CS0841** on every captured base.

A bare ident receiver is left alone, which is not an exception: a local read has no side effect and
nothing to alias, and the ident paths already produce a once-evaluated temp of their own. Most sites
the hoist covers would be correct anyway, *by accident of value semantics*; the hoist makes them
correct by construction.

Restricted to a plain ident receiver of non-pointer type — the shape an emission-attached census of the
whole standard library found (in `bytes`, `strings`, `encoding/json`, `crypto/tls` and
`crypto/internal/hpke`, most with an ident receiver).<!-- measured at the time: 19 sites (bytes ×3, strings ×3,
encoding/json ×8, crypto/tls ×3, crypto/internal/hpke ×2), 12 with an ident receiver --> A pointer base auto-deref'd to
a value
receiver needs the *deref* snapshotted rather than the pointer, and takes the rule in the next section.
(Guarded by `MethodValueReceiverSnapshot`, which output-compares all five positions — typed element,
`any` element, cross-statement independence, call argument, and the box-ref assignment — against
`go run`.)

## A VALUE receiver reached through a POINTER expression hoists the POINTEE's copy
Go's implicit dereference: `h.p.label` with `p *frame` and a value-receiver `label` IS `(*h.p).label`,
so what the method value saves is **the pointee's copy**, taken at evaluation. Two consequences follow,
and they are separate questions — a later write *through* the pointer is not visible through the method
value, and *repointing* the pointer afterwards is not either.

The evaluate-once rule above renders the receiver as the enclosing context does, which for this shape is
the **box**, and binding a `ж<T>` where the emitted extension wants a `T` does not compile:

```go
h := holder{p: &frame{Name: "a"}}   // p is *frame; label has a VALUE receiver
fieldV := h.p.label
h.p.Name = "A"
fmt.Println(fieldV(), h.p.label())  // Go: a A
```
<!-- illustration: not converter output -->
```csharp
// the receiver expression rendered as the box, per call
var hʗ1 = h;
var fieldV = () => hʗ1.p.label();   // CS1929: ж<frame> offered to label(frame)

// emitted — the temp holds the DEREF, so it is the pointee's copy at evaluation
var recvʗ1 = ~h.p;
var fieldV = () => recvʗ1.label();
h.p.Value.Name = "A"u8;
```

`operator ~` returns `T` **by value**, so a value receiver's copy semantics come out of the dereference
itself rather than out of a rule about it: a mutation inside the method reaches the copy and never the
pointee, and the temp is pinned to the pointee that was there at evaluation. The check runs *before* the
bare-ident early return, because for a pointer ident the once-evaluated rendering already in hand is the
BOX — a different value from the pointee, so hoisting it is not the "second copy of one evaluation" that
return exists to prevent.

Two narrowings, each matching a rule the CALL path (`z.make(n)` through a pointer local, which binds the method's
generated box twin; [Implicit Pointer Dereferencing](implicit-dereferencing.md#implicit-pointer-dereferencing))
already proved: a deref-**aliased**
receiver expression — a pointer parameter, or the enclosing method's pointer receiver — already renders
as the value, so a second `~` would dereference a non-pointer (CS0023) and the temp takes the plain
rendering (`var recvʗ1 = p;`); and a **promoted** method reaches its receiver through the `.of(…)` hop
machinery, so it keeps its existing emission. Both the assignment arm and the value (call-argument) arm
take the hoist — the same defect stood in both, and fixing one of them is not the fix.

The shape is unreached in the converted standard library.<!-- Footprint, measured as two seeded whole-stdlib
emissions diffed against each other: zero in src/core — no changed file and no hunk, nothing unreadable (6004
files per side at the time), with both conversions exiting 0 and both emissions asserted to carry the run's own
mtimes. --> It is *not* unreached in the behavioral corpus: `ReceiverCapturedInClosure`'s
`viaBareMethodValue` is exactly it — a pointer RECEIVER ident under a value-receiver `tag` — and its
golden carries a once-evaluated `var recvʗ1 = w;` (not `call(() => Ꮡw.Value.tag())`). Its sibling
`viaFieldMethodValue` (`w.id.render`, a *value* field) is untouched, which is the narrowing working:
what matters is the type of the receiver EXPRESSION, not of the base it is reached through. No output
moves there — nothing writes between creation and call — so it is a correct-by-construction change with
no locally observable consumer, stated as such. (Guarded by `MethodValuePointeeCopy`, which
output-compares nine positions against `go run`: pointer field, repointed pointer, pointer local ident,
call argument, a call-shaped pointer receiver counted for evaluate-once, a method with parameters, the
value receiver's own mutation-does-not-reach-the-pointee direction, a pointer parameter, and a
pointer-typed slice element. Without the hoist, eight of the nine positions are `CS1929` — nine errors, the
call-argument position
carrying two sites — and the ninth, the pointer parameter, compiles and silently reports the pointee as it
stands at CALL time.)

## Inside a function literal, the receiver temp is rendered as the literal reads it
The temp of the two sections above is declared ahead of the statement, so its initializer belongs to the
statement's scope. At function level that scope is not a lambda, and the initializer is rendered outside
lambda context. Inside a function literal the statement is still inside a lambda, and the initializer must
read what the literal's own body reads: a pointer parameter through its box, never through the `ref var`
entry alias, which a lambda cannot capture, and a captured local through the literal's own snapshot.

```go
func viaParam(h *holder) func() int {
	return func() int {
		f := h.attrs.Kind // Kind has a pointer receiver
		return f()
	}
}
```
<!-- source: src/tests/Behavioral/MethodValueInClosure/main.cs.target:23-29 -->
```csharp
internal static Func<nint> viaParam(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("viaParam.func1")] () => {
        var recvʗ1 = h.Value.attrs;
        var f = [GoWrapper("(*node).Kind-fm")] () => recvʗ1.Kind();
        return f();
    };
}
```

The initializer used to be rendered with lambda context switched off wherever it was declared, which is
right at function level only. Inside a literal it read `var recvʗ1 = h.attrs;`, naming the entry alias
`ref var h = ref Ꮡh.DerefOrNull();`, and the package did not build (**CS8175**, "Cannot use ref local inside
an anonymous method"). The scope is now found from the conversion stack: the innermost function literal
being converted, or the function itself. The method-value wrapper's own frame and a go/defer pass-through
frame declare nothing there and are skipped, so the wrapper's capture snapshots, declared into the same
buffer after the temp, are still never named (the CS0841 case above). The two receiver-snapshot arms of an
assignment and a value position render their initializers the same way. The standard library has no such
site.<!-- Footprint, two seeded whole-stdlib emissions on linux/amd64 diffed against each other (master
4e3850f0b8 against 4ff0fc0f2c): 0 files, 4734 seeded .cs per arm, each arm writing the same 9 files. --> The
behavioral corpus has one, `NilPointerValueReceiverCall`, whose literal now saves `~pʗ5` (the snapshot the
rest of that body reads) where it read the enclosing `p`: the same value, and its output is unchanged.
(Guarded by `MethodValueInClosure`, which output-compares eleven positions against `go run`: a pointer
field of a pointer parameter, a value method through it, a value method on the parameter itself, the
enclosing method's pointer receiver, two literals deep, a write after the method value is taken, a
heap-boxed captured local, and four forms that never declared a temp. The master converter's emission
fails to build at seven of them, all CS8175.)

## A method value passed to `defer` or `go` saves its receiver at the statement
Go evaluates a deferred or spawned call's arguments at the `defer` or `go` statement, and a method value is
evaluated there like any other argument, so a value receiver is copied there. The receiver temp of the sections
above is declared in the statement's prelude, which a `defer` or `go` writes ahead of itself:

```go
func viaParam(n *node) { // Val has a value receiver
	ready := make(chan bool)
	wg.Add(1)
	go goUse("go param", n.Val, ready)
	defer use("defer param", n.Val)
	n.kind = 77 // neither call sees this write
```
<!-- source: src/tests/Behavioral/DeferGoMethodValueArgs/main.cs.target:44-47 -->
```csharp
        var recvʗ1 = n;
        goǃ((ᴛ1, ᴛ2) => goUse("go param", ᴛ1, ᴛ2), [GoWrapper("node.Val-fm")] () => recvʗ1.Val(), ready);
        var recvʗ2 = n;
        defer(ᴛ1 => use("defer param", ᴛ1), [GoWrapper("node.Val-fm")] () => recvʗ2.Val(), ref ᒐ);
```

Before this, a `defer` or `go` converted its call's arguments with no statement sink, so the argument arm declared
nothing and the wrapper read the receiver when the deferred or spawned call ran: `() => Ꮡn.Value.Val()` printed 77
where Go prints 6, silently, and a field path through a `ref` parameter or a reassigned `ref` local did not build
(**CS1628**, **CS8175**). The statement's own prelude is now the sink for exactly that span. A function literal's
body detaches it, as it detaches every statement sink, so `defer run(func() int { return call(n.Val) })` still
evaluates `n.Val` when the literal runs, as Go does. A method value as the call itself (`defer v.Show(…)`) was
already right, because the receiver is split off and passed as an argument; a pointer receiver binds the pointer and
shares the pointee, so it sees the write in both languages. The standard library has no such site.<!-- Footprint,
two seeded whole-stdlib emissions on linux/amd64 diffed against each other (4c5b3ffdc2 against 7de0b6a6e2): 0
files, 4734 seeded .cs per arm. --> (Guarded by `DeferGoMethodValueArgs`, which output-compares both statements
through a pointer parameter, a pointer field and a value field, a reassigned value local, a literal's body, the
callee form, the pointer near miss, and a literal argument. At the base the project did not build, 6 errors; without
its two failing functions it printed the later write on the parameter and literal rows.)

## Every receiver a later write could reach is copied at binding
The sections above copy a receiver that the capture machinery would otherwise share. Four more shapes read the
receiver when the func value ran, each for its own reason, and each now takes the same temp:

- **A named basic local** (`type N int`). The capture analysis leaves a basic-typed local that does not escape to
  C#'s own capture, so `n := N(1); f := n.Get; n = 2` printed 2. The `:=`, `=` and `go` positions all copy it.
  A func-typed parameter, receiver or named result is the same case: the capture analysis copies a func type only
  when it escapes, which a local does and these do not, so `peek := v.Peek; v = g` on a parameter `v NF` called
  `g`. It takes the temp too: `var recvʗ1 = v; NF peek = () => recvʗ1.Peek();`. (Rows `func param`,
  `func receiver` and `func result` in MethodValueBinding/funcrecv.go.)
- **A value method promoted through a pointer.** Go saves a copy of the embedded value the method is declared on,
  found through the pointer at binding. A copy of the outer value still points at the same embed, so
  `w := W{&C{1}}; f := w.Get; w.n = 9` printed 9. The temp walks the path explicitly. A method of an interface
  embedded behind a pointer (`psi.Get`, where `SI` embeds `G`) binds over that interface, read through the pointer
  at binding: `psi.Value.G.Get`. It did not compile before (**CS1061**).
  From a struct value it takes the same path, `si.G.Get`, and no copy.
- **Any receiver that is not an identifier.** The argument arm hoisted a receiver chain only when its root was a
  ref-lowered identifier, the shape that did not compile. A chain over a pointer local compiled and read late,
  and so did a call, an index, a map read, an assertion and a receive: `twice(mk().Val)` called `mk` twice and
  `never(mk().Val)` never. A constant receiver (`floatEncoder(32).encode`) or a struct or array literal of
  constants (`node{3}.Val`) builds the same value at every call and stays inline in every position, `:=` included
  (`fk := N(5).Get`). A slice or map literal does not:
  Go's saved receiver shares one backing store between calls, so `twice(buf{1}.bump)` is copied once.
- **A package-level receiver in a package initializer.** There is no statement to hoist into, so the copy is a
  hidden static field declared just before the variable; an initializer that runs inside the package's init
  function takes a local instead.

```go
func main() {
	n := N(1)
	f := n.Get
	...
	w := W{&C{1}}
	wf := w.Get
	w.n = 9
	...
	t1 := twice(mk().Val)
```
<!-- source: src/tests/Behavioral/MethodValueBinding/main.cs.target:163-227 -->
```csharp
    var recvʗ1 = n;
    var f = [GoWrapper("N.Get-fm")] () => recvʗ1.Get();
    ...
    var recvʗ7 = w.C.Value;
    var wf = [GoWrapper("C.Get-fm")] () => recvʗ7.Get();
    ...
    var recvʗ9 = mk();
    nint t1 = twice([GoWrapper("node.Val-fm")] () => recvʗ9.Val());
```

```go
var gs = []node{{1}}
var pkgIndex = gs[0].Val
```
<!-- source: src/tests/Behavioral/MethodValueBinding/main.cs.target:60-64 -->
```csharp
internal static Func<nint> pkgIndex;
internal static void initᴛpkgIndex() {
    var recvᴛ3 = gs[0];
    pkgIndex = [GoWrapper("node.Val-fm")] () => recvᴛ3.Val();
}
```

The receiver copy is declared ahead of the statement, so every call or receive written to its left in that
statement is spilled into a temp first, in Go's order: `useL(hl(), mk().Val)` runs `hl` and then `mk`, in a call
argument, a tuple assignment and a composite-literal field alike.

```go
	r := useL(hl(), mk().Val)
```
<!-- source: src/tests/Behavioral/MethodValueBinding/main.cs.target:396-398 -->
```csharp
    var evalᴛ1 = hl();
    var recvʗ1 = mk();
    nint r = useL(evalᴛ1, [GoWrapper("node.Val-fm")] () => recvʗ1.Val());
```

A receiver with no call of its own (a variable, a field, an element) is read as gc reads any other operand: after
every call in the statement. So a call on either side that writes the receiver runs first: `useL(c.Inc(), c.Get)`
and `use3(0, c.Get, c.Inc())` both bind the incremented `c`. That covers an identifier, a package variable, an
index, a field and a value method promoted through a pointer (`w.Get` with `W{*C}`). A method value that takes no
copy, over an interface or a pointer, binds its delegate where C# evaluates it, so its receiver is ordered the same
way: `use3(0, i.Get, reset())` binds the interface value `reset` stored. A value method promoted through value
embeds (`mkvn().Val`, where `VN` embeds `node`) copies the outer value in a call argument as a direct method does. In a `:=` tuple, a pointer method on a call's
result keeps its call in Go's order: `a, f := hl(), mkpn().PVal` runs `hl` first.

```go
	var c CI
	a := useL(c.Inc(), c.Get)
```
<!-- source: src/tests/Behavioral/MethodValueBinding/main.cs.target:510-513 -->
```csharp
    CI c = default;
    var evalᴛ1 = c.Inc();
    var cʗ1 = c;
    nint a = useL(evalᴛ1, [GoWrapper("CI.Get-fm")] () => cʗ1.Get());
```

A method value in a switch tag copies its receiver once, ahead of the switch, as Go evaluates the tag before the
cases: `var cʗ1 = c; switch (store(() => cʗ1.Get())) {`. One in a case label copies it when that label is tried,
inside the label's own condition: `case {} when (d is var dʗ1 && store(() => dʗ1.Get()) is 0):`. A call to its right
that writes the receiver still runs first there, as its own pattern ahead of the copy's: `case {} when ((b.Inc()) is
var evalᴛ1 && b is var bʗ1 && use3(0, () => bʗ1.Get(), evalᴛ1) is 101):`, and the right operand of `&&` and a loop
condition take the same order. A type switch guard is evaluated once, ahead of the switch, also when an arm with more
than one type re-binds it, and a call in it runs before the copy: `var evalᴛ1 = k.Inc(); var kʗ1 = k;`. A comma-ok
form (`v, ok := any(use3(0, g.Get, g.Inc())).(int)`, a map index) and a select receive's channel operand order their
calls ahead of the copy the same way. In a tuple, the snapshot names the method value's receiver alone:
`fn, p := g.Get, &g` takes the address of `g` itself.

A value method through a pointer (`e.Get`, where `e` is a `*C`) copies the pointee, `var recvʗ1 = ~e;`, and that copy
is read after the statement's calls like any other: `use3(0, e.Get, e.Inc())` binds the incremented value.

A deferred or spawned call on a receiver that the call reads live (a basic local, a package variable, a lambda's
box-ref local) no longer splits the receiver off as a method group; it passes the receiver as an argument, which
the `defer` evaluates at the statement: `defer(ᴛ0 => ᴛ0.printed(), n, ref ᒐ)`. A deferred call whose receiver is a
captured value copy no longer takes the address of that copy's box, which named a box nothing declares
(**CS0103**).

Go's compiler orders one thing the converter does not reproduce, and the spec leaves it unordered: with a nil pointer
receiver, `both(q.Val, k())` runs `k` before the method value's dereference panics, while the converted code copies
the receiver first, so `k` never runs. (Guarded by `MethodValueBinding`, which output-compares every position above
against `go run`, with near misses for a `var` declaration, an interface receiver, a pointer receiver, a constant receiver and a
struct literal receiver. At the base it printed the later write on every changed row, did not build with its two deferred-copy
functions (**CS0103**) or its promoted-interface rows (**CS1061**), and the left-call rows ran `mk` before `hl` at the
seat's first cut. At its second cut the copied-receiver rows bound the value before the call to their left wrote it,
and the value-promoted argument rows read the receiver late. At its third, the rows with a call to the right bound
the old value, the switch rows read the receiver late, and two tuple rows named a box nothing declares; at the
merge with C2's switch-tag seat, the interface and pointer twins bound the old receiver. At its fourth, the
condition rows and a value method through a pointer bound the old receiver, and at the merge with C2's type switch
fold a type switch guard ran twice for an arm that re-binds it. At its fifth, a call in a type switch guard, a comma-ok
operand or a select receive's channel ran after the copy.)

## Under `&&` or `||`, the receiver copy is taken inside the operand
Go evaluates the right operand of `&&` or `||` only when the left one lets it, so a method value there saves its
receiver only then. The copy of the sections above cannot go ahead of the statement, where it would run whatever the
left side said: a nil guard would not guard its dereference, and a left operand that writes the receiver would not
reach it. It is declared inside the operand instead, as a pattern that always matches, in the same per-operand prefix
a multi-value spread uses there ([multi-assignment.md](multi-assignment.md#a-spread-calls-callee-or-receiver-runs-before-the-spread)):

```go
func andGuard(p *node) string { // Val has a value receiver
	if p != nil && apply(p.Val) {
		return "and yes"
	}
	return "and no"
}
```
<!-- source: src/tests/Behavioral/ShortCircuitReceiverCopy/main.cs.target:19-26 -->
```csharp
internal static @string andGuard(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp != nil && (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) {
        return "and yes";
    }
    return "and no";
}
```

A nil receiver reached there still panics as Go's does, because the copy reads it when the operand runs. A loop
condition is evaluated before every pass, so a copy its prelude takes is written into the body's opening test, the
form a spilling condition already takes, rather than once ahead of the loop:

<!-- source: src/tests/Behavioral/ShortCircuitReceiverCopy/main.cs.target:168-178 -->
```csharp
internal static nint loopLeft(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    nint n = 0;
    for (;;) {
        var recvʗ1 = p;
        if (!(apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()) && n < 3)) break;
        n++;
        p.kind--;
    }
    return n;
```

Before this, `andGuard(nil)` dereferenced the nil pointer its guard was written to stop, `set(h, n) &&
apply(h.p.Val)` copied `h.p` before `set` wrote it, a three-clause loop's copy named the loop variable before its
declaration (**CS0103**), and `for apply(p.Val) && n < 3` read the first pass's copy on every pass (Go 2, the
conversion 3). The standard library has no such site.<!-- Census: a value-receiver method value in the right operand
of && or ||, or anywhere in a loop condition, over std with its tests: 0 sites. Footprint, two seeded whole-stdlib
emissions on linux/amd64 diffed against each other (04675e618f against b641ac1638): 0 files, 4734 seeded .cs per
arm. --> (Guarded by `ShortCircuitReceiverCopy`, which output-compares `&&` and `||` guards, nested operands, a
`case`, a while-style and a three-clause loop, a left operand that writes the receiver, a field path, a
package-level initializer, a loop condition's left operand, and a nil receiver reached under `&&`.)

## A bare function value in `:=` takes its named delegate type, not `var`
Go's short-declaration from a bare function value whose type is a **named** func type — text/template/parse's `state := lexText`, where `lexText` is `func(*lexer) stateFn` and `type stateFn func(*lexer) stateFn` (the classic self-referential state machine) — infers the local as the *unnamed* signature. Declared with that type, `Func<ж<lexer>, stateFn>`, the local is a **distinct** C# delegate from the `stateFn` that each `state = state(l)` reassignment yields, and each reassignment needs a new delegate. A local that is only called, assigned, compared with `nil` or discarded cannot show which of the two types it has, so the converter declares it with the matching package named delegate:

```go
state := lexText
for state != nil {
    state = state(l)
}
```
<!-- illustration: not converter output -->
```csharp
stateFn state = lexText;
while (state != nil) {
    state = state(l);
}
```

Any other use of the local can show its type: it is put in an interface, passed, returned, stored, or its address is taken. Such a local has Go's unnamed type, and its reassignments convert:

```go
st := lexStart
fmt.Printf("%T %s\n", st, stateLocalName(st))
for st != nil {
    st = st(l)
```
<!-- source: src/tests/Behavioral/DefinedFuncTypeIdentity/statelocal.cs.target:47, 49-50 -->
```csharp
    var st = lexStart;
    ...
    while (st != nil) {
        st = ((st(l)) is {} fnᴛ1 ? new Func<ж<lexer>, stateFn>(fnᴛ1) : null);
```

A `:=` from a method group whose signature matches no package named func type is `var` as well. (Guarded by the `NamedFuncTypeStateMachine` and `DefinedFuncTypeIdentity` behavioral tests.)
<!-- R, 2026-12-26, issue 46: until then every such local took the named delegate, and `%T` and a type switch saw it.
     stateFuncLocalType asks how the local is used. -->

The named delegate is taken **only** for a signature that leads back to the type itself, as `stateFn`'s does (directly, or through another func type, as with `type ping func(*lexer) pong` and `type pong func(*lexer) ping`): one whose structural delegate would be a different C# type from the values reassigned into it. Any other signature is written structurally even when a package func type of that signature exists, **with methods or without**, and even when it names other func types (`type Middleware func(Handler) Handler` gives `Func<Handler, Handler>`), because Go gives the local the unnamed type and `%T`, a type switch and every assignment to the unnamed type see that type. With `type NF func() int` and a method on `NF`:

```go
tg := c.Get
var f func() int = tg
```
<!-- source: src/tests/Behavioral/DefinedFuncTypeIdentity/methodvalue.cs.target:78, 90 -->
```csharp
    var tg = [GoWrapper("counter.Get-fm")] () => cʗ1.Get();
    ...
    Func<nint> f = tg;
```

<!-- C2, 2026-12-01: until then a func type WITH methods still named the local (`NF tg = …`), a leftover
     of the era when only such a type declared a delegate: %T printed main.NF and a type switch took
     `case NF`, and `var f func() int = tg`, `[]func() int{tg}` and `NF(tg).Peek()` did not compile
     (CS0029, CS1503). Found by P3 (144222Z FOUND 2). Snippet from
     src/tests/Behavioral/DefinedFuncTypeIdentity/methodvalue.cs.target; guarded there and by
     TestMethodValueLocalTakesTheUnnamedDelegate. Census std (+tests) on windows, darwin, linux amd64 and
     arm64: one site, net/http h2_bundle.go:6167 `handler := sc.handler.ServeHTTP`.
     Narrowed the same day (P3 154944Z SHOULD-FIX): the test kept the name for a signature that named ANY func type,
     so `mw := loud` beside `type Middleware func(innerHandler) innerHandler` was still `Middleware mw` (CS0029 x2 at
     methodvalue.cs). signatureReachesNamedFuncType now asks whether the signature leads back to the candidate.
     Census of that shape, std (+tests), same four targets: 0 sites. -->

## A DISCARDED function value is cast, never declared
One statement form over, the same typeless right-hand side needs the opposite treatment. Go writes `_ = someFunc` to force a symbol to be referenced — `debug/elf`'s `file_test.go` does exactly `_ = net.ResolveIPAddr // force dynamic linkage`. A C# discard infers its type **from its RHS**, and the two func-value forms cannot supply one: a method group, and a lambda (a func literal, or the method **value** that converts to one). Both are CS8183, *"cannot infer the type of implicitly-typed discard"* — the discard analogue of the `var` problem above, and notably NOT the same answer, because C# 10 does give a method group a natural type for `var f = pair;` while still refusing it for a discard.

A blank LHS is a discard, never a declaration, so the type goes on the **RHS** as a cast:

```go
_ = pair          // func(string, int) (string, error)
_ = sink          // func(int)
_ = lexText       // matches the named func type stateFn
_ = c.bump        // method value
```
<!-- source: src/tests/Behavioral/BlankIdentifierCollision/main.cs:68-69, 71, 79 -->
```csharp
_ = (Func<@string, nint, (@string, error)>)(pair);
_ = (Action<nint>)(sink);
…
_ = (stateFn)(lexText);
…
_ = (Func<nint, nint>)([GoWrapper("(*counter).bump-fm")] (nint p1) => cʗ1.bump(p1));
```

A package named func type whose underlying signature matches is preferred over the structural `Func<…>`/`Action<…>` render so the reader sees the Go type's own name; for a discard either is sound, since nothing observes the value. The parentheses around the RHS are load-bearing for the lambda form — `(Func<…>)(nint p1) => …` does not parse as a cast. A variadic signature takes the golib delegate family (`Funcꓸꓸꓸ<@string, any, @string>` for `fmt.Sprintf`), and a func-typed **variable** is left alone: it already has a C# type.

Routing the named-type case through the *declaration* branch instead would be worse than a missing cast: `stateFn _ = lexText;` declares a local literally named `_`, which turns every other discard in the same scope into an assignment to it (CS0841 before it, CS0123/CS0029 after) and collides outright with a second one (CS0128). The blank test therefore short-circuits every declaration arm, not just the `var` one. (Guarded by the `BlankIdentifierCollision` extension — all seven RHS shapes plus the func-typed-variable and `:=`-named-delegate controls, proven failing-first at 11 diagnostics in 7 classes.)

An **explicit instantiation** of a generic func is the same method group with its type arguments fixed, so it takes the same cast. client-go's `cache_go118.go` writes `_ = isComparable[K]` to check that `K` is comparable:

<!-- source: src/tests/Behavioral/BlankGenericFuncDiscard/main.cs:22-23, 32 -->
```csharp
_ = (Action)(isComparable<K>);
_ = (Func<K, nint, @string>)(pair<K, nint>);
…
_ = (Func<slice<nint>, nint, nint>)(slices.Index<slice<nint>, nint>);
```

(Guarded by `BlankGenericFuncDiscard`: one and two type arguments, inside a generic body and at concrete types, and another package's generic func, proven failing-first at CS8183 x6.)

## Two `unsafe.Pointer`s compare as BOXES, not as addresses
`unsafe.Pointer` is the one Go pointer that *carries* an address rather than *being* one, and its C# form says so: golib's `Pointer : ж<uintptr>`, whose `Value` **is** the address. That makes it the one type where the box and its value are both plausible comparands, and Go's rule picks the box — `p == q` is pointer identity.

The box is also the only one that works. `Pointer` overrides `ж<T>.Equals` to compare `PointerOrderToken` (`IsNull ? 0 : Value.Value`), so equality, hashing and ordering are one fact about the address; the base `==`/`!=` operators route through it, and it is nil-safe by construction. Comparing `.Value` instead bypasses all of that: it is right by accident for two non-nil pointers, and it **throws** on a nil one, because a nil `unsafe.Pointer` local is `default` — a C# null reference.

```go
k := LoadPointer(&x.i)
if k != p { … }            // p ranges over testPointers(), whose first element is nil
```
<!-- illustration: not converter output -->
```csharp
if (k != p) { … }          // NOT k.Value != p.Value — that NREs on the nil element
```

The pointer context is therefore suppressed for an equality comparison with `unsafe.Pointer` on both sides (`convBinaryExpr`), so `convIdent`'s `x.Value` arm — which is correct where an *address* is genuinely wanted — does not fire. The scope is exact: Go admits no other pairing without a conversion (`unsafe.Pointer == *T` and `== uintptr` are type errors), and comparison against untyped `nil` has its own arm and is unaffected. The corpus footprint is a handful of `runtime` sites (`alg`, `map`, `map_fast32/64`, `mbarrier`, `traceback`, `pprof/map`), each a deref-compare collapsing to a box compare, all verified compiling.<!-- seven sites at the time --> (Guarded by the `ManagedAtomicPointer` extension — same-address, distinct-address and nil operands on both sides, a fresh conversion of one address compared against an earlier one, the nil-first table walk, and a selector-versus-ident pairing; comparing `.Value` fails it on both Target and Output, exiting 2 on the nil operand.)

## A method VALUE is named as Go's `-fm` wrapper; a method EXPRESSION by its receiver type
`runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()` is how Go code names a function value (go-cmp's `cmp/internal/function.NameOf`, every `t.Run(FuncForPC(fn.Pointer()).Name(), …)` in reflect's own suite). Go gives a method **two** functions. The method expression `T.M` / `(*T).M` is the method itself, named with its receiver type. Every method **value** `x.M` runs through one autogenerated wrapper, `T.M-fm`, whatever receiver bound it. One taken through an interface is named by the interface. The emission is unchanged; the runtime names what the emission already holds:

```go
nameOf((*T).pointerMethod)   // main.(*T).pointerMethod
nameOf(p.pointerMethod)      // main.(*T).pointerMethod-fm   (also (&t).pointerMethod, t.pointerMethod)
nameOf(s.String)             // fmt.Stringer.String-fm        (s is a fmt.Stringer)
```
<!-- illustration: not converter output -->
```csharp
nameOf(((Func<ж<T>, nint>)(pointerMethod)));   // RecvGenerator's `this ж<T>` forwarder, unbound
nameOf(p.pointerMethod);                        // the same forwarder, closed over p
nameOf(s.String);                               // the generated interface implementation, closed over the value
```

Three runtime rules make the names Go's. **A bound delegate tokens separately.** Reflect's `Value.Pointer()` keys a func value by its target method, so every method value of one method shares one token, which is Go's collapse. A delegate whose receiver is its target (`ManagedPointerTokens.IsMethodValue`) keys by a per-method object instead, so the method value and the method expression are two functions, and the method value's record takes `-fm` at `<autogenerated>:1`. A function literal is excluded (its method is compiler-generated, `<…>`), and so is a reflect `Value.Method(i)` func (a `DynamicMethod`), which keeps the shared token reflect's `TestMethodValue` asserts. **A forwarder is named as the method it forwards to.** The `this ж<T>` overload a pointer-receiver func value binds is go2cs-gen output, so it is never a Go frame; the record names and positions it as the `this ref T` method. **An interface implementation is named by its interface**, found through `GetInterfaceMap`.

Go's `main` is emitted as `main`, under its own name, and go2cs-gen generates the C# entry point `Main` that calls it ([Package Conversion](package-conversion.md)); a Go function that is itself named `Main` is shadowed to `ΔMain`. Its own frame reads `main.main` and a literal inside it `main.main.funcN`, in a traceback, from `runtime.Caller`, and through `FuncForPC`.

(Guarded by the `MethodValueFuncNames` behavioral test — 14 names against `go run`.)<!-- 8 of them wrong before the
change -->

A VALUE-receiver method value (`t.valueMethod`, Go `main.T.valueMethod-fm`) is a shape whose emission holds no method to name. It is a lambda over a copy of the receiver, one at each place it is written, where Go runs every method value of the method through one wrapper. So is the method value of a pointer receiver that a variable takes, `f := p.pointerMethod`, and that of a variadic method. The converter writes that wrapper's name on the lambda, with the attribute a method expression's lambda has:

<!-- illustration: not converter output -->
```csharp
var f = [GoWrapper("T.valueMethod-fm")] () => tʗ1.valueMethod();
var g = [GoWrapper("Label.Text-fm", "example.com/other")] () => lʗ1.Text();                 // another package's method
var h = [GoWrapper("cell[...].Get-fm", TypeArguments = "[3]int")] () => cʗ1.Get();          // a generic receiver
var p = [GoWrapper("(*T).pointerMethod-fm")] () => tʗ2.pointerMethod();                     // a pointer receiver
var q = [GoWrapper("each[...].func2")] () => cʗ2.Get();                                     // in a generic function, each
```

Go spells the wrapper by the method's **declaring** receiver, so a promoted `s.M` of an embedded `E` is `main.E.M-fm`. A generic receiver is `G[...]` for every instantiation, so its type arguments go with the name, as Go writes them: C# has one type for `cell[[3]int]` and `cell[[4]int]`, and cannot name another package's unexported type. In a generic function, Go makes a method value, a method expression or an instance `id[T]` that depends on a type parameter a function of that function, `each[...].func2`, with no frame of its own either. Each takes a number that the function literals after it count on from, and a lambda that stands for one has that name. A loop over a function is a call of it, so `range b.All` takes none. The position of such a function is the line it is written on, where a wrapper's is `<autogenerated>:1`. A value that C# binds as a method group keeps the method's name.

The name does three things. `reflect.ValueOf(t.M).Pointer()` and `%p` give one number for every method value of a method: the lambdas have their name, package and type arguments in common, and that is their key (`ManagedPointerTokens.WrapperKey`), under the JIT and Native AOT alike. The lambda of an interface's method expression, `[GoWrapper("I.M")]`, is keyed the same way, and a method value promoted from an embedded field takes the number of the field type's method. The runtime names the function from it, with no PDB. And Go **hides** the wrapper's frame, so `runtime.Callers` and a panic's traceback pass the lambda by. (Guarded by the `FuncPointerIdentity`, `MethodValueFmRecord` and `StoredMethodValueFrames` behavioral tests, the last one under `DOTNET_TieredCompilation=0` too, and by `TestMethodValueLambdaCarriesTheWrappersName` and `TestGenericFunctionCountsItsDependentValues`, and by `FuncLiteralCallerNames`, rangeoverfunc.go, for the loops.)

The file's `GoPositionMap` record still takes a fifth argument, `<goLine>=<pkg.Recv.Method>` per method value. It named these lambdas before the attribute did, and the runtime reads it for a package converted by an older go2cs.

**A function value written inside a multi-line statement is named by its place in the statement.** The record's line table has one entry per Go **statement**, so every lambda inside a table of rows — go-cmp's `tests := []struct{ fnc interface{}; want string }{ {func() {}, …}, {(myType{}).valueMethod, …} }` — resolves to the statement's first line, where neither the literal nor the method value is recorded, and would fall to Roslyn's ordinal (`func0` for Go's `func1`). The record still holds each one on its own line. So when a lambda's line carries no entry, the runtime takes the enclosing function's lambdas that resolve to the same statement, in C# source order, and pairs them with the literals and method values that start inside the statement's Go span, in Go line order. It names a lambda that way only when the two lists have the same count, no two items share a Go line, and a method value's lambda calls a method of the recorded name (a composite-literal receiver, `(myType{}).valueMethod`, also constructs it, so the call need not be its only one). Anything else keeps its ordinal name. Nothing in the emission or the record changes.

**A promoted method value is named by the method it promotes.** `(&w).Write`, with `Write` promoted from an embedded `bytes.Buffer`, binds to go2cs-gen's forwarder on a generated class (`mainᴛWᴛxpkg`), which is not converted Go; Go names the value `bytes.(*Buffer).Write-fm`. The runtime follows a go2cs-gen forwarder to the call of its own name, for function values only, so a forwarder's frame keeps its name. (Both guarded by the `StatementTableFuncNames` behavioral test — a seven-row table: two literals, three value-receiver method values, a pointer-receiver control and a promoted `Write`; 6 of its 7 names differ without the pairing rule.)

## A method value written where C# gives it no type takes its delegate's
A method value converts to a lambda or a method group, and C# types neither on its own. Where Go converts one
(`any(x.M)`, `(func() string)(x.M)`), calls the converted value at once, or compares the method value with `nil`, the
emission casts it to its delegate type, and the cast and the lambda each take their own parentheses:

<!-- source: src/tests/Behavioral/WitnessMethodValue/main.go:150-150 -->
```go
fmt.Println((func() string)(r.Name)(), (func() string)(b.Name)(), (func() string)(s.Name)())
```
<!-- source: src/tests/Behavioral/WitnessMethodValue/main.cs:232-233 -->
```csharp
var rʗ4 = r.ΔClone();
fmt.Println(((Func<@string>)([GoWrapper("row.Name-fm")] () => rʗ4.Name()))(), ((Func<@string>)(b.Name))(), ((Func<@string>)(s.Name))());
```

A method value is never nil in Go, so `x.M != nil` is always true, but Go still evaluates `x`, and so does the
emission: `((Func<@string>)(() => rʗ5.Name())) != nil`. A variadic method's lambda declares its last parameter as
`params`, as the golib delegate it converts to does. (Guarded by the `WitnessMethodValue` behavioral test, for a value,
a pointer, an interface and a type parameter.)

---

[← Type Aliasing](type-aliasing.md) · [Index](README.md) · [Defer / Panic / Recover →](defer-panic-recover.md)
<!-- {% endraw %} -->
