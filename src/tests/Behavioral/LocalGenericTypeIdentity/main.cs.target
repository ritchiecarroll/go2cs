namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct pair<A, B> {
    internal A a;
    internal B b;
}

internal partial struct boxOf_box<T, K> /*dyn*/ {
    internal K k;
}

internal static any boxOf<T>() {
    return new boxOf_box<T, nint>(1);
}

internal partial struct withOuter_box<T, K> /*dyn*/ {
    internal K k;
    internal T t;
    internal ж<withOuter_box<T, K>> next;
}

internal static (any, any) withOuter<T>(T t) {
    ref var b = ref heap<withOuter_box<T, @string>>(new withOuter_box<T, @string>(k: "k", t: t.ΔCopy()), out var Ꮡb);
    b.next = Ꮡ(new withOuter_box<T, @string>(k: "n", t: t.ΔCopy()));
    var bs = slice<withOuter_box<T, @string>>([b.ΔClone(), new(k: "x", t: golib.GoTypeArgZero.Of<T>())]);
    var m = new map<@string, withOuter_box<T, bool>>{["a"] = new(k: true, t: golib.GoTypeArgZero.Of<T>())};
    fmt.Println(b.k, (b.t.ΔCopy()).OrTypedNilOf(), b.next.k, len(bs), bs[1].k, m["a", builtin.GoZero<withOuter_box<T, bool>, T>].k, m["b", builtin.GoZero<withOuter_box<T, bool>, T>].k);
    return (b.ΔClone(), Ꮡb);
}

internal partial struct kinds_list<T, E> /*[]E*/;

internal partial struct kinds_dict<T, K, V> /*map[K, V]*/;

internal partial struct kinds_num<T, E> /*num:nint*/;

[GoLocalName("fn", Enclosing = 1)] internal delegate T kinds_fn<T, E>(E _);

internal partial interface kinds_iface<T, E> /*dyn*/ {
    (E, T) Get();
}

internal static slice<any> kinds<T>() {
    var l = new kinds_list<T, nint>(new nint[]{1, 2}.slice());
    l = append(l, (nint)3);
    var d = new kinds_dict<T, @string, T>(new map<@string, T>{});
    kinds_num<T, @string> n = (kinds_num<T, @string>)4;
    n++;
    kinds_fn<T, nint> f = [GoFunc("kinds[...].func1")] (nint _) => {
        T t = builtin.GoZero<T>();
        return t;
    };
    ref var i = ref heap<kinds_iface<T, nint>>(out var Ꮡi);
    return [l, d, n, (f).OrTypedNilFunc(), Ꮡi, new pair<kinds_list<T, nint>, T>(a: l, b: golib.GoTypeArgZero.Of<T>())];
}

partial struct holder<H> {
    internal H h;
}

internal partial struct local_box<H, K> /*dyn*/ {
    internal K k;
}

internal static any local<H>(this holder<H> h) {
    return new local_box<H, H>(h.h.ΔCopy());
}

internal partial struct zeroed_box<T, K> /*dyn*/ {
    internal K k;
}

internal static bool zeroed<T>(any v) {
    var (_, ok) = v._<zeroed_box<T, nint>>(ᐧ);
    switch (v.type()) {
    case zeroed_box<T, @string>: {
        return true;
    }
    case ж<zeroed_box<T, nint>>: {
        return true;
    }}

    return ok;
}

internal partial struct self_box<T, K> /*dyn*/ {
    internal K k;
}

internal static any self<T>(nint n) {
    if (n == 0) {
        return new self_box<T, nint>(7);
    }
    return self<T>(n - 1);
}

internal static void same(any a, any b) {
    fmt.Printf("%v %T %T\n"u8, AreEqual(reflect.TypeOf(a), reflect.TypeOf(b)), a, b);
}

internal partial struct plain_box<K> /*dyn*/ {
    internal K k;
}

internal static any plain() {
    return new plain_box<nint>(1);
}

internal static void main() {
    fmt.Println(AreEqual(boxOf<nint>(), boxOf<@string>()), AreEqual(boxOf<nint>(), boxOf<nint>()));
    same(boxOf<nint>(), boxOf<@string>());
    var (a, ap) = withOuter<nint>(1);
    var (b, bp) = withOuter((@string)"s");
    same(a, b);
    same(ap, bp);
    foreach (var (i, k) in range(kinds<nint>())) {
        same(k, kinds<@string>()[i]);
        same(k, kinds<nint>()[i]);
    }
    same(new holder<nint>(1).local(), new holder<@string>("a").local());
    fmt.Println(zeroed<nint>(boxOf<nint>()), AreEqual(self<nint>(0), self<nint>(1)), AreEqual(self<nint>(2), self<slice<nint>>(0)));
    same(plain(), plain());
    fmt.Printf("%v %+v\n"u8, boxOf<nint>(), plain());

    forms();
}

} // end main_package
