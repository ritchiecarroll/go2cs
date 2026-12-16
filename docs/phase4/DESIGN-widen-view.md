# A widened `[]*T` that shares the caller's storage (GO2CS2006 residual, cure (c))

> Design note for G to review after T38. No code is cut (COORD, 2026-12-16 21:20Z). Branch
> `claude/c1-widen-view-design`, base master `2fee9c02ae`. The defect and its refusals are cut A,
> `claude/c1-variadic-cs0311` at `52f8283b0a` (base `a07c4dd647`). Every golib and go2cs-gen claim below
> names the file and line it was read from at `a07c4dd647`.

## 1. The defect this would cure

A generic callee constrained by a method-set interface, called with a `[]*T` argument, receives a
**copy** of the slice in C#:

```go
func Apply[T Namer](xs []T, f func()) string { f(); return xs[0].Name() }
items := []*Item{x}
Apply(items, func() { items[0] = z })   // Go prints z; C# printed x at a07c4dd647
```

The converter emits `builtin.widen(items, e => new ItemжNamerᴾ(e))`. `widen`
(`src/core/golib/builtin.cs:4226`) allocates a new `TWide[]` and projects each element into it. The callee's
slice is therefore not the caller's slice. Writes on either side during the call are invisible to the other
side, and so is an `append` within capacity.

Cut A refuses, by name (GO2CS2006), every widened site where the copy can be observed **from the callee's
own body**:

- the callee writes the slice;
- the callee keeps it past the call (in a closure or a go statement);
- a defer or go statement runs the call;
- the callee calls a func-typed parameter, or a method of an interface- or type-parameter-typed
  parameter, before a later read of the slice.

What it cannot refuse without refusing every widened site is a write made during the call **through code the
callee reaches indirectly**:

- a callback handed on to another function (`go/ast` `walkList` → `Walk` → `v.Visit`);
- a callback captured inside a struct argument (class B, `sortedNames(items, cmp)`,
  `NonSelfConstraintSliceArg:78,81`);
- a package variable;
- an element's own method;
- another goroutine.

That residual is disclosed in `docs/KnownIssues.md`, in the entry "A generic callee can miss a write made
to a widened `[]*T` during the call". Measured at `a07c4dd647`:

| Population | Widened slice sites | Reach the residual |
|---|---|---|
| std, 5 targets | 4, all `go/ast` `walkList` | 4, all read-only today |
| client-go `tools/cache` | 0 | 0 |
| behavioral | 12 | 2 (class B) |

The cure is to stop copying. **The callee's slice must be the caller's slice under another element name.**

## 2. What the representation allows

`slice<T>` (`src/core/golib/slice.cs:282`) is a readonly struct over `T[] m_array` plus `m_low`,
`m_length`, `m_capacity` and `m_nativeBase`. Its indexers return `ref T` (`slice.cs:840`, `:900`, `:927`),
and much of golib works on `ToSpan()`.

That rules out a **projection view**, meaning a slice mode that reads `src[i]` and converts on each access.
There is no `T` in memory to return a `ref` to. Adding such a mode would also add a branch to every indexer
and every span path in the runtime. The aliased slice has to be a real `slice<TProxy>` over a real array.

For that array to be the caller's `ж<Item>[]`, a `TProxy` slot must have the same representation as a
`ж<Item>` slot.

**Today it does not.** The proxy is a class:

- `ItemжNamerᴾ` is a `sealed class` holding one `ж<E> m_box` (`ConstraintProxyImplTemplate.cs:43-45`).
- The generic form is a `sealed class …<E>` (`GenericConstraintProxyImplTemplate.cs:52`).
- The pointer adapter used on the constraint route is also a class (`AdapterImplTemplate.cs`, e.g.
  `IdentжNode`).

A slot of a class proxy holds a reference to a proxy object, not to the box, so the caller's array cannot be
read as an array of proxies.

**As a struct with that one field, it would.** `struct ItemжNamerᴾ { ж<Item> m_box; }` is one object
reference wide, and its only field is a reference. A `ж<Item>[]` slot and an `ItemжNamerᴾ[]` slot then hold
identical bits.

## 3. The proposal

### 3.1 go2cs-gen: the constraint proxy becomes a one-field struct

`ConstraintProxyImplTemplate` and `GenericConstraintProxyImplTemplate` emit
the proxy as a `readonly struct` with exactly one instance field, `ж<E> m_box`. Registration stays static.

The template's nil handling moves from the constructor into the read. The class constructor maps a null box
to `ж<E>.NilBox` so the proxy keeps the dynamic type `*T`. A punned slot never runs a constructor, so `Box`
and the forwarders must normalize on read:

```csharp
private ж<E> box => m_box ?? ж<E>.NilBox;
```

`default(proxy)` stays Go's zero value of the type parameter, a nil `*T`. It already is today, as a null
proxy.

The conversion operators lose their `proxy is null` arm. `Equals` and `GetHashCode` stay
pointer-identity, as today.

### 3.2 golib: an aliasing widen for one-reference struct proxies

A new internal primitive sits beside `AliasOfElement` (`slice.cs:573`), which already re-spells a slice's
backing with `Unsafe.As<T[]>(source.m_array)` for one-byte value elements (the `reflect.Bytes` bridge):

```csharp
internal static slice<TProxy> AliasAsProxy<TBox>(in slice<TBox>) where TBox : class
```

- It carries `m_array`, `m_low`, `m_length` and `m_capacity` across unchanged.
- A nil source stays nil, and an empty non-nil source stays empty and non-nil, as `widen` already preserves.
- A native-backed source cannot occur: native windows exist only for unmanaged elements, and `ж<T>` is a
  class.

The converter emits it in place of `builtin.widen` on the proxy route. `widen` itself is unchanged and keeps
its other users: the string ↔ defined-byte conversion, where Go copies too, and the func-result
projections.

### 3.3 Why the pun is sound, and where it is not

`AliasOfElement`'s remarks (`slice.cs:548-570`) state the argument, and it carries over with one change.

**What carries over.** Every access golib makes through a `slice<T>` addresses the data from the static
element type and the array's own length:

- element load and store;
- `ToSpan`;
- `copy`'s identical-element arm (`builtin.cs:1098-1124`), a span copy.

`Span<T>`'s array constructor skips its covariance check when `T` is a value type.

**The one change: the elements hold managed references.** `AliasOfElement` requires that they hold none.
Here the garbage collector scans the array through the object's real method table, `ж<Item>[]`, which marks
every slot as a reference. The struct view stores exactly one reference per slot at the same stride, so what
the GC sees and what the code writes agree.

The write barrier also agrees. A struct store of a reference-containing `T` goes through the same barriered
copy as a reference store.

The struct must hold that one field and nothing else, or both arguments fail. That is the guard in §3.4.

**What the pun does not survive** is a runtime type test on the array **object**:

- `backing.GetType() == typeof(T[])` in `IGoReflectSlice.ReflectRebase` (`slice.cs:216`);
- `array is T[]` in `slice<T>.From` (`slice.cs:1772`);
- `Array.Copy`'s element-type check, which `copy`'s assignable-but-distinct arm uses (`builtin.cs:1145`).

Go's `copy` requires identical element types, so converted code reaches the identical arm, not that one.
But reflect over the punned slice in the callee (`reflect.ValueOf(xs)`) can reach the array object. **A
census of every golib site that type-tests or `GetType()`s a slice backing is owed before the cut**
(question Q3).

The punned array also lives on after the call: the callee can append within capacity, or keep the slice.
Such tests then meet it outside the call as well.

### 3.4 The layout guard

The pun is only sound for a struct whose sole instance field is one object reference.

go2cs-gen emits that struct and could stamp it, for example `[GoAliasableProxy(typeof(ж<E>))]`. golib checks
once per proxy type, in a static readonly field the JIT folds:

- `Unsafe.SizeOf<TProxy>() == IntPtr.Size`;
- `!typeof(TProxy).IsClass`;
- exactly one instance field, of type `TBox`.

If the check fails, the primitive refuses by name. It does not fall back to a copy, because a silent fallback
brings the residual back with no diagnostic.

### 3.5 What retires

On the proxy route, the callee's slice is then the caller's slice: same backing, same window, and an
`append` within capacity shared. Go's behavior follows for:

- writes on either side, through any path, during the call (the whole residual);
- the slice kept past the call;
- defer and go calls.

So the four GO2CS2006 refusal classes from cut A retire for that route, and so does the KnownIssues entry.
The repro row `VariadicConstraintProxy` and the refused fixtures become ALLOWED fixtures that print Go's
output.

Allocation also matches Go. Today a widened site allocates one array **and one proxy object per element**,
which `widen`'s own comment counts as one object above Go. The pun allocates nothing. Proxy reads in the
callee are struct copies.

### 3.6 The constraint route

`go/ast`'s `walkList[N Node](v Visitor, list []N)` is reached on the constraint route, with the pointer
adapter `IdentжNode` as the type argument, not on the proxy route. The pointer adapter is a class, and it is
also the type of a non-generic interface value (`var n Node = &Ident{}`), so it cannot become a struct
without moving every interface boxing onto a boxed struct.

**Option R1.** The converter instantiates the generic with the struct `ᴾ` proxy at every widened slice site,
on the constraint route too. The pointer adapter stays the interface-value type.

- This makes the two routes one route for slices. The `ᴾ` proxy and the pointer adapter already coexist for
  one (element, interface) pair (`ImplementGenerator.cs:2579` comment).
- Cost: a second instantiation of the generic where a package uses both shapes.

**Option R2.** Leave the constraint route copying and keep GO2CS2006 there.

- `walkList` stays refused-or-disclosed.

I recommend R1. Otherwise the cure misses the only std population the census found.

## 4. Costs

- **Generic code is no longer shared.** A reference-type argument shares one canonical JIT body. A struct
  argument gets its own body per proxy type. That is more code, and the body is devirtualized: constrained
  calls on a struct `T` bind directly instead of through interface dispatch.
- **Boxing.** `any(v)` in the callee boxes the struct proxy. Today it passes the proxy reference. Whether this
  allocates more depends on how often callees convert elements to interfaces, and that is unmeasured.
  The boxed value still implements `IжAdapter`, so assertion back to `*T` is unchanged.
- **go2cs-gen.** Every `proxy is null` and reference-identity use in the two templates changes. The behavioral
  goldens of every proxy-route row move. That is a regen footprint for a three-target two-seeded census
  before the cut.

## 5. Open questions for G

- **Q1.** Is a reference-containing `Unsafe.As` array pun acceptable in golib, with the §3.4 guard, given
  that `AliasOfElement` is the only precedent and that its precondition excludes references? It holds on
  CoreCLR's GC and type loader. NativeAOT needs its own confirming probe.
- **Q2.** R1 or R2 for the constraint route (§3.6)?
- **Q3.** The census of array-object type tests (§3.3). Is `ReflectRebase` refusing a punned backing
  (returning null) acceptable, or must reflect see the slice as `[]T` with `T` the proxy? In Go, reflect sees
  `[]T` in the callee with `T` the type argument, `*Item`. Neither C# reading is exactly that today.
- **Q4.** Should the guard refuse at run time, or should go2cs-gen refuse at build time when it cannot emit
  the struct form (for example, a proxy that would need a second field)?
- **Q5.** Should value-element widening (`[]Item` with value methods) join this scope? It does not widen
  today. The type argument is the struct itself, so I believe it is out of scope, but confirm.

## 6. What is measured and what is not

- **Measured:** the residual population (§1, at `a07c4dd647`) and the np10 probe (6 shapes silent at base, all
  refused by name at `52f8283b0a`).
- **Read, not run:** every golib and go2cs-gen line cited above.
- **Not measured:**
  - the pun itself (no probe has been written; this note cuts no code);
  - the boxing cost (§4);
  - the regen footprint of the struct proxy;
  - the NativeAOT behavior (Q1).

The first code step after review is a golib-only probe:

- a `ж<Item>[]` punned as a one-field struct array;
- a GC stress loop that writes on both sides;
- a NativeAOT publish of the same probe.

It is run before any converter or generator change.
