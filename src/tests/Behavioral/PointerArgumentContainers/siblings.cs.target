namespace go;

using fmt = fmt_package;
using lib = PointerArgumentContainers.lib_package;
using PointerArgumentContainers;

partial class main_package {

partial struct v {
    public @string N;
}

internal static @string Name(this v x) { return x.N; }
internal static bool Less(this v x, v y) { return x.N < y.N; }

partial struct ps /*[]ж<p>*/;

internal static partial S first<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return builtin.subslice<S, E>(s, 0, 1);
}

internal static partial E last<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return s[len(s) - 1].ΔCopy();
}

internal static partial S add<S, E, EΔNamed>(S s, E x)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{
    x = x.ΔCopy();

    _ = EΔNamed.Name(x);
    return append(s, x.ΔCopy());
}

internal static partial any boxed<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{
    _ = EΔNamed.Name(s[0]);
    return s;
}

internal static M byName<M, V, VΔNamed>(M m, params variadic<V> xsʗp)
    where M : /* ~map[string]V */ IMap<@string, V>, ISupportMake<M>, new()
    where VΔNamed : struct, lib.NamedΔshape<V>
{
    var xs = xsʗp.sslice();

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        m[VΔNamed.Name(x)] = x.ΔCopy();
    }
    return m;
}
internal static @string through<T, TΔNamed>(T x)
    where TΔNamed : struct, lib.NamedΔshape<T>
{ return lib.Join<lib.Named>(builtin.widen<T, lib.Named>(lib.First<slice<T>, T, TΔNamed>(slice<T>([x.ΔCopy(), x])), elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<lib.Named>())); }
internal static partial any throughAny<T, TΔNamed>(T x)
    where TΔNamed : struct, lib.NamedΔshape<T>
{ return lib.First<lib.List<T>, T, TΔNamed>(new lib.List<T>(new T[]{x.ΔCopy(), x}.slice())); }
internal static S relay<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{ return lib.SortBy<S, E, EΔNamed>(lib.First<S, E, EΔNamed>(s)); }
internal static nint relayPlain<S, E, EΔNamed>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔNamed : struct, lib.NamedΔshape<E>
{ return len(lib.Names<S, E, EΔNamed>(s)); }

internal partial interface sorted_E<E> /*dyn*/ {
    bool Less(E _);
}

internal static S sorted<S, E, EΔsorted_E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔsorted_E : struct, sorted_EΔshape<E, E>
{
    foreach (var i in range(len(s))) {
        for (nint j = i; j > 0 && EΔsorted_E.Less(s[j], s[j - 1]); j--) {
            (s[j], s[j - 1]) = (s[j - 1], s[j]);
        }
    }
    return s;
}
internal static E least<S, E, EΔequalLesser>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where EΔequalLesser : struct, equalLesserΔshape<E, E>
{
    var m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(s)) {
        var x = vᴛ1.ΔCopy();

        if (EΔequalLesser.Less(x, m)) {
            m = x;
        }
    }
    return m;
}
internal static partial bool values<M, K, V, VΔequalLesser>(M m, K k, V x)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
    where VΔequalLesser : struct, equalLesserΔshape<V, V>
{ return VΔequalLesser.Less(m[k], x); }
internal static partial E plain<E>(E x, E y)
    where E : equalLesser<E>
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    if (x.Less(y)) {
        return x;
    }
    return y;
}

partial interface equalLesser<T> {
    bool Less(T _);
}

internal static void siblings() {
    var (a, b, c) = (Ꮡ(new p("b")), Ꮡ(new p("a")), Ꮡ(new p("ab")));
    var s = slice<ж<p>>([a, b]);
    fmt.Println(len(lib.First<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s)), lib.First<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s)[0] == a, lib.Names<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s), lib.Names<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{b}.slice())), lib.Names<slice<v>, v, lib.NamedΔshapeDyn<v>>(slice<v>([new("v")])));
    fmt.Println(lib.Keys<map<nint, ж<p>>, nint, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new map<nint, ж<p>>{[1] = a, [2] = b}), lib.Keys<map<@string, v>, @string, v, lib.NamedΔshapeDyn<v>>(new map<@string, v>{["x"] = new("y")}));
    var t = lib.SortBy<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a, b}.slice()));
    fmt.Printf("%T %v %v\n"u8, t, t[0] == b, t[0].N);
    var (x, ok) = lib.Boxed<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a}.slice()))._<ps>(ᐧ);
    fmt.Println(ok, len(x));
    lib.Set<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s, b);
    fmt.Println(s[0] == b, s[0].N);
    fmt.Println(lib.Call<Func<ж<p>, @string>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>([GoFunc("siblings.func1")] @string (ж<p> q) => q.N + "!"u8, a), lib.Two<ps, slice<ps>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(slice<ps>([slice<ж<p>>([a])])));
    var evalᴛ1 = first<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s);
    var evalᴛ2 = last<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s);
    var evalᴛ3 = add<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s, a);
    var evalᴛ4 = len(evalᴛ3);
    var evalᴛ5 = add<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{}.slice()), a);
    var evalᴛ6 = evalᴛ5[0] == a;
    var evalᴛ7 = first<slice<v>, v, lib.NamedΔshapeDyn<v>>(slice<v>([new("v")]));
    fmt.Println(evalᴛ1[0].N, evalᴛ2.N, evalᴛ4, evalᴛ6, evalᴛ7);
    (_, ok) = boxed<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a}.slice()))._<ps>(ᐧ);
    fmt.Println(ok, byName<map<@string, ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new map<@string, ж<p>>{}, a, b)["a"] == b);
    var evalᴛ8 = through<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(a);
    var evalᴛ9 = through<v, lib.NamedΔshapeDyn<v>>(new v("v"));
    var evalᴛ10 = relay<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a, b}.slice()));
    var evalᴛ11 = relayPlain<slice<ж<p>>, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(s);
    fmt.Println(evalᴛ8, evalᴛ9, evalᴛ10[0].N, evalᴛ11);
    (var l, ok) = throughAny<ж<p>, lib.NamedΔshapeDyn<ж<p>>>(a)._<lib.List<ж<p>>>(ᐧ);
    fmt.Println(ok, len(l));
    fmt.Println(lib.Kept<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a}.slice()))[0] == a);
    var f = lib.First<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>;
    fmt.Println(len(f(new ps(new ж<p>[]{a, b}.slice()))), len(first<ps, ж<p>, lib.NamedΔshapeDyn<ж<p>>>(new ps(new ж<p>[]{a, b}.slice()))));

    var u = sorted<slice<ж<p>>, ж<p>, pжsorted_EΔshape>(slice<ж<p>>([a, b, c]));
    fmt.Println(u[0] == b, u[1].N, u[2].N, len(u));
    var w = sorted<ps, ж<p>, pжsorted_EΔshape>(new ps(new ж<p>[]{a, b, c}.slice()));
    fmt.Printf("%T %s\n"u8, w, w[0].N);
    fmt.Println(sorted<slice<v>, v, sorted_EΔshapeOf<v, v>>(slice<v>([new("3"), new("1"), new("2")])), least<slice<v>, v, equalLesserΔshapeOf<v, v>>(slice<v>([new("3"), new("1")])));
    fmt.Println(least<ps, ж<p>, pжequalLesserΔshape>(new ps(new ж<p>[]{a, c}.slice())) == c, ((ж<p>)(plain<pжequalLesser>(a, b))) == b, values<map<@string, ж<p>>, @string, ж<p>, pжequalLesserΔshape>(new map<@string, ж<p>>{["a"] = a}, (@string)"a", b));
    var evalᴛ12 = lib.Min<ps, ж<p>, lib.Min_EΔshapeDyn<ж<p>, ж<p>>>(new ps(new ж<p>[]{a, b}.slice()));
    var evalᴛ13 = evalᴛ12 == b;
    var evalᴛ14 = lib.Sort<slice<ж<p>>, ж<p>, lib.LesserΔshapeDyn<ж<p>, ж<p>>>(slice<ж<p>>([a, b, c]));
    var evalᴛ15 = lib.Sort<slice<v>, v, lib.LesserΔshapeDyn<v, v>>(slice<v>([new("2"), new("1")]));
    fmt.Println(evalᴛ13, evalᴛ14[0].N, evalᴛ15);
}

} // end main_package
