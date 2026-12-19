namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial interface localEmbeds_getter<T> /*dyn*/ {
    T Get();
}

internal partial interface localEmbeds_setter<T> /*dyn*/ {
    void Set(T _Δp0);
}

internal partial interface localEmbeds_both<T> /*dyn*/ :
    localEmbeds_getter<T>,
    localEmbeds_setter<T>
{
}

internal static partial (bool, T) localEmbeds<T>(any x, T v) {
    var (_, ok) = x._<localEmbeds_both<T>>(ᐧ);
    localEmbeds_both<T> held = new gvalжlocalEmbeds_both<T>(Ꮡ(new gval<T>()));
    held.Set(v);
    return (ok, held.Get());
}

partial interface peeker<T> {
    T Get();
}

partial struct label /*@string*/;

internal static @string String(this label l) { return "label "u8 + ((@string)l); }

internal partial interface localWrapped_getter<T> /*dyn*/ {
    T Get();
}

internal partial struct localWrapped_wrap<T> /*dyn*/ {
    /*embed*/ internal gval<T> gval;
}

internal partial struct localWrapped_tagged<T> /*dyn*/ {
    /*embed*/ internal label label;
    internal T v;
}

internal static partial (T, T, T, @string) localWrapped<T>(T v) {
    localWrapped_getter<T> c = new localWrapped_wrap<T>(new gval<T>(v.ΔCopy()));
    peeker<T> d = new localWrapped_wrap<T>(new gval<T>(v.ΔCopy()));
    localWrapped_getter<T> e = new localWrapped_wrapжlocalWrapped_getter<T>(Ꮡ(new localWrapped_wrap<T>(new gval<T>(v.ΔCopy()))));
    fmt.Stringer s = new localWrapped_tagged<T>((@string)"t", v.ΔCopy());
    return (c.Get(), d.Get(), e.Get(), s.String());
}

internal partial struct fieldThroughLocal_inner<K> /*dyn*/ {
    internal K x;
}

internal partial struct fieldThroughLocal_outer<K> /*dyn*/ {
    public nint ΔK;
    internal fieldThroughLocal_inner<K> @in;
}

internal static (nint, K) fieldThroughLocal<K>(K k) {
    var o = new fieldThroughLocal_outer<K>(ΔK: 1, @in: new fieldThroughLocal_inner<K>(k.ΔCopy()));
    o.ΔK++;
    return (o.ΔK, o.@in.x.ΔCopy());
}

internal static void localEmbedded() {
    var (ok, a) = localEmbeds<nint>(Ꮡ(new gval<nint>()), 7);
    var (no, b) = localEmbeds((@string)"s", (@string)"t");
    var (c, d, e, s) = localWrapped<nint>(5);
    var (f, g, h, t) = localWrapped((@string)"w");
    fmt.Println("local embedded interfaces", ok, a, no, b, c, d, e, s, f, g, h, t);
    var (n, k) = fieldThroughLocal((@string)"k");
    var (m, j) = fieldThroughLocal<nint>(9);
    fmt.Println("field named like a parameter", n, k, m, j);
}

} // end main_package
