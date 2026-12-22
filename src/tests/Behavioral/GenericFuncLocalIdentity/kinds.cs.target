namespace go;

using errors = errors_package;
using fmt = fmt_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

partial struct @base {
    internal nint n;
}

internal static nint Get(this @base b) { return b.n; }
internal static void Set(this ref @base b, nint n) { b.n = n; }

partial interface getter {
    nint Get();
}
partial interface setter :
    getter
{
    void Set(nint _);
}

partial struct over<T> {
    internal T v;
}

internal partial struct kinds_sl<T> /*[]nint*/;

internal partial struct kinds_mp<T> /*map[@string, nint]*/;

internal partial struct kinds_ar<T> /*[3]nint*/;

internal partial struct kinds_ch<T> /*chan nint*/;

[GoLocalName("fn")] internal delegate nint kinds_fn<T>(nint _);

internal partial struct kinds_st<T> /*@string*/;

internal partial struct kinds_fl<T> /*num:float64*/;

internal partial struct kinds_bo<T> /*bool*/;

internal partial struct kinds_dt<T> /*num:int64*/;

internal partial struct kinds_tm<T> /*global::go.strings_package.Builder*/;

internal partial struct kinds_ov<T> /*over<nint>*/;

internal partial struct kinds_ot<T> /*over<T>*/;

internal partial struct kinds_pi /*ж<nint>*/;

internal partial struct kinds_nst<T> /*dyn*/ {
    internal kinds_sl<T> s;
    internal kinds_mp<T> m;
    internal ж<nst2<nint>> p;
}

internal partial struct kinds_inner<T> /*dyn*/ {
    /*embed*/ internal kinds_st<T> st;
}

internal partial struct kinds_chain<T> /*@string*/;

internal static slice<any> kinds<T>(T v) {
    v = v.ΔCopy();

    kinds_st<T> c = "const"u8;
    kinds_fl<T> k = 2.5;
    kinds_ar<T> a = default;
    a[1] = 4;
    var s = new kinds_sl<T>(new nint[]{1, 2}.slice());
    s = append(s, (nint)3);
    var m = new kinds_mp<T>(new map<@string, nint>{["a"] = 1});
    m["b"]++;
    var c1 = new kinds_ch<T>(1);
    c1.ᐸꟷ(5);
    var f = new kinds_fn<T>([GoFunc("kinds[...].func1")] (nint i) => i * 2);
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    Ꮡb.WriteString("x");
    ref var x = ref heap<nint>(7, out var Ꮡx);
    var p = new kinds_pi(Ꮡx);
    p.Value++;
    var n = new kinds_nst<T>(s: s, m: m);
    foreach (var (i, e) in range<nint>(s)) {
        n.s[i] = e * 2;
    }
    var evalᴛ1 = len(s);
    var evalᴛ2 = ᐸꟷ<nint>(c1);
    var evalᴛ3 = f(4);
    var evalᴛ4 = new kinds_ov<T>(new over<nint>(1));
    var evalᴛ5 = new kinds_ot<T>(new over<T>(v.ΔCopy()));
    var evalᴛ6 = len(n.s);
    var evalᴛ7 = n.p == nil;
    var evalᴛ8 = new kinds_inner<T>((@string)"q");
    var evalᴛ9 = new kinds_inner<T>((@string)"q") == new kinds_inner<T>((@string)"q");
    var evalᴛ10 = a == new kinds_ar<T>(new nint[]{0, 4, 0}.array());
    var evalᴛ11 = strings.ToUpper((@string)c);
    return slice<any>([a.Clone(), evalᴛ1, s[0], m["b"], evalᴛ2, evalᴛ3, c, k, (kinds_bo<T>)true, (kinds_dt<T>)(int64)time.Second, evalᴛ4, evalᴛ5, p.Value, evalᴛ6, evalᴛ7,
        evalᴛ8, evalᴛ9, (kinds_chain<T>)(@string)"z", evalᴛ10, ((kinds_st<T>)(@string)"a") + c, evalᴛ11, @new<kinds_tm<T>>() != nil]);
}

partial struct nst2<T> {
    internal T v;
}

internal partial struct impl_w<T> /*dyn*/ {
    /*embed*/ internal @base @base;
}

internal static getter impl<T>(nint n) {
    return new impl_w<T>(new @base(n));
}

internal partial struct implP_w<T> /*dyn*/ {
    /*embed*/ internal @base @base;
    internal slice<@string> extra;
}

internal static setter implP<T>(nint n) {
    var r = Ꮡ(new implP_w<T>(@base: new @base(n)));
    r.of(implP_w<T>.Ꮡbase).Set(r.Get() + 1);
    return new implP_wжsetter<T>(r);
}

internal partial struct typeOf_a<T> /*num:nint*/;

internal partial struct typeOf_b<T> /*dyn*/ {
    internal nint n;
}

internal static @string typeOf<T>(any v) {
    switch (v.type()) {
    case typeOf_a<T> x: {
        return fmt.Sprint("a", (nint)x);
    }
    case typeOf_b<T> x: {
        return fmt.Sprint("b", x.n);
    }
    case ж<typeOf_b<T>> x: {
        return fmt.Sprint("*b", x.n);
    }
    case slice<typeOf_b<T>> x: {
        return fmt.Sprint("[]b", len(x));
    }
    case null: {
        return typeOf<T>((typeOf_a<T>)3) + typeOf<T>(new typeOf_b<T>(4)) + typeOf<T>(Ꮡ(new typeOf_b<T>(5))) + typeOf<T>(slice<typeOf_b<T>>([new(1), new(2)]));
    }}
    return "other";
}

partial struct list<K, V> {
    internal slice<K> k;
    internal slice<V> v;
}

internal partial struct each_state<K, V> /*num:nint*/;

internal partial struct each_step<K, V> /*dyn*/ {
    internal nint at;
    internal each_state<K, V> st;
    internal map<each_state<K, V>, nint> all;
}

internal static nint each<K, V>(this ж<list<K, V>> Ꮡl, Action<K, V> f) { GoFrame ᒐ = default; try {
    ref var l = ref Ꮡl.DerefOrNull();

    each_state<K, V> idle = /* iota */ 0;
    each_state<K, V> busy = 1;
    each_state<K, V> done = 2;
    ref var s = ref heap<each_step<K, V>>(new each_step<K, V>(all: new map<each_state<K, V>, nint>{}), out var Ꮡs);
    defer([GoFunc("(*list[...]).each.func1")] () => {
        Ꮡs.Value.st = done;
    }, ref ᒐ);
    foreach (var i in range(len(l.k))) {
        (s.at, s.st) = (i, busy);
        s.all[s.st]++;
        f(l.k[i], l.v[i]);
    }
    array<each_state<K, V>> arr = new(3);
    arr[done] = s.st;
    return s.all[busy] * 10 + (nint)arr[2];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal partial struct number_failure<T> /*dyn*/ {
    internal @string msg;
}

internal partial struct number_count<T> /*num:uint8*/;

internal static (nint, error) number<T>(T v)
    where T : /* ~int | ~string */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var n = ref heap(new number_count<T>(), out var Ꮡn);
    foreach (var _ᴛ1 in range(300)) {
        n++;
    }
    [GoFunc("number[...].func1")] error fail(@string m) {
        var f = new number_failure<T>(m);
        return errors.New(f.msg);
    }
    if (n != 44) {
        return (0, fail("bad"));
    }
    var ptr = Ꮡn;
    ptr.Value += 2;
    var evalᴛ1 = fail("ok");
    return ((nint)(ptr.Value), evalᴛ1);
}

internal partial struct erased_mark<T> /*dyn*/ {
    internal nint n;
}

internal static any erased<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    return new erased_mark<T>(1);
}

internal partial struct rec_node<T> /*dyn*/ {
    internal ж<rec_node<T>> next;
    internal nint v;
}

internal partial struct rec_tree<T> /*[]rec_tree<T>*/;

internal static nint rec<T>(nint n) {
    ж<rec_node<T>> head = default;
    for (nint iᴛ1 = 0; iᴛ1 < n; iᴛ1++) {
        ref var i = ref heap<nint>(out var Ꮡi);
        i = iᴛ1;
        head = Ꮡ(new rec_node<T>(head, i));
        iᴛ1 = i;
    }
    nint t = 0;
    for (; head != nil; head = head.next) {
        t += head.v;
    }
    return t + len(new rec_tree<T>(new rec_tree<T>[]{default, slice<rec_tree<T>>([default])}.slice()));
}

internal static void kindsMain() {
    foreach (var (_, v) in range(kinds((@string)"t"))) {
        fmt.Printf("%v %T;"u8, v, v);
    }
    fmt.Println();
    var evalᴛ1 = kinds<nint>(1);
    var evalᴛ2 = kinds<nint>(1);
    var evalᴛ3 = AreEqual(evalᴛ1[10], evalᴛ2[10]);
    var evalᴛ4 = kinds<nint>(1);
    var evalᴛ5 = kinds((@string)"a");
    var evalᴛ6 = AreEqual(evalᴛ4[10], evalᴛ5[10]);
    var evalᴛ7 = kinds<nint>(1);
    var evalᴛ8 = kinds((@string)"a");
    var evalᴛ9 = AreEqual(evalᴛ7[6], evalᴛ8[6]);
    var evalᴛ10 = kinds<nint>(1);
    var evalᴛ11 = kinds<nint>(2);
    fmt.Println(evalᴛ3, evalᴛ6, evalᴛ9, AreEqual(evalᴛ10[6], evalᴛ11[6]));
    fmt.Println(impl<nint>(3).Get(), AreEqual(impl<nint>(3), impl<nint>(3)), AreEqual(impl<nint>(3), impl<@string>(3)), implP<nint>(3).Get());
    fmt.Println(typeOf<nint>(default), typeOf<@string>(default), typeOf<nint>((nint)3));
    var l = Ꮡ(new list<@string, nint>(["a", "b"], [1, 2]));
    fmt.Println(l.each([GoFunc("kindsMain.func1")] (@string k, nint v) => {
        fmt.Print(k, v, " ");
    }));
    var (ᴛ1, ᴛ2) = number<nint>(1);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = number((@string)"x");
    fmt.Println(ᴛ3, ᴛ4);
    ref var i = ref heap(new nint(), out var Ꮡi);
    ref var s = ref heap(new @string(), out var Ꮡs);
    fmt.Println(AreEqual(erased<nint>(Ꮡi), erased<nint>(Ꮡi)), AreEqual(erased<nint>(Ꮡi), erased<@string>(Ꮡs)), rec<nint>(4), rec<@string>(5));
}

} // end main_package
