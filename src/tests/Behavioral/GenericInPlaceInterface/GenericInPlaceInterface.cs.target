namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void main() {
    fields();
    parameters();
    between();
    back();
    pairs();
    inferred();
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
    var o = new held<nint>(src: h.src);
    fmt.Println(AreEqual(o.src, h.src));
    var q = made();
    h.src = q;
    fmt.Println(h.src.Get(), AreEqual(h.src, q), read<nint>(made_R0ᴠread_s.ᐧFrom(q)));
}

internal partial interface made_R0 /*dyn*/ {
    new nint Get();
}

internal static made_R0 made() { return new intsжmade_R0(Ꮡ(new ints(14))); }

internal static partial void back() {
    var h = new held<nint>(src: new intsжheld_src(Ꮡ(new ints(15))));
    made_R0 q = held_srcᴠmade_R0.ᐧFrom(h.src);
    var b = new box(src: held_srcᴠmade_R0.ᐧFrom(h.src));
    fmt.Println(q.Get(), b.src.Get(), AreEqual(q, h.src), take(held_srcᴠmade_R0.ᐧFrom(h.src)), again(h).Get());
    var list = slice<made_R0>([held_srcᴠmade_R0.ᐧFrom(h.src), q]);
    var named = new map<@string, made_R0>{["a"] = held_srcᴠmade_R0.ᐧFrom(h.src)};
    fmt.Println(AreEqual(list[0], list[1]), named["a"].Get());
    var several = slice<held<nint>>([new(src: q), new(q), new(new intsжheld_src(Ꮡ(new ints(16))))]);
    fmt.Println(several[0].src.Get(), AreEqual(several[1].src, q), several[2].src.Get());
}


partial struct box {
    internal made_R0 src;
}

internal static partial nint take(made_R0 x) { return x.Get(); }

internal partial interface again_R0<T> /*dyn*/ {
    T Get();
}

internal static again_R0<T> again<T>(held<T> h) { return held_srcᴠagain_R0<T>.ᐧFrom(h.src); }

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
partial interface made_R0 : held_src<nint> {}
partial interface local_source : held_src<@string> {}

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

internal static partial void inferred() {
    fmt.Println(read<nint>(new intsжread_s(Ꮡ(new ints(21)))), read<@string>(new value<@string>("r")), read<bool>(new counterжread_s<bool>(Ꮡ(new counter<bool>(true)))));
    var h = new held<@string>(src: new value<@string>("s"));
    fmt.Println(read<@string>(held_srcᴠread_s<@string>.ᐧFrom(h.src)), again(h).Get(), h.read(), readHeld(new held<nint>(src: new intsжheld_src(Ꮡ(new ints(22))))));
    fmt.Println(readAll(slice<nint>([3]), new intsжreadAll_s(Ꮡ(new ints(23)))), local(), inner<nint>(24), inner((@string)"t"));
}

internal static partial T read⁔<T>(/*this*/ held<T> h) { return read<T>(held_srcᴠread_s<T>.ᐧFrom(h.src)); }

internal static partial T readHeld<T>(held<T> h) { return read<T>(held_srcᴠread_s<T>.ᐧFrom(h.src)); }

internal partial interface local_source /*dyn*/ {
    new @string Get();
}

internal static @string local() {
    local_source s = new valueᴠlocal_source(new value<@string>("u"));
    return read<@string>(local_sourceᴠread_s.ᐧFrom(s)) + read<@string>(local_sourceᴠread_s.ᐧFrom(s));
}

internal static T inner<T>(T v)
    where T : /* int | string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return read<T>(held_srcᴠread_s<T>.ᐧFrom(wrap<T>(v).src)) + read<T>(new value<T>(v)); }

} // end main_package
