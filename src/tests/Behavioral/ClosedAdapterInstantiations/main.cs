global using multiInt = go.main_package.sliceFlag<go.ж<go.main_package.intFlag>, go.slice<nint>, nint, go.main_package.intFlagжtargetΔshape>;
global using multiString = go.main_package.sliceFlag<go.ж<go.main_package.stringFlag>, go.slice<go.@string>, go.@string, go.main_package.stringFlagжtargetΔshape>;
global using multiFloat = go.main_package.sliceFlag<go.ж<go.main_package.floatFlag>, go.slice<double>, double, go.main_package.floatFlagжtargetΔshape>;

namespace go;

using fmt = fmt_package;
using boxlib = ClosedAdapterInstantiations.boxlib_package;
using ClosedAdapterInstantiations;

partial class main_package {

partial interface target<E> :
    boxlib.Named
{
    void SetValue(slice<E> Δslice);
    slice<E> Get();
}

partial struct sliceFlag<T, S, E, TΔtarget>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where TΔtarget : struct, targetΔshape<T, E>
{
    internal T inner;
    internal S value;
}

internal static partial @string Name<T, S, E, TΔtarget>(this ref sliceFlag<T, S, E, TΔtarget> f)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where TΔtarget : struct, targetΔshape<T, E>
{ return "flag of "u8 + TΔtarget.Name(f.inner); }

internal static partial void SetValue<T, S, E, TΔtarget>(this ref sliceFlag<T, S, E, TΔtarget> f, S Δslice)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where TΔtarget : struct, targetΔshape<T, E>
{
    f.value = Δslice;
    TΔtarget.SetValue(f.inner, new slice<E>(Δslice));
}

internal static S Get<T, S, E, TΔtarget>(this ref sliceFlag<T, S, E, TΔtarget> f)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where TΔtarget : struct, targetΔshape<T, E>
{ return f.value; }

partial struct intFlag {
    internal slice<nint> value;
}

internal static @string Name(this ref intFlag f) { return "int"; }
internal static void SetValue(this ref intFlag f, slice<nint> Δslice) { f.value = appendꓸꓸꓸ(slice<nint>(default), Δslice); }
internal static slice<nint> Get(this ref intFlag f) { return f.value; }

partial struct stringFlag {
    internal slice<@string> value;
}

internal static @string Name(this ref stringFlag f) { return "string"; }
internal static void SetValue(this ref stringFlag f, slice<@string> Δslice) { f.value = appendꓸꓸꓸ(slice<@string>(default), Δslice); }
internal static slice<@string> Get(this ref stringFlag f) { return f.value; }

partial struct floatFlag {
    internal slice<float64> value;
}

internal static @string Name(this ref floatFlag f) { return "float64"; }
internal static void SetValue(this ref floatFlag f, slice<float64> Δslice) { f.value = appendꓸꓸꓸ(slice<float64>(default), Δslice); }
internal static slice<float64> Get(this ref floatFlag f) { return f.value; }

internal static target<nint> _ᴛ1ʗ = new sliceFlagжtargetᴛ2(((ж<multiInt>)nil));
internal static target<@string> _ᴛ2ʗ = new sliceFlagжtargetᴛ3(((ж<multiString>)nil));

internal static partial void use<E>(target<E> t, params variadic<E> valuesʗp) {
    var values = valuesʗp.slice();

    t.SetValue(values);
    fmt.Println(t.Name(), t.Get(), len(t.Get()));
}

partial struct point {
    internal nint x, y;
}

partial interface valuer {
    point val();
}

partial struct pair<T, U> {
    internal T a;
    internal U b;
}

internal static T val<T, U>(this pair<T, U> p) { return p.a.ΔCopy(); }

partial interface counter {
    nint next();
}

partial struct cell<T, U> {
    internal T v;
    internal U u;
}

internal static T next<T, U>(this ref cell<T, U> c) { return c.v.ΔCopy(); }

partial interface ends<T> {
    T first();
    T second();
}

partial struct both<K, V> {
    internal K k;
    internal V v;
}

internal static K first<K, V>(this ref both<K, V> b) { return b.k.ΔCopy(); }
internal static V second<K, V>(this ref both<K, V> b) { return b.v.ΔCopy(); }

internal static partial void showEnds<T>(ends<T> e) { fmt.Println((e.first()).OrTypedNilOf(), (e.second()).OrTypedNilOf()); }

partial interface lister<E> {
    slice<E> Get();
}

partial struct label {
    internal nint n;
}

internal static @string Tag(this ref label l) {
    l.n++;
    return fmt.Sprint("label ", l.n);
}

internal delegate @string tagFunc();

internal static partial @string Tag(this tagFunc f) { return f(); }

internal static @string describe(valuer v) {
    switch (v.type()) {
    case pair<point, nint> vΔ1: {
        return fmt.Sprint("int ", vΔ1.b);
    }
    case pair<point, @string> vΔ1: {
        return fmt.Sprint("string ", vΔ1.b);
    }
    case ж<pair<point, bool>> vΔ1: {
        return fmt.Sprint("bool pointer ", vΔ1.b);
    }}

    return "other";
}

internal static partial void main() {
    var ints = Ꮡ(new sliceFlag<ж<intFlag>, slice<nint>, nint, intFlagжtargetΔshape>(inner: Ꮡ(new intFlag())));
    var strings = Ꮡ(new sliceFlag<ж<stringFlag>, slice<@string>, @string, stringFlagжtargetΔshape>(inner: Ꮡ(new stringFlag())));
    use<nint>(new sliceFlagжtargetᴛ2(ints), 1, 2, 3);
    use<@string>(new sliceFlagжtargetᴛ3(strings), (@string)"a", (@string)"b");
    use<float64>(new sliceFlagжtarget(Ꮡ(new sliceFlag<ж<floatFlag>, slice<float64>, float64, floatFlagжtargetΔshape>(inner: Ꮡ(new floatFlag())))), 1.5D);
    use<nint>(new intFlagжtarget(Ꮡ(new intFlag())), 9);
    fmt.Println(ints.value, ints.inner.value, strings.value, strings.inner.value);

    target<nint> held = new sliceFlagжtargetᴛ2(ints);
    var (back, ok) = held._<ж<multiInt>>(ᐧ);
    fmt.Println(back == ints, ok, AreEqual(held, ((target<nint>)new sliceFlagжtargetᴛ2(ints))));

    var values = slice<valuer>([new pairᴠvaluerᴛ2(new pair<point, nint>(new point(1, 2), 10)), new pairᴠvaluer(new pair<point, @string>(new point(3, 4), "ten")), new pairжvaluer(Ꮡ(new pair<point, bool>(new point(5, 6), true))), new pairжvaluerᴛ2(Ꮡ(new pair<point, nint>(new point(7, 8), 11)))
    ]);

    foreach (var (_, v) in range(values)) {
        fmt.Printf("%v %s %T\n"u8, v.val(), describe(v), v);
    }

    fmt.Println(AreEqual(values[0], ((valuer)new pairᴠvaluerᴛ2(new pair<point, nint>(new point(1, 2), 10)))), AreEqual(values[0], values[1]));

    ref var c = ref heap<cell<nint, @string>>(new cell<nint, @string>(v: 1), out var Ꮡc);
    ref var d = ref heap<cell<nint, bool>>(new cell<nint, bool>(v: 2), out var Ꮡd);
    var counters = slice<counter>([new cellжcounter(Ꮡc), new cellжcounterᴛ2(Ꮡd)]);
    (c.v, d.v) = (41, 42);
    fmt.Println(counters[0].next(), counters[1].next());

    var keys = slice<boxlib.Keyed>([new boxlib_EntryᴠKeyedᴛ2(new boxlib.Entry<@string, nint>(ΔK: "one", ΔV: 1)), new boxlib_EntryᴠKeyed(new boxlib.Entry<@string, bool>(ΔK: "two", ΔV: true))]);
    fmt.Println(keys[0].Key(), keys[1].Key());

    var (_, isInt) = keys[0]._<boxlib.Entry<@string, nint>>(ᐧ);
    var (_, isBool) = keys[0]._<boxlib.Entry<@string, bool>>(ᐧ);
    fmt.Println(isInt, isBool);

    var (fi, fs) = (Ꮡ(new boxlib.Fixed<nint>(N: 1)), Ꮡ(new boxlib.Fixed<@string>(N: 10)));
    boxlib.Conv<nint, nint> ci = new boxlib_FixedжConvᴛ2(fi);
    boxlib.Conv<@string, nint> cs = new boxlib_FixedжConv(fs);
    fmt.Println(ci.Do(0), cs.Do(""u8), fi.N, fs.N);

    var names = slice<boxlib.Named>([new boxlib_WrapᴠNamedᴛ2(new boxlib.Wrap<nint>(Inner: new boxlib.Inner(S: "w1"))), new boxlib_WrapᴠNamed(new boxlib.Wrap<@string>(Inner: new boxlib.Inner(S: "w2"))), new boxlib_WrapжNamedᴛ2(Ꮡ(new boxlib.Wrap<nint>(Inner: new boxlib.Inner(S: "w3")))), new boxlib_WrapжNamed(Ꮡ(new boxlib.Wrap<@string>(Inner: new boxlib.Inner(S: "w4"))))
    ]);

    foreach (var (_, n) in range(names)) {
        fmt.Println(n.Name());
    }

    showEnds<nint>(new bothжendsᴛ2(Ꮡ(new both<nint, nint>(1, 2))));
    showEnds<@string>(new bothжends(Ꮡ(new both<@string, @string>("k", "v"))));

    boxlib.Tagged<nint> ti = new boxlib_SameᴠTagged<nint, nint, nint>(new boxlib.Same<nint, nint>(S: "t1"));
    boxlib.Tagged<bool> tb = new boxlib_SameᴠTagged<@string, bool, bool>(new boxlib.Same<@string, bool>(S: "t2"));
    fmt.Println(ti.Tag(), tb.Tag());

    boxlib.Getter<slice<nint>> gi = new boxlib.Ints(V: [1, 2]);
    boxlib.Getter<slice<@string>> gs = new boxlib_StringsжGetter(Ꮡ(new boxlib.Strings(V: ["x"])));
    lister<nint> li = boxlib_Getterᴠlisterᴛ2.ᐧFrom(gi);
    lister<@string> ls = boxlib_Getterᴠlister.ᐧFrom(gs);
    fmt.Println(li.Get(), ls.Get());

    var (_, sized) = li._<boxlib.Getter<slice<nint>>>(ᐧ);
    fmt.Println(sized);

    gs = default;
    ls = boxlib_Getterᴠlister.ᐧFrom(gs);
    fmt.Println(ls == nil);

    var plain = new boxlib.Plain(S: "plain");
    boxlib.Tagged<nint> pi = new boxlib_PlainᴠTaggedᴛ2(plain);
    boxlib.Tagged<bool> pb = new boxlib_PlainᴠTagged(plain);
    fmt.Println(pi.Tag(), pb.Tag(), AreEqual(pi, ((boxlib.Tagged<nint>)new boxlib_PlainᴠTaggedᴛ2(plain))));

    var counted = Ꮡ(new boxlib.Counted());
    boxlib.Tagged<nint> ni = new boxlib_CountedжTaggedᴛ2(counted);
    boxlib.Tagged<bool> nb = new boxlib_CountedжTagged(counted);
    fmt.Println(ni.Tag(), nb.Tag(), counted.N, ni._<boxlib.Tagged<nint>, ж<boxlib.Counted>>() == counted, nb._<boxlib.Tagged<bool>, ж<boxlib.Counted>>() == counted);

    var l = Ꮡ(new label());
    boxlib.Tagged<nint> bi = new labelжTaggedᴛ2(l);
    boxlib.Tagged<bool> bb = new labelжTagged(l);
    fmt.Println(bi.Tag(), bb.Tag(), l.n, AreEqual(((any)bi), ((any)bb)));

    var f = new tagFunc([GoFunc("main.func1")] () => "func");
    boxlib.Tagged<nint> fa = new tagFuncᴠTaggedᴛ2(f);
    boxlib.Tagged<bool> fb = new tagFuncᴠTagged(f);
    fmt.Println(fa.Tag(), fb.Tag());
}

} // end main_package
