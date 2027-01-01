namespace go;

using fmt = fmt_package;
using lib = SelfConstrainedInterfaceValue.lib_package;
using SelfConstrainedInterfaceValue;

partial class main_package {

partial interface Keyed<T> 
    where T : Keyed<T>{
    T Double();
    @string Key();
}

partial struct S {
    internal nint n;
}

public static ж<S> Double(this ref S s) { return Ꮡ(new S(s.n * 2)); }
public static @string Key(this ref S s) { return fmt.Sprint("k", s.n); }

partial struct V /*num:nint*/;

public static V Double(this V v) { return v * 2; }
public static @string Key(this V v) { return fmt.Sprint("v", (nint)v); }

partial interface Lesser<T> {
    bool Less(T _);
}

public static bool Less(this ref S s, ж<S> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return s.n < o.n;
}

internal static partial T twice<T>(T x)
    where T : Keyed<T>
{ return x.Double().Double(); }

internal static partial T smaller<T>(T a, T b)
    where T : Lesser<T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (a.Less(b)) {
        return a;
    }
    return b;
}

internal static partial slice<@string> /*out*/ keys(params variadic<Keyed<SжKeyed>> ksʗp) {
    slice<@string> @out = default;
    var ks = ksʗp.sslice();

    foreach (var (_, k) in range(ks)) {
        @out = append(@out, k.Key());
    }
    return @out;
}

partial struct holder {
    internal Keyed<SжKeyed> k;
}

internal static partial Keyed<SжKeyed> next(this holder h) { return new SжKeyed(((ж<S>)(h.k.Double()))); }

partial interface Named<T> :
    Keyed<T>

    where T : Keyed<T>{
    @string Name();
    T Next();
}

public static ж<S> Next(this ref S s) { return Ꮡ(new S(s.n + 1)); }
public static @string Name(this ref S s) { return "S"; }

internal static partial void embedded() {
    var s = Ꮡ(new S(7));
    Named<SжKeyed> p = new SжNamed(s);
    fmt.Println(p.Name(), p.Key(), ((ж<S>)(p.Next())).Key(), ((ж<S>)(p.Next())).n);
    fmt.Println(((ж<S>)(p.Double())).Key(), ((ж<S>)(p.Double())).n);
    Keyed<SжKeyed> k = p;
    fmt.Println(k.Key(), ((ж<S>)(k.Double())).n, AreEqual(k, ((Keyed<SжKeyed>)new SжKeyed(s))));
    any a = s.OrTypedNil();
    var (q, ok) = a._<Named<SжKeyed>>(ᐧ);
    fmt.Println(ok);
    if (ok) {
        fmt.Println(((ж<S>)(q.Next())).n);
    }
}

partial struct W {
    internal @string s;
}

public static W With(this W w, @string s) { return new W(w.s + s); }
public static @string Get(this W w) { return w.s; }

internal static partial void imported() {
    var s = Ꮡ(new S(7));
    lib.Keyed<lib.жKeyed<S>> p = new lib.жKeyed<S>(s);
    var evalᴛ1 = p.Key();
    var evalᴛ2 = ((ж<S>)(p.Double()));
    var evalᴛ3 = evalᴛ2.Key();
    var evalᴛ4 = ((ж<S>)(p.Double()));
    var evalᴛ5 = ((ж<S>)(lib.Twice<lib.жKeyed<S>>(Ꮡ(new S(1)))));
    var evalᴛ6 = evalᴛ5.Key();
    fmt.Println(evalᴛ1, evalᴛ3, evalᴛ4.n, evalᴛ6);
    any a = p;
    var (_, ok) = a._<lib.Keyed<lib.жKeyed<S>>>(ᐧ);
    var (back, same) = a._<ж<S>>(ᐧ);
    fmt.Println(ok, same, back == s);
    a = Ꮡ(new S(9));
    (var k, ok) = a._<lib.Keyed<lib.жKeyed<S>>>(ᐧ);
    fmt.Println(ok);
    if (ok) {
        fmt.Println(((ж<S>)(k.Double())).Key());
    }
    fmt.Println(((ж<S>)(lib.Last<lib.жKeyed<S>>(p, new lib.жKeyed<S>(((ж<S>)(p.Double())))))).Key());

    lib.Pairing<W, @string> w = new W("a");
    fmt.Println(w.With((@string)"b").Get());
}

internal static partial void main() {
    var s = Ꮡ(new S(7));
    Keyed<SжKeyed> p = new SжKeyed(s);
    var evalᴛ1 = p.Key();
    var evalᴛ2 = ((ж<S>)(p.Double()));
    var evalᴛ3 = evalᴛ2.Key();
    var evalᴛ4 = ((ж<S>)(p.Double()));
    var evalᴛ5 = ((ж<S>)(twice<SжKeyed>(Ꮡ(new S(1)))));
    var evalᴛ6 = evalᴛ5.Key();
    fmt.Println(evalᴛ1, evalᴛ3, evalᴛ4.n, evalᴛ6);
    Keyed<SжKeyed> q = new SжKeyed(s);
    fmt.Println(AreEqual(p, q), AreEqual(p, ((Keyed<SжKeyed>)new SжKeyed(Ꮡ(new S(7))))), p != nil);

    Keyed<V> v = ((V)3);
    fmt.Println(v.Key(), v.Double().Key(), twice((V)1));

    any a = p;
    var (_, ok) = a._<Keyed<SжKeyed>>(ᐧ);
    var (_, no) = a._<Keyed<V>>(ᐧ);
    var (back, same) = a._<ж<S>>(ᐧ);
    fmt.Println(ok, no, same, back == s);
    fmt.Printf("%T %v\n"u8, p, ((ж<S>)(p.Double())).OrTypedNil());

    a = Ꮡ(new S(9));
    (var k, ok) = a._<Keyed<SжKeyed>>(ᐧ);
    fmt.Println(ok);
    if (ok) {
        fmt.Println(((ж<S>)(k.Double())).Key());
    }
    switch (a.type()) {
    case {} Δx when Δx._<Keyed<V>>(out var x): {
        fmt.Println("V", x.Key());
        break;
    }
    case {} Δx when Δx._<Keyed<SжKeyed>>(out var x): {
        fmt.Println("S", x.Key());
        break;
    }}

    fmt.Println(keys(new SжKeyed(s), p, new SжKeyed(((ж<S>)(p.Double())))), new holder(new SжKeyed(s)).next().Key());
    Keyed<SжKeyed> none = default;
    fmt.Println(none == nil);
    none = new SжKeyed(((ж<S>)nil));
    fmt.Println(none == nil);

    Lesser<ж<S>> l = new SжLesserᴛ2(s);
    fmt.Println(l.Less(Ꮡ(new S(8))), ((ж<S>)(smaller<SжLesser>(s, Ꮡ(new S(3))))).n);

    embedded();
    imported();
}

} // end main_package
