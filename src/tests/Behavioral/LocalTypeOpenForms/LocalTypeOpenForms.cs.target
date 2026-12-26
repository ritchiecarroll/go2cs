namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct gval<T> {
    internal T v;
}

internal static T Get<T>(this ref gval<T> g) { return g.v.ΔCopy(); }
internal static void Set<T>(this ref gval<T> g, T t) { global::go.golib.GoValueAssign.CopyInto(ref g.v, t); }

internal partial interface embeds_accessor<T> /*dyn*/ {
    T Get();
    void Set(T _);
}

internal partial struct embeds_holder<T> /*dyn*/ {
    /*embed*/ internal embeds_accessor<T> accessor;
    internal nint n;
}

// Go method set entry for the promoted 'accessor.Get()' - provided ONLY by the embedded
// interface field in *embeds_holder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static T Get<T>(this embeds_holder<T> recvᴛ) => recvᴛ.accessor.Get();

// Go method set entry for the promoted 'accessor.Set()' - provided ONLY by the embedded
// interface field in *embeds_holder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static void Set<T>(this embeds_holder<T> recvᴛ, T arg1ᴛ) => recvᴛ.accessor.Set(arg1ᴛ);

internal static partial T embeds<T>(T t, T u) {
    u = u.ΔCopy();

    ref var h = ref heap<embeds_holder<T>>(new embeds_holder<T>(accessor: new gvalжembeds_accessor<T>(Ꮡ(new gval<T>(t.ΔCopy()))), n: 2), out var Ꮡh);
    embeds_accessor<T> a = h;
    fmt.Println((a.Get()).OrTypedNilOf(), (h.accessor.Get()).OrTypedNilOf(), h.n);
    h.accessor.Set(u);
    embeds_accessor<T> p = new embeds_holderжembeds_accessor<T>(Ꮡh);
    fmt.Println((a.Get()).OrTypedNilOf(), (p.Get()).OrTypedNilOf());
    return h.accessor.Get();
}

internal partial interface asserts_getter<T> /*dyn*/ {
    T Get();
}

internal partial struct asserts_holder<T> /*dyn*/ {
    /*embed*/ internal asserts_getter<T> getter;
}

// Go method set entry for the promoted 'getter.Get()' - provided ONLY by the embedded
// interface field in *asserts_holder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static T Get<T>(this asserts_holder<T> recvᴛ) => recvᴛ.getter.Get();

internal partial interface asserts_type<T> /*dyn*/ {
    void Set(T _Δp0);
}

internal static partial void asserts<T>(T t) {
    t = t.ΔCopy();

    any boxed = Ꮡ(new asserts_holder<T>(new gvalжasserts_getter<T>(Ꮡ(new gval<T>(t.ΔCopy())))));
    fmt.Println((boxed._<asserts_getter<T>>().Get()).OrTypedNilOf(), (boxed._<asserts_getter<T>>().Get()).OrTypedNilOf());
    var (_, sets) = boxed._<asserts_type<T>>(ᐧ);
    any direct = Ꮡ(new gval<T>(t.ΔCopy()));
    var (_, directSets) = direct._<asserts_type<T>>(ᐧ);
    fmt.Println(sets, directSets);
}

internal partial struct fields_pair<K> /*dyn*/ {
    public K L, R;
}

internal static (K, bool) fields<K>(K k, K other) {
    other = other.ΔCopy();

    ref var o = ref heap<fields_pair<K>>(new fields_pair<K>(L: k.ΔCopy(), R: golib.GoTypeArgZero.Of<K>()), out var Ꮡo);
    var p = Ꮡo;
    global::go.golib.GoValueAssign.CopyInto(ref p.R, other);
    var q = p.ᏑL;
    global::go.golib.GoValueAssign.CopyInto(ref q.ValueSlot, other);
    return (o.L.ΔCopy(), AreEqual(o.L, o.R));
}

internal partial struct counts_cell<N> /*dyn*/ {
    public N ΔN;
}

internal static N counts<N>(N n)
    where N : /* ~int | ~int64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    ref var c = ref heap<counts_cell<N>>(new counts_cell<N>(ΔN: n), out var Ꮡc);
    var p = Ꮡc;
    p.ΔN++;
    p.ΔN += builtin.ConvertToType<N>(2);
    return c.ΔN;
}

internal static void main() {
    fmt.Println(embeds((@string)"a", (@string)"b"), embeds<nint>(1, 2));
    asserts((@string)"s");
    asserts(1.5D);
    var (ᴛ1, ᴛ2) = fields((@string)"k", (@string)"o");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = fields<nint>(3, 4);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(counts<nint>(4), counts((int64)5));
}

} // end main_package
