namespace go.ForeignValueSlice;

using fmt = fmt_package;

partial class lib_package {

public static partial @string Lit<S, SΔStringer>(S x, S y)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var ss = slice<S>([x, y]);
    return SΔStringer.String(ss[1]) + SΔStringer.String(ss[0]) + kind(ss);
}

internal static @string kind(any v) { return fmt.Sprintf("%T"u8, v); }

internal static partial slice<@string> pair<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var @out = slice<@string>([]);
    foreach (var (_, x) in range(append(slice<S>(default), s.ΔCopy(), s.ΔCopy()))) {
        @out = append(@out, SΔStringer.String(x));
    }
    return @out;
}

public static @string Outer<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(len(pair<S, SΔStringer>(s)), pair<S, SΔStringer>(s));
}

public static @string OuterTwo<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return Outer<S, SΔStringer>(s) + "!"u8; }

public static any Zeros<S>(S x, nint n) {
    x = x.ΔCopy();

    var ss = new slice<S>(n);
    assign(ref ss[n - 1], x);
    return ss;
}

public static @string Switch<S>(S x) {
    var switchᴛ1 = ((any)slice<S>([x]));
    switch (switchᴛ1.type()) {
    case slice<fmt.Stringer> v: {
        return "interfaces";
    }
    default: {
        var v = switchᴛ1;
        return fmt.Sprintf("%T %v"u8, v, v);
    }}
}

public partial interface Inline_S /*dyn*/ {
    @string String();
}

public static partial bool Inline<S, SΔInline_S>(S x, S y)
    where SΔInline_S : struct, Inline_SΔshape<S>
{
    y = y.ΔCopy();

    var ss = slice<S>([x, y.ΔCopy()]);
    return AreEqual(ss[0], ss[1]) && SΔInline_S.String(ss[0]) == SΔInline_S.String(y);
}

public static nint Nested<S>(S x) { return len(slice<slice<S>>([[x.ΔCopy()], [x.ΔCopy(), x.ΔCopy()]])[1]); }

public static partial @string Show<S>(S s)
    where S : fmt.Stringer
{ return "<"u8 + s.String() + ">"u8; }

public static partial S Same<S>(S s)
    where S : fmt.Stringer
{
    s = s.ΔCopy();

    _ = s.String();
    return s;
}

public static partial (S, @string) Two<S>(S a, S b)
    where S : fmt.Stringer
{
    b = b.ΔCopy();

    return (b, a.String());
}

public static partial @string Join<S, SΔStringer>(slice<S> ss)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    @string @out = "";
    foreach (var (_, s) in range(ss)) {
        @out += SΔStringer.String(s);
    }
    return @out;
}

public static partial @string Many<S, SΔStringer>(@string sep, params variadic<S> ssʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var ss = ssʗp.sslice();

    @string @out = "";
    foreach (var (_, s) in range(ss)) {
        @out += SΔStringer.String(s) + sep;
    }
    return @out;
}

public static partial void Do<S>(S s)
    where S : fmt.Stringer
{ fmt.Println("do", s.String()); }

partial interface Server {
    nint Serve(nint _);
}

public delegate nint HandlerFunc(nint _);

internal static partial nint Serve⁔(/*this*/ HandlerFunc h, nint v) { return h(v); }

public static partial nint Run<S>(S s, nint v)
    where S : Server
{ return s.Serve(v); }

public static partial nint RunAll<S, SΔServer>(nint v, S s)
    where SΔServer : struct, ServerΔshape<S>
{
    s = s.ΔCopy();

    nint n = 0;
    foreach (var (_, x) in range(slice<S>([s.ΔCopy(), s.ΔCopy()]))) {
        n += SΔServer.Serve(x, v);
    }
    return n;
}

public static partial @string Names<S, SΔStringer>(S x)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var ss = slice<S>([x.ΔCopy(), x]);
    return SΔStringer.String(ss[0]) + SΔStringer.String(ss[1]) + fmt.Sprintf("%T"u8, ss);
}

partial interface Mapper<T> {
    T Map(T _);
}

public static partial slice<T> MapAll<S, T, SΔMapper>(S s, slice<T> xs)
    where SΔMapper : struct, MapperΔshape<S, T>
{
    var ss = slice<S>([s.ΔCopy(), s]);
    var @out = slice<T>([]);
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        foreach (var (_, m) in range(ss)) {
            x = SΔMapper.Map(m, x);
        }
        @out = append(@out, x.ΔCopy());
    }
    return @out;
}

public delegate T MapFunc<T>(T _);

internal static partial T Map⁔<T>(/*this*/ MapFunc<T> f, T v) { return f(v); }

public static partial nint Local<S, SΔStringer>(params variadic<S> xsʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var xs = xsʗp.sslice();

    ref var kept = ref heap<slice<S>>(out var Ꮡkept);
    [GoFunc("Local[...].func1")] void add(S x) {
        Ꮡkept.ValueSlot = append(Ꮡkept.ValueSlot, x.ΔCopy());
    }
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (SΔStringer.String(x) != ""u8) {
            add(x);
        }
    }
    return len(kept);
}

partial interface Keyed {
    @string String();
}

public static partial @string Printed<K, KΔKeyed>(K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    var m = new map<K, bool>{[k.ΔCopy()] = true};
    return KΔKeyed.String(k) + fmt.Sprintf(" %v %T"u8, m, m);
}

public static partial (@string, nint) Cleared<K, KΔKeyed>(K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    var m = new map<@string, K>{["k"] = k.ΔCopy()};
    clear(m);
    return (KΔKeyed.String(k), len(m));
}

public static partial @string Sent<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    var c = new channel<S>(1);
    c.ᐸꟷ(s.ΔCopy());
    return fmt.Sprintf("%T "u8, c) + SΔStringer.String((ᐸꟷ(c)));
}

internal static slice<T> wrap<T>(T x) { return [x.ΔCopy()]; }

internal static map<T, nint> index<T>(params variadic<T> xsʗp) {
    var xs = xsʗp.sslice();

    var m = new map<T, nint>{};
    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        m[x] = i;
    }
    return m;
}

public static partial @string Wrapped<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return SΔStringer.String(s) + fmt.Sprintf(" %T"u8, wrap(s));
}

public static partial @string Indexed<K, KΔKeyed>(K k)
    where KΔKeyed : struct, KeyedΔshape<K>
{
    k = k.ΔCopy();

    return KΔKeyed.String(k) + fmt.Sprintf(" %T"u8, index(k));
}

public static slice<T> Wrap<T>(T x) { return wrap(x); }

partial struct Named<T, TΔStringer>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    public T V;
}

internal static partial @string Label⁔<T, TΔStringer>(/*this*/ Named<T, TΔStringer> n)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ return "named "u8 + TΔStringer.String(n.V); }

internal static void Put⁔<T, TΔStringer>(/*this*/ ref Named<T, TΔStringer> n, T v)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ assign(ref n.V, v); }

} // end lib_package
