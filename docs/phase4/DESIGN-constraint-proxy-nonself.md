# Constraint proxies without a self parameter (TS readiness C35)

> Design note for review before any code is cut (COORD, 2026-11-10 15:21Z). Seat branch `claude/r-ts-c35`,
> base master `38caf3558a`. Every claim below names the probe or census that measured it; the probes are
> single-package scratch programs converted with the master converter.

## 1. The defect

A generic whose type parameter is constrained by a **method-set interface that is not self-referential**,
called with a **pointer** type argument, does not compile:

```go
type optionParser interface { ParseOption(key string, value any) bool; UnknownOptionDiagnostic() string }
func convertMapToOptions[O optionParser](m map[string]any, keys []string, parser O) O { … }
p := convertMapToOptions(m, keys, &compilerOptionsParser{})   // tsc internal/tsoptions
fmt.Println(p.seen)                                              // the caller reads the CONCRETE type
```

The C# declaration carries `where O : optionParser`; the call is emitted bare, C# infers `O = ж<compilerOptionsParser>`,
and the golib box (a generic class) implements no user interface: **CS0311**. Measured at `38caf3558a`:

| Probe | Constraint | Type argument | Result |
|---|---|---|---|
| c35 probe | unexported local interface | `*T` | CS0311 ×2 |
| exported | exported local interface | `*T` | CS0311 ×2 |
| stringer | `fmt.Stringer` (foreign) | `*T` | CS0311 ×2 |
| valuearg (control) | unexported local interface | `T` (value receiver) | green |

So the class is general (the BOARD's 2026-10-16 C1 class), not about export.

## 2. What exists today, and why none of it covers C35

`constraintProxyFor` (constraintOperations.go) builds a **constraint proxy** only when (1) the argument is a pointer to a
named type, (2) the constraint is an INSTANTIATED generic method-set interface, and (3) it is SELF-REFERENTIAL
(`P nistPoint[P]`). C35's `O optionParser` fails (2) and (3).

Three other routes make std's own pointer-argument instantiations compile; the census (§6) found std's production reach
is exactly these, and each depends on WHERE the type parameter appears:

- **Elided constraint.** `errors.AsType[E error]` is emitted with no `where` clause (`AsType<ж<fs.PathError>>` binds).
- **Func-result projection** (`funcResultProjection`): a type parameter reached ONLY as a func result
  (`hkdf.Key[H hash.Hash](h func() H, …)`) renders as the constraint itself, and the delegate is projected through the
  pointer adapter: `Key<hash.Hash>(widen<ж<sha256.Digest>, hash.Hash>(sha256.New, e => new sha256_DigestжHash(e)), …)`.
- **Element-wise widening** of a `[]N` argument (`go/ast walkList[N Node](v, list []N)`): `widen<ж<Ident>, Node>(n.Names, …)`
  copies the slice into adapters. A copy, which is exact only because walkList never writes the slice.

None of these can serve a type parameter that is a DIRECT value parameter and a RESULT: widening `O` to the interface
would compile the call, but the result would then be the interface, and the caller's `p.seen` reads a field of the
concrete type (Go returns `*compilerOptionsParser`). **Widening is rejected for that reason.**

## 3. The design: the existing proxy, with no self parameter

The self-referential proxy (go2cs-gen `ImplementGenerator.EmitConstraintProxy`, template
`ConstraintProxyImplTemplate`) is a sealed class that holds the element's box and implements the constraint:

```csharp
// The shape today's self-referential proxy has, written for C35's pair (the name is settled in 3.1).
internal sealed class compilerOptionsParserжoptionParserᴾ : optionParser, IжAdapter
{
    private readonly ж<compilerOptionsParser> m_box;
    public compilerOptionsParserжoptionParserᴾ(ж<compilerOptionsParser> box) => m_box = box;
    public object? Box => m_box;
    public static implicit operator compilerOptionsParserжoptionParserᴾ(ж<compilerOptionsParser> box) => new(box);
    public static implicit operator ж<compilerOptionsParser>(compilerOptionsParserжoptionParserᴾ proxy) => proxy.m_box;
    bool optionParser.ParseOption(@string key, any value) => m_box.ParseOption(key, value);
    …
    // Equals/GetHashCode: pointer identity over m_box (ReferenceEquals), as today.
}
```

With no self parameter there is nothing to marshal: every method forwards its arguments and result unchanged, and
nothing is refused. The pieces:

### 3.1 Generator (go2cs-gen)

- `EmitConstraintProxy` today returns unless the interface has exactly ONE type parameter, which it treats as the self
  parameter. Add the **zero-type-parameter** case: `InterfaceRef` is the interface itself (no closing over the proxy),
  `selfParameter` is null, and `RenderWithProxy`/`MarshalAcrossProxy`/`UnforwardablePositions` become identity for a
  null self (each already handles "type does not mention self" as identity; a null self mentions nowhere).
- Embedded interfaces forward exactly as today (`AllInterfaces`, each member qualified by its declaring interface).
- The record is the existing `[assembly: GoImplement<element, iface>(ConstraintProxy = true)]`, with a non-generic
  `iface` (today's record always closes `iface<placeholder>`).
- **The name cannot be today's proxy name.** The POINTER ADAPTER for a same-package element is named
  `struct-key + ж + interface` (ImplementGenerator line ~1319; go/ast emits `new IdentжNode(e)`), which is exactly
  `element-simple + ж + interface-simple`. A self-referential proxy never met this, because its interface is generic and
  the adapter for a generic interface is a different name; a non-generic one would collide with the adapter whenever the
  same pair also converts to the interface (CS0101). Two resolutions, for review:
  - **(a) Distinct proxy name (recommended):** `element + ж + interface + ᴾ` (a letter, valid in a C# identifier). The
    adapter, which sits on the hot path of every pointer-to-interface conversion in the corpus, is untouched; two classes
    for one pair coexist, and golib's type-assert machinery unwraps both through `IжAdapter.Box`.
  - (b) One class: give the pointer adapter the two implicit operators when the pair is proxied, and spell the adapter
    as the type argument. Fewer classes, but it couples the proxy to the adapter's `NilBox` substitution (a nil box
    becomes the canonical typed-nil box, so `returned == original` fails for a nil argument) and changes a template every
    interface conversion uses.
- A **generic but not self-referential** constraint (`O Parser[string]`, the census's OPEN/CLOSED classes) needs the
  interface closed over its CONCRETE arguments and a name that encodes them. The census found **zero** such production
  sites in std and four OPEN test-only sites (crypto/mlkem_test). **Proposal: out of scope for this seat, refused by name
  (§5)**, not silently left on the box.

### 3.2 Converter

- **Gate** (`constraintProxyFor`): admit a non-generic method-set constraint (`iface.NumMethods() > 0`,
  `IsMethodSet()`), still requiring a pointer to a named type. Record the proxy as today (local interface: this package
  records; foreign interface: the owner's published proxy when there is one, else this package records a concrete proxy
  over the foreign interface, which needs the interface to be accessible, the same rule as the pointer adapter).
- **Position gate, so existing routes stay byte-identical.** The proxy is used only when the type parameter appears as a
  DIRECT value position of the signature (a parameter or result of type exactly `O`). A type parameter reached only as a
  func result keeps funcResultProjection; one reached only inside `[]N` keeps the element-wise widening; an elided
  constraint stays elided. The census predicts this leaves every std production site unchanged (§6).
- **Call site**: spell the proxy as the type argument, exactly as the self-referential route does
  (`convertMapToOptions<compilerOptionsParserжoptionParserᴾ>(m, keys, box)` under 3.1(a)); the box converts implicitly at
  the argument.
- **Result round-trip (new for BOTH routes).** When the call's Go result type is exactly the proxied type parameter, the
  call is cast back to the box: `((ж<compilerOptionsParser>)convertMapToOptions<…>(…))`. The implicit operator returns
  the proxy's own `m_box`, so this is **the same pointer**, not a copy: a write through the result is a write through the
  caller's original pointer. A multi-value result (`(O, error)`) casts the tuple element at deconstruction. This also
  repairs a pre-existing gap measured in the SELF-REFERENTIAL route: `dup[T Cloner[T]](x T) T` then `dup(a).n` is CS1929
  today (`ImplжCloner` has no field `n`), so the self-referential route has never supported reading a field of its result.
  Including it here is what makes "the result round-trips" true for the whole proxy family; the nistec census rows (310
  test-side SELF sites) are the regression control, since none of them reads a field today (they compile).

## 4. Nil

Go's zero value of `O` (a pointer type) is nil, and a nil pointer is a valid receiver.

- **Box to proxy.** `implicit operator proxy(ж<E> box)` constructs a proxy even for a null box, so a nil argument is a
  non-null proxy whose `m_box` is null; forwarders call the box extension with a null box, which is Go's nil-receiver
  call. Unchanged from today.
- **Proxy to box.** `proxy.m_box` throws on a NULL proxy, and a null proxy is exactly what generic code produces for
  `var zero O; return zero` (`default(proxy)`). Go returns a nil `*E`. **Fix in the template, for both routes:** the
  operator becomes `proxy is null ? null! : proxy.m_box`. A red row must exercise `return zero` and compare the result
  with nil.
- **Not changed:** the pointer adapter's `NilBox` substitution (adapters are not type arguments, and this design does
  not make them so).

## 5. Refused by name

Each refusal is a converter diagnostic naming the call, the constraint and the type argument, as the self-referential
route's refusals already do (constraintProxyForwarding.go):

- a **generic, non-self-referential** constraint (`O Parser[string]`): out of scope (§3.1), refused rather than
  emitted as a CS0311;
- a constraint that embeds **`comparable`** (not a method set, so not admitted; `==` on proxies would need operator
  overloads the template does not have);
- a proxied type parameter in an **aliasing position of the CALLEE's signature that the call must convert**: a `[]O`,
  `map[K]O`, `chan O` or `*O` parameter or result whose argument is a `[]*E` (and so on). A converted copy would
  compile and silently break Go's aliasing; the existing widening copies `[]N` only for go/ast's read-only walkList,
  and this design does not extend that. (A `func(O)` position re-wraps exactly, as the self-referential route does.)

## 6. Census (std, 3 targets) and prediction

Scratch census through go/packages, never committed: every generic instantiation (functions and named types) whose type
argument is a pointer to a named type and whose type parameter's constraint is a method-set interface with at least one
method. Positive controls: the four probes above (NONGEN 1 each) and a self-referential probe (SELF 2), all exact.

| | NONGEN | OPEN | SELF |
|---|---|---|---|
| production, windows / linux / darwin | 15 / 15 / 15 | 0 | 4 / 4 / 4 |
| test files, windows / linux / darwin | 30 / 33 / 33 | 4 | 310 / 310 / 310 |

The 15 production NONGEN sites are `hash.Hash` ×9 (func-result projection), `go/ast.Node` ×4 (`[]N` widening) and `error`
×2 (elided): all on the routes §3.2 keeps. **Prediction to be posted with the cut, from this census:** std production
footprint 0 / 0 / 0; the result cast touches no std production site (none reads a field of a proxied result, since they
compile today); CNR byte-identical except the new red-first project(s).

## 7. The red that must run (COORD condition 2)

`NamedConstraintPointerArg` (name provisional): call through the constraint, return `O`, read a field of the concrete
type, **mutate through the returned pointer and observe the write through the caller's original pointer** (pointer
identity, `returned == original`), return the zero `O` and compare it with nil, a foreign constraint (`fmt.Stringer`), an
embedded constraint interface, a `func(O)` callback parameter, a value-argument control, and the self-referential
result-field row from §3.2. Each row prints, so the Output phase compares C# with Go.

## 8. Gates

Red first; GenTests (generator change, route #7: the golib/gen twins); GolibTests is not needed unless the template
change reaches golib (it does not: the template is gen-owned); the two-seeded three-target footprint; CNR; `go test ./...`;
the package-compat line (no golib public surface touched).

## 9. Review and rulings (2026-11-10)

COORD's adversarial review of `e74a9a530b` (17:02Z): **APPROVE WITH CHANGES**, read-only. Verified by the review: the
result cast is the same reference (the operator returns `m_box`) and mutation through forwarders reaches the box; `==` on
`O` is rightly refused without `comparable`; rejecting the adapter's `NilBox` substitution is right; the cost is one
allocation per proxied call and none on the cast, with value arguments unaffected. Above all, this is a
GENERALIZATION, not a parallel mechanism: with a null self, `RenderWithProxy`/`MarshalAcrossProxy` are identity and
`UnforwardablePositions` is empty, so today's self route becomes the self-not-null case. Rulings, now part of this
design:

1. **Generic NAMED types are out of scope.** `constraintProxyArg` reaches `constraintProxyFor` for `Set[*T]` too, and a
   named type has no callee signature for the position gate (§3.2), so `type Set[O optionParser] struct{ items []O }`
   would admit a proxy whose `[]O` aliases. A pointer type argument to a generic named type with a non-self constraint
   is **refused by name**. The TS site is a function call. This also makes the cross-assembly identity question moot
   (a per-consumer `EжIᴾ` would make `Set<proxyA>` and `Set<proxyB>` different types): no named type takes the route.
2. **The nil zero value is refused where it matters.** In Go, `var zero O` is a typed nil pointer: `zero.M()` calls the
   method with a nil receiver, and `any(zero) != nil`. As `default(proxy)` it is a null reference, so `zero.M()` throws and
   `any(zero) == nil` is true; the template's `Equals` also disagrees between proxy-over-null and proxy-over-`NilBox`.
   Inside a body taking the non-self route, a zero `O` that has a method called on it, or that escapes to `any`/an
   interface, is **refused by name at conversion**. Returning it, comparing it to nil and passing it back as `O` stay
   allowed. The box-to-proxy operator normalizes what it can (§4), and the pre-existing self-route case is disclosed as
   a BOARD row.
3. **Refusals, each by name**, beyond §5:
   - (a) union-plus-methods `interface{ ~*T; M() }`: `IsMethodSet()` is false and `pointerCoreConstraint` requires
     `NumMethods() == 0`, so it is neither erased nor proxied and would read as a silent CS0311. The new gate uses the
     declaration arm's own predicate (`isMethodSetWithPointerNamedUnion`), so the declaration and the proxy agree (the
     RED 8 disagreement class).
   - (b) a SIBLING type parameter whose constraint mentions `O` (`S ~[]O`, `F ~func(O)`) instantiated with `[]*E`.
   - (c) `O` passed on, inside the body, to another generic with a different constraint: out of scope.
4. **Every refusal gets a red arm seen to FIRE by name**, then restored byte-identical (safety floor 13).
5. The cross-assembly identity note is in ruling 1.
6. **Test-side prediction**, from the per-site census (std, 3 targets): every DIRECT site is `errors.AsType`-shaped
   (constraint `error`), in production (debug/buildinfo, net) and in tests (errors_test, net, os/exec_test, os_test,
   io/fs_test, crypto/tls, log, log/slog, go/types_test, text/template). That clause is ELIDED (`methodSetConstraintNeeded`),
   so under ruling 7 none of them takes the new route. Every other NONGEN site is FUNC (hash.Hash, mlkem_test) or SLICE
   (go/ast) and keeps its route. **Predicted reach: 0 production, 0 test sites on all three targets**, so no roster
   package's emission moves.
7. **The proxy is gated on `methodSetConstraintNeeded`**: where the clause is elided, the box binds and stays.
8. **The two naming schemes are DELIBERATE**: the self route keeps `EжI` (renaming it would churn the crypto corpus for
   nothing), and the non-self route takes `EжIᴾ` (§3.1(a)).
9. **Added arms** for §7: a value-receiver method satisfying the constraint via `*T`; `reflect.TypeOf(p)` and a type
   SWITCH on the result; `(O, error)` deconstruction; a discarded result.

No second review unless the shape changes. Next: push this section, then cut code.

## 10. Points the struct-proxy scout will revisit (2026-11-11)

COORD relayed (00:01Z) a post-.4 scout the owner queued: the constraint proxy as a one-field `readonly struct` holding
the box, layout-identical to the box, so a slice of boxes reinterprets in place as a slice of proxies (writes and
append aliasing as in Go) and `default(proxy)` becomes Go's typed nil. C35 generalizes the same machinery and assumes
the proxy is a CLASS in exactly these places, beyond what the self route already did:

1. **The null-proxy operator** (template `ConstraintProxyImplTemplate`, section 4): `proxy is null ? null! : proxy.m_box`
   maps the class's null zero value to a nil box. Under a struct, `default(proxy)` holds a null box and this
   arm disappears.
2. **The zero-value refusals** (ruling 2, `zeroValueMisuses`: zero-call and zero-any) exist BECAUSE the class's zero
   value is a null reference, which cannot run a nil-receiver method or box as a typed nil. Under a struct whose
   zero is a typed nil they can be lifted, with their red arms kept as the positive rows that prove it.
3. **The aliasing refusal** (section 5) for `[]O`/`[N]O` positions is the copy the struct scout removes; `map`, `chan`
   and `*O` stay refused under either shape.

Not class-dependent, so unchanged by the scout: the name `EжIᴾ`, the result cast back to the box (an implicit operator
either way), the tuple rebuild, the gate (function, direct position, emitted clause), and the refusals for named
types, union-plus-methods, siblings and onward generics.

## 11. Class B: a []T argument beside a callback (2026-11-16)

The TS session's class B (repro `t1-genericfunc-slice-ptr-nonself`, on `claude/ts-repros-1116`): tsc's
`tsbaseline.GetErrorBaseline[T diagnosticwriter.Diagnostic](t, inputFiles, diagnostics []T, compareDiagnostics
func(a, b T) int, pretty bool)`, called with a `[]*T`. The emission was `join<ж<item>>(widen<ж<item>, Named>(items,
...), compareItems)`, CS1503: the element-wise widening renders the slice as `slice<Named>` while the call renders T
as the box. COORD approved the plan (11:00Z) as this route's function-route twin, .4-eligible, target 312.

**The route.** `typeParamTakesProxyRoute` admits a type parameter reached in `[]T` parameters beside a func-typed
parameter whose signature mentions it, as well as the direct position of section 3.2. That call renders T as the
proxy, the `[]T` argument projects to `slice<EжIᴾ>` (`widen<ж<E>, EжIᴾ>(xs, e => new EжIᴾ(e))`), and the callback is
re-wrapped as a lambda, or a literal declares its parameters at the proxy, as the self route's are
(`callTypeArgProxy`).

**Section 5, amended.** A `[]O` PARAMETER is no longer refused by this route. The widening projects it, and the
GO2CS2006 gate refuses it by name wherever the callee may write it, exactly as for go/ast's `walkList`. `map`,
`chan`, `*O`, a `[]O` result and deeper nesting stay refused. This was in the approved plan, and it is what section
10.3 expected the struct scout to remove altogether.

**One function decides the widening.** `sliceWideningRoute` is asked by both the emission and the GO2CS2006 gate, so
the gate examines exactly the arguments that are copied:
- T reached only in `[]T` parameters: widen to the constraint, unchanged (walkList).
- The proxy applies: widen to the proxy.
- The clause is elided (the box binds): no widening. The caller's slice is passed as it is, shared as in Go, and
  there is nothing for GO2CS2006 to refuse.
- A kept clause the proxy does not carry: unchanged.

**Ruling 3c is unchanged.** The callee hands T on only under identical constraints in tsc's shape
(`iterateErrorBaseline`, `ToDiagnostics`). The flat repro, which calls `slices.Clone` under `any` in the proxied
callee itself, is refused by name under 3c. Relaxing 3c for an inner `any` is left for its own ruling: inside such a
callee, `any(e)`, a type switch or reflect would see the proxy rather than `*T`.

**Census** (the widening's predicate restated over go/types; R's 10:58Z sizing): std on four targets, 4 sites, all
walkList, 0 mixed; the behavioral corpus, 3 sites, all `[]T`-only, 0 mixed; the tsc closure at `ba29a56299`, 9 sites:
1 `[]T`-only, 5 class B (GetErrorBaseline, one callee), 2 refused under ruling 1, 1 refused by GO2CS2006.

## 12. The narrow shape witness, stage 1 (2026-11-18)

Ruling 1 (a generic NAMED type) and section 5 (T in a result, map, channel, pointer or nested slice) are no longer
refused for a declaration the narrow shape witness selects (DESIGN-shape-witness-scout, P3 CLEAR 05e789558d). There T
is the box itself, so a result, a slice and a named type keep Go's own element type and aliasing, and every method
call through T goes through a witness type parameter, `TΔScript.Text(s)`. The proxy routes and the GO2CS2005/2006
passes decline a witnessed position (`shapeWitnessed`); every other shape this document refuses still is.

Stage 1 is the same-package route: the constraint must be an interface declared in the type parameter's own package,
and a site whose witness needs another package is refused by name (GO2CS2013): a foreign pointer or type argument, an
instantiation of another package's witness declaration, a method value through T, T converted to a non-empty
interface, and T handed to a generic that keeps its C# clause. An inline or foreign constraint keeps today's routes.

**A discovery stage 1 made, beyond the reviewed closure.** The closure selects a CALLER that forwards its T into a
selected declaration (P3 MUST 1). Its mirror is needed too: a selected body that hands its T to a same-package generic
function whose clause would be kept (`nameOf[U Named](x U)` calling `x.Name()`) must select that callee, or the box
meets `where U : Named`, which it cannot satisfy (CS0311). And a TYPE whose methods forward its T into a carrier
carries the witness itself. Both run in the same fixed point, and P3's predicate keeps the callee exactly as long as a
kept caller forwards into it. ShapeWitnessSamePackage holds the shape (`Index.Find` calling `nameOf`).

**P3's review and COORD's stage-1 rulings (2026-11-19).** The governing rule: stage 1 must not turn Go that converts
today, or is refused by name today, into a C# error or a NEW refusal. So:
- A declaration is kept only where its own package instantiates a selected position with a POINTER, or a kept
  declaration forwards into it. Exported declarations take the same predicate until stage 2 (finding 3). A pointer is
  exactly what GO2CS2005 refuses for these shapes, so GO2CS2013 only ever stands where master already refuses by name.
- The refusal scope covers every selected position, carrier or not (1). There is one closure scope per spec of a
  `type ( ... )` group (2). The body pass descends into function literals with their own results (5), and reads
  composite-literal elements and channel sends (8). A comparison `x == iface` cannot occur: T under a method-set
  constraint is not comparable.
- The witness declarations in package_info.cs use that file's spelling, so a foreign type is named by its package class,
  never by a converted file's import alias (4). ShapeWitnessSamePackage holds an aliased `io` in a constraint.
- A -tests variant refuses a production declaration whose selection its _test.go files change (6). A value of another
  package's carrier that reaches a package without an instantiating identifier is refused by name (7).
- Witness parameters are spelled `TΔScript`, with the reserved marker, so they cannot meet a name the Go source declares.

## 13. A variadic ...T (2026-12-16)

COORD's 2×2 (C1, at master `2fee9c02ae`): a named non-self constraint carried `OneN[T Namer](x T)` and failed
`NamesN[T Namer](xs ...T)` with CS0311 and no GO2CS diagnostic. `typeParamTakesProxyRoute` admitted only a direct
parameter or result, or class B, so a T reached only in its variadic ...T kept the box and C# inferred `ж<Own>`
against `where T : Namer`. This section is cut A, the variadic half. The inline-constraint half (cut B) is separate.

**The route.** A variadic ...T is a direct parameter at a call that lists its arguments, so `typeParamTakesProxyRoute`
admits it (`typeParamIsVariadicParameter`). `NamesN(&Own{"e"}, &Own{"f"})` renders `NamesN<OwnжNamerᴾ>(…)`, and each
box converts to the proxy implicitly at the argument. Nothing is copied: the variadic slice is new in Go as well.

**A spread call widens.** `NamesN(xs...)` binds the caller's whole slice, so `elementWiseSliceWidening` reads the spread
argument at `[]T` (it read the element type, so no spread ever reached the widening), and `sliceWideningRoute` answers
for a T reached only in its variadic ...T:
- The proxy applies: widen to the proxy, `widen<ж<item>, itemжNamerᴾ>(items, e => new itemжNamerᴾ(e))`.
- The clause is elided (the box binds): no widening. The caller's slice is passed as it is, shared as in Go.
- Otherwise: widen to the constraint, as before.
A spread slice is now examined by GO2CS2006, which refuses it by name wherever the callee may write it. That includes a
callee that passes it on into another spread, which the gate cannot follow (`Tagged(tag, xs...)` forwarding to
`Names(xs...)`); before this cut that call was a silent C# error.

**Census** (C1's `ptrcensus`, generic function instantiations with a pointer-to-named type argument against a
method-set constraint): std on all 5 targets, production and tests, 0 sites with a variadic reach. The behavioral
corpus, 5 variadic sites, none on this route: 3 under a type-term constraint, 1 under an inline one, and 1 at a
shape-witness position, which this route already skips. Predicted footprint: the new row alone.

Guarded by `TestGenericCallNonSelfProxyAtAVariadicPosition` and the behavioral row `VariadicConstraintProxy`
(listed arguments, a spread slice and a subslice, a plain parameter first, both packages' pointer types, an explicit
instantiation with no arguments, and an elided clause whose spread shares the caller's slice).

**Fold before READY (2026-12-16, the account-A review).** A spread was a CS0311 at the base, so a stale copy here was
a loud shape turned silent. GO2CS2006 proved the callee does not write the copy, but not that nothing reads it after
the caller writes. `f := Later(items...); items[0] = z; f()` prints z in Go and x from the copy. The same holds for
`defer Print(items...)` (the copy is made at the statement) and `go Wait(done, out, items...)`, and at the base for
the plain `[]T` form (`LaterS(items)`). GO2CS2006 now also refuses, by name, for both forms:
- a use of the parameter that may run after the call returns: inside a closure not called where it is written
  ("it is captured by a closure at …"), or inside a `go` statement ("it is used in a go statement at …"). A write
  in the same use is named first. The verdict follows the parameter through declared callees, as before.
- a widened call that a `defer` or `go` statement runs ("… in a defer statement: the widened copy is made when the
  statement runs …"). A deferred closure that makes the call widens when it runs and converts.
The diagnostic's verb is now "may write it or keep it past the call". Census (std on all 5 targets, production and
tests; client-go `tools/cache`): 4 widened sites, all `go/ast.walkList`, all read-only, 0 refused; client-go 0
widened sites. Behavioral: 12 widened slice sites, 0 refused. Predicted footprint: none outside this row.

A write to the caller's slice DURING the call is the remaining class: a callback the callee calls, another goroutine
the callee blocks on, or a method of an element can write `items[0]` while the callee holds the copy, and the
callee's next read sees the old element (`Apply(items, func() { items[0] = z })` printed x where Go prints z, at
a07c4dd647). COORD ruled (b), loud now, and (c), a view in place of the copy, as the cure. GO2CS2006 now also refuses
a callee that itself calls a func-typed parameter, or a method of a parameter whose type is an interface or a type
parameter, before a later read of the slice (later in the source, or in a loop holding both): "… runs code its caller
supplies and then reads the copy …". A parameter of the element's own type is excluded: its methods are the
elements' methods. Census before the cut, with the cut's predicate: 0 sites in std x5, client-go and behavioral. The
same predicate followed through a callback handed on reaches all 4 go/ast walkList sites and the class-B rows, so
that reach is disclosed in KnownIssues instead of refused.

Pins added to the row: `Mix(x, items...)` (T both a plain parameter and the variadic ...T) and a nil spread
(`Names(none...)`, `IsNil(none...)` true, `IsNil(items[:0]...)` false, `IsNil[*item]()` true), so nil and empty
stay distinct through `builtin.widen`. `TestSliceWideningVerdictPerShape` holds the keep, go, defer and spread
shapes, and the shapes that stay converting.

**2026-12-16, the callback predicate inverted (COORD 21:30Z, ruled arm A + (i) at 22:04Z).** A reviewer close-check
of `52f8283b0a` found nine call shapes the parameter-name match missed, each converting where Go prints z: `g := f;
g()`, `g := v.Visit; g()`, `(f)()`, `o.F()` on a value or pointer, `for _, f := range fs { f() }`, `m["k"]()`,
`v.(Visitor).Visit()`, `Visitor.Visit(v)`, and `f()` with `F ~func()` a type parameter. The predicate is now inverted:
before a later read of the widened slice, any call refuses except a conversion, a builtin, a function literal, a
declared function (generic or not), a method of a concrete type, and a method of the slice's own element type, called
on an element or through a local whose every assignment is one (`f := T.String`, `g := x.Name`; never a parameter,
never a local whose address is taken). Exempt as well: a closure whose only uses are `_ = h`, reads of only `len` or
`cap` (including a range with no element variable), and reads in the call's own arguments. A `defer f()` or `go f()`
before a read refuses with its own text; the order the two run in is not checked. Over-refusal is accepted until the
golib view (`DESIGN-widen-view.md`) cures the copy. A literal that reads the slice and is handed to a declared function
(`sort.Slice`) is already refused as kept past the call.

Census before the cut with the final predicate (arm A, element methods exempt): std on 5 targets 4 sites, 0 refused;
client-go `tools/cache` 0 sites; behavioral 16 sites, 0 refused. Arm B (the element's methods counted as caller code)
refused 13 of the 16 behavioral sites, every one calling only element methods. Under arm A without (i),
`TypeParamMethodExpression`'s `f := T.String` refused. `TestSliceWideningVerdictPerShape` holds the nine shapes and
the exemptions both ways. Eleven plants each remove one arm and turn exactly that arm's shapes red.

**2026-12-17, fold (COORD 01:08Z).** The reviewer's close-check of `2dde99f010` found two exemptions wider than
ruled, each converting silently: a method promoted from an interface embedded in a concrete struct (`type Wrap
struct{ Visitor }; w.Visit()`, value or pointer) read as a concrete method, because the predicate tested the
selection's receiver (`Wrap`) instead of the method's own (`Visitor`); and a local reassigned by a range clause (`f :=
items[0].Name; for _, f = range fs { f() }`) stayed in the element-method set, because the assignment walk did not
read `RangeStmt`. The predicate now asks the method object for its declaring receiver (one check that also covers a
call on an interface value directly), and a range clause's key and value count as non-element assignments. Rows
`promoted`, `promotedPtr` and `elemMethodRange` hold them; a plant per arm reds exactly its rows.

## 14. A function value (2026-12-18)

COORD 20261216T183809Z, NOTE 2: a function value of an instantiation (`f := lib.Names[*item]`, `g := lib.Mix[*item]`)
failed CS0311 with no GO2CS diagnostic. The call routes of this design live at the call site, and a function value has
none. Probing found the same defect on every route, not only the proxy: `lib.Walk[*item]` (the `[]N` widening to the
constraint) and `lib.Make[*item]` (the func-result projection) emitted the box too, and an INFERRED value (`var f
func(*item) string = lib.One`, `apply(lib.One, x)`) took the proxy and failed CS0123/CS8917, since the proxy's method
group does not convert to a delegate over the box.

**The cure** (`nonSelfConstraintProxyFuncValue.go`): the value is a lambda with Go's parameter types whose body is the
call the converter makes, position by position: a direct `T` passes the box (it converts to the proxy); a `[]T` or
`...T` widens element-wise (from `ᴛi.slice()` for `...T`); a func-result parameter widens through
`funcResultWidening`, which the call site now shares instead of carrying its own copy; a result of a proxied `T` casts
back. A position no call converts declines, leaving the emission as it was.

**GO2CS2006.** Each widening in the lambda is a copy made at every call through the value, so `funcValueWideningSites`
examines the callee as a call does (`sliceArgWrite`, `callbackBeforeRead`). The defer/go statement checks do not
apply: the copy is made when the call through the value runs, not when a statement is evaluated. The non-self route's
refusals by name (`refuseNonSelfConstraintProxies`) already read every instantiation, values included.

Pins, red at `354c485e9d` and green at the cut: the behavioral row `ConstraintFuncValue` (11 compile errors at the base;
explicit and inferred values, own-package generic, `T` result, variadic with listed, spread, empty and nil arguments,
`Walk`, `Make`, and the direct calls beside them), and `TestSliceWideningFuncValueWriteRefused` /
`TestSliceWideningFuncValueReadOnlyConverts`. Not probed: a function value under a SELF-referential proxy.

**Identity (fold, 2026-12-18, COORD 20261218T034933Z).** The A-reviewer's SHOULD-FIX 1: a lambda at every site is a
method per site, and golib's synthetic PC is keyed on the method, so two sites taking `lib.One[*item]` answered two
PCs, `runtime.FuncForPC` named the C# lambda (`main.main.func0`), and a lookup by `Pointer()` missed. Go, measured on
go1.26.12: one PC per instantiation, equal across sites and across two packages, different for `lib.One[*twin]`, named
`example/lib.One[...]`. The ruling's own example, a static field in a generated holder, gives one delegate per
ASSEMBLY, and two packages that take the same instantiation would still answer two PCs. So the registry is in golib:
`GoFuncValue.Of<TFunc>(goName, lambda)` keeps the first lambda registered under the instantiation's Go name (every
package spelled by import path, `funcValueKey`) per delegate type, and every site and package gets that delegate. A
type declared in a function spells alike in two functions, so the key then also carries the type's C# name
(`TestFuncValueKeySpellsFunctionLocalTypes`). The lambda is `[GoWrapper("One[...]", "<path>")]`: FuncForPC reads Go's
name, and runtime.Callers skips the frame, as Go's traceback skips its instantiation wrapper. Not honoured: an
ANONYMOUS struct type argument taken in two packages (go2cs lifts it into each package, two C# types, two delegate
caches); Go would answer one PC. Ruled LOUD (COORD 20261218T045300Z): the conversion warns `GO2CS2028` at such a
site, once, and at a plain generic func value too, which has the same limit (COORD 20261218T070506Z; one per-file
pass, `reportFuncValueAnonymousStructTypeArgs`); the cure, one lifted type shared across packages, is queued
after .5. Correction (2026-12-18, COORD 20261218T085852Z, SHOULD-FIX A): the lift is per FUNCTION, not per
package, so two functions of ONE package taking the same instantiation also answer two PCs (`anonA`/`anonB` in
the warning's pin); the warning, KnownIssues and DiagnosticCodes say "within one function". Correction (2026-12-18, C1, found by a full GolibTests run on N1): the registry was a public `go.GoFuncValue` with a per-delegate-type static table, which golib's public-surface, namespace-list and per-type-table guards refuse; it is `go.golib.GoFuncValue` with one table keyed by (delegate type, name), emitted as `global::go.golib.GoFuncValue.Of<…>`, the GoTwin spelling, which no local name can shadow. Census before the warning: 0 sites in std on 5 targets, client-go and behavioral. The same pin found a
wrapper defect: an anonymous struct written in the instantiation was rendered raw (`struct{A int}`, the converter's
unresolved-dynamic-type gate failed the run), since the wrapper never converted the written type arguments; it now
converts them first, as the plain instantiation does, so the struct lifts. Not cured here, and older than this seat:
an anonymous struct NESTED in a written type argument (`two[int, []*struct{ B string }]`) is not lifted on the plain
path either, nor one inside a func type in a declaration (`var f func(struct{ D int })`); the gate fails each run by
name.

The same fold takes two call forms that failed at the base with the same callee path (COORD's NOTES 3 and 4): a
parenthesized generic callee `(lib.One[*item])(y)` now renders bare (it emitted `(lib.One<ж<item>>)<itemжNamerᴾ>(y)`,
CS0119), and an untyped `nil` passed to a proxied parameter is cast to the box, `lib.One<itemжNamerᴾ>((ж<item>)(nil))`
(the proxy converts from the box, and C# chains no second conversion from golib's `nil`: CS1503). The callee guard
(`instantiation == v.calleeExpr`) is pinned by an explicit-instantiation call in the row: with it off, the call renders
as the shared lambda followed by type arguments.
