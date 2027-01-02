namespace go;

using fmt = fmt_package;
using strings = strings_package;
using time = time_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct @base<K> {
    internal K k;
}

internal static K Key<K>(this @base<K> b) { return b.k.ΔCopy(); }

partial struct pbase<K> {
    internal K k;
}

internal static K Key<K>(this ref pbase<K> b) { return b.k.ΔCopy(); }
internal static void Set<K>(this ref pbase<K> b, K k) { assign(ref b.k, k); }

partial interface keyed<K> {
    K Key();
}

partial interface setter<K> :
    keyed<K>
{
    void Set(K _);
}

partial struct tag {
    internal @string s;
}

internal static @string Tag(this tag l) { return l.s; }

partial interface tagged {
    @string Tag();
}

internal partial struct embeds_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal nint n;
}

internal partial struct embeds_pwrap<T, K> /*dyn*/ {
    /*embed*/ internal ж<pbase<K>> pbase;
    /*embed*/ internal tag tag;
}

internal partial struct embeds_iwrap<T, K> /*dyn*/ {
    /*embed*/ internal keyed<K> keyed;
}

// Go method set entry for the promoted 'keyed.Key()' - provided ONLY by the embedded
// interface field in *embeds_iwrap's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static K Key<T, K>(this embeds_iwrap<T, K> recvᴛ) => recvᴛ.keyed.Key();

internal partial struct embeds_vwrap<T, K> /*dyn*/ {
    /*embed*/ internal pbase<K> pbase;
}

internal static partial slice<any> embeds<T>(T v) {
    ref var w = ref heap<embeds_wrap<T, nint>>(new embeds_wrap<T, nint>(new @base<nint>(3), 1), out var Ꮡw);
    keyed<nint> k = w;
    keyed<@string> s = new embeds_wrap<T, @string>(new @base<@string>("s"), 2);
    keyed<nint> pk = new embeds_wrapжkeyed<T, nint>(Ꮡw);
    w.k = 9;
    fmt.Println(k.Key(), s.Key(), pk.Key());

    var p = new embeds_pwrap<T, @string>(Ꮡ(new pbase<@string>("p")), new tag("l"));
    setter<@string> ps = p;
    ps.Set((@string)"q");
    tagged l = p;
    fmt.Println(p.Key(), ps.Key(), l.Tag());

    var i = new embeds_iwrap<T, nint>(w);
    keyed<nint> ik = i;
    fmt.Println(ik.Key(), i.keyed.Key());

    var vw = Ꮡ(new embeds_vwrap<T, nint>(new pbase<nint>(5)));
    setter<nint> vs = new embeds_vwrapжsetter<T, nint>(vw);
    vs.Set(6);
    var evalᴛ1 = vs.Key();
    fmt.Println(vw.k, evalᴛ1);

    var (_, ok) = ((any)w)._<keyed<nint>>(ᐧ);
    var (_, bad) = ((any)w)._<keyed<@string>>(ᐧ);
    var (_, vok) = ((any)(vw.Value))._<keyed<nint>>(ᐧ);
    fmt.Println(ok, bad, vok, AreEqual(k, ((keyed<nint>)new embeds_wrap<T, nint>(new @base<nint>(3), 1))));
    return [w, k, s, Ꮡw, p, i, vw.OrTypedNil(), slice<embeds_wrap<T, nint>>([w]), new map<@string, embeds_wrap<T, @string>>{}];
}

partial struct unit {
    internal nint n;
}

internal static nint Get(this unit o) { return o.n; }

partial struct number /*num:nint*/;

internal static nint Get(this number n) { return (nint)n; }

partial struct cell {
    internal nint n;
}

internal static nint Get(this ref cell c) {
    c.n++;
    return c.n;
}

partial struct gen<X> {
    internal X x;
}

internal static X Get<X>(this gen<X> g) { return g.x.ΔCopy(); }

internal delegate nint call();

internal static partial nint Get(this call f) { return f(); }

partial struct inner {
    /*embed*/ internal unit unit;
}

internal partial interface faces_getter<T, E> /*dyn*/ {
    E Get();
}

internal partial interface faces_lener<T, E> /*dyn*/ {
    E Len();
}

internal partial interface faces_secs<T, E> /*dyn*/ {
    E Seconds();
}

internal partial interface faces_cmp<T, E> /*dyn*/ {
    E Get();
}

internal partial interface faces_little<T, E> /*dyn*/ 
    where E : /* ~int | ~string */ IAdditionOperators<E, E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new(){
    E Get();
}

internal partial interface faces_taker<T, E> /*dyn*/ {
    void Set(E _Δp0);
}

internal partial interface faces_both<T, E> /*dyn*/ :
    faces_getter<T, E>,
    fmt.Stringer
{
}

internal static partial slice<any> faces<T>(T v) {
    v = v.ΔCopy();

    var c = Ꮡ(new cell());
    var gs = new faces_getter<T, nint>[]{new unitᴠfaces_getter<T>(new unit(1)), new numberᴠfaces_getter<T>(((number)2)), new cellжfaces_getter<T>(c), new unitжfaces_getter<T>(Ꮡ(new unit(3))), new genᴠfaces_getter<nint, T>(new gen<nint>(4)), new callᴠfaces_getter<T>(new call([GoFunc("faces[...].func1")] () => 5)), new innerᴠfaces_getter<T>(new inner(new unit(6))), new innerжfaces_getter<T>(Ꮡ(new inner(new unit(7))))}.slice();
    foreach (var (_, g) in range(gs)) {
        fmt.Print(g.Get(), " ");
    }
    fmt.Println(c.n);

    ref var gt = ref heap<faces_getter<T, T>>(out var Ꮡgt);

    gt = new genᴠfaces_getter<T, T>(new gen<T>(v.ΔCopy()));
    ref var gl = ref heap<faces_getter<T, slice<@string>>>(out var Ꮡgl);

    gl = new genᴠfaces_getter<slice<@string>, T>(new gen<slice<@string>>(["x"]));
    ref var lb = ref heap<faces_lener<T, nint>>(out var Ꮡlb);

    lb = new strings_Readerжfaces_lener<T>(strings.NewReader("abcd"));
    ref var sc = ref heap<faces_secs<T, float64>>(out var Ꮡsc);
    sc = new time_Durationᴠfaces_secs<T>(((time.Duration)1500 * time.Millisecond));
    ref var cm = ref heap<faces_cmp<T, nint>>(out var Ꮡcm);

    cm = new unitᴠfaces_cmp<T>(new unit(8));
    ref var li = ref heap<faces_little<T, nint>>(out var Ꮡli);

    li = new unitᴠfaces_little<T>(new unit(9));
    ref var ta = ref heap<faces_taker<T, @string>>(out var Ꮡta);

    ta = new pbaseжfaces_taker<@string, T>(Ꮡ(new pbase<@string>()));
    ta.Set((@string)"t");
    ref var bo = ref heap<faces_both<T, nint>>(out var Ꮡbo);

    bo = new strᴠfaces_both<T>(new str(10));
    faces_getter<T, nint> up = bo;
    fmt.Println((gt.Get()).OrTypedNilOf(), gl.Get(), lb.Len(), sc.Seconds(), cm.Get(), li.Get(), bo.Get(), bo.String(), up.Get());

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("faces[...].func2")] nint take(faces_getter<T, nint> g) => g.Get();
    fmt.Println(take(new unitᴠfaces_getter<T>(new unit(11))), take(new numberᴠfaces_getter<T>(((number)12))), take(faces_cmpᴠfaces_getter<T, nint>.ᐧFrom(cm)));
    var m = new map<@string, faces_getter<T, nint>>{["a"] = new unitᴠfaces_getter<T>(new unit(13))};
    m["b"] = new numberᴠfaces_getter<T>(((number)14));
    fmt.Println(m["a"].Get(), m["b"].Get(), AreEqual(m["a"], ((faces_getter<T, nint>)new unitᴠfaces_getter<T>(new unit(13)))), AreEqual(m["a"], m["b"]));

    var (_, ok) = ((any)new unit())._<faces_getter<T, nint>>(ᐧ);
    var (_, bad) = ((any)new unit())._<faces_getter<T, @string>>(ᐧ);
    switch (((any)((number)15)).type()) {
    case {} Δx when Δx._<faces_getter<T, @string>>(out var x): {
        fmt.Println("string", x);
        break;
    }
    case {} Δx when Δx._<faces_getter<T, nint>>(out var x): {
        fmt.Println("int", x.Get());
        break;
    }}
    var (o, isOne) = gs[0]._<unit>(ᐧ);
    fmt.Println(ok, bad, o, isOne);
    return [gs, Ꮡgt, Ꮡgl, Ꮡlb, Ꮡsc, Ꮡcm, Ꮡli, Ꮡta, Ꮡbo, m];
}

partial struct str {
    internal nint n;
}

internal static nint Get(this str s) { return s.n; }
internal static @string String(this str s) { return fmt.Sprint("str", s.n); }

internal partial interface returned_getter<T, E> /*dyn*/ {
    E Get();
}

internal static partial any returned<T>(nint n) {
    [GoFunc("returned[...].func1")] returned_getter<T, nint> make() {
        if (n == 0) {
            return new unitᴠreturned_getter<T>(new unit(20));
        }
        return new numberᴠreturned_getter<T>(((number)21));
    }
    var g = make();
    fmt.Printf("%v %T\n"u8, g.Get(), g);
    return slice<returned_getter<T, nint>>([g]);
}

partial struct owner<T> {
    internal T t;
}

internal partial interface method_getter<T, E> /*dyn*/ {
    E Get();
}

internal partial struct method_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal nint n;
}

internal static partial slice<any> method<T>(this owner<T> o) {
    ref var g = ref heap<method_getter<T, nint>>(out var Ꮡg);

    g = new unitᴠmethod_getter<T>(new unit(30));
    keyed<bool> k = new method_wrap<T, bool>(new @base<bool>(true), 1);
    fmt.Println(g.Get(), k.Key());
    return [Ꮡg, k];
}

internal partial interface literal_getter<T, E> /*dyn*/ {
    E Get();
}

internal partial struct literal_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal T t;
}

internal static partial slice<any> literal<T>(T v) {
    v = v.ΔCopy();

    return func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("literal[...].func1")] slice<any> (nint n) => {
        ref var g = ref heap<literal_getter<T, nint>>(out var Ꮡg);

        g = new numberᴠliteral_getter<T>(((number)n));
        keyed<@string> k = new literal_wrap<T, @string>(new @base<@string>("lit"), v.ΔCopy());
        fmt.Println(g.Get(), k.Key());
        return slice<any>([Ꮡg, k]);
    })(40);
}

internal static void show(slice<any> x, slice<any> y) {
    foreach (var i in range(len(x))) {
        fmt.Printf("%T | %T\n"u8, x[i], y[i]);
    }
}

internal static void locals() {
    show(embeds<nint>(1), embeds((@string)"a"));
    var evalᴛ1 = embeds<nint>(1);
    var evalᴛ2 = embeds((@string)"a");
    var evalᴛ3 = AreEqual(evalᴛ1[0], evalᴛ2[0]);
    var evalᴛ4 = embeds<nint>(1);
    var evalᴛ5 = embeds((@string)"a");
    var evalᴛ6 = AreEqual(evalᴛ4[1], evalᴛ5[1]);
    var evalᴛ7 = embeds<nint>(1);
    var evalᴛ8 = embeds<nint>(2);
    fmt.Println(evalᴛ3, evalᴛ6, AreEqual(evalᴛ7[1], evalᴛ8[1]));
    show(faces<nint>(1), faces((@string)"a"));
    fmt.Printf("%T %T\n"u8, returned<nint>(0), returned<@string>(1));
    show(new owner<nint>().method(), new owner<@string>().method());
    show(literal<nint>(1), literal((@string)"a"));
}

} // end main_package
