namespace go;

using fmt = fmt_package;
using netip = net.netip_package;
using sort = sort_package;
using time = time_package;
using System.Runtime.CompilerServices;
using net;

partial class main_package {

partial interface Equaler<T> {
    bool Equal(T _);
}

public delegate nint HandlerFunc(nint _);

public static partial nint Serve(this HandlerFunc h, nint v) { return h(v); }

partial interface Server {
    nint Serve(nint _);
}

partial struct own /*num:nint*/;

internal static @string String(this own o) { return fmt.Sprint("own", (nint)o); }
internal static bool Equal(this own o, own p) { return o % 10 == p % 10; }

partial struct ptr {
    internal nint n;
}

internal static @string String(this ref ptr p) { return fmt.Sprint("ptr", p.n); }

internal static partial nint index<T, TΔEqualer>(slice<T> xs, T x)
    where TΔEqualer : struct, EqualerΔshape<T, T>
{
    x = x.ΔCopy();

    foreach (var (i, y) in range(xs)) {
        if (TΔEqualer.Equal(y, x)) {
            return i;
        }
    }
    return -1;
}

partial interface namer {
    @string String();
}

internal static partial @string show<S, SΔnamer>(S s)
    where SΔnamer : struct, namerΔshape<S>
{ return SΔnamer.String(s); }

internal partial interface inline_S /*dyn*/ {
    @string String();
}

internal static partial @string inline<S, SΔinline_S>(S s)
    where SΔinline_S : struct, inline_SΔshape<S>
{ return "<"u8 + SΔinline_S.String(s) + ">"u8; }

internal partial interface inlineSelf_T<T> /*dyn*/ {
    bool Equal(T _);
}

internal static partial bool inlineSelf<T, TΔinlineSelf_T>(T a, T b)
    where TΔinlineSelf_T : struct, inlineSelf_TΔshape<T, T>
{ return TΔinlineSelf_T.Equal(a, b); }

internal static partial map<K, S> pairOf<K, S, SΔStringer>(K k, S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    k = k.ΔCopy();
    s = s.ΔCopy();

    _ = SΔStringer.String(s);
    return new map<K, S>{[k.ΔCopy()] = s};
}

internal static @string outer<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return inner<S, SΔStringer>(s) + inner2<S, SΔStringer>(ref s);
}

internal static partial @string inner<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return "inner "u8 + SΔStringer.String(s); }

internal static partial @string inner2<S, SΔStringer>(ref S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return " inner2 "u8 + SΔStringer.String((s)); }

internal static (fmt.Stringer, any) toIface<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    return (((any)(s.ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>(), (s).OrTypedNilOf());
}

internal static partial @string zero<S, SΔStringer>()
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    S s = builtin.GoZero<S>();
    return SΔStringer.String(s);
}

internal static slice<S> byName<S, SΔStringer>(params variadic<S> xsʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var xs = xsʗp.slice();

    var xsʗ1 = xs;
    sort.Slice(xs, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("byName[...].func1")] (nint i, nint j) => SΔStringer.String(xsʗ1[i]) < SΔStringer.String(xsʗ1[j]));
    return xs;
}

internal static partial @string kind<S, SΔStringer>(S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    _ = SΔStringer.String(s);
    switch (((any)(s.ΔCopy()).OrTypedNilOf()).type()) {
    case time.Duration v: {
        return fmt.Sprint("duration ", (int64)v);
    }
    case own v: {
        return "own";
    }
    case ж<ptr> v: {
        return "ptr";
    }}
    return fmt.Sprintf("%T"u8, (s).OrTypedNilOf());
}

partial struct table<S, SΔServer>
    where SΔServer : struct, ServerΔshape<S>
{
    internal @string name;
    internal S s;
}

internal static partial nint call<S, SΔServer>(this ref table<S, SΔServer> t, nint v)
    where SΔServer : struct, ServerΔshape<S>
{ return SΔServer.Serve(t.s, v); }

internal static ж<table<S, SΔServer>> newTable<S, SΔServer>(@string name, S s)
    where SΔServer : struct, ServerΔshape<S>
{ return Ꮡ(new table<S, SΔServer>(name, s.ΔCopy())); }

partial struct set<S, SΔStringer> /*map[@string, S]*/
    where SΔStringer : struct, fmtꓸStringerΔshape<S>;

internal static partial void add<S, SΔStringer>(this set<S, SΔStringer> m, S s)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    s = s.ΔCopy();

    m[SΔStringer.String(s)] = s.ΔCopy();
}

partial struct twice<S, SΔServer>
    where SΔServer : struct, ServerΔshape<S>
{
    /*embed*/ internal table<S, SΔServer> table;
}

internal static S same<S>(S s) {
    s = s.ΔCopy();

    return s;
}

internal static partial nint /*sum*/ total<S, SΔServer>(nint v, params variadic<S> ssʗp)
    where SΔServer : struct, ServerΔshape<S>
{
    nint sum = default;
    var ss = ssʗp.sslice();

    foreach (var (_, s) in range(ss)) {
        sum += SΔServer.Serve(s, v);
    }
    return sum;
}

public delegate T Pipe<T>(T _);

public static partial T Do<T>(this Pipe<T> p, T v) { return p(p(v)); }

partial interface does<T> {
    T Do(T _);
}

internal static partial T throughConstraint<P, T, PΔdoes>(P p, T v)
    where PΔdoes : struct, doesΔshape<P, T>
{ return PΔdoes.Do(p, v); }

internal static partial T throughInterface<T>(does<T> p, T v) { return p.Do(v); }

internal static partial @string apply(Func<time.Duration, @string> f, time.Duration d) { return f(d); }

internal static partial void main() {
    var t0 = time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC);
    fmt.Println(index<time.Time, timeꓸTimeᴠEqualerΔshape>(slice<time.Time>([t0.Add(1), t0]), t0), index<own, EqualerΔshapeOf<own, own>>(slice<own>([1, 2, 3]), (own)12));
    fmt.Println(inline<time.Duration, timeꓸDurationᴠinline_SΔshape>(time.Second), inline<own, inline_SΔshapeOf<own>>((own)3), inline<ж<ptr>, ptrжinline_SΔshape>(Ꮡ(new ptr(4))));
    fmt.Println(inlineSelf<time.Time, timeꓸTimeᴠinlineSelf_TΔshape>(t0, t0.In(time.UTC)), inlineSelf<own, inlineSelf_TΔshapeOf<own, own>>((own)1, (own)12));
    fmt.Println(pairOf<@string, time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>((@string)"a", time.Minute), pairOf<nint, own, fmtꓸStringerΔshapeOf<own>>((nint)1, (own)5));
    fmt.Println(outer<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>(time.Hour), outer<own, fmtꓸStringerΔshapeOf<own>>((own)6), outer<ж<ptr>, ptrжfmtꓸStringerΔshape>(Ꮡ(new ptr(7))));
    var (i, a) = toIface<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>(time.Millisecond);
    fmt.Println(i, a, AreEqual(i, ((fmt.Stringer)new time_DurationᴠStringer(time.Millisecond))), a._<time.Duration>() == time.Millisecond);
    fmt.Printf("%T %T\n"u8, i, a);
    fmt.Println(zero<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>(), zero<own, fmtꓸStringerΔshapeOf<own>>(), zero<netip.Addr, netipꓸAddrᴠfmtꓸStringerΔshape>());
    var ds = slice<time.Weekday>([time.Wednesday, time.Monday, time.Friday]);
    fmt.Println(byName<time.Weekday, timeꓸWeekdayᴠfmtꓸStringerΔshape>(ds.ꓸꓸꓸ), ds, byName<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>(time.March, time.April));
    fmt.Println(kind<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>(time.Second), kind<own, fmtꓸStringerΔshapeOf<own>>((own)1), kind<ж<ptr>, ptrжfmtꓸStringerΔshape>(Ꮡ(new ptr(1))), kind<time.Weekday, timeꓸWeekdayᴠfmtꓸStringerΔshape>(time.Monday));
    var t = newTable<HandlerFunc, HandlerFuncᴠServerΔshape>("t", new HandlerFunc([GoFunc("main.func1")] (nint v) => v * 2));
    var evalᴛ1 = t.call(21);
    fmt.Println(t.name, evalᴛ1);
    fmt.Printf("%T\n"u8, t.OrTypedNil());
    var s = new set<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>(new map<@string, time.Month>{});
    s.add(time.May);
    fmt.Println(s, len(s));
    var w = new twice<HandlerFunc, HandlerFuncᴠServerΔshape>(new table<HandlerFunc, HandlerFuncᴠServerΔshape>("w", [GoFunc("main.func2")] (nint v) => v - 1));
    fmt.Println(w.table.call(5));
    fmt.Println(apply(inline<time.Duration, timeꓸDurationᴠinline_SΔshape>, 5), apply(outer<time.Duration, timeꓸDurationᴠfmtꓸStringerΔshape>, 6));

    var h = new HandlerFunc([GoFunc("main.func3")] (nint v) => v + 1);
    fmt.Println(same(h)(2), total<HandlerFunc, HandlerFuncᴠServerΔshape>(3, h, h), total<HandlerFunc, HandlerFuncᴠServerΔshape>(1));
    var inc = new Pipe<nint>([GoFunc("main.func4")] (nint n) => n + 1);
    fmt.Println(throughInterface<nint>(new Pipeᴠdoes<nint>(inc), 6), throughConstraint<Pipe<nint>, nint, PipeᴠdoesΔshape<nint>>(inc, 5));
    fmt.Println(show<netip.Addr, netipꓸAddrᴠnamerΔshape>(netip.IPv4Unspecified()), show<time.Weekday, timeꓸWeekdayᴠnamerΔshape>(time.Monday));
}

} // end main_package
