namespace go.FuncConstraintForms;

using fmt = fmt_package;

partial class several_package {

public delegate nint Fn();

internal static Func<nint> one(nint n) { return [GoFunc("one.func1")] () => n; }

internal static (nint, Func<nint>) two() {
    fmt.Print("two ");
    return (1, one(2));
}

internal static (Func<nint>, Func<nint>, error) three() { return (one(3), one(4), default); }

internal static (F, nint) set<F>(F f)
    where F : /* ~func() int */ global::System.Delegate
{
    nint n = default;
    (n, f) = ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two());
    return (f, n);
}

internal static (nint, F) ret<F>()
    where F : /* ~func() int */ global::System.Delegate
{ return ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two()); }
internal static (F, F) vars<F>()
    where F : /* ~func() int */ global::System.Delegate
{
    F a = builtin.GoZero<F>(), b = builtin.GoZero<F>();
    error err = default;
    (a, b, err) = ((Func<(Func<nint>, Func<nint>, error), (F, F, error)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2), ᴛ.Item3)))(three());
    fmt.Print(err, " ");
    return (a, b);
}

internal static F decl<F>()
    where F : /* ~func() int */ global::System.Delegate
{

    var (aᴛ1, bᴛ1) = ((Func<(Func<nint>, Func<nint>), (F, F)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(both());
    F a = aᴛ1;
    F b = bᴛ1;
    _ = a;
    return b;
}

internal static (Func<nint>, Func<nint>) both() { return (one(5), one(6)); }
internal static partial nint take<F>(nint n, F f)
    where F : /* ~func() int */ global::System.Delegate
{ return n + global::go.golib.GoFuncConversion.As<Func<nint>>(f)(); }

internal static nint args<F>()
    where F : /* ~func() int */ global::System.Delegate
{
    var (ᴛ1, ᴛ2) = ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two());
    return take2<F>(ᴛ1, ᴛ2);
}

internal static partial nint take2<F>(nint n, F f)
    where F : /* ~func() int */ global::System.Delegate
{ return n * 10 + global::go.golib.GoFuncConversion.As<Func<nint>>(f)(); }
internal static partial nint /*s*/ many<F>(params variadic<F> fsʗp)
    where F : /* ~func() int */ global::System.Delegate
{
    nint s = default;
    var fs = fsʗp.sslice();

    foreach (var (_, f) in range(fs)) {
        s += global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
    }
    return s;
}

internal static nint spread<F>()
    where F : /* ~func() int */ global::System.Delegate
{
    var (ᴛ3, ᴛ4) = ((Func<(Func<nint>, Func<nint>), (F, F)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(both());
    return many<F>(ᴛ3, ᴛ4);
}

internal static (Func<nint> g, nint n) back<F>(F f)
    where F : /* ~func() int */ global::System.Delegate
{
    Func<nint> g = default;
    nint n = default;

    (n, g) = ((Func<(nint, F), (nint, Func<nint>)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<Func<nint>>(ᴛ.Item2))))(rev(f));
    return (g, n);
}
internal static (nint, F) rev<F>(F f)
    where F : /* ~func() int */ global::System.Delegate
{ return (7, f); }
internal static partial nint /*r*/ rng<F>(slice<Func<nint>> fs)
    where F : /* ~func() int */ global::System.Delegate
{
    nint r = default;

    F f = builtin.GoZero<F>();
    nint i = default;
    foreach (var (rangeKey, rangeValue) in range(fs)) {
        (i, f) = (rangeKey, global::go.golib.GoFuncConversion.As<F>(rangeValue));
        if (i == 1) {
            continue;
        }
        r = r * 10 + global::go.golib.GoFuncConversion.As<Func<nint>>(f)();
    }
    return r * 10 + global::go.golib.GoFuncConversion.As<Func<nint>>(f)() + i;
}
internal partial struct fields_s<F> /*dyn*/ {
    internal nint n;
    internal F f;
}

internal static partial nint fields<F>()
    where F : /* ~func() int */ global::System.Delegate
{
    fields_s<F> s = default;
    var m = new map<@string, F>{};
    (s.n, s.f) = ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two());
    (s.n, m["k"]) = ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two());
    return global::go.golib.GoFuncConversion.As<Func<nint>>(s.f)() + global::go.golib.GoFuncConversion.As<Func<nint>>(m["k"])() + s.n;
}

public static partial void Run() {
    var (f, n) = set(default(Fn)!);
    fmt.Printf("%T %d %d\n"u8, (f).OrTypedNilFunc(), f(), n);
    var (k, g) = ret<Fn>();
    fmt.Printf("%T %d %d\n"u8, (g).OrTypedNilFunc(), g(), k);
    var (a, b) = vars<Fn>();
    fmt.Println(a(), b(), decl<Fn>()(), args<Fn>(), spread<Fn>(), take(1, one(1)));
    var (h, m) = back((one(8)) is {} fnᴛ1 ? new Fn(fnᴛ1) : null);
    fmt.Printf("%T %d %d\n"u8, (h).OrTypedNilFunc(), h(), m);
    fmt.Println(rng<Fn>(slice<Func<nint>>([one(1), one(2), one(3)])), fields<Fn>());
    channels();
}

} // end several_package
