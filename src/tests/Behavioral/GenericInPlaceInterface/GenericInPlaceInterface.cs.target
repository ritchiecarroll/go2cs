namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    fields();
    parameters();
    between();
    pairs();
}

internal static partial void fields() {
    ref var h = ref heap<held<nint>>((Ꮡ(new counter<nint>(5))).hold(), out var Ꮡh);
    fmt.Println(h.src.Get());
    (Ꮡ(new counter<nint>(6))).put(Ꮡh);
    fmt.Println(h.src.Get());
    h.src = new counterжheld_src<nint>(Ꮡ(new counter<nint>(7)));
    fmt.Println(h.src.Get());
    var k = new held<nint>(src: new intsжheld_src(Ꮡ(new ints(8))));
    fmt.Println(k.src.Get());
    k = new held<nint>(new intsжheld_src(Ꮡ(new ints(9))));
    fmt.Println(k.src.Get(), wrap<@string>((@string)"w").src.Get(), wrap<float64>(2.5D).src.Get());
    held<@string> none = default;
    fmt.Println(none.src == nil, k.src == nil);
    k.src._<ж<ints>>().n = 10;
    fmt.Println(k.src.Get());
    var (_, isValue) = wrap<@string>((@string)"w").src._<value<@string>>(ᐧ);
    var (_, isCounter) = wrap<@string>((@string)"w").src._<ж<counter<@string>>>(ᐧ);
    fmt.Println(isValue, isCounter);
}

internal static void parameters() {
    fmt.Println(read<nint>(new intsжread_s(Ꮡ(new ints(11)))), read<@string>(new counterжread_s<@string>(Ꮡ(new counter<@string>("p")))), read<@string>(new value<@string>("q")));
    fmt.Println(readAll<nint>(slice<nint>([1, 2]), new intsжreadAll_s(Ꮡ(new ints(12)))));
}

internal static partial void between() {
    var h = new held<nint>(src: new intsжheld_src(Ꮡ(new ints(13))));
    fmt.Println(read<nint>(held_srcᴠread_s<nint>.ᐧFrom(h.src)));
    getter<nint> g = held_srcᴠgetter<nint>.ᐧFrom(h.src);
    fmt.Println(g.Get());
    h.src = getterᴠheld_src<nint>.ᐧFrom(g);
    fmt.Println(h.src.Get(), AreEqual(h.src, g));
    any a = h.src;
    fmt.Println(a._<getter<nint>>().Get());
}

internal static partial void pairs() {
    var p = new pair<@string, nint>(conv: new table(new map<@string, nint>{["a"] = 1, ["b"] = 2}));
    var (v, ok) = p.conv.Lookup((@string)"b");
    fmt.Println(v, ok);
    (v, ok) = p.conv.Lookup((@string)"c");
    fmt.Println(v, ok);
    var q = swap<@string, nint>(p);
    var (ᴛ1, ᴛ2) = q.conv.Lookup(1);
    fmt.Println(ᴛ1, ᴛ2);
}

partial struct counter<T> {
    internal T v;
}

internal static T Get<T>(this ref counter<T> c) { return c.v.ΔCopy(); }

internal static held<T> hold<T>(this ж<counter<T>> Ꮡc) { return new held<T>(src: new counterжheld_src<T>(Ꮡc)); }

internal static void put<T>(this ж<counter<T>> Ꮡc, ж<held<T>> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    h.src = new counterжheld_src<T>(Ꮡc);
}

partial struct value<T> {
    internal T v;
}

internal static T Get<T>(this value<T> g) { return g.v.ΔCopy(); }

internal static held<U> wrap<U>(U u) { return new held<U>(src: new value<U>(u.ΔCopy())); }

partial struct ints {
    internal nint n;
}

internal static nint Get(this ref ints i) { return i.n; }

partial interface getter<T> {
    T Get();
}

partial interface held_src<T> /*dyn*/ {
    T Get();
}



partial struct held<T> {
    internal held_src<T> src;
}

internal partial interface read_s<T> /*dyn*/ {
    T Get();
}

internal static partial T read<T>(read_s<T> s) { return s.Get(); }

internal partial interface readAll_s<T> /*dyn*/ {
    T Get();
}

internal static partial slice<T> readAll<T>(slice<T> more, readAll_s<T> s) { return append(more, s.Get()); }

partial interface pair_conv<K, V> /*dyn*/ {
    (V, bool) Lookup(K _);
}


partial struct pair<K, V> {
    internal pair_conv<K, V> conv;
}

partial struct table /*map[@string, nint]*/;

internal static (nint, bool) Lookup(this table t, @string k) {
    var (v, ok) = t[k, ꟷ];
    return (v, ok);
}

partial struct inverse<K, V> {
    internal pair<K, V> of;
}

internal static partial (K, bool) Lookup<K, V>(this ref inverse<K, V> i, V v) {
    v = v.ΔCopy();

    K zero = builtin.GoZero<K>();
    var (got, ok) = i.of.conv.Lookup(zero);
    return (zero, !ok && !AreEqual(got, v));
}

internal static pair<V, K> swap<K, V>(pair<K, V> p) { return new pair<V, K>(conv: new inverseжpair_conv<K, V>(Ꮡ(new inverse<K, V>(p)))); }

} // end main_package
