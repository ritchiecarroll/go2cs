namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct one {
    internal nint n;
}

internal static nint Get(this one o) { return o.n; }

partial struct two<T> {
    internal nint n;
    internal T t;
}

internal static (nint, T) Both<T>(this ref two<T> o) { return (o.n, o.t.ΔCopy()); }

partial struct @base<K> {
    internal K k;
}

internal static K Key<K>(this @base<K> b) { return b.k.ΔCopy(); }

internal partial interface faces_getter<T, E> /*dyn*/ {
    E Get();
}

internal partial interface faces_both<T, E> /*dyn*/ {
    (E, T) Both();
}

internal static partial slice<any> faces<T>(T t) {
    faces_getter<T, nint> g = new oneᴠfaces_getter<T>(new one(3));
    ref var b = ref heap<faces_both<T, nint>>(out var Ꮡb);

    b = new twoжfaces_both<T>(Ꮡ(new two<T>(4, t.ΔCopy())));
    var (n, v) = b.Both();
    fmt.Println(g.Get(), n, (v).OrTypedNilOf());
    var (_, ok) = ((any)new one(5))._<faces_getter<T, nint>>(ᐧ);
    var (_, bad) = ((any)new one(5))._<faces_getter<T, @string>>(ᐧ);
    fmt.Println(ok, bad);
    return [Ꮡb, slice<faces_both<T, nint>>([b]), new map<@string, faces_both<T, nint>>{}];
}

internal partial struct embeds_inner<T> /*dyn*/ {
    internal T t;
}

internal partial struct embeds_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal embeds_inner<T> @in;
    internal array<K> arr = new(2);
    internal nint n;
}

internal static any embeds<T>(T t) {
    var w = new embeds_wrap<T, @string>(@base: new @base<@string>("key"), @in: new embeds_inner<T>(t.ΔCopy()), n: 2);
    w.arr[1] = "last";
    fmt.Println(w.Key(), w.k, (w.@in.t.ΔCopy()).OrTypedNilOf(), w.arr.Clone(), w.n);
    return w.ΔClone();
}

partial interface keyed<K> {
    K Key();
}

partial interface words {
    @string Key();
}

internal partial struct closed_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal nint n;
}

internal static partial void closed<T>(T t) {
    keyed<@string> k = new closed_wrap<T, @string>(new @base<@string>("closed"), 1);
    words w = new closed_wrapᴠwords<T>(new closed_wrap<T, @string>(new @base<@string>("words"), 2));
    var (_, ok) = ((any)new closed_wrap<T, nint>())._<words>(ᐧ);
    fmt.Println(k.Key(), w.Key(), k._<keyed<@string>, closed_wrap<T, @string>>().n, ok);
}

internal partial struct tagged_tag<T, K> /*dyn*/ {
    /*embed*/ internal label label;
    internal K k;
}

internal static fmt.Stringer tagged<T>(T t) {
    return new tagged_tag<T, nint>(new label("tag"), 4);
}

partial struct label {
    internal @string s;
}

internal static @string String(this label l) { return l.s; }

internal static @string name<T>(T v) { return fmt.Sprintf("%T"u8, new pair<T, slice<T>>(a: v.ΔCopy())); }

internal partial struct closures_box<T, K> /*dyn*/ {
    internal K k;
    internal T t;
}

internal static partial any closures<T>(T t) {
    t = t.ΔCopy();

    [GoFunc("closures[...].func1")] any f(nint n) {
        var p = Ꮡ(new closures_box<T, nint>(n, t.ΔCopy()));
        fmt.Println(name(p.Value), name(p));
        return p.Value.ΔClone();
    }
    return f(1);
}

internal partial struct two2_box<A, B, K, V> /*dyn*/ {
    internal K k;
    internal V v;
}

internal static any two2<A, B>() {
    return new two2_box<A, B, A, @string>(v: "v", k: golib.GoTypeArgZero.Of<A>());
}

internal partial struct shadow_loc<T> /*dyn*/ {
    internal T t;
}

internal partial struct shadow_gen<T, K> /*dyn*/ {
    internal shadow_loc<T> l;
}

internal static @string shadow<T>(T t) {
    return fmt.Sprintf("%T %T %T"u8, new shadow_gen<T, nint>(), new pair<shadow_loc<T>, shadow_gen<T, @string>>(), new pair<shadow_gen<T, shadow_loc<T>>, nint>());
}

internal partial struct plainLocals_loc /*dyn*/ {
    internal nint n;
}

internal partial struct plainLocals_unused /*dyn*/ {
}

internal partial struct plainLocals_locᴛ1 /*dyn*/ {
    internal @string s;
}

internal static partial void plainLocals() {
    {
        fmt.Printf("%T %T %T\n"u8, new plainLocals_locᴛ1(), new pair<plainLocals_locᴛ1, nint>(), slice<pair<ж<plainLocals_locᴛ1>, plainLocals_unused>>([]));
    }
    fmt.Printf("%T %T\n"u8, new plainLocals_loc(), new pair<map<@string, plainLocals_loc>, nint>());
    fmt.Println(reflect.TypeOf(new plainLocals_loc()).Name(), reflect.TypeOf(new pair<plainLocals_loc, nint>()).Name());
}

internal partial struct after_loc /*dyn*/ {
    internal nint n;
}

internal static void after() {
    fmt.Printf("%T %v\n"u8, new @base<after_loc>(), new @base<after_loc>());
}

internal partial interface getters_getter /*dyn*/ {
    nint Get();
}

internal static any getters() {
    return slice<getters_getter>([new one(6)]);
}

internal partial interface declared_type /*dyn*/ {
    nint Get();
}

internal partial interface declared_getter /*dyn*/ {
    nint Get();
}

internal static partial void declared() {
    var (_, unnamed) = getters()._<slice<declared_type>>(ᐧ);
    var (_, another) = getters()._<slice<declared_getter>>(ᐧ);
    declared_type g = new one(7);
    declared_getter h = declared_typeᴠdeclared_getter.ᐧFrom(g);
    var (_, back) = ((any)slice<declared_type>([declared_getterᴠdeclared_type.ᐧFrom(h)]))._<slice<declared_getter>>(ᐧ);
    fmt.Println(unnamed, another, back, h.Get(), AreEqual(h, g));
    fmt.Printf("%T %T\n"u8, getters(), slice<declared_type>([g]));
}

internal static partial void forms() {
    declared();
    var (x, y) = (faces<nint>(1), faces((@string)"s"));
    foreach (var i in range(len(x))) {
        var evalᴛ1 = reflect.TypeOf(x[i]);
        var evalᴛ2 = reflect.TypeOf(y[i]);
        fmt.Printf("%T %T %v\n"u8, x[i], y[i], AreEqual(evalᴛ1, evalᴛ2));
    }
    var (e1, e2) = (embeds<nint>(1), embeds(2.5D));
    fmt.Printf("%T %T %v %v\n"u8, e1, e2, e1, AreEqual(e1, e2));
    closed<nint>(1);
    var (t1, t2) = (tagged<nint>(1), tagged((@string)"s"));
    fmt.Printf("%T %T %v %v\n"u8, t1, t2, t1, AreEqual(t1, t2));
    var (c1, c2) = (closures<nint>(1), closures((@string)"s"));
    fmt.Printf("%T %T %v\n"u8, c1, c2, AreEqual(c1, c2));
    fmt.Printf("%T %T\n"u8, two2<nint, bool>(), two2<bool, nint>());
    fmt.Println(AreEqual(two2<nint, bool>(), two2<nint, @string>()), AreEqual(two2<nint, bool>(), two2<nint, bool>()));
    fmt.Println(shadow<nint>(1), shadow((@string)"s"));
    plainLocals();
    after();
    fmt.Println(reflect.TypeOf(e1).Name(), reflect.TypeOf(e1).PkgPath());
}

} // end main_package
