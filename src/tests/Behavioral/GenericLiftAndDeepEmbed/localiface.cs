namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct gval<T> {
    internal T v;
}

internal static T Get<T>(this gval<T> g) { return g.v.ΔCopy(); }

internal static void Set<T>(this ref gval<T> g, T v) { g.v = v.ΔCopy(); }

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

internal static void localIfaces() {
    var (n, a) = localIface<nint>(5);
    var (s, b) = localIface((@string)"s");
    fmt.Println("local interfaces", n, a, s, b, localIfaceSecond<nint, @string>(1, (@string)"x"));
}

} // end main_package
