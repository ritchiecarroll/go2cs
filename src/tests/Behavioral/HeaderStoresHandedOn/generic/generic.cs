namespace go.HeaderStoresHandedOn;

partial class generic_package {

public static void Set<T>(ж<T> p, T v) { assign(p, v); }
public static T /*old*/ SetIf<T>(ж<T> p, T v, bool ok) {
    T old = default!;

    old = p.ValueSlot.ΔCopy();
    if (ok) {
        assign(p, v);
    }
    return old;
}
public static void Swap<T>(ж<T> a, ж<T> b) { swap(a, b); }

public static void Zero<T>(ж<T> p) {
    T z = builtin.GoZero<T>();
    assign(p, z);
}

public static void Add<T>(ж<T> Ꮡp, T v)
    where T : /* int | float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var p = ref Ꮡp.DerefOrNull();

    p += v;
    p = p + v;
}

partial struct Holder<T> {
    public ж<T> P;
}

internal static void Set⁔<T>(/*this*/ Holder<T> h, T v) { assign(h.P, v); }
internal static void Put⁔<T>(/*this*/ ref Holder<T> h, T v) { assign(h.P, v); }
public static void Each<T>(slice<ж<T>> ps, T v) {
    v = v.ΔCopy();

    foreach (var (_, p) in range(ps)) {
        assign(p, v);
    }
}

public static Action Later<T>(ж<T> pʗp, T v) {
    v = v.ΔCopy();
    ref var p = ref heap(pʗp, out var Ꮡp);

    return [GoFunc("Later[...].func1")] () => {
        assign(Ꮡp.ValueSlot, v);
    };
}

public static bool Slot<T>(ж<T> p, T v) {
    if (AreEqual(p.ValueSlot, v)) {
        return false;
    }
    assign(p, v);
    return true;
}
public static void Ptr<T, P>(P p, T v)
    where P : /* ~*T */ ICorePointer<P, T>
{ assign((p?.Box), v); }

public static void Cloned<T>(ж<T> p, ж<T> Ꮡq) {
    ref var q = ref Ꮡq.DerefOrNull();

    assign(p, q);
}

public static void Last<T>(ж<T> p, slice<T> values) {
    foreach (var (_, vᴛ1) in range(values)) {
        assign(p, vᴛ1);

    }
}

public static bool /*ok*/ Receive<T>(ж<T> p, channel<T> c) {
    bool ok = default;

    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var pᴛ1, out ok): {
        assign(p, pᴛ1);
        break;
    }}
    return ok;
}

} // end generic_package
