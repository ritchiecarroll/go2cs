# DESIGN (scout): the NARROW shape witness

> **Record**, 2026-11-16, R. COORD's ruling (20:56Z): the full witness rewrite is rejected. Scout the NARROW variant as a
> design record plus a standalone probe, with no converter code, and prove three things: (a) no copy, no pun and no
> proxy, with Go's aliasing intact; (b) readability, side by side with the Go; (c) the masked lsconv sites come out
> correct. A Fable review (P3) comes before the owner rules on readability. It follows the struct-proxy scout record
> (`docs/phase4/DESIGN-struct-proxy-scout.md` on `claude/r-struct-proxy-scout` 0f24c170c1, seated separately), which
> found the struct-proxy pun NOT SAFE.
>
> **Revised 2026-11-18 after P3's review (APPROVE WITH CHANGES): see section 7. It supersedes sections 2, 5 and 6 where
> they differ; the earlier text stays visible. Revised again the same day after P3's re-read: see section 8, which
> supersedes section 7 where they differ. Revised a third time after P3's second re-read: see section 9, which supersedes
> 8.4 and section 8's tsc prediction where they differ.**
>
> **Revised 2026-12-12 (P1) with the first cut's spelling and placement of a foreign pointer pair: see section 10. It
> records one deviation from 9.2 and supersedes nothing else.**
>
> **Section 11 (2026-12-12, P1) proposes a Dyn witness for the pairs section 9 cannot place, for P3's review and
> COORD's ruling; it supersedes nothing.**

## 1. Verdict

(a) and (c) are **PROVEN** by the probe, on two runtimes at both JIT tiers. (b) is shown in section 4 for the owner's
ruling; it has a real cost. One design rule is new and owed by any cut: a witness that appears in a named type's
identity must be canonical (section 5).

## 2. The emission

- **Selection, from the declaration alone**, so a callee and its callers always agree. A generic declaration takes the
  witness when one of its type parameters is under a NON-self method-set constraint, its clause is kept
  (methodSetConstraintNeeded), and its own signature puts T where today's routes refuse it:
  - a generic named type (ruling 1);
  - or T inside a result, a map, a chan, a pointer, a nested slice, or a generic named type (section 5).
  A plain `[]T` parameter and a func-typed parameter stay on today's routes (class B). The self route, the constraint
  route and class B are untouched.
- **The witness interface** `IΔshape<T>` is emitted beside the constraint interface I. It has one
  `static abstract R M(T self, ...)` per method of I.
- **The witness type.** For a value or interface T, which implements the converted I directly, one generic
  `IΔshapeOf<T> where T : I` beside I serves every such T. For a pointer T, a per-pair `EжIΔshape` forwards to E's
  methods through the box, like today's adapters.
- **A function** gains `TI` with `where TI : struct, IΔshape<T>`, and each constrained call `x.M()` becomes `TI.M(x)`.
  Its call sites pass the witness as an explicit type argument.
- **A named type** gains the witness parameter ONLY when its own methods call T's methods. MappedSpan and MappedPosition
  have no methods, so they gain nothing and keep Go's identity exactly. Index, gen's Ptr and Array do call T's methods,
  so they gain it.
- T stays the BOX. There is no proxy object, no projected copy and no reinterpretation. `any(x)`, a type switch and
  reflect see `*E` exactly as in Go: the fidelity the proxy routes give up.

## 3. The probe (`data/shape-witness-scout/`)

`go/main.go` is the Go reference, and its output is `go/expected.txt`. `cs/Program.cs` is the witness emission written by
hand, compiled against the real golib (`ж<T>`, `slice<T>`, `append`, `Ꮡ`). It models lsconv's MappedSpan, FromLSPRange
and lspRangeToVirtual, the masked non-generic caller (converters.go:136's shape), and gen's Ptr, Array and ConstArray.

| Arm | Result |
|---|---|
| (a) `FromLSPRange` returns `[]MappedSpan[*SourceFile]` holding the caller's pointer (`spans[0].Script == a`) | equal to Go |
| (a) a write through the result (`spans[0].Script.text = ...`) is seen through the caller's pointer | equal to Go |
| (a) a callee writing its `[]T` parameter writes the caller's slice: with no witness (box route) and WITH the witness (`renameFirstNamed`) | equal to Go |
| (c) the masked site: `FromLSPRangeForSourceFile([]*SourceFile)` calls `lspRangeToVirtual` with the pointer and returns `[]MappedSpan[*SourceFile]` with no widening; it compiles and is correct | equal to Go |
| gen: `Ptr[u8].kind()` and `ConstArray` over a value type, through the canonical generic witness | equal to Go |
| the whole output against Go, runtimes 10.0.11 and 10.0.15, default tiering and `TieredCompilation=0` | EQUAL in all 4 |

Static abstract members on a `struct` type argument are ordinary, fully type-checked generics. The JIT specializes each
witness instantiation, so there is no undefined behaviour to gate and no tier dependence: the struct-proxy scout's
failure mode does not exist here.

## 4. Readability, side by side (for the owner's ruling)

Go, as written (lsconv):

```go
type MappedSpan[T Script] struct {
	Script T
	Start  int
}

func FromLSPRange[T Script](script T, start int) []MappedSpan[T] {
	return lspRangeToVirtual([]T{script}, start)
}

func lspRangeToVirtual[T Script](scripts []T, start int) []MappedSpan[T] {
	var out []MappedSpan[T]
	for i, s := range scripts {
		out = append(out, MappedSpan[T]{s, start + i + len(s.Text())})
	}
	return out
}

spans := FromLSPRange(a, 10)
```

C#, narrow witness:

```csharp
public partial struct MappedSpan<T>
{
    public T Script;
    public nint Start;
}

public static slice<MappedSpan<T>> FromLSPRange<T, TScript>(T script, nint start)
    where TScript : struct, ScriptΔshape<T>
{
    return lspRangeToVirtual<T, TScript>(new slice<T>(new[] { script }), start);
}

internal static slice<MappedSpan<T>> lspRangeToVirtual<T, TScript>(slice<T> scripts, nint start)
    where TScript : struct, ScriptΔshape<T>
{
    slice<MappedSpan<T>> @out = default!;
    foreach (var (i, s) in range(scripts)) {
        @out = append(@out, new MappedSpan<T>(s, start + i + len(TScript.Text(s))));
    }
    return @out;
}

var spans = FromLSPRange<ж<SourceFile>, SourceFileжScriptΔshape>(a, 10);
```

Go, gen (the type's own method calls T's method):

```go
type Ptr[T Value] struct{ off int }

func (Ptr[T]) kind() string { var x T; return "Ptr[" + x.kind() + "]" }

p := Ptr[u8]{3}
```

C#, narrow witness:

```csharp
public partial struct Ptr<T, TValue> where TValue : struct, ValueΔshape<T>
{
    internal nint off;
    public @string kind() { T x = default!; return "Ptr["u8 + TValue.kind(x) + "]"u8; }
}

var p = new Ptr<u8, ValueΔshapeOf<u8>>(3);
```

What a Go reader meets, honestly:
- **The good:** the data types read exactly as Go: `MappedSpan<T>` has the same fields and no added parameter, and every
  slice and result carries Go's own element type (`slice<MappedSpan<ж<SourceFile>>>`). Bodies keep their shape line for
  line.
- **The cost, three visible things:**
  - (1) each affected generic has one extra type parameter and a `where TScript : struct, ScriptΔshape<T>` clause;
  - (2) a constrained call reads `TScript.Text(s)` where Go says `s.Text()`;
  - (3) call sites, and the names of witness-carrying types, spell the witness: `Ptr<u8, ValueΔshapeOf<u8>>` for Go's
    `Ptr[u8]`.
- **Scope of the cost:** only the narrow declarations pay it (stdlib: 6; tsc: 12), and everything else keeps today's
  emission.

## 5. Witness identity across assemblies (owed by any cut)

- **Functions:** the witness is a METHOD type argument, never part of a value's type, so any witness for the pair is
  correct, wherever it is emitted. Nothing to rule.
- **Named types that carry a witness parameter** (Index, gen's Ptr and Array) take the witness into their C# identity,
  so it must be canonical:
  - for a value or interface T, the generic `IΔshapeOf<T>` beside I is canonical by construction;
  - for a pointer T, the per-pair witness must be emitted in exactly ONE assembly. Proposed rule: in the assembly of the
    package that declares E, when it can see I; else in I's, when it can see E; otherwise refuse by name.
- The narrow populations already meet it:
  - gen's types are instantiated with value types;
  - tsc's Index[*Export] has E and I both in autoimport;
  - MappedSpan and MappedPosition carry no witness.
- **Reflection** must drop a witness parameter from the Go name (`%T` of `Ptr<u8, ValueΔshapeOf<u8>>` is `Ptr[u8]`). The
  probe's name printer does exactly that. A cut owes a marker on witness parameters that golib's type naming reads.

## 6. Predictions for the eventual cut (scored only when it runs)

- **stdlib footprint:**
  - production: 3-4 .cs in internal/runtime/gc/internal/gen (gen, regalloc, val, plus its package_info), the same on
    all 4 targets;
  - test emission: +1, crypto/mlkem_test.decapsulationKey.
- **CNR:** moves ONE behavioral golden, InlineConstraintLift (3-4 generic types: Box, pair, slot, and Ord if its
  `Less(T)` constraint is classed non-self), and no other. This CORRECTS the suggested "only the NonSelf* goldens": the
  narrow census over all 107 generic behavioral modules found InlineConstraintLift alone, and neither NonSelf test has a
  narrow declaration. It also means working code moves: those types convert today on the constraint route (value
  instantiations), and the declaration-level selection cannot see that.
- **Public surface:** 0. Every narrow stdlib declaration is unexported or in an internal or test package, and every
  witness can be internal.
- **tsc:** the 12 narrow declarations convert. lsconv, autoimport, ls, project and fourslash leave the refused list,
  provided nothing else in them refuses. The 10 dependent packages then build or show their own defects.

## 7. Revision 2026-11-18: P3's review, answered by number

P3 reviewed 288eb48178 as APPROVE WITH CHANGES (COORD inbox, 20261117T011022Z-P3.md), and COORD accepted every finding
(01:11Z). Each answer below is measured, not argued: the probe (`data/shape-witness-scout/cs`, now with CONTROL arms on
stderr) and a census over the converter's own predicates (`data/shape-witness-scout/census`).

### MUST-FIX 1: selection is closed over bodies, to a fixed point

- **Rule.** A generic FUNCTION that instantiates a selected declaration with one of its OWN type parameters, at a
  selected position, is selected too, repeated until nothing changes. Otherwise today's route binds a pointer T to a
  proxy, and the proxy reaches a witness type's identity.
- **Probe.** `dump[T Script](x T) any { return FromLSPRange(x, 0) }` is selected by the closure, so
  `dump(a).([]MappedSpan[*SourceFile])` succeeds, as in Go.
- **CONTROL.** The UNCLOSED form (dump on the non-self proxy route) makes that assertion **false** where Go says true.
- **Census.** The closure adds **0** declarations in std on 4 targets, **0** in the tsc closure and **0** in the 107
  generic behavioral modules. P3's open question ("whether any of the 12 tsc declarations is reached through a
  non-selected forwarder") reads 0. The rule still binds every future cut.

### MUST-FIX 2: one canonical witness for every pair, functions included

Section 5's "Functions: nothing to rule" is withdrawn. A function's witness can flow into a witness-carrying type (gen's
ConstArray returns `Array<T, TValue>`), so a caller-named witness becomes the RESULT'S identity.
- **CONTROL.** `ConstArray<u8, u8ValueΔshapeRogue>` gives the same Go type, `Array[u8]`, a different C# identity:
  `is Array<u8, ValueΔshapeOf<u8>>` reads **false**.
- **Rule.** Every call site and every type mention names THE canonical witness for its pair; no assembly mints a local
  one.

### MUST-FIX 3: canonical location, eager emission, refusal by name

The canonical witness for a pair (T, I) is:
- **for a T that implements I nominally in C#** (a value or interface type whose assembly sees I): the generic
  `IΔshapeOf<T> where T : I`, emitted beside I;
- **for any other T** (a pointer, a value type of an assembly that cannot see I, a structural interface J): a per-pair
  witness emitted EAGERLY by the assembly of E's package, for every narrow interface I that package can see and E
  satisfies. If E's package cannot see I, the instantiation is refused by name, never satisfied by a witness the
  instantiating assembly mints.

A witness-carrying TYPE therefore never takes a witness emitted where it is instantiated. The eager set, re-predicted:
- **std:** the two witness-carrying kept types (gen's Ptr and Array) both take Value, whose 7 implementers are gen's
  own value types (void, Uint64, Uint8x64, Uint64x8, Mask8, Mask64 and the rest, value receivers through valAny). All
  are nominal, so `ValueΔshapeOf<T>` covers them: **0 per-pair witnesses**, and the stdlib footprint is unchanged.
- **tsc:** autoimport.Index takes Named, and its owner's import closure holds **38** types satisfying `Name() string`
  (counted as pairs). That is tsc-only, and an upper bound: some are nominal.
- **behavioral:** 0, because no behavioral declaration is kept (SHOULD-FIX 6).

### SHOULD-FIX 4: wrap and Deref

Both are in the probe now. `Deref[W wrap[T], T Value](ptr Ptr[W]) T` becomes
`Deref<W, T, WValue, WWrap>(Ptr<W, WValue> ptr)`: Ptr[W] needs W's Value witness and `w.wrap` needs W's wrap witness, so
there are two witness parameters for W. T needs none, because its constraint is only carried by wrap's, which the C#
interface `Δwrap<T> : Value` states without a nominal clause. Called as Go's `Deref[Ptr[u8], Ptr[u8]]`, it prints
`5 Ptr[u8] main.Ptr[main.u8]`, equal to Go.

### SHOULD-FIX 5: renameFirstNamed relabelled

It is now a PROPERTY CHECK, not a selection arm. A plain `[]T` parameter is class B's position and is not narrow-selected;
given a witness anyway, the callee still writes the caller's slice.

### SHOULD-FIX 6: P3's predicate, adopted

- **The predicate.** An EXPORTED declaration outside package main stays declaration-level. Any other is kept only if an
  in-package instantiation (tests included) binds T to a non-nominal implementer, or a kept forwarder forwards into it
  (fixed point).
- **Re-scored.**
  - std: 4 kept of 4, all exported in the internal gen package.
  - tsc: 12 of 12. The unexported ls, lsconv and lsp ones each have an in-package pointer instantiation, such as
    lspRangeToVirtual with `*ast.SourceFile`.
  - behavioral: **0 kept** across all 107 generic modules plus class B's NonSelfConstraintSliceArg.
- **InlineConstraintLift is UNMOVED.** Box, pair and slot are instantiated with package-main value types only. Ord's
  `Less(T)` constraint mentions T, so it is self-referential and on the self route, not narrow. The first census
  classed it non-self because the converter's typeMentionsTypeParam does not look inside interface method signatures;
  the revised census does.
- **Correction to section 6:** "CNR moves ONE behavioral golden, InlineConstraintLift" is withdrawn. **CNR: 0 lines.**

### SHOULD-FIX 7: reflection derives what it drops

- Witness parameters carry a `[GoShapeWitness]` marker. The probe's Go-name printer reads it from the generic
  definition's formals; it is no longer told a count.
- It drops markers at every nesting depth: `[]Ptr[u8]` prints `[]main.Ptr[main.u8]`, equal to Go.
- A generic function prints `main.FromLSPRange[...]`, which is Go's own `runtime.FuncForPC` form, with no witness name
  leaking.
- A cut owes the same marker read in golib's type naming and in function naming (FuncForPC, tracebacks).

### NIT 8

The struct-proxy link is now plain text naming its branch, because the record is not at this ref.

### READABILITY additions, for the owner

The heaviest shapes, as a Go reader meets them.

Go:

```go
func Deref[W wrap[T], T Value](ptr Ptr[W]) T

v := Deref[Ptr[u8], Ptr[u8]](Ptr[Ptr[u8]]{4})

type registry struct{ exports Index[*Export] }
```

C#:

```csharp
public static T Deref<W, T, [GoShapeWitness] WValue, [GoShapeWitness] WWrap>(Ptr<W, WValue> ptr)
    where WValue : struct, ValueΔshape<W>
    where WWrap : struct, ΔwrapΔshape<W, T>

var v = Deref<Ptr<u8, ValueΔshapeOf<u8>>, Ptr<u8, ValueΔshapeOf<u8>>,
              ValueΔshapeOf<Ptr<u8, ValueΔshapeOf<u8>>>,
              ΔwrapΔshapeOf<Ptr<u8, ValueΔshapeOf<u8>>, Ptr<u8, ValueΔshapeOf<u8>>>>(
    new Ptr<Ptr<u8, ValueΔshapeOf<u8>>, ValueΔshapeOf<Ptr<u8, ValueΔshapeOf<u8>>>>(4));

public partial struct registry { internal Index<ж<Export>, ExportжNamedΔshape> exports; }
```

- A field or signature holding a witness-carrying type spells its pair (`Index<ж<Export>, ExportжNamedΔshape>`).
- An explicit instantiation of a doubly-witnessed generic, as in Deref, is long. The converter could emit it through a
  `using` alias per instantiation, but that is not designed here.
- **Use sites, not just declarations:** std 4 declarations, 10 instantiation sites in 1 file (all in gen); tsc 12
  declarations, 116 instantiation sites in 11 files.

### Predictions for the eventual cut (scored only when it runs), REVISED

- **stdlib:** gen's 3-4 .cs on 4 targets, plus `ValueΔshape` / `ΔwrapΔshape` beside Value and wrap (in the same files),
  and 0 per-pair witnesses.
- **CNR:** 0 behavioral lines (section 6's InlineConstraintLift line is withdrawn above).
- **Public surface:** 0.
- **tsc:** the 12 kept declarations convert. autoimport gains up to 38 eager per-pair witnesses. lsconv -> fourslash
  leave the refused list unless something else in them refuses.

## 8. Revision 2026-11-18 (second): P3's re-read, answered by number

P3 re-read ba05313af7 as APPROVE WITH CHANGES, 2 MUST + 2 SHOULD (COORD inbox 20261118T031953Z-P3.md); COORD accepted
every finding and ruled (b) for MUST 2 (03:21Z). Every number below comes from census v3, whose source is in the record
verbatim (`data/shape-witness-scout/census-v3/census-v3.go.txt`), so the predicate a cut adds and the predicate that was
counted are one text. Readings: std on 4 targets, the tsc closure at ba29a56299, and 107 generic behavioral modules plus
class B's.

### 1. MUST: nominal is defined, and the std prediction is restated from a nominal column

- **Definition.** A pair (T, I) is NOMINAL when T is a value or interface type and T's OWN assembly carries
  `GoImplement<T, I>` (an interface counts as nominal when it embeds I). Today those records are CAST-driven, one per
  unique cast (gen's `package_info.cs`, "for each unique cast").
- **What a cut changes.** For the interfaces a cut selects, the records become DECLARATION-driven: E's assembly emits
  `GoImplement<E, I>` for every value type E it declares that satisfies a selected I, cast or no cast.
- **Open generic implementers** take the existing open-type route, `GoImplement(typeof(Ptr<,>), typeof(Value))`. The
  converter already emits it (OpenGenericPointerImplement's `GoImplement(typeof(pair<,>), typeof(Namer))`).
- **The census, with the column** (`census-v3/v3-std-*.txt`, identical on all 4 targets):

| E -> Value (gen) | today | the cut |
|---|---|---|
| void, Mask64, Mask8, Uint64x8, Uint8x64 | nominal (GoImplement present at master f36b6b0d48) | nothing |
| Word (an interface embedding Value) | nominal | nothing |
| Uint64 | NOT nominal (no record) | +1 line `GoImplement<Uint64, Value>` |
| Ptr<T>, Array<T> (open generics) | NOT nominal | +2 lines `GoImplement(typeof(Ptr<,>)/(Array<,>), typeof(Value))` |

- **std prediction, restated.** gen's `package_info.cs` gains **3 lines**, and the stdlib needs **0 per-pair witnesses**
  (every pair is nominal once those 3 lines exist). The file count stays inside the 3-4 .cs band, because
  `package_info.cs` was already in it. Only one pair is instantiated today, and it is nominal: `void`, through Ptr.
  Section 7's "0 per-pair witnesses ... the stdlib footprint is unchanged" is corrected to this.

### 2. MUST: a separate, named, selection-only predicate (COORD's ruling (b))

- The cut adds `shapeWitnessSelfReferential(tp)`. It looks inside interface METHOD SIGNATURES, so
  `interface{ Less(T) bool }` is self-referential. It is used for narrow selection only.
- `typeMentionsTypeParam` and its 9 other callers (constraintOperations.go:2309, 2356, 2371, 2458, 2598, 2760;
  convCallExpr.go:5026, 7051, 7095) are NOT changed.
- Census v3 selects through exactly that function (its source is in the record). Results:
  - **behavioral: 0 kept.** InlineConstraintLift's Box, pair and slot are selected, then dropped by P3's predicate
    (package-main value instantiations); Ord is excluded as self-referential. So the CNR prediction of 0 is now a
    statement about the cut's own predicate, not only about the census.

### 3. SHOULD: the closure rule widened

- **Rule.** ANY generic declaration (a function, a named type through its fields and embeds, or a method of a generic
  type, which counts as its receiver type) whose type or body mentions a selected declaration at a type argument that
  MENTIONS one of its own type parameters (`[]T`, `*T` and `named2[T]` included) is selected, to a fixed point.
- **Fixture** (`closure-fixture/main.go`, census `census-v3/v3-closurefixture.txt`). The census adds each shape, labelled:
  - Cache: a field `ix Index[T]`, under a self-referential constraint, so selection alone would miss it;
  - Holder: a method calling `FromLSPRange(h.x, 0)`;
  - wrapAll: `Index[*named2[T]]`.
  wrapAll is then dropped by P3's predicate, because its own T binds `int` and needs no witness. The pair it forwards,
  `*named2[T]`, takes a generic witness emitted beside named2.
- **Population:** the widened closure adds **0** declarations in std on 4 targets, in the tsc closure and in the
  behavioral set.

### 4. SHOULD: one witness-location rule, stated once

**A non-nominal pair (E, I) is witnessed in E's assembly when E's package sees I's; otherwise in I's assembly when I's
package sees E's; otherwise the instantiation is REFUSED by name.** This replaces section 5's rule and section 7's
MUST 3 rule, which disagreed. Counted:

| population | pairs | nominal | needs a record (cut adds) | pointer | structural iface | in E's assembly | in I's assembly | REFUSED |
|---|---|---|---|---|---|---|---|---|
| std eager (gen) | 9 | 6 | 1 + 2 open | 0 | 0 | 3 | 0 | **0** |
| tsc eager (autoimport.Index under Named) | 38 | 0 | 9 | 24 | 5 | 2 | 36 | **0** |
| tsc instantiated (use sites of the 12) | 37 | 4 | 0 | 33 | 0 | 32 | 1 | **0** |
| behavioral | 0 | - | - | - | - | - | - | **0** |

The tsc eager set is mostly placed in I's assembly (36 of 38). That is P3's "common Go shape": autoimport declares Named
and sees the types that satisfy it.

### Predictions for the eventual cut, REVISED again (scored only when it runs)

- **stdlib:** gen's 3-4 .cs on 4 targets, `package_info.cs` +3 GoImplement lines among them, and 0 per-pair witnesses.
- **CNR:** 0 behavioral lines.
- **Public surface:** 0.
- **tsc:** the 12 kept declarations convert. autoimport emits up to 38 eager witnesses (36 there under I's-assembly
  placement, 2 in E's assemblies), and 0 instantiations are refused.

## 9. Revision 2026-11-18 (third): P3's second re-read, answered by number

P3 re-read 72c908b20c as APPROVE WITH CHANGES and closed 8.1-8.3 (COORD inbox 20261118T034551Z-P3.md); COORD accepted
every finding (03:47Z). Every number below is from census v4 (`data/shape-witness-scout/census-v4/`). It is census v3 with
these four fixes, and its source is in the record verbatim. Section 9 supersedes 8.4 and 8's tsc prediction where they
differ.

### 1. MUST: I's assembly takes only an E it can NAME, and eager pairs are counted per assembly

- **Nameability.** A placement now needs the placing assembly to NAME the other type: exported, or declared in that same
  package. An unexported Go type is emitted `internal`, and no consumer has an InternalsVisibleTo grant.
- **An unexported foreign E** is NEITHER eager NOR refused (column UNNAMEABLE). If inference ever produces such a pair
  at a use site, that instantiation is refused by name.
- **Per assembly.** Eager pairs are computed from the production package's own import closure. The test assembly's
  EXTRA pairs (testing, fstest, vfstest, go-cmp) are a separate row, and the production assembly emits none of them.

### 2. MUST: classify AFTER location; a value E that cannot see I is a witness in I's assembly

- **Location comes first** (8.4's rule, now with nameability), and the class follows from it:
  - a value E placed in E's assembly takes a declaration-driven record (`GoImplement<E, I>`);
  - placed in I's assembly, it takes a per-pair VALUE witness, `[pkg_]EᴠIΔshape`, beside the pointer form
    `[pkg_]EжIΔshape`. The spellings follow go2cs-gen's adapter names (ValueAdapterInfix `ᴠ`, PointerPrefix `ж`, the
    foreign `pkg_` prefix).
- **No record is ever placed in an assembly that cannot see I**, so the footprint stays inside the assemblies that hold
  the witnesses: gen for std, autoimport's side for tsc.
- **The tsc row, restated.** The 9 rows section 8 called "cut-adds" are now 2 value witnesses in I's assembly plus 5
  UNNAMEABLE in production, and 2 value witnesses in the test assembly. None of them is a record.

### 3. SHOULD: three tighter reads

- **(a)** A package's records come from ITS OWN folder only: the flat `package_info.cs`, or the target GOOS's per-GOOS
  folder. Never every subfolder.
- **(b)** A `Pointer = true` record (open or closed) is kept apart from value-nominal. In the eager test, an implementer
  whose POINTER alone satisfies I is a pointer pair, open generics included.
- **(c)** A record's interface argument is matched QUALIFIED: bare only when I is the record's own package, otherwise
  `go.<path>_package.Name`.

### 4. NIT: the emitted text of the open record

- Today the converter emits a one-parameter open record, `GoImplement(typeof(Ptr<>), typeof(Value))`. Once a cut gives
  Ptr its witness parameter, the same line reads `typeof(Ptr<,>)`.
- The +3 count is of lines: `GoImplement<Uint64, Value>` plus the two open records. Their text follows whichever arity
  Ptr and Array have when the cut emits them.

### The census, v4 (std identical on all 4 targets)

| population | pairs | nominal | record | open-record | value-witness | pointer-witness | iface-witness | E-assembly | I-assembly | UNNAMEABLE | REFUSED |
|---|---|---|---|---|---|---|---|---|---|---|---|
| std eager (gen, Value) | 9 | 6 | 1 | 2 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| std test-assembly extra | 0 | - | - | - | - | - | - | - | - | - | - |
| tsc eager, production (autoimport.Index, Named) | 29 | 0 | 0 | 0 | 7 | 17 | 5 | 1 | 15 | 13 | 0 |
| tsc test-assembly extra | 9 | 0 | 0 | 0 | 2 | 7 | 0 | 1 | 4 | 4 | 0 |
| tsc instantiated (use sites of the 12) | 37 | 4 | 0 | 0 | 0 | 33 | 0 | 32 | 1 | 0 | 0 |
| behavioral (107 + class B's) | 0 | - | - | - | - | - | - | - | - | - | - |

- **P3's 17 unnameable rows** are 13 in production plus 4 in the test assembly.
- **Of tsc production's 29 eager pairs, 16 are emitted:** 15 in autoimport (8 pointer, 2 value, 5 structural-interface
  witnesses) and 1 pointer witness in its element type's own assembly. The other 13 are unnameable.
- **Every pair a use site actually names is placeable:** 32 in E's assembly, 1 in I's, 0 unnameable, 0 refused.

### Predictions for the eventual cut, REVISED (scored only when it runs)

- **stdlib:** gen's 3-4 .cs on 4 targets, `package_info.cs` +3 lines among them, 0 per-pair witnesses, 0 unnameable,
  0 refused.
- **CNR:** 0 behavioral lines.
- **Public surface:** 0.
- **tsc:** the 12 kept declarations convert.
  - autoimport's production assembly emits 15 eager witnesses, and 1 more is emitted in E's assembly.
  - autoimport's test assembly emits its 5 extra.
  - Use sites need 33 pointer witnesses (32 of them in E's assemblies), and nothing is refused.

## 10. Revision 2026-12-12 (P1): the foreign pointer pair as cut, and its name

> COORD's ruling of 2026-12-12 on the tools/cache seat (`claude/p1-shape-witness-foreign-pointer`) asks for its one
> deviation from section 9.2 to be recorded here. Section 9 still states the rule; this records how the first cut
> spells and places what it emits.

- **Placement.** Stage 1 keeps the kept declaration, I and the instantiation in one package, so a pointer pair over
  another package's exported E is emitted by I's package, which can name E and which E's package cannot see without an
  import cycle. That is section 9.1's nameability rule. An unexported foreign E stays refused by name (GO2CS2013), as
  9.1 says.
- **Name: `<pkg>ꓸ<Type>`, not 9.2's `[pkg_]`.** The pair is `metaꓸObjectMetaжObjectΔshape`, spelled with TypeAliasDot,
  the converter's established spelling for a foreign-qualified name (`ecdhꓸCurve`). COORD kept it over
  `meta_ObjectMeta`: it reads like the rest of the emission, and an underscore name is an ordinary Go identifier a
  package can declare. A Go type spelled `metaꓸObjectMeta` is legal Go, and go2cs refuses it (GO2CS2015, `ꓸ` being a
  letter it writes into generated names; GO2CS2013 first when it would share a pair). Two imported packages of one
  name declaring one type name would share a pair name, and the second is refused by name (GO2CS2013).
- **E is spelled from the global root** in the pair (`ж<global::go.WitnessForeignPointerHome.meta_package.ObjectMeta>`):
  the pair is declared inside the instantiating package's namespace, where a relative name's first segment can bind to a
  nearer namespace. P3 found it; the row's `nest/WitnessForeignPointerHome/deep` was CS0234 without it.
- **Carriers.** A declaration that forwards its T into a kept carrier is kept with it (tools/cache's
  `TypedFilteringResourceEventHandler`), the closure rule of section 8.3 applied to the carrier set.
- **Population.** client-go's informers stay refused, and now name 1961 sites against 893, over the same 50 packages,
  because tools/cache witnesses more of the declarations they instantiate. The seat predicted the count unchanged and
  missed it; it predicted the package set and met it. That is the stage-2 population a later revision takes up.

## 11. Revision 2026-12-12 (P1): a generic dynamic witness for the pairs no assembly can place

> COORD's ruling 2 on P1's client-go finding asks for this as a dated revision. It proposes one more witness, the Dyn
> witness, for exactly the pairs section 9's rule cannot place, and answers the six questions the ruling lists. It is a
> proposal for P3's review and COORD's ruling; nothing here is cut. Section 9's rule still decides every pair it can
> place. Data: `data/shape-witness-scout/cross-assembly/`.
>
> Folded the same day after P3's read (CHANGES): 11.3 gains the open-T rule, measured as a new arm in 11.9; 11.6 takes
> both NITs; 11.8 counts the propagated declarations. The earlier text is in the branch's history.

### 11.1 The pairs section 9 cannot place

Measured on client-go v0.37.0, converted at master plus the go-test heap fix plus the tools/cache seat
(`claude/p1-shape-witness-foreign-pointer`, 8a1de4be6c; its fold to 9bb53811a1 changes only how a pair spells E).
211 packages are refused, in four groups:

| group | packages | generic (package) | constraint I (where declared) | E (package) | refusal |
|---|---|---|---|---|---|
| typed clients | 55 | `ClientWithListAndApply[T, L, C]` and kin (gentype) | `objectWithMeta`, `namedObject` (gentype, unexported); `runtime.Object` (apimachinery) | k8s.io/api types; applyconfigurations | GO2CS2005 |
| their fakes | 55 | `FakeClientWithListAndApply[T, L, C]` and kin (gentype) | the same | the same | GO2CS2005 |
| listers | 51 | `ResourceIndexer[T]` (listers) | `runtime.Object` (apimachinery) | k8s.io/api types | GO2CS2005 |
| informers | 50 | `TypedSharedIndexInformer[T]`, its handlers (tools/cache) | `Object` (tools/cache, exported) | k8s.io/api types | GO2CS2013 |

GO2CS2005 names 1430 sites (224 of them `ResourceIndexer`), GO2CS2013 names 1961. Why section 9's rule places none:

- **gentype's two constraints are unexported**, so no other assembly can name them, and gentype imports neither
  k8s.io/api nor applyconfigurations, so it cannot name E.
- **tools/cache cannot name E.** Its production import closure holds no k8s.io/api package (`go list -deps`), and
  k8s.io/api does not import client-go.
- **runtime.Object is the one constraint E's assembly sees**: k8s.io/api imports apimachinery's runtime. Section 9
  places such a pair in E's assembly, EAGERLY, for every witness constraint E's package can see. But runtime.Object is a
  witness constraint only because listers and gentype, downstream of both, put it under a kept declaration; neither
  k8s.io/api nor apimachinery can know that. The rule places the pair, and no assembly is in a position to emit it.

The last point is general: section 9's eager emission assumes the witness constraint and the kept declaration share
a package, which stage 1 guarantees and stage 2 does not.

### 11.2 The proposal

Beside each witness interface `IΔshape<T>`, the assembly that declares it emits one more generic witness, closed over T
only, beside the `IΔshapeOf<T>` it already emits:

```csharp
public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { public static ж<@string> GetName(T self) => ObjectΔdyn<T>.GetName(self); }
internal static class ObjectΔdyn<T> { internal static readonly Func<T, ж<@string>> GetName = ShapeDyn.Bind<T, Func<T, ж<@string>>>("GetName"); }
```

`ShapeDyn.Bind` (golib, in a cut) takes T's method from the generated method set of T's element (go2cs-gen's
`IGoMethodSet`, the arms reflect and AdapterBinder already use): one delegate per method of I, bound once per T. A use
site names `IΔshapeDyn<T>` for a pair no assembly emits.

**Where the witness interface lives in stage 2.** Stage 1 emits `IΔshape<T>` beside I, which is also the package of
the kept declaration. For a constraint declared elsewhere (listers over runtime.Object) the only package that knows
the constraint is a witness constraint is the declaration's, so stage 2 emits the witness interface, its `ΔshapeOf` and
its `ΔshapeDyn` there, named for I as that package sees it (`runtimeꓸObjectΔshape<T>` in listers). Each kept
declaration names its own package's witness interface; nothing upstream has to know.

### 11.3 Naming and uniqueness, against MUST-FIX 3

- **One witness per pair, by construction.** `IΔshapeDyn<T>` is one generic type, declared once. Every use site closes
  it over the same T, so `Store<ж<z.Cfg>, ObjectΔshapeDyn<ж<z.Cfg>>>` is one C# type in every assembly: the property
  MUST-FIX 3's canonical location exists to give, reached without a per-pair declaration.
- **The choice between a pair and Dyn is decided the same way at every use site.** A use site names the pair when the
  declaration's assembly or E's assembly holds it (their `<ShapeWitnesses>` sections, which importers already read:
  `shapeWitnessForeign`), and `IΔshapeDyn<T>` otherwise. Both assemblies are converted before any use site that can
  name both, so every use site reads the same answer.
- **What breaks it** is a pair added to one of those assemblies after an importer was converted. That already needs
  the importer reconverted (a changed dependency), so the rule holds for a consistent tree; a mixed tree is the existing
  stale-dependency hazard.
- **An open T carries its witness (revised after P3's read).** The rule above needs a concrete E. A generic body in
  another package that holds x's carrier over its OWN type parameter (`w.Cache[T x.Object]` holding `x.Store[T]`)
  cannot read the answer, because E is not known there. Naming Dyn there always would split one Go type: closed over
  x's own `*x.L`, whose pair x places, `w.Cache` would hold `Store<ж<L>, ObjectΔshapeDyn<ж<L>>>` while x's values are
  `Store<ж<L>, LжObjectΔshape>`, so `any(c.s).(x.Store[*x.L])` is true in Go and false in C# (measured, 11.9). So the
  rule for an open T is propagation: the body takes the witness as a type parameter of its own
  (`Cache<T, TΔObject> where TΔObject : struct, x.ObjectΔshape<T>`) and passes it through, and each site that closes
  T chooses pair or Dyn by the rule above. Identity holds; the cost is that `w.Cache`'s exported C# arity changes
  although w calls none of T's methods (counted in 11.8).
- **One witness parameter per witness interface reached.** Stage 2's witness interface for a foreign I is minted in
  each kept declaration's package (11.2), so listers and gentype would each mint one for runtime.Object. A body that
  holds carriers of both, or calls T's methods itself and holds another package's carrier, takes one witness parameter
  per interface it reaches. Whether client-go has such a body is not measured.
- **Name.** A cut must reserve `IΔshapeDyn` in the GO2CS2015 refusal beside `IΔshape`. Today that refusal reserves
  `<T>Δshape` alone, and `IΔshapeOf` is not reserved: a generic Go type `ObjectΔshapeOf[T any]` beside a kept `Object`
  converts into one partial struct with the generic witness and fails to build (CS8340, measured at 9bb53811a1;
  `reserved-name/`). The same reservation closes both. Accessibility follows `IΔshape`'s, as `IΔshapeOf`'s does.

### 11.4 Cost per call, and where it is paid

Measured (`cross-assembly/cs/bench/Program.cs`, Release, .NET 10 JIT, 4-core cloud box, two runs of three rounds of
10^8 calls each, after warm-up; `readings/run.txt`): a call through the pair took **1.8-2.2 ns**, the same call through
Dyn **4.8-6.2 ns**. Earlier runs on the same box read 2.0-3.4 and 5.9-8.2.
Each call also reads the returned string's length, which both arms pay. Dyn costs about 3-4 ns more per call: a
static-field read and a delegate invocation, which the JIT cannot inline. A pair call inlines to E's method.

- **Where:** only at pairs refused today, so nothing that converts now pays it. In client-go that is the typed
  clients' per-request calls (`obj.GetName()` before a REST call) and the informers' handler dispatch, both beside I/O.
- **Binding:** once per T and process, at the first call: a static constructor, one `IGoMethodSet` lookup per method.

### 11.5 Equality: comparable beside methods

gentype's `obj == *new(C)` compares C values. T stays the BOX under every witness: no proxy and no copy, so `==` on a
pointer T compares the `ж<E>` boxes by reference, which is Go's pointer equality. The witness supplies methods only and
takes no part in a comparison. The probe's Applier carries `named` (comparable beside `GetName`) and prints
`<nil> a true false`: the nil arm, the method through Dyn, the same pointer equal, an equal pointee at a different
pointer unequal; Go prints the same.

### 11.6 Native AOT and trimming

- **No run-time generic instantiation.** Every `IΔshapeDyn<ж<E>>` a program uses is named in its source, so the AOT
  compiler sees it. The binder reads `typeof(T)`'s generic arguments (metadata only) and calls compiled arms through the
  `IGoMethodSet` slot of E's zero value; no `MakeGenericType`, no `Reflection.Emit`, no expression compile. The probe
  calls `RuntimeHelpers.GetUninitializedObject` itself; a cut routes through golib's existing path instead,
  `GoReflect.GeneratedMethodSet` over `GoTypeOps.Uninitialized`, with the trim suppressions `AdapterBinder` already
  relies on, and adds no new site.
- **Trimming.** Converted programs publish with a partial trim, which keeps every method of a constructed type, so the
  arms survive wherever E is constructed (go2cs-gen's MethodSet notes, +2.59 MB measured on a fmt-only program).
- **Failure is loud, but in the probe not as a Go panic.** A T with no arm for a method of I (no generated method set,
  or a signature past every delegate family) never binds a wrong method. The probe binds in a static readonly
  initializer, so the failure surfaces as `TypeInitializationException` at the first call and at every later one, which
  `recover()` does not see as a Go panic. A cut binds lazily at the first call and panics with a Go runtime error
  naming T and the method.
- **Not measured:** an AOT publish of the probe. That is owed by a cut, as the AOT-assert seats did.

### 11.7 Visual parity

The probe's y.cs (`cross-assembly/cs/y/y.cs`), written as the converter would emit it:

```csharp
x.Store<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>> s = default;
s.Add(Ꮡ(new z.Cfg(Name: Ꮡa)));
x.Applier<ж<z.Cfg>, x.namedΔshapeDyn<ж<z.Cfg>>> ap = default;
```

That is one more type argument than Go (`x.Store[*z.Cfg]`), the same shape a pair site has
(`FilteringHandler<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>`), and the name says the binding is dynamic. The
generic bodies do not change: `TΔObject.GetName(t)` reads the same under either witness.

### 11.8 Selection must widen (owed by stage 2, not by Dyn alone)

Dyn only helps where the declaration already takes a witness parameter. Today a package selects a declaration only
when it instantiates it with a pointer itself: in the repro, `Applier[C named]` converted as `Applier<C>` (no witness)
until x gained its own `Applier[*local]`, then as `Applier<C, CΔnamed>`. gentype instantiates none of its clients, so
stage 2 must select EXPORTED declarations whose methods call T's from the declaration alone, as section 2 first stated.
That changes the C# arity of such declarations wherever they are exported, and so does 11.3's open-T propagation for
every declaration that carries one of them over its own type parameter. Both owe a std census before any cut (section 9
counts gen's Ptr and Array as std's kept set; neither the widened nor the propagated count is measured).

### 11.9 The falsifier

`data/shape-witness-scout/cross-assembly/` holds the smallest repro. Each package is its own assembly, which is the
boundary that matters: x declares `named` (unexported, comparable beside `GetName`), `Applier[C named]`, `Object` and
`Store[T Object]`, and instantiates both with its own pointer; z declares `Cfg` with a pointer method; y instantiates
`Store` and `Applier` with `*z.Cfg` and sees both. x also declares an exported `L` and instantiates `Store[*L]`, so x
places `LжObjectΔshape`. w holds `x.Store[T]` over its own T (`Cache[T x.Object]`), and v closes it over `*z.Cfg` and
over `*x.L`, then asserts the carrier back to `x.Store[*x.L]`. Go prints `<nil> a true false [a b] true [l]` and
`[a] [L] true`.

| placement | x emits | y emits | result |
|---|---|---|---|
| section 9, E's assembly | - | - | none: z cannot see x |
| section 9, I's assembly | - | - | none: x cannot name `z.Cfg` |
| at the use site (y) | - | `CfgжObjectΔshape` in y | forbidden by MUST-FIX 2: every instantiating assembly would mint its own |
| converter at 9bb53811a1 | `Applier<C, CΔnamed>`, `Store<T, TΔObject>`, pairs for `*local` and `*L` | nothing | y refused: GO2CS2013 x6 (Store, Applier; `readings/refusal-at-9bb53811a1.txt`) |
| Dyn (this proposal) | + `namedΔshapeDyn<T>`, `ObjectΔshapeDyn<T>` | `Store<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>>`, `Applier<ж<z.Cfg>, x.namedΔshapeDyn<ж<z.Cfg>>>` | builds; prints `<nil> a true false [a b] true [l]`, equal to Go, at default tiering and `TieredCompilation=0` |

The open-T arm (w and v), at the fold tip 9bb53811a1:

| rule in w | w emits | v emits | result |
|---|---|---|---|
| converter at 9bb53811a1 | nothing | nothing | w and v refused: GO2CS2013 x2 each (`readings/refusal-open-t.txt`) |
| Dyn always (rejected) | `Cache<T>` holding `Store<T, ObjectΔshapeDyn<T>>` | `Cache<ж<x.L>>` | builds; prints `[a] [L] false`, NOT Go's `true` (`readings/arm-dyn-always.txt`) |
| propagate (11.3) | `Cache<T, TΔObject>` holding `Store<T, TΔObject>` | `Cache<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>>`, `Cache<ж<x.L>, x.LжObjectΔshape>` | builds; prints `[a] [L] true`, equal to Go |

A second arm (`go-arm2/`: x and y only, from before x gained `L`; z as above, and a main that prints y alone) drops
x's own `Applier[*local]` and y's Store. x then emits `Applier<C>` unselected, and y is refused GO2CS2005 with
gentype's text (`readings/refusal-unselected-applier.txt`: "a constraint that holds comparable beside methods is
carried by neither a GoImplement record nor a constraint proxy"). That is gentype's position exactly, and why 11.8 is
owed before Dyn can reach it.
