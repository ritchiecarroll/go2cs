global using Named = go.ForeignGenericEmbedMethods.lib_package.Gen<double>;

namespace go.ForeignGenericEmbedMethods;

using fmt = fmt_package;

partial class lib_package {

partial struct Gen<T> {
    public @string Name;
    public T Val;
}

internal static @string Get⁔<T>(/*this*/ Gen<T> g) { return "get "u8 + g.Name; }
internal static T Value⁔<T>(/*this*/ Gen<T> g) { return g.Val.ΔCopy(); }

internal static (T, error) With⁔<T>(/*this*/ Gen<T> g, T v, nint n) {
    v = v.ΔCopy();

    return (v, fmt.Errorf("e%d"u8, n));
}

internal static Gen<T> Self⁔<T>(/*this*/ Gen<T> g) {
    g = g.ΔClone();

    return g;
}

internal static @string Tag⁔<T>(/*this*/ ref Gen<T> g) { return "tag "u8 + g.Name; }

internal static ж<Gen<T>> Put⁔<T>(/*this*/ ж<Gen<T>> Ꮡg, T v) {
    ref var g = ref Ꮡg.DerefOrNull();

    assign(ref g.Val, v);
    return Ꮡg;
}

internal static partial void Each⁔<T>(/*this*/ ref Gen<T> g, Action<T> f) { f(g.Val); }

internal static nint Join⁔<T>(/*this*/ Gen<T> g, params variadic<T> xsʗp) {
    var xs = xsʗp.sslice();

    return len(xs);
}

partial struct Two<K, V> {
    public map<K, V> M;
}

internal static nint Len⁔<K, V>(/*this*/ Two<K, V> t) { return len(t.M); }
internal static V At⁔<K, V>(/*this*/ Two<K, V> t, K k) { return t.M[k, builtin.GoZero<V>].ΔCopy(); }

internal static void Add⁔<K, V>(/*this*/ ref Two<K, V> t, K k, V v) {
    k = k.ΔCopy();

    t.M[k] = v.ΔCopy();
}

partial struct S {
    public nint A;
}
partial struct Outer {
    /*embed*/ public Gen<@string> Gen;
}
partial struct Ptr {
    /*embed*/ public ж<Gen<nint>> Gen;
}
partial struct Both {
    /*embed*/ public Gen<S> Gen;
    /*embed*/ public Two<@string, slice<nint>> Two;
}
partial struct Deep {
    /*embed*/ public Outer Outer;
}
partial struct Open<T> {
    /*embed*/ public Gen<T> Gen;
}
partial struct hidden {
    /*embed*/ public Gen<bool> Gen;
}
partial struct Over {
    /*embed*/ internal hidden hidden;
}

partial struct Alias {
    /*embed*/ public Named Named;
}

} // end lib_package
