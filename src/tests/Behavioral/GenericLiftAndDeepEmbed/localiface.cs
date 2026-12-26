namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct gval<T> {
    internal T v;
}

internal static T Get<T>(this gval<T> g) { return g.v.ΔCopy(); }

internal static void Set<T>(this ref gval<T> g, T v) { global::go.golib.GoValueAssign.CopyInto(ref g.v, v); }

internal partial interface localIface_getter<T> /*dyn*/ {
    T Get();
}

internal static partial (bool, T) localIface<T>(T v) {
    localIface_getter<T> g = default;
    var isNil = g == nil;
    g = new gval<T>(v.ΔCopy());
    return (isNil, g.Get());
}

internal partial interface localIfaceSecond_setter<K, V> /*dyn*/ {
    void Set(V _);
}

internal static partial V localIfaceSecond<K, V>(K k, V v) {
    localIfaceSecond_setter<K, V> s = new gvalжlocalIfaceSecond_setter<K, V>(Ꮡ(new gval<V>()));
    s.Set(v);
    return s._<ж<gval<V>>>().Get();
}

internal partial interface localIfaceSecondValue_getter<K, V> /*dyn*/ {
    V Get();
}

internal static partial (V, V, bool) localIfaceSecondValue<K, V>(K k, V v) {
    localIfaceSecondValue_getter<K, V> g = new gvalᴠlocalIfaceSecondValue_getter<K, V>(new gval<V>(v.ΔCopy()));
    var (held, ok) = g._<gval<V>>(ᐧ);
    return (g.Get(), held.v.ΔCopy(), ok);
}

internal static void localIfaces() {
    var (n, a) = localIface<nint>(5);
    var (s, b) = localIface((@string)"s");
    fmt.Println("local interfaces", n, a, s, b, localIfaceSecond<nint, @string>(1, (@string)"x"));
    var (ᴛ1, ᴛ2, ᴛ3) = localIfaceSecondValue(true, 2.5D);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
}

} // end main_package
