namespace go.FuncConstraintForms;

using errors = errors_package;
using fmt = fmt_package;
using lib = go.FuncConstraintForms.across.lib_package;
using System.Runtime.CompilerServices;
using go.FuncConstraintForms.across;

partial class across_package {

public delegate error H(@string _);

internal static @string Name⁔(/*this*/ H h) { return fmt.Sprintf("H%v"u8, h == nil); }

public delegate error G(@string _);

internal static @string Name⁔(/*this*/ G _) { return "G"; }

internal static void Reset⁔(/*this*/ ж<G> Ꮡg) {
    ref var g = ref Ꮡg.DerefOrNull();

    g = default;
}

partial interface Handler {
    //  Type constraints: ~func(string) error
    // Derived operators: none
    @string Name();
}

partial struct Mux<K, H, HΔHandler, HΔlibꓸHandler>
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
    where HΔlibꓸHandler : struct, lib.HandlerΔshape<H>
{
    internal map<K, H> m;
}

public static ж<Mux<K, H, HΔHandler, HΔlibꓸHandler>> NewMux<K, H, HΔHandler, HΔlibꓸHandler>()
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
    where HΔlibꓸHandler : struct, lib.HandlerΔshape<H>
{ return Ꮡ(new Mux<K, H, HΔHandler, HΔlibꓸHandler>(new map<K, H>{})); }

internal static ж<Mux<K, H, HΔHandler, HΔlibꓸHandler>> Handle⁔<K, H, HΔHandler, HΔlibꓸHandler>(/*this*/ ж<Mux<K, H, HΔHandler, HΔlibꓸHandler>> Ꮡx, K k, H h)
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
    where HΔlibꓸHandler : struct, lib.HandlerΔshape<H>
{
    k = k.ΔCopy();
    ref var x = ref Ꮡx.DerefOrNull();

    x.m[k] = h;
    return Ꮡx;
}

internal static @string Do⁔<K, H, HΔHandler, HΔlibꓸHandler>(/*this*/ ref Mux<K, H, HΔHandler, HΔlibꓸHandler> x, K k, @string s)
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
    where HΔlibꓸHandler : struct, lib.HandlerΔshape<H>
{
    var (h, ok) = x.m[k, ꟷ];
    if (!ok) {
        return "none";
    }
    return lib.Serve<H, HΔlibꓸHandler>(h, s);
}
internal static Func<@string, error> Raw⁔<K, H, HΔHandler, HΔlibꓸHandler>(/*this*/ ref Mux<K, H, HΔHandler, HΔlibꓸHandler> x, K k)
    where H : /* interface{~func(string) error} */ global::System.Delegate
    where HΔHandler : struct, HandlerΔshape<H>
    where HΔlibꓸHandler : struct, lib.HandlerΔshape<H>
{ return global::go.golib.GoFuncConversion.As<Func<@string, error>>(x.m[k]); }

public partial struct conf {
    internal nint n;
}
public delegate void With(ж<conf> _);

internal static @string String⁔(/*this*/ With w) { return "w"; }

public delegate bool Pred(FuncConstraintForms.across.lib_package.Rowᴛ1 _);

internal partial interface local_F /*dyn*/ :
    comparable2
{
    //  Type constraints: ~func(int) int
    // Derived operators: none
}

internal static partial @string local<F, FΔlocal_F>(F f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔlocal_F : struct, local_FΔshape<F>
{
    return FΔlocal_F.Mark(f) + fmt.Sprint(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(2));
}

partial interface comparable2 {
    @string Mark();
}
public delegate nint M(nint _);

internal static @string Mark⁔(/*this*/ M _) { return "m"; }

partial interface both :
    lib.Handler
{
    //  Type constraints: lib.Handler
    // Derived operators: none
    void Reset2();
}
public delegate error B2(@string _);

internal static @string Name⁔(/*this*/ B2 _) { return "B2"; }
internal static void Reset2⁔(/*this*/ B2 _) { fmt.Println("reset2"); }
internal static partial @string all<F, FΔboth, FΔlibꓸHandler>(F f)
    where F : /* interface{~func(string) error} */ global::System.Delegate
    where FΔboth : struct, bothΔshape<F>
    where FΔlibꓸHandler : struct, lib.HandlerΔshape<F> { GoFrame ᒐ = default; try
{
    FΔboth.Reset2(f);
    defer(() => FΔboth.Reset2(f), ref ᒐ);
    return lib.Serve<F, FΔlibꓸHandler>(f, "both") + fmt.Sprint(f == default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (F, F) swap<F>(F a, F b)
    where F : /* ~func() int */ global::System.Delegate
{
    (a, b) = (b, a);
    return (a, b);
}

internal static partial slice<nint> /*r*/ pick<F>(map<@string, Func<nint>> m, channel<Func<nint>> c, any x)
    where F : /* ~func() int */ global::System.Delegate
{
    slice<nint> r = default;

    F f = builtin.GoZero<F>();
    bool ok = default;
    (f, ok) = ((Func<(Func<nint>, bool), (F, bool)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), ᴛ.Item2)))(m["k", ꟷ]);
    r = append(r, global::go.golib.GoFuncConversion.As<Func<nint>>(f)(), b2i(ok));
    (f, ok) = ((Func<(Func<nint>, bool), (F, bool)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), ᴛ.Item2)))(ᐸꟷ(c, ꟷ));
    r = append(r, global::go.golib.GoFuncConversion.As<Func<nint>>(f)(), b2i(ok));
    (f, ok) = ((Func<(Func<nint>, bool), (F, bool)>)(ᴛ => (global::go.golib.GoFuncConversion.As<F>(ᴛ.Item1), ᴛ.Item2)))(x._ᶠ<Func<nint>>(ᐧ));
    return append(r, global::go.golib.GoFuncConversion.As<Func<nint>>(f)(), b2i(ok));
}
internal static nint b2i(bool b) {
    if (b) {
        return 1;
    }
    return 0;
}
internal static partial @string /*s*/ nested<F>(slice<Func<nint>> xs)
    where F : /* ~func() int */ global::System.Delegate
{
    @string s = default;

    F f = builtin.GoZero<F>(), g = builtin.GoZero<F>();
    nint i = default, j = default;
    foreach (var (rangeKey, rangeValue) in range(xs)) {
        (i, f) = (rangeKey, global::go.golib.GoFuncConversion.As<F>(rangeValue));
inner:
        foreach (var (rangeKeyΔ1, rangeValueΔ1) in range(xs)) {
            (j, g) = (rangeKeyΔ1, global::go.golib.GoFuncConversion.As<F>(rangeValueΔ1));
            if (j > i) {
                goto break_inner;
            }
            s += fmt.Sprint(global::go.golib.GoFuncConversion.As<Func<nint>>(f)(), global::go.golib.GoFuncConversion.As<Func<nint>>(g)(), ";");
continue_inner:;
        }
break_inner:;
    }
    return s + fmt.Sprint(i, j);
}
internal static partial nint /*s*/ seq<F>(Action<Func<nint, Func<nint>, bool>> yes)
    where F : /* ~func() int */ global::System.Delegate
{
    nint s = default;

    nint k = default;
    ref var f = ref heap(builtin.GoZero<F>(), out var Ꮡf);
    // for k, f = range yes
    var rangeᴛ1 = new golib.RangeFuncState();
    yes([MethodImpl(MethodImplOptions.NoInlining), GoFunc("seq[...]-range1")] (nint pᴛ1, Func<nint> pᴛ2) => {
        k = pᴛ1;
        Ꮡf.ValueSlot = global::go.golib.GoFuncConversion.As<F>(pᴛ2);
        rangeᴛ1.Enter();
        var evalᴛ1 = global::go.golib.GoFuncConversion.As<Func<nint>>(Ꮡf.ValueSlot)();
        s += k * evalᴛ1;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return s;
}

public static partial void Run() {
    var h = new H([GoFunc("Run.func1")] (@string sΔ1) => errors.New(sΔ1));
    var g = new G([GoFunc("Run.func2")] (@string sΔ2) => default);
    fmt.Println(lib.Serve<H, lib.HandlerΔshapeDyn<H>>(h, "a"), lib.Serve<G, lib.HandlerΔshapeDyn<G>>(g, "b"), lib.ServeAll<H, lib.HandlerΔshapeDyn<H>>("c", h, h));
    var mux = NewMux<@string, H, HandlerΔshapeDyn<H>, lib.HandlerΔshapeDyn<H>>().Handle((@string)"x", h);
    fmt.Println(mux.Do((@string)"x", "d"), mux.Do((@string)"y", ""), mux.Raw((@string)"x")("raw"));
    ref var c = ref heap(new conf(), out var Ꮡc);
    fmt.Println(lib.Apply<conf, With, lib.OptΔshapeDyn<With, conf>>(Ꮡc, new With([GoFunc("Run.func3")] (ж<conf> cΔ1) => {
        cΔ1.n++;
    }), new With([GoFunc("Run.func4")] (ж<conf> cΔ2) => {
        cΔ2.n += 5;
    })), c.n);
    fmt.Println(lib.Value<nint>(3), lib.Value([GoFunc("Run.func5")] nint () => 4));
    var (v, p, s, m) = lib.Keep([GoFunc("Run.func6")] nint () => 5);
    fmt.Println(v(), p.ValueSlot(), s[0](), m["v"]());
    var (n, q, _, _) = lib.Keep((nint)6);
    fmt.Println(n, q.Value);
    fmt.Println(lib.Each([GoFunc("Run.func7")] bool (FuncConstraintForms.across.lib_package.Rowᴛ1 r) => r.ID > 1), lib.Each(new Pred([GoFunc("Run.func8")] (FuncConstraintForms.across.lib_package.Rowᴛ1 r) => r.Name == "r"u8)), lib.Each([GoFunc("Run.func9")] bool (libꓸRow r) => r.ID == 0));
    fmt.Println(local<M, local_FΔshapeDyn<M>>(new M([GoFunc("Run.func10")] (nint nΔ1) => nΔ1 * nΔ1)));
    fmt.Println(all<B2, bothΔshapeDyn<B2>, lib.HandlerΔshapeDyn<B2>>(new B2([GoFunc("Run.func11")] (@string sΔ3) => default)));
    var one = [GoFunc("Run.func12")] nint () => 1;
    var two = [GoFunc("Run.func13")] nint () => 2;
    var (a, b) = swap(one, two);
    fmt.Println(a(), b());
    var ch = new channel<Func<nint>>(1);
    ch.ᐸꟷ(two);
    fmt.Println(pick<Func<nint>>(new map<@string, Func<nint>>{["k"] = one}, ch, (one).OrTypedNilFunc()));
    fmt.Println(nested<Func<nint>>(slice<Func<nint>>([one, two])));
    var oneʗ1 = one;
    var twoʗ1 = two;
    fmt.Println(seq<Func<nint>>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func14")] (Func<nint, Func<nint>, bool> yield) => {
        _ = yield(3, oneʗ1) && yield(4, twoʗ1);
    }));
}

} // end across_package
