# DESIGN: a type switch that pays per arm taken, not per arm tested

> **STATUS: OPEN (G), 2026-11-29. A design note with sizings; no cut. P3 reads after .5 seats.**
> Asked by COORD 2026-11-29 from i9's JIT frames on PerfAotNodeSwitch (17x Go). Source read at master `ca3af91e62`.
> The frames and i9's A/B are i9's; nothing here is re-measured.

## 1. The three costs i9 found

`switch v := n.(type) { case *Paren: … }` converts to `switch (n.type()) { case ж<Paren> v: … }`.

1. **The operand, `builtin.type(object)` (29% total; `IsInstanceOfInterface` 26%).** One `IGoAdapter` probe gates
   the adapter path. An adapter then pays `IInterfaceAdapter` (a failing probe for a pointer adapter) and
   `IжAdapter`. Each interface test walks the object type's interface map, about 3 ns failing (golib's own note on
   `IGoAdapter`). i9's A/B, probing `IжAdapter` first: -31%, but every non-adapter value pays one more failing probe.
2. **The arms (16%).** C# compiles the pattern switch to one type test per arm, in order. `ж<T>` is not sealed: a
   pointer's runtime box is `StandardBox<T>`, `SlottedStandardBox<T>`, `FieldRefBox<T>` or `NativeBox<T>`. So each
   failing `case ж<X>` walks that box's parent chain. A switch over an AST's node kinds pays that walk once per arm
   tested before the one taken.
3. **The embedded field's view (8.6%, `viewOfSlow`).** `x.of(Paren.ᏑNode).@base()` asks the box for its cached view
   of field `Node`. The hit path is inlined, but a box minted before the first view request of its type is not
   slotted (the lazy flip in `tryFindView`), so its views live in the weak table. A tree built before it is walked
   is exactly that: every lookup goes to the slow path.

## 2. The operand: an adapter base class, not a reordered probe

Every generated adapter is a `sealed class … : <interface>, IжAdapter` (or `IInterfaceAdapter`, `IValueAdapter`)
deriving from `object` (`AdapterImplTemplate.cs:87`, `InterfaceAdapterImplTemplate.cs:39`, the two constraint-proxy
templates). Give them a golib base class instead:

```csharp
public abstract class GoAdapter : IGoAdapter
{
    public abstract object? GoDynamicValue { get; }   // the box, the wrapped value, or (interface adapter) its own unwrap
}

public static object type(this object target)
{
    if (target is GoAdapter adapter)                  // one class test; a nil *T's adapter keeps today's answer
        target = adapter.GoDynamicValue ?? target;

    return target is string str ? new @string(str) : target;
}
```

A failing CLASS test costs a parent-chain walk of two to four loads, against about 3 ns for a failing interface test.
That makes this cheaper than today for non-adapter values, not dearer. A pointer adapter pays one class test and one
virtual call instead of three interface tests. The same base serves `_<T>` (type assert), `GoEqualityComparer` and
the reflect paths that probe the three interfaces today.

**Compatibility (why this is not .5).** go.* packages already on nuget.org carry adapters without the base. Tier 2
(docs/PublicSurface.md) is binary-stable within a Go minor, so golib must keep answering those adapters. Keeping the
interface probe as a fallback re-taxes every non-adapter value. So the change belongs at a break-floor move (the next
Go minor, or a declared floor move), when every go.* package is rebuilt with the base. Until then, i9's reorder is
the honest interim only if the owner accepts the non-adapter tax; G does not recommend it.

## 3. The arms: a per-site arm cache

Go's own compiler resolves a type switch by a type hash and, since Go 1.22, an interface switch through a per-site
cache (`runtime.interfaceSwitch`). The same here: per type-switch site, a small static cache from the operand's
runtime type to the arm index, filled by the existing pattern test on a miss:

```csharp
switch (ᴛTypeSwitch42.Arm(ᴛv = n.type())) {   // a reference compare on the last type, a small table behind it
    case 1: { var v = (ж<Paren>)ᴛv; … }
```

The cache is keyed by `GetType()`, so every box kind of `*Paren` lands in one arm. Interface cases (`case io.Reader`)
are correct to cache because their answer depends only on the dynamic type. `nil` and the untyped-nil cases stay
outside the cache.

**The cost is readability.** `case ж<Paren> v:` reads as Go does; an arm index does not. Proposal: the converter keeps
the pattern switch below a threshold of arms (about 4, to be set by the A/B), and emits the cached form above it,
with each `case` label kept as a comment. The owner rules on readability.

## 4. The embedded-base view

Two routes, by size:

- **(a) Slot eagerly where the generator knows views are taken.** A struct type with a generated field-view token
  (`Paren.ᏑNode`) is a view consumer by construction. The generator marks it, and `BoxShape<T>` starts it slotted,
  so every box of it is minted with its view slot and the lookup takes the inlined hit path. The cost is one slot
  per box, only for marked types. golib + generator, small. PerfFieldView must be re-measured, because seat #46 tuned
  the hit path against it.
- **(b) No view at all where the promoted method does not let the pointer escape.** When `base` has a `ref`-receiver
  form, `x.of(Paren.ᏑNode).@base()` can be `x.val.Node.@base()` with no view. That needs a converter route and the
  ref-lowering's own predicate (never a copy of it). It changes every promoted pointer-method call through an
  embedded value field, so it is corpus-wide. Larger.

## 5. Sizing

| Part | Owner | Size | .5? |
|:--|:--|:--|:--|
| 2, adapter base class | golib + generator | small to medium | No: it lands at a break-floor move (compatibility) |
| 3, per-site arm cache | converter | medium; corpus-wide emission; readability ruling | No |
| 4a, eager slots for marked types | golib + generator | small | Possible if PerfFieldView holds; G would still take it .6 |
| 4b, ref call through an embedded field | converter | medium; corpus-wide | No |

Gates for every part: PerfAotNodeSwitch, PerfIface, PerfIfaceCall, PerfIfaceShell(Churn), PerfFieldView, JIT and
AOT; behavioral `TypeSwitchNilPointer` and the adapter rows; GolibTests' adapter, assert and equality rows; CNR for
3 and 4b.
